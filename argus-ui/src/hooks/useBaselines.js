import { useEffect, useState } from "react";
import { fetchBaselines } from "../api/baselines";

const POLL_MS = 4000;

export function useBaselines(projectId) {
  const [baselines, setBaselines] = useState([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let cancelled = false;
    const load = () =>
      fetchBaselines(projectId)
        .then((b) => !cancelled && setBaselines(b))
        .catch(() => {})
        .finally(() => !cancelled && setLoading(false));
    load();
    const id = setInterval(load, POLL_MS);
    return () => {
      cancelled = true;
      clearInterval(id);
    };
  }, [projectId]);

  return { baselines, loading };
}
