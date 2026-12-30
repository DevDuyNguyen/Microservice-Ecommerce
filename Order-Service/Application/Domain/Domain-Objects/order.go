package domainobjects

type Order struct {
	ID         int64       `json:"id"`
	CustomerID int64       `json:"customer_id"`
	ProductID  int64       `json:"product_id"`
	Quantity   int32       `json:"quantity"`
	Amount     int64       `json:"amount"`
	Status     OrderStatus `json:"status"`
}

type OrderSagaPayload struct {
	SagaID     string `json:"saga_id"`
	OrderID    int64  `json:"order_id"`
	CustomerID int64  `json:"customer_id"`
	ProductID  int64  `json:"product_id"`
	Quantity   int32  `json:"quantity"`
	Amount     int64  `json:"amount"`
}
