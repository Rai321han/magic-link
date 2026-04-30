package response

import (
	"encoding/json"
	"net/http"
)

// JSONResponse represents a standard JSON response structure
type JSONResponse struct {
	Error string `json:"error,omitempty"`
	Data  any    `json:"data,omitempty"`
}

// WriteJSON writes a JSON response with the given status code and body
func WriteJSON(w http.ResponseWriter, statusCode int, resp *JSONResponse) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	return json.NewEncoder(w).Encode(resp)
}

// ErrorResponse writes an error response with a consistent format
func ErrorResponse(w http.ResponseWriter, statusCode int, message string) error {
	return WriteJSON(w, statusCode, &JSONResponse{
		Error: message,
	})
}

// SuccessResponse writes a success response with optional data
func SuccessResponse(w http.ResponseWriter, statusCode int, data any) error {
	resp := &JSONResponse{
		Data: data,
	}
	if data == nil {
		resp.Data = "success"
	}
	return WriteJSON(w, statusCode, resp)
}
