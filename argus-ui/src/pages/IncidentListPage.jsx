import { useState, useMemo } from "react";
import {
  CheckCircle2,
  AlertTriangle,
  HelpCircle,
  AlertCircle,
  Loader2,
} from "lucide-react";
import { useIncidents } from "../hooks/useIncidents";
import StatCard from "../components/ui/StatCard";
import IncidentFilters from "../components/incidents/IncidentFilters";
import IncidentTable from "../components/incidents/IncidentTable";
import { useProjects } from "../lib/project";
import EmptyState from "../components/incidents/EmptyState";

export default function IncidentListPage() {
  const [search, setSearch] = useState("");
  const [modeFilter, setModeFilter] = useState("all");
  const { activeId } = useProjects();
  const { incidents, loading, error } = useIncidents(activeId);

  const filtered = useMemo(() => {
    return incidents.filter((i) => {
      if (modeFilter !== "all" && i.diagnosis?.mode !== modeFilter)
        return false;
      if (search) {
        const q = search.toLowerCase();
        if (
          !i.affected_service?.toLowerCase().includes(q) &&
          !(i.diagnosis?.primary_cause?.description || "")
            .toLowerCase()
            .includes(q) &&
          !i.incident_id?.toLowerCase().includes(q)
        ) {
          return false;
        }
      }
      return true;
    });
  }, [incidents, search, modeFilter]);

  const stats = useMemo(
    () => ({
      total: incidents.length,
      confident: incidents.filter((i) => i.diagnosis?.mode === "confident")
        .length,
      uncertain: incidents.filter((i) => i.diagnosis?.mode === "uncertain")
        .length,
      novel: incidents.filter((i) => i.diagnosis?.mode === "novel").length,
    }),
    [incidents],
  );

  return (
    <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8 sm:py-10">
      <div className="mb-8 sm:mb-10 flex items-start justify-between gap-4">
        <div>
          <h1 className="text-2xl sm:text-3xl font-semibold tracking-tight text-stone-900 dark:text-zinc-50">
            Incidents
          </h1>
          <p className="text-sm text-stone-500 dark:text-zinc-400 mt-1.5">
            Real-time diagnosis with calibrated confidence. The system flags
            what it doesn't know.
          </p>
        </div>
        {loading && incidents.length === 0 && (
          <div className="flex items-center gap-2 text-sm text-stone-500 dark:text-zinc-500">
            <Loader2 className="w-4 h-4 animate-spin" />
            Loading
          </div>
        )}
      </div>

      {error && (
        <div className="mb-6 p-4 rounded-xl bg-red-50 dark:bg-red-950/30 border border-red-200 dark:border-red-900/50 text-sm text-red-800 dark:text-red-300">
          <div className="font-medium">Couldn't reach Argus API</div>
          <div className="text-xs mt-1 font-mono opacity-80">
            {error.message}
          </div>
          <div className="text-xs mt-2 opacity-70">
            Is argus-api running on port 8080?
          </div>
        </div>
      )}

      <div className="grid grid-cols-2 lg:grid-cols-4 gap-3 sm:gap-4 mb-8">
        <StatCard label="Total" value={stats.total} icon={AlertCircle} />
        <StatCard
          label="Confident"
          value={stats.confident}
          accent="emerald"
          icon={CheckCircle2}
        />
        <StatCard
          label="Uncertain"
          value={stats.uncertain}
          accent="amber"
          icon={AlertTriangle}
        />
        <StatCard
          label="Unknown"
          value={stats.novel}
          accent="violet"
          icon={HelpCircle}
        />
      </div>

      {incidents.length === 0 && !loading ? (
        <EmptyState projectId={activeId} />
      ) : (
        <>
          <IncidentFilters
            search={search}
            onSearchChange={setSearch}
            modeFilter={modeFilter}
            onModeChange={setModeFilter}
          />
          <IncidentTable incidents={filtered} />
        </>
      )}
    </div>
  );
}
