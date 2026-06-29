package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/k1ngalph0x/argus/internal/correlation"
	"github.com/k1ngalph0x/argus/internal/event"
)

func main() {
	out := os.Stdout
	enc := json.NewEncoder(out)

	now := time.Now().Add(-30 * time.Minute)

	baseErrorRate := 4.2
	for i := 0; i < 60; i++ {
		ts := now.Add(time.Duration(i) * 30 * time.Second)
		value := baseErrorRate + rand.NormFloat64()*0.5
		enc.Encode(metricEvent(ts, "payment-svc", "error_rate", value))
	}

	deployTS := now.Add(28 * time.Minute)
	enc.Encode(deployEvent(deployTS, "notification-svc", 4521,
		"Switch consumer group offset to latest",
		"Changed kafka.consumer.group.id offset_reset from 'earliest' to 'latest'"))

	spikeStart := deployTS.Add(18 * time.Second)
	for i := 0; i < 5; i++ {
		ts := spikeStart.Add(time.Duration(i*5) * time.Second)
		value := 847.0 + rand.NormFloat64()*20
		enc.Encode(metricEvent(ts, "payment-svc", "error_rate", value))
	}

	enc.Encode(logEvent(spikeStart, "notification-svc",
		"kafka: consumer group rebalance in progress", 1247))
	enc.Encode(logEvent(spikeStart.Add(15*time.Second), "payment-svc",
		"context deadline exceeded calling notification-svc", 891))

	for i := 0; i < 3; i++ {
		ts := spikeStart.Add(time.Duration(i*10) * time.Second)
		value := 12.0 + float64(i)*15000
		enc.Encode(metricEvent(ts, "notification-svc", "kafka_consumer_lag", value))
	}

	fmt.Fprintln(os.Stderr, "Generated test event stream — pipe to correlate-and-diagnose")
}

func metricEvent(ts time.Time, service, metric string, value float64) correlation.IncidentEvent {
	return correlation.IncidentEvent{
		EventID:    uuid.New().String(),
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

func deployEvent(ts time.Time, service string, pr int, title, diff string) correlation.IncidentEvent {
	return correlation.IncidentEvent{
		EventID:    uuid.New().String(),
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
			"files_changed": []string{"consumer/kafka.go", "config/kafka.yaml"},
		},
	}
}

func logEvent(ts time.Time, service, pattern string, count int) correlation.IncidentEvent {
	return correlation.IncidentEvent{
		EventID:    uuid.New().String(),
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