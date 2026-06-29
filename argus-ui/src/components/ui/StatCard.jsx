import { TrendingUp } from "lucide-react";

export default function StatCard({
  label,
  value,
  accent = "default",
  icon: Icon,
  hint,
}) {
  const accents = {
    default: "text-stone-900 dark:text-zinc-50",
    emerald: "text-emerald-700 dark:text-emerald-400",
    amber: "text-amber-700 dark:text-amber-400",
    violet: "text-violet-700 dark:text-violet-400",
  };
  return (
    <div className="group relative bg-white dark:bg-zinc-900/50 border border-stone-200 dark:border-zinc-800/80 rounded-xl p-5 transition-all hover:border-stone-300 dark:hover:border-zinc-700 hover:shadow-sm">
      <div className="flex items-start justify-between mb-3">
        <span className="text-xs font-medium text-stone-500 dark:text-zinc-500 uppercase tracking-wider">
          {label}
        </span>
        {Icon && (
          <div className="w-7 h-7 rounded-lg bg-stone-100 dark:bg-zinc-800/80 flex items-center justify-center">
            <Icon
              className="w-3.5 h-3.5 text-stone-500 dark:text-zinc-400"
              strokeWidth={2.25}
            />
          </div>
        )}
      </div>
      <div className="flex items-baseline gap-2">
        <div
          className={`text-3xl font-semibold tabular-nums tracking-tight ${accents[accent]}`}
        >
          {value}
        </div>
        {hint && (
          <div className="text-xs text-stone-500 dark:text-zinc-500">
            {hint}
          </div>
        )}
      </div>
    </div>
  );
}
