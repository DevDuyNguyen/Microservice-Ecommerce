package OutputPorts

type ForRetrievingToBeRelayedMessage interface {
	RetrieveNMessageForRelaying(no_message_for_relaying int) ([]CommandMessage, error)
	RemoveCommandMessageByID(id int) error
}