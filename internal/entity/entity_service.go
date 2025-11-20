package entity

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/mlilley/ha-logger/internal"
)

type MqttQos byte

const (
	qos_atmostonce MqttQos = iota
	qos_atleastonce
	qos_exactlyonce
)

const discoveryTopic = "homeassistant/+/+/+/config"

type OnDiscoveryHandler func(discoveredEntity *internal.DiscoveredEntity)
type OnUpdateHandler func(entity *internal.Entity, oldValue interface{}, newValue interface{})

type EntityServiceOptions struct {
	MqttUri      string
	MqttUsername string
	MqttPassword string
	OnDiscovery  OnDiscoveryHandler
	OnUpdate     OnUpdateHandler
}

type EntityService struct {
	options                *EntityServiceOptions
	errchan                chan<- error
	client                 mqtt.Client
	entitiesById           map[string]*internal.Entity
	entitiesByUpdateTopic  map[string]map[string]*internal.Entity
	entityValuesByEntityId map[string]interface{}
}

func NewEntityService(options *EntityServiceOptions, errchan chan<- error) *EntityService {
	return &EntityService{
		options:                options,
		errchan:                errchan,
		entitiesById:           map[string]*internal.Entity{},
		entitiesByUpdateTopic:  map[string]map[string]*internal.Entity{},
		entityValuesByEntityId: map[string]interface{}{},
	}
}

func (s *EntityService) Start() error {
	mqttOpts := mqtt.NewClientOptions()
	mqttOpts.AddBroker(s.options.MqttUri)
	mqttOpts.SetClientID("halogger")
	mqttOpts.SetUsername(s.options.MqttUsername)
	mqttOpts.SetPassword(s.options.MqttPassword)
	mqttOpts.SetOrderMatters(false)
	mqttOpts.SetAutoReconnect(true)
	mqttOpts.OnConnect = func(client mqtt.Client) {
		s.handleConnect()
	}
	mqttOpts.OnConnectionLost = func(client mqtt.Client, err error) {
		s.handleConnectionLost(err)
	}

	s.client = mqtt.NewClient(mqttOpts)
	token := s.client.Connect()
	token.Wait()
	return token.Error()
}

func (s *EntityService) Stop(ctx context.Context) error {
	return nil
}

func (s *EntityService) SubscribeToEntity(entity *internal.Entity) error {
	s.entitiesById[entity.Id] = entity

	existing, exists := s.entitiesByUpdateTopic[entity.StateTopic]
	if !exists {
		existing = map[string]*internal.Entity{}
	}
	existing[entity.Id] = entity
	s.entitiesByUpdateTopic[entity.StateTopic] = existing

	err := s.subscribe([]string{entity.StateTopic}, s.handleUpdate)
	if err != nil {
		err = fmt.Errorf("failure subscribing to update topic '%s' for entity '%s': %w", entity.StateTopic, entity.Id, err)
		return err
	}

	return nil
}

func (s *EntityService) handleConnect() {
	topic := discoveryTopic
	err := s.subscribe([]string{topic}, s.handleDiscovery)
	if err != nil {
		s.fatalf("failed to subscribe to discovery topic '%s': %w", topic, err)
		return
	}
}

func (s *EntityService) handleConnectionLost(err error) {
	// TODO: consider reconnecting client
	s.fatalf("connection to MQTT broker lost: %v", err)
}

func (s *EntityService) handleDiscovery(msg mqtt.Message) {
	discoveredEntity, err := s.processDiscovery(msg)
	if err != nil {
		log.Printf("WARN: discarding discovered entity: %v\n", err)
		return
	}

	// No entity means it was discarded for some reason (ie: non-stateful).
	if discoveredEntity == nil {
		return
	}

	// Emit the discovered entity.
	if s.options.OnDiscovery == nil {
		return
	}
	s.options.OnDiscovery(discoveredEntity)
}

func (s *EntityService) handleUpdate(msg mqtt.Message) {
	// Retrieve all entities that use this update topic
	entities, exists := s.entitiesByUpdateTopic[msg.Topic()]
	if !exists {
		log.Printf("WARN: received entity update for entity we don't know about: '%s'\n", msg.Topic())
		return
	}

	// For each entity, extract that entity's new value from the update payload.
	for _, entity := range entities {
		// Extract value by applying the entity's value_template to the update payload.
		newValue, err := entity.ValueExtractor.ExtractValue(msg.Payload())
		if err != nil {
			fmt.Printf("WARN: failed to extract value from state update for entity %s: %v\n", entity.Id, err)
			continue
		}

		// If entity has an old value, and its the same as the new value, then ignore update.
		oldValue, exists := s.entityValuesByEntityId[entity.Id]
		if exists && oldValue == newValue {
			continue
		}

		// Entity is updated; store and emit the update.
		fmt.Printf("Entity %s update from %v to %v\n", entity.Id, oldValue, newValue)
		s.entityValuesByEntityId[entity.Id] = newValue
		if s.options.OnUpdate != nil {
			s.options.OnUpdate(entity, oldValue, newValue)
		}
	}
}

// Returns all discovered entities, not all of which may be subscribable.
// Non-stateful entities will have no state_topic.
// Stateful entities with an unsupported value_template will not have value_extractor's.
func (s *EntityService) processDiscovery(msg mqtt.Message) (*internal.DiscoveredEntity, error) {
	discoveredEntity := &internal.DiscoveredEntity{Topic: msg.Topic()}

	// Parse the discovery payload as json.
	err := json.Unmarshal(msg.Payload(), &discoveredEntity.Payload)
	if err != nil {
		err = fmt.Errorf("failed to parse discovery payload as json: %w (topic: %s payload: %s)", err, msg.Topic(), string(msg.Payload()))
		return nil, err
	}

	// Parse the received discovery object.
	err = parseDiscoveryMessage(discoveredEntity)
	if err != nil {
		err = fmt.Errorf("failed to parse discovery payload: %w (topic: %s, payload: %s)", err, msg.Topic(), string(msg.Payload()))
		return nil, err
	}

	// Create a value extractor for the entitie's value_template.
	// A value extractor will only exist for an entity if the entity is stateful (has a state_topic).
	// Only limited value_templates are supported; if entity uses an unsupported value_template, then
	// extractor will be nil.
	var extractor internal.ValueExtractor
	if discoveredEntity.Entity.StateTopic != "" {
		extractor, err = internal.ValueExtractorFor(discoveredEntity.Entity.ValueTemplate)
		if err != nil {
			err = fmt.Errorf("unable to parse value_template: %w", err)
			return nil, err
		}
	}

	discoveredEntity.Entity.ValueExtractor = extractor
	return discoveredEntity, nil
}

func (s *EntityService) subscribe(topics []string, handler func(mqtt.Message)) error {
	topicsMap := map[string]byte{}
	for _, topic := range topics {
		fmt.Printf("[INFO] subscribing to: %s\n", topic)
		topicsMap[topic] = byte(qos_atleastonce)
	}
	token := s.client.SubscribeMultiple(topicsMap, func(client mqtt.Client, msg mqtt.Message) {
		handler(msg)
	})
	token.Wait()
	if token.Error() != nil {
		return token.Error()
	}

	return nil
}

func (s *EntityService) fatalf(format string, v ...any) {
	err := fmt.Errorf(format, v...)
	s.errchan <- err
}

func parseDiscoveryMessage(discoveredEntity *internal.DiscoveredEntity) error {
	domain, deviceId, err := deviceIdFromDiscoveryTopic(discoveredEntity.Topic)
	if err != nil {
		return fmt.Errorf("failed to parse topic: %w", err)
	}

	payload, ok := discoveredEntity.Payload.(map[string]interface{})
	if !ok {
		return fmt.Errorf("expected payload to be object, but was %T", discoveredEntity.Payload)
	}

	objectId, ok := payload["object_id"].(string)
	if !ok {
		return fmt.Errorf("expected payload.object_id to be string, but was %T", payload["object_id"])
	}

	var stateClass string
	if _, ok = payload["state_class"]; ok {
		stateClass, ok = payload["state_class"].(string)
		if !ok {
			if payload["state_class"] == nil {
				return fmt.Errorf("expected payload.state_class to be string, but was %T", payload["state_class"])
			}
		}
	}

	var stateTopic string
	if _, ok = payload["state_topic"]; ok {
		stateTopic, ok = payload["state_topic"].(string)
		if !ok {
			return fmt.Errorf("expected payload.state_topic to be string, but was %T", payload["state_topic"])
		}
	}

	var valueTemplate string
	if _, ok = payload["value_template"]; ok {
		valueTemplate, ok = payload["value_template"].(string)
		if !ok {
			return fmt.Errorf("expected payload.value_template to be string, but was %T", payload["value_template"])
		}
	}

	device, ok := payload["device"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("expected payload.device to be object, but was %T", payload["device"])
	}

	deviceName, ok := device["name"].(string)
	if !ok {
		return fmt.Errorf("expected payload.device.name to be string, but was %T", device["name"])
	}

	var deviceClass string
	if _, ok = payload["device_class"]; ok {
		deviceClass, ok = payload["device_class"].(string)
		if !ok {
			return fmt.Errorf("expected payload.device_class to be string, but was %T", payload["device_class"])
		}
	}

	discoveredEntity.Entity = &internal.Entity{
		Id:            objectId,
		Domain:        domain,
		StateClass:    stateClass,
		StateTopic:    stateTopic,
		ValueTemplate: valueTemplate,
		DeviceId:      deviceId,
		DeviceName:    deviceName,
		DeviceClass:   deviceClass,
	}

	return nil
}

func deviceIdFromDiscoveryTopic(topic string) (string, string, error) {
	bits := strings.SplitN(topic, "/", 4)
	if len(bits) < 4 {
		return "", "", fmt.Errorf("unrecognized format")
	}
	return bits[1], bits[2], nil
}
