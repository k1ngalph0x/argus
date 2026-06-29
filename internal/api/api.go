package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/k1ngalph0x/argus/internal/project"
	"github.com/k1ngalph0x/argus/internal/store"
)

type API struct {
	store    *store.Store
	projects *project.Store
}

func Mount(mux *http.ServeMux, st *store.Store, pj *project.Store) {
	a := &API{store: st, projects: pj}
	mux.HandleFunc("/api/health", a.health)
	mux.HandleFunc("/api/incidents", a.listIncidents)
	mux.HandleFunc("/api/incidents/", a.getIncident)
	mux.HandleFunc("/api/projects", a.projectsHandler)
}

func (a *API) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *API) projectsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		projects, err := a.projects.List()
		if err != nil {
			log.Printf("list projects: %v", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		out := make([]map[string]interface{}, 0, len(projects))
		for _, p := range projects {
			out = append(out, map[string]interface{}{
				"project":    p,
				"connection": a.connectionInfo(r, p.IngestToken),
			})
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"projects": out, "count": len(out)})

	case http.MethodPost:
		var body struct {
			Name string `json:"name"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if strings.TrimSpace(body.Name) == "" {
			http.Error(w, "name required", http.StatusBadRequest)
			return
		}
		p, err := a.projects.Create(body.Name)
		if err != nil {
			log.Printf("create project: %v", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]interface{}{
			"project":    p,
			"connection": a.connectionInfo(r, p.IngestToken),
		})

	default:
		http.Error(w, "GET or POST", http.StatusMethodNotAllowed)
	}
}

func ingestBase(r *http.Request) string {
	if v := os.Getenv("INGEST_BASE"); v != "" {
		return strings.TrimRight(v, "/")
	}

	host := r.Host
	if xfh := r.Header.Get("X-Forwarded-Host"); xfh != "" {
		host = firstHeaderValue(xfh)
	}
	if host == "" {
		return "http://localhost:8080"
	}

	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if xfp := r.Header.Get("X-Forwarded-Proto"); xfp != "" {
		scheme = firstHeaderValue(xfp)
	}

	return fmt.Sprintf("%s://%s", scheme, host)
}

func (a *API) connectionInfo(r *http.Request, token string) map[string]interface{} {
	base := ingestBase(r)
	promURL := fmt.Sprintf("%s/v1/%s/prometheus/write", base, token)
	ghURL := fmt.Sprintf("%s/v1/%s/github", base, token)
	lokiURL := fmt.Sprintf("%s/v1/%s/loki", base, token)
	otlpURL := fmt.Sprintf("%s/otlp/%s", base, token)

	return map[string]interface{}{
		"prometheus": map[string]string{
			"remote_write_url": promURL,
			"config_snippet":   fmt.Sprintf("remote_write:\n  - url: %s", promURL),
		},
		"otlp": map[string]string{
			"endpoint": otlpURL,
			"config_snippet": fmt.Sprintf(
				"# point any OpenTelemetry SDK or Collector here:\n"+
					"export OTEL_EXPORTER_OTLP_ENDPOINT=%s\n"+
					"export OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf", otlpURL),
			"note": "Metrics named per OTel semantic conventions are auto-mapped.",
		},
		"github": map[string]string{
			"webhook_url":  ghURL,
			"content_type": "application/json",
			"events":       "pull_request, push",
			"note":         "Set the webhook secret to match GITHUB_WEBHOOK_SECRET.",
		},
		"loki": map[string]string{
			"push_url":       lokiURL,
			"config_snippet": fmt.Sprintf("clients:\n  - url: %s", lokiURL),
		},
	}
}

func (a *API) listIncidents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	filter := store.ListFilter{
		ProjectID: r.URL.Query().Get("project"),
		Mode:      r.URL.Query().Get("mode"),
		Service:   r.URL.Query().Get("service"),
		Limit:     100,
	}
	if l := r.URL.Query().Get("limit"); l != "" {
		if n, err := strconv.Atoi(l); err == nil && n > 0 && n <= 500 {
			filter.Limit = n
		}
	}
	if s := r.URL.Query().Get("since"); s != "" {
		if t, err := time.Parse(time.RFC3339, s); err == nil {
			filter.Since = t
		}
	}
	incidents, err := a.store.List(filter)
	if err != nil {
		log.Printf("list error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	out := make([]map[string]interface{}, 0, len(incidents))
	for _, inc := range incidents {
		out = append(out, incidentToFrontend(inc))
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"incidents": out, "count": len(out)})
}

func (a *API) getIncident(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/incidents/")
	if id == "" {
		http.Error(w, "missing id", http.StatusBadRequest)
		return
	}
	inc, err := a.store.Get(id)
	if err != nil {
		log.Printf("get error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if inc == nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, incidentToFrontend(*inc))
}

func incidentToFrontend(inc store.Incident) map[string]interface{} {
	var diagnosis map[string]interface{}
	_ = json.Unmarshal(inc.Diagnosis, &diagnosis)

	out := map[string]interface{}{
		"incident_id":      inc.IncidentID,
		"fired_at":         inc.FiredAt,
		"resolved_at":      inc.ResolvedAt,
		"affected_service": inc.AffectedService,
		"signal":           inc.Signal,
		"diagnosis":        diagnosis,
		"user_feedback":    inc.UserFeedback,
	}
	if len(inc.Verification) > 0 {
		var verification map[string]interface{}
		if err := json.Unmarshal(inc.Verification, &verification); err == nil {
			out["verification"] = verification
		}
	} else {
		out["verification"] = nil
	}
	return out
}



func writeJSON(w http.ResponseWriter, status int, body interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func firstHeaderValue(v string) string {
	if i := strings.IndexByte(v, ','); i >= 0 {
		return strings.TrimSpace(v[:i])
	}
	return strings.TrimSpace(v)
}

func getEnv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}