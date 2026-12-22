package OutputPorts

type EventMessage struct {
	ID        int
	Message   string
	EventType string
}

type ForPublisingCommandMessage interface {
	PublishMessage(message EventMessage) (bool, error)
}