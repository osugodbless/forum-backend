package main

import (
	"encoding/json"
	"net/http"

	"github.com/osugodbless/forum-backend/internal/platform/jsonutil"
)

type Module interface {
	RegisterRoutes(mux *http.ServeMux)
}

func routes(responder *jsonutil.Responder, modules ...Module) http.Handler {
	mux := http.NewServeMux()

	handleHealthCheck(mux)

	for _, module := range modules {
		module.RegisterRoutes(mux)
	}

	return recoverPanic(responder)(logRequest(responder)(SetSecurityHeaders(mux)))
}

func handleHealthCheck(mux *http.ServeMux) {
	mux.HandleFunc("/v1/healthcheck", func(w http.ResponseWriter, r *http.Request) {
		serverHealth := struct {
			Status     string            `json:"status"`
			SystemInfo map[string]string `json:"system_info"`
		}{
			Status: "available",
			SystemInfo: map[string]string{
				"environment": "development",
				"version":     "1.0.0",
			},
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(serverHealth); err != nil {
			http.Error(w, "The server encountered a problem and could not process your request", http.StatusInternalServerError)
		}

	})
}
