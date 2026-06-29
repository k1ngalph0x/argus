const API_BASE = import.meta.env.VITE_API_BASE || "http://localhost:8080";

export async function listProjects() {
  const res = await fetch(`${API_BASE}/api/projects`);
  if (!res.ok) throw new Error(`list projects failed: ${res.status}`);
  const data = await res.json();
  return data.projects ?? [];
}

export async function createProject(name) {
  const res = await fetch(`${API_BASE}/api/projects`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ name }),
  });
  if (!res.ok) throw new Error(`create project failed: ${res.status}`);
  return res.json();
}

export async function sendTestIncident(projectId, scenario = "kafka_deploy") {
  const res = await fetch(
    `${API_BASE}/api/projects/${projectId}/test-incident`,
    {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ scenario }),
    },
  );
  if (!res.ok) throw new Error(`test incident failed: ${res.status}`);
  return res.json();
}
