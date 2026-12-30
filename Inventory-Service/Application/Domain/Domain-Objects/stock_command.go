package domainobjects

// SagaCommand: a request sent by the orchestrator (Order Service)
type SagaCommand string

const (
	ReserveStock SagaCommand = "stock.reserve"
	ReleaseStock SagaCommand = "stock.release" // compensation of stock.reserve
)

// SagaEvent: the answer to a command
type SagaEvent string

const (
	StockReserved SagaEvent = "StockReserved"
	StockRejected SagaEvent = "StockRejected"
	StockReleased SagaEvent = "StockReleased"
)

// StockCommand: the fields of the command message this service needs
type StockCommand struct {
	SagaID    string `json:"saga_id"`
	ProductID int64  `json:"product_id"`
	Quantity  int32  `json:"quantity"`
}

// OrderSagaReply: body of every reply sent back to the orchestrator
type OrderSagaReply struct {
	SagaID string    `json:"saga_id"`
	Event  SagaEvent `json:"event"`
}
