import axios from "axios";
import React, { useEffect, useRef, useState } from "react";
import {
  Activity,
  AlertTriangle,
  ArrowRight,
  Bot,
  Check,
  CheckCircle2,
  CircleDashed,
  Clock,
  Copy,
  Cpu,
  Database,
  FileText,
  Gauge,
  Layers,
  Loader2,
  RefreshCw,
  RotateCcw,
  RotateCw,
  Search,
  ShieldCheck,
  Sparkles,
  Trash2,
  User,
  Wrench,
  X,
  XCircle,
} from "lucide-react";
import { useI18n } from "../../shared/i18n/I18nContext";
import { extractErrorMessage } from "../../shared/types/studio";
import { showErrorAlert, showSuccessToast } from "../../shared/utils/swal";
import { restartApp, waitForServerAndReload } from "../settings";
import { DiagnosticsHotspotsPanel } from "./components/DiagnosticsHotspotsPanel";
import { LogsChartsGrid } from "./components/LogsChartsGrid";
import { LogsReportPanel } from "./components/LogsReportPanel";
import { TelemetryFlowDiagram } from "./components/TelemetryFlowDiagram";
import { useLogsDashboard } from "./hooks/useLogsDashboard";
import type {
  LogsHealthStatus,
  LogsTabId,
  LogsTimeframeDays,
} from "./types/logs";
import {
  formatCompactNumber,
  formatDateTime,
  formatLatencyMs,
  formatPercent,
  getAreaLabelKey,
  getHealthStatusFromScore,
  getRecommendationMeta,
  getSeverityTone,
  getSpeedRating,
  getStatusTone,
} from "./utils/formatters";

const TABS: ReadonlyArray<{
  id: LogsTabId;
  labelKey: string;
}> = [
  { id: "usage", labelKey: "logs.tabs.usage" },
  { id: "activity", labelKey: "logs.tabs.activity" },
  { id: "publish", labelKey: "logs.tabs.publish" },
  { id: "report", labelKey: "logs.tabs.report" },
];

const TIMEFRAME_OPTIONS: ReadonlyArray<{
  value: LogsTimeframeDays;
  labelKey: string;
}> = [
  { value: 7, labelKey: "logs.window.7d" },
  { value: 14, labelKey: "logs.window.14d" },
  { value: 30, labelKey: "logs.window.30d" },
  { value: 90, labelKey: "logs.window.90d" },
  { value: 0, labelKey: "logs.window.all" },
];

function renderTabIcon(tabId: LogsTabId): React.ReactNode {
  if (tabId === "usage") {
    return <Sparkles className="h-3.5 w-3.5 shrink-0" />;
  }
  if (tabId === "activity") {
    return <Activity className="h-3.5 w-3.5 shrink-0" />;
  }
  if (tabId === "publish") {
    return <Database className="h-3.5 w-3.5 shrink-0" />;
  }
  return <FileText className="h-3.5 w-3.5 shrink-0" />;
}

function renderStatusIcon(status: LogsHealthStatus): React.ReactNode {
  if (status === "healthy") {
    return <CheckCircle2 className="h-3.5 w-3.5 shrink-0" />;
  }
  if (status === "warning") {
    return <AlertTriangle className="h-3.5 w-3.5 shrink-0" />;
  }
  if (status === "critical") {
    return <XCircle className="h-3.5 w-3.5 shrink-0" />;
  }
  return <CircleDashed className="h-3.5 w-3.5 shrink-0" />;
}

function renderRecommendationIcon(
  kind: "error" | "improve" | "keep" | "low" | "unused",
): React.ReactNode {
  if (kind === "error") {
    return <AlertTriangle className="h-3 w-3 shrink-0" />;
  }
  if (kind === "improve") {
    return <Sparkles className="h-3 w-3 shrink-0" />;
  }
  if (kind === "keep") {
    return <CheckCircle2 className="h-3 w-3 shrink-0" />;
  }
  if (kind === "low") {
    return <Wrench className="h-3 w-3 shrink-0" />;
  }
  return <CircleDashed className="h-3 w-3 shrink-0" />;
}

function renderActorBadge(
  actor: string,
  t: (key: string) => string,
): React.ReactNode {
  if (actor === "ai_agent") {
    return (
      <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-[2px] border border-[#E9D5FF] bg-[#FAF5FF] text-[#6B21A8] text-[11px] font-medium">
        <Bot className="h-3 w-3" />
        {t("logs.activity.actorAgentShort")}
      </span>
    );
  }
  if (actor === "system") {
    return (
      <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-[2px] border border-[var(--studio-border-strong)] bg-[var(--studio-surface-subtle)] text-[var(--studio-secondary)] text-[11px] font-medium">
        <Cpu className="h-3 w-3" />
        {t("logs.flow.sourceSystem")}
      </span>
    );
  }
  return (
    <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-[2px] border border-[#BFDBFE] bg-[var(--studio-accent-soft)] text-[var(--studio-accent)] text-[11px] font-medium">
      <User className="h-3 w-3" />
      {t("logs.activity.actorUserShort")}
    </span>
  );
}

function renderCopyPromptIcon(
  copied: boolean,
  copying: boolean,
): React.ReactNode {
  if (copied) {
    return <Check className="h-3.5 w-3.5 text-[#4ADE80]" />;
  }
  if (copying) {
    return <Loader2 className="h-3.5 w-3.5 animate-spin" />;
  }
  return <Copy className="h-3.5 w-3.5" />;
}

function parseTimeframeValue(raw: string): LogsTimeframeDays {
  const num = Number(raw);
  if (num === 7 || num === 14 || num === 30 || num === 90 || num === 0) {
    return num;
  }
  return 30;
}

export const AuditLogsPage: React.FC = () => {
  const { t } = useI18n();
  const state = useLogsDashboard();
  const [restartingApp, setRestartingApp] = useState(false);

  const tabRefs = useRef<Array<HTMLButtonElement | null>>([]);
  const cancelResetBtnRef = useRef<HTMLButtonElement | null>(null);

  const handleRestartNow = async () => {
    setRestartingApp(true);
    try {
      const res = await restartApp();
      if (res.ok && res.restarting) {
        void showSuccessToast(t("settings.restarting"));
        waitForServerAndReload();
      } else {
        const msg = res.error || t("settings.restartManualHint");
        void showErrorAlert(t("settings.restartApp"), msg);
      }
    } catch (err) {
      const status = axios.isAxiosError(err) ? err.response?.status : undefined;
      if (status === 404 || status === 405) {
        void showErrorAlert(
          t("settings.restartApp"),
          t("settings.restartManualHint"),
        );
      } else {
        void showErrorAlert(
          t("settings.restartApp"),
          extractErrorMessage(err),
        );
      }
    } finally {
      setRestartingApp(false);
    }
  };

  useEffect(() => {
    if (!state.confirmResetOpen) {
      return;
    }
    cancelResetBtnRef.current?.focus();
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        state.setConfirmResetOpen(false);
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [state.confirmResetOpen, state.setConfirmResetOpen]);

  const handleTabKeyDown = (event: React.KeyboardEvent, idx: number) => {
    if (event.key !== "ArrowRight" && event.key !== "ArrowLeft") {
      return;
    }
    event.preventDefault();
    const nextIdx =
      event.key === "ArrowRight"
        ? (idx + 1) % TABS.length
        : (idx - 1 + TABS.length) % TABS.length;
    state.setActiveTab(TABS[nextIdx].id);
    tabRefs.current[nextIdx]?.focus();
  };

  const intel = state.intelligence;
  const overview = intel?.overview ?? null;
  const reliabilityScore = Math.round(intel?.reliabilityScore ?? 0);
  const healthStatus: LogsHealthStatus =
    intel?.status ?? getHealthStatusFromScore(reliabilityScore);
  const healthTone = getStatusTone(healthStatus);

  const totalEvents = overview?.totalEvents ?? 0;
  const userEvents = overview?.userEvents ?? 0;
  const agentEvents = overview?.agentEvents ?? 0;
  const totalErrors = overview?.totalErrors ?? 0;
  const errorRate = overview?.errorRate ?? 0;
  const avgLatencyMs = overview?.avgLatencyMs ?? 0;
  const speedRating = getSpeedRating(avgLatencyMs);
  const slowCount = intel?.slowestActions.length ?? 0;
  const highUsageFeatures = overview?.highUsageFeatures ?? 0;
  const pruneCandidateFeatures = overview?.pruneCandidateFeatures ?? 0;

  const features = intel?.features ?? [];
  const insights = intel?.insights ?? [];
  const isRefreshing =
    state.loadingIntel ||
    state.loadingStream ||
    state.loadingPublish ||
    state.loadingReport;

  const renderActivityTableBody = (): React.ReactNode => {
    if (state.loadingStream && state.activityLogs.length === 0) {
      return (
        <tr>
          <td
            colSpan={6}
            className="px-4 py-10 text-center text-xs text-[var(--studio-muted)]"
          >
            <span className="inline-flex items-center gap-2">
              <Loader2 className="h-3.5 w-3.5 animate-spin" />
              {t("logs.common.loading")}
            </span>
          </td>
        </tr>
      );
    }
    if (state.activityLogs.length === 0) {
      return (
        <tr>
          <td colSpan={6} className="px-4 py-12 text-center">
            <p className="text-sm font-medium text-[var(--studio-ink)]">
              {t("logs.activity.emptyTitle")}
            </p>
            <p className="mt-1 text-xs text-[var(--studio-muted)]">
              {state.hasActiveActivityFilters
                ? t("logs.activity.emptyFiltered")
                : t("logs.activity.emptyDefault")}
            </p>
            {state.hasActiveActivityFilters && (
              <button
                type="button"
                onClick={state.resetActivityFilters}
                className="mt-3 h-8 px-3 rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-xs font-medium text-[var(--studio-ink)]"
              >
                {t("logs.common.clearFilters")}
              </button>
            )}
          </td>
        </tr>
      );
    }
    const extractActivityError = (metaJson?: string): string => {
      if (!metaJson || metaJson === "{}") return "";
      try {
        const parsed = JSON.parse(metaJson) as {
          error?: unknown;
          message?: unknown;
          detail?: unknown;
        };
        if (typeof parsed.error === "string" && parsed.error.trim()) {
          return parsed.error.trim();
        }
        if (typeof parsed.message === "string" && parsed.message.trim()) {
          return parsed.message.trim();
        }
        if (typeof parsed.detail === "string" && parsed.detail.trim()) {
          return parsed.detail.trim();
        }
      } catch {
        return "";
      }
      return "";
    };

    return state.activityLogs.map((item) => {
      const isError = item.statusCode >= 400;
      const errDetail = isError ? extractActivityError(item.metaJson) : "";
      return (
        <tr
          key={item.id}
          className="hover:bg-[var(--studio-surface-subtle)] transition-colors"
        >
          <td className="px-4 py-2.5 font-mono text-xs text-[var(--studio-muted)] whitespace-nowrap tabular-nums">
            {formatDateTime(item.createdAt)}
          </td>
          <td className="px-4 py-2.5 whitespace-nowrap">
            {renderActorBadge(item.actor, t)}
          </td>
          <td className="px-4 py-2.5 whitespace-nowrap">
            <span className="px-2 py-0.5 rounded-[2px] bg-[var(--studio-surface-subtle)] border border-[var(--studio-border)] text-[var(--studio-secondary)] text-[11px] font-medium">
              {item.feature}
            </span>
          </td>
          <td className="px-4 py-2.5 font-mono text-xs text-[var(--studio-muted)] whitespace-nowrap">
            {item.eventType}
          </td>
          <td className="px-4 py-2.5 font-mono text-xs text-[var(--studio-ink)]">
            <div>{item.action}</div>
            {isError && errDetail && (
              <div className="mt-1 font-sans text-[11px] text-[var(--studio-danger-ink)] break-words khmer-safe">
                {`${t("logs.publish.errorPrefix")}: ${errDetail}`}
              </div>
            )}
          </td>
          <td className="px-4 py-2.5 text-right font-mono text-xs whitespace-nowrap tabular-nums">
            <span
              className={
                isError
                  ? "text-[var(--studio-danger-ink)] font-semibold"
                  : "text-[var(--studio-success-ink)] font-medium"
              }
            >
              {item.statusCode}
            </span>
            {item.durationMs > 0 && (
              <span className="text-[var(--studio-muted)] ml-2">
                {formatLatencyMs(item.durationMs)}
              </span>
            )}
          </td>
        </tr>
      );
    });
  };

  const renderPublishTableBody = (): React.ReactNode => {
    if (state.loadingPublish && state.publishLogs.length === 0) {
      return (
        <tr>
          <td
            colSpan={6}
            className="px-4 py-10 text-center text-xs text-[var(--studio-muted)]"
          >
            <span className="inline-flex items-center gap-2">
              <Loader2 className="h-3.5 w-3.5 animate-spin" />
              {t("logs.common.loading")}
            </span>
          </td>
        </tr>
      );
    }
    if (state.publishLogs.length === 0) {
      return (
        <tr>
          <td colSpan={6} className="px-4 py-12 text-center">
            <p className="text-sm font-medium text-[var(--studio-ink)]">
              {t("logs.publish.emptyTitle")}
            </p>
            {state.hasActivePublishFilters && (
              <button
                type="button"
                onClick={state.resetPublishFilters}
                className="mt-3 h-8 px-3 rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-xs font-medium text-[var(--studio-ink)]"
              >
                {t("logs.common.clearFilters")}
              </button>
            )}
          </td>
        </tr>
      );
    }
    return state.publishLogs.map((item) => {
      const isOk = item.status === "ok";
      return (
        <tr
          key={item.id}
          className="hover:bg-[var(--studio-surface-subtle)] align-top transition-colors"
        >
          <td className="px-4 py-2.5 font-mono text-xs text-[var(--studio-muted)] whitespace-nowrap tabular-nums">
            {formatDateTime(item.createdAt)}
          </td>
          <td className="px-4 py-2.5 whitespace-nowrap">
            {isOk ? (
              <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-[2px] border border-[var(--studio-success-border)] bg-[var(--studio-success-bg)] text-[var(--studio-success-ink)] text-[11px] font-medium">
                <CheckCircle2 className="h-3 w-3" />
                {t("logs.publish.statusOkShort")}
              </span>
            ) : (
              <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-[2px] border border-[var(--studio-danger-border)] bg-[var(--studio-danger-bg)] text-[var(--studio-danger-ink)] text-[11px] font-medium">
                <XCircle className="h-3 w-3" />
                {t("logs.publish.statusErrorShort")}
              </span>
            )}
          </td>
          <td className="px-4 py-2.5 whitespace-nowrap">
            <span className="px-2 py-0.5 rounded-[2px] bg-[var(--studio-surface-subtle)] border border-[var(--studio-border)] text-[var(--studio-secondary)] text-[11px] font-medium uppercase">
              {item.platform}
            </span>
          </td>
          <td className="px-4 py-2.5 font-mono text-xs text-[var(--studio-ink)] whitespace-nowrap">
            {item.action}
          </td>
          <td className="px-4 py-2.5">
            <div className="font-medium text-[var(--studio-ink)]">
              {item.destinationName || item.projectSlug || "—"}
            </div>
            {item.remoteId && (
              <div className="mt-0.5 font-mono text-xs text-[var(--studio-muted)]">
                {`ID: ${item.remoteId}`}
              </div>
            )}
          </td>
          <td className="px-4 py-2.5 max-w-[380px]">
            {item.title && (
              <div className="font-medium text-[var(--studio-ink)] truncate">
                {item.title}
              </div>
            )}
            {item.detail && (
              <div className="text-xs text-[var(--studio-secondary)] break-words">
                {item.detail}
              </div>
            )}
            {item.errorMessage && (
              <div className="mt-1 text-xs text-[var(--studio-danger-ink)] break-words">
                {`${t("logs.publish.errorPrefix")}: ${item.errorMessage}`}
              </div>
            )}
          </td>
        </tr>
      );
    });
  };

  const renderFeatureMatrixBody = (): React.ReactNode => {
    if (state.loadingIntel && features.length === 0) {
      return (
        <tr>
          <td
            colSpan={9}
            className="px-4 py-10 text-center text-xs text-[var(--studio-muted)]"
          >
            <span className="inline-flex items-center gap-2">
              <Loader2 className="h-3.5 w-3.5 animate-spin" />
              {t("logs.common.loading")}
            </span>
          </td>
        </tr>
      );
    }
    if (features.length === 0) {
      return (
        <tr>
          <td
            colSpan={9}
            className="px-4 py-10 text-center text-xs text-[var(--studio-muted)]"
          >
            {t("logs.matrix.empty")}
          </td>
        </tr>
      );
    }
    return features.map((feature) => {
      const badge = getRecommendationMeta(feature.recommendation);
      const latency = feature.avgLatencyMs ?? 0;
      return (
        <tr
          key={feature.feature}
          className="hover:bg-[var(--studio-surface-subtle)] transition-colors"
        >
          <td className="px-4 py-2.5">
            <div className="font-medium text-[var(--studio-ink)]">
              {feature.label}
            </div>
            <div className="mt-0.5 text-xs font-mono text-[var(--studio-muted)]">
              {feature.route || feature.feature}
              {feature.lastUsedAt && (
                <span className="ml-2 font-sans">
                  {`· ${t("logs.matrix.lastUsed")} ${formatDateTime(feature.lastUsedAt)}`}
                </span>
              )}
            </div>
          </td>
          <td className="px-3 py-2.5 text-right font-mono font-semibold text-[var(--studio-ink)] tabular-nums">
            {feature.totalEvents.toLocaleString()}
          </td>
          <td className="px-3 py-2.5 text-right font-mono text-[var(--studio-secondary)] tabular-nums">
            {feature.pageViews.toLocaleString()}
          </td>
          <td className="px-3 py-2.5 text-right font-mono text-[var(--studio-secondary)] tabular-nums">
            {feature.apiCalls.toLocaleString()}
          </td>
          <td className="px-3 py-2.5 text-right font-mono text-[var(--studio-secondary)] tabular-nums whitespace-nowrap">
            {`${feature.userEvents} / ${feature.agentEvents}`}
          </td>
          <td className="px-3 py-2.5 text-right font-mono text-[var(--studio-secondary)] tabular-nums whitespace-nowrap">
            {latency > 0 ? formatLatencyMs(latency) : "—"}
          </td>
          <td className="px-3 py-2.5 text-right font-mono tabular-nums">
            {feature.errorCount > 0 ? (
              <span className="inline-flex items-center justify-end gap-1 text-[var(--studio-danger-ink)] font-semibold">
                <AlertTriangle className="h-3.5 w-3.5" />
                {feature.errorCount}
              </span>
            ) : (
              <span className="text-[var(--studio-muted)]">0</span>
            )}
          </td>
          <td className="px-3 py-2.5 whitespace-nowrap">
            <span
              className={`inline-flex items-center gap-1 px-2 py-0.5 rounded-[2px] border text-[11px] font-medium ${badge.badgeClass}`}
            >
              {renderRecommendationIcon(badge.kind)}
              {t(badge.labelKey)}
            </span>
          </td>
          <td className="px-4 py-2.5 text-xs text-[var(--studio-secondary)] max-w-[260px] khmer-safe">
            {feature.reason}
          </td>
        </tr>
      );
    });
  };

  const getTabCount = (tabId: LogsTabId): number | undefined => {
    if (tabId === "usage" && features.length > 0) {
      return features.length;
    }
    if (tabId === "activity" && state.activityLogs.length > 0) {
      return state.activityLogs.length;
    }
    if (tabId === "publish" && state.publishLogs.length > 0) {
      return state.publishLogs.length;
    }
    return undefined;
  };

  return (
    <div className="space-y-5">
      <div className="sr-only" role="status" aria-live="polite">
        {state.notice ?? ""}
      </div>

      <header className="flex flex-col gap-3 lg:flex-row lg:items-end lg:justify-between">
        <div className="flex items-start gap-3">
          <div className="h-9 w-9 rounded-[3px] bg-[var(--studio-indigo-soft)] border border-[var(--studio-indigo-border)] flex items-center justify-center shrink-0 mt-0.5">
            <Activity className="h-4 w-4 text-[var(--studio-primary)]" />
          </div>
          <div className="space-y-1">
            <div className="flex flex-wrap items-center gap-2">
              <h1 className="text-xl font-semibold tracking-tight text-[var(--studio-ink)] khmer-safe">
                {t("logs.title")}
              </h1>
              <span className="inline-block px-2 py-0.5 rounded-[2px] bg-[var(--studio-surface)] border border-[var(--studio-border)] text-[11px] font-mono text-[var(--studio-muted)]">
                {state.dbPath}
              </span>
              {state.loadingIntel && (
                <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-[2px] bg-[var(--studio-surface-subtle)] border border-[var(--studio-border)] text-[11px] text-[var(--studio-muted)]">
                  <Loader2 className="h-3 w-3 animate-spin" />
                  {t("logs.common.syncing")}
                </span>
              )}
            </div>
            <p className="text-[13px] text-[var(--studio-muted)] max-w-2xl khmer-safe">
              {t("logs.subtitle")}
            </p>
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <label htmlFor="logs-time-window" className="sr-only">
            {t("logs.window.label")}
          </label>
          <select
            id="logs-time-window"
            value={state.days}
            onChange={(event) =>
              state.setDays(parseTimeframeValue(event.target.value))
            }
            className="h-8 px-2.5 rounded-[3px] border border-[var(--studio-border-strong)] bg-[var(--studio-surface)] text-xs font-medium text-[var(--studio-ink)] transition-colors"
          >
            {TIMEFRAME_OPTIONS.map((opt) => (
              <option key={opt.value} value={opt.value}>
                {t(opt.labelKey)}
              </option>
            ))}
          </select>

          <button
            type="button"
            onClick={() => void state.handleCopyQuickPrompt()}
            disabled={state.copyingPrompt}
            className="h-8 inline-flex items-center gap-1.5 px-3 rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white text-xs font-medium disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
          >
            {renderCopyPromptIcon(state.copiedPrompt, state.copyingPrompt)}
            {state.copiedPrompt
              ? t("logs.header.copiedPrompt")
              : t("logs.header.copyPrompt")}
          </button>

          <button
            type="button"
            onClick={() => void state.refreshCurrent()}
            disabled={isRefreshing}
            className="h-8 inline-flex items-center gap-1.5 px-3 rounded-[3px] border border-[var(--studio-border-strong)] bg-[var(--studio-surface)] hover:bg-[var(--studio-surface-subtle)] text-xs font-medium text-[var(--studio-ink)] disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
          >
            <RefreshCw
              className={`h-3.5 w-3.5 ${isRefreshing ? "animate-spin" : ""}`}
            />
            {t("common.refresh")}
          </button>

          <button
            type="button"
            onClick={() => state.setConfirmResetOpen(true)}
            className="h-8 inline-flex items-center gap-1.5 px-3 rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface)] hover:bg-[var(--studio-danger-bg)] hover:text-[var(--studio-danger-ink)] hover:border-[var(--studio-danger-border)] text-xs font-medium text-[var(--studio-muted)] transition-colors"
          >
            <Trash2 className="h-3.5 w-3.5" />
            {t("logs.header.resetStats")}
          </button>
        </div>
      </header>

      <div className="studio-card grid grid-cols-2 md:grid-cols-3 xl:grid-cols-5 divide-y md:divide-y-0 md:divide-x divide-[var(--studio-border)] overflow-hidden">
        <article className="p-4 space-y-1.5">
          <div className="flex items-center justify-between gap-2">
            <p className="text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
              {t("logs.kpi.reliability")}
            </p>
            <ShieldCheck className="h-3.5 w-3.5 text-[var(--studio-primary)] shrink-0" />
          </div>
          <div className="flex items-baseline gap-2 flex-wrap">
            <p className="text-2xl font-semibold tracking-tight text-[var(--studio-ink)] tabular-nums">
              {`${reliabilityScore}/100`}
            </p>
            <span
              className={`inline-flex items-center gap-1 px-1.5 py-0.5 rounded-[2px] border text-[10px] font-medium ${healthTone.badgeClass}`}
            >
              {renderStatusIcon(healthStatus)}
              {t(healthTone.labelKey)}
            </span>
          </div>
          <p className="text-[11px] text-[var(--studio-muted)]">
            {t("logs.kpi.reliabilitySub")}
          </p>
        </article>

        <article className="p-4 space-y-1.5">
          <div className="flex items-center justify-between gap-2">
            <p className="text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
              {t("logs.kpi.trackedEvents")}
            </p>
            <Activity className="h-3.5 w-3.5 text-[var(--studio-primary)] shrink-0" />
          </div>
          <p className="text-2xl font-semibold tracking-tight text-[var(--studio-ink)] tabular-nums">
            {formatCompactNumber(totalEvents)}
          </p>
          <p className="text-[11px] text-[var(--studio-muted)] font-mono tabular-nums">
            {`${t("logs.kpi.userShort")} ${formatCompactNumber(userEvents)} · ${t("logs.kpi.agentShort")} ${formatCompactNumber(agentEvents)}`}
          </p>
        </article>

        <article className="p-4 space-y-1.5">
          <div className="flex items-center justify-between gap-2">
            <p className="text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
              {t("logs.kpi.errorRate")}
            </p>
            <AlertTriangle
              className={`h-3.5 w-3.5 shrink-0 ${
                totalErrors > 0
                  ? "text-[var(--studio-danger-ink)]"
                  : "text-[var(--studio-success-ink)]"
              }`}
            />
          </div>
          <p
            className={`text-2xl font-semibold tracking-tight tabular-nums ${
              totalErrors > 0
                ? "text-[var(--studio-danger-ink)]"
                : "text-[var(--studio-ink)]"
            }`}
          >
            {formatPercent(errorRate)}
          </p>
          <p className="text-[11px] text-[var(--studio-muted)] font-mono tabular-nums">
            {`${totalErrors.toLocaleString()} ${t("logs.kpi.errorsCount")}`}
          </p>
        </article>

        <article className="p-4 space-y-1.5">
          <div className="flex items-center justify-between gap-2">
            <p className="text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
              {t("logs.kpi.avgLatency")}
            </p>
            <Gauge className="h-3.5 w-3.5 text-[var(--studio-secondary)] shrink-0" />
          </div>
          <div className="flex items-baseline gap-2 flex-wrap">
            <p className="text-2xl font-semibold tracking-tight text-[var(--studio-ink)] tabular-nums">
              {formatLatencyMs(avgLatencyMs)}
            </p>
            <span
              className={`px-1.5 py-0.5 rounded-[2px] border text-[10px] font-medium ${speedRating.badgeClass}`}
            >
              {t(speedRating.labelKey)}
            </span>
          </div>
          <p className="text-[11px] text-[var(--studio-muted)] font-mono tabular-nums">
            {`${slowCount} ${t("logs.kpi.slowEndpoints")}`}
          </p>
        </article>

        <article className="p-4 space-y-1.5 col-span-2 md:col-span-1">
          <div className="flex items-center justify-between gap-2">
            <p className="text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
              {t("logs.kpi.featureActions")}
            </p>
            <Layers className="h-3.5 w-3.5 text-[var(--studio-primary)] shrink-0" />
          </div>
          <p className="text-2xl font-semibold tracking-tight text-[var(--studio-ink)] tabular-nums">
            {`${highUsageFeatures} / ${pruneCandidateFeatures}`}
          </p>
          <p className="text-[11px] text-[var(--studio-muted)]">
            {t("logs.kpi.featureActionsSub")}
          </p>
        </article>
      </div>

      {state.staleServerNotice && (
        <div
          role="status"
          className="flex flex-wrap items-center justify-between gap-3 px-4 py-2.5 rounded-[3px] bg-[var(--studio-warning-bg)] border border-[var(--studio-warning-border)] text-xs text-[var(--studio-warning-ink)]"
        >
          <span className="flex items-center gap-2 font-medium khmer-safe">
            <AlertTriangle className="h-4 w-4 shrink-0" />
            {t("logs.msg.staleServerRestart")}
          </span>
          <div className="flex items-center gap-2">
            <button
              type="button"
              disabled={restartingApp}
              onClick={() => void handleRestartNow()}
              className="inline-flex items-center gap-1 px-2.5 py-1 rounded-[2px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white font-medium disabled:opacity-50 transition-colors khmer-safe"
            >
              <RotateCw
                className={`h-3 w-3 ${restartingApp ? "animate-spin" : ""}`}
              />
              {restartingApp ? t("settings.restarting") : t("settings.restartNow")}
            </button>
            <button
              type="button"
              onClick={() => void state.refreshCurrent()}
              className="inline-flex items-center gap-1 px-2.5 py-1 rounded-[2px] bg-white border border-[var(--studio-warning-border)] text-[var(--studio-warning-ink)] hover:bg-[#FEF3C7] font-medium transition-colors"
            >
              <RefreshCw className="h-3 w-3" />
              {t("common.refresh")}
            </button>
          </div>
        </div>
      )}

      {state.notice && (
        <div
          role="status"
          className="flex items-center justify-between gap-3 px-4 py-2.5 rounded-[3px] bg-[var(--studio-success-bg)] border border-[var(--studio-success-border)] text-xs text-[var(--studio-success-ink)]"
        >
          <span className="flex items-center gap-2 font-medium khmer-safe">
            <CheckCircle2 className="h-4 w-4 shrink-0" />
            {state.notice}
          </span>
          <button
            type="button"
            onClick={state.clearMessages}
            aria-label={t("logs.common.dismiss")}
            className="p-0.5 rounded-[2px] hover:bg-white/60"
          >
            <X className="h-3.5 w-3.5" />
          </button>
        </div>
      )}

      {state.errorMsg && (
        <div
          role="alert"
          className="flex flex-wrap items-center justify-between gap-3 px-4 py-3 rounded-[3px] bg-[var(--studio-danger-bg)] border border-[var(--studio-danger-border)] text-xs text-[var(--studio-danger-ink)]"
        >
          <span className="flex items-center gap-2 font-medium">
            <AlertTriangle className="h-4 w-4 shrink-0" />
            {state.errorMsg}
          </span>
          <div className="flex items-center gap-2">
            <button
              type="button"
              onClick={() => void state.refreshCurrent()}
              className="inline-flex items-center gap-1 px-2.5 py-1 rounded-[2px] bg-white border border-[var(--studio-danger-border)] text-[var(--studio-danger-ink)] hover:bg-[#FEE2E2] font-medium transition-colors"
            >
              <RotateCcw className="h-3 w-3" />
              {t("logs.common.retry")}
            </button>
            <button
              type="button"
              onClick={state.clearMessages}
              aria-label={t("logs.common.dismiss")}
              className="p-1 rounded-[2px] hover:bg-white/60"
            >
              <X className="h-3.5 w-3.5" />
            </button>
          </div>
        </div>
      )}

      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between border-b border-[var(--studio-border)] pb-3">
        <div
          role="tablist"
          aria-label={t("logs.tabs.ariaLabel")}
          className="inline-flex flex-wrap items-center gap-1 p-0.5 rounded-[3px] bg-[var(--studio-surface)] border border-[var(--studio-border)]"
        >
          {TABS.map((tabItem, idx) => {
            const selected = state.activeTab === tabItem.id;
            const count = getTabCount(tabItem.id);
            return (
              <button
                key={tabItem.id}
                ref={(el) => {
                  tabRefs.current[idx] = el;
                }}
                id={`tab-${tabItem.id}`}
                role="tab"
                type="button"
                aria-selected={selected}
                aria-controls={`panel-${tabItem.id}`}
                tabIndex={selected ? 0 : -1}
                onClick={() => state.setActiveTab(tabItem.id)}
                onKeyDown={(event) => handleTabKeyDown(event, idx)}
                className={
                  selected
                    ? "h-8 inline-flex items-center gap-1.5 px-3 rounded-[2px] text-xs font-medium bg-[var(--studio-primary)] text-white transition-colors"
                    : "h-8 inline-flex items-center gap-1.5 px-3 rounded-[2px] text-xs font-medium text-[var(--studio-secondary)] hover:bg-[var(--studio-surface-subtle)] hover:text-[var(--studio-ink)] transition-colors"
                }
              >
                {renderTabIcon(tabItem.id)}
                <span>{t(tabItem.labelKey)}</span>
                {count !== undefined && (
                  <span
                    className={
                      selected
                        ? "px-1.5 py-0.2 rounded-[2px] bg-white/20 text-white text-[10px] font-mono tabular-nums"
                        : "px-1.5 py-0.2 rounded-[2px] bg-[var(--studio-surface-subtle)] text-[var(--studio-muted)] text-[10px] font-mono tabular-nums"
                    }
                  >
                    {count}
                  </span>
                )}
              </button>
            );
          })}
        </div>

        {intel?.generatedAt && (
          <div className="inline-flex items-center gap-1.5 text-[11px] font-mono text-[var(--studio-muted)] tabular-nums">
            <Clock className="h-3.5 w-3.5 shrink-0" />
            <span>
              {`${t("logs.common.updatedAt")} ${formatDateTime(intel.generatedAt)}`}
            </span>
          </div>
        )}
      </div>

      {state.activeTab === "usage" && (
        <section
          id="panel-usage"
          role="tabpanel"
          aria-labelledby="tab-usage"
          className="space-y-5"
        >
          <section className="studio-card overflow-hidden">
            <div className="px-4 py-3 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
              <div className="flex items-center gap-2">
                <Sparkles className="h-4 w-4 text-[var(--studio-primary)] shrink-0" />
                <div>
                  <h2 className="text-xs font-semibold uppercase tracking-wider text-[var(--studio-ink)]">
                    {t("logs.insights.title")}
                  </h2>
                  <p className="text-[11px] text-[var(--studio-muted)]">
                    {t("logs.insights.subtitle")}
                  </p>
                </div>
              </div>

              <button
                type="button"
                onClick={() => state.setActiveTab("report")}
                className="h-7 inline-flex items-center gap-1 px-2.5 rounded-[3px] border border-[var(--studio-border)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[11px] font-medium text-[var(--studio-primary)] transition-colors self-start sm:self-auto"
              >
                {t("logs.insights.openAiReport")}
                <ArrowRight className="h-3 w-3" />
              </button>
            </div>

            {insights.length === 0 ? (
              <div className="p-6 text-center text-xs text-[var(--studio-muted)]">
                {t("logs.insights.empty")}
              </div>
            ) : (
              <div className="p-4 grid grid-cols-1 md:grid-cols-2 gap-3">
                {insights.map((insight) => {
                  const severityTone = getSeverityTone(insight.severity);
                  return (
                    <article
                      key={insight.id}
                      className={`p-3.5 rounded-[3px] border border-[var(--studio-border)] bg-white space-y-2 ${severityTone.accentBorderClass}`}
                    >
                      <div className="flex items-center gap-1.5 flex-wrap">
                        <span
                          className={`px-1.5 py-0.5 rounded-[2px] border text-[10px] font-semibold uppercase ${severityTone.badgeClass}`}
                        >
                          {t(severityTone.labelKey)}
                        </span>
                        <span className="px-1.5 py-0.5 rounded-[2px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] text-[10px] font-medium text-[var(--studio-secondary)]">
                          {t(getAreaLabelKey(insight.area))}
                        </span>
                      </div>

                      <h3 className="text-xs font-semibold text-[var(--studio-ink)] leading-snug khmer-safe">
                        {insight.title}
                      </h3>
                      <p className="text-xs text-[var(--studio-secondary)] leading-relaxed khmer-safe">
                        {insight.detail}
                      </p>
                      {insight.action && (
                        <p className="text-[11px] font-medium text-[var(--studio-primary)] pt-1 border-t border-[var(--studio-border)] khmer-safe">
                          {`${t("logs.insights.nextAction")}: ${insight.action}`}
                        </p>
                      )}
                    </article>
                  );
                })}
              </div>
            )}
          </section>

          <TelemetryFlowDiagram
            overview={overview}
            reliabilityScore={reliabilityScore}
            status={healthStatus}
          />

          <LogsChartsGrid
            dailyActivity={intel?.dailyActivity ?? []}
            features={features}
            actorBreakdown={intel?.actorBreakdown ?? []}
            statusBreakdown={intel?.statusBreakdown ?? []}
          />

          <DiagnosticsHotspotsPanel
            topFailingActions={intel?.topFailingActions ?? []}
            slowestActions={intel?.slowestActions ?? []}
            recentPublishErrors={intel?.recentPublishErrors ?? []}
          />

          <section className="studio-card overflow-hidden">
            <div className="px-4 py-3 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex items-center justify-between gap-2">
              <div>
                <h2 className="text-xs font-semibold uppercase tracking-wider text-[var(--studio-ink)]">
                  {t("logs.matrix.title")}
                </h2>
                <p className="text-[11px] text-[var(--studio-muted)]">
                  {t("logs.matrix.subtitle")}
                </p>
              </div>
              <span className="text-xs font-mono text-[var(--studio-muted)] tabular-nums">
                {`${features.length} ${t("logs.matrix.modulesUnit")}`}
              </span>
            </div>

            <div className="overflow-x-auto">
              <table className="w-full min-w-[880px] text-left text-[13px]">
                <thead className="bg-[var(--studio-surface-subtle)] border-b border-[var(--studio-border)] text-[11px] uppercase tracking-wider font-medium text-[var(--studio-muted)]">
                  <tr>
                    <th scope="col" className="px-4 py-2.5">
                      {t("logs.matrix.colFeature")}
                    </th>
                    <th scope="col" className="px-3 py-2.5 text-right">
                      {t("logs.matrix.colTotal")}
                    </th>
                    <th scope="col" className="px-3 py-2.5 text-right">
                      {t("logs.matrix.colPages")}
                    </th>
                    <th scope="col" className="px-3 py-2.5 text-right">
                      {t("logs.matrix.colApis")}
                    </th>
                    <th scope="col" className="px-3 py-2.5 text-right">
                      {t("logs.matrix.colUserAi")}
                    </th>
                    <th scope="col" className="px-3 py-2.5 text-right">
                      {t("logs.matrix.colLatency")}
                    </th>
                    <th scope="col" className="px-3 py-2.5 text-right">
                      {t("logs.matrix.colErrors")}
                    </th>
                    <th scope="col" className="px-3 py-2.5">
                      {t("logs.matrix.colDecision")}
                    </th>
                    <th scope="col" className="px-4 py-2.5">
                      {t("logs.matrix.colRationale")}
                    </th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-[var(--studio-border)]">
                  {renderFeatureMatrixBody()}
                </tbody>
              </table>
            </div>
          </section>
        </section>
      )}

      {state.activeTab === "activity" && (
        <section
          id="panel-activity"
          role="tabpanel"
          aria-labelledby="tab-activity"
          className="space-y-4"
        >
          <div className="studio-card p-3.5 grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-5 gap-3">
            <div className="sm:col-span-2">
              <label
                htmlFor="act-search"
                className="block text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)] mb-1"
              >
                {t("logs.activity.searchLabel")}
              </label>
              <div className="relative">
                <Search className="h-3.5 w-3.5 text-[var(--studio-muted)] absolute left-2.5 top-1/2 -translate-y-1/2 pointer-events-none" />
                <input
                  id="act-search"
                  type="search"
                  value={state.actQuery}
                  onChange={(event) => state.setActQuery(event.target.value)}
                  placeholder={t("logs.activity.searchPlaceholder")}
                  className="w-full h-8 pl-8 pr-3 rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-xs text-[var(--studio-ink)] placeholder:text-[var(--studio-muted)]"
                />
              </div>
            </div>

            <div>
              <label
                htmlFor="act-feature"
                className="block text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)] mb-1"
              >
                {t("logs.activity.featureLabel")}
              </label>
              <select
                id="act-feature"
                value={state.actFeature}
                onChange={(event) => state.setActFeature(event.target.value)}
                className="w-full h-8 px-2.5 rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-xs text-[var(--studio-ink)]"
              >
                <option value="all">{t("logs.activity.allFeatures")}</option>
                <option value="overview">{t("nav.overview")}</option>
                <option value="video">{t("nav.video")}</option>
                <option value="publish">{t("nav.publish")}</option>
                <option value="calendar">{t("nav.calendar")}</option>
                <option value="automation">{t("nav.automation")}</option>
                <option value="research">{t("nav.research")}</option>
                <option value="accounts">{t("nav.accounts")}</option>
                <option value="projects">{t("nav.projects")}</option>
                <option value="voice">{t("nav.voice")}</option>
                <option value="analytics">{t("nav.analytics")}</option>
                <option value="memory">{t("nav.memory")}</option>
                <option value="logs">{t("nav.logs")}</option>
              </select>
            </div>

            <div>
              <label
                htmlFor="act-actor"
                className="block text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)] mb-1"
              >
                {t("logs.activity.actorLabel")}
              </label>
              <select
                id="act-actor"
                value={state.actActor}
                onChange={(event) => state.setActActor(event.target.value)}
                className="w-full h-8 px-2.5 rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-xs text-[var(--studio-ink)]"
              >
                <option value="all">{t("logs.activity.allActors")}</option>
                <option value="user">{t("logs.activity.actorUser")}</option>
                <option value="ai_agent">{t("logs.activity.actorAgent")}</option>
              </select>
            </div>

            <div>
              <label
                htmlFor="act-type"
                className="block text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)] mb-1"
              >
                {t("logs.activity.eventTypeLabel")}
              </label>
              <select
                id="act-type"
                value={state.actEventType}
                onChange={(event) => state.setActEventType(event.target.value)}
                className="w-full h-8 px-2.5 rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-xs text-[var(--studio-ink)]"
              >
                <option value="all">{t("logs.activity.allTypes")}</option>
                <option value="page_view">{t("logs.activity.typePageView")}</option>
                <option value="api_call">{t("logs.activity.typeApiCall")}</option>
                <option value="ui_action">{t("logs.activity.typeUiAction")}</option>
              </select>
            </div>
          </div>

          {state.hasActiveActivityFilters && (
            <div className="flex items-center justify-end">
              <button
                type="button"
                onClick={state.resetActivityFilters}
                className="h-7 px-2.5 rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-xs font-medium text-[var(--studio-ink)]"
              >
                {t("logs.common.clearFilters")}
              </button>
            </div>
          )}

          <div className="studio-card overflow-hidden">
            <div className="overflow-x-auto">
              <table className="w-full min-w-[720px] text-left text-[13px]">
                <thead className="bg-[var(--studio-surface-subtle)] border-b border-[var(--studio-border)] text-[11px] uppercase tracking-wider font-medium text-[var(--studio-muted)]">
                  <tr>
                    <th scope="col" className="px-4 py-2.5">
                      {t("logs.activity.colTimestamp")}
                    </th>
                    <th scope="col" className="px-4 py-2.5">
                      {t("logs.activity.colActor")}
                    </th>
                    <th scope="col" className="px-4 py-2.5">
                      {t("logs.activity.colFeature")}
                    </th>
                    <th scope="col" className="px-4 py-2.5">
                      {t("logs.activity.colType")}
                    </th>
                    <th scope="col" className="px-4 py-2.5">
                      {t("logs.activity.colAction")}
                    </th>
                    <th scope="col" className="px-4 py-2.5 text-right">
                      {t("logs.activity.colStatusLatency")}
                    </th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-[var(--studio-border)]">
                  {renderActivityTableBody()}
                </tbody>
              </table>
            </div>
          </div>
        </section>
      )}

      {state.activeTab === "publish" && (
        <section
          id="panel-publish"
          role="tabpanel"
          aria-labelledby="tab-publish"
          className="space-y-4"
        >
          <div className="studio-card p-3.5 grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-5 gap-3">
            <div className="sm:col-span-2">
              <label
                htmlFor="pub-search"
                className="block text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)] mb-1"
              >
                {t("logs.publish.searchLabel")}
              </label>
              <div className="relative">
                <Search className="h-3.5 w-3.5 text-[var(--studio-muted)] absolute left-2.5 top-1/2 -translate-y-1/2 pointer-events-none" />
                <input
                  id="pub-search"
                  type="search"
                  value={state.pubQuery}
                  onChange={(event) => state.setPubQuery(event.target.value)}
                  placeholder={t("logs.publish.searchPlaceholder")}
                  className="w-full h-8 pl-8 pr-3 rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-xs text-[var(--studio-ink)] placeholder:text-[var(--studio-muted)]"
                />
              </div>
            </div>

            <div>
              <label
                htmlFor="pub-platform"
                className="block text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)] mb-1"
              >
                {t("logs.publish.platformLabel")}
              </label>
              <select
                id="pub-platform"
                value={state.pubPlatform}
                onChange={(event) => state.setPubPlatform(event.target.value)}
                className="w-full h-8 px-2.5 rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-xs text-[var(--studio-ink)]"
              >
                <option value="all">{t("logs.publish.allPlatforms")}</option>
                <option value="facebook">Facebook</option>
                <option value="youtube">YouTube</option>
                <option value="telegram">Telegram</option>
                <option value="instagram">Instagram</option>
                <option value="tiktok">TikTok</option>
                <option value="multi">{t("logs.publish.platformMulti")}</option>
                <option value="system">{t("logs.publish.platformSystem")}</option>
              </select>
            </div>

            <div>
              <label
                htmlFor="pub-action"
                className="block text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)] mb-1"
              >
                {t("logs.publish.actionLabel")}
              </label>
              <select
                id="pub-action"
                value={state.pubAction}
                onChange={(event) => state.setPubAction(event.target.value)}
                className="w-full h-8 px-2.5 rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-xs text-[var(--studio-ink)]"
              >
                <option value="all">{t("logs.publish.allActions")}</option>
                <option value="publish">{t("logs.publish.actionPublish")}</option>
                <option value="schedule">{t("logs.publish.actionSchedule")}</option>
                <option value="edit">{t("logs.publish.actionEdit")}</option>
                <option value="delete">{t("logs.publish.actionDelete")}</option>
                <option value="sync">{t("logs.publish.actionSync")}</option>
                <option value="account">{t("logs.publish.actionAccount")}</option>
                <option value="status_refresh">
                  {t("logs.publish.actionStatusRefresh")}
                </option>
              </select>
            </div>

            <div>
              <label
                htmlFor="pub-status"
                className="block text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)] mb-1"
              >
                {t("logs.publish.statusLabel")}
              </label>
              <select
                id="pub-status"
                value={state.pubStatus}
                onChange={(event) => state.setPubStatus(event.target.value)}
                className="w-full h-8 px-2.5 rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-xs text-[var(--studio-ink)]"
              >
                <option value="all">{t("logs.publish.allStatuses")}</option>
                <option value="ok">{t("logs.publish.statusSuccess")}</option>
                <option value="error">{t("logs.publish.statusErrorsOnly")}</option>
              </select>
            </div>
          </div>

          {state.hasActivePublishFilters && (
            <div className="flex items-center justify-end">
              <button
                type="button"
                onClick={state.resetPublishFilters}
                className="h-7 px-2.5 rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-xs font-medium text-[var(--studio-ink)]"
              >
                {t("logs.common.clearFilters")}
              </button>
            </div>
          )}

          <div className="studio-card overflow-hidden">
            <div className="overflow-x-auto">
              <table className="w-full min-w-[780px] text-left text-[13px]">
                <thead className="bg-[var(--studio-surface-subtle)] border-b border-[var(--studio-border)] text-[11px] uppercase tracking-wider font-medium text-[var(--studio-muted)]">
                  <tr>
                    <th scope="col" className="px-4 py-2.5">
                      {t("logs.publish.colTimestamp")}
                    </th>
                    <th scope="col" className="px-4 py-2.5">
                      {t("logs.publish.colStatus")}
                    </th>
                    <th scope="col" className="px-4 py-2.5">
                      {t("logs.publish.colPlatform")}
                    </th>
                    <th scope="col" className="px-4 py-2.5">
                      {t("logs.publish.colAction")}
                    </th>
                    <th scope="col" className="px-4 py-2.5">
                      {t("logs.publish.colTarget")}
                    </th>
                    <th scope="col" className="px-4 py-2.5">
                      {t("logs.publish.colDetails")}
                    </th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-[var(--studio-border)]">
                  {renderPublishTableBody()}
                </tbody>
              </table>
            </div>
          </div>
        </section>
      )}

      {state.activeTab === "report" && (
        <section
          id="panel-report"
          role="tabpanel"
          aria-labelledby="tab-report"
        >
          <LogsReportPanel
            report={state.report}
            scope={state.reportScope}
            onScopeChange={state.setReportScope}
            loading={state.loadingReport}
            saving={state.savingReport}
            defaultReportPath={
              intel?.reportFilePath ?? "studio/analytics/latest-logs-report.md"
            }
            defaultReportApiPath={intel?.reportApiPath ?? "/api/activity/report"}
            onRefresh={() => state.loadReport()}
            onSaveToFile={state.handleSaveReport}
          />
        </section>
      )}

      {state.confirmResetOpen && (
        <div
          role="dialog"
          aria-modal="true"
          aria-labelledby="reset-dialog-title"
          aria-describedby="reset-dialog-desc"
          className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4"
        >
          <div className="w-full max-w-md studio-card overflow-hidden">
            <div className="px-4 py-3 border-b border-[var(--studio-border)] flex items-center justify-between">
              <h2
                id="reset-dialog-title"
                className="text-sm font-semibold text-[var(--studio-ink)] khmer-safe"
              >
                {t("logs.reset.title")}
              </h2>
              <button
                type="button"
                onClick={() => state.setConfirmResetOpen(false)}
                aria-label={t("logs.reset.closeLabel")}
                className="p-1 rounded-[2px] text-[var(--studio-muted)] hover:bg-[var(--studio-surface-subtle)] hover:text-[var(--studio-ink)]"
              >
                <X className="h-4 w-4" />
              </button>
            </div>
            <p
              id="reset-dialog-desc"
              className="p-4 text-[13px] text-[var(--studio-secondary)] khmer-safe"
            >
              {t("logs.reset.descPrefix")}{" "}
              <code className="font-mono text-xs">{state.dbPath}</code>.{" "}
              {t("logs.reset.descSuffix")}
            </p>
            <div className="px-4 py-3 border-t border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex items-center justify-end gap-2">
              <button
                ref={cancelResetBtnRef}
                type="button"
                onClick={() => state.setConfirmResetOpen(false)}
                disabled={state.resetting}
                className="h-8 px-3 rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-xs font-medium text-[var(--studio-ink)] disabled:opacity-50"
              >
                {t("logs.reset.cancel")}
              </button>
              <button
                type="button"
                onClick={() => void state.handleConfirmReset()}
                disabled={state.resetting}
                className="h-8 px-3.5 rounded-[3px] bg-[var(--studio-danger-ink)] hover:bg-[#7F1D1D] text-white text-xs font-medium disabled:opacity-50"
              >
                {state.resetting
                  ? t("logs.reset.resetting")
                  : t("logs.reset.confirm")}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
