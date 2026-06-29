package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
)

const (
	anthropicAPIURL = "https://api.anthropic.com/v1/messages"
	model           = "claude-haiku-4-5-20251001"
)


func init(){
	err := godotenv.Load()
    if err != nil {
        log.Println("No .env file found")
    }
}

var diagnosisToolSchema = map[string]interface{}{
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

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: test-diagnosis <path-to-incident.json>")
		os.Exit(1)
	}
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		fmt.Println("ERROR: ANTHROPIC_API_KEY not set")
		os.Exit(1)
	}

	systemPrompt, err := os.ReadFile("prompts/diagnosis_v1.txt")
	if err != nil {
		fmt.Printf("ERROR reading system prompt: %v\n", err)
		os.Exit(1)
	}

	incidentJSON, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Printf("ERROR reading incident: %v\n", err)
		os.Exit(1)
	}

	userMessage := fmt.Sprintf(
		"A production incident has been detected.\n\n%s\n\nDiagnose this incident. Use the diagnose_incident tool. Remember: honesty about uncertainty is more valuable than false confidence.",
		string(incidentJSON),
	)

	requestBody := map[string]interface{}{
		"model":       model,
		"max_tokens":  2000,
		"temperature": 0.7,
		"system":      string(systemPrompt),
		"messages": []map[string]string{
			{"role": "user", "content": userMessage},
		},
		"tools": []map[string]interface{}{diagnosisToolSchema},
		"tool_choice": map[string]string{
			"type": "tool",
			"name": "diagnose_incident",
		},
	}

	requestBytes, _ := json.Marshal(requestBody)

	start := time.Now()
	req, _ := http.NewRequest("POST", anthropicAPIURL, bytes.NewReader(requestBytes))
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("content-type", "application/json")
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("ERROR making request: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	elapsed := time.Since(start)

	if resp.StatusCode != 200 {
		fmt.Printf("ERROR: HTTP %d\n%s\n", resp.StatusCode, string(body))
		os.Exit(1)
	}

	var response map[string]interface{}
	json.Unmarshal(body, &response)

	fmt.Printf("=== Diagnosis (took %v) ===\n\n", elapsed)

	if content, ok := response["content"].([]interface{}); ok {
		for _, block := range content {
			b := block.(map[string]interface{})
			if b["type"] == "tool_use" {
				diagnosis := b["input"]
				pretty, _ := json.MarshalIndent(diagnosis, "", "  ")
				fmt.Println(string(pretty))
			}
		}
	}


	if usage, ok := response["usage"].(map[string]interface{}); ok {
		fmt.Printf("\n=== Usage ===\n")
		fmt.Printf("Input tokens:  %v\n", usage["input_tokens"])
		fmt.Printf("Output tokens: %v\n", usage["output_tokens"])
	}

}