package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/k1ngalph0x/argus/internal/api"
	"github.com/k1ngalph0x/argus/internal/bus"
	"github.com/k1ngalph0x/argus/internal/connectors/github"
	"github.com/k1ngalph0x/argus/internal/connectors/loki"
	"github.com/k1ngalph0x/argus/internal/connectors/otlp"
	"github.com/k1ngalph0x/argus/internal/connectors/prometheus"
	"github.com/k1ngalph0x/argus/internal/correlation"
	"github.com/k1ngalph0x/argus/internal/demo"
	"github.com/k1ngalph0x/argus/internal/diagnosis"
	"github.com/k1ngalph0x/argus/internal/event"
	"github.com/k1ngalph0x/argus/internal/project"
	"github.com/k1ngalph0x/argus/internal/store"
	"github.com/k1ngalph0x/argus/internal/web"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	dbPath := getEnv("ARGUS_DB", "./data/argus.db")
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
    	log.Fatalf("create data dir: %v", err)
	}

	st, err := store.Open(dbPath)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	defer st.Close()

	pj, err := project.Open(getEnv("PROJECTS_DB", dbPath))
	if err != nil {
		log.Fatalf("open projects: %v", err)
	}
	defer pj.Close()
	if _, err := pj.EnsureDefault(); err != nil {
		log.Printf("ensure default project: %v", err)
	}

	b := bus.New(1000)

	engine, err := correlation.NewEngine(
		getEnv("WINDOW_DB", "./data/window.pebble"),
		getEnv("SERVICES_YAML", "./config/services.yaml"),
		100,
	)
	if err != nil {
		log.Fatalf("init engine: %v", err)
	}
	defer engine.Close()

	client, err := diagnosis.NewClient(getEnv("DIAGNOSIS_PROMPT", "prompts/diagnosis_v1.txt"), "")
	if err != nil {
		log.Fatalf("init diagnosis: %v", err)
	}

	go func() {
		for evt := range b.Events() {
			if err := engine.Process(evt); err != nil {
				log.Printf("process: %v", err)
			}
		}
	}()

	go func() {
		for candidate := range engine.Output() {
			handleCandidate(ctx, candidate, client, st)
		}
	}()

	var pub event.Publisher = b
	prom := prometheus.New(pub, pj)
	gh := github.New(pub, os.Getenv("GITHUB_WEBHOOK_SECRET"), pj)
	lk := loki.New(pub, pj)
	otl := otlp.New(pub, pj)

	mux := http.NewServeMux()

	mux.Handle("POST /v1/{token}/prometheus/write", pj.Tokenized(http.HandlerFunc(prom.ServeHTTP)))
	mux.Handle("POST /v1/{token}/github", pj.Tokenized(http.HandlerFunc(gh.ServeHTTP)))
	mux.Handle("POST /v1/{token}/loki", pj.Tokenized(http.HandlerFunc(lk.ServeHTTP)))

	mux.Handle("POST /api/v1/write", project.Default(http.HandlerFunc(prom.ServeHTTP)))
	mux.Handle("POST /webhooks/github", project.Default(http.HandlerFunc(gh.ServeHTTP)))
	mux.Handle("POST /loki/api/v1/push", project.Default(http.HandlerFunc(lk.ServeHTTP)))

	api.Mount(mux, st, pj)

	if webHandler, ok := web.Handler(); ok {
	mux.Handle("/", webHandler)
	log.Printf("serving embedded UI at /")
	} else {
		log.Printf("no embedded UI (dev mode) — run the frontend with npm run dev")
	}

	mux.Handle("POST /otlp/{token}/v1/metrics", pj.Tokenized(http.HandlerFunc(otl.ServeHTTP)))
	mux.Handle("POST /v1/metrics", project.Default(http.HandlerFunc(otl.ServeHTTP))) 

	mux.HandleFunc("POST /api/projects/{id}/test-incident", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		var body struct {
			Scenario string `json:"scenario"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		scenario := body.Scenario
		if scenario == "" {
			scenario = "kafka_deploy"
		}
		go func() {
			if err := demo.Run(context.Background(), pub, id, scenario); err != nil {
				log.Printf("demo run: %v", err)
			}
		}()
		writeJSON(w, http.StatusAccepted, map[string]string{
			"status": "firing", "scenario": scenario, "project_id": id,
		})
	})

	mux.HandleFunc("GET /api/baselines", func(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project")
	snaps := engine.Baselines()
	out := make([]map[string]interface{}, 0, len(snaps))
	for _, s := range snaps {
		if projectID != "" && s.ProjectID != projectID {
			continue
		}
		out = append(out, map[string]interface{}{
			"service":  s.Service,
			"metric":   s.Metric,
			"samples":  s.Samples,
			"required": s.Required,
			"ready":    s.Ready,
		})
	}
		writeJSON(w, http.StatusOK, map[string]interface{}{"baselines": out, "count": len(out)})
	})

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	origins := strings.Split(getEnv("CORS_ORIGINS", "http://localhost:5173"), ",")
	srv := &http.Server{
		Addr:    getEnv("LISTEN_ADDR", ":8080"),
		Handler: corsMiddleware(origins, mux),
	}

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigs
		log.Println("shutdown signal received")
		shutdownCtx, c := context.WithTimeout(context.Background(), 5*time.Second)
		defer c()
		_ = srv.Shutdown(shutdownCtx)
		cancel()
	}()

	log.Printf("argus listening on %s (db=%s)", srv.Addr, dbPath)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server: %v", err)
	}
}

func handleCandidate(ctx context.Context, candidate correlation.IncidentCandidate, client *diagnosis.Client, st *store.Store) {
	log.Printf("incident candidate: id=%s service=%s signal=%s sigma=%.1f",
		candidate.IncidentID, candidate.Anomaly.Service, candidate.Anomaly.Signal, candidate.Anomaly.DeviationSigma)

	candidateJSON, _ := json.Marshal(candidate)
	samples := client.DiagnoseN(ctx, string(candidateJSON), 5)
	agg := diagnosis.Aggregate(samples)


	log.Printf("diagnosed: id=%s mode=%s confidence=%.2f signal=%q used=%d failed=%d",
	candidate.IncidentID, agg.Mode, agg.Confidence,
	agg.AgreementSignal, agg.SamplesUsed, agg.SamplesFailed)

	var predBytes json.RawMessage
	if agg.Mode != "novel" && agg.PrimaryCause != nil {
		metrics, anomaly, _ := diagnosis.ExtractAvailableMetrics(string(candidateJSON))
		pred, err := client.GeneratePredicate(ctx, agg, anomaly, metrics)
		if err != nil {
			log.Printf("predicate error: %v", err)
		} else if pred != nil {
			predBytes, _ = json.Marshal(pred)
		}
	}

	aggBytes, _ := json.Marshal(agg)

	inc := store.Incident{
		IncidentID:      candidate.IncidentID,
		ProjectID:       candidate.ProjectID,
		FiredAt:         candidate.FiredAt,
		AffectedService: candidate.Anomaly.Service,
		Signal:          candidate.Anomaly.Signal,
		Mode:            agg.Mode,
		Confidence:      agg.Confidence,
		Diagnosis:       aggBytes,
		Verification:    predBytes,
		CreatedAt:       time.Now().UTC(),
	}

	if err := st.Insert(inc); err != nil {
		log.Printf("store insert error: %v", err)
		return
	}
	log.Printf("persisted incident %s", inc.IncidentID)
}

func corsMiddleware(origins []string, next http.Handler) http.Handler {
	allowed := make(map[string]bool, len(origins))
	for _, o := range origins {
		allowed[strings.TrimSpace(o)] = true
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if allowed[origin] {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, body interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func getEnv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}