package demo

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/google/uuid"
	"github.com/k1ngalph0x/argus/internal/event"
)


func Run(ctx context.Context, pub event.Publisher, projectID, scenario string) error {
	if projectID == "" {
		projectID = "default"
	}

	var events []event.IncidentEvent
	switch scenario {
	case "kafka_deploy", "":
		events = deployScenario(projectID)
	case "external_outage":
		events = externalOutageScenario(projectID)
	case "infra_failure":
		events = infraFailureScenario(projectID)
	default:
		return fmt.Errorf("unknown scenario %q", scenario)
	}

	for _, evt := range events {
		if err := pub.Publish(ctx, evt); err != nil {
			return err
		}
	}
	return nil
}

func baseline(projectID, service, metric string, mean float64, start time.Time) []event.IncidentEvent {
	out := make([]event.IncidentEvent, 0, 40)
	for i := 0; i < 40; i++ {
		ts := start.Add(time.Duration(i) * 30 * time.Second)
		out = append(out, metricEvent(projectID, ts, service, metric, mean+rand.NormFloat64()*0.5))
	}
	return out
}


func spike(projectID, service, metric string, value float64, start time.Time) []event.IncidentEvent {
	out := make([]event.IncidentEvent, 0, 6)
	for i := 0; i < 6; i++ {
		ts := start.Add(time.Duration(i*5) * time.Second)
		out = append(out, metricEvent(projectID, ts, service, metric, value+rand.NormFloat64()*1.5))
	}
	return out
}


func deployScenario(projectID string) []event.IncidentEvent {
	start := time.Now().Add(-25 * time.Minute)
	evts := baseline(projectID, "payment-svc", "error_rate", 4.0, start)

	spikeStart := start.Add(21 * time.Minute) 
	evts = append(evts,
		deployEvent(projectID, spikeStart.Add(-90*time.Second), "payment-svc", 4521,
			"Switch payment-svc kafka consumer offset_reset to latest",
			"offset_reset earliest->latest: consumer now skips unacked messages on "+
				"rebalance, dropping in-flight payment confirmations"),
		logEvent(projectID, spikeStart.Add(-15*time.Second), "payment-svc",
			"kafka: consumer group rebalance; committed offset ahead of processed", 1247),
	)
	evts = append(evts, spike(projectID, "payment-svc", "error_rate", 38.0, spikeStart)...)
	return evts
}


func externalOutageScenario(projectID string) []event.IncidentEvent {
	start := time.Now().Add(-25 * time.Minute)
	evts := baseline(projectID, "billing-svc", "error_rate", 3.0, start)

	spikeStart := start.Add(21 * time.Minute)
	evts = append(evts,
		logEvent(projectID, spikeStart.Add(-20*time.Second), "billing-svc",
			"stripe-api request timeout after 30000ms; circuit breaker open", 932),
	)
	evts = append(evts, spike(projectID, "billing-svc", "error_rate", 26.0, spikeStart)...)
	return evts
}

func infraFailureScenario(projectID string) []event.IncidentEvent {
	start := time.Now().Add(-25 * time.Minute)
	evts := baseline(projectID, "user-api", "error_rate", 2.5, start)

	spikeStart := start.Add(21 * time.Minute)
	evts = append(evts, spike(projectID, "user-api", "error_rate", 22.0, spikeStart)...)
	return evts
}

func metricEvent(projectID string, ts time.Time, service, metric string, value float64) event.IncidentEvent {
	return event.IncidentEvent{
		EventID:    uuid.NewString(),
		ProjectID:  projectID,
		Timestamp:  ts,
		IngestedAt: time.Now().UTC(),
		Source:     event.SourcePrometheus,
		Service:    service,
		Type:       event.TypeMetric,
		Payload: map[string]interface{}{
			"metric_name": metric,
			"value":       value,
			"labels":      map[string]string{},
		},
	}
}

func deployEvent(projectID string, ts time.Time, service string, pr int, title, diff string) event.IncidentEvent {
	return event.IncidentEvent{
		EventID:    uuid.NewString(),
		ProjectID:  projectID,
		Timestamp:  ts,
		IngestedAt: time.Now().UTC(),
		Source:     event.SourceGitHub,
		Service:    service,
		Type:       event.TypeDeploy,
		Payload: map[string]interface{}{
			"pr_number":     pr,
			"merged_at":     ts,
			"title":         title,
			"diff_summary":  diff,
			"files_changed": []string{"payment-svc/consumer.go", "payment-svc/kafka.yaml"},
		},
	}
}

func logEvent(projectID string, ts time.Time, service, pattern string, count int) event.IncidentEvent {
	return event.IncidentEvent{
		EventID:    uuid.NewString(),
		ProjectID:  projectID,
		Timestamp:  ts,
		IngestedAt: time.Now().UTC(),
		Source:     event.SourceLogs,
		Service:    service,
		Type:       event.TypeLogPattern,
		Payload: map[string]interface{}{
			"pattern":    pattern,
			"count":      count,
			"first_seen": ts,
			"last_seen":  ts,
		},
	}
}