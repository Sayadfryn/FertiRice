package response

import (
	"encoding/json"
	"net/http"
)

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}


func CreateSuccessResponse(data interface{}, message string) Response {
	return Response{
		Success: true,
		Message: message,
		Data:    data,
	}
}

func CreateErrorResponse(message string) Response {
	return Response{
		Success: false,
		Error:   message,
	}
}

func WriteJSON(w http.ResponseWriter, statusCode int) func(Response) {
	return func(resp Response) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		json.NewEncoder(w).Encode(resp)
	}
}

func Success(w http.ResponseWriter, data interface{}, message string) {
	response := CreateSuccessResponse(data, message)
	writer := WriteJSON(w, http.StatusOK)
	writer(response)
}

func Error(w http.ResponseWriter, statusCode int, message string) {
	response := CreateErrorResponse(message)
	writer := WriteJSON(w, statusCode)
	writer(response)
}

func Created(w http.ResponseWriter, data interface{}, message string) {
	response := CreateSuccessResponse(data, message)
	writer := WriteJSON(w, http.StatusCreated)
	writer(response)
}

func NoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}