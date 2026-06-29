import { modeConfig } from "../../lib/config";
import { formatTimestamp, formatDuration } from "../../lib/formatters";
import ModePill from "./ModePill";
import CategoryBadge from "./CategoryBadge";

export default function IncidentSummary({ incident }) {
  const mode = incident.diagnosis.mode;
  const config = modeConfig[mode];
  const pct =
    mode === "novel" ? 0 : Math.round(incident.diagnosis.confidence * 100);

  return (
    <div className="bg-white dark:bg-zinc-900/50 border border-stone-200 dark:border-zinc-800/80 rounded-2xl overflow-hidden">
      {/* Header strip */}
      <div className="px-6 sm:px-8 py-5 border-b border-stone-100 dark:border-zinc-800/60 bg-gradient-to-br from-stone-50/50 to-transparent dark:from-zinc-900/30 dark:to-transparent">
        <div className="flex items-start justify-between gap-3 flex-wrap">
          <div className="min-w-0 space-y-1.5">
            <div className="flex items-center gap-2.5 flex-wrap">
              <code className="text-base font-mono font-semibold text-stone-900 dark:text-zinc-50">
                {incident.affected_service}
              </code>
              <span className="text-stone-300 dark:text-zinc-700">/</span>
              <code className="text-sm text-stone-600 dark:text-zinc-400 font-mono">
                {incident.signal}
              </code>
            </div>
            <div className="flex items-center gap-3 text-xs text-stone-500 dark:text-zinc-500 flex-wrap">
              <span className="font-mono">
                {formatTimestamp(incident.fired_at)}
              </span>
              {incident.resolved_at && (
                <>
                  <span className="text-stone-300 dark:text-zinc-700">·</span>
                  <span>
                    Resolved in{" "}
                    <span className="font-mono font-medium text-stone-700 dark:text-zinc-300">
                      {formatDuration(incident.fired_at, incident.resolved_at)}
                    </span>
                  </span>
                </>
              )}
            </div>
          </div>
          <ModePill mode={mode} size="md" />
        </div>
      </div>

      {/* Confidence + cause */}
      <div className="px-6 sm:px-8 py-8 space-y-8">
        {/* Confidence */}
        <div>
          <div className="flex items-center justify-between mb-4 flex-wrap gap-2">
            <span className="text-[11px] font-semibold text-stone-500 dark:text-zinc-500 uppercase tracking-wider">
              Diagnosis confidence
            </span>
            <span className="text-xs text-stone-500 dark:text-zinc-500">
              {incident.diagnosis.agreement_signal}
            </span>
          </div>
          <div className="flex items-end gap-6">
            {mode === "novel" ? (
              <div>
                <div className="text-4xl sm:text-5xl font-semibold text-violet-700 dark:text-violet-400 tracking-tight">
                  I don't know
                </div>
                <div className="text-sm text-stone-500 dark:text-zinc-500 mt-2">
                  Insufficient evidence for a primary cause
                </div>
              </div>
            ) : (
              <>
                <div className="flex items-baseline">
                  <span className="text-5xl sm:text-6xl font-semibold tabular-nums tracking-tight text-stone-900 dark:text-zinc-50">
                    {pct}
                  </span>
                  <span className="text-2xl sm:text-3xl font-medium text-stone-400 dark:text-zinc-600">
                    %
                  </span>
                </div>
                <div className="flex-1 pb-3 hidden sm:block">
                  <div className="h-2 bg-stone-100 dark:bg-zinc-800 rounded-full overflow-hidden">
                    <div
                      className={`h-full ${config.barClass} rounded-full transition-all duration-1000 ease-out`}
                      style={{ width: `${pct}%` }}
                    />
                  </div>
                </div>
              </>
            )}
          </div>
        </div>

        {/* Primary cause */}
        {incident.diagnosis.primary_cause && (
          <div className="space-y-3">
            <div className="flex items-center justify-between flex-wrap gap-2">
              <span className="text-[11px] font-semibold text-stone-500 dark:text-zinc-500 uppercase tracking-wider">
                Primary cause
              </span>
              <div className="flex items-center gap-2 flex-wrap">
                <CategoryBadge
                  category={incident.diagnosis.primary_cause.category}
                />
                <code className="text-[11px] font-mono bg-stone-100 dark:bg-zinc-800/80 px-2 py-0.5 rounded text-stone-700 dark:text-zinc-300">
                  {incident.diagnosis.primary_cause.implicated_artifact.type}:
                  {
                    incident.diagnosis.primary_cause.implicated_artifact
                      .identifier
                  }
                </code>
              </div>
            </div>
            <p className="text-base text-stone-800 dark:text-zinc-200 leading-[1.7]">
              {incident.diagnosis.primary_cause.description}
            </p>
          </div>
        )}
      </div>
    </div>
  );
}
