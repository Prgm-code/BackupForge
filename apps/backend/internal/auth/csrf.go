package auth

import (
	"net/http"

	"backup-forge-orchestrator/internal/config"
)

func CheckOrigin(cfg config.Config, r *http.Request) bool {
	switch r.Method {
	case http.MethodPost, http.MethodPatch, http.MethodPut, http.MethodDelete:
	default:
		return true
	}
	origin := r.Header.Get("Origin")
	if r.Header.Get("Cookie") == "" && origin == "" {
		return true
	}
	if origin == "" {
		return false
	}
	_, ok := cfg.AllowedOrigins[origin]
	return ok
}
