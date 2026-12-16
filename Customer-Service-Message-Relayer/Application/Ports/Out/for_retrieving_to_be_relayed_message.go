package OutputPorts

type ForRetrievingToBeRelayedMessage interface {
	RetrieveNMessageForRelaying() ([]CommandMessage, error)
	RemoveCommandMessageByID(id int) error
}