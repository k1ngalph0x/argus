import { Outlet, NavLink } from "react-router-dom";
import {
  Brain,
  Activity,
  AlertCircle,
  Settings,
  Moon,
  Sun,
  Bell,
  Search,
  Plug,
} from "lucide-react";
import { useTheme } from "../lib/theme";
import { useProjects } from "../lib/project";

export default function AppShell() {
  const { active } = useProjects();
  const { theme, toggle } = useTheme();

  return (
    <div className="min-h-screen flex bg-stone-50 dark:bg-zinc-950">
      {/* Sidebar */}
      <aside className="hidden lg:flex w-64 flex-col border-r border-stone-200 dark:border-zinc-900 bg-white dark:bg-zinc-950">
        <div className="px-6 py-6 border-b border-stone-200 dark:border-zinc-900">
          <div className="flex items-center gap-3">
            <div className="w-9 h-9 rounded-lg bg-gradient-to-br from-violet-600 to-indigo-600 flex items-center justify-center shadow-sm">
              <Brain className="w-5 h-5 text-white" strokeWidth={2.25} />
            </div>
            <div>
              <div className="font-semibold text-stone-900 dark:text-zinc-50 tracking-tight">
                Argus
              </div>
              <div className="text-[11px] text-stone-500 dark:text-zinc-500 font-medium tracking-wide uppercase">
                AI SRE
              </div>
            </div>
          </div>
        </div>

        {/* <nav className="flex-1 px-3 py-4 space-y-0.5">
          <NavItem
            to="/incidents"
            icon={AlertCircle}
            label="Incidents"
            badge="5"
          />
          <NavItem to="/services" icon={Activity} label="Services" disabled />
          <NavItem to="/settings" icon={Settings} label="Settings" disabled />
        </nav> */}
        <nav className="flex-1 px-3 py-4 space-y-0.5">
          <NavItem to="/incidents" icon={AlertCircle} label="Incidents" />
          <NavItem to="/connect" icon={Plug} label="Connect" />
          <NavItem to="/services" icon={Activity} label="Services" disabled />
          <NavItem to="/settings" icon={Settings} label="Settings" disabled />
        </nav>

        <div className="px-6 py-4 border-t border-stone-200 dark:border-zinc-900">
          <div className="flex items-center gap-2 text-xs text-stone-500 dark:text-zinc-500">
            <div className="relative flex h-2 w-2">
              <span className="absolute inline-flex h-full w-full rounded-full bg-emerald-400 opacity-75 animate-ping" />
              <span className="relative inline-flex rounded-full h-2 w-2 bg-emerald-500" />
            </div>
            <span className="font-medium">5 services monitored</span>
          </div>
        </div>
      </aside>

      {/* Main column */}
      <div className="flex-1 flex flex-col min-w-0">
        {/* Top bar */}
        <header className="h-14 border-b border-stone-200 dark:border-zinc-900 bg-white/70 dark:bg-zinc-950/70 backdrop-blur-xl sticky top-0 z-20">
          <div className="h-full px-4 sm:px-6 lg:px-8 flex items-center justify-between gap-4">
            {/* Mobile logo */}
            <div className="lg:hidden flex items-center gap-2">
              <div className="w-7 h-7 rounded-md bg-gradient-to-br from-violet-600 to-indigo-600 flex items-center justify-center">
                <Brain className="w-4 h-4 text-white" strokeWidth={2.25} />
              </div>
              <span className="font-semibold text-stone-900 dark:text-zinc-50">
                Argus
              </span>
            </div>

            {/* Search */}
            <div className="hidden md:block relative max-w-md flex-1">
              <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-stone-400 dark:text-zinc-600" />
              <input
                type="text"
                placeholder="Quick find…"
                className="w-full pl-9 pr-3 py-1.5 text-sm bg-stone-100 dark:bg-zinc-900 border border-transparent rounded-lg focus:outline-none focus:bg-white dark:focus:bg-zinc-900 focus:border-stone-300 dark:focus:border-zinc-700 placeholder:text-stone-400 dark:placeholder:text-zinc-600 text-stone-900 dark:text-zinc-100 transition-colors"
              />
              <kbd className="hidden lg:inline-flex absolute right-2 top-1/2 -translate-y-1/2 items-center gap-0.5 px-1.5 py-0.5 text-[10px] font-mono font-medium text-stone-400 dark:text-zinc-600 bg-white dark:bg-zinc-950 border border-stone-200 dark:border-zinc-800 rounded">
                ⌘K
              </kbd>
            </div>

            {/* <div className="flex items-center gap-1">
              <IconButton aria-label="Notifications">
                <Bell className="w-4 h-4" />
              </IconButton>
              <IconButton onClick={toggle} aria-label="Toggle theme">
                {theme === "dark" ? (
                  <Sun className="w-4 h-4" />
                ) : (
                  <Moon className="w-4 h-4" />
                )}
              </IconButton>
            </div> */}
            <div className="flex items-center gap-2">
              <ProjectSwitcher />
              <IconButton aria-label="Notifications">
                <Bell className="w-4 h-4" />
              </IconButton>
              <IconButton onClick={toggle} aria-label="Toggle theme">
                {theme === "dark" ? (
                  <Sun className="w-4 h-4" />
                ) : (
                  <Moon className="w-4 h-4" />
                )}
              </IconButton>
            </div>
          </div>
        </header>

        <main className="flex-1 fade-in">
          <Outlet />
        </main>
      </div>
    </div>
  );
}

function NavItem({ to, icon: Icon, label, badge, disabled }) {
  if (disabled) {
    return (
      <div className="flex items-center gap-3 px-3 py-2 rounded-lg text-sm text-stone-400 dark:text-zinc-600 cursor-not-allowed">
        <Icon className="w-4 h-4" />
        <span className="flex-1">{label}</span>
        <span className="text-[10px] font-medium px-1.5 py-0.5 rounded bg-stone-100 dark:bg-zinc-900">
          soon
        </span>
      </div>
    );
  }
  return (
    <NavLink
      to={to}
      className={({ isActive }) =>
        `flex items-center gap-3 px-3 py-2 rounded-lg text-sm font-medium transition-colors ${
          isActive
            ? "bg-stone-100 dark:bg-zinc-900 text-stone-900 dark:text-zinc-50"
            : "text-stone-600 dark:text-zinc-400 hover:bg-stone-50 dark:hover:bg-zinc-900/50 hover:text-stone-900 dark:hover:text-zinc-100"
        }`
      }
    >
      <Icon className="w-4 h-4" />
      <span className="flex-1">{label}</span>
      {badge && (
        <span className="text-[11px] font-semibold tabular-nums px-1.5 py-0.5 rounded bg-violet-100 dark:bg-violet-950/50 text-violet-700 dark:text-violet-300">
          {badge}
        </span>
      )}
    </NavLink>
  );
}
function ProjectSwitcher() {
  const { projects, activeId, setActiveId } = useProjects();
  if (!projects.length) return null;
  return (
    <select
      value={activeId}
      onChange={(e) => setActiveId(e.target.value)}
      className="text-sm bg-stone-100 dark:bg-zinc-900 border border-stone-200 dark:border-zinc-800 rounded-lg px-2.5 py-1.5 text-stone-700 dark:text-zinc-300 focus:outline-none focus:ring-2 focus:ring-violet-500/30"
    >
      {projects.map((p) => (
        <option key={p.project.project_id} value={p.project.project_id}>
          {p.project.name}
        </option>
      ))}
    </select>
  );
}

function IconButton({ children, ...props }) {
  return (
    <button
      {...props}
      className="p-2 rounded-lg text-stone-600 dark:text-zinc-400 hover:bg-stone-100 dark:hover:bg-zinc-900 hover:text-stone-900 dark:hover:text-zinc-100 transition-colors"
    >
      {children}
    </button>
  );
}
