package prometheus

import (
	"context"
	"fmt"
	"io"
	"math"
	"net/http"
	"time"

	"github.com/golang/protobuf/proto"
	"github.com/golang/snappy"
	"github.com/google/uuid"
	"github.com/k1ngalph0x/argus/internal/event"
	"github.com/k1ngalph0x/argus/internal/project"
	"github.com/prometheus/prometheus/prompb"
)

type Connector struct {
	publisher event.Publisher
	projects            *project.Store
	errorRateThreshold float64
	latencyP99Threshold float64
}

func New(pub event.Publisher, projects *project.Store) *Connector {
	return &Connector{
		publisher: pub, 
		projects: projects, 
		errorRateThreshold: 10.0, 
		latencyP99Threshold: 1000.0,
	}
}

func (c *Connector) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "read body: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	decoded, err := snappy.Decode(nil, body)
	if err != nil {
		http.Error(w, "snappy decode: "+err.Error(), http.StatusBadRequest)
		return
	}

	var req prompb.WriteRequest
	if err := proto.Unmarshal(decoded, &req); err != nil {
		http.Error(w, "proto unmarshal: "+err.Error(), http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	published := 0
	projectID := project.FromContext(r.Context())
	for _, ts := range req.Timeseries {
		if c.shouldPublish(ts) {
			evt := c.timeseriesToEvent(ts, projectID)
			if err := c.publisher.Publish(ctx, evt); err != nil {
				fmt.Printf("publish error: %v\n", err)
				continue
			}
			published++
		}
	}

	w.WriteHeader(http.StatusNoContent)
}

func (c *Connector) shouldPublish(ts prompb.TimeSeries) bool {
	metricName := labelValue(ts.Labels, "__name__")
	if metricName == "" {
		return false
	}

	relevantMetrics := map[string]bool{
		"http_requests_total":                  true,
		"http_request_duration_seconds":        true,
		"http_request_duration_seconds_bucket": true,
		"kafka_consumer_lag":                   true,
		"kafka_consumer_group_lag":             true,
		"db_connections_active":                true,
		"db_query_duration_seconds":            true,
		"error_rate":                           true,
		"errors_total":                         true,
		"http_request_duration_p99":            true, 
	}

	if !relevantMetrics[metricName] {
		return false
	}

	if len(ts.Samples) == 0 {
		return false
	}

	latest := ts.Samples[len(ts.Samples)-1].Value
	if math.IsNaN(latest) || math.IsInf(latest, 0) {
		return false
	}

	return true
}

func (c *Connector) timeseriesToEvent(ts prompb.TimeSeries, projectID string) event.IncidentEvent {
	metricName := labelValue(ts.Labels, "__name__")
	service := labelValue(ts.Labels, "service")
	if service == "" {
		service = labelValue(ts.Labels, "job")
	}
	if service == "" {
		service = labelValue(ts.Labels, "kubernetes_pod_name")
	}

	latest := ts.Samples[len(ts.Samples)-1]

	labels := make(map[string]string)
	for _, l := range ts.Labels {
		labels[l.Name] = l.Value
	}

	return event.IncidentEvent{
		EventID:    uuid.NewString(),
		ProjectID:  projectID,
		Type:       event.TypeMetric,
		Service:    service,
		Source:     event.SourcePrometheus,
		Timestamp: time.Unix(0, latest.Timestamp*int64(time.Millisecond)).UTC(),
		IngestedAt: time.Now().UTC(),
		Payload: map[string]interface{}{
			"metric_name": metricName,
			"value":       latest.Value,
			"labels":      labels,
		},
	}
}

func labelValue(labels []prompb.Label, name string) string {
	for _, l := range labels {
		if l.Name == name {
			return l.Value
		}
	}
	return ""
}

func (c *Connector) ListenAndServe(ctx context.Context, addr string) error {
	mux := http.NewServeMux()
	mux.Handle("POST /v1/{token}/prometheus/write", c.projects.Tokenized(http.HandlerFunc(c.ServeHTTP)))
	mux.Handle("POST /api/v1/write", project.Default(http.HandlerFunc(c.ServeHTTP)))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK); w.Write([]byte("ok")) })

	srv := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	fmt.Printf("prometheus connector listening on %s\n", addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}