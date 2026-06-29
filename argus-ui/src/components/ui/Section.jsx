export default function Section({
  title,
  icon: Icon,
  description,
  children,
  action,
}) {
  return (
    <section className="bg-white dark:bg-zinc-900/50 border border-stone-200 dark:border-zinc-800/80 rounded-xl">
      <div className="px-6 sm:px-8 pt-6 pb-4 flex items-start justify-between gap-3 border-b border-stone-100 dark:border-zinc-800/60">
        <div className="flex items-start gap-3">
          {Icon && (
            <div className="w-8 h-8 rounded-lg bg-stone-100 dark:bg-zinc-800/80 flex items-center justify-center flex-shrink-0 mt-0.5">
              <Icon
                className="w-4 h-4 text-stone-600 dark:text-zinc-400"
                strokeWidth={2.25}
              />
            </div>
          )}
          <div>
            <h3 className="text-base font-semibold text-stone-900 dark:text-zinc-50 tracking-tight">
              {title}
            </h3>
            {description && (
              <p className="text-sm text-stone-500 dark:text-zinc-500 mt-0.5">
                {description}
              </p>
            )}
          </div>
        </div>
        {action}
      </div>
      <div className="px-6 sm:px-8 py-6">{children}</div>
    </section>
  );
}
