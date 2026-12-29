package InputAdapters

import (
	MyLogger "API-GateWay-v2/Helpers/Logger"
	InputPorts "API-GateWay-v2/Ports/In"
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)



type HTTPSAdapter struct {
	logger MyLogger.LoggerI
	forHandlingOutsideRequest InputPorts.ForHandlingOutsideRequest
}

type loginInfo struct {
	Email string  `json:"email"`
	Password string `json:"password"`
}

func NewHTTPSAdapter(logger MyLogger.LoggerI,forHandlingOutsideRequest InputPorts.ForHandlingOutsideRequest) *HTTPSAdapter {
	if logger == nil{
		log.Panicf("Logger is not provided")
	}
	if forHandlingOutsideRequest == nil{
		log.Panicf("ForHandlingOutsideRequest is not provided")
	}
	return &HTTPSAdapter{logger: logger,forHandlingOutsideRequest: forHandlingOutsideRequest}
}

func (a *HTTPSAdapter) Routes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{os.Getenv("ACCESS_CONTROL_ALLOW_ORIGIN")},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Content-Type"},
		AllowCredentials: true, // lets the browser send the login cookie
		MaxAge:           300,
	}))
	r.Use(middleware.Heartbeat("/ping"))

	// public routes
	r.Post("/customer-login", a.customerLogin)

	// routes that require a logged-in customer
	r.Group(func(r chi.Router) {
		r.Use(a.requireCustomer)
		r.Get("/me", a.currentCustomer)
	})

	return r
}

func (a *HTTPSAdapter) customerLogin(w http.ResponseWriter,r *http.Request){
	var info loginInfo
	if err := a.readJSON(w,r,&info); err != nil {
		if errors.Is(err,ErrContentTypeIsNotJSON){
			a.errorJSON(w,err,http.StatusBadRequest)
		}else{
			a.errorJSON(w,ErrInvalidJSON,http.StatusBadRequest)
		}
	}

	token,err := a.forHandlingOutsideRequest.CustomerLogin(info.Email,info.Password)
	if err != nil{
		switch {
		case errors.Is(err, InputPorts.ErrIncorrectLogin):
			a.errorJSON(w, err, http.StatusUnauthorized)
		case errors.Is(err, InputPorts.ErrServiceIsCurrentlyUnavailable):
			a.errorJSON(w, err, http.StatusServiceUnavailable)
		case errors.Is(err, InputPorts.ErrSomethingWentWrongInInputPortExecution):
			a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
		default:
			log.Panicf("Unknown error: %v", err)
		}
		return
	}
	ttl_in_hours, err := strconv.Atoi(os.Getenv("JWT_TTL"))
	if err != nil {
		a.logger.PrintError(err.Error(), map[string]string{"location": "HTTPSAdapter.customerLogin()"})
		a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     os.Getenv("JWT_TOKEN_NAME"),
		Value:    token,
		Path:     "/",
		MaxAge:   ttl_in_hours * 60 * 60, // in seconds
		HttpOnly: true,
		Secure:   os.Getenv("ENVIRONMENT") == "production",
		SameSite: http.SameSiteLaxMode,
	})
	a.writeJSON(w, jsonResponse{Message: "Login successfully"}, http.StatusOK)
}

func (a *HTTPSAdapter) currentCustomer(w http.ResponseWriter, r *http.Request) {
	a.writeJSON(w, jsonResponse{
		Data: map[string]int64{"customer_id": customerIDFrom(r.Context())},
	}, http.StatusOK)
}