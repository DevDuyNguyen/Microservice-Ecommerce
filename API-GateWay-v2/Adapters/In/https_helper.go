package InputAdapters

import (
	"encoding/json"
	"io"
	"net/http"
)

type jsonResponse struct {
	IsHasError bool   `json:"is_has_error"`
	Message    string `json:"message"`
	Data       any    `json:"data,omitempty"`
}

func (a *HTTPSAdapter) readJSON(w http.ResponseWriter, r *http.Request, data any) error{
	if r.Header.Get("Content-Type")!="application/json"{
		return ErrContentTypeIsNotJSON
	}

	maxBytes:= 1048576
	r.Body= http.MaxBytesReader(w, r.Body, int64(maxBytes))

	reqBody, err:= io.ReadAll(r.Body)
	if err!=nil{
		return err
	}
	err= json.Unmarshal(reqBody, data)
	if err!=nil{
		return err
	}

	return nil
}

//any json data is allowed, no need to conform to jsonResponse, if jsonResponse is a must, then pass an instace of jsonResponse
func (a *HTTPSAdapter) writeJSON(w http.ResponseWriter, data any, statusCode int, headers ...http.Header) error{
	marshalledData, err:= json.Marshal(data)
	if err!=nil{
		return err
	}
	
	//check if user did provide headers
	if len(headers)>0{
		for key,value:=range headers[0]{
			w.Header()[key]=value
		}
	}
	w.Header().Set("Content-Type","application/json")

	w.WriteHeader(statusCode)

	_,err= w.Write(marshalledData)
	if err!=nil{
		return err
	}

	return nil
}

//error response conforms to jsonResponse 
func (a *HTTPSAdapter) errorJSON(w http.ResponseWriter, err error, statusCode ...int) error{
	var status int
	//check if user did provide statusCode
	if len(statusCode)>0{
		status=statusCode[0]
	} else{
		status=http.StatusBadRequest
	}

	jsonError:= jsonResponse{
		IsHasError: true,
		Message: err.Error(),
	}

	err= a.writeJSON(w, jsonError, status, nil)
	if err!=nil{
		return err
	}

	return nil
}