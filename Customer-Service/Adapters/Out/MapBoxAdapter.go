package OutputAdapters

import (
	MyLogger "Customer-Service/helpers/Logger"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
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
	logger MyLogger.LoggerI
}

func NewMapboxAdapter(circuitBreaker CircuitBreakerI, logger MyLogger.LoggerI) (*MapboxAdapter, error){
	if circuitBreaker==nil{
		return nil, errors.New("CircuitBreaker is not provided")
	}
	if logger==nil{
		return nil, errors.New("Logger is not provided")
	}

	return &MapboxAdapter{
		circuitBreaker: circuitBreaker,
		logger: logger,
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
			mbAdapter.logger.PrintError(err.Error(), map[string]string{"location":"MapboxAdapter.IsPhysicalAddressValid() -> protected_call -> http.NewRequestWithContext()"})
			return false, ErrSomethingWentWrong
		}
		req.Header.Set("Content-Type","application/json")

		resp, err := client.Do(req)
		if err != nil {
			mbAdapter.logger.PrintError(err.Error(), map[string]string{"location":"MapboxAdapter.IsPhysicalAddressValid()->protected_call-> client.Do()"})
			return false, ErrSomethingWentWrong
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			mbAdapter.logger.PrintError(
				fmt.Sprintf("mapbox returned status %d", resp.StatusCode), 
				map[string]string{"location":"MapboxAdapter.IsPhysicalAddressValid()->protected_call-> client.Do()"},
			)
			return false, ErrSomethingWentWrong
		}


		var out geocodeResponse
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			mbAdapter.logger.PrintError(err.Error(), map[string]string{"location":"MapboxAdapter.IsPhysicalAddressValid()->protected_call-> json.NewDecoder().Decode()"})
			return false, ErrSomethingWentWrong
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
		if errors.Is(err, ErrCircuitBreakerIsOpened) || errors.Is(err, ErrSomethingWentWrong){
			return false, err
		} else{
			log.Panicf("unknown error: %v", err)
		}
	}
	return result.(bool), nil

}