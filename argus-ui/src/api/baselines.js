const API_BASE = import.meta.env.VITE_API_BASE || "";

export async function fetchBaselines(projectId) {
  const url = new URL(`${API_BASE}/api/baselines`, window.location.origin);
  if (projectId) url.searchParams.set("project", projectId);
  const res = await fetch(url);
  if (!res.ok) throw new Error(`fetch baselines: ${res.status}`);
  const data = await res.json();
  return data.baselines ?? [];
}
