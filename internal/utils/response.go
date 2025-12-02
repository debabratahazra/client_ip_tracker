package utils

import (
	"encoding/json"
	"net/http"

	"gitlab.intra.infineon.com/ifx/idc/Auditlog-Service/idcsa-ip-address-test/internal/models"
)

// SendJSON sends a JSON response
func SendJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

// SendSuccess sends a success response
func SendSuccess(w http.ResponseWriter, message string, data interface{}) {
	response := models.APIResponse{
		Status:  "success",
		Message: message,
		Data:    data,
	}
	SendJSON(w, http.StatusOK, response)
}

// SendError sends an error response
func SendError(w http.ResponseWriter, statusCode int, message string) {
	response := models.APIResponse{
		Status:  "error",
		Message: message,
		Error:   message,
	}
	SendJSON(w, statusCode, response)
}

// SendCreated sends a created response
func SendCreated(w http.ResponseWriter, message string, data interface{}) {
	response := models.APIResponse{
		Status:  "success",
		Message: message,
		Data:    data,
	}
	SendJSON(w, http.StatusCreated, response)
}
