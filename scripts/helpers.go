package helpers

import (
	"encoding/json"
	"net/http"

	"github.com/api-service/config"
	"github.com/api-service/log"
)

type ErrorResponse struct {
	StatusCode int    `json:"status_code"`
	Message    string `json:"message"`
}

func SendErrorResponse(w http.ResponseWriter, r *http.Request, status int, message string) {
	log.Error("error sending response: ", status, message)
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(ErrorResponse{StatusCode: status, Message: message})
}

func GetConfigValue(key string) string {
	return config.GetConfig().GetString(key)
}

func GetConfigValueInt(key string) int {
	return config.GetConfig().GetInt(key)
}

func GetConfigValueBool(key string) bool {
	return config.GetConfig().GetBool(key)
}

func GetConfigValueFloat64(key string) float64 {
	return config.GetConfig().GetFloat64(key)
}