import { useState } from "react";
import { useNavigate } from "react-router-dom";
import {
  Plug,
  Zap,
  Loader2,
  CheckCircle2,
  Activity,
  ArrowRight,
} from "lucide-react";
import { useBaselines } from "../../hooks/useBaselines";
import { sendTestIncident } from "../../api/projects";

export default function EmptyState({ projectId }) {
  const navigate = useNavigate();
  const { baselines, loading } = useBaselines(projectId);
  const [firing, setFiring] = useState(false);
  const [fired, setFired] = useState(false);

  const fire = async () => {
    if (!projectId) return;
    setFiring(true);
    try {
      await sendTestIncident(projectId);
      setFired(true);
    } catch {
      /* surfaced elsewhere */
    } finally {
      setFiring(false);
    }
  };

  const ready = baselines.filter((b) => b.ready);
  const warming = baselines.filter((b) => !b.ready);

  const Shell = ({ icon: Icon, accent, title, children }) => (
    <div className="bg-white dark:bg-zinc-900/50 border border-stone-200 dark:border-zinc-800/80 rounded-2xl py-14 px-6 text-center">
      <div
        className={`w-12 h-12 mx-auto rounded-xl flex items-center justify-center mb-5 ${accent}`}
      >
        <Icon className="w-6 h-6" />
      </div>
      <div className="text-base font-semibold text-stone-900 dark:text-zinc-50">
        {title}
      </div>
      {children}
    </div>
  );

  if (ready.length > 0) {
    return (
      <Shell
        icon={CheckCircle2}
        accent="bg-emerald-50 dark:bg-emerald-950/40 text-emerald-600 dark:text-emerald-400"
        title={`Monitoring ${ready.length} signal${ready.length > 1 ? "s" : ""} — all clear`}
      >
        <p className="text-sm text-stone-500 dark:text-zinc-400 mt-2 max-w-sm mx-auto leading-relaxed">
          Baselines are stable and Argus is watching for anomalies. Nothing has
          deviated from normal yet — incidents appear here the moment something
          does.
        </p>
        <button
          onClick={fire}
          disabled={firing}
          className="mt-5 inline-flex items-center gap-2 px-4 py-2 rounded-lg text-sm font-medium text-violet-700 dark:text-violet-400 hover:bg-violet-50 dark:hover:bg-violet-950/30 transition-colors disabled:opacity-50"
        >
          {firing ? (
            <Loader2 className="w-4 h-4 animate-spin" />
          ) : (
            <Zap className="w-4 h-4" />
          )}
          Fire a test incident
        </button>
      </Shell>
    );
  }

  if (warming.length > 0) {
    return (
      <Shell
        icon={Activity}
        accent="bg-violet-50 dark:bg-violet-950/40 text-violet-600 dark:text-violet-400"
        title="Learning normal behavior"
      >
        <p className="text-sm text-stone-500 dark:text-zinc-400 mt-2 max-w-md mx-auto leading-relaxed">
          Argus needs ~30 samples per signal to establish a baseline before it
          can detect anomalies. This usually takes a few minutes.
        </p>
        <div className="mt-6 max-w-md mx-auto space-y-3 text-left">
          {warming.slice(0, 8).map((b) => {
            const pct = Math.min(
              100,
              Math.round((b.samples / b.required) * 100),
            );
            return (
              <div key={`${b.service}|${b.metric}`}>
                <div className="flex items-center justify-between text-xs mb-1">
                  <span className="font-mono text-stone-700 dark:text-zinc-300">
                    {b.service}{" "}
                    <span className="text-stone-400 dark:text-zinc-600">
                      / {b.metric}
                    </span>
                  </span>
                  <span className="font-mono tabular-nums text-stone-500 dark:text-zinc-500">
                    {b.samples}/{b.required}
                  </span>
                </div>
                <div className="h-1.5 bg-stone-100 dark:bg-zinc-800 rounded-full overflow-hidden">
                  <div
                    className="h-full bg-violet-500 dark:bg-violet-400 rounded-full transition-all duration-700"
                    style={{ width: `${pct}%` }}
                  />
                </div>
              </div>
            );
          })}
        </div>
      </Shell>
    );
  }

  return (
    <Shell
      icon={Plug}
      accent="bg-stone-100 dark:bg-zinc-800/60 text-stone-500 dark:text-zinc-400"
      title={loading ? "Checking for telemetry…" : "No telemetry yet"}
    >
      <p className="text-sm text-stone-500 dark:text-zinc-400 mt-2 max-w-sm mx-auto leading-relaxed">
        Point a metrics source at Argus to start, or fire a synthetic incident
        to see the full pipeline work in ~30 seconds.
      </p>
      <div className="mt-5 flex items-center justify-center gap-2 flex-wrap">
        <button
          onClick={fire}
          disabled={firing || !projectId}
          className="inline-flex items-center gap-2 px-4 py-2 rounded-lg text-sm font-medium bg-violet-600 text-white hover:bg-violet-700 disabled:opacity-50 transition-colors"
        >
          {firing ? (
            <Loader2 className="w-4 h-4 animate-spin" />
          ) : (
            <Zap className="w-4 h-4" />
          )}
          Send test incident
        </button>
        <button
          onClick={() => navigate("/connect")}
          className="inline-flex items-center gap-1.5 px-4 py-2 rounded-lg text-sm font-medium text-stone-700 dark:text-zinc-300 border border-stone-200 dark:border-zinc-800 hover:border-stone-300 dark:hover:border-zinc-700 transition-colors"
        >
          <Plug className="w-4 h-4" /> Connect a source
        </button>
      </div>
      {fired && (
        <div className="mt-4 text-sm text-emerald-700 dark:text-emerald-400 flex items-center justify-center gap-1.5">
          Firing — refresh in ~30s <ArrowRight className="w-4 h-4" />
        </div>
      )}
    </Shell>
  );
}
