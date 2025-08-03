package utils

import (
	"encoding/json"
	"net/http"
	"io"
)
// ParseJSONRequestBody parses the JSON request body into the provided interface

func ParseBody (r *http.Request, x interface{}){
	if body, err := io.ReadAll(r.Body); err == nil {
		if err := json.Unmarshal([]byte(body), x); err != nil{
			return
		}	
	}
}