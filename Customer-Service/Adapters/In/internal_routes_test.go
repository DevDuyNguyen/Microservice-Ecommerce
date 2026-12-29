package InputAdapters

import (
	"crypto/tls"
	"crypto/x509"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)



func requestWithClientCert(t *testing.T, spiffeIDs ...string) *http.Request {
	t.Helper()
	cert := &x509.Certificate{}
	for _, id := range spiffeIDs {
		u, err := url.Parse(id)
		if err != nil {
			t.Fatal(err)
		}
		cert.URIs = append(cert.URIs, u)
	}
	req := httptest.NewRequest(http.MethodPost, "/check-login", nil)
	req.TLS = &tls.ConnectionState{VerifiedChains: [][]*x509.Certificate{{cert}}}
	return req
}

func TestOnlyAPIGateway(t *testing.T) {
	a := &HTTPSAdapter{} // errorJSON does not need any dependency
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	tests := []struct {
		name string
		req  *http.Request
		want int
	}{
		{"no TLS", httptest.NewRequest(http.MethodPost, "/check-login", nil), http.StatusUnauthorized},
		{"other service", requestWithClientCert(t, "spiffe://bookstore.local/employee-service"), http.StatusForbidden},
		{"api gateway", requestWithClientCert(t, apiGatewayID), http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			a.onlyAPIGateway(next).ServeHTTP(rec, tt.req)
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d", rec.Code, tt.want)
			}
		})
	}
}