package OutputPorts

type ForRetrievingToBeRelayedMessage interface {
	RetrieveNMessageForRelaying(no_message_for_relaying int) ([]EventMessage, error)
	RemoveCommandMessageByID(id int)
}