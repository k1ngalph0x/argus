const API_BASE = import.meta.env.VITE_API_BASE || "http://localhost:18080";

export async function fetchIncidents(projectId, filters = {}) {
  const url = new URL(`${API_BASE}/api/incidents`);
  if (projectId) url.searchParams.set("project", projectId);
  const res = await fetch(url);
  if (!res.ok)
    throw new Error(`fetch incidents: ${res.status} ${res.statusText}`);
  const data = await res.json();
  return data.incidents ?? [];
}

export async function fetchIncident(id) {
  const res = await fetch(
    `${API_BASE}/api/incidents/${encodeURIComponent(id)}`,
  );
  if (res.status === 404) return null;
  if (!res.ok)
    throw new Error(`fetch incident: ${res.status} ${res.statusText}`);
  return res.json();
}
