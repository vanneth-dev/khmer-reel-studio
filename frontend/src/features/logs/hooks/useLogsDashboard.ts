import { useCallback, useEffect, useState } from "react";
import { useI18n } from "../../../shared/i18n/I18nContext";
import { extractErrorMessage } from "../../../shared/types/studio";
import {
  clearActivityLogs,
  getActivityIntelligence,
  getLogsReport,
  listActivityLogs,
  saveLogsReport,
  searchAuditLogs,
} from "../services/logsApi";
import type {
  ActivityIntelligenceResponse,
  ActivityLogEntry,
  AuditLogEntry,
  LogsReportResponse,
  LogsReportScope,
  LogsTabId,
  LogsTimeframeDays,
} from "../types/logs";
import { copyTextToClipboard } from "../utils/formatters";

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
      if (res.dbPath) {
        setDbPath(res.dbPath);
      }
    } catch (err) {
      setErrorMsg(extractErrorMessage(err));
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
        return res;
      } catch (err) {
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
        currentReport = await getLogsReport({
          scope: reportScope,
          days,
          save: false,
        });
        setReport(currentReport);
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
  }, [report, days, reportScope, t]);

  const handleSaveReport = useCallback(async () => {
    setSavingReport(true);
    setErrorMsg(null);
    try {
      const res = await saveLogsReport({
        scope: reportScope,
        days,
      });
      setReport(res);
      setNotice(`${t("logs.msg.reportSaved")} ${res.reportPath}`);
    } catch (err) {
      setErrorMsg(extractErrorMessage(err));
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
