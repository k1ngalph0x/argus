export default function FeedbackButton({
  active,
  onClick,
  icon: Icon,
  label,
  variant = "positive",
}) {
  const styles = active
    ? variant === "positive"
      ? "bg-emerald-600 text-white border-emerald-600 shadow-sm shadow-emerald-600/20"
      : "bg-red-600 text-white border-red-600 shadow-sm shadow-red-600/20"
    : "bg-white dark:bg-zinc-900 text-stone-700 dark:text-zinc-300 border-stone-200 dark:border-zinc-800 hover:border-stone-300 dark:hover:border-zinc-700 hover:bg-stone-50 dark:hover:bg-zinc-800/50";

  return (
    <button
      onClick={onClick}
      className={`inline-flex items-center gap-2 px-3.5 py-2 rounded-lg text-sm font-medium border transition-all ${styles}`}
    >
      <Icon className="w-3.5 h-3.5" />
      {label}
    </button>
  );
}
