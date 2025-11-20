package internal

import (
	"strconv"
	"testing"

	"github.com/mlilley/ha-logger/internal"
	"github.com/mlilley/ha-logger/internal/config"
	"github.com/mlilley/ha-logger/internal/rules"
)

var ruleAcceptTempSensor string = `{
	"rules": [{ 
		"action": "accept", 
		"domain": ["sensor"], 
		"state_class": ["measurement"], 
		"device_class": ["temperature"]
	}]}`

var ruleAcceptHumidSensor string = `{
	"rules": [{ 
		"action": "accept", 
		"domain": ["sensor"], 
		"state_class": ["measurement"], 
		"device_class": ["humidity"]
	}]}`

var ruleAcceptTempAndHumidSensor string = `{
	"rules": [{ 
		"action": "accept", 
		"domain": ["sensor"], 
		"state_class": ["measurement"], 
		"device_class": ["temperature", "humidity"]
	}]}`

var ruleAcceptTempSensorWithFallthroughReject string = `{
	"rules": [{
		"action": "accept",
		"device_class": ["temperature"]
	},{
		"action": "reject"
	}]}`

var ruleAcceptTempSensorWithFallthroughAccept string = `{
	"rules": [{
		"action": "accept",
		"device_class": ["temperature"]
	},{
		"action": "accept"
	}]}`

var ruleUnconditionalAccept string = `{
	"rules": [{ 
		"action": "accept"
	}]}`

var ruleUnconditionalReject string = `{
	"rules": [{ 
		"action": "reject" 
	}]}`

var tempSensor *internal.Entity = generateEntity(
	"office_temp_sensor_temperature",
	"sensor",
	"measurement",
	"zigbee2mqtt/office_temp_sensor",
	"{{ value_json.temperature }}",
	"0xf082c0fffe49a0f3",
	"office_temp_sensor",
	"temperature")

var humidSensor *internal.Entity = generateEntity(
	"office_temp_sensor_humidity",
	"sensor",
	"measurement",
	"zigbee2mqtt/office_temp_sensor",
	"{{ value_json.humidity }}",
	"0xf082c0fffe49a0f3",
	"office_temp_sensor",
	"humidity")

func TestRules(t *testing.T) {
	for i, tt := range []struct {
		inRule     string
		inEntity   *internal.Entity
		outAccepts bool
	}{
		{ruleAcceptTempSensor, tempSensor, true},
		{ruleAcceptHumidSensor, tempSensor, false},
		{ruleAcceptTempAndHumidSensor, tempSensor, true},
		{ruleAcceptTempSensor, humidSensor, false},
		{ruleAcceptHumidSensor, humidSensor, true},
		{ruleAcceptTempAndHumidSensor, humidSensor, true},
		{ruleUnconditionalAccept, tempSensor, true},
		{ruleUnconditionalAccept, humidSensor, true},
		{ruleUnconditionalReject, tempSensor, false},
		{ruleUnconditionalReject, humidSensor, false},
		{ruleAcceptTempSensorWithFallthroughReject, tempSensor, true},
		{ruleAcceptTempSensorWithFallthroughReject, humidSensor, false},
		{ruleAcceptTempSensorWithFallthroughAccept, tempSensor, true},
		{ruleAcceptTempSensorWithFallthroughAccept, humidSensor, true},
	} {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			cfg, err := config.LoadConfigFromString(tt.inRule)
			if err != nil {
				t.Errorf("%v", err)
			}
			ruleSvc := rules.NewRuleService(cfg)
			accepts := ruleSvc.Accepts(tt.inEntity)
			if accepts != tt.outAccepts {
				t.Errorf("got %t, wanted %t", accepts, tt.outAccepts)
			}
		})
	}
}

func generateEntity(entityId string, domain string, stateClass string, stateTopic string, valueTemplate string, deviceId string, deviceName string, deviceClass string) *internal.Entity {
	return &internal.Entity{
		Id:            entityId,
		Domain:        domain,
		StateClass:    stateClass,
		StateTopic:    stateTopic,
		ValueTemplate: valueTemplate,
		DeviceId:      deviceId,
		DeviceName:    deviceName,
		DeviceClass:   deviceClass,
	}
}
