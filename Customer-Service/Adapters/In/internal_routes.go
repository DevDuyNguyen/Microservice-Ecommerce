package InputAdapters

import (
	InputForts "Customer-Service/Application/Ports/In"
	OutputForts "Customer-Service/Application/Ports/Out"
	"errors"
	"log"
	"net/http"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/go-chi/chi/v5"
)

type LoginInfo struct{
	Email string `json:"email"`
	Password string `json:"password"`
}


func (a *HTTPSAdapter) InternalRoutes() http.Handler{
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(a.onlyAPIGateway)
	r.Post("/check-login",a.checkLogin)
	return r
}

func (a *HTTPSAdapter) checkLogin(w http.ResponseWriter, r *http.Request){
	login_info:=LoginInfo{}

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
		resp.Data=CheckLoginData{
			IsMatched:true, 
			CustomerID: customer_id,
		}
	} else{
		resp.Data=CheckLoginData{
			IsMatched:false, 
			CustomerID: -1,
		}
	}

	a.writeJSON(w, resp, http.StatusOK)
}