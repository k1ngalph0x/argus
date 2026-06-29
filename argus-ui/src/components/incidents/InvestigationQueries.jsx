import { Search, Terminal } from "lucide-react";
import Section from "../ui/Section";

export default function InvestigationQueries({ queries }) {
  return (
    <Section
      title="Suggested investigation"
      icon={Search}
      description="What a senior engineer would check next"
    >
      <div className="space-y-3">
        {queries.map((q, i) => (
          <div
            key={i}
            className="bg-stone-50/60 dark:bg-zinc-900/40 border border-stone-200/80 dark:border-zinc-800/60 rounded-xl p-5"
          >
            <div className="flex items-center gap-2 mb-3">
              <Terminal className="w-3.5 h-3.5 text-stone-500 dark:text-zinc-500" />
              <span className="text-[10px] font-mono font-semibold uppercase tracking-wider text-stone-600 dark:text-zinc-400">
                {q.query_type.replace("_", " ")}
              </span>
            </div>
            <code className="block text-sm font-mono text-stone-900 dark:text-zinc-100 bg-white dark:bg-zinc-950/60 border border-stone-200 dark:border-zinc-800 rounded-lg p-3.5 mb-3 break-all leading-relaxed">
              {q.query}
            </code>
            <p className="text-sm text-stone-600 dark:text-zinc-400 leading-relaxed">
              <span className="text-stone-400 dark:text-zinc-600">→ </span>
              {q.what_it_would_tell_you}
            </p>
          </div>
        ))}
      </div>
    </Section>
  );
}
