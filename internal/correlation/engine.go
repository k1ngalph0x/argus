package correlation

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
)

const (
	deployLookback     = 4 * time.Hour
	logPatternLookback = 5 * time.Minute
	metricLookback     = 5 * time.Minute
	//postAnomalyWindow = 60 * time.Second
	topLogPatternsLimit = 8
	anomalyDuration     = 30 * time.Second
)


type Engine struct {
	window   *Window
	detector *Detector
	graph    *ServiceGraph
	output   chan IncidentCandidate
}

func NewEngine(dbPath, graphPath string, outputBuffer int) (*Engine, error) {
	w, err := NewWindow(dbPath)
	if err != nil {
		return nil, fmt.Errorf("open window: %w", err)
	}

	g, err := LoadGraph(graphPath)
	if err != nil {
		w.Close()
		return nil, fmt.Errorf("load graph: %w", err)
	}

	return &Engine{
		window:   w,
		detector: NewDetector(),
		graph:    g,
		output:   make(chan IncidentCandidate, outputBuffer),
	}, nil
}


func (e *Engine) Process(evt IncidentEvent) error {
	if err := e.window.Append(evt); err != nil {
		return err
	}

	if evt.Type != "metric" {
		log.Printf("[recv] project=%s type=%s service=%s ts=%s", evt.ProjectID, evt.Type, evt.Service, evt.Timestamp.Format("15:04:05.000"))
		return nil
	}

	bytes, _ := jsonMarshal(evt.Payload)
	var sample MetricSample
	if err := jsonUnmarshal(bytes, &sample); err != nil {
		return nil
	}
	if !isWatchedMetric(sample.MetricName) {
		return nil
	}

	key := BaselineKey{ProjectID: evt.ProjectID, Service: evt.Service, Metric: sample.MetricName}
	anomaly := e.detector.Observe(key, sample.Value, evt.Timestamp)
	if anomaly == nil {
		if b, ok := e.detector.GetBaseline(key); ok {
			log.Printf("[skip] project=%s service=%s metric=%s value=%.2f mean=%.4f stddev=%.4f samples=%d",
				evt.ProjectID, evt.Service, sample.MetricName, sample.Value, b.Mean, b.StdDev, b.Samples)
		}
		return nil
	}

	log.Printf("[ANOMALY] project=%s service=%s metric=%s value=%.2f sigma=%.2f",
		evt.ProjectID, evt.Service, sample.MetricName, sample.Value, anomaly.DeviationSigma)

	candidate := e.buildCandidate(anomaly)
	select {
	case e.output <- candidate:
	default:
		log.Printf("[warn] output channel full, dropping candidate %s", candidate.IncidentID)
	}
	return nil
}


func (e *Engine) Output() <-chan IncidentCandidate {
	return e.output
}

func jsonMarshal(v interface{}) ([]byte, error)   { return json.Marshal(v) }
func jsonUnmarshal(data []byte, v interface{}) error { return json.Unmarshal(data, v) }


func (e *Engine) buildCandidate(a *Anomaly) IncidentCandidate {
	projectID := a.Key.ProjectID
	affectedServices := e.graph.ServicesInBlastRadius(a.Key.Service)
	serviceMap := e.graph.AffectedSubgraph(a.Key.Service)

	recentDeploys := e.window.RecentDeploysBefore(projectID, a.Timestamp, deployLookback, affectedServices)
	logPatterns := e.window.LogPatternsBefore(projectID, a.Timestamp, affectedServices, logPatternLookback, topLogPatternsLimit)
	relatedMetrics := e.gatherRelatedMetrics(projectID, a.Timestamp, a.Key.Service)

	log.Printf("[candidate] project=%s service=%s deploys=%d logs=%d metrics=%d",
		projectID, a.Key.Service, len(recentDeploys), len(logPatterns), len(relatedMetrics))

	return IncidentCandidate{
		IncidentID: fmt.Sprintf("inc_%s_%s", a.Timestamp.Format("2006_01_02_150405"), uuid.New().String()[:8]),
		ProjectID:  projectID,
		FiredAt:    a.Timestamp,
		Anomaly: AnomalyDetails{
			Service:         a.Key.Service,
			Signal:          a.Key.Metric,
			Baseline:        a.Baseline,
			Observed:        a.ObservedValue,
			DeviationSigma:  a.DeviationSigma,
			DurationSeconds: int(anomalyDuration.Seconds()),
		},
		ServiceContext: ServiceContext{ServiceMap: serviceMap, RecentDeploys: recentDeploys},
		Telemetry:      TelemetrySnapshot{TopLogPatterns: logPatterns, RelatedMetrics: relatedMetrics},
	}
}


func (e *Engine) gatherRelatedMetrics(projectID string, anchor time.Time, service string) []RelatedMetric {
	var result []RelatedMetric
	for _, metric := range watchedMetrics {
		samples := e.window.MetricSamplesBefore(projectID, anchor, service, metric, metricLookback)
		if len(samples) < 2 {
			continue
		}
		first := samples[0].Value
		last := samples[len(samples)-1].Value
		result = append(result, RelatedMetric{
			Metric:  metric,
			Service: service,
			Change:  fmt.Sprintf("%.1f -> %.1f over %s", first, last, metricLookback),
		})
	}
	return result
}

func (e *Engine) Close() error {
	close(e.output)
	return e.window.Close()
}

var watchedMetrics = []string{
	"error_rate",
	"http_request_duration_p99",
	"kafka_consumer_lag",
	"db_active_connections",
	"db_query_p99",
}

func (e *Engine) Baselines() []BaselineSnapshot { 
	return e.detector.Snapshot() 
}

func isWatchedMetric(name string) bool {
	for _, m := range watchedMetrics {
		if m == name {
			return true
		}
	}
	return false
}