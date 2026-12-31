import axios from "axios";
import React, { useCallback, useEffect, useState } from "react";
import { useNavigate } from "react-router-dom";
import {
  Bot,
  FileCode2,
  KeyRound,
  Power,
  RefreshCw,
  Settings,
  SlidersHorizontal,
  Wand2,
  Wrench,
} from "lucide-react";
import { FriendlyErrorBanner } from "../../shared/components/FriendlyErrorBanner";
import { SkillRequirementsPanel } from "../../shared/components/SkillRequirementsPanel";
import { useI18n } from "../../shared/i18n/I18nContext";
import {
  extractErrorMessage,
  type LocalAgentOption,
} from "../../shared/types/studio";
import {
  showErrorAlert,
  showSuccessToast,
  studioSwal,
} from "../../shared/utils/swal";
import {
  applyAppUpdate,
  checkAppUpdate,
  getAppSettings,
  getRawEnvFile,
  installFfmpegAuto,
  restartApp,
  saveAppSettings,
  saveRawEnvFile,
  scanLocalAgents,
  setAppAutoStart,
  setBackgroundRunning,
  testSettingsConnection,
  waitForServerAndReload,
  type AppSettingsResponse,
  type UpdateInfo,
} from "./api";
import { SettingsAdvancedSection } from "./components/SettingsAdvancedSection";
import { SettingsAgentsSection } from "./components/SettingsAgentsSection";
import {
  SettingsConnectionsSection,
  type ConnectionTestResult,
  type TestConnectionTarget,
} from "./components/SettingsConnectionsSection";
import { SettingsGeneralSection } from "./components/SettingsGeneralSection";
import { SettingsPreferencesSection } from "./components/SettingsPreferencesSection";

type SettingsSectionId =
  | "general"
  | "tools"
  | "preferences"
  | "agents"
  | "connections"
  | "advanced";

interface SettingsPageProps {
  onOpenWizard?: () => void;
  onSettingsSaved?: () => void;
}

const SECTION_NAV: ReadonlyArray<{
  id: SettingsSectionId;
  labelKey: string;
}> = [
  { id: "general", labelKey: "settings.nav.general" },
  { id: "tools", labelKey: "settings.nav.tools" },
  { id: "preferences", labelKey: "settings.nav.preferences" },
  { id: "agents", labelKey: "settings.nav.agents" },
  { id: "connections", labelKey: "settings.nav.connections" },
  { id: "advanced", labelKey: "settings.nav.advanced" },
];

function renderNavIcon(id: SettingsSectionId): React.ReactNode {
  if (id === "general") {
    return <Power className="h-3.5 w-3.5 shrink-0" />;
  }
  if (id === "tools") {
    return <Wrench className="h-3.5 w-3.5 shrink-0" />;
  }
  if (id === "preferences") {
    return <SlidersHorizontal className="h-3.5 w-3.5 shrink-0" />;
  }
  if (id === "agents") {
    return <Bot className="h-3.5 w-3.5 shrink-0" />;
  }
  if (id === "connections") {
    return <KeyRound className="h-3.5 w-3.5 shrink-0" />;
  }
  return <FileCode2 className="h-3.5 w-3.5 shrink-0" />;
}

function getPlatformDisplayName(platform?: string): string {
  if (platform === "darwin") {
    return "macOS";
  }
  if (platform === "windows") {
    return "Windows";
  }
  if (platform === "linux") {
    return "Linux";
  }
  return "Desktop";
}

export const SettingsPage: React.FC<SettingsPageProps> = ({
  onOpenWizard,
  onSettingsSaved,
}) => {
  const navigate = useNavigate();
  const { t } = useI18n();

  const [activeSection, setActiveSection] =
    useState<SettingsSectionId>("general");
  const [data, setData] = useState<AppSettingsResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [togglingAutoStart, setTogglingAutoStart] = useState(false);
  const [togglingBackground, setTogglingBackground] = useState(false);
  const [checkingUpdate, setCheckingUpdate] = useState(false);
  const [applyingUpdate, setApplyingUpdate] = useState(false);
  const [restartingApp, setRestartingApp] = useState(false);
  const [installingFfmpeg, setInstallingFfmpeg] = useState(false);
  const [testingTarget, setTestingTarget] = useState<string | null>(null);
  const [testResult, setTestResult] = useState<ConnectionTestResult | null>(
    null,
  );
  const [updateInfo, setUpdateInfo] = useState<UpdateInfo | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);
  const [form, setForm] = useState<Record<string, string>>({});
  const [envOpen, setEnvOpen] = useState(false);
  const [envLoading, setEnvLoading] = useState(false);
  const [envSaving, setEnvSaving] = useState(false);
  const [envPath, setEnvPath] = useState("");
  const [envExists, setEnvExists] = useState(false);
  const [envContent, setEnvContent] = useState("");
  const [envExample, setEnvExample] = useState("");
  const [localAgentCatalog, setLocalAgentCatalog] = useState<
    LocalAgentOption[]
  >([]);
  const [hasScannedAgents, setHasScannedAgents] = useState(false);
  const [scanningAgents, setScanningAgents] = useState(false);
  const [savingAgentList, setSavingAgentList] = useState(false);

  const loadSettings = useCallback(async () => {
    setLoading(true);
    try {
      const res = await getAppSettings();
      setData(res);
      setForm(res.values || {});
      if (res.readiness?.localAgents && res.readiness.localAgents.length > 0) {
        setLocalAgentCatalog(res.readiness.localAgents);
      }
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadSettings();
  }, [loadSettings]);

  const enabledAgentIds = (form.local_ai_agents_enabled || "")
    .split(",")
    .map((item) => item.trim())
    .filter(Boolean);

  const setField = (key: string, value: string) => {
    setForm((prev) => ({ ...prev, [key]: value }));
  };

  const handleSave = async (event: React.FormEvent) => {
    event.preventDefault();
    setSaving(true);
    setError(null);
    setNotice(null);
    try {
      const res = await saveAppSettings({ values: form });
      setData(res);
      setForm(res.values || {});
      onSettingsSaved?.();
      const msg = t("settings.msg.saved");
      setNotice(msg);
      void showSuccessToast(msg);
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setSaving(false);
    }
  };

  const handleClearSecret = async (key: string, label: string) => {
    setSaving(true);
    setError(null);
    setNotice(null);
    try {
      const res = await saveAppSettings({ clear: [key] });
      setData(res);
      setForm(res.values || {});
      const msg = `${t("settings.msg.clearedPrefix")} ${label}`;
      setNotice(msg);
      void showSuccessToast(msg);
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setSaving(false);
    }
  };

  const handleToggleBackgroundRunning = async () => {
    const currentEnabled =
      data?.backgroundRunning?.enabled ?? Boolean(data?.autostart?.enabled);
    const nextEnabled = !currentEnabled;
    setTogglingBackground(true);
    setError(null);
    setNotice(null);
    try {
      const res = await setBackgroundRunning(nextEnabled, true);
      setData(res);
      const msg = nextEnabled
        ? t("settings.bgTurnedOn")
        : t("settings.bgTurnedOff");
      setNotice(msg);
      void showSuccessToast(msg);
    } catch (err) {
      const status = axios.isAxiosError(err) ? err.response?.status : undefined;
      if (status === 404 || status === 405) {
        const hint = t("settings.restartManualHint");
        setNotice(hint);
        void showErrorAlert(t("settings.bgTitle"), hint);
      } else {
        const msg = extractErrorMessage(err);
        setError(msg);
        void showErrorAlert(t("settings.bgTitle"), msg);
      }
    } finally {
      setTogglingBackground(false);
    }
  };

  const handleToggleAutoStart = async () => {
    const nextEnabled = !data?.autostart?.enabled;
    setTogglingAutoStart(true);
    setError(null);
    setNotice(null);
    try {
      const res = await setAppAutoStart(nextEnabled);
      setData(res);
      const msg = nextEnabled
        ? t("settings.msg.autoStartOn")
        : t("settings.msg.autoStartOff");
      setNotice(msg);
      void showSuccessToast(msg);
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setTogglingAutoStart(false);
    }
  };

  const handleApplyUpdate = useCallback(async (forceRebuild = false) => {
    setApplyingUpdate(true);
    setError(null);
    setNotice(null);
    try {
      const res = await applyAppUpdate({ forceRebuild });
      if (!res.ok) {
        setError(res.error || "Update failed.");
      } else if (res.result) {
        setNotice(res.result.message);
        if (res.result.restartPending) {
          waitForServerAndReload();
        }
      }
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setApplyingUpdate(false);
    }
  }, []);

  const handleRestartApp = useCallback(async () => {
    const confirm = await studioSwal.fire({
      icon: "question",
      title: t("settings.restartConfirmTitle"),
      text: t("settings.restartConfirmText"),
      showCancelButton: true,
      confirmButtonText: t("settings.restartApp"),
      cancelButtonText: t("common.cancel"),
      reverseButtons: true,
    });
    if (!confirm.isConfirmed) {
      return;
    }
    setRestartingApp(true);
    setError(null);
    setNotice(null);
    try {
      const res = await restartApp();
      if (res.ok && res.restarting) {
        setNotice(t("settings.restarting"));
        void showSuccessToast(t("settings.restarting"));
        waitForServerAndReload();
      } else {
        const msg = res.error || t("settings.restartManualHint");
        setError(msg);
        void showErrorAlert(t("settings.restartApp"), msg);
      }
    } catch (err) {
      const status = axios.isAxiosError(err) ? err.response?.status : undefined;
      if (status === 404 || status === 405) {
        const hint = t("settings.restartManualHint");
        setNotice(hint);
        void showErrorAlert(t("settings.restartApp"), hint);
      } else {
        const msg = extractErrorMessage(err);
        setError(msg);
        void showErrorAlert(t("settings.restartApp"), msg);
      }
    } finally {
      setRestartingApp(false);
    }
  }, [t]);

  const handleCheckUpdate = useCallback(
    async (silent = false) => {
      setCheckingUpdate(true);
      if (!silent) {
        setError(null);
        setNotice(null);
      }
      try {
        const res = await checkAppUpdate();
        setUpdateInfo(res.update);
        if (res.error) {
          if (!silent) {
            setError(res.error);
          }
        } else if (res.update.updateAvailable) {
          setNotice(
            `${t("settings.general.updateAvailableDesc")} (${res.update.latestVersion})`,
          );
          void handleApplyUpdate(false);
        } else if (!silent) {
          const msg = `${t("settings.general.updateUpToDateDesc")} (${res.update.currentVersion})`;
          setNotice(msg);
          void showSuccessToast(msg);
        }
      } catch (err) {
        if (!silent) {
          setError(extractErrorMessage(err));
        }
      } finally {
        setCheckingUpdate(false);
      }
    },
    [handleApplyUpdate, t],
  );

  useEffect(() => {
    void handleCheckUpdate(true);
  }, [handleCheckUpdate]);

  const handleInstallFfmpeg = async () => {
    setInstallingFfmpeg(true);
    setError(null);
    setNotice(null);
    try {
      const res = await installFfmpegAuto();
      if (!res.ok) {
        setError(res.error || "FFmpeg installation failed.");
      } else {
        if (res.settings) {
          setData(res.settings);
        }
        const msg = t("settings.msg.ffmpegReady");
        setNotice(msg);
        void showSuccessToast(msg);
      }
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setInstallingFfmpeg(false);
    }
  };

  const handleScanLocalAgents = async () => {
    setScanningAgents(true);
    setError(null);
    try {
      const res = await scanLocalAgents();
      const catalog = res.agents || [];
      setLocalAgentCatalog(catalog);
      setHasScannedAgents(true);
      const cliDetected = catalog.filter(
        (agent) =>
          agent.installed &&
          agent.category !== "local_llm" &&
          agent.supportsVideo !== false,
      ).length;
      if (cliDetected > 0) {
        setNotice(`${t("settings.msg.agentsFoundPrefix")} ${cliDetected}`);
      } else {
        setNotice(t("settings.agents.noneDetected"));
      }
    } catch (err) {
      const status = axios.isAxiosError(err) ? err.response?.status : undefined;
      if (status === 404 || status === 405) {
        setError(t("settings.restartManualHint"));
      } else {
        setError(extractErrorMessage(err));
      }
    } finally {
      setScanningAgents(false);
    }
  };

  const handleToggleAddedAgent = async (agentId: string, add: boolean) => {
    setSavingAgentList(true);
    setError(null);
    const nextSet = new Set(enabledAgentIds);
    if (add) {
      nextSet.add(agentId);
    } else {
      nextSet.delete(agentId);
    }
    const nextCsv = Array.from(nextSet).join(",");
    const nextValues: Record<string, string> = {
      ...form,
      local_ai_agents_enabled: nextCsv,
    };
    if (!add && form.local_ai_agent === agentId) {
      nextValues.local_ai_agent =
        nextSet.size > 0 ? Array.from(nextSet)[0] : "auto";
    }
    try {
      const res = await saveAppSettings({ values: nextValues });
      setData(res);
      setForm(res.values || nextValues);
      const msg = add
        ? `${t("settings.msg.agentAddedPrefix")} ${agentId}`
        : `${t("settings.msg.agentRemovedPrefix")} ${agentId}`;
      setNotice(msg);
      void showSuccessToast(msg);
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setSavingAgentList(false);
    }
  };

  const handleTestConnection = async (target: TestConnectionTarget) => {
    setTestingTarget(target);
    setTestResult(null);
    setError(null);
    try {
      const res = await testSettingsConnection(target, form);
      setTestResult({
        target,
        ok: res.ok,
        message: res.message,
        detail: res.detail,
      });
    } catch (err) {
      setTestResult({
        target,
        ok: false,
        message: extractErrorMessage(err),
      });
    } finally {
      setTestingTarget(null);
    }
  };

  const loadRawEnv = useCallback(async () => {
    setEnvLoading(true);
    setError(null);
    try {
      const res = await getRawEnvFile();
      setEnvPath(res.path || "");
      setEnvExists(Boolean(res.exists));
      setEnvContent(res.content || "");
      setEnvExample(res.example || "");
      setEnvOpen(true);
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setEnvLoading(false);
    }
  }, []);

  const handleSaveRawEnv = async () => {
    setEnvSaving(true);
    setError(null);
    setNotice(null);
    try {
      const res = await saveRawEnvFile(envContent);
      setEnvPath(res.path || envPath);
      setEnvExists(Boolean(res.exists));
      setEnvContent(res.content ?? envContent);
      if (res.settings) {
        setData(res.settings);
        setForm(res.settings.values || {});
      }
      const msg = `${t("settings.msg.envSavedPrefix")} ${res.path}`;
      setNotice(msg);
      void showSuccessToast(msg);
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setEnvSaving(false);
    }
  };

  const readiness = data?.readiness;
  const autostart = data?.autostart;
  const platformName = getPlatformDisplayName(autostart?.platform);
  const backgroundStatus = data?.backgroundRunning;
  const bgEnabled = backgroundStatus?.enabled ?? Boolean(autostart?.enabled);
  const autoStartEnabled =
    backgroundStatus?.autoStartEnabled ?? Boolean(autostart?.enabled);
  const autopilotEnabled = Boolean(backgroundStatus?.autopilotEnabled);
  const missingRequiredCount = readiness?.skillMissingRequiredCount ?? 0;
  const appVersion = data?.appVersion || "v1.0.0";

  let browserLabel = t("settings.agents.browserMissing");
  let browserPath = "";
  if (readiness?.obscuraReady) {
    browserLabel = t("settings.agents.browserObscura");
    browserPath = readiness.obscuraPath || "";
  } else if (readiness?.browserReady) {
    browserLabel = t("settings.agents.browserChrome");
    browserPath = readiness.browserPath || "";
  }

  const renderActiveSection = (): React.ReactNode => {
    if (activeSection === "general") {
      return (
        <SettingsGeneralSection
          platformName={platformName}
          appVersion={appVersion}
          bgEnabled={bgEnabled}
          togglingBackground={togglingBackground}
          onToggleBackground={handleToggleBackgroundRunning}
          autoStartEnabled={autoStartEnabled}
          autoStartSupported={Boolean(autostart?.supported)}
          togglingAutoStart={togglingAutoStart}
          onToggleAutoStart={handleToggleAutoStart}
          autopilotEnabled={autopilotEnabled}
          onOpenAutopilot={() => navigate("/automation")}
          updateInfo={updateInfo}
          checkingUpdate={checkingUpdate}
          applyingUpdate={applyingUpdate}
          restartingApp={restartingApp}
          onCheckUpdate={() => handleCheckUpdate(false)}
          onRestartApp={handleRestartApp}
        />
      );
    }
    if (activeSection === "tools") {
      return (
        <div className="studio-card p-5">
          <SkillRequirementsPanel
            settings={data}
            loading={loading}
            onRefresh={loadSettings}
            onSettingsUpdated={(next) => {
              setData(next);
              setForm(next.values || {});
            }}
          />
        </div>
      );
    }
    if (activeSection === "preferences") {
      return (
        <SettingsPreferencesSection
          form={form}
          saving={saving}
          onFieldChange={setField}
          onSave={handleSave}
        />
      );
    }
    if (activeSection === "agents") {
      return (
        <SettingsAgentsSection
          geminiReady={Boolean(readiness?.geminiReady)}
          geminiHealthyCount={readiness?.geminiHealthyCount ?? 0}
          browserLabel={browserLabel}
          browserPath={browserPath}
          onOpenGeminiAuth={() => navigate("/gemini-auth")}
          form={form}
          localAgentCatalog={localAgentCatalog}
          enabledAgentIds={enabledAgentIds}
          hasScannedAgents={hasScannedAgents}
          scanningAgents={scanningAgents}
          savingAgentList={savingAgentList}
          saving={saving}
          onScanAgents={handleScanLocalAgents}
          onToggleAddedAgent={handleToggleAddedAgent}
          onFieldChange={setField}
          onSave={handleSave}
        />
      );
    }
    if (activeSection === "connections") {
      return (
        <SettingsConnectionsSection
          form={form}
          secretsSet={data?.secretsSet ?? {}}
          maskedSecrets={data?.maskedSecrets ?? {}}
          saving={saving}
          testingTarget={testingTarget}
          testResult={testResult}
          onFieldChange={setField}
          onClearSecret={handleClearSecret}
          onTestConnection={handleTestConnection}
          onSave={handleSave}
        />
      );
    }
    return (
      <SettingsAdvancedSection
        inDocker={Boolean(readiness?.inDocker)}
        envOpen={envOpen}
        envLoading={envLoading}
        envSaving={envSaving}
        envPath={envPath}
        envExists={envExists}
        envContent={envContent}
        envExample={envExample}
        onLoadRawEnv={loadRawEnv}
        onHideRawEnv={() => setEnvOpen(false)}
        onEnvContentChange={setEnvContent}
        onUseEnvExample={() => setEnvContent(envExample)}
        onSaveRawEnv={handleSaveRawEnv}
      />
    );
  };

  return (
    <div className="space-y-5">
      <header className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div className="flex items-start gap-3">
          <div className="h-9 w-9 rounded-[3px] bg-[var(--studio-indigo-soft)] border border-[var(--studio-indigo-border)] flex items-center justify-center shrink-0 mt-0.5">
            <Settings className="h-4 w-4 text-[var(--studio-primary)]" />
          </div>
          <div className="space-y-0.5">
            <h1 className="text-xl font-semibold tracking-tight text-[var(--studio-ink)] khmer-safe">
              {t("settings.page.title")}
            </h1>
            <p className="text-[13px] text-[var(--studio-muted)] max-w-[60ch] khmer-safe">
              {t("settings.page.subtitle")}
            </p>
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          {onOpenWizard && (
            <button
              type="button"
              onClick={onOpenWizard}
              className="h-8 inline-flex items-center gap-1.5 px-3 text-xs font-medium rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white transition-colors khmer-safe"
            >
              <Wand2 className="h-3.5 w-3.5" />
              <span>{t("nav.setupGuide")}</span>
            </button>
          )}
          <button
            type="button"
            onClick={() => void loadSettings()}
            disabled={loading}
            className="h-8 inline-flex items-center gap-1.5 px-3 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-[var(--studio-surface)] hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] disabled:opacity-50 transition-colors khmer-safe"
          >
            <RefreshCw
              className={loading ? "h-3.5 w-3.5 animate-spin" : "h-3.5 w-3.5"}
            />
            <span>{t("settings.page.checkSystem")}</span>
          </button>
        </div>
      </header>

      {error && (
        <FriendlyErrorBanner error={error} onDismiss={() => setError(null)} />
      )}

      {notice && (
        <div
          role="status"
          className="px-3.5 py-2.5 rounded-[3px] bg-[var(--studio-indigo-soft)] border border-[var(--studio-indigo-border)] text-xs text-[var(--studio-indigo-ink)] khmer-safe"
        >
          {notice}
        </div>
      )}

      <div className="studio-card grid grid-cols-2 lg:grid-cols-4 divide-y sm:divide-y-0 sm:divide-x divide-[var(--studio-border)] overflow-hidden">
        <button
          type="button"
          onClick={() => setActiveSection("general")}
          className="p-3.5 text-left hover:bg-[var(--studio-surface-subtle)] transition-colors space-y-1"
        >
          <span className="block text-xs text-[var(--studio-muted)] khmer-safe">
            {t("settings.status.background")}
          </span>
          <span className="inline-flex items-center gap-1.5 text-xs font-semibold text-[var(--studio-ink)] khmer-safe">
            <span
              className={
                bgEnabled
                  ? "h-2 w-2 rounded-full bg-[#16A34A]"
                  : "h-2 w-2 rounded-full bg-[#64748B]"
              }
            />
            {bgEnabled ? t("settings.status.running") : t("settings.bgOff")}
          </span>
        </button>

        <button
          type="button"
          onClick={() => navigate("/gemini-auth")}
          className="p-3.5 text-left hover:bg-[var(--studio-surface-subtle)] transition-colors space-y-1"
        >
          <span className="block text-xs text-[var(--studio-muted)] khmer-safe">
            {t("settings.status.gemini")}
          </span>
          <span className="inline-flex items-center gap-1.5 text-xs font-semibold text-[var(--studio-ink)] khmer-safe">
            <span
              className={
                readiness?.geminiReady
                  ? "h-2 w-2 rounded-full bg-[#16A34A]"
                  : "h-2 w-2 rounded-full bg-[#64748B]"
              }
            />
            {readiness?.geminiReady
              ? `${readiness.geminiHealthyCount} ${t("settings.status.connectedUnit")}`
              : t("settings.status.notConnected")}
          </span>
        </button>

        <div className="p-3.5 flex items-center justify-between gap-2">
          <div className="space-y-1 min-w-0">
            <span className="block text-xs text-[var(--studio-muted)] khmer-safe">
              {t("settings.status.videoEngine")}
            </span>
            <span className="inline-flex items-center gap-1.5 text-xs font-semibold text-[var(--studio-ink)] khmer-safe">
              <span
                className={
                  readiness?.ffmpegReady
                    ? "h-2 w-2 rounded-full bg-[#16A34A]"
                    : "h-2 w-2 rounded-full bg-[#DC2626]"
                }
              />
              {readiness?.ffmpegReady
                ? t("settings.status.ffmpegReady")
                : t("settings.status.ffmpegMissing")}
            </span>
          </div>
          {!readiness?.ffmpegReady && (
            <button
              type="button"
              disabled={installingFfmpeg}
              onClick={() => void handleInstallFfmpeg()}
              className="h-7 px-2.5 rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white text-[11px] font-medium disabled:opacity-50 shrink-0 khmer-safe"
            >
              {installingFfmpeg
                ? t("settings.status.installingFfmpeg")
                : t("settings.status.installFfmpeg")}
            </button>
          )}
        </div>

        <button
          type="button"
          onClick={() => setActiveSection("general")}
          className="p-3.5 text-left hover:bg-[var(--studio-surface-subtle)] transition-colors space-y-1"
        >
          <span className="block text-xs text-[var(--studio-muted)] khmer-safe">
            {t("settings.status.appVersion")}
          </span>
          <span className="inline-flex items-center gap-2 text-xs font-semibold text-[var(--studio-ink)]">
            <span className="font-mono">{appVersion}</span>
            <span
              className={
                updateInfo?.updateAvailable
                  ? "text-[11px] font-medium text-[var(--studio-warning-ink)] khmer-safe"
                  : "text-[11px] font-medium text-[var(--studio-success-ink)] khmer-safe"
              }
            >
              {updateInfo?.updateAvailable
                ? t("settings.status.updateReady")
                : t("settings.status.upToDate")}
            </span>
          </span>
        </button>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-[220px_minmax(0,1fr)] gap-5 items-start">
        <nav
          aria-label={t("settings.nav.ariaLabel")}
          className="lg:sticky lg:top-4 flex lg:flex-col gap-1 overflow-x-auto pb-1 lg:pb-0"
        >
          {SECTION_NAV.map((item) => {
            const selected = activeSection === item.id;
            const showBgDot = item.id === "general" && bgEnabled;
            const showMissingBadge =
              item.id === "tools" && missingRequiredCount > 0;
            return (
              <button
                key={item.id}
                type="button"
                aria-current={selected ? "page" : undefined}
                onClick={() => setActiveSection(item.id)}
                className={
                  selected
                    ? "h-9 px-3 rounded-[3px] bg-[var(--studio-indigo-soft)] border border-[var(--studio-indigo-border)] text-[var(--studio-indigo-ink)] text-xs font-semibold inline-flex items-center justify-between gap-2 whitespace-nowrap transition-colors shrink-0 lg:w-full khmer-safe"
                    : "h-9 px-3 rounded-[3px] border border-transparent text-[var(--studio-secondary)] hover:bg-[var(--studio-surface-subtle)] hover:text-[var(--studio-ink)] text-xs font-medium inline-flex items-center justify-between gap-2 whitespace-nowrap transition-colors shrink-0 lg:w-full khmer-safe"
                }
              >
                <span className="inline-flex items-center gap-2">
                  {renderNavIcon(item.id)}
                  <span>{t(item.labelKey)}</span>
                </span>
                {showBgDot && (
                  <span
                    className="h-2 w-2 rounded-full bg-[#16A34A] shrink-0"
                    aria-hidden="true"
                  />
                )}
                {showMissingBadge && (
                  <span className="px-1.5 py-0.5 rounded-[2px] bg-[var(--studio-danger-bg)] border border-[var(--studio-danger-border)] text-[var(--studio-danger-ink)] text-[10px] font-semibold tabular-nums shrink-0">
                    {missingRequiredCount}
                  </span>
                )}
              </button>
            );
          })}
        </nav>

        <div className="min-w-0">{renderActiveSection()}</div>
      </div>
    </div>
  );
};
