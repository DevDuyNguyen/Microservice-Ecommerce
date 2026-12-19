package InputAdapters

import (
	DomainObjects "Employee-Service/Application/Domain/Domain-Objects"
	"Employee-Service/Application/Domain/Services"
	InputForts "Employee-Service/Application/Ports/In"
	MyLogger "Employee-Service/helpers/Logger"
	"errors"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

// [NOT DONE: not serving HTTPS yet]
type HTTPSAdapter struct {
	forCreatingNewEmployee InputForts.ForCreatingNewEmployee
	logger                 MyLogger.LoggerI
}

// All responses back to the client must be json and must follow this format
type jsonResponse struct {
	IsHasError bool   `json:"is_has_error"`
	Message    string `json:"message"`
	Data       any    `json:"data,omitempty"`
}

func NewHTTPSAdapter(forCreatingNewEmployee InputForts.ForCreatingNewEmployee, logger MyLogger.LoggerI) (*HTTPSAdapter, error) {
	if forCreatingNewEmployee == nil {
		log.Panic("ForCreatingNewEmployee is not provided")
	}
	if logger == nil {
		log.Panic("Logger is not provided")
	}

	return &HTTPSAdapter{
		forCreatingNewEmployee: forCreatingNewEmployee,
		logger:                 logger,
	}, nil
}

func (a *HTTPSAdapter) Routes() http.Handler {
	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{os.Getenv("ACCESS_CONTROL_ALLOW_ORIGIN")},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		AllowCredentials: false,
		MaxAge:           300,
	}))
	r.Use(middleware.Recoverer)
	r.Use(middleware.Heartbeat("/ping"))

	r.Post("/employee", a.createEmployee)

	return r
}

func (a *HTTPSAdapter) createEmployee(w http.ResponseWriter, r *http.Request) {
	var employee_info DomainObjects.Employee
	err := a.readJSON(w, r, &employee_info)
	if err != nil {
		if errors.Is(err, ErrContentTypeIsNotJSON) {
			a.errorJSON(w, errors.New("Content-Type must be application/json"), http.StatusBadRequest)
		} else {
			a.errorJSON(w, errors.New("Request body is not valid JSON"), http.StatusBadRequest)
		}
		return
	}

	created, err := a.forCreatingNewEmployee.CreateEmployee(r.Context(), employee_info)
	if err == nil {
		resp := jsonResponse{
			IsHasError: false,
			Message:    "Employee is created",
			Data:       created,
		}
		if err1 := a.writeJSON(w, resp, http.StatusCreated); err1 != nil {
			a.logger.PrintError(err1.Error(), map[string]string{"location": "HTTPSAdapter.createEmployee()"})
		}
		return
	}

	if errors.As(err, new(*Services.ValidationError)) {
		a.errorJSON(w, err, http.StatusBadRequest)
		return
	}
	if !errors.Is(err, Services.ErrSomethingWentWrong) {
		a.logger.PrintError(err.Error(), map[string]string{"location": "HTTPSAdapter.createEmployee()"})
	}
	a.errorJSON(w, errors.New("Something went wrong, please try again later"), http.StatusInternalServerError)
}
