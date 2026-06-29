package correlation

import (
	"time"

	"github.com/k1ngalph0x/argus/internal/event"
)

type IncidentEvent = event.IncidentEvent

type MetricSample struct {
	MetricName string            `json:"metric_name"`
	Value      float64           `json:"value"`
	Labels     map[string]string `json:"labels"`
}

type DeployEvent struct {
	PRNumber     int       `json:"pr_number"`
	MergedAt     time.Time `json:"merged_at"`
	Title        string    `json:"title"`
	FilesChanged []string  `json:"files_changed"`
	DiffSummary  string    `json:"diff_summary"`
	Repo         string    `json:"repo"`
}

type LogPattern struct {
	Pattern   string    `json:"pattern"`
	Count     int       `json:"count"`
	FirstSeen time.Time `json:"first_seen"`
	LastSeen  time.Time `json:"last_seen"`
}

type IncidentCandidate struct {
	IncidentID     string            `json:"incident_id"`
	ProjectID      string            `json:"project_id"` 
	FiredAt        time.Time         `json:"fired_at"`
	Anomaly        AnomalyDetails    `json:"anomaly"`
	ServiceContext ServiceContext    `json:"service_context"`
	Telemetry      TelemetrySnapshot `json:"telemetry"`
	PriorIncidents []string          `json:"prior_incidents,omitempty"`
}

type AnomalyDetails struct {
	Service         string  `json:"service"`
	Signal          string  `json:"signal"`
	Baseline        float64 `json:"baseline"`
	Observed        float64 `json:"observed"`
	DeviationSigma  float64 `json:"deviation_sigma"`
	DurationSeconds int     `json:"duration_seconds"`
}

type ServiceContext struct {
	ServiceMap    map[string]ServiceNode `json:"service_map"`
	RecentDeploys []DeployEvent          `json:"recent_deploys"`
}

type ServiceNode struct {
	DependsOn    []string `json:"depends_on"`
	DependedOnBy []string `json:"depended_on_by"`
}

type TelemetrySnapshot struct {
	TopLogPatterns []LogPatternWithService `json:"top_log_patterns"`
	RelatedMetrics []RelatedMetric         `json:"related_metrics"`
}

type LogPatternWithService struct {
	Pattern   string    `json:"pattern"`
	Service   string    `json:"service"`
	Count     int       `json:"count"`
	FirstSeen time.Time `json:"first_seen"`
}

type RelatedMetric struct {
	Metric  string `json:"metric"`
	Service string `json:"service"`
	Topic   string `json:"topic,omitempty"`
	Change  string `json:"change"`
}