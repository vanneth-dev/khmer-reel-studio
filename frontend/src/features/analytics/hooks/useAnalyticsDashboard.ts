import { useCallback, useEffect, useRef, useState } from "react";
import { useI18n } from "../../../shared/i18n/I18nContext";
import { extractErrorMessage } from "../../../shared/types/studio";
import {
  getAnalyticsReport,
  getCachedAnalytics,
  getHookAudit,
  getSystemIntelligence,
  saveAnalyticsReport,
  saveWinningHooksRules,
  syncAnalyticsFromAPIs,
  syncHookAuditCsv,
  type AnalyticsResponse,
  type HookAuditResponse,
} from "../services/analyticsApi";
import type {
  AnalyticsReportResponse,
  AnalyticsTabId,
  PlatformFilter,
  ReportScope,
  SystemIntelligenceResponse,
  TimeframeDays,
} from "../types/analytics";
import { copyTextToClipboard } from "../utils/formatters";

export interface ManualHookInput {
  hook: string;
  views: number;
  style: string;
}

export interface AnalyticsDashboardState {
  activeTab: AnalyticsTabId;
  setActiveTab: (tab: AnalyticsTabId) => void;
  days: TimeframeDays;
  setDays: (days: TimeframeDays) => void;
  platform: PlatformFilter;
  setPlatform: (platform: PlatformFilter) => void;
  reportScope: ReportScope;
  setReportScope: (scope: ReportScope) => void;
  intelligence: SystemIntelligenceResponse | null;
  analyticsData: AnalyticsResponse | null;
  hookAudit: HookAuditResponse | null;
  report: AnalyticsReportResponse | null;
  rulesDraft: string;
  rulesDirty: boolean;
  updateRulesDraft: (next: string) => void;
  loading: boolean;
  syncing: boolean;
  syncingAudit: boolean;
  savingRules: boolean;
  loadingReport: boolean;
  savingReport: boolean;
  copyingPrompt: boolean;
  notice: string | null;
  errorMsg: string | null;
  clearMessages: () => void;
  refreshAll: () => Promise<void>;
  loadReport: (scopeOverride?: ReportScope) => Promise<AnalyticsReportResponse | null>;
  handleCopyQuickPrompt: () => Promise<void>;
  handleSaveReport: () => Promise<void>;
  handleSyncApis: () => Promise<void>;
  handleSyncHookAudit: () => Promise<void>;
  handleAddManualHook: (input: ManualHookInput) => Promise<boolean>;
  handleSaveRules: () => Promise<void>;
}

export function useAnalyticsDashboard(): AnalyticsDashboardState {
  const { t } = useI18n();

  const [activeTab, setActiveTab] = useState<AnalyticsTabId>("overview");
  const [days, setDays] = useState<TimeframeDays>(30);
  const [platform, setPlatform] = useState<PlatformFilter>("all");
  const [reportScope, setReportScope] = useState<ReportScope>("all");

  const [intelligence, setIntelligence] = useState<SystemIntelligenceResponse | null>(
    null,
  );
  const [analyticsData, setAnalyticsData] = useState<AnalyticsResponse | null>(null);
  const [hookAudit, setHookAudit] = useState<HookAuditResponse | null>(null);
  const [report, setReport] = useState<AnalyticsReportResponse | null>(null);

  const [rulesDraft, setRulesDraft] = useState("");
  const [rulesDirty, setRulesDirty] = useState(false);

  const [loading, setLoading] = useState(true);
  const [syncing, setSyncing] = useState(false);
  const [syncingAudit, setSyncingAudit] = useState(false);
  const [savingRules, setSavingRules] = useState(false);
  const [loadingReport, setLoadingReport] = useState(false);
  const [savingReport, setSavingReport] = useState(false);
  const [copyingPrompt, setCopyingPrompt] = useState(false);

  const [notice, setNotice] = useState<string | null>(null);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  const rulesDirtyRef = useRef(false);
  rulesDirtyRef.current = rulesDirty;

  const clearMessages = useCallback(() => {
    setNotice(null);
    setErrorMsg(null);
  }, []);

  const updateRulesDraft = useCallback((next: string) => {
    setRulesDraft(next);
    setRulesDirty(true);
  }, []);

  const refreshAll = useCallback(async () => {
    setLoading(true);
    setErrorMsg(null);
    const [intelRes, cachedRes, auditRes] = await Promise.allSettled([
      getSystemIntelligence(days, platform),
      getCachedAnalytics(platform),
      getHookAudit(platform),
    ]);

    const errors: string[] = [];

    if (intelRes.status === "fulfilled") {
      setIntelligence(intelRes.value);
    } else {
      errors.push(extractErrorMessage(intelRes.reason));
    }

    if (cachedRes.status === "fulfilled") {
      setAnalyticsData(cachedRes.value);
    } else {
      errors.push(extractErrorMessage(cachedRes.reason));
    }

    if (auditRes.status === "fulfilled") {
      setHookAudit(auditRes.value);
      if (!rulesDirtyRef.current) {
        setRulesDraft(auditRes.value.rulesMarkdown);
      }
    } else {
      errors.push(extractErrorMessage(auditRes.reason));
    }

    if (errors.length > 0) {
      setErrorMsg(errors[0]);
    }
    setLoading(false);
  }, [days, platform]);

  useEffect(() => {
    void refreshAll();
  }, [refreshAll]);

  const loadReport = useCallback(
    async (scopeOverride?: ReportScope): Promise<AnalyticsReportResponse | null> => {
      const targetScope = scopeOverride ?? reportScope;
      setLoadingReport(true);
      setErrorMsg(null);
      try {
        const res = await getAnalyticsReport({
          scope: targetScope,
          days,
          platform,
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
    [days, platform, reportScope],
  );

  useEffect(() => {
    if (activeTab === "report") {
      void loadReport(reportScope);
    }
  }, [activeTab, reportScope, days, platform, loadReport]);

  const handleCopyQuickPrompt = useCallback(async () => {
    setCopyingPrompt(true);
    setErrorMsg(null);
    setNotice(null);
    try {
      let activeReport = report;
      const reportMatches =
        activeReport !== null &&
        activeReport.scope === reportScope &&
        activeReport.days === days &&
        activeReport.platform === platform;

      if (!reportMatches) {
        activeReport = await getAnalyticsReport({
          scope: reportScope,
          days,
          platform,
          save: false,
        });
        setReport(activeReport);
      }

      const promptText = activeReport ? activeReport.aiPrompt : "";
      const copied = await copyTextToClipboard(promptText);
      if (copied) {
        setNotice(t("analytics.msg.promptCopied"));
      } else {
        setErrorMsg(t("analytics.msg.copyFailed"));
      }
    } catch (err) {
      setErrorMsg(extractErrorMessage(err));
    } finally {
      setCopyingPrompt(false);
    }
  }, [days, platform, report, reportScope, t]);

  const handleSaveReport = useCallback(async () => {
    setSavingReport(true);
    setErrorMsg(null);
    setNotice(null);
    try {
      const res = await saveAnalyticsReport({
        scope: reportScope,
        days,
        platform,
      });
      setReport(res);
      setNotice(`${t("analytics.msg.reportSaved")} ${res.reportPath}`);
    } catch (err) {
      setErrorMsg(extractErrorMessage(err));
    } finally {
      setSavingReport(false);
    }
  }, [days, platform, reportScope, t]);

  const handleSyncApis = useCallback(async () => {
    setSyncing(true);
    setErrorMsg(null);
    setNotice(null);
    try {
      const res = await syncAnalyticsFromAPIs();
      const warningText =
        res.warnings && res.warnings.length > 0
          ? ` (${res.warnings.join(" | ")})`
          : "";
      setNotice(
        `${t("analytics.msg.syncedPosts")} ${res.syncedCount}${warningText}`,
      );
      await refreshAll();
    } catch (err) {
      setErrorMsg(extractErrorMessage(err));
    } finally {
      setSyncing(false);
    }
  }, [refreshAll, t]);

  const handleSyncHookAudit = useCallback(async () => {
    setSyncingAudit(true);
    setErrorMsg(null);
    setNotice(null);
    try {
      const res = await syncHookAuditCsv({
        platform: platform === "all" ? "" : platform,
      });
      setHookAudit(res);
      setNotice(
        `${t("analytics.msg.syncedHooks")} ${res.totalVideos} -> ${res.csvPath}`,
      );
      await refreshAll();
    } catch (err) {
      setErrorMsg(extractErrorMessage(err));
    } finally {
      setSyncingAudit(false);
    }
  }, [platform, refreshAll, t]);

  const handleAddManualHook = useCallback(
    async (input: ManualHookInput): Promise<boolean> => {
      const hookText = input.hook.trim();
      if (!hookText || !Number.isFinite(input.views) || input.views < 0) {
        setErrorMsg(t("analytics.msg.invalidHook"));
        return false;
      }
      setSyncingAudit(true);
      setErrorMsg(null);
      setNotice(null);
      try {
        const res = await syncHookAuditCsv({
          platform: platform === "all" ? "reels" : platform,
          hook: hookText,
          views: Math.round(input.views),
          style: input.style.trim(),
        });
        setHookAudit(res);
        setNotice(`${t("analytics.msg.addedHook")} ${res.csvPath}`);
        await refreshAll();
        return true;
      } catch (err) {
        setErrorMsg(extractErrorMessage(err));
        return false;
      } finally {
        setSyncingAudit(false);
      }
    },
    [platform, refreshAll, t],
  );

  const handleSaveRules = useCallback(async () => {
    setSavingRules(true);
    setErrorMsg(null);
    setNotice(null);
    try {
      const res = await saveWinningHooksRules(rulesDraft);
      setRulesDraft(res.rulesMarkdown);
      setRulesDirty(false);
      setNotice(`${t("analytics.msg.savedRules")} ${res.rulesPath}`);
    } catch (err) {
      setErrorMsg(extractErrorMessage(err));
    } finally {
      setSavingRules(false);
    }
  }, [rulesDraft, t]);

  return {
    activeTab,
    setActiveTab,
    days,
    setDays,
    platform,
    setPlatform,
    reportScope,
    setReportScope,
    intelligence,
    analyticsData,
    hookAudit,
    report,
    rulesDraft,
    rulesDirty,
    updateRulesDraft,
    loading,
    syncing,
    syncingAudit,
    savingRules,
    loadingReport,
    savingReport,
    copyingPrompt,
    notice,
    errorMsg,
    clearMessages,
    refreshAll,
    loadReport,
    handleCopyQuickPrompt,
    handleSaveReport,
    handleSyncApis,
    handleSyncHookAudit,
    handleAddManualHook,
    handleSaveRules,
  };
}
