package InputAdapters

import (
	OutputAdapters "Customer-Service/Adapters/Out"
	DomainObjects "Customer-Service/Application/Domain/Domain-Objects"
	"Customer-Service/Application/Domain/Services"
	InputForts "Customer-Service/Application/Ports/In"
	MyLogger "Customer-Service/helpers/Logger"
	"errors"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

//[NOT DONE: not serving HTTPS yet, need to understand TLS first]
type HTTPSAdapter struct {
	forCreatingNewCustomerAccount InputForts.ForCreatingNewCustomerAccount
	logger MyLogger.LoggerI
}

// All responses back to the client must be json and must follow this format
type jsonResponse struct{
	IsHasError bool `json:"is_has_error"`
	Message string `json:"message"`
	Data string `json:"data,omitempty"`
}

func NewHTTPSAdapter(forCreatingNewCustomerAccount InputForts.ForCreatingNewCustomerAccount, logger MyLogger.LoggerI) (*HTTPSAdapter, error){
	if forCreatingNewCustomerAccount==nil{
		log.Panic("ForCreatingNewCustomerAccount is not provided")
	}
	if logger==nil{
		log.Panic("Logger is not provided")
	}
	
	return &HTTPSAdapter{
		forCreatingNewCustomerAccount:forCreatingNewCustomerAccount,
		logger: logger,
	}, nil
}

func (a *HTTPSAdapter) Routes() (http.Handler){
	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{os.Getenv("ACCESS_CONTROL_ALLOW_ORIGIN")}, // Use this to allow specific origin hosts
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		AllowCredentials: false,
		MaxAge:           300, // Maximum value not ignored by any of major browsers
	}))

	r.Use(middleware.Heartbeat("/ping"))

	r.Post("/customer-account",a.createCustomerAccount)

	return r
}

func (a *HTTPSAdapter) createCustomerAccount(w http.ResponseWriter, r *http.Request){
	var customer_account_info DomainObjects.Customer
	err:=a.readJSON(w, r, &customer_account_info)
	if err!=nil{
		if errors.Is(err, ErrContentTypeIsNotJSON){
			a.errorJSON(w, errors.New("Content-Type must be application/json"), http.StatusBadRequest)
			return
		} else{
			log.Panicf("Unknow error: %v", err)
		}
	}

	err=a.forCreatingNewCustomerAccount.CustomerRegistration(customer_account_info)
	if err==nil{
		resp:=jsonResponse{
			IsHasError: false,
			Message: "Customer account is created, please check your email for activation link",
		}
		err1:=a.writeJSON(w, resp, http.StatusOK, http.Header{"Content-Type":{"application/json"}})
		if err1!=nil{
			log.Panicf("Unknown error: %v", err1)
		}
	} else if errors.As(err, new(*Services.ServiceNotAvailableError)){
		a.errorJSON(w, errors.New("This service is currently unavailable, please try again later"), http.StatusInternalServerError)
	} else if errors.Is(err, OutputAdapters.ErrSomethingWentWrong){
		a.errorJSON(w, err, http.StatusInternalServerError)
	} else if errors.As(err, new(*Services.ValidationError)){
		a.errorJSON(w, err, http.StatusBadRequest)
	} else{
		a.logger.PrintError(err.Error(), map[string]string{"location":"HTTPSAdapter.createCustomerAccount()"})	
	}
}


