package internal

type DiscoveredEntity struct {
	Topic   string
	Payload interface{}
	Outcome string
	Entity  *Entity
}
