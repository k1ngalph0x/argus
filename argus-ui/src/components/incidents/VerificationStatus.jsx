import { Clock, CheckCircle2, Eye, AlertCircle } from "lucide-react";

export default function VerificationStatus({ verification }) {
  if (!verification) {
    return (
      <span className="inline-flex items-center gap-1.5 text-xs text-stone-500 dark:text-zinc-500">
        <Clock className="w-3 h-3" /> Pending
      </span>
    );
  }
  if (verification.status === "verified") {
    return (
      <span className="inline-flex items-center gap-1.5 text-xs text-emerald-700 dark:text-emerald-400 font-medium">
        <div className="w-1.5 h-1.5 rounded-full bg-emerald-500" />
        Verified
      </span>
    );
  }
  if (verification.status === "manual") {
    return (
      <span className="inline-flex items-center gap-1.5 text-xs text-stone-600 dark:text-zinc-400">
        <Eye className="w-3 h-3" /> Manual
      </span>
    );
  }
  return (
    <span className="inline-flex items-center gap-1.5 text-xs text-red-700 dark:text-red-400 font-medium">
      <AlertCircle className="w-3 h-3" /> Failed
    </span>
  );
}
