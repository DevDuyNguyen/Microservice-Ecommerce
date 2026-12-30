package domainobjects

// SagaCommand: a request sent by the orchestrator (Order Service)
type SagaCommand string

const ChargePayment SagaCommand = "payment.charge"

// SagaEvent: the answer to a command
type SagaEvent string

const (
	PaymentCharged  SagaEvent = "PaymentCharged"
	PaymentDeclined SagaEvent = "PaymentDeclined"
)

type PaymentStatus string

const (
	Charged  PaymentStatus = "CHARGED"
	Declined PaymentStatus = "DECLINED"
)

// Event is the reply to send for a payment with this status
func (s PaymentStatus) Event() SagaEvent {
	if s == Charged {
		return PaymentCharged
	}
	return PaymentDeclined
}

// Payment: the JSON fields come from the command message, Status is decided by this service
type Payment struct {
	SagaID     string        `json:"saga_id"`
	OrderID    int64         `json:"order_id"`
	CustomerID int64         `json:"customer_id"`
	Amount     int64         `json:"amount"`
	Status     PaymentStatus `json:"-"`
}

// OrderSagaReply: body of every reply sent back to the orchestrator
type OrderSagaReply struct {
	SagaID string    `json:"saga_id"`
	Event  SagaEvent `json:"event"`
}
