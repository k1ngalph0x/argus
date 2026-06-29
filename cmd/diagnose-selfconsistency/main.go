package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/k1ngalph0x/argus/internal/diagnosis"
)

func init(){
	err := godotenv.Load()
    if err != nil {
        log.Println("No .env file found")
    }
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: diagnose-selfconsistency <path-to-incident.json> [n_samples=5]")
		os.Exit(1)
	}

	nSamples := 5
	if len(os.Args) >= 3 {
		fmt.Sscanf(os.Args[2], "%d", &nSamples)
	}

	client, err := diagnosis.NewClient("prompts/diagnosis_v1.txt", "")
	if err != nil {
		fmt.Printf("ERROR creating client: %v\n", err)
		os.Exit(1)
	}

	incidentJSON, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Printf("ERROR reading incident: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Making %d parallel diagnosis calls...\n", nSamples)
	start := time.Now()
	samples := client.DiagnoseN(context.Background(), string(incidentJSON), nSamples)
	elapsed := time.Since(start)

	fmt.Printf("\nAll calls completed in %v (parallel)\n", elapsed)
	fmt.Println("\n=== Individual samples ===")
	for _, s := range samples {
		if s.Err != nil {
			fmt.Printf("Sample %d: ERROR (%v)\n", s.SampleID, s.Err)
			continue
		}
		fmt.Printf("Sample %d (%dms, %d/%d tokens): ", s.SampleID, s.LatencyMs, s.InputTokens, s.OutputTokens)
		if s.Parsed.NovelPattern {
			fmt.Println("NOVEL")
		} else if s.Parsed.PrimaryCause != nil {
			fmt.Printf("primary=%s (%.2f confidence)\n",
				s.Parsed.PrimaryCause.ImplicatedArtifact.Identifier,
				s.Parsed.PrimaryCause.ConfidenceSelfReported)
		}
	}

	fmt.Println("\n=== Aggregated diagnosis ===")
	agg := diagnosis.Aggregate(samples)
	pretty, _ := json.MarshalIndent(agg, "", "  ")
	fmt.Println(string(pretty))

	if agg.Mode == "novel" || agg.PrimaryCause == nil {
		fmt.Println("\n=== Verification predicate ===")
		fmt.Println("Skipped: diagnosis is in novel mode (no primary cause to verify)")
		return
	}

	fmt.Println("\n=== Generating verification predicate ===")
	availableMetrics, anomaly, err := diagnosis.ExtractAvailableMetrics(string(incidentJSON))
	if err != nil {
		fmt.Printf("ERROR extracting metrics: %v\n", err)
		return
	}
	fmt.Printf("Available metrics: %v\n", availableMetrics)

	predStart := time.Now()
	predicate, err := client.GeneratePredicate(context.Background(), agg, anomaly, availableMetrics)
	predElapsed := time.Since(predStart)

	if err != nil {
		fmt.Printf("ERROR generating predicate: %v\n", err)
		return
	}

	fmt.Printf("\nPredicate generated in %v:\n\n", predElapsed)
	predPretty, _ := json.MarshalIndent(predicate, "", "  ")
	fmt.Println(string(predPretty))
}