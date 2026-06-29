import { useState } from "react";
import { useNavigate } from "react-router-dom";
import {
  Plug,
  Copy,
  Check,
  Zap,
  Loader2,
  Plus,
  FolderGit2,
  ArrowRight,
} from "lucide-react";
import { useProjects } from "../lib/project";
import { createProject, sendTestIncident } from "../api/projects";
import Section from "../components/ui/Section";

function CopyField({ label, value, multiline }) {
  const [copied, setCopied] = useState(false);
  const copy = () => {
    navigator.clipboard?.writeText(value);
    setCopied(true);
    setTimeout(() => setCopied(false), 1800);
  };
  return (
    <div>
      <div className="text-[11px] font-semibold text-stone-500 dark:text-zinc-500 uppercase tracking-wider mb-1.5">
        {label}
      </div>
      <div className="relative bg-stone-950 dark:bg-black border border-stone-800 dark:border-zinc-800 rounded-lg overflow-hidden">
        <pre className="p-3.5 pr-12 text-sm font-mono text-emerald-300 whitespace-pre-wrap break-all leading-relaxed">
          {value}
        </pre>
        <button
          onClick={copy}
          className="absolute top-2.5 right-2.5 flex items-center gap-1 text-xs text-stone-400 hover:text-stone-200 transition-colors"
        >
          {copied ? (
            <Check className="w-3.5 h-3.5 text-emerald-400" />
          ) : (
            <Copy className="w-3.5 h-3.5" />
          )}
        </button>
      </div>
    </div>
  );
}

export default function ConnectPage() {
  const navigate = useNavigate();
  const { projects, active, activeId, setActiveId, loading, refresh } =
    useProjects();
  const [name, setName] = useState("");
  const [creating, setCreating] = useState(false);
  const [firing, setFiring] = useState(false);
  const [fired, setFired] = useState(false);
  const [err, setErr] = useState(null);

  const create = async () => {
    if (!name.trim()) return;
    setCreating(true);
    setErr(null);
    try {
      const { project } = await createProject(name.trim());
      setName("");
      await refresh();
      setActiveId(project.project_id);
    } catch (e) {
      setErr(e.message);
    } finally {
      setCreating(false);
    }
  };

  const fireTest = async () => {
    if (!active) return;
    setFiring(true);
    setErr(null);
    try {
      await sendTestIncident(active.project.project_id);
      setFired(true);
    } catch (e) {
      setErr(e.message);
    } finally {
      setFiring(false);
    }
  };

  const conn = active?.connection;

  return (
    <div className="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 py-8 sm:py-10 space-y-6">
      <div>
        <h1 className="text-2xl sm:text-3xl font-semibold tracking-tight text-stone-900 dark:text-zinc-50">
          Connect a source
        </h1>
        <p className="text-sm text-stone-500 dark:text-zinc-400 mt-1.5">
          Create a project, point your telemetry at the generated URLs, and
          Argus starts learning baselines.
        </p>
      </div>

      {err && (
        <div className="p-4 rounded-xl bg-red-50 dark:bg-red-950/30 border border-red-200 dark:border-red-900/50 text-sm text-red-800 dark:text-red-300">
          <span className="font-mono text-xs opacity-80">{err}</span>
        </div>
      )}

      <Section
        title="Project"
        icon={FolderGit2}
        description="Each project is an isolated tenant with its own ingest token and baselines"
      >
        {loading ? (
          <div className="flex items-center gap-2 text-sm text-stone-500">
            <Loader2 className="w-4 h-4 animate-spin" /> Loading projects…
          </div>
        ) : (
          <div className="space-y-4">
            {projects.length > 0 && (
              <div className="flex flex-wrap gap-2">
                {projects.map((p) => (
                  <button
                    key={p.project.project_id}
                    onClick={() => {
                      setActiveId(p.project.project_id);
                      setFired(false);
                    }}
                    className={`px-3 py-1.5 rounded-lg text-sm font-medium border transition-all ${
                      p.project.project_id === activeId
                        ? "bg-violet-600 text-white border-violet-600"
                        : "bg-white dark:bg-zinc-900 text-stone-700 dark:text-zinc-300 border-stone-200 dark:border-zinc-800 hover:border-stone-300 dark:hover:border-zinc-700"
                    }`}
                  >
                    {p.project.name}
                  </button>
                ))}
              </div>
            )}
            <div className="flex gap-2">
              <input
                value={name}
                onChange={(e) => setName(e.target.value)}
                onKeyDown={(e) => e.key === "Enter" && create()}
                placeholder="New project name (e.g. acme-prod)"
                className="flex-1 px-3 py-2 text-sm bg-white dark:bg-zinc-900/50 border border-stone-200 dark:border-zinc-800 rounded-lg focus:outline-none focus:ring-2 focus:ring-violet-500/30 text-stone-900 dark:text-zinc-100"
              />
              <button
                onClick={create}
                disabled={creating || !name.trim()}
                className="inline-flex items-center gap-1.5 px-4 py-2 rounded-lg text-sm font-medium bg-stone-900 dark:bg-zinc-100 text-white dark:text-zinc-900 disabled:opacity-40 transition-opacity"
              >
                {creating ? (
                  <Loader2 className="w-4 h-4 animate-spin" />
                ) : (
                  <Plus className="w-4 h-4" />
                )}
                Create
              </button>
            </div>
          </div>
        )}
      </Section>

      {active && conn && (
        <>
          <Section
            title="Connection"
            icon={Plug}
            description={`Pre-filled config for ${active.project.name}. Token is embedded — keep it secret.`}
          >
            <div className="space-y-5">
              <CopyField
                label="OpenTelemetry — OTLP endpoint (recommended)"
                value={conn.otlp.config_snippet}
                multiline
              />
              <CopyField
                label="Prometheus — remote_write"
                value={conn.prometheus.config_snippet}
                multiline
              />
              <CopyField
                label="Loki / Promtail — client url"
                value={conn.loki.config_snippet}
                multiline
              />
              <CopyField
                label="GitHub — webhook payload URL"
                value={conn.github.webhook_url}
              />
              <p className="text-xs text-stone-500 dark:text-zinc-500">
                GitHub: content type{" "}
                <code className="font-mono">application/json</code>, events{" "}
                <code className="font-mono">{conn.github.events}</code>.{" "}
                {conn.github.note}
              </p>
            </div>
          </Section>

          <Section
            title="See it work now"
            icon={Zap}
            description="Fire a synthetic incident into this project — no production traffic needed"
          >
            <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
              <p className="text-sm text-stone-600 dark:text-zinc-400 leading-relaxed max-w-md">
                Publishes a full Kafka-deploy scenario (baseline → deploy →
                spike) tagged to this project. The diagnosed incident appears on
                the dashboard in ~30–40s.
              </p>
              <div className="flex items-center gap-2 flex-shrink-0">
                <button
                  onClick={fireTest}
                  disabled={firing}
                  className="inline-flex items-center gap-2 px-4 py-2 rounded-lg text-sm font-medium bg-violet-600 text-white hover:bg-violet-700 disabled:opacity-50 transition-colors"
                >
                  {firing ? (
                    <Loader2 className="w-4 h-4 animate-spin" />
                  ) : (
                    <Zap className="w-4 h-4" />
                  )}
                  Send test incident
                </button>
                {fired && (
                  <button
                    onClick={() => navigate("/incidents")}
                    className="inline-flex items-center gap-1.5 px-3 py-2 rounded-lg text-sm font-medium text-violet-700 dark:text-violet-400 hover:bg-violet-50 dark:hover:bg-violet-950/30 transition-colors"
                  >
                    View dashboard <ArrowRight className="w-4 h-4" />
                  </button>
                )}
              </div>
            </div>
            {fired && (
              <div className="mt-4 text-sm text-emerald-700 dark:text-emerald-400">
                Scenario firing — give it ~30s, then refresh the dashboard.
              </div>
            )}
          </Section>
        </>
      )}
    </div>
  );
}
