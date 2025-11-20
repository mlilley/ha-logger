package config

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

type Config struct {
	Mqtt        MqttConfig        `json:"mqtt"`
	Persistence PersistenceConfig `json:"persistence"`
	Rules       RulesConfig       `json:"rules"`
}

type MqttConfig struct {
	ClientID string `json:"client_id"`
	Scheme   string `json:"scheme"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type PersistenceConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	DbName   string `json:"dbname"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type RuleConfig struct {
	Action      *RuleAction `json:"action"`
	EntityId    *[]string   `json:"entity_id"`
	DeviceId    *[]string   `json:"device_id"`
	Domain      *[]string   `json:"domain"`
	StateClass  *[]string   `json:"state_class"`
	DeviceName  *[]string   `json:"device_name"`
	DeviceClass *[]string   `json:"device_class"`
}

type RulesConfig []*RuleConfig

type RuleAction string

const (
	RuleActionAccept RuleAction = "accept"
	RuleActionReject RuleAction = "reject"
)

func LoadConfigFromFile(filename string) (*Config, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("unable to open config file: %w", err)
	}
	defer file.Close()

	return LoadConfigFromReader(file)
}

func LoadConfigFromString(s string) (*Config, error) {
	return LoadConfigFromReader(strings.NewReader(s))
}

func LoadConfigFromReader(r io.Reader) (*Config, error) {
	var config Config
	decoder := json.NewDecoder(r)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&config); err != nil {
		return nil, fmt.Errorf("unable to parse config: %w", err)
	}

	if err := validate(config); err != nil {
		return nil, fmt.Errorf("unable to validate rules: %w", err)
	}

	return &config, nil
}

func validate(config Config) error {
	rules := config.Rules
	for _, rule := range rules {
		if rule.Action == nil {
			return fmt.Errorf("rule missing action")
		}
		if *rule.Action != RuleActionAccept &&
			*rule.Action != RuleActionReject {
			return fmt.Errorf("invalid rule action '%s'", *rule.Action)
		}
	}
	return nil
}
