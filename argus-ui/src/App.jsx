import { BrowserRouter, Routes, Route, Navigate } from "react-router-dom";
import { ThemeProvider } from "./lib/theme";
import { ProjectProvider } from "./lib/project";
import AppShell from "./layouts/AppShell";
import IncidentListPage from "./pages/IncidentListPage";
import IncidentDetailPage from "./pages/IncidentDetailPage";
import ConnectPage from "./pages/ConnectPage";

export default function App() {
  return (
    <ThemeProvider>
      <ProjectProvider>
        <BrowserRouter>
          <Routes>
            <Route element={<AppShell />}>
              <Route path="/" element={<Navigate to="/incidents" replace />} />
              <Route path="/incidents" element={<IncidentListPage />} />
              <Route path="/connect" element={<ConnectPage />} />
              <Route path="/incidents/:id" element={<IncidentDetailPage />} />
              <Route path="*" element={<Navigate to="/incidents" replace />} />
            </Route>
          </Routes>
        </BrowserRouter>
      </ProjectProvider>
    </ThemeProvider>
  );
}
