package api

import (
	"net/http"

	apidocs "backup-forge-orchestrator/docs"
	"github.com/go-chi/chi/v5"
	swgui "github.com/swaggest/swgui/v5emb"
)

func mountDocs(r chi.Router) {
	r.Get("/openapi.yaml", serveOpenAPIYAML)
	r.Mount("/docs", swgui.New("BackupForge Orchestrator API", "/openapi.yaml", "/docs"))
}

func serveOpenAPIYAML(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(apidocs.OpenAPIYAML)
}
