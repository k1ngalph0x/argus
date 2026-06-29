import { useEffect, useRef, useState } from "react";
import { fetchIncidents, fetchIncident } from "../api/incidents";

const POLL_INTERVAL_MS = 5000;

export function useIncidents(projectId) {
  const [incidents, setIncidents] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const mountedRef = useRef(true);

  useEffect(() => {
    mountedRef.current = true;
    let cancelled = false;

    const load = async () => {
      try {
        const data = await fetchIncidents(projectId);
        if (!cancelled && mountedRef.current) {
          setIncidents(data);
          setError(null);
        }
      } catch (e) {
        if (!cancelled && mountedRef.current) setError(e);
      } finally {
        if (!cancelled && mountedRef.current) setLoading(false);
      }
    };

    load();
    const id = setInterval(load, POLL_INTERVAL_MS);
    return () => {
      cancelled = true;
      mountedRef.current = false;
      clearInterval(id);
    };
  }, [projectId]);

  return { incidents, loading, error };
}

export function useIncident(id) {
  const [incident, setIncident] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  useEffect(() => {
    let cancelled = false;
    setLoading(true);

    fetchIncident(id)
      .then((data) => {
        if (!cancelled) {
          setIncident(data);
          setError(null);
        }
      })
      .catch((e) => {
        if (!cancelled) setError(e);
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });

    return () => {
      cancelled = true;
    };
  }, [id]);

  return { incident, loading, error };
}
