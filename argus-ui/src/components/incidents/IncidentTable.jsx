import { ChevronRight } from "lucide-react";
import { useNavigate } from "react-router-dom";
import { formatRelativeTime } from "../../lib/formatters";
import ModePill from "./ModePill";
import ConfidenceMeter from "./ConfidenceMeter";
import CategoryBadge from "./CategoryBadge";
import VerificationStatus from "./VerificationStatus";

function getDescription(incident) {
  return (
    incident.diagnosis.primary_cause?.description ||
    incident.diagnosis.alternatives?.[0]?.description ||
    "No primary cause identified"
  );
}

export default function IncidentTable({ incidents }) {
  const navigate = useNavigate();

  if (incidents.length === 0) {
    return (
      <div className="bg-white dark:bg-zinc-900/50 border border-stone-200 dark:border-zinc-800/80 rounded-xl py-16 text-center">
        <div className="text-sm font-medium text-stone-900 dark:text-zinc-100">
          No incidents found
        </div>
        <div className="text-sm text-stone-500 dark:text-zinc-500 mt-1">
          Try adjusting your filters.
        </div>
      </div>
    );
  }

  const onSelect = (id) => navigate(`/incidents/${id}`);

  return (
    <>
      {/* Mobile: cards */}
      <div className="sm:hidden space-y-3">
        {incidents.map((inc) => (
          <button
            key={inc.incident_id}
            onClick={() => onSelect(inc.incident_id)}
            className="w-full text-left bg-white dark:bg-zinc-900/50 border border-stone-200 dark:border-zinc-800/80 rounded-xl p-5 hover:border-stone-300 dark:hover:border-zinc-700 transition-all"
          >
            <div className="flex items-start justify-between gap-3 mb-3">
              <div className="min-w-0">
                <code className="text-sm font-mono font-medium text-stone-900 dark:text-zinc-100">
                  {inc.affected_service}
                </code>
                <div className="text-xs text-stone-500 dark:text-zinc-500 mt-0.5 font-mono">
                  {inc.signal}
                </div>
              </div>
              <ModePill mode={inc.diagnosis.mode} />
            </div>
            <p className="text-sm text-stone-700 dark:text-zinc-300 line-clamp-2 mb-3 leading-relaxed">
              {getDescription(inc)}
            </p>
            <div className="flex items-center justify-between gap-2 flex-wrap pt-3 border-t border-stone-100 dark:border-zinc-800/60">
              <div className="flex items-center gap-2">
                {inc.diagnosis.primary_cause && (
                  <CategoryBadge
                    category={inc.diagnosis.primary_cause.category}
                  />
                )}
                <VerificationStatus verification={inc.verification} />
              </div>
              <span className="text-xs text-stone-500 dark:text-zinc-500 font-mono">
                {formatRelativeTime(inc.fired_at)}
              </span>
            </div>
            <div className="mt-3">
              <ConfidenceMeter
                value={inc.diagnosis.confidence}
                mode={inc.diagnosis.mode}
              />
            </div>
          </button>
        ))}
      </div>

      {/* Desktop: table */}
      <div className="hidden sm:block bg-white dark:bg-zinc-900/50 border border-stone-200 dark:border-zinc-800/80 rounded-xl overflow-hidden">
        <table className="w-full">
          <thead>
            <tr className="border-b border-stone-200 dark:border-zinc-800/80 bg-stone-50/50 dark:bg-zinc-900/50">
              <th className="text-left text-[11px] font-semibold text-stone-500 dark:text-zinc-500 uppercase tracking-wider px-6 py-3.5">
                Service
              </th>
              <th className="text-left text-[11px] font-semibold text-stone-500 dark:text-zinc-500 uppercase tracking-wider px-4 py-3.5">
                Diagnosis
              </th>
              <th className="text-left text-[11px] font-semibold text-stone-500 dark:text-zinc-500 uppercase tracking-wider px-4 py-3.5">
                Mode
              </th>
              <th className="text-left text-[11px] font-semibold text-stone-500 dark:text-zinc-500 uppercase tracking-wider px-4 py-3.5 w-44">
                Confidence
              </th>
              <th className="text-left text-[11px] font-semibold text-stone-500 dark:text-zinc-500 uppercase tracking-wider px-4 py-3.5">
                Status
              </th>
              <th className="text-left text-[11px] font-semibold text-stone-500 dark:text-zinc-500 uppercase tracking-wider px-4 py-3.5">
                Time
              </th>
              <th className="w-12 px-4 py-3.5"></th>
            </tr>
          </thead>
          <tbody>
            {incidents.map((inc, idx) => (
              <tr
                key={inc.incident_id}
                onClick={() => onSelect(inc.incident_id)}
                className={`group cursor-pointer transition-colors hover:bg-stone-50/80 dark:hover:bg-zinc-900/80 ${
                  idx !== incidents.length - 1
                    ? "border-b border-stone-100 dark:border-zinc-800/50"
                    : ""
                }`}
              >
                <td className="px-6 py-4">
                  <code className="text-sm font-mono font-medium text-stone-900 dark:text-zinc-100">
                    {inc.affected_service}
                  </code>
                  <div className="text-xs text-stone-500 dark:text-zinc-500 mt-0.5 font-mono">
                    {inc.signal}
                  </div>
                </td>
                <td className="px-4 py-4 max-w-md">
                  <div className="text-sm text-stone-700 dark:text-zinc-300 line-clamp-2 leading-relaxed">
                    {getDescription(inc)}
                  </div>
                  {inc.diagnosis.primary_cause && (
                    <div className="mt-1.5">
                      <CategoryBadge
                        category={inc.diagnosis.primary_cause.category}
                      />
                    </div>
                  )}
                </td>
                <td className="px-4 py-4">
                  <ModePill mode={inc.diagnosis.mode} />
                </td>
                <td className="px-4 py-4">
                  <ConfidenceMeter
                    value={inc.diagnosis.confidence}
                    mode={inc.diagnosis.mode}
                  />
                </td>
                <td className="px-4 py-4">
                  <VerificationStatus verification={inc.verification} />
                </td>
                <td className="px-4 py-4 text-xs text-stone-500 dark:text-zinc-500 whitespace-nowrap font-mono">
                  {formatRelativeTime(inc.fired_at)}
                </td>
                <td className="px-4 py-4">
                  <ChevronRight className="w-4 h-4 text-stone-300 dark:text-zinc-700 group-hover:text-stone-600 dark:group-hover:text-zinc-400 group-hover:translate-x-0.5 transition-all" />
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </>
  );
}
