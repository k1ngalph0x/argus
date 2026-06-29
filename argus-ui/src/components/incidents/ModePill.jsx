import { modeConfig } from "../../lib/config";

export default function ModePill({ mode, size = "sm" }) {
  const config = modeConfig[mode];
  const Icon = config.icon;
  const sizes = {
    sm: "px-2 py-0.5 text-xs gap-1",
    md: "px-2.5 py-1 text-xs gap-1.5",
  };
  return (
    <span
      className={`inline-flex items-center rounded-md font-medium ${sizes[size]} ${config.pillClass}`}
    >
      <Icon className="w-3 h-3" strokeWidth={2.5} />
      {config.label}
    </span>
  );
}
