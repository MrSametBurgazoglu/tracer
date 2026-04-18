package base_handler

import (
	"encoding/json"
	"net/http"
)

func SetJSONResponse(res http.ResponseWriter, statusCode int, value any) {
	res.Header().Set("Content-Type", "application/json; charset=utf-8")
	res.WriteHeader(statusCode)
	if err := json.NewEncoder(res).Encode(value); err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
	}
}
