package InputAdapters

import (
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
	"time"

	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
)

//[NOT DONE: not serving HTTPS yet, need to understand TLS first]
type HTTPSAdapter struct {
	logger MyLogger.LoggerI
	forHandlingOutsideRequest InputPorts.ForHandlingOutsideRequest
}

// All responses back to the client must be json and must follow this format
type jsonResponse struct{
	IsHasError bool `json:"is_has_error"`
	Message string `json:"message"`
	Data any `json:"data,omitempty"`
}

func NewNewHTTPSAdapter(
logger MyLogger.LoggerI,
forHandlingOutsideRequest InputPorts.ForHandlingOutsideRequest) (*HTTPSAdapter){
	if logger==nil{
		log.Panic("Logger is not provided")
	}
	if forHandlingOutsideRequest==nil{
		log.Panic("ForHandlingOutsideRequest is not provided")
	}
	
	return &HTTPSAdapter{
		logger: logger,
		forHandlingOutsideRequest: forHandlingOutsideRequest,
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
	r.Get("/test-jwt", a.TestJWT)

	r.Group(func(r chi.Router) {
		r.Use(a.authenticateAndCreateIdentityHeader)
		r.Get("/customer/{id}", a.getCustomerAccount)
	})

	return r
}


type loginInfo struct{
	Email string `json:"email"`
	Password string `json:"password"`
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

	signed_jwt, err:=a.forHandlingOutsideRequest.CustomerLogin(login_info.Email, login_info.Password)
	if err!=nil{
		if errors.Is(err,InputPorts.ErrSomethingWentWrongInInPutPortExecution){
			a.errorJSON(w,ErrSomethingWentWrong, http.StatusInternalServerError)
		} else if errors.Is(err, InputPorts.ErrServiceIsCurrentlyUnavailable){
			a.errorJSON(w, InputPorts.ErrServiceIsCurrentlyUnavailable, http.StatusInternalServerError)
		} else if errors.Is(err, InputPorts.ErrIncorrectLogin){
			a.errorJSON(w, err, http.StatusBadRequest)
		} else{
			log.Panic("Unknow error: %v", err)
		}
		return
	}

	resp:=jsonResponse{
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

	identity,err:=a.forHandlingOutsideRequest.CheckJWTLoginToken((*cookie).Value)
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

		identity,err:=a.forHandlingOutsideRequest.CheckJWTLoginToken((*cookie).Value)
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

		r.Header.Add(os.Getenv("PROPAGATED_IDENTITY_HEADER"), string(text_identity))
		next.ServeHTTP(w, r)
	})
}

func (a *HTTPSAdapter) getCustomerAccount(w http.ResponseWriter, r *http.Request){
	target_customer_id:=chi.URLParam(r,"id")
	if target_customer_id==""{
		a.errorJSON(w, errors.New("Customer id is not provided"), http.StatusBadRequest)
		return
	}

	client := &http.Client{Timeout: 10 * time.Second}

	endpoint:=fmt.Sprintf("%s/customer/%s",os.Getenv("CUSTOMER_SERVICE"), target_customer_id)
	req, err := http.NewRequest(
		http.MethodGet, 
		endpoint, 
		nil,
	)
    if err != nil {
        a.logger.PrintError(err.Error(), nil)
		a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
		return
    }
    req.Header.Set("Content-Type", "application/json")
	req.Header.Set(os.Getenv("PROPAGATED_IDENTITY_HEADER"), r.Header.Get(os.Getenv("PROPAGATED_IDENTITY_HEADER")))

	resp, err := client.Do(req)
    if err != nil {
        a.logger.PrintError(err.Error(), nil)
		a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
		return
    }
    defer resp.Body.Close()

	// if resp.StatusCode!=http.StatusOK{
	// 	a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
	// 	return
	// }

	customer_account,err:=io.ReadAll(resp.Body)
	if err != nil {
        a.logger.PrintError(err.Error(), nil)
		a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
		return
    }

	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(resp.StatusCode)
	w.Write(customer_account)
}