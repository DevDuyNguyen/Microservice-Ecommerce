package OutputAdapters

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"time"
)

// Only the fields we to check the validity of an address, match the names to the Geocoding v6 reference.
type geocodeResponse struct {
    Features []struct {
        Properties struct {
            FullAddress string `json:"full_address"`
            MatchCode   struct {
                Confidence    string `json:"confidence"`
                AddressNumber string `json:"address_number"`
                Street        string `json:"street"`
                Postcode      string `json:"postcode"`
            } `json:"match_code"`
        } `json:"properties"`
    } `json:"features"`
}

//implement interface ForCheckingValidPhysicalAddress (output port For checking valid physical address)
type MapboxAdapter struct{
	circuitBreaker CircuitBreakerI
}

func NewMapboxAdapter(circuitBreaker CircuitBreakerI) (*MapboxAdapter, error){
	if circuitBreaker==nil{
		return nil, errors.New("CircuitBreaker is not provided")
	}

	return &MapboxAdapter{
		circuitBreaker: circuitBreaker,
	}, nil
}

func (mbAdapter *MapboxAdapter) IsPhysicalAddressValid(address string) (bool, error){
	access_token:=os.Getenv("MAPBOX_ACCESS_TOKEN")
	geocoding_url:=os.Getenv("MAPBOX_FORWARD_GEOCODING_URL")
	q := url.Values{}
	q.Set("q", address)
	q.Set("access_token", access_token)
	request_url:=geocoding_url+"?"+q.Encode()

	protected_call:=func (timeout_context context.Context) (interface{}, error)  {
		client := &http.Client{
			Timeout: time.Second*10,
		}
		req,err:= http.NewRequestWithContext(timeout_context,"GET", request_url, nil)
		if err!=nil{
			return false, err
		}
		req.Header.Set("Content-Type","application/json")

		resp, err := client.Do(req)
		if err != nil {
			return false, err
		}
		defer resp.Body.Close()

		var out geocodeResponse
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			return false, err
		}
		if len(out.Features) == 0 {
			return false, nil // no match at all
		}

		mc := out.Features[0].Properties.MatchCode
		// Accept only when the house number and street both matched.
		return mc.AddressNumber == "matched" && mc.Street == "matched", nil
	}

	result,err:= mbAdapter.circuitBreaker.Call(protected_call)
	if err!=nil{
		return false, err
	}
	return result.(bool), nil

}