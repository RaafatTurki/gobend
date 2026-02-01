package utils

import (
	"encoding/json"
	"net/http"
)

type Error struct {
	Error string `json:"error"`
}

func JsonData(w http.ResponseWriter, v any, status ...int) {
	code := http.StatusOK
	if len(status) > 0 {
		code = status[0]
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func JsonError(w http.ResponseWriter, status int, message string) {
	JsonData(w, Error{Error: message}, status)
}
