import { Shield } from "lucide-react";
import Section from "../ui/Section";

export default function EvidenceList({ evidence }) {
  return (
    <Section
      title="Evidence"
      icon={Shield}
      description={`${evidence.length} signals supporting the diagnosis`}
    >
      <ol className="space-y-3">
        {evidence.map((e, i) => (
          <li key={i} className="flex items-start gap-4 group">
            <div className="flex-shrink-0 w-6 h-6 rounded-md bg-emerald-50 dark:bg-emerald-950/40 border border-emerald-200/60 dark:border-emerald-900/40 flex items-center justify-center mt-0.5">
              <span className="text-[10px] font-semibold text-emerald-700 dark:text-emerald-400 tabular-nums">
                {i + 1}
              </span>
            </div>
            <span className="text-sm text-stone-700 dark:text-zinc-300 leading-relaxed pt-0.5">
              {e}
            </span>
          </li>
        ))}
      </ol>
    </Section>
  );
}
