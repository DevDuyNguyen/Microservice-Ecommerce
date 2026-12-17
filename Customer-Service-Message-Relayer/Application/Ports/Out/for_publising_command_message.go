package OutputPorts

type CommandMessage struct {
	ID      int
	Message string
	// PublisherExchangeName string
	// MessagingRoutingKey   string
}

type ForPublisingCommandMessage interface {
	PublishCommandForCustomerAccountEmailVerification(command CommandMessage) (bool, error)
}