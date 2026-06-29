package event

import (
	"context"
	"time"
)

type EventSource string

const (
	SourcePrometheus EventSource = "prometheus"
	SourceGitHub     EventSource = "github"
	SourceLogs       EventSource = "logs"
)


type EventType string

const (
	TypeMetric     EventType = "metric"
	TypeDeploy     EventType = "deploy"
	TypeLogPattern EventType = "log_pattern"
)

type IncidentEvent struct {
	EventID    string                 `json:"event_id"`
	ProjectID  string                 `json:"project_id"` 
	Type       EventType              `json:"type"`
	Service    string                 `json:"service"`
	Source     EventSource            `json:"source"`
	Timestamp  time.Time              `json:"timestamp"`
	IngestedAt time.Time              `json:"ingested_at"`
	Payload    map[string]interface{} `json:"payload"`
}


type Publisher interface {
	Publish(ctx context.Context, evt IncidentEvent) error
}

type MetricSamplePayload struct {
	MetricName string            `json:"metric_name"`
	Value      float64           `json:"value"`
	Labels     map[string]string `json:"labels"`
}

type DeployPayload struct {
	PRNumber     int       `json:"pr_number"`
	Title        string    `json:"title"`
	MergedAt     time.Time `json:"merged_at"`
	FilesChanged []string  `json:"files_changed"`
	DiffSummary  string    `json:"diff_summary"`
	Author       string    `json:"author"`
	Repo         string    `json:"repo"`
}

type LogPatternPayload struct {
	Pattern   string    `json:"pattern"`
	Count     int       `json:"count"`
	Level     string    `json:"level"`
	FirstSeen time.Time `json:"first_seen"`
	LastSeen  time.Time `json:"last_seen"`
	Example   string    `json:"example"`
}