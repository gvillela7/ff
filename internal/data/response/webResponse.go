package response

import (
	"encoding/json"
	"net/http"
)

func HttpResponse(w http.ResponseWriter, status int, message string, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	var webResponse interface{}

	// Garante que data seja sempre um array
	var dataArray []any
	switch v := data.(type) {
	case nil:
		dataArray = []any{}
	case []any:
		dataArray = v
	default:
		dataArray = []any{v}
	}

	switch status {
	case 200, 201, 202, 204:
		webResponse = struct {
			StatusCode int    `json:"StatusCode"`
			Message    string `json:"message,omitempty"`
			Data       []any  `json:"data,omitempty"`
		}{
			StatusCode: status,
			Message:    message,
			Data:       dataArray,
		}
	case 400, 401, 404, 429, 500:
		webResponse = struct {
			StatusCode int    `json:"StatusCode"`
			Message    string `json:"message,omitempty"`
		}{
			StatusCode: status,
			Message:    message,
		}
	}

	json.NewEncoder(w).Encode(&webResponse)
}
