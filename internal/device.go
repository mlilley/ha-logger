package internal

type Device struct {
	Id       string
	Name     string
	Entities map[string]*Entity
}
