import { modeConfig } from "../../lib/config";

export default function ConfidenceMeter({ value, mode }) {
  const config = modeConfig[mode];
  const pct = mode === "novel" ? 0 : Math.round(value * 100);
  return (
    <div className="flex items-center gap-2.5 min-w-[110px]">
      <div className="flex-1 h-1.5 bg-stone-200 dark:bg-zinc-800 rounded-full overflow-hidden">
        <div
          className={`h-full ${config.barClass} rounded-full transition-all duration-700 ease-out`}
          style={{
            width: `${mode === "novel" ? 100 : pct}%`,
            opacity: mode === "novel" ? 0.25 : 1,
          }}
        />
      </div>
      <span className="text-xs font-mono font-medium tabular-nums w-10 text-right text-stone-700 dark:text-zinc-300">
        {mode === "novel" ? "—" : `${pct}%`}
      </span>
    </div>
  );
}
