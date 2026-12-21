package response

import (
	"encoding/json"
	"net/http"

	"github.com/go-playground/validator/v10"
)

type Response struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

const (
	StatusSuccess = "success"
	StatusError   = "error"
)

func WriteJson(w http.ResponseWriter, statusCode int, data interface{}) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	return json.NewEncoder(w).Encode(data)
}

func GeneralError(err error) Response {
	return Response{
		Status:  StatusError,
		Message: "An error occurred",
		Error:   err.Error(),
	}
}

func ValidationError(errs validator.ValidationErrors) Response {
	var errorMessages []string
	for _, err := range errs {
		switch err.ActualTag() {
		case "required":
			errorMessages = append(errorMessages, err.Field()+" is required")
		case "email":
			errorMessages = append(errorMessages, err.Field()+" must be a valid email address")
		default:
			errorMessages = append(errorMessages, err.Field()+" is invalid")
		}
		// errorMessages = append(errorMessages, err.Error())
	}

	return Response{
		Status:  StatusError,
		Message: "Validation failed",
		Error:   "Invalid input data",
		Data:    errorMessages,
	}
}
