package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"time"

	"google.golang.org/protobuf/proto"

	colmetricspb "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	commonpb "go.opentelemetry.io/proto/otlp/common/v1"
	metricspb "go.opentelemetry.io/proto/otlp/metrics/v1"
	resourcepb "go.opentelemetry.io/proto/otlp/resource/v1"
)

var (
	base    = flag.String("base", "http://localhost:8080", "argus base URL")
	service = flag.String("service", "payment-svc", "service.name (must match across metric + deploy)")
	metric  = flag.String("metric", "http.server.request.duration", "OTel metric name (auto-mapped)")
)

func main() {
	flag.Parse()
	rand.Seed(time.Now().UnixNano())

	token, projectID := createProject(*base, "e2e-"+fmt.Sprint(time.Now().Unix()))
	log.Printf("created project=%s token=%s", projectID, token)

	otlpURL := fmt.Sprintf("%s/otlp/%s/v1/metrics", *base, token)
	ghURL := fmt.Sprintf("%s/v1/%s/github", *base, token)

	start := time.Now().Add(-25 * time.Minute)
	spikeAt := start.Add(21 * time.Minute)
	deployAt := spikeAt.Add(-90 * time.Second) 
	logAt := spikeAt.Add(-20 * time.Second)

	log.Printf("[1/4] sending 40 baseline metric points -> %s", otlpURL)
	for i := 0; i < 40; i++ {
		ts := start.Add(time.Duration(i) * 30 * time.Second)
		sendOTLP(otlpURL, *service, *metric, 4.0+rand.NormFloat64()*0.4, ts)
	}

	log.Printf("[2/4] sending GitHub deploy webhook -> %s", ghURL)
	sendGitHub(ghURL, *service, 4521, deployAt,
		"Switch payment-svc kafka consumer offset_reset to latest",
		"offset_reset earliest->latest: consumer skips unacked messages on rebalance")

	log.Printf("[3/4] sending Loki log evidence")
	sendLoki(fmt.Sprintf("%s/v1/%s/loki", *base, token), *service, logAt,
		"kafka: consumer group rebalance; committed offset ahead of processed")

	log.Printf("[4/4] sending spike (should fire anomaly)")
	for i := 0; i < 6; i++ {
		ts := spikeAt.Add(time.Duration(i*5) * time.Second)
		sendOTLP(otlpURL, *service, *metric, 38.0+rand.NormFloat64()*1.5, ts)
	}

	log.Printf("polling for diagnosis (up to 40s)...")
	inc := pollIncident(*base, projectID, 40*time.Second)
	if inc == nil {
		fail("no incident appeared — anomaly never fired or never persisted")
	}

	assertResult(inc)
}



func assertResult(inc map[string]interface{}) {
	diag, _ := inc["diagnosis"].(map[string]interface{})
	mode, _ := diag["mode"].(string)
	conf, _ := diag["confidence"].(float64)
	agree, _ := diag["agreement_signal"].(string)

	fmt.Println("\n==================== RESULT ====================")
	fmt.Printf("mode:        %s\n", mode)
	fmt.Printf("confidence:  %.2f\n", conf)
	fmt.Printf("agreement:   %s\n", agree)

	pass := true
	check := func(cond bool, msg string) {
		if cond {
			fmt.Printf("  PASS  %s\n", msg)
		} else {
			fmt.Printf("  FAIL  %s\n", msg)
			pass = false
		}
	}

	check(mode == "confident", "mode is confident (clear deploy evidence)")

	if pc, ok := diag["primary_cause"].(map[string]interface{}); ok {
		desc, _ := pc["description"].(string)
		fmt.Printf("cause:       %s\n", desc)
		if art, ok := pc["implicated_artifact"].(map[string]interface{}); ok {
			id, _ := art["identifier"].(string)
			fmt.Printf("artifact:    %v\n", art)
			check(contains(id, "4521") || contains(desc, "4521") || contains(desc, "offset"),
				"diagnosis implicates the deploy we sent (PR 4521 / offset_reset)")
		}
	} else {
		check(false, "primary_cause present")
	}

	check(conf > 0 && conf <= 0.92, "confidence within structural bounds (0–0.92)")

	fmt.Println("===============================================")
	if pass {
		fmt.Println("✅  END-TO-END PASS — real connectors → correlation → confident diagnosis")
		os.Exit(0)
	}
	fmt.Println("❌  END-TO-END FAIL — see failed checks above")
	os.Exit(1)
}


func sendOTLP(url, service, metricName string, value float64, ts time.Time) {
	req := &colmetricspb.ExportMetricsServiceRequest{
		ResourceMetrics: []*metricspb.ResourceMetrics{{
			Resource: &resourcepb.Resource{Attributes: []*commonpb.KeyValue{{
				Key:   "service.name",
				Value: &commonpb.AnyValue{Value: &commonpb.AnyValue_StringValue{StringValue: service}},
			}}},
			ScopeMetrics: []*metricspb.ScopeMetrics{{Metrics: []*metricspb.Metric{{
				Name: metricName,
				Data: &metricspb.Metric_Gauge{Gauge: &metricspb.Gauge{
					DataPoints: []*metricspb.NumberDataPoint{{
						TimeUnixNano: uint64(ts.UnixNano()),
						Value:        &metricspb.NumberDataPoint_AsDouble{AsDouble: value},
					}},
				}},
			}}}},
		}},
	}
	body, _ := proto.Marshal(req)
	post(url, "application/x-protobuf", body, nil)
}

func sendGitHub(url, service string, pr int, mergedAt time.Time, title, body string) {
	payload := map[string]interface{}{
		"action": "closed",
		"number": pr,
		"pull_request": map[string]interface{}{
			"number":        pr,
			"title":         title,
			"merged":        true,
			"merged_at":     mergedAt.Format(time.RFC3339),
			"body":          body,
			"html_url":      fmt.Sprintf("https://github.com/acme/%s/pull/%d", service, pr),
			"head":          map[string]string{"ref": "fix", "sha": "abc1234"},
			"base":          map[string]string{"ref": "main"},
			"changed_files": 2,
			"additions":     14,
			"deletions":     3,
		},
		"repository": map[string]string{"name": service, "full_name": "acme/" + service},
	}
	b, _ := json.Marshal(payload)
	post(url, "application/json", b, map[string]string{"X-GitHub-Event": "pull_request"})
}

func sendLoki(url, service string, ts time.Time, line string) {
	values := make([][]string, 0, 12)
	for i := 0; i < 12; i++ {
		values = append(values, []string{fmt.Sprint(ts.Add(time.Duration(i)*time.Second).UnixNano()), line})
	}
	payload := map[string]interface{}{
		"streams": []map[string]interface{}{{
			"stream": map[string]string{"service": service},
			"values": values,
		}},
	}
	b, _ := json.Marshal(payload)
	post(url, "application/json", b, nil)
}


func createProject(base, name string) (token, projectID string) {
	b, _ := json.Marshal(map[string]string{"name": name})
	resp := post(base+"/api/projects", "application/json", b, nil)
	var out struct {
		Project struct {
			ProjectID   string `json:"project_id"`
			IngestToken string `json:"ingest_token"`
		} `json:"project"`
	}
	json.Unmarshal(resp, &out)
	if out.Project.IngestToken == "" {
		fail("could not create project / parse token — is argus running on " + base + "?")
	}
	return out.Project.IngestToken, out.Project.ProjectID
}

func pollIncident(base, projectID string, timeout time.Duration) map[string]interface{} {
	deadline := time.Now().Add(timeout)
	url := fmt.Sprintf("%s/api/incidents?project=%s", base, projectID)
	for time.Now().Before(deadline) {
		resp, err := http.Get(url)
		if err == nil {
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			var out struct {
				Incidents []map[string]interface{} `json:"incidents"`
			}
			if json.Unmarshal(body, &out) == nil && len(out.Incidents) > 0 {
				return out.Incidents[0]
			}
		}
		time.Sleep(2 * time.Second)
	}
	return nil
}

func post(url, contentType string, body []byte, headers map[string]string) []byte {
	req, _ := http.NewRequest("POST", url, bytes.NewReader(body))
	req.Header.Set("Content-Type", contentType)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fail(fmt.Sprintf("POST %s failed: %v", url, err))
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		fail(fmt.Sprintf("POST %s -> HTTP %d: %s", url, resp.StatusCode, string(out)))
	}
	return out
}

func contains(s, sub string) bool { return len(s) >= len(sub) && bytes.Contains([]byte(s), []byte(sub)) }
func fail(msg string)             { fmt.Println("❌ " + msg); os.Exit(1) }