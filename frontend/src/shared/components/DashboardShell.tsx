import React, { useEffect, useState } from "react";
import { NavLink, useLocation, useNavigate } from "react-router-dom";
import {
  BarChart3,
  Bot,
  Brain,
  CalendarDays,
  ChevronDown,
  ChevronRight,
  Clapperboard,
  Clock,
  Download,
  FolderKanban,
  Languages,
  LayoutDashboard,
  Menu,
  Mic,
  Plus,
  RefreshCw,
  ScrollText,
  Send,
  Settings,
  Share2,
  ShieldCheck,
  Sparkles,
  Users,
  Wand2,
  X,
} from "lucide-react";
import type { DashboardSection } from "../types/studio";
import { trackActivity } from "../../features/hub/api";
import {
  applyAppUpdate,
  checkAppUpdate,
  type UpdateInfo,
} from "../../features/settings/api";
import { useI18n } from "../i18n/I18nContext";
import { TopLoadingBar } from "./PageLoader";

interface DashboardShellProps {
  onRefresh: () => void;
  refreshing: boolean;
  serverHealthy: boolean;
  projectCount: number;
  audioCount: number;
  ruleCount: number;
  onOpenWizard?: () => void;
  children: React.ReactNode;
}

interface NavItem {
  id: DashboardSection;
  to: string;
  labelKey: string;
  icon: React.ComponentType<{ className?: string }>;
  iconColor: string;
}

const CORE_MMO_NAV: NavItem[] = [
  { id: "overview", to: "/", labelKey: "nav.overview", icon: LayoutDashboard, iconColor: "text-[#4F46E5]" },
  { id: "video", to: "/video", labelKey: "nav.video", icon: Clapperboard, iconColor: "text-[#7C3AED]" },
  { id: "publish", to: "/publish", labelKey: "nav.publish", icon: Share2, iconColor: "text-[#2563EB]" },
  { id: "calendar", to: "/calendar", labelKey: "nav.calendar", icon: CalendarDays, iconColor: "text-[#0284C7]" },
  { id: "automation", to: "/automation", labelKey: "nav.automation", icon: Bot, iconColor: "text-[#059669]" },
];

const SECONDARY_TOOLS_NAV: NavItem[] = [
  { id: "projects", to: "/projects", labelKey: "nav.projects", icon: FolderKanban, iconColor: "text-[#D97706]" },
  { id: "voice", to: "/voice", labelKey: "nav.voice", icon: Mic, iconColor: "text-[#E11D48]" },
  { id: "research", to: "/research", labelKey: "nav.research", icon: Sparkles, iconColor: "text-[#C026D3]" },
  { id: "accounts", to: "/accounts", labelKey: "nav.accounts", icon: Users, iconColor: "text-[#0D9488]" },
  { id: "analytics", to: "/analytics", labelKey: "nav.analytics", icon: BarChart3, iconColor: "text-[#0891B2]" },
  { id: "gemini-auth", to: "/gemini-auth", labelKey: "nav.gemini-auth", icon: ShieldCheck, iconColor: "text-[#4F46E5]" },
  { id: "memory", to: "/memory", labelKey: "nav.memory", icon: Brain, iconColor: "text-[#EA580C]" },
  { id: "logs", to: "/logs", labelKey: "nav.logs", icon: ScrollText, iconColor: "text-[#475569]" },
];

const FOOTER_SETTINGS_NAV: NavItem = {
  id: "settings",
  to: "/settings",
  labelKey: "nav.settings",
  icon: Settings,
  iconColor: "text-[#4F46E5]",
};

const ALL_NAV_ITEMS = [...CORE_MMO_NAV, ...SECONDARY_TOOLS_NAV, FOOTER_SETTINGS_NAV];

function usePhnomPenhClock(): string {
  const format = () =>
    new Date().toLocaleTimeString("en-US", {
      timeZone: "Asia/Phnom_Penh",
      hour: "2-digit",
      minute: "2-digit",
    });
  const [time, setTime] = useState(format);
  useEffect(() => {
    const id = window.setInterval(() => setTime(format()), 30000);
    return () => window.clearInterval(id);
  }, []);
  return time;
}

export const DashboardShell: React.FC<DashboardShellProps> = ({
  onRefresh,
  refreshing,
  serverHealthy,
  projectCount,
  audioCount,
  ruleCount,
  onOpenWizard,
  children,
}) => {
  const { lang, setLang, t } = useI18n();
  const location = useLocation();
  const navigate = useNavigate();
  const [mobileOpen, setMobileOpen] = useState(false);
  const [updateInfo, setUpdateInfo] = useState<UpdateInfo | null>(null);
  const [showUpdateModal, setShowUpdateModal] = useState(false);
  const [updatingApp, setUpdatingApp] = useState(false);
  const [updateMsg, setUpdateMsg] = useState<string | null>(null);
  const ictTime = usePhnomPenhClock();

  const isSecondaryActive = SECONDARY_TOOLS_NAV.some((item) =>
    location.pathname.startsWith(item.to),
  );
  const [toolsExpanded, setToolsExpanded] = useState<boolean>(() => {
    try {
      const saved = localStorage.getItem("mmo_sidebar_tools_open");
      if (saved !== null) return saved === "1";
    } catch {
      return isSecondaryActive;
    }
    return isSecondaryActive;
  });

  useEffect(() => {
    if (isSecondaryActive) setToolsExpanded(true);
  }, [isSecondaryActive]);

  useEffect(() => {
    setMobileOpen(false);
  }, [location.pathname]);

  useEffect(() => {
    const timer = window.setTimeout(() => {
      checkAppUpdate()
        .then((res) => {
          if (res.ok && res.update?.updateAvailable) {
            setUpdateInfo(res.update);
          }
        })
        .catch(() => {});
    }, 4500);
    return () => window.clearTimeout(timer);
  }, []);

  useEffect(() => {
    if (!mobileOpen) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") setMobileOpen(false);
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [mobileOpen]);

  useEffect(() => {
    const matched =
      ALL_NAV_ITEMS.find((item) =>
        item.to === "/"
          ? location.pathname === "/"
          : location.pathname.startsWith(item.to),
      ) ?? CORE_MMO_NAV[0];
    trackActivity({
      feature: matched.id,
      eventType: "page_view",
      action: `visit:${location.pathname}${location.search}`,
      path: `${location.pathname}${location.search}`,
    });
  }, [location.pathname, location.search]);

  const toggleTools = () => {
    setToolsExpanded((prev) => {
      const next = !prev;
      try {
        localStorage.setItem("mmo_sidebar_tools_open", next ? "1" : "0");
      } catch {
        return next;
      }
      return next;
    });
  };

  const handleApplyUpdate = async () => {
    setUpdatingApp(true);
    setUpdateMsg(null);
    try {
      const res = await applyAppUpdate();
      if (res.ok && res.result) {
        setUpdateMsg(res.result.message);
      } else {
        setUpdateMsg(res.error || "Update failed.");
      }
    } catch (err) {
      setUpdateMsg(err instanceof Error ? err.message : "Update failed.");
    } finally {
      setUpdatingApp(false);
    }
  };

  const activeNav =
    ALL_NAV_ITEMS.find((item) =>
      item.to === "/"
        ? location.pathname === "/"
        : location.pathname.startsWith(item.to),
    ) ?? CORE_MMO_NAV[0];

  const getBadge = (id: DashboardSection): number | null => {
    if (id === "projects") return projectCount;
    if (id === "voice") return audioCount;
    if (id === "memory") return ruleCount;
    return null;
  };

  const renderNavItem = (item: NavItem) => {
    const Icon = item.icon;
    const badge = getBadge(item.id);
    return (
      <NavLink
        key={item.id}
        to={item.to}
        end={item.to === "/"}
        className={({ isActive }) =>
          `min-h-9 py-1.5 flex items-center justify-between gap-2 px-2.5 rounded-[3px] text-[13px] transition-colors ${
            isActive
              ? "bg-[var(--studio-indigo-soft)] text-[var(--studio-indigo-ink)] font-semibold border border-[var(--studio-indigo-border)]"
              : "text-[var(--studio-secondary)] hover:bg-[var(--studio-surface-subtle)] hover:text-[var(--studio-ink)] border border-transparent"
          }`
        }
      >
        <span className="flex items-center gap-2.5 min-w-0">
          <Icon className={`h-4 w-4 shrink-0 ${item.iconColor}`} />
          <span className="break-words">{t(item.labelKey)}</span>
        </span>
        {badge !== null && (
          <span className="text-[11px] font-mono tabular-nums px-1.5 py-0.5 rounded-[2px] bg-[var(--studio-surface-subtle)] text-[var(--studio-muted)] shrink-0">
            {badge}
          </span>
        )}
      </NavLink>
    );
  };

  const renderNavContent = () => (
    <>
      <div className="min-h-12 px-3.5 py-2 border-b border-[var(--studio-border)] flex items-center justify-between gap-2">
        <button
          type="button"
          onClick={() => navigate("/")}
          className="flex items-center gap-2 text-left min-w-0"
        >
          <img
            src="/logo.png"
            alt="Khmer Reel Studio"
            className="h-7 w-7 rounded-[4px] shrink-0 object-cover border border-[var(--studio-border)]"
          />
          <div className="min-w-0">
            <div className="text-[13px] font-semibold tracking-tight text-[var(--studio-ink)] truncate">
              {t("app.name")}
            </div>
          </div>
        </button>

        <span
          title={serverHealthy ? "Local server online" : "Local server offline"}
          className={`hidden md:inline-block h-2 w-2 rounded-full shrink-0 ${
            serverHealthy ? "bg-[#16A34A]" : "bg-[#DC2626]"
          }`}
        />

        <button
          type="button"
          onClick={() => setMobileOpen(false)}
          className="md:hidden h-8 w-8 flex items-center justify-center rounded-[3px] text-[var(--studio-muted)] hover:bg-[var(--studio-surface-subtle)]"
          aria-label="Close navigation"
        >
          <X className="h-4 w-4" />
        </button>
      </div>

      <nav aria-label="Primary navigation" className="flex-1 overflow-y-auto px-2.5 py-3 space-y-4">
        <div className="space-y-0.5">
          <div className="px-2.5 pb-1 text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
            {t("nav.workspace")}
          </div>
          {CORE_MMO_NAV.map((item) => renderNavItem(item))}
        </div>

        <div className="pt-3 border-t border-[var(--studio-border)] space-y-0.5">
          <button
            type="button"
            onClick={toggleTools}
            aria-expanded={toolsExpanded}
            className="w-full min-h-8 py-1 flex items-center justify-between px-2.5 text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)] hover:text-[var(--studio-ink)] rounded-[3px]"
          >
            <span>
              {t("nav.tools")} ({SECONDARY_TOOLS_NAV.length})
            </span>
            {toolsExpanded ? (
              <ChevronDown className="h-3.5 w-3.5" />
            ) : (
              <ChevronRight className="h-3.5 w-3.5" />
            )}
          </button>
          {toolsExpanded && (
            <div className="space-y-0.5 pt-0.5">
              {SECONDARY_TOOLS_NAV.map((item) => renderNavItem(item))}
            </div>
          )}
        </div>
      </nav>

      <div className="p-2.5 border-t border-[var(--studio-border)] space-y-1.5">
        {renderNavItem(FOOTER_SETTINGS_NAV)}
        {onOpenWizard && (
          <button
            type="button"
            onClick={onOpenWizard}
            className="w-full min-h-8 py-1 flex items-center justify-center gap-2 px-3 text-xs font-medium rounded-[3px] border border-[var(--studio-indigo-border)] bg-[var(--studio-indigo-soft)] hover:bg-[var(--studio-indigo-soft)]/80 text-[var(--studio-indigo-ink)] transition-colors"
          >
            <Wand2 className="h-3.5 w-3.5" />
            {t("nav.setupGuide")}
          </button>
        )}
        <button
          type="button"
          onClick={onRefresh}
          disabled={refreshing}
          className="w-full min-h-8 py-1 flex items-center justify-center gap-2 px-3 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-[var(--studio-surface)] hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] transition-colors disabled:opacity-50"
        >
          <RefreshCw className={`h-3.5 w-3.5 ${refreshing ? "animate-spin" : ""}`} />
          {t("nav.sync")}
        </button>
      </div>
    </>
  );

  return (
    <div className="min-h-screen flex bg-[var(--studio-bg)] text-[var(--studio-ink)]">
      <a
        href="#studio-main"
        className="sr-only focus:not-sr-only focus:fixed focus:top-2 focus:left-2 focus:z-50 focus:px-3 focus:py-1.5 focus:rounded-[3px] focus:bg-[var(--studio-primary)] focus:text-white focus:text-xs"
      >
        Skip to main content
      </a>

      <aside className="hidden md:flex md:w-60 shrink-0 bg-[var(--studio-surface)] border-r border-[var(--studio-border)] flex-col sticky top-0 h-screen">
        {renderNavContent()}
      </aside>

      {mobileOpen && (
        <div className="fixed inset-0 z-50 md:hidden flex" role="dialog" aria-modal="true" aria-label="Navigation menu">
          <div
            className="fixed inset-0 bg-black/35"
            onClick={() => setMobileOpen(false)}
          />
          <aside className="relative w-64 max-w-[84vw] bg-[var(--studio-surface)] border-r border-[var(--studio-border)] h-full flex flex-col z-10">
            {renderNavContent()}
          </aside>
        </div>
      )}

      <div className="flex-1 min-w-0 flex flex-col">
        <header className="relative sticky top-0 z-30 bg-[var(--studio-surface)] border-b border-[var(--studio-border)] px-4 md:px-6 min-h-12 py-1.5 flex items-center justify-between gap-3">
          <TopLoadingBar active={refreshing} />
          <div className="flex items-center gap-2.5 min-w-0">
            <button
              type="button"
              onClick={() => setMobileOpen(true)}
              className="md:hidden h-8 w-8 flex items-center justify-center rounded-[3px] border border-[var(--studio-border-strong)] text-[var(--studio-ink)] hover:bg-[var(--studio-surface-subtle)]"
              aria-label="Open navigation menu"
            >
              <Menu className="h-4 w-4" />
            </button>
            <span className="text-[13px] font-semibold text-[var(--studio-ink)] truncate">
              {t(activeNav.labelKey)}
            </span>
          </div>

          <div className="flex items-center gap-2 shrink-0">
            <div
              className="inline-flex items-center rounded-[3px] border border-[var(--studio-border-strong)] bg-[var(--studio-surface-subtle)] p-0.5"
              role="group"
              aria-label="Language switch"
            >
              <Languages className="h-3.5 w-3.5 text-[var(--studio-muted)] mx-1.5 hidden sm:block" />
              <button
                type="button"
                onClick={() => setLang("km")}
                className={`px-2 py-1 text-xs rounded-[2px] font-medium transition-colors ${
                  lang === "km"
                    ? "bg-[var(--studio-primary)] text-white"
                    : "text-[var(--studio-secondary)] hover:text-[var(--studio-ink)]"
                }`}
              >
                ខ្មែរ
              </button>
              <button
                type="button"
                onClick={() => setLang("en")}
                className={`px-2 py-1 text-xs rounded-[2px] font-medium transition-colors ${
                  lang === "en"
                    ? "bg-[var(--studio-primary)] text-white"
                    : "text-[var(--studio-secondary)] hover:text-[var(--studio-ink)]"
                }`}
              >
                EN
              </button>
            </div>

            <span
              title="Cambodia Local Time (Asia/Phnom_Penh)"
              className="hidden lg:inline-flex items-center gap-1.5 min-h-8 px-2.5 rounded-[3px] bg-[var(--studio-surface-subtle)] border border-[var(--studio-border)] text-xs font-mono tabular-nums text-[var(--studio-secondary)]"
            >
              <Clock className="h-3.5 w-3.5 text-[var(--studio-muted)]" />
              ICT {ictTime}
            </span>

            <button
              type="button"
              onClick={() => navigate("/publish")}
              className="min-h-8 inline-flex items-center gap-1.5 px-3 py-1 rounded-[3px] border border-[var(--studio-border-strong)] bg-[var(--studio-surface)] hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] text-xs font-medium transition-colors"
            >
              <Send className="h-3.5 w-3.5" />
              <span className="hidden sm:inline">{t("nav.publishBtn")}</span>
            </button>

            <button
              type="button"
              onClick={() => navigate("/video")}
              className="min-h-8 inline-flex items-center gap-1.5 px-3 py-1 rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white text-xs font-medium transition-colors"
            >
              <Plus className="h-3.5 w-3.5" />
              <span className="hidden sm:inline">{t("nav.newVideo")}</span>
            </button>
          </div>
        </header>

        {updateInfo?.updateAvailable && (
          <div className="bg-[var(--studio-indigo-soft)] border-b border-[var(--studio-indigo-border)] px-4 md:px-6 py-2 flex flex-wrap items-center justify-between gap-2 text-xs">
            <div className="flex items-center gap-2 text-[var(--studio-indigo-ink)] font-medium">
              <Download className="h-3.5 w-3.5 text-[var(--studio-primary)] shrink-0" />
              <span>
                {t("update.bannerTitle")}: <strong>{updateInfo.latestVersion}</strong>
              </span>
            </div>
            <div className="flex items-center gap-2">
              <button
                type="button"
                onClick={() => setShowUpdateModal(true)}
                className="min-h-7 px-2.5 py-1 rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white text-xs font-medium"
              >
                {t("update.viewNotes")}
              </button>
              <button
                type="button"
                onClick={() => setUpdateInfo(null)}
                className="min-h-7 px-2 py-1 rounded-[3px] text-[var(--studio-secondary)] hover:text-[var(--studio-ink)] text-xs"
              >
                {t("update.later")}
              </button>
            </div>
          </div>
        )}

        <main id="studio-main" className="flex-1 min-w-0 w-full px-4 py-6 md:px-6">
          <div className="max-w-7xl mx-auto">{children}</div>
        </main>
      </div>

      {showUpdateModal && updateInfo && (
        <div
          className="fixed inset-0 z-50 flex items-center justify-center bg-black/45 p-4"
          role="dialog"
          aria-modal="true"
        >
          <div className="w-full max-w-lg bg-white border border-[var(--studio-border)] rounded-[3px] p-5 space-y-4 shadow-xl">
            <div className="flex items-center justify-between gap-3">
              <div className="text-sm font-semibold text-[var(--studio-ink)] flex items-center gap-2">
                <Download className="h-4 w-4 text-[var(--studio-primary)]" />
                {t("update.modalTitle")}: {updateInfo.latestVersion}
              </div>
              <button
                type="button"
                onClick={() => setShowUpdateModal(false)}
                className="h-7 w-7 flex items-center justify-center rounded-[3px] hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-muted)]"
              >
                <X className="h-4 w-4" />
              </button>
            </div>

            <div className="flex items-center gap-3 text-xs text-[var(--studio-secondary)]">
              <span>
                {t("update.current")}: <strong className="font-mono">{updateInfo.currentVersion}</strong>
              </span>
              <span>→</span>
              <span>
                {t("update.latest")}: <strong className="font-mono text-[var(--studio-primary)]">{updateInfo.latestVersion}</strong>
              </span>
            </div>

            {updateInfo.releaseNotes && (
              <div className="p-3 rounded-[3px] bg-[var(--studio-surface-subtle)] border border-[var(--studio-border)] text-xs text-[var(--studio-secondary)] whitespace-pre-wrap max-h-48 overflow-y-auto">
                {updateInfo.releaseNotes}
              </div>
            )}

            <div className="p-2.5 rounded-[3px] bg-[var(--studio-success-bg)] border border-[var(--studio-success-border)] text-xs text-[var(--studio-success-ink)]">
              {t("update.backupNote")}
            </div>

            {updateMsg && (
              <div className="p-2.5 rounded-[3px] bg-[var(--studio-indigo-soft)] border border-[var(--studio-indigo-border)] text-xs text-[var(--studio-indigo-ink)]">
                {updateMsg}
              </div>
            )}

            <div className="flex items-center justify-end gap-2 pt-1">
              <button
                type="button"
                disabled={updatingApp}
                onClick={() => setShowUpdateModal(false)}
                className="min-h-8 px-3 py-1 rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-xs font-medium text-[var(--studio-ink)]"
              >
                {t("update.later")}
              </button>
              <button
                type="button"
                disabled={updatingApp}
                onClick={() => void handleApplyUpdate()}
                className="min-h-8 inline-flex items-center gap-1.5 px-4 py-1 rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white text-xs font-medium disabled:opacity-50"
              >
                <Download className="h-3.5 w-3.5" />
                {updatingApp ? t("update.updating") : t("update.updateNow")}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
