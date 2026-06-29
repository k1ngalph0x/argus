export default function MetaCard({ label, value, compact, mono }) {
  return (
    <div className="bg-stone-50 dark:bg-zinc-900/60 border border-stone-200/60 dark:border-zinc-800/60 rounded-lg p-4">
      <div className="text-[11px] font-medium text-stone-500 dark:text-zinc-500 uppercase tracking-wider mb-1.5">
        {label}
      </div>
      <div
        className={`${compact ? "text-xs" : "text-sm"} ${mono ? "font-mono" : ""} font-medium text-stone-900 dark:text-zinc-100 break-words`}
      >
        {value}
      </div>
    </div>
  );
}
