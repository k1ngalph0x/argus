package otlp

import (
	"context"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/golang/snappy"
	"github.com/google/uuid"
	"github.com/k1ngalph0x/argus/internal/event"
	"github.com/k1ngalph0x/argus/internal/project"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	colmetricspb "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	commonpb "go.opentelemetry.io/proto/otlp/common/v1"
	metricspb "go.opentelemetry.io/proto/otlp/metrics/v1"
)

type Connector struct {
	publisher event.Publisher
	projects  *project.Store
}

func New(pub event.Publisher, projects *project.Store) *Connector {
	return &Connector{publisher: pub, projects: projects}
}

var nameMap = map[string]string{
	"http.server.request.duration": "http_request_duration_p99",
	"http.server.duration":         "http_request_duration_p99", 
	"http.server.errors":  "error_rate",
	"error.rate":          "error_rate",
	"error_rate":          "error_rate",

	"db.client.operation.duration": "db_query_p99",
}


func mapName(otelName string) (string, bool) {
	if v, ok := nameMap[otelName]; ok {
		return v, true
	}
	switch otelName {
	case "error_rate", "http_request_duration_p99", "kafka_consumer_lag",
		"db_active_connections", "db_query_p99":
		return otelName, true
	}
	return "", false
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

	if enc := r.Header.Get("Content-Encoding"); enc == "gzip" {
		dec, err := gunzip(body)
		if err != nil {
			http.Error(w, "gzip decode: "+err.Error(), http.StatusBadRequest)
			return
		}
		body = dec
	} else if enc == "snappy" {
		if dec, e := snappy.Decode(nil, body); e == nil {
			body = dec
		}
	}

	var req colmetricspb.ExportMetricsServiceRequest
	ct := r.Header.Get("Content-Type")
	switch {
	case strings.Contains(ct, "application/json"):
		if err := protojson.Unmarshal(body, &req); err != nil {
			http.Error(w, "json unmarshal: "+err.Error(), http.StatusBadRequest)
			return
		}
	default:
		if err := proto.Unmarshal(body, &req); err != nil {
			http.Error(w, "proto unmarshal: "+err.Error(), http.StatusBadRequest)
			return
		}
	}

	ctx := r.Context()
	projectID := project.FromContext(ctx)
	published := c.process(ctx, &req, projectID)

	w.Header().Set("Content-Type", ct)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("{}")) 

	if published == 0 {
		log.Printf("[otlp] project=%s received metrics but published 0 events "+
			"(no recognized metric names — see nameMap)", projectID)
	}
}

func (c *Connector) process(ctx context.Context, req *colmetricspb.ExportMetricsServiceRequest, projectID string) int {
	published := 0
	for _, rm := range req.ResourceMetrics {
		service := serviceFromResource(rm.Resource)
		for _, sm := range rm.ScopeMetrics {
			for _, m := range sm.Metrics {
				internalName, ok := mapName(m.Name)
				if !ok {
					continue
				}
				for _, evt := range c.metricToEvents(m, internalName, service, projectID) {
					if err := c.publisher.Publish(ctx, evt); err != nil {
						log.Printf("[otlp] publish error: %v", err)
						continue
					}
					published++
				}
			}
		}
	}
	return published
}

func (c *Connector) metricToEvents(m *metricspb.Metric, internalName, fallbackService, projectID string) []event.IncidentEvent {
	var out []event.IncidentEvent

	emit := func(svc string, value float64, tsNanos uint64, attrs []*commonpb.KeyValue) {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return
		}
		if svc == "" {
			svc = fallbackService
		}
		if svc == "" {
			return 
		}
		out = append(out, event.IncidentEvent{
			EventID:    uuid.NewString(),
			ProjectID:  projectID,
			Type:       event.TypeMetric,
			Service:    svc,
			Source:     event.SourcePrometheus, 
			Timestamp:  time.Unix(0, int64(tsNanos)).UTC(),
			IngestedAt: time.Now().UTC(),
			Payload: map[string]interface{}{
				"metric_name": internalName,
				"value":       value,
				"labels":      attrsToLabels(attrs),
			},
		})
	}

	switch data := m.Data.(type) {
	case *metricspb.Metric_Gauge:
		for _, dp := range data.Gauge.DataPoints {
			emit(serviceFromAttrs(dp.Attributes, fallbackService), numberValue(dp), dp.TimeUnixNano, dp.Attributes)
		}
	case *metricspb.Metric_Sum:
		for _, dp := range data.Sum.DataPoints {
			emit(serviceFromAttrs(dp.Attributes, fallbackService), numberValue(dp), dp.TimeUnixNano, dp.Attributes)
		}
	case *metricspb.Metric_Histogram:
		for _, dp := range data.Histogram.DataPoints {
			if dp.Count == 0 {
				continue
			}
			mean := dp.GetSum() / float64(dp.Count)
			emit(serviceFromAttrs(dp.Attributes, fallbackService), mean, dp.TimeUnixNano, dp.Attributes)
		}
	default:
	}
	return out
}

func numberValue(dp *metricspb.NumberDataPoint) float64 {
	switch v := dp.Value.(type) {
	case *metricspb.NumberDataPoint_AsDouble:
		return v.AsDouble
	case *metricspb.NumberDataPoint_AsInt:
		return float64(v.AsInt)
	}
	return math.NaN()
}


func serviceFromResource(res interface {
	GetAttributes() []*commonpb.KeyValue
}) string {
	if res == nil {
		return ""
	}
	for _, kv := range res.GetAttributes() {
		if kv.Key == "service.name" {
			return strings.ToLower(kv.Value.GetStringValue())
		}
	}
	return ""
}

func serviceFromAttrs(attrs []*commonpb.KeyValue, fallback string) string {
	for _, kv := range attrs {
		if kv.Key == "service.name" || kv.Key == "service" {
			if s := kv.Value.GetStringValue(); s != "" {
				return strings.ToLower(s)
			}
		}
	}
	return fallback
}

func attrsToLabels(attrs []*commonpb.KeyValue) map[string]string {
	labels := make(map[string]string, len(attrs))
	for _, kv := range attrs {
		labels[kv.Key] = kv.Value.GetStringValue()
	}
	return labels
}

func gunzip(b []byte) ([]byte, error) {
	return gunzipImpl(b)
}

func (c *Connector) ServeDefault() http.Handler {
	return project.Default(http.HandlerFunc(c.ServeHTTP))
}

func _unused() { fmt.Sprint("") } 