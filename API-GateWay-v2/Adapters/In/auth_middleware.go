package InputAdapters

import (
	InputPorts "API-GateWay-v2/Ports/In"
	OutputPorts "API-GateWay-v2/Ports/Out"
	"errors"
	"net/http"
	"os"
	"context"
)

type customerIDKey struct {}

func (a *HTTPSAdapter) requireCustomer(next http.Handler) http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		cookie,err := r.Cookie(os.Getenv("JWT_TOKEN_NAME"))
		if err != nil {
			a.errorJSON(w,ErrNotLoggedIn,http.StatusUnauthorized)
			return
		}
		identity,err := a.forHandlingOutsideRequest.CheckJWTLoginToken(cookie.Value)
		if err != nil {
			if errors.Is(err,InputPorts.ErrInvalidLoginToken){
				a.errorJSON(w,err,http.StatusUnauthorized)
				return
			}
		}
				if identity.Role != OutputPorts.Customer {
			a.errorJSON(w, ErrNoPermission, http.StatusForbidden)
			return
		}

		ctx := context.WithValue(r.Context(), customerIDKey{}, identity.CustomerID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func customerIDFrom(ctx context.Context) int64 {
	return ctx.Value(customerIDKey{}).(int64)
}