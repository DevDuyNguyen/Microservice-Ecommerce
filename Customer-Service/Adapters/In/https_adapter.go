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
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

//[NOT DONE: not serving HTTPS yet, need to understand TLS first]
type HTTPSAdapter struct {
	forCreatingNewCustomerAccount InputForts.ForCreatingNewCustomerAccount
	logger MyLogger.LoggerI
	forCustomerLogin InputForts.ForCustomerLogin
	forManagingCustomerAccount InputForts.ForManagingCustomerAccount
	forResettingCustomerAccountPassword InputForts.ForResettingCustomerAccountPassword
}

// All responses back to the client must be json and must follow this format
type jsonResponse [T any] struct{
	IsHasError bool `json:"is_has_error"`
	Message string `json:"message"`
	Data T `json:"data,omitempty"`
}

func NewHTTPSAdapter(
	forCreatingNewCustomerAccount InputForts.ForCreatingNewCustomerAccount, 
	logger MyLogger.LoggerI,
	forCustomerLogin InputForts.ForCustomerLogin,
	forManagingCustomerAccount InputForts.ForManagingCustomerAccount,
	forResettingCustomerAccountPassword InputForts.ForResettingCustomerAccountPassword,
) (*HTTPSAdapter, error){
	if forCreatingNewCustomerAccount==nil{
		log.Panic("ForCreatingNewCustomerAccount is not provided")
	}
	if logger==nil{
		log.Panic("Logger is not provided")
	}
	if forCustomerLogin==nil{
		log.Panic("ForCustomerLogin is not provided")
	}
	if forManagingCustomerAccount==nil{
		log.Panic("ForManagingCustomerAccount is not provided")
	}
	if forResettingCustomerAccountPassword==nil{
		log.Panic("ForResettingCustomerAccountPassword is not provided")
	}
	
	return &HTTPSAdapter{
		forCreatingNewCustomerAccount:forCreatingNewCustomerAccount,
		logger: logger,
		forCustomerLogin: forCustomerLogin,
		forManagingCustomerAccount: forManagingCustomerAccount,
		forResettingCustomerAccountPassword: forResettingCustomerAccountPassword,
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
	r.Get("/customer/{id}", a.getCustomerAccount)
	r.Patch("/customer/{id}", a.updateCustomerAccount)
	r.Patch("/customer/password/{id}", a.updateCustomerPassword)
	r.Post("/forgot-password", a.forgotPassword)
	r.Post("/reset-password", a.resetPassword)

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
		resp:=jsonResponse[any]{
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

	// customer_info_text, err:=json.Marshal(customer_info)
	// if err!=nil{
	// 	a.logger.PrintError(err.Error(), map[string]string{"location":"HTTPSAdapter.activateCustomerAccount()"})
	// 	a.errorJSON(w, errors.New("Something went wrong"), http.StatusInternalServerError)
	// 	return
	// }

	res:=jsonResponse[DomainObjects.Customer]{
		IsHasError: false,
		Message: "Customer account is successfully activated",
		Data: customer_info,
	}
	a.writeJSON(w, res, http.StatusOK)
}

type CheckLoginData struct{
	IsMatched bool `json:"is_matched"`
	CustomerID int64 `json:"customer_id"`
}
type LoginInfo struct{
	Email string `json:"email"`
	Password string `json:"password"`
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

	resp:=jsonResponse[CheckLoginData]{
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

//refactor with middleware pattern
func (a* HTTPSAdapter) extractIdentity(w http.ResponseWriter, r *http.Request) (InputForts.Identity, error){
	raw_identity:=r.Header.Get(os.Getenv("PROPAGATED_IDENTITY_HEADER"))
	if raw_identity==""{
		return InputForts.Identity{}, ErrIdentityIsNoPropagated
	}
	
	var identity InputForts.Identity
	err:=json.Unmarshal([]byte(raw_identity), &identity)
	if err!=nil{
		return InputForts.Identity{}, ErrSomethingWentWrong
	}

	return identity, err
}

func (a *HTTPSAdapter) getCustomerAccount(w http.ResponseWriter, r *http.Request){
	identity,err:=a.extractIdentity(w, r)
	if err!=nil{
		if errors.Is(err, ErrIdentityIsNoPropagated){
			a.errorJSON(w, err, http.StatusBadRequest)
		} else if errors.Is(err, ErrSomethingWentWrong){
			a.errorJSON(w, err, http.StatusInternalServerError)
		} else{
			log.Panicf("Unknown error: %v", err)
		}
		return
	}

	target_customer_id, err:=strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
		return
	}

	customer_info, err:= a.forManagingCustomerAccount.ViewCustomerAccount(identity, target_customer_id)
	if err!=nil{
		if errors.Is(err, InputForts.ErrSomethingWentWrongInInPutPortExecution){
			a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
		} else if errors.Is(err, InputForts.ErrUnAuthorized){
			a.errorJSON(w, err, http.StatusUnauthorized)
		} else{
			log.Panicf("Unknow error: %v", err)
		}
		return
	}

	a.writeJSON(
		w,
		jsonResponse[DomainObjects.Customer]{
			IsHasError: false,
			Data: customer_info,
		}, 
		http.StatusOK,
	)
}

func (a *HTTPSAdapter) updateCustomerAccount(w http.ResponseWriter, r *http.Request){
	identity,err:=a.extractIdentity(w, r)
	if err!=nil{
		if errors.Is(err, ErrIdentityIsNoPropagated){
			a.errorJSON(w, err, http.StatusBadRequest)
		} else if errors.Is(err, ErrSomethingWentWrong){
			a.errorJSON(w, err, http.StatusInternalServerError)
		} else{
			log.Panicf("Unknown error: %v", err)
		}
		return
	}

	target_customer_id, err:=strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
		return
	}

	var json_req struct{
		Name string `json:"name"`
		PhysicalAddress string `json:"physical_address"`
	}
	err=a.readJSON(w, r, &json_req)
	if err != nil {
		a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
		return
	}

	customer,err:= a.forManagingCustomerAccount.UpdatingCustomerAccount(identity, target_customer_id, json_req.Name, json_req.PhysicalAddress)
	if err!=nil{
		if errors.Is(err, InputForts.ErrSomethingWentWrongInInPutPortExecution){
			a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
		} else if errors.Is(err,InputForts.ErrNoMessageServiceNotAvailable){
			a.errorJSON(w, err, http.StatusServiceUnavailable)
		} else if errors.As(err, new(*InputForts.ValidationError)){
			a.errorJSON(w, err, http.StatusBadRequest)
		} else if errors.Is(err, InputForts.ErrUnAuthorized){
			a.errorJSON(w, err, http.StatusUnauthorized)
		} else{
			log.Panicf("Unknown error: %v", err)
		}
		return
	}

	resp:=jsonResponse[DomainObjects.Customer]{
		IsHasError: false,
		Data: customer,
	}

	a.writeJSON(w, resp, http.StatusOK)
}

func (a *HTTPSAdapter) updateCustomerPassword(w http.ResponseWriter, r *http.Request){
	identity,err:=a.extractIdentity(w, r)
	if err!=nil{
		if errors.Is(err, ErrIdentityIsNoPropagated){
			a.errorJSON(w, err, http.StatusBadRequest)
		} else if errors.Is(err, ErrSomethingWentWrong){
			a.errorJSON(w, err, http.StatusInternalServerError)
		} else{
			log.Panicf("Unknown error: %v", err)
		}
		return
	}

	target_customer_id, err:=strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
		return
	}

	var json_req struct{
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}
	err=a.readJSON(w, r, &json_req)
	if err != nil {
		a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
		return
	}

	err=a.forManagingCustomerAccount.UpdateCustomerPassword(identity, target_customer_id, json_req.OldPassword, json_req.NewPassword)
	if err!=nil{
		if errors.Is(err, InputForts.ErrSomethingWentWrongInInPutPortExecution){
			a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
		} else if errors.Is(err, InputForts.ErrPasswordNotMatched){
			a.errorJSON(w, err, http.StatusBadRequest)
		} else if errors.Is(err, InputForts.ErrUnAuthorized){
			a.errorJSON(w, err, http.StatusUnauthorized)
		} else{
			log.Panicf("Unknown error: %v", err)
		}
		return
	}

	resp:=jsonResponse[any]{
		IsHasError: false,
		Message: "Password is updated",
	}

	a.writeJSON(w, resp, http.StatusOK)
}

func (a *HTTPSAdapter) forgotPassword(w http.ResponseWriter, r *http.Request){
	var json_req_body struct{
		Email string `json:"email"`
	}

	err:=a.readJSON(w, r, &json_req_body)
	if err!=nil{
		a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
		return
	}

	err=a.forResettingCustomerAccountPassword.CreatePasswordResetTokenAndEmailNotification(json_req_body.Email)
	if err!=nil{
		if errors.Is(err, OutputForts.ErrNoMatchingCustomerAccount){
			a.errorJSON(w, err, http.StatusBadRequest)
		} else if errors.Is(err, InputForts.ErrSomethingWentWrongInInPutPortExecution){
			a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
		} else if errors.Is(err, InputForts.ErrAccountStateIsNotActive){
			a.errorJSON(w, err, http.StatusBadRequest)
		} else{
			log.Panicf("Unknown err: %v", err)
		}
		return
	}

	resp:=jsonResponse[any]{
		IsHasError: false,
		Message: "A password reset email will be sent. Please check your email",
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
		a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
		return
	}

	err=a.forResettingCustomerAccountPassword.ResetCustomerPassword(json_req_body.CustomerID, json_req_body.NewPassword, json_req_body.ConfirmedPassword, json_req_body.ResetToken)
	if err!=nil{
		if 
		errors.As(err, new(*InputForts.ValidationError))||
		errors.Is(err, OutputForts.ErrNoMatchingCustomerAccount)||
		errors.Is(err, InputForts.ErrAccountStateIsNotActive)||
		errors.Is(err, OutputForts.ErrAccountHasNoPasswordResetToken)||
		errors.Is(err, OutputForts.ErrTokenExpired){
			a.errorJSON(w, err, http.StatusBadRequest)
		} else if errors.Is(err, InputForts.ErrSomethingWentWrongInInPutPortExecution){
			a.errorJSON(w, ErrSomethingWentWrong, http.StatusInternalServerError)
		} else{
			log.Panicf("Unknown error: %v", err)
		}
		return
	}

	resp:=jsonResponse[any]{
		IsHasError: false,
		Message: "Password is successfully updated",
	}
	a.writeJSON(w, resp, http.StatusOK)
}