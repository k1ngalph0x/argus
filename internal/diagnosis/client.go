package diagnosis

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/joho/godotenv"
)

func init(){
	err := godotenv.Load()
    if err != nil {
        log.Println("No .env file found")
    }
}

const (
	anthropicAPIURL = "https://api.anthropic.com/v1/messages"
	defaultModel    = "claude-haiku-4-5-20251001"
	maxTokens       = 2000
	temperature     = 0.7
	callTimeout     = 30 * time.Second
)


type Sample struct {
	SampleID    int             `json:"sample_id"`
	RawOutput   json.RawMessage `json:"raw_output"`
	Parsed      *Diagnosis      `json:"parsed"`
	LatencyMs   int64           `json:"latency_ms"`
	InputTokens int             `json:"input_tokens"`
	OutputTokens int            `json:"output_tokens"`
	Err         error           `json:"-"`
}

type Diagnosis struct {
	NovelPattern         bool                   `json:"novel_pattern"`
	PrimaryCause         *PrimaryCause          `json:"primary_cause,omitempty"`
	AlternativeHypotheses []AlternativeHypothesis `json:"alternative_hypotheses"`
	ReasoningSummary     string                 `json:"reasoning_summary"`
	InvestigationQueries []InvestigationQuery   `json:"investigation_queries,omitempty"`
}

type PrimaryCause struct {
	Description            string             `json:"description"`
	Category               string             `json:"category"`
	ImplicatedArtifact     ImplicatedArtifact `json:"implicated_artifact"`
	ConfidenceSelfReported float64            `json:"confidence_self_reported"`
	Evidence               []string           `json:"evidence"`
}

type ImplicatedArtifact struct {
	Type       string `json:"type"`
	Identifier string `json:"identifier"`
}

type AlternativeHypothesis struct {
	Description            string   `json:"description"`
	ConfidenceSelfReported float64  `json:"confidence_self_reported"`
	EvidenceFor            []string `json:"evidence_for"`
	EvidenceAgainst        []string `json:"evidence_against"`
}


type InvestigationQuery struct {
	QueryType           string `json:"query_type"`
	Query               string `json:"query"`
	WhatItWouldTellYou  string `json:"what_it_would_tell_you"`
}

type Client struct {
	apiKey       string
	model        string
	systemPrompt string
	toolSchema   map[string]interface{}
	httpClient   *http.Client
}

type VerificationPredicate struct {
	Feasible            bool    `json:"feasible"`
	UnfeasibilityReason string  `json:"unfeasibility_reason,omitempty"`
	PromQL              string  `json:"promql,omitempty"`
	ExpectedComparison  string  `json:"expected_comparison,omitempty"` // less_than, greater_than, equal_to, near_baseline
	ExpectedValue       float64 `json:"expected_value,omitempty"`
	CheckAfterSeconds   int     `json:"check_after_seconds,omitempty"`
	CheckTimeoutSeconds int     `json:"check_timeout_seconds,omitempty"`
	HumanExplanation    string  `json:"human_explanation"`
	GeneratedFromCause  string  `json:"generated_from_cause,omitempty"`
}

type PredicateGenerationInput struct {
	Diagnosis         *AggregatedDiagnosis `json:"diagnosis"`
	Anomaly           map[string]interface{} `json:"anomaly"`
	AvailableMetrics  []string `json:"available_metrics"`
}

func NewClient(systemPromptPath, toolSchemaPath string) (*Client, error) {
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("ANTHROPIC_API_KEY not set")
	}

	systemPrompt, err := os.ReadFile(systemPromptPath)
	if err != nil {
		return nil, fmt.Errorf("read system prompt: %w", err)
	}

	toolSchema := buildDiagnosisToolSchema()

	return &Client{
		apiKey:       apiKey,
		model:        defaultModel,
		systemPrompt: string(systemPrompt),
		toolSchema:   toolSchema,
		httpClient:   &http.Client{Timeout: callTimeout},
	}, nil
}

func (c *Client) Diagnose(ctx context.Context, incidentJSON string, sampleID int) Sample {
	start := time.Now()

	userMessage := fmt.Sprintf(
		"A production incident has been detected.\n\n%s\n\nDiagnose this incident. Use the diagnose_incident tool. Remember: honesty about uncertainty is more valuable than false confidence.",
		incidentJSON,
	)
	
	requestBody := map[string]interface{}{
		"model":       c.model,
		"max_tokens":  maxTokens,
		"temperature": temperature,
		"system":      c.systemPrompt,
		"messages": []map[string]string{
			{"role": "user", "content": userMessage},
		},
		"tools": []map[string]interface{}{c.toolSchema},
		"tool_choice": map[string]string{
			"type": "tool",
			"name": "diagnose_incident",
		},
	}

	requestBytes, _ := json.Marshal(requestBody)
	req, _ := http.NewRequestWithContext(ctx, "POST", anthropicAPIURL, bytes.NewReader(requestBytes))
	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("content-type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Sample{SampleID: sampleID, Err: err}
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	latency := time.Since(start).Milliseconds()

	if resp.StatusCode != 200 {
		return Sample{SampleID: sampleID, LatencyMs: latency, Err: fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))}
	}

	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		return Sample{SampleID: sampleID, LatencyMs: latency, Err: err}
	}

	var inputTok, outputTok int
	if usage, ok := response["usage"].(map[string]interface{}); ok {
		if v, ok := usage["input_tokens"].(float64); ok {
			inputTok = int(v)
		}
		if v, ok := usage["output_tokens"].(float64); ok {
			outputTok = int(v)
		}
	}

	content, ok := response["content"].([]interface{})
	if !ok {
		return Sample{SampleID: sampleID, LatencyMs: latency, Err: fmt.Errorf("no content in response")}
	}

	for _, block := range content {
	b := block.(map[string]interface{})
	if b["type"] == "tool_use" {
		inputBytes, _ := json.Marshal(b["input"])
		var d Diagnosis
		if err := json.Unmarshal(inputBytes, &d); err != nil {
			return Sample{SampleID: sampleID, LatencyMs: latency, Err: err, RawOutput: inputBytes}
		}
		return Sample{
			SampleID:     sampleID,
			RawOutput:    inputBytes,
			Parsed:       &d,
			LatencyMs:    latency,
			InputTokens:  inputTok,
			OutputTokens: outputTok,
			}
		}
	}

	return Sample{SampleID: sampleID, LatencyMs: latency, Err: fmt.Errorf("no tool_use block found")}

}


func (c *Client) DiagnoseN(ctx context.Context, incidentJSON string, n int) []Sample {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()

	results := make([]Sample, n)
	var wg sync.WaitGroup

	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(sampleID int) {
			defer wg.Done()
			results[sampleID] = c.Diagnose(ctx, incidentJSON, sampleID)
		}(i)
	}

	wg.Wait()
	return results
}

func buildDiagnosisToolSchema() map[string]interface{} {
	return map[string]interface{}{
	"name":        "diagnose_incident",
	"description": "Report your diagnosis of the production incident. Use novel_pattern=true when evidence is insufficient.",
	"input_schema": map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"novel_pattern": map[string]interface{}{
				"type":        "boolean",
				"description": "True when evidence is insufficient to identify a primary cause.",
			},
			"primary_cause": map[string]interface{}{
				"type":        []string{"object", "null"},
				"description": "The most likely cause. Null when novel_pattern is true.",
				"properties": map[string]interface{}{
					"description": map[string]interface{}{"type": "string"},
					"category": map[string]interface{}{
						"type": "string",
						"enum": []string{"deploy", "config", "infra", "external", "load"},
					},
					"implicated_artifact": map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"type": map[string]interface{}{
								"type": "string",
								"enum": []string{"pr", "deploy", "service", "external", "config_change", "unknown"},
							},
							"identifier": map[string]interface{}{"type": "string"},
						},
						"required": []string{"type", "identifier"},
					},
					"confidence_self_reported": map[string]interface{}{
						"type":    "number",
						"minimum": 0.0,
						"maximum": 0.92,
					},
					"evidence": map[string]interface{}{
						"type":  "array",
						"items": map[string]interface{}{"type": "string"},
					},
				},
				"required": []string{"description", "category", "implicated_artifact", "confidence_self_reported", "evidence"},
			},
			"alternative_hypotheses": map[string]interface{}{
				"type": "array",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"description":              map[string]interface{}{"type": "string"},
						"confidence_self_reported": map[string]interface{}{"type": "number", "minimum": 0.0, "maximum": 0.92},
						"evidence_for":             map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}},
						"evidence_against":         map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}},
					},
				},
			},
			"reasoning_summary": map[string]interface{}{
				"type":        "string",
				"description": "2-3 sentence inference summary.",
			},
			"investigation_queries": map[string]interface{}{
				"type":        "array",
				"description": "Required when novel_pattern is true.",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"query_type":             map[string]interface{}{"type": "string", "enum": []string{"promql", "loki", "sql", "manual_check"}},
						"query":                  map[string]interface{}{"type": "string"},
						"what_it_would_tell_you": map[string]interface{}{"type": "string"},
					},
				},
			},
		},
		"required": []string{"novel_pattern", "alternative_hypotheses", "reasoning_summary"},
	},
	}
}


func buildPredicateToolSchema() map[string]interface{} {
	return map[string]interface{}{
		"name":        "generate_predicate",
		"description": "Generate a Prometheus verification predicate for a diagnosed incident.",
		"input_schema": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"feasible": map[string]interface{}{
					"type":        "boolean",
					"description": "True if you can generate a useful predicate from the available metrics. False if not.",
				},
				"unfeasibility_reason": map[string]interface{}{
					"type":        "string",
					"description": "Required when feasible=false. Explain why a predicate cannot be generated.",
				},
				"promql": map[string]interface{}{
					"type":        "string",
					"description": "Valid PromQL query referencing only available metrics. Required when feasible=true.",
				},
				"expected_comparison": map[string]interface{}{
					"type": "string",
					"enum": []string{"less_than", "greater_than", "equal_to", "near_baseline"},
					"description": "How to interpret the query result.",
				},
				"expected_value": map[string]interface{}{
					"type":        "number",
					"description": "The threshold value to compare against.",
				},
				"check_after_seconds": map[string]interface{}{
					"type":        "integer",
					"minimum":     30,
					"maximum":     300,
					"description": "How long to wait after action before first check.",
				},
				"check_timeout_seconds": map[string]interface{}{
					"type":        "integer",
					"minimum":     60,
					"maximum":     600,
					"description": "How long to keep checking before giving up.",
				},
				"human_explanation": map[string]interface{}{
					"type":        "string",
					"description": "Plain-English explanation of what should be true. Shown in mobile notification.",
				},
			},
			"required": []string{"feasible", "human_explanation"},
		},
	}
}

func (c *Client) GeneratePredicate(
	ctx context.Context,
	diagnosis *AggregatedDiagnosis,
	anomaly map[string]interface{},
	availableMetrics []string,
) (*VerificationPredicate, error) {

	if diagnosis == nil || diagnosis.PrimaryCause == nil {
		return nil, fmt.Errorf("cannot generate predicate: no primary cause")
	}
	if diagnosis.Mode == "novel" {
		return nil, fmt.Errorf("cannot generate predicate: diagnosis is novel mode")
	}
	if len(availableMetrics) == 0 {
		return nil, fmt.Errorf("cannot generate predicate: no available metrics provided")
	}

	predicatePrompt, err := os.ReadFile("prompts/predicate_v1.txt")
	if err != nil {
		return nil, fmt.Errorf("read predicate prompt: %w", err)
	}

	anomalyJSON, _ := json.MarshalIndent(anomaly, "", "  ")
	metricsList := strings.Join(availableMetrics, "\n  - ")

	userMessage := fmt.Sprintf(
			`A diagnosis has been made for a production incident:
			## The diagnosis
			%s
			Implicated artifact: %s
			Confidence: %.2f
			
			## Symptom details
			%s
			## Available metrics on the affected service
			You may ONLY use these metric names in your PromQL:
			- %s
			## Your task
			Generate a Prometheus verification predicate that would resolve TRUE within 2 minutes if a corrective action successfully fixes the diagnosed cause.
			If no available metric can verify the diagnosis, set feasible=false with a clear explanation.`,
		diagnosis.PrimaryCause.Description,
		diagnosis.PrimaryCause.ImplicatedArtifact.Identifier,
		diagnosis.Confidence,
		string(anomalyJSON),
		metricsList,
	)

	requestBody := map[string]interface{}{
		"model":       c.model,
		"max_tokens":  maxTokens,
		"temperature": 0.2,
		"system":      string(predicatePrompt),
		"messages": []map[string]string{
			{"role": "user", "content": userMessage},
		},
		"tools":       []map[string]interface{}{buildPredicateToolSchema()},
		"tool_choice": map[string]string{"type": "tool", "name": "generate_predicate"},
	}

	requestBytes, _ := json.Marshal(requestBody)

	req, _ := http.NewRequestWithContext(ctx, "POST", anthropicAPIURL, bytes.NewReader(requestBytes))
	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("content-type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("predicate request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("predicate HTTP %d: %s", resp.StatusCode, string(body))
	}

	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("parse predicate response: %w", err)
	}

	content, ok := response["content"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("no content in predicate response")
	}

	for _, block := range content {
		b := block.(map[string]interface{})
		if b["type"] == "tool_use" {
			inputBytes, _ := json.Marshal(b["input"])
			var p VerificationPredicate
			if err := json.Unmarshal(inputBytes, &p); err != nil {
				return nil, fmt.Errorf("parse predicate output: %w", err)
			}
			p.GeneratedFromCause = diagnosis.PrimaryCause.ImplicatedArtifact.Identifier
			return &p, nil
		}
	}

	return nil, fmt.Errorf("no tool_use block found in predicate response")
}

func ExtractAvailableMetrics(incidentJSON string) ([]string, map[string]interface{}, error) {
	var incident map[string]interface{}
	if err := json.Unmarshal([]byte(incidentJSON), &incident); err != nil {
		return nil, nil, err
	}

	var metrics []string
	seen := make(map[string]bool)

	if telemetry, ok := incident["telemetry"].(map[string]interface{}); ok {
		if relatedMetrics, ok := telemetry["related_metrics"].([]interface{}); ok {
			for _, m := range relatedMetrics {
				if mMap, ok := m.(map[string]interface{}); ok {
					if name, ok := mMap["metric"].(string); ok && !seen[name] {
						metrics = append(metrics, name)
						seen[name] = true
					}
				}
			}
		}
	}

	var anomaly map[string]interface{}
	if a, ok := incident["anomaly"].(map[string]interface{}); ok {
		anomaly = a
		if signal, ok := a["signal"].(string); ok && !seen[signal] {
			metrics = append(metrics, signal)
			seen[signal] = true
		}
	}

	return metrics, anomaly, nil
}