package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	internal "github.com/mlilley/ha-logger/internal"
	"github.com/mlilley/ha-logger/internal/clock"
	"github.com/mlilley/ha-logger/internal/config"
	"github.com/mlilley/ha-logger/internal/entity"
	"github.com/mlilley/ha-logger/internal/persistence"
	"github.com/mlilley/ha-logger/internal/rules"
)

const SHUTDOWN_TIMEOUT_MS = 5000

type appContext struct {
	cfg                *config.Config
	persistenceService *persistence.PersistenceService
	ruleService        *rules.RuleService
	entityService      *entity.EntityService
}

func main() {
	ctx := context.Background()
	clk := clock.RealClock{}
	errChan := make(chan error, 2)
	sigChan := make(chan os.Signal, 1)

	cfg, err := config.LoadConfigFromFile("config.json")
	if err != nil {
		log.Fatalf("error loading config: %v", err)
	}

	app := &appContext{}
	app.cfg = cfg
	app.persistenceService = persistence.NewPersistenceService(cfg, clk)
	app.ruleService = rules.NewRuleService(cfg)
	app.entityService = entity.NewEntityService(&entity.EntityServiceOptions{
		MqttUri:      fmt.Sprintf("%s://%s:%d", cfg.Mqtt.Scheme, cfg.Mqtt.Host, cfg.Mqtt.Port),
		MqttUsername: cfg.Mqtt.Username,
		MqttPassword: cfg.Mqtt.Password,
		OnDiscovery: func(discoveredEntity *internal.DiscoveredEntity) {
			handleEntityDiscovery(app, discoveredEntity)
		},
		OnUpdate: func(entity *internal.Entity, oldValue interface{}, newValue interface{}) {
			handleEntityUpdate(app, entity, oldValue, newValue)
		},
	}, errChan)

	err = app.persistenceService.Start(ctx)
	if err != nil {
		log.Fatalf("error starting persistence service: %v", err)
	}

	err = app.entityService.Start()
	if err != nil {
		log.Fatalf("error starting events service: %v", err)
	}

	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errChan:
		log.Printf("Server exited with error: %v", err)
	case sig := <-sigChan:
		log.Printf("Received signal: %v", sig)
	}

	log.Printf("Shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), SHUTDOWN_TIMEOUT_MS)
	defer cancel()

	if err := app.entityService.Stop(ctx); err != nil {
		log.Printf("Error shutting down Event service: %v\n", err)
	}
	if err := app.persistenceService.Stop(ctx); err != nil {
		log.Printf("Error shutting down Persistence service: %v\n", err)
	}

	// dumpEvents(app)
	log.Println("Bye")
}

func handleEntityDiscovery(app *appContext, discoveredEntity *internal.DiscoveredEntity) {
	// Discard non-stateful entities.
	// (these do not emit state, and so produce nothing to log).
	if discoveredEntity.Entity.StateTopic == "" {
		fmt.Printf("Discarding non-stateful entity: %s\n", discoveredEntity.Topic)
		return
	}

	// Apply rules
	if !app.ruleService.Accepts(discoveredEntity.Entity) {
		fmt.Printf("Discarding entity by rule: %s\n", discoveredEntity.Topic)
		return
	}

	// Discard entities with unsupported value_templates
	// (we wont be able to get data out of their state updates).
	// We'll eventually implement custom extractors using lua.
	if discoveredEntity.Entity.ValueExtractor == nil {
		fmt.Printf("Discarding entity without value extractor: %s\n", discoveredEntity.Topic)
		return
	}

	// Everything else is up for grabs...
	fmt.Printf("Discovered: %s\n", discoveredEntity.Topic)
	app.entityService.SubscribeToEntity(discoveredEntity.Entity)
}

func handleEntityUpdate(app *appContext, entity *internal.Entity, oldValue interface{}, newValue interface{}) {
	fmt.Printf("Update from '%s': old = %v, new = %v\n", entity.Id, oldValue, newValue)
	// v, ok := newValue.(float64)
	// if !ok {
	// 	fmt.Printf("WARNING unable to convert value to float: %v\n", newValue)
	// 	return
	// }
	app.persistenceService.Write(entity, time.Now(), newValue)
}
