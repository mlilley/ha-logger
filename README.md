# ha.mqtt.logger

Data Logger for home automation setups using Home Assistant and MQTT.

## Usage



$ ha.mqtt.



## Home Assistant Discovery

Entities announce themselves to Home Assistant by publishing retained-mode "discovery" messages to mqtt.

Entities correspond to individual sensors, switches etc, and many entities typically make up a device.  Entities come in various types (sensor, binary_sensor, switch, light, etc). Some entities emit state (temperature sensor, switch), and some do not. Some entities are virtual and exist to provide actions that can be invoked on a device (like a button entity for the reboot action of a zigbee controller).

Discovery messages specify, amongst other things, information about the sensor, the device it belongs to, and to which topic it publishes state updates. 

In the case of the SNZB-02D, each sensor specifies the same state-update topic.  State-update messages published to this topic contain the current value of all sensors for the device, and are published any time any one of the sensors change value (without specifying which sensor updated).

A consequence of this is that received state-updates (for a device) must be fanned out for each sensor, and the previous value of each sensor must be retained to determine whether to discard a given update as a duplicate of the last update for that sensor.  This avoids writing multiple consecutive redundant datapoints.

## Value_Format Templates

Home Asstant requires devices specify how data should be parsed out of their state-update messages, via the use of Jinja2 templates in the value_template of a device's discovery message.  Jinja2 is flexible enough to be a mini programming language in its own right. For example, a device may specify the last bit of the 5th property of the object 2 levels deep in a json blob, multipled by 6 and converted to a string, then split on commas.

Interpreting and executing Jinja2 templates, in Go, is not a problem I'm interested in solving right now. Consequently, support is provided for only limited forms of value_template values. Any device that uses an unsupported form will produce a warning and be ignored.

Supported forms:
1. `{{ value_json:<property-name> }}` - where `property-name` specifies a root-level property of a json object, the value of which will be taken as the update's value.
2. `{{ value }}` - indicates the entire contents of the state update's payload will be used as the update's value.


### State Emitting Entities

Not all discoverable entities are suitable for logging.  Some entities (ie: [buttons](https://developers.home-assistant.io/docs/core/entity/button)) are stateless, virtual entities that exist to trigger actions, like triggering a reset of a zigbee coordinator, and thus have no state to log.  

A reasonable indicator of whether an entity emits state is whether the discovery payload includes a "state_topic" property.


## Rules

To specify what the logger will listen to, you use the `rules` list property of the config file. 

Rules are applied in order from top to bottom, with behavior similar to iptables. If a given entity matches the conditions of the rule, then the rule's action is applied to either accept or reject the entity. If the entity does not match, or if no action is specified, then processing continues with the next rule. If processing exhausts all rules without an action being applied, the entity is rejected.

Rule conditions are comprised of zero or more of `entity_id`, `device_id`, `domain`, `state_class`, `device_name`, and `device_class`, with the condition matching if any of the listed values match the corresponding property of the entity. 

A rule with no conditions matches all entities, and a condition with an empty list matches none.

Example: Accept all temperature and humidity sensors
```
"rules": [
    {
        "action": "accept",
        "domain": ["sensor"],
        "state_class": ["measurement"],
        "device_class": ["temperature", "humidity"]
    }
]
```

Example: Accept everything except temperature sensors
```
"rules": [
    {
        "action": "reject"
        "domain": ["sensor"],
        "state_class": ["measurement"],
        "device_class": ["temperature"]
    },
    {
        "action": "accept"
    }
]
```
