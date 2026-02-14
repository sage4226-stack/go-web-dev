package response

import (
	"encoding/json"
	"net/http"
)

type Reply struct {
	Code    int         `json:"code"`
	Data    interface{} `json:"data"`
	Message string      `json:"message"`
}

func JSON(w http.ResponseWriter, status int, data interface{}, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(Reply{
		Code:    status,
		Data:    data,
		Message: msg,
	})
}
