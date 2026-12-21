package InputAdapters

import (
	DomainObjects "Customer-Service/Application/Domain/Domain-Objects"
	InputForts "Customer-Service/Application/Ports/In"
	OutputForts "Customer-Service/Application/Ports/Out"
	MyLogger "Customer-Service/helpers/Logger"
	"encoding/json"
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
	forCustomerLogin InputForts.ForCustomerLogin
}

// All responses back to the client must be json and must follow this format
type jsonResponse struct{
	IsHasError bool `json:"is_has_error"`
	Message string `json:"message"`
	Data any `json:"data,omitempty"`
}

func NewHTTPSAdapter(
	forCreatingNewCustomerAccount InputForts.ForCreatingNewCustomerAccount, 
	logger MyLogger.LoggerI,
	forCustomerLogin InputForts.ForCustomerLogin) (*HTTPSAdapter, error){
	if forCreatingNewCustomerAccount==nil{
		log.Panic("ForCreatingNewCustomerAccount is not provided")
	}
	if logger==nil{
		log.Panic("Logger is not provided")
	}
	if forCustomerLogin==nil{
		log.Panic("ForCustomerLogin is not provided")
	}
	
	return &HTTPSAdapter{
		forCreatingNewCustomerAccount:forCreatingNewCustomerAccount,
		logger: logger,
		forCustomerLogin: forCustomerLogin,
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
	r.Post("/customer-account-activation/{email}/{token}", a.activateCustomerAccount)
	r.Post("/check-login", a.checkLogin)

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
	} else if errors.As(err, new(*InputForts.ServiceNotAvailableError)){
		a.errorJSON(w, errors.New("This service is currently unavailable, please try again later"), http.StatusInternalServerError)
	} else if errors.Is(err, InputForts.ErrSomethingWentWrongInInPutPortExecution){
		a.errorJSON(w, err, http.StatusInternalServerError)
	} else if errors.As(err, new(*InputForts.ValidationError)){
		a.errorJSON(w, err, http.StatusBadRequest)
	} else{
		log.Panicf("Unknown error: %v", err)
	}
}

func (a *HTTPSAdapter) activateCustomerAccount(w http.ResponseWriter, r *http.Request){
	customer_email:=chi.URLParam(r, "email")
	verification_token:=chi.URLParam(r,"token")

	customer_info, err:=a.forCreatingNewCustomerAccount.CustomerAccountActivation(customer_email, verification_token)
	if err!=nil{
		if errors.Is(err, OutputForts.ErrNoMatchingCustomerAccount){
			a.errorJSON(w, err, http.StatusBadRequest)
		} else if errors.Is(err,OutputForts.ErrSomethingWentWrongInOutputPortExecution){
			a.errorJSON(w, errors.New("Something went wrong"), http.StatusInternalServerError)
		} else if errors.Is(err, InputForts.ErrAccountStateIsNotUnActivated){
			a.errorJSON(w, err, http.StatusBadRequest)
		} else if errors.Is(err, OutputForts.ErrAccountDoesNotHaveVerificationToken){
			a.errorJSON(w, err, http.StatusBadRequest)
		} else if errors.Is(err, OutputForts.ErrVerificationTokenExpired){
			a.errorJSON(w, err, http.StatusBadRequest)
		} else if errors.Is(err, InputForts.ErrVerificationTokenDoesNotMatch){
			a.errorJSON(w, err, http.StatusBadRequest)
		} else if errors.Is(err, OutputForts.ErrNoMatchingCustomerAccount){
			a.errorJSON(w, err, http.StatusBadRequest)
		} else{
			log.Panicf("Unknown error: %v", err)
		}
		return
	}

	customer_info_text, err:=json.Marshal(customer_info)
	if err!=nil{
		a.logger.PrintError(err.Error(), map[string]string{"location":"HTTPSAdapter.activateCustomerAccount()"})
		a.errorJSON(w, errors.New("Something went wrong"), http.StatusInternalServerError)
		return
	}

	res:=jsonResponse{
		IsHasError: false,
		Message: "Customer account is successfully activated",
		Data: string(customer_info_text),
	}
	a.writeJSON(w, res, http.StatusOK)
}

type checkLoginData struct{
	is_matched bool `json:"is_matched"`
	customer_id int64 `json:"customer_id"`
}
type loginInfo struct{
	Email string `json:"email"`
	Password string `json:"password"`
}
func (a *HTTPSAdapter) checkLogin(w http.ResponseWriter, r *http.Request){
	login_info:=loginInfo{}

	err:=a.readJSON(w, r, &login_info)
	if err!=nil{
		if errors.Is(err, ErrContentTypeIsNotJSON){
			a.errorJSON(w, errors.New("Content-Type must be application/json"), http.StatusBadRequest)
			return
		} else{
			log.Panicf("Unknow error: %v", err)
		}
	}

	is_matched, customer_id, err:= a.forCustomerLogin.CheckLogin(login_info.Email, login_info.Password)
	if err!=nil{
		if errors.Is(err, OutputForts.ErrNoMatchingCustomerAccount){
			a.errorJSON(w, err, http.StatusBadRequest)
		} else if errors.Is(err, OutputForts.ErrSomethingWentWrongInOutputPortExecution){
			a.errorJSON(w, errors.New("Something went wrong"), http.StatusInternalServerError)
		} else if errors.Is(err, InputForts.ErrAccountStateIsNotActive){
			a.errorJSON(w, err, http.StatusBadRequest)
		}else{
			log.Panicf("Unknown error: %v", err)
		}
		return
	}

	resp:=jsonResponse{
		IsHasError: false,
	}
	if is_matched{
		resp.Data=checkLoginData{
			is_matched:true, 
			customer_id: customer_id,
		}
	} else{
		resp.Data=checkLoginData{
			is_matched:false, 
			customer_id: -1,
		}
	}

	a.writeJSON(w, resp, http.StatusOK)
}

