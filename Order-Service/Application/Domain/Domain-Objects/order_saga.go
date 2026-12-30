package domainobjects

type OrderStatus string

const (
	OrderPending   OrderStatus = "PENDING"
	OrderConfirmed OrderStatus = "CONFIRMED"
	OrderRejected  OrderStatus = "REJECTED"
)

type SagaState string

const (
	SagaReservingStock  SagaState = "RESERVING_STOCK"
	SagaChargingPayment SagaState = "CHARGING_PAYMENT"
	SagaReleasingStock  SagaState = "RELEASING_STOCK"
	SagaCompleted       SagaState = "COMPLETED"
	SagaRejected        SagaState = "REJECTED"
)

type SagaEvent string

const (
	StockReserved   SagaEvent = "StockReserved"
	StockRejected   SagaEvent = "StockRejected"
	StockReleased   SagaEvent = "StockReleased"
	PaymentCharged  SagaEvent = "PaymentCharged"
	PaymentDeclined SagaEvent = "PaymentDeclined"
)

type SagaCommand string

const (
	NoCommand     SagaCommand = ""
	ReserveStock  SagaCommand = "stock.reserve"
	ReleaseStock  SagaCommand = "stock.release"
	ChargePayment SagaCommand = "payment.charge"
)

// SagaTransition: what to do after receiving a reply
type SagaTransition struct {
	NextState   SagaState
	Command     SagaCommand // NoCommand = nothing to send
	OrderStatus OrderStatus // status of the order after this step
}

// OrderSagaReply: body of every reply sent back to the orchestrator
type OrderSagaReply struct {
	SagaID string    `json:"saga_id"`
	Event  SagaEvent `json:"event"`
}
