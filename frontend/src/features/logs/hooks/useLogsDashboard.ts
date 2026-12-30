import axios from "axios";
import { useCallback, useEffect, useState } from "react";
import { useI18n } from "../../../shared/i18n/I18nContext";
import { extractErrorMessage } from "../../../shared/types/studio";
import {
  clearActivityLogs,
  getActivityIntelligence,
  getActivitySummary,
  getLogsReport,
  listActivityLogs,
  saveLogsReport,
  searchAuditLogs,
} from "../services/logsApi";
import type {
  ActivityIntelligenceResponse,
  ActivityLogEntry,
  AuditLogEntry,
  BreakdownSlice,
  FeatureUsageStat,
  LogsReportResponse,
  LogsReportScope,
  LogsTabId,
  LogsTimeframeDays,
} from "../types/logs";
import {
  copyTextToClipboard,
  getHealthStatusFromScore,
} from "../utils/formatters";

function isHttp404Error(err: unknown): boolean {
  return axios.isAxiosError(err) && err.response?.status === 404;
}

function buildFallbackIntelligence(
  summary: {
    dbPath: string;
    days: number;
    totalEvents: number;
    features: FeatureUsageStat[];
    agentBrief: string;
  },
  requestedDays: LogsTimeframeDays,
): ActivityIntelligenceResponse {
  let totalErrors = 0;
  let userEvents = 0;
  let agentEvents = 0;
  let pageViews = 0;
  let apiCalls = 0;
  let uiActions = 0;
  let highUsageFeatures = 0;
  let errorHotspotFeatures = 0;
  let pruneCandidateFeatures = 0;

  for (const item of summary.features) {
    totalErrors += item.errorCount;
    userEvents += item.userEvents;
    agentEvents += item.agentEvents;
    pageViews += item.pageViews;
    apiCalls += item.apiCalls;
    uiActions += item.uiActions;
    if (item.recommendation === "improve_high_usage") {
      highUsageFeatures += 1;
    } else if (item.recommendation === "fix_errors") {
      errorHotspotFeatures += 1;
    } else if (
      item.recommendation === "unused_delete_candidate" ||
      item.recommendation === "low_usage"
    ) {
      pruneCandidateFeatures += 1;
    }
  }

  const totalEvents = summary.totalEvents;
  const systemEvents = Math.max(0, totalEvents - userEvents - agentEvents);
  const errorRate = totalEvents > 0 ? (totalErrors / totalEvents) * 100 : 0;
  const reliabilityScore =
    totalEvents > 0 ? Math.max(0, Math.min(100, Math.round(100 - errorRate * 2))) : 0;

  const actorBreakdown: BreakdownSlice[] = [];
  if (userEvents > 0) {
    actorBreakdown.push({
      key: "user",
      label: "User",
      count: userEvents,
      share: totalEvents > 0 ? (userEvents / totalEvents) * 100 : 0,
    });
  }
  if (agentEvents > 0) {
    actorBreakdown.push({
      key: "ai_agent",
      label: "AI",
      count: agentEvents,
      share: totalEvents > 0 ? (agentEvents / totalEvents) * 100 : 0,
    });
  }
  if (systemEvents > 0) {
    actorBreakdown.push({
      key: "system",
      label: "System",
      count: systemEvents,
      share: totalEvents > 0 ? (systemEvents / totalEvents) * 100 : 0,
    });
  }

  return {
    ok: true,
    generatedAt: new Date().toISOString(),
    days: summary.days ?? requestedDays,
    dbPath: summary.dbPath || "studio/studio.db",
    reliabilityScore,
    status: getHealthStatusFromScore(reliabilityScore),
    overview: {
      totalEvents,
      totalErrors,
      errorRate,
      avgLatencyMs: 0,
      userEvents,
      agentEvents,
      systemEvents,
      pageViews,
      apiCalls,
      uiActions,
      publishTotal: 0,
      publishOkCount: 0,
      publishErrorCount: 0,
      highUsageFeatures,
      errorHotspotFeatures,
      pruneCandidateFeatures,
    },
    dailyActivity: [],
    actorBreakdown,
    statusBreakdown: [],
    eventTypeBreakdown: [],
    features: summary.features,
    topFailingActions: [],
    slowestActions: [],
    recentPublishErrors: [],
    insights: [],
    reportFilePath: "studio/analytics/latest-logs-report.md",
    reportApiPath: "/api/activity/report",
  };
}

function buildFallbackReport(
  summary: {
    days: number;
    agentBrief: string;
  },
  scope: LogsReportScope,
  reliabilityScore: number,
): LogsReportResponse {
  const brief = summary.agentBrief || "";
  return {
    ok: true,
    generatedAt: new Date().toISOString(),
    scope,
    days: summary.days,
    saved: false,
    reportPath: "studio/analytics/latest-logs-report.md",
    directPromptUrl: `/api/activity/summary?days=${summary.days}`,
    directMarkdownUrl: `/api/activity/summary?days=${summary.days}`,
    markdownReport: brief,
    aiPrompt: brief,
    reliabilityScore,
  };
}

export interface LogsDashboardState {
  activeTab: LogsTabId;
  setActiveTab: (tab: LogsTabId) => void;
  days: LogsTimeframeDays;
  setDays: (days: LogsTimeframeDays) => void;
  dbPath: string;
  intelligence: ActivityIntelligenceResponse | null;
  activityLogs: ActivityLogEntry[];
  publishLogs: AuditLogEntry[];
  report: LogsReportResponse | null;
  reportScope: LogsReportScope;
  setReportScope: (scope: LogsReportScope) => void;

  actQuery: string;
  setActQuery: (value: string) => void;
  actFeature: string;
  setActFeature: (value: string) => void;
  actActor: string;
  setActActor: (value: string) => void;
  actEventType: string;
  setActEventType: (value: string) => void;
  hasActiveActivityFilters: boolean;
  resetActivityFilters: () => void;

  pubQuery: string;
  setPubQuery: (value: string) => void;
  pubPlatform: string;
  setPubPlatform: (value: string) => void;
  pubAction: string;
  setPubAction: (value: string) => void;
  pubStatus: string;
  setPubStatus: (value: string) => void;
  hasActivePublishFilters: boolean;
  resetPublishFilters: () => void;

  loadingIntel: boolean;
  loadingStream: boolean;
  loadingPublish: boolean;
  loadingReport: boolean;
  savingReport: boolean;
  copyingPrompt: boolean;
  copiedPrompt: boolean;
  confirmResetOpen: boolean;
  setConfirmResetOpen: (open: boolean) => void;
  resetting: boolean;
  staleServerNotice: boolean;

  notice: string | null;
  errorMsg: string | null;
  clearMessages: () => void;

  refreshCurrent: () => Promise<void>;
  loadReport: (scopeOverride?: LogsReportScope) => Promise<LogsReportResponse | null>;
  handleCopyQuickPrompt: () => Promise<void>;
  handleSaveReport: () => Promise<void>;
  handleConfirmReset: () => Promise<void>;
}

export function useLogsDashboard(): LogsDashboardState {
  const { t } = useI18n();

  const [activeTab, setActiveTab] = useState<LogsTabId>("usage");
  const [days, setDays] = useState<LogsTimeframeDays>(30);
  const [dbPath, setDbPath] = useState<string>("studio/studio.db");

  const [intelligence, setIntelligence] =
    useState<ActivityIntelligenceResponse | null>(null);
  const [activityLogs, setActivityLogs] = useState<ActivityLogEntry[]>([]);
  const [publishLogs, setPublishLogs] = useState<AuditLogEntry[]>([]);
  const [report, setReport] = useState<LogsReportResponse | null>(null);
  const [reportScope, setReportScope] = useState<LogsReportScope>("all");

  const [actQuery, setActQuery] = useState("");
  const [actFeature, setActFeature] = useState("all");
  const [actActor, setActActor] = useState("all");
  const [actEventType, setActEventType] = useState("all");

  const [pubQuery, setPubQuery] = useState("");
  const [pubPlatform, setPubPlatform] = useState("all");
  const [pubAction, setPubAction] = useState("all");
  const [pubStatus, setPubStatus] = useState("all");

  const [loadingIntel, setLoadingIntel] = useState(true);
  const [loadingStream, setLoadingStream] = useState(false);
  const [loadingPublish, setLoadingPublish] = useState(false);
  const [loadingReport, setLoadingReport] = useState(false);
  const [savingReport, setSavingReport] = useState(false);
  const [copyingPrompt, setCopyingPrompt] = useState(false);
  const [copiedPrompt, setCopiedPrompt] = useState(false);
  const [confirmResetOpen, setConfirmResetOpen] = useState(false);
  const [resetting, setResetting] = useState(false);
  const [staleServerNotice, setStaleServerNotice] = useState(false);

  const [notice, setNotice] = useState<string | null>(null);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  const clearMessages = useCallback(() => {
    setNotice(null);
    setErrorMsg(null);
  }, []);

  const loadIntelligence = useCallback(async () => {
    setLoadingIntel(true);
    setErrorMsg(null);
    try {
      const res = await getActivityIntelligence(days);
      setIntelligence(res);
      setStaleServerNotice(false);
      if (res.dbPath) {
        setDbPath(res.dbPath);
      }
    } catch (err) {
      if (isHttp404Error(err)) {
        try {
          const legacy = await getActivitySummary(days);
          const fallbackIntel = buildFallbackIntelligence(legacy, days);
          setIntelligence(fallbackIntel);
          setReport(
            buildFallbackReport(
              legacy,
              "all",
              fallbackIntel.reliabilityScore,
            ),
          );
          setStaleServerNotice(true);
          if (legacy.dbPath) {
            setDbPath(legacy.dbPath);
          }
        } catch (fallbackErr) {
          setErrorMsg(extractErrorMessage(fallbackErr));
        }
      } else {
        setErrorMsg(extractErrorMessage(err));
      }
    } finally {
      setLoadingIntel(false);
    }
  }, [days]);

  const loadActivityStream = useCallback(async () => {
    setLoadingStream(true);
    setErrorMsg(null);
    try {
      const trimmed = actQuery.trim();
      const res = await listActivityLogs({
        days,
        feature: actFeature,
        actor: actActor,
        eventType: actEventType,
        q: trimmed ? trimmed : undefined,
        limit: 200,
      });
      setActivityLogs(res.logs);
      if (res.dbPath) {
        setDbPath(res.dbPath);
      }
    } catch (err) {
      setErrorMsg(extractErrorMessage(err));
    } finally {
      setLoadingStream(false);
    }
  }, [days, actFeature, actActor, actEventType, actQuery]);

  const loadPublishAudit = useCallback(async () => {
    setLoadingPublish(true);
    setErrorMsg(null);
    try {
      const trimmed = pubQuery.trim();
      const res = await searchAuditLogs({
        q: trimmed ? trimmed : undefined,
        platform: pubPlatform,
        action: pubAction,
        status: pubStatus,
        limit: 200,
      });
      setPublishLogs(res.logs);
      if (res.dbPath) {
        setDbPath(res.dbPath);
      }
    } catch (err) {
      setErrorMsg(extractErrorMessage(err));
    } finally {
      setLoadingPublish(false);
    }
  }, [pubQuery, pubPlatform, pubAction, pubStatus]);

  const loadReport = useCallback(
    async (scopeOverride?: LogsReportScope): Promise<LogsReportResponse | null> => {
      const nextScope = scopeOverride ?? reportScope;
      setLoadingReport(true);
      setErrorMsg(null);
      try {
        const res = await getLogsReport({
          scope: nextScope,
          days,
          save: false,
        });
        setReport(res);
        setStaleServerNotice(false);
        return res;
      } catch (err) {
        if (isHttp404Error(err)) {
          try {
            const legacy = await getActivitySummary(days);
            const fallbackIntel = buildFallbackIntelligence(legacy, days);
            const fallbackRep = buildFallbackReport(
              legacy,
              nextScope,
              fallbackIntel.reliabilityScore,
            );
            setReport(fallbackRep);
            setStaleServerNotice(true);
            return fallbackRep;
          } catch (fallbackErr) {
            setErrorMsg(extractErrorMessage(fallbackErr));
            return null;
          }
        }
        setErrorMsg(extractErrorMessage(err));
        return null;
      } finally {
        setLoadingReport(false);
      }
    },
    [reportScope, days],
  );

  useEffect(() => {
    void loadIntelligence();
  }, [loadIntelligence]);

  useEffect(() => {
    if (activeTab === "activity") {
      void loadActivityStream();
    }
  }, [activeTab, loadActivityStream]);

  useEffect(() => {
    if (activeTab === "publish") {
      void loadPublishAudit();
    }
  }, [activeTab, loadPublishAudit]);

  useEffect(() => {
    if (activeTab === "report") {
      void loadReport();
    }
  }, [activeTab, loadReport]);

  const refreshCurrent = useCallback(async () => {
    setNotice(null);
    setReport(null);
    if (activeTab === "usage") {
      await loadIntelligence();
      return;
    }
    if (activeTab === "activity") {
      await Promise.all([loadIntelligence(), loadActivityStream()]);
      return;
    }
    if (activeTab === "publish") {
      await Promise.all([loadIntelligence(), loadPublishAudit()]);
      return;
    }
    await Promise.all([loadIntelligence(), loadReport()]);
  }, [
    activeTab,
    loadIntelligence,
    loadActivityStream,
    loadPublishAudit,
    loadReport,
  ]);

  const handleCopyQuickPrompt = useCallback(async () => {
    setCopyingPrompt(true);
    setErrorMsg(null);
    try {
      let currentReport = report;
      const isFresh =
        currentReport !== null &&
        currentReport.days === days &&
        currentReport.scope === reportScope;
      if (!isFresh) {
        currentReport = await loadReport(reportScope);
      }
      const promptText = currentReport?.aiPrompt ?? "";
      const copied = await copyTextToClipboard(promptText);
      if (copied) {
        setCopiedPrompt(true);
        setNotice(t("logs.msg.promptCopied"));
        window.setTimeout(() => {
          setCopiedPrompt(false);
        }, 2400);
      } else {
        setErrorMsg(t("logs.msg.copyFailed"));
      }
    } catch (err) {
      setErrorMsg(extractErrorMessage(err));
    } finally {
      setCopyingPrompt(false);
    }
  }, [report, days, reportScope, loadReport, t]);

  const handleSaveReport = useCallback(async () => {
    setSavingReport(true);
    setErrorMsg(null);
    try {
      const res = await saveLogsReport({
        scope: reportScope,
        days,
      });
      setReport(res);
      setStaleServerNotice(false);
      setNotice(`${t("logs.msg.reportSaved")} ${res.reportPath}`);
    } catch (err) {
      if (isHttp404Error(err)) {
        setStaleServerNotice(true);
      } else {
        setErrorMsg(extractErrorMessage(err));
      }
    } finally {
      setSavingReport(false);
    }
  }, [reportScope, days, t]);

  const handleConfirmReset = useCallback(async () => {
    setResetting(true);
    setErrorMsg(null);
    try {
      await clearActivityLogs();
      setConfirmResetOpen(false);
      setReport(null);
      setNotice(t("logs.msg.resetSuccess"));
      await refreshCurrent();
    } catch (err) {
      setErrorMsg(extractErrorMessage(err));
    } finally {
      setResetting(false);
    }
  }, [refreshCurrent, t]);

  const resetActivityFilters = useCallback(() => {
    setActQuery("");
    setActFeature("all");
    setActActor("all");
    setActEventType("all");
  }, []);

  const resetPublishFilters = useCallback(() => {
    setPubQuery("");
    setPubPlatform("all");
    setPubAction("all");
    setPubStatus("all");
  }, []);

  const hasActiveActivityFilters =
    actQuery.trim() !== "" ||
    actFeature !== "all" ||
    actActor !== "all" ||
    actEventType !== "all";

  const hasActivePublishFilters =
    pubQuery.trim() !== "" ||
    pubPlatform !== "all" ||
    pubAction !== "all" ||
    pubStatus !== "all";

  return {
    activeTab,
    setActiveTab,
    days,
    setDays,
    dbPath,
    intelligence,
    activityLogs,
    publishLogs,
    report,
    reportScope,
    setReportScope,
    actQuery,
    setActQuery,
    actFeature,
    setActFeature,
    actActor,
    setActActor,
    actEventType,
    setActEventType,
    hasActiveActivityFilters,
    resetActivityFilters,
    pubQuery,
    setPubQuery,
    pubPlatform,
    setPubPlatform,
    pubAction,
    setPubAction,
    pubStatus,
    setPubStatus,
    hasActivePublishFilters,
    resetPublishFilters,
    loadingIntel,
    loadingStream,
    loadingPublish,
    loadingReport,
    savingReport,
    copyingPrompt,
    copiedPrompt,
    confirmResetOpen,
    setConfirmResetOpen,
    resetting,
    staleServerNotice,
    notice,
    errorMsg,
    clearMessages,
    refreshCurrent,
    loadReport,
    handleCopyQuickPrompt,
    handleSaveReport,
    handleConfirmReset,
  };
}
