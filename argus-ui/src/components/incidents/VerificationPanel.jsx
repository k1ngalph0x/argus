import { useState } from "react";
import { CheckCircle2, AlertCircle, Copy, Check, Terminal } from "lucide-react";
import Section from "../ui/Section";
import MetaCard from "../ui/MetaCard";
import { formatTimestamp } from "../../lib/formatters";

export default function VerificationPanel({ verification }) {
  const [copied, setCopied] = useState(false);

  const copyPredicate = () => {
    if (verification?.promql) {
      navigator.clipboard?.writeText(verification.promql);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    }
  };

  return (
    <Section
      title="Verification"
      icon={CheckCircle2}
      description="How we confirm the fix worked"
    >
      {verification.feasible ? (
        <div className="space-y-5">
          <div className="bg-stone-950 dark:bg-black border border-stone-800 dark:border-zinc-800 rounded-xl overflow-hidden">
            <div className="px-4 py-2.5 border-b border-stone-800 dark:border-zinc-800 flex items-center justify-between">
              <div className="flex items-center gap-2">
                <Terminal className="w-3.5 h-3.5 text-stone-500" />
                <span className="text-[11px] font-mono uppercase tracking-wider text-stone-500">
                  PromQL
                </span>
              </div>
              <button
                onClick={copyPredicate}
                className="flex items-center gap-1.5 text-xs text-stone-400 hover:text-stone-200 transition-colors"
              >
                {copied ? (
                  <>
                    <Check className="w-3 h-3 text-emerald-400" /> Copied
                  </>
                ) : (
                  <>
                    <Copy className="w-3 h-3" /> Copy
                  </>
                )}
              </button>
            </div>
            <div className="p-4">
              <code className="text-sm font-mono text-emerald-300 break-all leading-relaxed">
                {verification.promql}
              </code>
            </div>
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
            <MetaCard
              label="Comparison"
              value={verification.expected_comparison.replace("_", " ")}
            />
            <MetaCard
              label="Threshold"
              value={verification.expected_value}
              mono
            />
            <MetaCard
              label="Check window"
              value={`${verification.check_after_seconds}s → ${verification.check_timeout_seconds}s`}
              mono
            />
          </div>

          <p className="text-sm text-stone-600 dark:text-zinc-400 leading-relaxed">
            {verification.human_explanation}
          </p>

          {verification.status === "verified" && (
            <div className="bg-emerald-50/60 dark:bg-emerald-950/20 border border-emerald-200/60 dark:border-emerald-900/40 rounded-xl p-5">
              <div className="flex items-start gap-3">
                <div className="w-8 h-8 rounded-lg bg-emerald-100 dark:bg-emerald-950/60 flex items-center justify-center flex-shrink-0">
                  <CheckCircle2 className="w-4 h-4 text-emerald-700 dark:text-emerald-400" />
                </div>
                <div className="flex-1 min-w-0">
                  <div className="text-sm font-semibold text-emerald-900 dark:text-emerald-300">
                    Fix verified
                  </div>
                  <div className="text-sm text-emerald-800 dark:text-emerald-200 mt-1">
                    Observed value:{" "}
                    <span className="font-mono font-semibold">
                      {verification.observed_value}
                    </span>{" "}
                    <span className="text-emerald-700 dark:text-emerald-400">
                      (expected{" "}
                      {verification.expected_comparison.replace("_", " ")}{" "}
                      {verification.expected_value})
                    </span>
                  </div>
                  <div className="text-xs text-emerald-700 dark:text-emerald-400/80 mt-2 font-mono">
                    {verification.action_taken} ·{" "}
                    {formatTimestamp(verification.actioned_at)}
                  </div>
                </div>
              </div>
            </div>
          )}
        </div>
      ) : (
        <div className="bg-amber-50/60 dark:bg-amber-950/20 border border-amber-200/60 dark:border-amber-900/40 rounded-xl p-5">
          <div className="flex items-start gap-3">
            <div className="w-8 h-8 rounded-lg bg-amber-100 dark:bg-amber-950/60 flex items-center justify-center flex-shrink-0">
              <AlertCircle className="w-4 h-4 text-amber-700 dark:text-amber-400" />
            </div>
            <div className="flex-1">
              <div className="text-sm font-semibold text-amber-900 dark:text-amber-300">
                Predicate not feasible
              </div>
              <p className="text-sm text-amber-800 dark:text-amber-200/90 mt-1 leading-relaxed">
                {verification.human_explanation}
              </p>
            </div>
          </div>
        </div>
      )}
    </Section>
  );
}
