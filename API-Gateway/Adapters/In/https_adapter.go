package InputAdapters

import (
	DomainObjects "API-Gateway/Application/Domain-Objects"
	InputPorts "API-Gateway/Ports/In"
	OutputPorts "API-Gateway/Ports/Out"
	MyLogger "API-Gateway/helpers/Logger"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
)

//[NOT DONE: not serving HTTPS yet, need to understand TLS first]
type HTTPSAdapter struct {
	logger MyLogger.LoggerI
	forHandlingCustomerServiceRequest InputPorts.ForHandlingCustomerServiceRequest
}

// All responses back to the client must be json and must follow this format
type jsonResponse [T any] struct{
	IsHasError bool `json:"is_has_error"`
	Message string `json:"message"`
	Data T `json:"data,omitempty"`
}

func NewNewHTTPSAdapter(
logger MyLogger.LoggerI,
forHandlingCustomerServiceRequest InputPorts.ForHandlingCustomerServiceRequest) (*HTTPSAdapter){
	if logger==nil{
		log.Panic("Logger is not provided")
	}
	if forHandlingCustomerServiceRequest==nil{
		log.Panic("ForHandlingCustomerServiceRequest is not provided")
	}
	
	return &HTTPSAdapter{
		logger: logger,
		forHandlingCustomerServiceRequest: forHandlingCustomerServiceRequest,
	}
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
	r.Post("/customer-login", a.CustomerLogin)
	r.Post("/forgot-password", a.forgotPassword)
	r.Post("/reset-password", a.resetPassword)
	r.Get("/test-jwt", a.TestJWT)

	r.Group(func(r chi.Router) {
		r.Use(a.authenticateAndCreateIdentityHeader)
		r.Get("/me", a.getCurrentCustomer)
		r.Get("/customer/{id}", a.getCustomerAccount)
		r.Patch("/customer/{id}", a.updateCustomerAccount)
		r.Patch("/customer/password/{id}", a.updateCustomerPassword)
	})

	return r
}


type loginInfo struct{
	Email string `json:"email"`
	Password string `json:"password"`
}

type currentCustomer struct{
	DomainObjects.FullCustomer
	Role OutputPorts.Roles `json:"role"`
}

func(a *HTTPSAdapter)getCurrentCustomer(w http.ResponseWriter,r *http.Request){
	var identity OutputPorts.Identity
	raw_identity := r.Header.Get(os.Getenv("PROPAGATED_IDENTITY_HEADER"))
	err := json.Unmarshal([]byte(raw_identity),&identity)
	if err != nil{
		a.logger.PrintError(fmt.Sprintf("Wrong identity format: %s", raw_identity), nil)
		a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
		return
	}
	customer,err := a.forHandlingCustomerServiceRequest.ViewingCustomerAccount(identity.ID,identity)
	if err!=nil{
		if errors.Is(err, InputPorts.ErrUnAuthorized){
			a.errorJSON(w, err, http.StatusUnauthorized)
		} else if errors.Is(err, InputPorts.ErrServiceIsCurrentlyUnavailable){
			a.errorJSON(w, err, http.StatusInternalServerError)
		} else{
			a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
		}
		return
	}

	a.writeJSON(w, jsonResponse[currentCustomer]{
		IsHasError: false,
		Data: currentCustomer{FullCustomer: customer, Role: identity.Role},
	}, http.StatusOK)
}	

func (a *HTTPSAdapter) CustomerLogin(w http.ResponseWriter, r *http.Request){
	login_info:= loginInfo{}

	err:=a.readJSON(w, r, &login_info)
	if err!=nil{
		if errors.Is(err, ErrContentTypeIsNotJSON){
			a.errorJSON(w, err, http.StatusBadRequest)
		}
		return
	}

	signed_jwt, err:=a.forHandlingCustomerServiceRequest.CustomerLogin(login_info.Email, login_info.Password)
	if err!=nil{
		if errors.Is(err,InputPorts.ErrSomethingWentWrongInInPutPortExecution){
			a.errorJSON(w,ErrSomethingWentWrong, http.StatusInternalServerError)
		} else if errors.Is(err, InputPorts.ErrServiceIsCurrentlyUnavailable){
			a.errorJSON(w, InputPorts.ErrServiceIsCurrentlyUnavailable, http.StatusInternalServerError)
		} else if errors.Is(err, InputPorts.ErrIncorrectLogin){
			a.errorJSON(w, err, http.StatusBadRequest)
		} else{
			log.Panicf("Unknow error: %v", err)
		}
		return
	}

	resp:=jsonResponse[any]{
		IsHasError: false,
		Message: "Login successfully",
	}	

	cookie_ttl, err:=strconv.Atoi(os.Getenv("JWT_TTL"))
	if err!=nil{
		a.errorJSON(w,ErrSomethingWentWrong, http.StatusInternalServerError)
	}
	cookie_ttl=cookie_ttl*60*60

	var is_secure bool
	if os.Getenv("ENVIRONMENT")=="production"{
		is_secure=true
	} else{
		is_secure=false
	}

	http.SetCookie(w, &http.Cookie{
		Name:     os.Getenv("JWT_TOKEN_NAME"),
        Value:    signed_jwt,
        Path:     "/",
        MaxAge:   cookie_ttl,  // relative expiry, in seconds
        HttpOnly: true,
        Secure:   is_secure,
        SameSite: http.SameSiteLaxMode,
	})

	a.writeJSON(w, resp, http.StatusOK)
}



func (a *HTTPSAdapter) forgotPassword(w http.ResponseWriter, r *http.Request){
	var json_req_body struct{
		Email string `json:"email"`
	}

	err:=a.readJSON(w, r, &json_req_body)
	if err!=nil{
		if errors.Is(err, ErrContentTypeIsNotJSON){
			a.errorJSON(w, err, http.StatusBadRequest)
		} else{
			a.errorJSON(w, errors.New("Invalid request body"), http.StatusBadRequest)
		}
		return
	}

	success_mess, err:=a.forHandlingCustomerServiceRequest.ForgotPassword(json_req_body.Email)
	if err!=nil{
		if errors.As(err, new(*InputPorts.ErrBadRequest)){
			a.errorJSON(w, err, http.StatusBadRequest)
		} else if errors.Is(err, InputPorts.ErrSomethingWentWrongInInPutPortExecution){
			a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
		} else if errors.Is(err, InputPorts.ErrServiceIsCurrentlyUnavailable){
			a.errorJSON(w, err, http.StatusInternalServerError)
		} else{
			log.Panicf("Unknown error: %v", err)
		}
		return
	}

	resp:=jsonResponse[any]{
		IsHasError: false,
		Message: success_mess,
	}

	a.writeJSON(w, resp, http.StatusOK)
}

func (a *HTTPSAdapter) resetPassword(w http.ResponseWriter, r *http.Request){
	var json_req_body struct{
		CustomerID int64 `json:"customer_id"`
		NewPassword string `json:"new_password"`
		ConfirmedPassword string `json:"confirmed_password"`
		ResetToken string `json:"reset_token"`
	}

	err:=a.readJSON(w, r, &json_req_body)
	if err!=nil{
		if errors.Is(err, ErrContentTypeIsNotJSON){
			a.errorJSON(w, err, http.StatusBadRequest)
		} else{
			a.errorJSON(w, errors.New("Invalid request body"), http.StatusBadRequest)
		}
		return
	}

	success_mess, err:=a.forHandlingCustomerServiceRequest.ResetPassword(json_req_body.CustomerID, json_req_body.NewPassword, json_req_body.ConfirmedPassword, json_req_body.ResetToken)
	if err!=nil{
		if errors.As(err, new(*InputPorts.ErrBadRequest)){
			a.errorJSON(w, err, http.StatusBadRequest)
		} else if errors.Is(err, InputPorts.ErrSomethingWentWrongInInPutPortExecution){
			a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
		} else if errors.Is(err, InputPorts.ErrServiceIsCurrentlyUnavailable){
			a.errorJSON(w, err, http.StatusInternalServerError)
		} else{
			log.Panicf("Unknown error: %v", err)
		}
		return
	}

	resp:=jsonResponse[any]{
		IsHasError: false,
		Message: success_mess,
	}

	a.writeJSON(w, resp, http.StatusOK)
}

func (a *HTTPSAdapter) ExtractJWTCookie(w http.ResponseWriter, r *http.Request) (*http.Cookie, error){
	return r.Cookie(os.Getenv("JWT_TOKEN_NAME"))
}

func (a *HTTPSAdapter) TestJWT(w http.ResponseWriter, r *http.Request){
	cookie, err:=a.ExtractJWTCookie(w,r)
	if err != nil {
		if errors.Is(err, http.ErrNoCookie) {
			a.errorJSON(w, errors.New("You are not logged in"), http.StatusUnauthorized)
		} else{
			log.Panicf("Unknow error: %v", err)
		}
		return
	}

	identity,err:=a.forHandlingCustomerServiceRequest.CheckJWTLoginToken((*cookie).Value)
	if err!=nil{
		if errors.Is(err, InputPorts.ErrSomethingWentWrongInInPutPortExecution){
			a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
		} else if errors.Is(err, OutputPorts.ErrInvalidJWTLoginToken){
			a.errorJSON(w, errors.New("Invalid login cookie"), http.StatusUnauthorized)
		} else{
			log.Panicf("Unknow error: %v", err)
		}
		return
	}

	a.writeJSON(w, identity, http.StatusOK)
}

func (a *HTTPSAdapter) authenticateAndCreateIdentityHeader(next http.Handler) http.Handler{
	return http.HandlerFunc( func(w http.ResponseWriter, r *http.Request){
		cookie, err:=a.ExtractJWTCookie(w,r)
		if err != nil {
			if errors.Is(err, http.ErrNoCookie) {
				a.errorJSON(w, errors.New("You are not logged in"), http.StatusUnauthorized)
			} else{
				log.Panicf("Unknow error: %v", err)
			}
			return
		}

		identity,err:=a.forHandlingCustomerServiceRequest.CheckJWTLoginToken((*cookie).Value)
		if err!=nil{
			if errors.Is(err, InputPorts.ErrSomethingWentWrongInInPutPortExecution){
				a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
			} else if errors.Is(err, OutputPorts.ErrInvalidJWTLoginToken){
				a.errorJSON(w, errors.New("Invalid login cookie"), http.StatusUnauthorized)
			} else{
				log.Panicf("Unknow error: %v", err)
			}
			return
		}

		text_identity,err:=json.Marshal(identity)
		if err!=nil{
			a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
			return 
		}

		r.Header.Set(os.Getenv("PROPAGATED_IDENTITY_HEADER"), string(text_identity))
		next.ServeHTTP(w, r)
	})
}

func (a *HTTPSAdapter) getCustomerAccount(w http.ResponseWriter, r *http.Request){
	raw_customer_id:=chi.URLParam(r,"id")
	if raw_customer_id==""{
		a.errorJSON(w, errors.New("Customer id is not provided"), http.StatusBadRequest)
		return
	}

	customer_id, err:= strconv.ParseInt(raw_customer_id, 10, 64)
	if err!=nil{
		a.errorJSON(w, fmt.Errorf("Customer id %s is not valid", raw_customer_id), http.StatusBadRequest)
		return
	}

	var identity OutputPorts.Identity
	raw_identity:= r.Header.Get(os.Getenv("PROPAGATED_IDENTITY_HEADER"))
	err=json.Unmarshal([]byte(raw_identity), &identity)
	if err!=nil{
		a.logger.PrintError(fmt.Sprintf("Wrong identity format: %s", raw_identity), nil)
		a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
		return
	}

	customer,err:= a.forHandlingCustomerServiceRequest.ViewingCustomerAccount(customer_id, identity)
	if err!=nil{
		if errors.Is(err,InputPorts.ErrSomethingWentWrongInInPutPortExecution){
			a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
		} else if errors.Is(err, InputPorts.ErrServiceIsCurrentlyUnavailable){
			a.errorJSON(w, err, http.StatusInternalServerError)
		} else if errors.Is(err, InputPorts.ErrUnAuthorized){
			a.errorJSON(w, err, http.StatusUnauthorized)
		}
		return
	}

	resp:=jsonResponse[DomainObjects.FullCustomer]{
		IsHasError: false,
		Data: customer,
	}
	a.writeJSON(w, resp, http.StatusOK)
}

func (a *HTTPSAdapter) updateCustomerAccount(w http.ResponseWriter, r *http.Request){
	raw_customer_id:=chi.URLParam(r,"id")
	if raw_customer_id==""{
		a.errorJSON(w, errors.New("Customer id is not provided"), http.StatusBadRequest)
		return
	}

	customer_id, err:= strconv.ParseInt(raw_customer_id, 10, 64)
	if err!=nil{
		a.errorJSON(w, fmt.Errorf("Customer id %s is not valid", raw_customer_id), http.StatusBadRequest)
		return
	}

	var identity OutputPorts.Identity
	raw_identity:= r.Header.Get(os.Getenv("PROPAGATED_IDENTITY_HEADER"))
	err=json.Unmarshal([]byte(raw_identity), &identity)
	if err!=nil{
		a.logger.PrintError(fmt.Sprintf("Wrong identity format: %s", raw_identity), nil)
		a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
		return
	}

	raw_req_body, err := io.ReadAll(r.Body)
    if err != nil {
        a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
        return
    }

	var json_req_body struct{
		Name string `json:"name"`
		PhysicalAddress string `json:"physical_address"`
	}
	err=json.Unmarshal(raw_req_body, &json_req_body)
	if err != nil {
        a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
        return
    }

	customer, err:=a.forHandlingCustomerServiceRequest.UpdatingCustomerAccount(identity, customer_id, json_req_body.Name, json_req_body.PhysicalAddress)
	if err!=nil{
		if 
		errors.Is(err, InputPorts.ErrSomethingWentWrongInInPutPortExecution)||
		errors.Is(err, InputPorts.ErrServiceIsCurrentlyUnavailable){
			a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
		} else if errors.As(err, new(*InputPorts.ErrBadRequest)){
			a.errorJSON(w, err, http.StatusBadRequest)
		} else{
			log.Panicf("Unknown error: %v", err)
		}
		return
	}

	a.writeJSON(w, customer, http.StatusOK)
}
func (a *HTTPSAdapter) updateCustomerPassword(w http.ResponseWriter, r *http.Request){
	raw_customer_id:=chi.URLParam(r,"id")
	if raw_customer_id==""{
		a.errorJSON(w, errors.New("Customer id is not provided"), http.StatusBadRequest)
		return
	}

	customer_id, err:= strconv.ParseInt(raw_customer_id, 10, 64)
	if err!=nil{
		a.errorJSON(w, fmt.Errorf("Customer id %s is not valid", raw_customer_id), http.StatusBadRequest)
		return
	}

	var identity OutputPorts.Identity
	raw_identity:= r.Header.Get(os.Getenv("PROPAGATED_IDENTITY_HEADER"))
	err=json.Unmarshal([]byte(raw_identity), &identity)
	if err!=nil{
		a.logger.PrintError(fmt.Sprintf("Wrong identity format: %s", raw_identity), nil)
		a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
		return
	}

	raw_req_body, err := io.ReadAll(r.Body)
    if err != nil {
        a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
        return
    }

	var json_req_body struct{
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}
	err=json.Unmarshal(raw_req_body, &json_req_body)
	if err != nil {
        a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
        return
    }

	success_mess,err:=a.forHandlingCustomerServiceRequest.UpdateCustomerPassword(identity, customer_id, json_req_body.OldPassword, json_req_body.NewPassword)
	if err!=nil{
		if errors.As(err, new(*InputPorts.ErrBadRequest)){
			a.errorJSON(w, err, http.StatusBadRequest)
		} else if errors.Is(err, InputPorts.ErrSomethingWentWrongInInPutPortExecution){
			a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
		} else if errors.Is(err, InputPorts.ErrUnAuthorized){
			a.errorJSON(w, err, http.StatusUnauthorized)
		} else if errors.Is(err, InputPorts.ErrServiceIsCurrentlyUnavailable){
			a.errorJSON(w, err, http.StatusInternalServerError)
		} else{
			log.Panicf("Unknown error: %v", err)
		}
		return
	}

	resp:=jsonResponse[any]{
		IsHasError: false,
		Message: success_mess,
	}

	a.writeJSON(w, resp, http.StatusOK)
}

