package internal

type Entity struct {
	Id     string `json:"id"`
	Domain string `json:"domain"`

	StateClass string `json:"StateClass"`
	StateTopic string `json:"StateTopic"`

	ValueTemplate  string         `json:"ValueTemplate"`
	ValueExtractor ValueExtractor `json:"-"`

	DeviceId    string `json:"DeviceId"`
	DeviceName  string `json:"DeviceName"`
	DeviceClass string `json:"DeviceClass"`
}
