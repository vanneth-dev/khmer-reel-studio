import React from "react";
import {
  Activity,
  AlertTriangle,
  ArrowRight,
  BarChart3,
  Bot,
  CheckCircle2,
  CircleDashed,
  Copy,
  Cpu,
  Eye,
  FileText,
  Gauge,
  LayoutDashboard,
  Layers,
  Loader2,
  RefreshCw,
  ShieldCheck,
  Sparkles,
  X,
  XCircle,
} from "lucide-react";
import { useI18n } from "../../shared/i18n/I18nContext";
import {
  OverviewChartsGrid,
  SystemFeatureUsageChart,
} from "./components/AnalyticsChartsGrid";
import { ContentHooksSection } from "./components/ContentHooksSection";
import { SkillIntelligencePanel } from "./components/SkillIntelligencePanel";
import { SmartReportPanel } from "./components/SmartReportPanel";
import { SystemPipelineDiagram } from "./components/SystemPipelineDiagram";
import { useAnalyticsDashboard } from "./hooks/useAnalyticsDashboard";
import type {
  AnalyticsTabId,
  HealthStatus,
  InsightArea,
  TimeframeDays,
} from "./types/analytics";
import {
  formatCompactNumber,
  formatDateTime,
  formatLatencyMs,
  formatPercent,
  getHealthStatusFromScore,
  getRecommendationTone,
  getSeverityTone,
  getStatusTone,
} from "./utils/formatters";

const TIMEFRAME_OPTIONS: ReadonlyArray<TimeframeDays> = [7, 14, 30, 90];

function renderStatusIcon(status: HealthStatus): React.ReactNode {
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

function getAreaLabelKey(area: InsightArea): string {
  if (area === "skill") {
    return "analytics.health.skills";
  }
  if (area === "pipeline") {
    return "analytics.health.pipeline";
  }
  if (area === "content") {
    return "analytics.health.content";
  }
  return "analytics.health.system";
}

function getTabIcon(tabId: AnalyticsTabId): React.ReactNode {
  if (tabId === "overview") {
    return <LayoutDashboard className="h-3.5 w-3.5 shrink-0" />;
  }
  if (tabId === "system") {
    return <Layers className="h-3.5 w-3.5 shrink-0" />;
  }
  if (tabId === "skills") {
    return <Cpu className="h-3.5 w-3.5 shrink-0" />;
  }
  if (tabId === "content") {
    return <BarChart3 className="h-3.5 w-3.5 shrink-0" />;
  }
  return <FileText className="h-3.5 w-3.5 shrink-0" />;
}

export const AnalyticsPage: React.FC = () => {
  const { t } = useI18n();
  const state = useAnalyticsDashboard();

  const summary = state.intelligence?.summary;
  const overallScore = Math.round(state.intelligence?.overallHealthScore ?? 0);
  const overallStatus = getHealthStatusFromScore(overallScore);
  const overallTone = getStatusTone(overallStatus);

  const totalViews =
    summary?.totalViews ?? state.analyticsData?.totals.views ?? 0;
  const engagementRate = summary?.engagementRate ?? 0;
  const publishSuccessRate = summary?.publishSuccessRate ?? 0;
  const apiErrorRate = summary?.apiErrorRate ?? 0;
  const skillDepsReady = summary?.skillDepsReady ?? 0;
  const skillDepsTotal = summary?.skillDepsTotal ?? 0;
  const skillsCount = summary?.skillsCount ?? state.intelligence?.skills.length ?? 0;
  const totalEvents = summary?.totalActivityEvents ?? 0;
  const userEvents = summary?.userEvents ?? 0;
  const agentEvents = summary?.agentEvents ?? 0;
  const avgLatencyMs = summary?.avgLatencyMs ?? 0;
  const hooksTracked = summary?.hooksTracked ?? state.hookAudit?.totalVideos ?? 0;
  const memoryRulesEnabled = summary?.memoryRulesEnabled ?? 0;

  const featureUsage = state.intelligence?.featureUsage ?? [];
  const insights = state.intelligence?.insights ?? [];
  const automation = state.intelligence?.automation ?? null;
  const recentErrors = automation?.recentErrors ?? [];

  const tabs: ReadonlyArray<{
    id: AnalyticsTabId;
    label: string;
    count?: number;
  }> = [
    {
      id: "overview",
      label: t("analytics.tabs.overview"),
      count: insights.length > 0 ? insights.length : undefined,
    },
    {
      id: "system",
      label: t("analytics.tabs.system"),
      count: featureUsage.length > 0 ? featureUsage.length : undefined,
    },
    {
      id: "skills",
      label: t("analytics.tabs.skills"),
      count: skillsCount > 0 ? skillsCount : undefined,
    },
    {
      id: "content",
      label: t("analytics.tabs.content"),
      count: hooksTracked > 0 ? hooksTracked : undefined,
    },
    {
      id: "report",
      label: t("analytics.tabs.report"),
    },
  ];

  const renderTabContent = (): React.ReactNode => {
    if (state.activeTab === "overview") {
      return (
        <div className="space-y-5">
          <SystemPipelineDiagram
            nodes={state.intelligence?.pipelineNodes ?? []}
            hooksTracked={hooksTracked}
            memoryRulesEnabled={memoryRulesEnabled}
          />

          <section className="studio-card overflow-hidden">
            <div className="px-4 py-3 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
              <div className="flex items-center gap-2">
                <Sparkles className="h-4 w-4 text-[var(--studio-primary)] shrink-0" />
                <div>
                  <h2 className="text-xs font-semibold uppercase tracking-wider text-[var(--studio-ink)]">
                    {t("analytics.insights.title")}
                  </h2>
                  <p className="text-[11px] text-[var(--studio-muted)]">
                    {t("analytics.insights.subtitle")}
                  </p>
                </div>
              </div>

              <button
                type="button"
                onClick={() => state.setActiveTab("report")}
                className="h-7 inline-flex items-center gap-1 px-2.5 rounded-[3px] border border-[var(--studio-border)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[11px] font-medium text-[var(--studio-primary)] transition-colors self-start sm:self-auto"
              >
                {t("analytics.insights.openAiReport")}
                <ArrowRight className="h-3 w-3" />
              </button>
            </div>

            {insights.length === 0 ? (
              <div className="p-6 text-center text-xs text-[var(--studio-muted)]">
                {t("analytics.insights.empty")}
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
                      <div className="flex items-center justify-between gap-2 flex-wrap">
                        <div className="flex items-center gap-1.5">
                          <span
                            className={`px-1.5 py-0.5 rounded-[2px] border text-[10px] font-semibold uppercase ${severityTone.badgeClass}`}
                          >
                            {t(severityTone.labelKey)}
                          </span>
                          <span className="px-1.5 py-0.5 rounded-[2px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] text-[10px] font-medium text-[var(--studio-secondary)]">
                            {t(getAreaLabelKey(insight.area))}
                          </span>
                        </div>
                      </div>

                      <h3 className="text-xs font-semibold text-[var(--studio-ink)] leading-snug khmer-safe">
                        {insight.title}
                      </h3>
                      <p className="text-xs text-[var(--studio-secondary)] leading-relaxed khmer-safe">
                        {insight.detail}
                      </p>
                      {insight.action && (
                        <p className="text-[11px] font-medium text-[var(--studio-primary)] pt-1 border-t border-[var(--studio-border)] khmer-safe">
                          {`${t("analytics.insights.nextAction")}: ${insight.action}`}
                        </p>
                      )}
                    </article>
                  );
                })}
              </div>
            )}
          </section>

          <OverviewChartsGrid
            dailyActivity={state.intelligence?.dailyActivity ?? []}
            healthScores={
              state.intelligence?.healthScores ?? {
                system: 0,
                skills: 0,
                pipeline: 0,
                content: 0,
              }
            }
          />
        </div>
      );
    }

    if (state.activeTab === "system") {
      return (
        <div className="space-y-5">
          <SystemFeatureUsageChart features={featureUsage} />

          <section className="studio-card overflow-hidden">
            <div className="px-4 py-3 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex items-center justify-between gap-2">
              <div>
                <h2 className="text-xs font-semibold uppercase tracking-wider text-[var(--studio-ink)]">
                  {t("analytics.system.matrixTitle")}
                </h2>
                <p className="text-[11px] text-[var(--studio-muted)]">
                  {t("analytics.system.matrixSubtitle")}
                </p>
              </div>
              <span className="text-xs font-mono text-[var(--studio-muted)] tabular-nums">
                {`${featureUsage.length} ${t("analytics.system.featuresUnit")}`}
              </span>
            </div>

            <div className="overflow-x-auto">
              <table className="w-full min-w-[820px] text-left text-xs">
                <thead className="bg-[var(--studio-surface-subtle)] border-b border-[var(--studio-border)] text-[10px] uppercase tracking-wider font-medium text-[var(--studio-muted)]">
                  <tr>
                    <th scope="col" className="px-4 py-2.5">
                      {t("analytics.system.colFeature")}
                    </th>
                    <th scope="col" className="px-3 py-2.5 text-right">
                      {t("analytics.system.colEvents")}
                    </th>
                    <th scope="col" className="px-3 py-2.5 text-right">
                      {t("analytics.system.colUserAgent")}
                    </th>
                    <th scope="col" className="px-3 py-2.5 text-right">
                      {t("analytics.charts.errors")}
                    </th>
                    <th scope="col" className="px-3 py-2.5 text-right">
                      {t("analytics.system.avgLatency")}
                    </th>
                    <th scope="col" className="px-4 py-2.5">
                      {t("analytics.system.colRecommendation")}
                    </th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-[var(--studio-border)]">
                  {featureUsage.length === 0 ? (
                    <tr>
                      <td colSpan={6} className="px-4 py-10 text-center text-[var(--studio-muted)]">
                        {t("analytics.system.noFeatures")}
                      </td>
                    </tr>
                  ) : (
                    featureUsage.map((item) => {
                      const recTone = getRecommendationTone(item.recommendation);
                      return (
                        <tr
                          key={item.feature}
                          className="hover:bg-[var(--studio-surface-subtle)] transition-colors"
                        >
                          <td className="px-4 py-2.5">
                            <p className="font-semibold text-[var(--studio-ink)]">
                              {item.label}
                            </p>
                            <p className="text-[10px] font-mono text-[var(--studio-muted)]">
                              {item.route}
                            </p>
                          </td>
                          <td className="px-3 py-2.5 text-right font-mono font-semibold text-[var(--studio-ink)] tabular-nums">
                            {item.totalEvents.toLocaleString()}
                          </td>
                          <td className="px-3 py-2.5 text-right font-mono text-[var(--studio-secondary)] tabular-nums">
                            {`${item.userEvents} / ${item.agentEvents}`}
                          </td>
                          <td
                            className={
                              item.errorCount > 0
                                ? "px-3 py-2.5 text-right font-mono font-semibold text-[var(--studio-danger-ink)] tabular-nums"
                                : "px-3 py-2.5 text-right font-mono text-[var(--studio-muted)] tabular-nums"
                            }
                          >
                            {item.errorCount}
                          </td>
                          <td className="px-3 py-2.5 text-right font-mono text-[var(--studio-secondary)] tabular-nums">
                            {formatLatencyMs(item.avgLatencyMs)}
                          </td>
                          <td className="px-4 py-2.5">
                            <div className="flex flex-col gap-1">
                              <span
                                className={`inline-flex items-center self-start px-2 py-0.5 rounded-[2px] border text-[10px] font-semibold ${recTone.badgeClass}`}
                              >
                                {t(recTone.labelKey)}
                              </span>
                              {item.reason && (
                                <span className="text-[11px] text-[var(--studio-muted)] leading-snug">
                                  {item.reason}
                                </span>
                              )}
                            </div>
                          </td>
                        </tr>
                      );
                    })
                  )}
                </tbody>
              </table>
            </div>
          </section>

          <section className="studio-card overflow-hidden">
            <div className="px-4 py-3 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
              <div className="flex items-center gap-2">
                <Bot className="h-4 w-4 text-[var(--studio-primary)] shrink-0" />
                <div>
                  <h2 className="text-xs font-semibold uppercase tracking-wider text-[var(--studio-ink)]">
                    {t("analytics.system.automationTitle")}
                  </h2>
                  <p className="text-[11px] text-[var(--studio-muted)]">
                    {t("analytics.system.automationSubtitle")}
                  </p>
                </div>
              </div>

              {automation && (
                <div className="flex flex-wrap items-center gap-2 text-[11px]">
                  <span
                    className={
                      automation.enabled
                        ? "px-2 py-0.5 rounded-[2px] border bg-[var(--studio-success-bg)] text-[var(--studio-success-ink)] border-[var(--studio-success-border)] font-medium"
                        : "px-2 py-0.5 rounded-[2px] border bg-[var(--studio-surface-subtle)] text-[var(--studio-secondary)] border-[var(--studio-border)] font-medium"
                    }
                  >
                    {automation.enabled
                      ? t("analytics.system.autopilotOn")
                      : t("analytics.system.autopilotOff")}
                  </span>
                  {automation.preset && (
                    <span className="px-2 py-0.5 rounded-[2px] border border-[var(--studio-border)] bg-white font-mono text-[var(--studio-secondary)]">
                      {automation.preset}
                    </span>
                  )}
                </div>
              )}
            </div>

            <div className="p-4 space-y-4">
              {automation && (
                <div className="grid grid-cols-3 gap-3">
                  <div className="p-3 rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]">
                    <p className="text-[10px] uppercase tracking-wider text-[var(--studio-muted)]">
                      {t("analytics.system.recentRuns")}
                    </p>
                    <p className="mt-1 text-lg font-semibold font-mono text-[var(--studio-ink)] tabular-nums">
                      {automation.recentRuns}
                    </p>
                  </div>
                  <div className="p-3 rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]">
                    <p className="text-[10px] uppercase tracking-wider text-[var(--studio-muted)]">
                      {t("analytics.system.okRuns")}
                    </p>
                    <p className="mt-1 text-lg font-semibold font-mono text-[var(--studio-success-ink)] tabular-nums">
                      {automation.okRuns}
                    </p>
                  </div>
                  <div className="p-3 rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]">
                    <p className="text-[10px] uppercase tracking-wider text-[var(--studio-muted)]">
                      {t("analytics.system.failedRuns")}
                    </p>
                    <p className="mt-1 text-lg font-semibold font-mono text-[var(--studio-danger-ink)] tabular-nums">
                      {automation.failedRuns}
                    </p>
                  </div>
                </div>
              )}

              <div className="rounded-[3px] border border-[var(--studio-border)] overflow-hidden">
                <div className="px-3 py-2 bg-[var(--studio-surface-subtle)] border-b border-[var(--studio-border)] text-[11px] font-semibold uppercase tracking-wider text-[var(--studio-secondary)]">
                  {t("analytics.system.recentErrorsTitle")}
                </div>
                {recentErrors.length === 0 ? (
                  <div className="px-4 py-6 text-center text-xs text-[var(--studio-success-ink)] flex items-center justify-center gap-1.5">
                    <CheckCircle2 className="h-4 w-4 shrink-0" />
                    <span>{t("analytics.system.noRecentErrors")}</span>
                  </div>
                ) : (
                  <ul className="divide-y divide-[var(--studio-border)] text-xs">
                    {recentErrors.map((errItem, idx) => (
                      <li
                        key={`${errItem.source}-${idx}`}
                        className="px-4 py-2.5 flex flex-col gap-1 sm:flex-row sm:items-start sm:justify-between"
                      >
                        <div className="min-w-0 space-y-0.5">
                          <div className="flex items-center gap-2 flex-wrap">
                            <span className="px-1.5 py-0.5 rounded-[2px] border bg-[var(--studio-danger-bg)] text-[var(--studio-danger-ink)] border-[var(--studio-danger-border)] text-[10px] font-mono font-semibold">
                              {errItem.source}
                            </span>
                            <span className="font-mono text-[11px] font-medium text-[var(--studio-ink)]">
                              {errItem.target}
                            </span>
                          </div>
                          <p className="text-xs text-[var(--studio-secondary)] break-words">
                            {errItem.message}
                          </p>
                        </div>
                        <span className="text-[11px] font-mono text-[var(--studio-muted)] shrink-0 tabular-nums">
                          {formatDateTime(errItem.at)}
                        </span>
                      </li>
                    ))}
                  </ul>
                )}
              </div>
            </div>
          </section>
        </div>
      );
    }

    if (state.activeTab === "skills") {
      return (
        <SkillIntelligencePanel
          skills={state.intelligence?.skills ?? []}
          dependencies={state.intelligence?.skillDependencies ?? []}
          memoryHealth={state.intelligence?.memoryHealth ?? null}
          depsReady={skillDepsReady}
          depsTotal={skillDepsTotal}
          requiredMissing={summary?.skillRequiredMissing ?? 0}
        />
      );
    }

    if (state.activeTab === "content") {
      return (
        <ContentHooksSection
          platform={state.platform}
          onPlatformChange={state.setPlatform}
          analyticsData={state.analyticsData}
          hookAudit={state.hookAudit}
          platformBreakdown={state.intelligence?.platformBreakdown ?? []}
          rulesDraft={state.rulesDraft}
          rulesDirty={state.rulesDirty}
          onRulesDraftChange={state.updateRulesDraft}
          loading={state.loading}
          syncingAudit={state.syncingAudit}
          savingRules={state.savingRules}
          onSyncHookAudit={state.handleSyncHookAudit}
          onAddManualHook={state.handleAddManualHook}
          onSaveRules={state.handleSaveRules}
        />
      );
    }

    return (
      <SmartReportPanel
        report={state.report}
        scope={state.reportScope}
        onScopeChange={state.setReportScope}
        loading={state.loadingReport}
        saving={state.savingReport}
        defaultReportPath={
          state.intelligence?.reportFilePath ?? "studio/analytics/latest-report.md"
        }
        defaultReportApiPath={
          state.intelligence?.reportApiPath ?? "/api/analytics/report"
        }
        onRefresh={() => state.loadReport(state.reportScope)}
        onSaveToFile={state.handleSaveReport}
      />
    );
  };

  return (
    <div className="space-y-5">
      <header className="flex flex-col gap-3 xl:flex-row xl:items-end xl:justify-between">
        <div className="flex items-start gap-3">
          <div className="h-9 w-9 rounded-[3px] bg-[var(--studio-indigo-soft)] border border-[var(--studio-indigo-border)] flex items-center justify-center shrink-0 mt-0.5">
            <BarChart3 className="h-4.5 w-4.5 text-[var(--studio-primary)]" />
          </div>
          <div>
            <h1 className="text-xl font-semibold tracking-tight text-[var(--studio-ink)]">
              {t("analytics.title")}
            </h1>
            <p className="text-[13px] text-[var(--studio-muted)] mt-0.5 flex items-center gap-1.5">
              <span className="h-2 w-2 rounded-full bg-[#059669] shrink-0" />
              {t("analytics.subtitle")}
            </p>
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <div
            role="group"
            aria-label={t("analytics.timeframeLabel")}
            className="inline-flex items-center p-0.5 rounded-[3px] bg-white border border-[var(--studio-border)]"
          >
            {TIMEFRAME_OPTIONS.map((option) => {
              const isSelected = state.days === option;
              return (
                <button
                  key={option}
                  type="button"
                  onClick={() => state.setDays(option)}
                  className={
                    isSelected
                      ? "h-7 px-2.5 rounded-[2px] text-xs font-mono font-semibold bg-[var(--studio-primary)] text-white transition-colors"
                      : "h-7 px-2.5 rounded-[2px] text-xs font-mono font-medium text-[var(--studio-secondary)] hover:bg-[var(--studio-surface-subtle)] transition-colors"
                  }
                >
                  {`${option}d`}
                </button>
              );
            })}
          </div>

          <button
            type="button"
            onClick={() => void state.handleCopyQuickPrompt()}
            disabled={state.copyingPrompt}
            className="h-8 inline-flex items-center gap-1.5 px-3 rounded-[3px] border border-[var(--studio-indigo-border)] bg-[var(--studio-indigo-soft)] hover:bg-[#E0E7FF] text-[var(--studio-indigo-ink)] text-xs font-medium disabled:opacity-50 transition-colors"
          >
            <Copy className="h-3.5 w-3.5" />
            {state.copyingPrompt
              ? t("analytics.actions.copyingPrompt")
              : t("analytics.actions.copyAiPrompt")}
          </button>

          <button
            type="button"
            onClick={() => void state.refreshAll()}
            disabled={state.loading}
            className="h-8 inline-flex items-center gap-1.5 px-3 rounded-[3px] border border-[var(--studio-border)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] text-xs font-medium disabled:opacity-50 transition-colors"
          >
            <RefreshCw className={`h-3.5 w-3.5 ${state.loading ? "animate-spin" : ""}`} />
            {t("common.refresh")}
          </button>

          <button
            type="button"
            onClick={() => void state.handleSyncApis()}
            disabled={state.syncing}
            className="h-8 inline-flex items-center gap-1.5 px-3.5 rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white text-xs font-medium disabled:opacity-50 transition-colors"
          >
            <RefreshCw className={`h-3.5 w-3.5 ${state.syncing ? "animate-spin" : ""}`} />
            {state.syncing
              ? t("analytics.actions.syncingApis")
              : t("analytics.actions.syncApis")}
          </button>
        </div>
      </header>

      {state.loading && (
        <div
          role="status"
          className="px-3.5 py-2 rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] text-xs text-[var(--studio-secondary)] flex items-center gap-2"
        >
          <Loader2 className="h-3.5 w-3.5 animate-spin text-[var(--studio-primary)] shrink-0" />
          <span>{t("analytics.common.loading")}</span>
        </div>
      )}

      {state.errorMsg && (
        <div
          role="alert"
          className="px-4 py-3 rounded-[3px] bg-[var(--studio-danger-bg)] border border-[var(--studio-danger-border)] text-xs text-[var(--studio-danger-ink)] flex items-center justify-between gap-2"
        >
          <div className="flex items-center gap-2 min-w-0">
            <XCircle className="h-4 w-4 shrink-0" />
            <span className="break-words">{state.errorMsg}</span>
          </div>
          <button
            type="button"
            onClick={state.clearMessages}
            aria-label={t("analytics.common.dismiss")}
            className="p-1 rounded-[2px] hover:bg-black/5 shrink-0"
          >
            <X className="h-3.5 w-3.5" />
          </button>
        </div>
      )}

      {state.notice && (
        <div
          role="status"
          className="px-4 py-3 rounded-[3px] bg-[var(--studio-success-bg)] border border-[var(--studio-success-border)] text-xs text-[var(--studio-success-ink)] flex items-center justify-between gap-2"
        >
          <div className="flex items-center gap-2 min-w-0">
            <CheckCircle2 className="h-4 w-4 shrink-0" />
            <span className="break-words">{state.notice}</span>
          </div>
          <button
            type="button"
            onClick={state.clearMessages}
            aria-label={t("analytics.common.dismiss")}
            className="p-1 rounded-[2px] hover:bg-black/5 shrink-0"
          >
            <X className="h-3.5 w-3.5" />
          </button>
        </div>
      )}

      <div className="studio-card grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-5 divide-y sm:divide-y-0 sm:divide-x divide-[var(--studio-border)] overflow-hidden">
        <article className="p-4">
          <div className="flex items-center justify-between gap-2">
            <p className="text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
              {t("analytics.kpi.health")}
            </p>
            <Gauge className="h-3.5 w-3.5 text-[var(--studio-primary)] shrink-0" />
          </div>
          <div className="mt-1.5 flex items-baseline gap-2">
            <p className="text-2xl font-semibold tracking-tight text-[var(--studio-ink)] tabular-nums">
              {overallScore}
            </p>
            <span className="text-xs text-[var(--studio-muted)] font-mono">/100</span>
          </div>
          <div className="mt-1.5">
            <span
              className={`inline-flex items-center gap-1 px-1.5 py-0.5 rounded-[2px] border text-[10px] font-medium ${overallTone.badgeClass}`}
            >
              {renderStatusIcon(overallStatus)}
              {t(overallTone.labelKey)}
            </span>
          </div>
        </article>

        <article className="p-4">
          <div className="flex items-center justify-between gap-2">
            <p className="text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
              {t("analytics.kpi.viewsEngagement")}
            </p>
            <Eye className="h-3.5 w-3.5 text-[var(--studio-primary)] shrink-0" />
          </div>
          <p className="mt-1.5 text-2xl font-semibold tracking-tight text-[var(--studio-primary)] tabular-nums">
            {formatCompactNumber(totalViews)}
          </p>
          <p className="mt-1 text-[11px] text-[var(--studio-muted)] tabular-nums">
            {`${t("analytics.content.engagement")}: ${formatPercent(engagementRate)}`}
          </p>
        </article>

        <article className="p-4">
          <div className="flex items-center justify-between gap-2">
            <p className="text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
              {t("analytics.kpi.reliability")}
            </p>
            <ShieldCheck className="h-3.5 w-3.5 text-[#047857] shrink-0" />
          </div>
          <p className="mt-1.5 text-2xl font-semibold tracking-tight text-[#047857] tabular-nums">
            {formatPercent(publishSuccessRate)}
          </p>
          <p className="mt-1 text-[11px] text-[var(--studio-muted)] tabular-nums">
            {`${t("analytics.kpi.apiErrors")}: ${formatPercent(apiErrorRate)}`}
          </p>
        </article>

        <article className="p-4">
          <div className="flex items-center justify-between gap-2">
            <p className="text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
              {t("analytics.kpi.skillReadiness")}
            </p>
            <Cpu className="h-3.5 w-3.5 text-[#0891B2] shrink-0" />
          </div>
          <p className="mt-1.5 text-2xl font-semibold tracking-tight text-[#0891B2] tabular-nums">
            {`${skillDepsReady}/${skillDepsTotal}`}
          </p>
          <p className="mt-1 text-[11px] text-[var(--studio-muted)] tabular-nums">
            {`${skillsCount} ${t("analytics.kpi.activeSkills")}`}
          </p>
        </article>

        <article className="p-4">
          <div className="flex items-center justify-between gap-2">
            <p className="text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
              {t("analytics.kpi.activityEvents")}
            </p>
            <Activity className="h-3.5 w-3.5 text-[var(--studio-secondary)] shrink-0" />
          </div>
          <p className="mt-1.5 text-2xl font-semibold tracking-tight text-[var(--studio-ink)] tabular-nums">
            {formatCompactNumber(totalEvents)}
          </p>
          <p className="mt-1 text-[11px] text-[var(--studio-muted)] tabular-nums">
            {`${t("analytics.kpi.userVsAgent")}: ${userEvents}/${agentEvents} · ${formatLatencyMs(avgLatencyMs)}`}
          </p>
        </article>
      </div>

      <nav
        role="tablist"
        aria-label={t("analytics.tabs.navLabel")}
        className="flex flex-wrap items-center gap-1 border-b border-[var(--studio-border)] pb-2"
      >
        {tabs.map((tab) => {
          const isSelected = state.activeTab === tab.id;
          return (
            <button
              key={tab.id}
              role="tab"
              type="button"
              aria-selected={isSelected}
              onClick={() => state.setActiveTab(tab.id)}
              className={
                isSelected
                  ? "h-8 inline-flex items-center gap-1.5 px-3 rounded-[3px] bg-[var(--studio-primary)] text-white text-xs font-medium transition-colors"
                  : "h-8 inline-flex items-center gap-1.5 px-3 rounded-[3px] bg-white border border-[var(--studio-border)] text-[var(--studio-secondary)] hover:bg-[var(--studio-surface-subtle)] text-xs font-medium transition-colors"
              }
            >
              {getTabIcon(tab.id)}
              <span>{tab.label}</span>
              {tab.count !== undefined && (
                <span
                  className={
                    isSelected
                      ? "ml-0.5 px-1.5 py-0.2 rounded-[2px] bg-white/20 text-[10px] font-mono tabular-nums"
                      : "ml-0.5 px-1.5 py-0.2 rounded-[2px] bg-[var(--studio-surface-subtle)] text-[var(--studio-muted)] text-[10px] font-mono tabular-nums"
                  }
                >
                  {tab.count}
                </span>
              )}
            </button>
          );
        })}
      </nav>

      {renderTabContent()}
    </div>
  );
};
