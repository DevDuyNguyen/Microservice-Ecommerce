package InputAdapters

import (
	DomainObjects "Employee-Service/Application/Domain/Domain-Objects"
	"Employee-Service/Application/Domain/Services"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const validBody = `{"name":"Nguyen Van A","image_url":"https://cdn.example.com/a.png","role":"Staff","email":"a@example.com","phone_number":"0912345678","address":"12 Nguyen Hue"}`

type httpResult struct {
	IsHasError bool                   `json:"is_has_error"`
	Message    string                 `json:"message"`
	Data       DomainObjects.Employee `json:"data"`
}

func postEmployee(t *testing.T, creator *fakeCreator, contentType string, body string) (int, httpResult) {
	t.Helper()
	adapter, err := NewHTTPSAdapter(creator, newTestLogger(t))
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/employee", strings.NewReader(body))
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()
	adapter.Routes().ServeHTTP(rec, req)

	var result httpResult
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatalf("response is not JSON: %q", rec.Body.String())
	}
	return rec.Code, result
}

func TestHTTPCreateEmployee_Success(t *testing.T) {
	creator := &fakeCreator{}
	code, result := postEmployee(t, creator, "application/json", validBody)

	if code != http.StatusCreated {
		t.Errorf("status = %d, want 201", code)
	}
	if result.IsHasError {
		t.Error("is_has_error = true, want false")
	}
	if result.Data.ID != 7 {
		t.Errorf("data.id = %d, want 7", result.Data.ID)
	}
	want := DomainObjects.Employee{
		Name:        "Nguyen Van A",
		ImageURL:    "https://cdn.example.com/a.png",
		Role:        DomainObjects.Staff,
		Email:       "a@example.com",
		PhoneNumber: "0912345678",
		Address:     "12 Nguyen Hue",
	}
	if *creator.received != want {
		t.Errorf("port received %+v, want %+v", *creator.received, want)
	}
}

// the request is wrong, so the service must never be called
func TestHTTPCreateEmployee_BadRequest(t *testing.T) {
	cases := map[string]struct{ contentType, body string }{
		"wrong content type": {"text/plain", validBody},
		"broken json":        {"application/json", `{"name":`},
		"empty body":         {"application/json", ""},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			creator := &fakeCreator{}
			code, result := postEmployee(t, creator, c.contentType, c.body)
			if code != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", code)
			}
			if !result.IsHasError {
				t.Error("is_has_error = false, want true")
			}
			if creator.received != nil {
				t.Error("service was called with an invalid request")
			}
		})
	}
}

func TestHTTPCreateEmployee_ServiceErrors(t *testing.T) {
	cases := map[string]struct {
		err         error
		wantCode    int
		wantMessage string
	}{
		"validation error": {&Services.ValidationError{Field: "Email", Mess: "Employee email already existed"}, http.StatusBadRequest, "Employee email already existed"},
		"known error":      {Services.ErrSomethingWentWrong, http.StatusInternalServerError, "please try again later"},
		"unknown error":    {errors.New("secret database detail"), http.StatusInternalServerError, "please try again later"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			code, result := postEmployee(t, &fakeCreator{err: c.err}, "application/json", validBody)
			if code != c.wantCode {
				t.Errorf("status = %d, want %d", code, c.wantCode)
			}
			if !result.IsHasError {
				t.Error("is_has_error = false, want true")
			}
			if !strings.Contains(result.Message, c.wantMessage) {
				t.Errorf("message = %q, want it to contain %q", result.Message, c.wantMessage)
			}
			if strings.Contains(result.Message, "secret") {
				t.Errorf("technical detail leaked to the client: %q", result.Message)
			}
		})
	}
}
