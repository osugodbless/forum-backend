package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

type Module interface {
	RegisterRoutes(mux *http.ServeMux)
}

func routes(logger *slog.Logger, modules ...Module) http.Handler {
	mux := http.NewServeMux()

	handleHealthCheck(mux)

	for _, module := range modules {
		module.RegisterRoutes(mux)
	}

	return logRequest(logger)(SetSecurityHeaders(mux))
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
