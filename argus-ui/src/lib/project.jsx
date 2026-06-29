import {
  createContext,
  useContext,
  useEffect,
  useState,
  useCallback,
} from "react";
import { listProjects } from "../api/projects";

const ProjectContext = createContext(null);
const STORAGE_KEY = "argus.activeProject";

export function ProjectProvider({ children }) {
  const [projects, setProjects] = useState([]);
  const [activeId, setActiveId] = useState(
    () => localStorage.getItem(STORAGE_KEY) || "default",
  );
  const [loading, setLoading] = useState(true);

  const refresh = useCallback(async () => {
    try {
      const list = await listProjects();
      setProjects(list);
    } catch {
      //console.log()
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    refresh();
  }, [refresh]);
  useEffect(() => {
    localStorage.setItem(STORAGE_KEY, activeId);
  }, [activeId]);

  useEffect(() => {
    if (
      projects.length &&
      !projects.some((p) => p.project.project_id === activeId)
    ) {
      setActiveId(projects[0].project.project_id);
    }
  }, [projects, activeId]);

  const active =
    projects.find((p) => p.project.project_id === activeId) || null;

  return (
    <ProjectContext.Provider
      value={{ projects, active, activeId, setActiveId, loading, refresh }}
    >
      {children}
    </ProjectContext.Provider>
  );
}

export const useProjects = () => useContext(ProjectContext);
