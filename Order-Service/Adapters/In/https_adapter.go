package InputAdapters

import (
	DomainObjects "Order-Service/Application/Domain/Domain-Objects"
	Services "Order-Service/Application/Domain/Services"
	InputPorts "Order-Service/Application/Ports/In"
	MyLogger "Order-Service/helpers/Logger"
	"errors"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type HTTPSAdapter struct {
	forCreatingNewOrder InputPorts.ForCreatingNewOrder
	logger              MyLogger.LoggerI
}

type jsonResponse struct {
	IsHasError bool   `json:"is_has_error"`
	Message    string `json:"message"`
	Data       any    `json:"data,omitempty"`
}

func NewHTTPSAdapter(forCreatingNewOrder InputPorts.ForCreatingNewOrder, logger MyLogger.LoggerI) *HTTPSAdapter {
	if forCreatingNewOrder == nil {
		log.Panic("ForCreatingNewOrder is not provided")
	}
	if logger == nil {
		log.Panic("Logger is not provided")
	}
	return &HTTPSAdapter{forCreatingNewOrder: forCreatingNewOrder, logger: logger}
}

func (a *HTTPSAdapter) Routes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(middleware.Heartbeat("/ping"))
	r.Post("/orders", a.createOrder)
	return r
}

func (a *HTTPSAdapter) createOrder(w http.ResponseWriter, r *http.Request) {
	var request struct {
		CustomerID int64 `json:"customer_id"`
		ProductID  int64 `json:"product_id"`
		Quantity   int32 `json:"quantity"`
	}
	if err := a.readJSON(w, r, &request); err != nil {
		a.errorJSON(w, errors.New("Request must be valid JSON with Content-Type application/json"), http.StatusBadRequest)
		return
	}

	created, err := a.forCreatingNewOrder.CreateOrder(r.Context(), DomainObjects.Order{
		CustomerID: request.CustomerID,
		ProductID:  request.ProductID,
		Quantity:   request.Quantity,
	})
	if errors.As(err, new(*Services.ValidationError)) {
		a.errorJSON(w, err, http.StatusBadRequest)
		return
	}
	if err != nil {
		a.errorJSON(w, errors.New("Something went wrong, please try again later"), http.StatusInternalServerError)
		return
	}

	// 202: the order is accepted, but the saga is not finished yet
	resp := jsonResponse{Message: "Order is being processed", Data: created}
	if err := a.writeJSON(w, resp, http.StatusAccepted); err != nil {
		a.logger.PrintError(err.Error(), map[string]string{"location": "HTTPSAdapter.createOrder()"})
	}
}
