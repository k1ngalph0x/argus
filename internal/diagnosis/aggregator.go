package diagnosis

import (
	"fmt"
	"strings"
)

type AggregatedDiagnosis struct {
	Mode            string                  `json:"mode"` // "confident" | "uncertain" | "novel"
	Confidence      float64                 `json:"confidence"`
	PrimaryCause    *PrimaryCause           `json:"primary_cause,omitempty"`
	Alternatives    []AlternativeHypothesis `json:"alternatives"`
	AgreementSignal string                  `json:"agreement_signal"`
	SamplesUsed     int                     `json:"samples_used"`
	SamplesFailed   int                     `json:"samples_failed"`
	AllSamples      []Sample                `json:"all_samples"`
}

func Aggregate(samples []Sample) *AggregatedDiagnosis {
	var successful []Sample

	failed := 0
	for _, s := range samples {
		if s.Err != nil || s.Parsed == nil {
			failed++
			continue
		}
		successful = append(successful, s)
	}

	if len(successful) < 3 {
		return &AggregatedDiagnosis{
			Mode:            "novel",
			Confidence:      0.0,
			AgreementSignal: fmt.Sprintf("Only %d/%d samples succeeded", len(successful), len(samples)),
			SamplesUsed:     len(successful),
			SamplesFailed:   failed,
			AllSamples:      samples,
		}
	}

	clusters := clusterByArtifact(successful)
	largestCluster, agreementRatio := findLargestCluster(clusters, len(successful))

	novelCount := 0
	for _, s := range successful {
		if s.Parsed.NovelPattern {
			novelCount++
		}
	}

	novelRatio := float64(novelCount) / float64(len(successful))

	if novelRatio >= 0.6 {
		allAlternatives := collectAlternatives(successful)
		return &AggregatedDiagnosis{
			Mode:            "novel",
			Confidence:      0.0,
			Alternatives:    rankAlternatives(allAlternatives, 3),
			AgreementSignal: fmt.Sprintf("%d/%d samples flagged as novel", novelCount, len(successful)),
			SamplesUsed:     len(successful),
			SamplesFailed:   failed,
			AllSamples:      samples,
		}
	}

	if agreementRatio >= 0.8 {
		consensus := buildConsensusPrimaryCause(largestCluster)
		avgConfidence := 0.0
		for _, s := range largestCluster {
			avgConfidence += s.Parsed.PrimaryCause.ConfidenceSelfReported
		}
		avgConfidence /= float64(len(largestCluster))
		if avgConfidence > 0.92 {
			avgConfidence = 0.92
		}

		return &AggregatedDiagnosis{
			Mode:            "confident",
			Confidence:      avgConfidence,
			PrimaryCause:    consensus,
			Alternatives:    collectNonConsensusAlternatives(successful, consensus.ImplicatedArtifact.Identifier),
			AgreementSignal: fmt.Sprintf("%d/%d samples agree", len(largestCluster), len(successful)),
			SamplesUsed:     len(successful),
			SamplesFailed:   failed,
			AllSamples:      samples,
		}
	}

	if agreementRatio >= 0.6 {
		consensus := buildConsensusPrimaryCause(largestCluster)
		avgConfidence := 0.0
		for _, s := range largestCluster {
			avgConfidence += s.Parsed.PrimaryCause.ConfidenceSelfReported
		}
		avgConfidence /= float64(len(largestCluster))
		finalConfidence := avgConfidence * 0.7
		if finalConfidence > 0.65 {
			finalConfidence = 0.65
		}

		return &AggregatedDiagnosis{
			Mode:            "uncertain",
			Confidence:      finalConfidence,
			PrimaryCause:    consensus,
			Alternatives:    collectNonConsensusAlternatives(successful, consensus.ImplicatedArtifact.Identifier),
			AgreementSignal: fmt.Sprintf("%d/%d samples agree (moderate)", len(largestCluster), len(successful)),
			SamplesUsed:     len(successful),
			SamplesFailed:   failed,
			AllSamples:      samples,
		}
	}

	allHypotheses := collectAllHypotheses(successful)
	return &AggregatedDiagnosis{
		Mode:            "novel",
		Confidence:      0.0,
		Alternatives:    rankAlternatives(allHypotheses, 3),
		AgreementSignal: fmt.Sprintf("No consensus across %d samples", len(successful)),
		SamplesUsed:     len(successful),
		SamplesFailed:   failed,
		AllSamples:      samples,
	}

}


func clusterByArtifact(samples []Sample) map[string][]Sample {
	clusters := make(map[string][]Sample)
	for _, s := range samples {
		if s.Parsed.NovelPattern || s.Parsed.PrimaryCause == nil {
			continue
		}

		var key string
		artifactType := s.Parsed.PrimaryCause.ImplicatedArtifact.Type
		identifier := s.Parsed.PrimaryCause.ImplicatedArtifact.Identifier

		switch artifactType {
		case "pr", "deploy":
			key = normalizeIdentifier(identifier)
		case "service", "unknown":
			key = fmt.Sprintf("category:%s", s.Parsed.PrimaryCause.Category)
		case "external":
			key = strings.ToLower(strings.TrimSpace(identifier))
		default:
			key = normalizeIdentifier(identifier)
		}

		clusters[key] = append(clusters[key], s)
	}
	return clusters
}


func normalizeIdentifier(id string) string {
	id = strings.ToLower(id)
	id = strings.TrimPrefix(id, "pr ")
	id = strings.TrimPrefix(id, "pr#")
	id = strings.TrimPrefix(id, "pr-")
	id = strings.TrimPrefix(id, "#")
	id = strings.TrimSpace(id)
	return id
}


func findLargestCluster(clusters map[string][]Sample, total int) ([]Sample, float64) {
	var largest []Sample
	for _, c := range clusters {
		if len(c) > len(largest) {
			largest = c
		}
	}
	if total == 0 {
		return largest, 0
	}
	return largest, float64(len(largest)) / float64(total)
}

func buildConsensusPrimaryCause(cluster []Sample) *PrimaryCause {
	if len(cluster) == 0 {
		return nil
	}

	canonical := cluster[0]
	for _, s := range cluster {
		if s.Parsed.PrimaryCause.ConfidenceSelfReported > canonical.Parsed.PrimaryCause.ConfidenceSelfReported {
			canonical = s
		}
	}

	evidenceSet := make(map[string]bool)
	var mergedEvidence []string
	for _, s := range cluster {
		for _, e := range s.Parsed.PrimaryCause.Evidence {
			if !evidenceSet[e] {
				evidenceSet[e] = true
				mergedEvidence = append(mergedEvidence, e)
			}
		}
	}

	pc := *canonical.Parsed.PrimaryCause
	pc.Evidence = mergedEvidence
	return &pc
}

func collectNonConsensusAlternatives(samples []Sample, consensusID string) []AlternativeHypothesis {
	consensusNorm := normalizeIdentifier(consensusID)
	seen := make(map[string]bool)
	var alternatives []AlternativeHypothesis

	for _, s := range samples {
		for _, alt := range s.Parsed.AlternativeHypotheses {
			key := strings.ToLower(alt.Description[:min(50, len(alt.Description))])
			if !seen[key] {
				seen[key] = true
				alternatives = append(alternatives, alt)
			}
		}
		if s.Parsed.PrimaryCause != nil {
			pcNorm := normalizeIdentifier(s.Parsed.PrimaryCause.ImplicatedArtifact.Identifier)
			if pcNorm != consensusNorm {
				alternatives = append(alternatives, AlternativeHypothesis{
					Description:            s.Parsed.PrimaryCause.Description,
					ConfidenceSelfReported: s.Parsed.PrimaryCause.ConfidenceSelfReported * 0.5, 
					EvidenceFor:            s.Parsed.PrimaryCause.Evidence,
				})
			}
		}
	}

	return rankAlternatives(alternatives, 3)
}

func collectAlternatives(samples []Sample) []AlternativeHypothesis {
	var all []AlternativeHypothesis
	for _, s := range samples {
		all = append(all, s.Parsed.AlternativeHypotheses...)
	}
	return all
}

func collectAllHypotheses(samples []Sample) []AlternativeHypothesis {
	var all []AlternativeHypothesis
	for _, s := range samples {
		if s.Parsed.PrimaryCause != nil {
			all = append(all, AlternativeHypothesis{
				Description:            s.Parsed.PrimaryCause.Description,
				ConfidenceSelfReported: s.Parsed.PrimaryCause.ConfidenceSelfReported,
				EvidenceFor:            s.Parsed.PrimaryCause.Evidence,
			})
		}
		all = append(all, s.Parsed.AlternativeHypotheses...)
	}
	return all
}

func rankAlternatives(alternatives []AlternativeHypothesis, topN int) []AlternativeHypothesis {
	for i := 0; i < len(alternatives); i++ {
		for j := i + 1; j < len(alternatives); j++ {
			if alternatives[j].ConfidenceSelfReported > alternatives[i].ConfidenceSelfReported {
				alternatives[i], alternatives[j] = alternatives[j], alternatives[i]
			}
		}
	}
	if len(alternatives) > topN {
		return alternatives[:topN]
	}
	return alternatives
}
