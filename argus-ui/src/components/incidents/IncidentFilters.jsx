import { Search, X } from "lucide-react";
import { modeConfig } from "../../lib/config";

export default function IncidentFilters({
  search,
  onSearchChange,
  modeFilter,
  onModeChange,
}) {
  const modes = ["all", "confident", "uncertain", "novel"];
  return (
    <div className="flex flex-col sm:flex-row sm:items-center gap-3 mb-6">
      <div className="relative flex-1 sm:max-w-sm">
        <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-stone-400 dark:text-zinc-600" />
        <input
          type="text"
          placeholder="Search incidents…"
          value={search}
          onChange={(e) => onSearchChange(e.target.value)}
          className="w-full pl-9 pr-9 py-2 text-sm bg-white dark:bg-zinc-900/50 border border-stone-200 dark:border-zinc-800 rounded-lg focus:outline-none focus:ring-2 focus:ring-violet-500/30 focus:border-violet-400 dark:focus:border-violet-600 placeholder:text-stone-400 dark:placeholder:text-zinc-600 text-stone-900 dark:text-zinc-100 transition-colors"
        />
        {search && (
          <button
            onClick={() => onSearchChange("")}
            className="absolute right-2 top-1/2 -translate-y-1/2 p-1 text-stone-400 hover:text-stone-600 dark:text-zinc-600 dark:hover:text-zinc-400"
          >
            <X className="w-3.5 h-3.5" />
          </button>
        )}
      </div>
      <div className="inline-flex items-center gap-0.5 bg-stone-100 dark:bg-zinc-900/80 border border-stone-200/80 dark:border-zinc-800/80 rounded-lg p-1 overflow-x-auto">
        {modes.map((m) => (
          <button
            key={m}
            onClick={() => onModeChange(m)}
            className={`px-3 py-1.5 text-xs font-medium rounded-md transition-all whitespace-nowrap ${
              modeFilter === m
                ? "bg-white dark:bg-zinc-800 text-stone-900 dark:text-zinc-50 shadow-sm"
                : "text-stone-600 dark:text-zinc-400 hover:text-stone-900 dark:hover:text-zinc-100"
            }`}
          >
            {m === "all" ? "All" : modeConfig[m]?.label || m}
          </button>
        ))}
      </div>
    </div>
  );
}
