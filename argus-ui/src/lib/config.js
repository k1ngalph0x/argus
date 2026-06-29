import {
  AlertTriangle,
  CheckCircle2,
  HelpCircle,
  Activity,
  GitBranch,
  ExternalLink,
  Zap,
  Database,
} from "lucide-react";

export const modeConfig = {
  confident: {
    label: "Confident",
    icon: CheckCircle2,
    accent: "emerald",
    pillClass:
      "bg-emerald-50 text-emerald-700 ring-1 ring-emerald-600/20 dark:bg-emerald-950/40 dark:text-emerald-300 dark:ring-emerald-400/20",
    barClass: "bg-emerald-500 dark:bg-emerald-400",
    dotClass: "bg-emerald-500",
  },
  uncertain: {
    label: "Uncertain",
    icon: AlertTriangle,
    accent: "amber",
    pillClass:
      "bg-amber-50 text-amber-700 ring-1 ring-amber-600/20 dark:bg-amber-950/40 dark:text-amber-300 dark:ring-amber-400/20",
    barClass: "bg-amber-500 dark:bg-amber-400",
    dotClass: "bg-amber-500",
  },
  novel: {
    label: "Novel",
    icon: HelpCircle,
    accent: "violet",
    pillClass:
      "bg-violet-50 text-violet-700 ring-1 ring-violet-600/20 dark:bg-violet-950/40 dark:text-violet-300 dark:ring-violet-400/20",
    barClass: "bg-violet-500 dark:bg-violet-400",
    dotClass: "bg-violet-500",
  },
};

export const categoryConfig = {
  deploy: {
    label: "Deploy",
    icon: GitBranch,
    color: "text-sky-700 dark:text-sky-400",
    bg: "bg-sky-50 dark:bg-sky-950/40 ring-1 ring-sky-600/15",
  },
  config: {
    label: "Config Change",
    icon: Activity,
    color: "text-indigo-700 dark:text-indigo-400",
    bg: "bg-indigo-50 dark:bg-indigo-950/40 ring-1 ring-indigo-600/15",
  },
  infra: {
    label: "Infrastructure",
    icon: Database,
    color: "text-orange-700 dark:text-orange-400",
    bg: "bg-orange-50 dark:bg-orange-950/40 ring-1 ring-orange-600/15",
  },
  external: {
    label: "External",
    icon: ExternalLink,
    color: "text-pink-700 dark:text-pink-400",
    bg: "bg-pink-50 dark:bg-pink-950/40 ring-1 ring-pink-600/15",
  },
  load: {
    label: "Load",
    icon: Zap,
    color: "text-yellow-700 dark:text-yellow-400",
    bg: "bg-yellow-50 dark:bg-yellow-950/40 ring-1 ring-yellow-600/15",
  },
};
