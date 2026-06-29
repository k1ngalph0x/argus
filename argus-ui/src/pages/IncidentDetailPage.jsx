import { useState, useEffect } from "react";
import { useParams, useNavigate, Navigate } from "react-router-dom";
import {
  ChevronLeft,
  Activity,
  ThumbsUp,
  ThumbsDown,
  Loader2,
} from "lucide-react";
import { useIncident } from "../hooks/useIncidents";
import Section from "../components/ui/Section";
import MetaCard from "../components/ui/MetaCard";
import FeedbackButton from "../components/ui/FeedbackButton";
import IncidentSummary from "../components/incidents/IncidentSummary";
import EvidenceList from "../components/incidents/EvidenceList";
import VerificationPanel from "../components/incidents/VerificationPanel";
import InvestigationQueries from "../components/incidents/InvestigationQueries";
import AlternativeHypotheses from "../components/incidents/AlternativeHypotheses";

export default function IncidentDetailPage() {
  const { id } = useParams();
  const navigate = useNavigate();
  const { incident, loading, error } = useIncident(id);
  const [feedback, setFeedback] = useState(null);

  useEffect(() => {
    if (incident?.user_feedback != null) setFeedback(incident.user_feedback);
  }, [incident]);

  if (loading) {
    return (
      <div className="max-w-5xl mx-auto px-4 sm:px-6 lg:px-8 py-20 flex items-center justify-center">
        <Loader2 className="w-5 h-5 animate-spin text-stone-400" />
      </div>
    );
  }

  if (error) {
    return (
      <div className="max-w-5xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        <div className="p-4 rounded-xl bg-red-50 dark:bg-red-950/30 border border-red-200 dark:border-red-900/50 text-sm text-red-800 dark:text-red-300">
          <div className="font-medium">Couldn't load incident</div>
          <div className="text-xs mt-1 font-mono opacity-80">
            {error.message}
          </div>
        </div>
      </div>
    );
  }

  if (!incident) return <Navigate to="/" replace />;

  const mode = incident.diagnosis?.mode;

  return (
    <div className="max-w-5xl mx-auto px-4 sm:px-6 lg:px-8 py-6 sm:py-8">
      <div className="mb-6 flex items-center justify-between gap-3">
        <button
          onClick={() => navigate("/incidents")}
          className="inline-flex items-center gap-1.5 text-sm text-stone-600 dark:text-zinc-400 hover:text-stone-900 dark:hover:text-zinc-100 transition-colors group"
        >
          <ChevronLeft className="w-4 h-4 group-hover:-translate-x-0.5 transition-transform" />
          All incidents
        </button>
        <code className="text-xs font-mono text-stone-500 dark:text-zinc-500 bg-stone-100 dark:bg-zinc-900/80 px-2 py-1 rounded">
          {incident.incident_id}
        </code>
      </div>

      <div className="space-y-5">
        <IncidentSummary incident={incident} />

        {incident.diagnosis?.primary_cause?.evidence && (
          <EvidenceList evidence={incident.diagnosis.primary_cause.evidence} />
        )}

        {incident.verification && (
          <VerificationPanel verification={incident.verification} />
        )}

        {incident.diagnosis?.investigation_queries && (
          <InvestigationQueries
            queries={incident.diagnosis.investigation_queries}
          />
        )}

        {incident.diagnosis?.alternatives?.length > 0 && (
          <AlternativeHypotheses
            alternatives={incident.diagnosis.alternatives}
            mode={mode}
          />
        )}

        <Section
          title="Diagnosis metadata"
          icon={Activity}
          description="Run statistics from the inference pipeline"
        >
          <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
            <MetaCard
              label="Samples used"
              value={`${incident.diagnosis?.samples_used ?? 0}/5`}
              mono
            />
            <MetaCard
              label="Samples failed"
              value={incident.diagnosis?.samples_failed ?? 0}
              mono
            />
            <MetaCard
              label="Agreement"
              value={incident.diagnosis?.agreement_signal ?? "—"}
              compact
            />
          </div>
        </Section>

        <div className="bg-white dark:bg-zinc-900/50 border border-stone-200 dark:border-zinc-800/80 rounded-xl p-6 sm:p-8">
          <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
            <div>
              <div className="text-base font-semibold text-stone-900 dark:text-zinc-50">
                Was this diagnosis correct?
              </div>
              <div className="text-sm text-stone-500 dark:text-zinc-500 mt-1">
                Your feedback trains the per-customer calibration model.
              </div>
            </div>
            <div className="flex items-center gap-2">
              <FeedbackButton
                active={feedback === "positive"}
                onClick={() =>
                  setFeedback(feedback === "positive" ? null : "positive")
                }
                icon={ThumbsUp}
                label="Yes"
                variant="positive"
              />
              <FeedbackButton
                active={feedback === "negative"}
                onClick={() =>
                  setFeedback(feedback === "negative" ? null : "negative")
                }
                icon={ThumbsDown}
                label="No"
                variant="negative"
              />
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
