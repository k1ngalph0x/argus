import { Brain, ThumbsUp, ThumbsDown } from "lucide-react";
import Section from "../ui/Section";

export default function AlternativeHypotheses({ alternatives, mode }) {
  return (
    <Section
      title={mode === "novel" ? "Ranked hypotheses" : "Alternatives considered"}
      icon={Brain}
      description={
        mode === "novel"
          ? "Possibilities the model weighed"
          : "Causes the model ruled out"
      }
    >
      <div className="space-y-3">
        {alternatives.map((alt, i) => (
          <div
            key={i}
            className="bg-stone-50/60 dark:bg-zinc-900/40 border border-stone-200/80 dark:border-zinc-800/60 rounded-xl p-5"
          >
            <div className="flex items-start justify-between gap-4 mb-4">
              <p className="text-sm text-stone-800 dark:text-zinc-200 leading-relaxed flex-1 font-medium">
                {alt.description}
              </p>
              <div className="flex-shrink-0 text-right">
                <div className="text-lg font-semibold tabular-nums text-stone-900 dark:text-zinc-100">
                  {Math.round(alt.confidence_self_reported * 100)}%
                </div>
                <div className="text-[10px] uppercase tracking-wider text-stone-500 dark:text-zinc-500 font-medium">
                  Likelihood
                </div>
              </div>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 pt-4 border-t border-stone-200/60 dark:border-zinc-800/60">
              {alt.evidence_for?.length > 0 && (
                <div>
                  <div className="text-[11px] font-semibold text-emerald-700 dark:text-emerald-400 mb-2 flex items-center gap-1.5 uppercase tracking-wider">
                    <ThumbsUp className="w-3 h-3" /> For
                  </div>
                  <ul className="space-y-1.5">
                    {alt.evidence_for.map((e, j) => (
                      <li
                        key={j}
                        className="text-xs text-stone-600 dark:text-zinc-400 leading-relaxed flex gap-2"
                      >
                        <span className="text-emerald-500/60 mt-0.5">+</span>
                        <span>{e}</span>
                      </li>
                    ))}
                  </ul>
                </div>
              )}
              {alt.evidence_against?.length > 0 && (
                <div>
                  <div className="text-[11px] font-semibold text-red-700 dark:text-red-400 mb-2 flex items-center gap-1.5 uppercase tracking-wider">
                    <ThumbsDown className="w-3 h-3" /> Against
                  </div>
                  <ul className="space-y-1.5">
                    {alt.evidence_against.map((e, j) => (
                      <li
                        key={j}
                        className="text-xs text-stone-600 dark:text-zinc-400 leading-relaxed flex gap-2"
                      >
                        <span className="text-red-500/60 mt-0.5">−</span>
                        <span>{e}</span>
                      </li>
                    ))}
                  </ul>
                </div>
              )}
            </div>
          </div>
        ))}
      </div>
    </Section>
  );
}
