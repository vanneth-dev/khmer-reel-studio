import axios from "axios";
import React, { useCallback, useEffect, useState } from "react";
import { useNavigate } from "react-router-dom";
import {
  ArrowRight,
  Bot,
  CheckCircle2,
  ChevronDown,
  ChevronUp,
  Download,
  Eye,
  EyeOff,
  FileCode2,
  Lock,
  Plus,
  Power,
  RefreshCw,
  RotateCw,
  Save,
  Settings,
  ShieldCheck,
  Sparkles,
  Trash2,
  Wand2,
} from "lucide-react";
import { useI18n } from "../../shared/i18n/I18nContext";
import { extractErrorMessage } from "../../shared/types/studio";
import { FriendlyErrorBanner } from "../../shared/components/FriendlyErrorBanner";
import { SkillRequirementsPanel } from "../../shared/components/SkillRequirementsPanel";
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
import {
  showErrorAlert,
  showSuccessToast,
  studioSwal,
} from "../../shared/utils/swal";
import type { LocalAgentOption } from "../../shared/types/studio";

const VOICE_OPTIONS = [
  { id: "Charon", label: "Charon (Default · Native Phnom Penh Male · Gemini 3.8)" },
  { id: "Kore", label: "Kore (Native Khmer Female · Gemini 3.8)" },
  { id: "km-KH-PisethNeural", label: "Piseth (Native Khmer Male — Free Edge Backup)" },
  { id: "km-KH-SreymomNeural", label: "Sreymom (Native Khmer Female — Free Edge Backup)" },
  { id: "Gemini-Desktop-Listen", label: "Gemini Desktop App TTS (Web Session — No API Key)" },
];

const STYLE_OPTIONS = [
  { id: "charon-first-take", label: "Phnom Penh Brother (Default)" },
  { id: "edge-clean-khmer", label: "Clean Natural Khmer (No API Key)" },
  { id: "khmer-phnom-penh-charon-funny", label: "Khmer Comedy Bro" },
  { id: "english-tutorial", label: "English Tech Tutorial" },
];

const TIMEZONE_OPTIONS = [
  { id: "Asia/Phnom_Penh", label: "Cambodia — Phnom Penh (UTC+7)" },
  { id: "Asia/Singapore", label: "Singapore (UTC+8)" },
  { id: "UTC", label: "UTC (Universal Time)" },
];

interface SettingsPageProps {
  onOpenWizard?: () => void;
}

export const SettingsPage: React.FC<SettingsPageProps> = ({ onOpenWizard }) => {
  const navigate = useNavigate();
  const { t } = useI18n();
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
  const [testResult, setTestResult] = useState<{ target: string; ok: boolean; message: string; detail?: string } | null>(null);
  const [updateInfo, setUpdateInfo] = useState<UpdateInfo | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);
  const [showSecrets, setShowSecrets] = useState(false);
  const [form, setForm] = useState<Record<string, string>>({});
  const [envOpen, setEnvOpen] = useState(false);
  const [envLoading, setEnvLoading] = useState(false);
  const [envSaving, setEnvSaving] = useState(false);
  const [envPath, setEnvPath] = useState("");
  const [envExists, setEnvExists] = useState(false);
  const [envContent, setEnvContent] = useState("");
  const [envExample, setEnvExample] = useState("");
  const [localAgentCatalog, setLocalAgentCatalog] = useState<LocalAgentOption[]>([]);
  const [hasScannedAgents, setHasScannedAgents] = useState(false);
  const [scanningAgents, setScanningAgents] = useState(false);
  const [savingAgentList, setSavingAgentList] = useState(false);
  const [showAvailableAgents, setShowAvailableAgents] = useState(false);

  const loadSettings = useCallback(async () => {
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

  const enabledAgentIds = (form.local_ai_agents_enabled || "")
    .split(",")
    .map((s) => s.trim())
    .filter(Boolean);

  const handleScanLocalAgents = async () => {
    setScanningAgents(true);
    setError(null);
    try {
      const res = await scanLocalAgents();
      const catalog = res.agents || [];
      setLocalAgentCatalog(catalog);
      setHasScannedAgents(true);
      const cliDetected = catalog.filter(
        (a) => a.installed && a.category !== "local_llm" && a.supportsVideo !== false,
      ).length;
      setNotice(
        cliDetected > 0
          ? `Found ${cliDetected} local agentic CLI${cliDetected === 1 ? "" : "s"} on this PC. Click + Add on any agent you want to connect.`
          : "No local agentic CLIs found on this PC. Gemini Web Session remains ready by default.",
      );
    } catch (err) {
      const msg = extractErrorMessage(err);
      if (msg.toLowerCase().includes("404") || msg.toLowerCase().includes("not found")) {
        setError("Local agent scanner endpoint not active on the running server yet — please restart Khmer Reel Studio so the latest binary runs on :8787, then click Reload / Scan.");
      } else {
        setError(msg);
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
      nextValues.local_ai_agent = nextSet.size > 0 ? Array.from(nextSet)[0] : "auto";
    }
    try {
      const res = await saveAppSettings({ values: nextValues });
      setData(res);
      setForm(res.values || nextValues);
      setNotice(add ? `Added ${agentId} to this PC's connected local agents.` : `Removed ${agentId} from connected local agents.`);
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setSavingAgentList(false);
    }
  };

  useEffect(() => {
    void loadSettings();
  }, [loadSettings]);

  const setField = (key: string, value: string) => {
    setForm((prev) => ({ ...prev, [key]: value }));
  };

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaving(true);
    setError(null);
    setNotice(null);
    try {
      const res = await saveAppSettings({ values: form });
      setData(res);
      setForm(res.values || {});
      setNotice(
        "Settings saved locally to SQLite (secrets encrypted with AES-256-GCM). Changes are active immediately.",
      );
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
      setNotice(`Cleared ${label} from local encrypted storage.`);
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
      setNotice(
        nextEnabled
          ? "Auto-Start enabled! Khmer Reel Studio will start automatically whenever you turn on your computer."
          : "Auto-Start turned off. You can still launch anytime by double-clicking Start Khmer Reel Studio.",
      );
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
          if (!silent) setError(res.error);
        } else if (res.update.updateAvailable) {
          const label =
            res.update.mode === "git"
              ? `${res.update.behindCount || 1} new update(s) (${res.update.latestVersion}) found — auto-updating & restarting...`
              : `Update ${res.update.latestVersion} found — auto-installing & restarting...`;
          setNotice(label);
          void handleApplyUpdate(false);
        } else if (!silent) {
          setNotice(`You are up to date (${res.update.currentVersion}).`);
        }
      } catch (err) {
        if (!silent) setError(extractErrorMessage(err));
      } finally {
        setCheckingUpdate(false);
      }
    },
    [handleApplyUpdate],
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
        if (res.settings) setData(res.settings);
        setNotice("FFmpeg installed automatically and ready to render videos.");
      }
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setInstallingFfmpeg(false);
    }
  };

  const handleTestConnection = async (target: "gemini_api_key" | "facebook" | "youtube") => {
    setTestingTarget(target);
    setTestResult(null);
    setError(null);
    try {
      const res = await testSettingsConnection(target, form);
      setTestResult({ target, ok: res.ok, message: res.message, detail: res.detail });
    } catch (err) {
      setTestResult({ target, ok: false, message: extractErrorMessage(err) });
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
      setNotice(
        `Saved raw .env to ${res.path} and applied ${res.appliedCount} variable${res.appliedCount === 1 ? "" : "s"} immediately.`,
      );
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setEnvSaving(false);
    }
  };

  const readiness = data?.readiness;
  const autostart = data?.autostart;
  const platformName =
    autostart?.platform === "darwin"
      ? "macOS"
      : autostart?.platform === "windows"
        ? "Windows"
        : autostart?.platform === "linux"
          ? "Linux"
          : "Desktop";

  const backgroundStatus = data?.backgroundRunning;
  const bgEnabled = backgroundStatus?.enabled ?? Boolean(autostart?.enabled);
  const autoStartEnabled =
    backgroundStatus?.autoStartEnabled ?? Boolean(autostart?.enabled);
  const autopilotEnabled = Boolean(backgroundStatus?.autopilotEnabled);

  const getBackgroundButtonLabel = (): string => {
    if (togglingBackground) {
      return t("settings.bgUpdating");
    }
    if (bgEnabled) {
      return t("settings.bgTurnOff");
    }
    return t("settings.bgTurnOn");
  };

  const getAutoStartInlineLabel = (): string => {
    if (togglingAutoStart) {
      return t("settings.bgUpdating");
    }
    if (autoStartEnabled) {
      return t("settings.bgToggleAutoStartOff");
    }
    return t("settings.bgToggleAutoStartOn");
  };

  return (
    <div
      className="space-y-4"
      style={{ fontFamily: "'Kantumruy Pro', 'Inter', sans-serif" }}
    >
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 className="text-base font-semibold tracking-tight text-[var(--studio-ink)] flex items-center gap-2">
            <Settings className="h-4 w-4 text-[var(--studio-primary)]" />
            Studio Settings & Easy Setup
          </h2>
          <p className="text-xs text-[var(--studio-muted)] mt-0.5">
            Configure everything visually — no Docker, no .env files, no Chrome extension, and no terminal commands needed.
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          {onOpenWizard && (
            <button
              type="button"
              onClick={onOpenWizard}
              className="h-8 inline-flex items-center gap-1.5 px-3 text-xs font-medium rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white transition-colors"
            >
              <Wand2 className="h-3.5 w-3.5" />
              <span className="khmer-safe">{t("nav.setupGuide")}</span>
            </button>
          )}
          <button
            type="button"
            onClick={() => void loadSettings()}
            disabled={loading}
            className="h-8 inline-flex items-center gap-1.5 px-3 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-[var(--studio-surface)] hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)]"
          >
            <RefreshCw className={`h-3.5 w-3.5 ${loading ? "animate-spin" : ""}`} />
            Re-Check System
          </button>
        </div>
      </div>

      {error && (
        <FriendlyErrorBanner error={error} onDismiss={() => setError(null)} />
      )}

      {notice && (
        <div className="p-2.5 rounded-[3px] bg-[var(--studio-indigo-soft)] border border-[var(--studio-indigo-border)] text-xs text-[var(--studio-indigo-ink)]">
          {notice}
        </div>
      )}

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-3">
        <div className="studio-card p-3.5 border-[var(--studio-indigo-border)] bg-[var(--studio-indigo-soft)]/50 space-y-3">
          <div className="flex flex-wrap items-start justify-between gap-2">
            <div className="space-y-1 min-w-0">
              <div className="text-xs font-semibold text-[var(--studio-indigo-ink)] flex flex-wrap items-center gap-1.5 khmer-safe">
                <Power className="h-3.5 w-3.5 text-[var(--studio-primary)] shrink-0" />
                <span>{t("settings.bgTitle")}</span>
                <span className="font-normal text-[11px] text-[var(--studio-muted)]">
                  ({platformName})
                </span>
              </div>
              <p className="text-[11px] text-[var(--studio-secondary)] leading-relaxed khmer-safe">
                {t("settings.bgSubtitle")}
              </p>
            </div>

            <button
              type="button"
              disabled={togglingBackground}
              onClick={() => void handleToggleBackgroundRunning()}
              className={
                bgEnabled
                  ? "h-8 inline-flex items-center gap-1.5 px-3 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] disabled:opacity-50 transition-colors khmer-safe shrink-0"
                  : "h-8 inline-flex items-center gap-1.5 px-3 text-xs font-medium rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white disabled:opacity-50 transition-colors khmer-safe shrink-0"
              }
            >
              <Power className="h-3.5 w-3.5 shrink-0" />
              {getBackgroundButtonLabel()}
            </button>
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-3 gap-2">
            <div className="rounded-[3px] border border-[var(--studio-border)] bg-white px-2.5 py-2 flex items-center justify-between gap-2">
              <span className="text-[11px] text-[var(--studio-muted)] khmer-safe">
                {t("settings.bgModeLabel")}
              </span>
              <span
                className={
                  bgEnabled
                    ? "inline-flex items-center gap-1 px-1.5 py-0.5 rounded-[2px] bg-[var(--studio-success-bg)] border border-[var(--studio-success-border)] text-[var(--studio-success-ink)] text-[10px] font-semibold"
                    : "inline-flex items-center gap-1 px-1.5 py-0.5 rounded-[2px] bg-[var(--studio-surface-subtle)] border border-[var(--studio-border)] text-[var(--studio-secondary)] text-[10px] font-semibold"
                }
              >
                <span
                  className={
                    bgEnabled
                      ? "h-1.5 w-1.5 rounded-full bg-[#16A34A]"
                      : "h-1.5 w-1.5 rounded-full bg-[#64748B]"
                  }
                />
                {bgEnabled ? t("settings.bgOn") : t("settings.bgOff")}
              </span>
            </div>

            <div className="rounded-[3px] border border-[var(--studio-border)] bg-white px-2.5 py-2 flex items-center justify-between gap-2">
              <div className="min-w-0">
                <span className="block text-[11px] text-[var(--studio-muted)] truncate khmer-safe">
                  {t("settings.bgAutoStartLabel")}
                </span>
                <span className="inline-flex items-center gap-1 text-[10px] font-semibold text-[var(--studio-ink)]">
                  <span
                    className={
                      autoStartEnabled
                        ? "h-1.5 w-1.5 rounded-full bg-[#16A34A]"
                        : "h-1.5 w-1.5 rounded-full bg-[#64748B]"
                    }
                  />
                  {autoStartEnabled ? t("settings.bgOn") : t("settings.bgOff")}
                </span>
              </div>
              <button
                type="button"
                disabled={togglingAutoStart || !autostart?.supported}
                onClick={() => void handleToggleAutoStart()}
                className="h-6 px-2 rounded-[2px] border border-[var(--studio-border-strong)] bg-[var(--studio-surface-subtle)] hover:bg-white text-[10px] font-medium text-[var(--studio-ink)] disabled:opacity-50 shrink-0 khmer-safe"
              >
                {getAutoStartInlineLabel()}
              </button>
            </div>

            <div className="rounded-[3px] border border-[var(--studio-border)] bg-white px-2.5 py-2 flex items-center justify-between gap-2">
              <div className="min-w-0">
                <span className="block text-[11px] text-[var(--studio-muted)] truncate khmer-safe">
                  {t("settings.bgAutopilotLabel")}
                </span>
                <span className="inline-flex items-center gap-1 text-[10px] font-semibold text-[var(--studio-ink)]">
                  <span
                    className={
                      autopilotEnabled
                        ? "h-1.5 w-1.5 rounded-full bg-[#16A34A]"
                        : "h-1.5 w-1.5 rounded-full bg-[#64748B]"
                    }
                  />
                  {autopilotEnabled
                    ? t("settings.bgAutopilotRunning")
                    : t("settings.bgAutopilotPaused")}
                </span>
              </div>
              <button
                type="button"
                onClick={() => navigate("/automation")}
                className="h-6 inline-flex items-center gap-1 px-2 rounded-[2px] border border-[var(--studio-indigo-border)] bg-[var(--studio-indigo-soft)] hover:bg-white text-[10px] font-medium text-[var(--studio-indigo-ink)] shrink-0 khmer-safe"
              >
                <span>{t("settings.bgOpenAutopilot")}</span>
                <ArrowRight className="h-2.5 w-2.5" />
              </button>
            </div>
          </div>
        </div>

        <div className="studio-card p-3.5 flex flex-wrap items-center justify-between gap-3">
          <div className="space-y-1">
            <div className="text-xs font-semibold text-[var(--studio-ink)] flex items-center gap-1.5">
              <Download className="h-3.5 w-3.5 text-[var(--studio-primary)]" />
              Desktop Auto-Update
              <span className="text-[11px] font-mono font-normal text-[var(--studio-muted)]">
                ({data?.appVersion || "v1.0.0"})
              </span>
              <span className="inline-flex items-center gap-1 px-1.5 py-0.5 rounded-[2px] bg-[#DCFCE7] text-[#15803D] text-[10px] font-semibold">
                <span className="h-1.5 w-1.5 rounded-full bg-[#16A34A]" />
                Auto ON
              </span>
            </div>
            <p className="text-[11px] text-[var(--studio-secondary)]">
              {applyingUpdate
                ? "New update detected — automatically backing up, rebuilding, and restarting..."
                : updateInfo?.updateAvailable
                  ? updateInfo.mode === "git"
                    ? `${updateInfo.behindCount || 1} new commit(s) (${updateInfo.latestVersion}) — auto-updating now.`
                    : `New version ${updateInfo.latestVersion} — auto-installing now.`
                  : updateInfo?.mode === "git"
                    ? `Up to date with Git (${updateInfo.currentVersion}) — automatically pulls, rebuilds, and restarts when new updates arrive.`
                    : "Automatically checks, backs up your data, updates, and restarts in the background."}
            </p>
          </div>

          <div className="flex flex-wrap items-center gap-2">
            <button
              type="button"
              disabled={checkingUpdate || applyingUpdate || restartingApp}
              onClick={() => void handleCheckUpdate(false)}
              className="h-8 inline-flex items-center gap-1.5 px-3 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] disabled:opacity-50"
            >
              <RefreshCw
                className={`h-3.5 w-3.5 ${checkingUpdate || applyingUpdate ? "animate-spin" : ""}`}
              />
              {applyingUpdate
                ? "Auto-Updating..."
                : checkingUpdate
                  ? "Checking..."
                  : "Check Updates"}
            </button>

            <button
              type="button"
              disabled={restartingApp || applyingUpdate}
              onClick={() => void handleRestartApp()}
              className="h-8 inline-flex items-center gap-1.5 px-3 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] disabled:opacity-50 khmer-safe"
            >
              <RotateCw
                className={`h-3.5 w-3.5 ${restartingApp ? "animate-spin" : ""}`}
              />
              {restartingApp ? t("settings.restarting") : t("settings.restartApp")}
            </button>
          </div>
        </div>
      </div>

      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3">
        <div className="studio-card p-3 space-y-1">
          <div className="text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
            Local Storage Security
          </div>
          <div className="flex items-center gap-2 text-xs font-semibold text-[var(--studio-ink)]">
            <span className="h-2 w-2 rounded-full bg-[#16A34A]" />
            AES-256-GCM Encrypted
          </div>
          <div className="text-[11px] text-[var(--studio-muted)]">
            Stored in studio/studio.db on your PC only
          </div>
        </div>

        <div className="studio-card p-3 space-y-1">
          <div className="text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
            AI Browser Engine
          </div>
          <div className="flex items-center gap-2 text-xs font-semibold text-[var(--studio-ink)]">
            <span
              className={`h-2 w-2 rounded-full ${
                readiness?.obscuraReady || readiness?.browserReady
                  ? "bg-[#16A34A]"
                  : "bg-[#D97706]"
              }`}
            />
            {readiness?.obscuraReady
              ? "Obscura Fast Engine Ready"
              : readiness?.browserReady
                ? "Chrome Desktop Ready"
                : "Not Detected Yet"}
          </div>
          <div className="text-[11px] text-[var(--studio-muted)] truncate">
            {readiness?.obscuraReady
              ? readiness.obscuraPath
              : readiness?.browserPath || "Install Google Chrome to enable 1-click sign-in"}
          </div>
        </div>

        <div className="studio-card p-3 space-y-1">
          <div className="text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
            Gemini Account
          </div>
          <div className="flex items-center justify-between gap-2">
            <div className="flex items-center gap-2 text-xs font-semibold text-[var(--studio-ink)]">
              <span
                className={`h-2 w-2 rounded-full ${
                  readiness?.geminiReady ? "bg-[#16A34A]" : "bg-[#64748B]"
                }`}
              />
              {readiness?.geminiReady
                ? `${readiness.geminiHealthyCount} Connected`
                : "Not Connected"}
            </div>
            <button
              type="button"
              onClick={() => navigate("/gemini-auth")}
              className="text-[11px] font-medium text-[var(--studio-primary)] hover:underline"
            >
              1-Click Sign In →
            </button>
          </div>
          <div className="text-[11px] text-[var(--studio-muted)]">
            Powers AI Research, Voice TTS & Video (no API key)
          </div>
        </div>

        <div className="studio-card p-3 space-y-1">
          <div className="text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
            Video Render Engine
          </div>
          <div className="flex items-center justify-between gap-2">
            <div className="flex items-center gap-2 text-xs font-semibold text-[var(--studio-ink)]">
              <span
                className={`h-2 w-2 rounded-full ${
                  readiness?.ffmpegReady ? "bg-[#16A34A]" : "bg-[#DC2626]"
                }`}
              />
              {readiness?.ffmpegReady ? "FFmpeg Ready" : "FFmpeg Missing"}
            </div>
            {!readiness?.ffmpegReady && (
              <button
                type="button"
                disabled={installingFfmpeg}
                onClick={() => void handleInstallFfmpeg()}
                className="text-[11px] font-medium text-[var(--studio-primary)] hover:underline disabled:opacity-50"
              >
                {installingFfmpeg ? "Installing..." : "Auto-Install →"}
              </button>
            )}
          </div>
          <div className="text-[11px] text-[var(--studio-muted)]">
            {readiness?.inDocker
              ? "Running in Docker mode"
              : "Running natively on your computer"}
          </div>
        </div>
      </div>

      <div className="studio-card p-4">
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

      <form onSubmit={handleSave} className="space-y-4">
        <div className="studio-card p-4 space-y-3">
          <div className="flex items-center gap-2 text-xs font-semibold text-[var(--studio-ink)] border-b border-[var(--studio-border)] pb-2">
            <Sparkles className="h-3.5 w-3.5 text-[var(--studio-primary)]" />
            1. Studio Preferences (No Coding Needed)
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
            <label className="block">
              <span className="text-xs font-medium text-[var(--studio-secondary)]">
                Studio Name
              </span>
              <input
                type="text"
                value={form.studio_name ?? "Khmer Reel Studio"}
                onChange={(e) => setField("studio_name", e.target.value)}
                className="mt-1 w-full h-8 px-2.5 text-xs rounded-[3px] border border-[var(--studio-border)] bg-white focus:outline-none focus:border-[var(--studio-primary)]"
              />
            </label>

            <label className="block">
              <span className="text-xs font-medium text-[var(--studio-secondary)]">
                Local Timezone
              </span>
              <select
                value={form.timezone ?? "Asia/Phnom_Penh"}
                onChange={(e) => setField("timezone", e.target.value)}
                className="mt-1 w-full h-8 px-2.5 text-xs rounded-[3px] border border-[var(--studio-border)] bg-white focus:outline-none focus:border-[var(--studio-primary)]"
              >
                {TIMEZONE_OPTIONS.map((tz) => (
                  <option key={tz.id} value={tz.id}>
                    {tz.label}
                  </option>
                ))}
              </select>
            </label>

            <label className="block">
              <span className="text-xs font-medium text-[var(--studio-secondary)]">
                Default Voice
              </span>
              <select
                value={form.default_voice ?? "Charon"}
                onChange={(e) => setField("default_voice", e.target.value)}
                className="mt-1 w-full h-8 px-2.5 text-xs rounded-[3px] border border-[var(--studio-border)] bg-white focus:outline-none focus:border-[var(--studio-primary)]"
              >
                {VOICE_OPTIONS.map((v) => (
                  <option key={v.id} value={v.id}>
                    {v.label}
                  </option>
                ))}
              </select>
            </label>

            <label className="block">
              <span className="text-xs font-medium text-[var(--studio-secondary)]">
                Default Speaking Style
              </span>
              <select
                value={form.default_style ?? "charon-first-take"}
                onChange={(e) => setField("default_style", e.target.value)}
                className="mt-1 w-full h-8 px-2.5 text-xs rounded-[3px] border border-[var(--studio-border)] bg-white focus:outline-none focus:border-[var(--studio-primary)]"
              >
                {STYLE_OPTIONS.map((s) => (
                  <option key={s.id} value={s.id}>
                    {s.label}
                  </option>
                ))}
              </select>
            </label>
          </div>
        </div>

        <div className="studio-card p-4 space-y-3">
          {(() => {
            const agenticCatalog = localAgentCatalog.filter(
              (a) => a.category !== "local_llm" && a.supportsVideo !== false,
            );
            const detectedOnPC = agenticCatalog.filter((a) => a.installed);
            const notInstalledOnPC = agenticCatalog.filter((a) => !a.installed);
            const addedAgents = enabledAgentIds.map((id) => {
              const found = agenticCatalog.find((a) => a.id === id);
              return (
                found || {
                  id,
                  label: id,
                  installed: true,
                  supportsVideo: true,
                }
              );
            });

            return (
              <>
                <div className="flex flex-wrap items-center justify-between gap-2 border-b border-[var(--studio-border)] pb-2">
                  <div className="flex items-center gap-2 text-xs font-semibold text-[var(--studio-ink)]">
                    <Bot className="h-3.5 w-3.5 text-[var(--studio-primary)]" />
                    2. Local Agentic AI (Optional)
                    <span className="inline-flex items-center gap-1 px-1.5 py-0.5 rounded-[2px] bg-[var(--studio-indigo-soft)] text-[var(--studio-indigo-ink)] text-[10px] font-semibold">
                      {addedAgents.length} Added
                    </span>
                  </div>
                  <button
                    type="button"
                    disabled={scanningAgents}
                    onClick={() => void handleScanLocalAgents()}
                    className="h-7 inline-flex items-center gap-1.5 px-2.5 text-[11px] font-medium rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white disabled:opacity-50"
                  >
                    <RefreshCw className={`h-3 w-3 ${scanningAgents ? "animate-spin" : ""}`} />
                    {scanningAgents ? "Scanning PC..." : "Reload / Scan"}
                  </button>
                </div>

                <p className="text-[11px] text-[var(--studio-muted)]">
                  Optional — click <span className="font-semibold text-[var(--studio-ink)]">Reload / Scan</span> to check local agentic CLIs installed on this PC (Claude Code, Codex, Antigravity <span className="font-mono">agy</span>, Copilot, Gemini CLI, OpenCode, Cursor, Aider, Goose, Qwen, Kiro), then click <span className="font-semibold text-[var(--studio-ink)]">+ Add</span> to connect only the ones you want.
                </p>

                {addedAgents.length > 0 && (
                  <div className="space-y-2">
                    <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
                      <label className="block">
                        <span className="text-xs font-medium text-[var(--studio-secondary)]">
                          Default Local Agent
                        </span>
                        <select
                          value={form.local_ai_agent ?? "auto"}
                          onChange={(e) => setField("local_ai_agent", e.target.value)}
                          className="mt-1 w-full h-8 px-2.5 text-xs rounded-[3px] border border-[var(--studio-border)] bg-white focus:outline-none focus:border-[var(--studio-primary)]"
                        >
                          <option value="auto">Auto (First Added Agent)</option>
                          <option value="gemini-web">Gemini Web Session Only</option>
                          {addedAgents.map((a) => (
                            <option key={a.id} value={a.id}>
                              {a.label}
                            </option>
                          ))}
                        </select>
                      </label>
                    </div>

                    <div className="space-y-1.5">
                      <div className="text-[11px] font-medium text-[var(--studio-secondary)]">
                        Added Local Agents
                      </div>
                      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-2">
                        {addedAgents.map((a) => (
                          <div
                            key={a.id}
                            className="p-2.5 rounded-[3px] border border-emerald-200 bg-emerald-50/40 space-y-1"
                          >
                            <div className="flex items-center justify-between gap-1.5">
                              <span className="inline-flex items-center gap-1.5 text-xs font-semibold text-[var(--studio-ink)] truncate">
                                <span className="h-2 w-2 rounded-full bg-[#16A34A] shrink-0" />
                                {a.label}
                              </span>
                              <button
                                type="button"
                                disabled={savingAgentList}
                                onClick={() => void handleToggleAddedAgent(a.id, false)}
                                className="text-[10px] font-medium text-[var(--studio-danger-ink)] hover:underline shrink-0 disabled:opacity-50"
                              >
                                Remove
                              </button>
                            </div>
                            {a.path && (
                              <div className="text-[10px] font-mono text-[var(--studio-muted)] truncate" title={a.path}>
                                {a.path}
                              </div>
                            )}
                          </div>
                        ))}
                      </div>
                    </div>
                  </div>
                )}

                {hasScannedAgents || detectedOnPC.length > 0 ? (
                  <div className="space-y-1.5">
                    <div className="text-[11px] font-medium text-[var(--studio-secondary)]">
                      Found on This PC ({detectedOnPC.length})
                    </div>
                    {detectedOnPC.length > 0 ? (
                      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-2">
                        {detectedOnPC.map((a) => {
                          const isAdded = enabledAgentIds.includes(a.id);
                          return (
                            <div
                              key={a.id}
                              className="p-2.5 rounded-[3px] border border-[var(--studio-border)] bg-white space-y-1.5"
                            >
                              <div className="flex items-center justify-between gap-1.5">
                                <span className="text-xs font-semibold text-[var(--studio-ink)] truncate">
                                  {a.label}
                                </span>
                                {isAdded ? (
                                  <span className="px-1.5 py-0.5 rounded-[2px] bg-emerald-50 border border-emerald-200 text-[10px] font-medium text-emerald-700 shrink-0">
                                    Added ✓
                                  </span>
                                ) : (
                                  <button
                                    type="button"
                                    disabled={savingAgentList}
                                    onClick={() => void handleToggleAddedAgent(a.id, true)}
                                    className="h-6 inline-flex items-center gap-1 px-2 rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white text-[10px] font-medium shrink-0 disabled:opacity-50"
                                  >
                                    <Plus className="h-3 w-3" />
                                    Add
                                  </button>
                                )}
                              </div>
                              <div className="text-[10px] font-mono text-[var(--studio-muted)] truncate" title={a.path}>
                                {a.path}
                              </div>
                            </div>
                          );
                        })}
                      </div>
                    ) : (
                      <div className="p-2.5 rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] text-[11px] text-[var(--studio-secondary)]">
                        No local agentic CLIs found on this PC. Gemini Web Session works without any local CLI.
                      </div>
                    )}
                  </div>
                ) : (
                  <div className="p-2.5 rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] text-[11px] text-[var(--studio-secondary)]">
                    Click <span className="font-semibold text-[var(--studio-ink)]">Reload / Scan</span> to detect local agentic CLIs installed on this PC, then click <span className="font-semibold text-[var(--studio-ink)]">+ Add</span>.
                  </div>
                )}

                {notInstalledOnPC.length > 0 && (
                  <div className="pt-1">
                    <button
                      type="button"
                      onClick={() => setShowAvailableAgents((v) => !v)}
                      className="inline-flex items-center gap-1 text-[11px] font-medium text-[var(--studio-primary)] hover:underline"
                    >
                      {showAvailableAgents ? (
                        <ChevronUp className="h-3.5 w-3.5" />
                      ) : (
                        <ChevronDown className="h-3.5 w-3.5" />
                      )}
                      {showAvailableAgents
                        ? "Hide Supported Local Agents"
                        : `Show ${notInstalledOnPC.length} More Supported Local Agentic CLIs (Claude Code, Codex, agy, Copilot...)`}
                    </button>
                    {showAvailableAgents && (
                      <div className="mt-2 grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-2">
                        {notInstalledOnPC.map((a) => (
                          <div
                            key={a.id}
                            className="p-2 rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]/60 space-y-1"
                          >
                            <div className="text-xs font-medium text-[var(--studio-ink)] truncate">
                              {a.label}
                            </div>
                            <div className="text-[10px] text-[var(--studio-muted)]">
                              {a.description}
                            </div>
                            {a.installHint && (
                              <div className="text-[10px] font-mono text-[var(--studio-secondary)] bg-white px-1.5 py-0.5 rounded-[2px] border border-[var(--studio-border)] truncate" title={a.installHint}>
                                {a.installHint}
                              </div>
                            )}
                          </div>
                        ))}
                      </div>
                    )}
                  </div>
                )}
              </>
            );
          })()}
        </div>

        <div className="studio-card p-4 space-y-3">
          <div className="flex flex-wrap items-center justify-between gap-2 border-b border-[var(--studio-border)] pb-2">
            <div className="flex items-center gap-2 text-xs font-semibold text-[var(--studio-ink)]">
              <Lock className="h-3.5 w-3.5 text-[var(--studio-primary)]" />
              3. Optional Publishing & Backup Keys (Encrypted Locally on Your PC)
            </div>
            <button
              type="button"
              onClick={() => setShowSecrets((v) => !v)}
              className="h-7 inline-flex items-center gap-1 px-2 text-[11px] font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-[var(--studio-ink)]"
            >
              {showSecrets ? <EyeOff className="h-3 w-3" /> : <Eye className="h-3 w-3" />}
              {showSecrets ? "Hide Input" : "Show Input"}
            </button>
          </div>

          <div className="flex flex-wrap items-center justify-between gap-2">
            <p className="text-[11px] text-[var(--studio-muted)]">
              Leave all of these blank unless you want auto-posting to Facebook / YouTube or an optional Gemini API backup key.
            </p>
            <div className="flex flex-wrap items-center gap-1.5">
              {(["facebook", "youtube", "gemini_api_key"] as const).map((target) => (
                <button
                  key={target}
                  type="button"
                  disabled={testingTarget === target}
                  onClick={() => void handleTestConnection(target)}
                  className="h-7 inline-flex items-center gap-1 px-2 text-[11px] font-medium rounded-[2px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] disabled:opacity-50"
                >
                  <CheckCircle2 className="h-3 w-3 text-[var(--studio-primary)]" />
                  {testingTarget === target
                    ? "Testing..."
                    : target === "facebook"
                      ? "Test Facebook"
                      : target === "youtube"
                        ? "Test YouTube"
                        : "Test Gemini Key"}
                </button>
              ))}
            </div>
          </div>

          {testResult && (
            <div
              className={`p-2.5 rounded-[3px] border text-xs ${
                testResult.ok
                  ? "bg-emerald-50 border-emerald-200 text-emerald-800"
                  : "bg-amber-50 border-amber-200 text-amber-900"
              }`}
            >
              <div className="font-medium">{testResult.message}</div>
              {testResult.detail && (
                <div className="mt-1 font-mono text-[11px] opacity-80 break-all">{testResult.detail}</div>
              )}
            </div>
          )}

          <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
            {[
              {
                key: "facebook_page_id",
                label: "Facebook Page ID",
                secret: false,
                placeholder: "Optional — e.g. 123456789012345",
              },
              {
                key: "facebook_page_token",
                label: "Facebook Page Access Token",
                secret: true,
                placeholder: "Leave blank to keep existing token",
              },
              {
                key: "youtube_client_id",
                label: "YouTube OAuth Client ID",
                secret: false,
                placeholder: "Optional — for auto-uploading Shorts",
              },
              {
                key: "youtube_client_secret",
                label: "YouTube OAuth Client Secret",
                secret: true,
                placeholder: "Leave blank to keep existing secret",
              },
              {
                key: "youtube_refresh_token",
                label: "YouTube Refresh Token",
                secret: true,
                placeholder: "Leave blank to keep existing token",
              },
              {
                key: "gemini_api_key",
                label: "Gemini API Key (Optional Backup)",
                secret: true,
                placeholder: "Not needed when using Gemini Desktop Auth",
              },
            ].map((field) => {
              const isSet = field.secret && Boolean(data?.secretsSet?.[field.key]);
              const masked = field.secret ? data?.maskedSecrets?.[field.key] : "";
              return (
                <div key={field.key} className="space-y-1">
                  <div className="flex items-center justify-between gap-2">
                    <span className="text-xs font-medium text-[var(--studio-secondary)]">
                      {field.label}
                    </span>
                    {isSet && (
                      <span className="inline-flex items-center gap-1.5 text-[10px] font-mono text-[#15803D]">
                        <CheckCircle2 className="h-3 w-3" />
                        Saved ({masked})
                        <button
                          type="button"
                          onClick={() => void handleClearSecret(field.key, field.label)}
                          className="text-[var(--studio-danger-ink)] hover:underline ml-1"
                          title="Clear saved secret"
                        >
                          <Trash2 className="h-3 w-3" />
                        </button>
                      </span>
                    )}
                  </div>
                  <input
                    type={field.secret && !showSecrets ? "password" : "text"}
                    value={form[field.key] ?? ""}
                    onChange={(e) => setField(field.key, e.target.value)}
                    placeholder={field.placeholder}
                    className="w-full h-8 px-2.5 text-xs font-mono rounded-[3px] border border-[var(--studio-border)] bg-white focus:outline-none focus:border-[var(--studio-primary)]"
                  />
                </div>
              );
            })}
          </div>
        </div>

        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex items-center gap-1.5 text-[11px] text-[var(--studio-muted)]">
            <ShieldCheck className="h-3.5 w-3.5 text-[#16A34A]" />
            No Docker, no .env, no Chrome extension — double-click Start Khmer Reel Studio to run natively.
          </div>

          <button
            type="submit"
            disabled={saving}
            className="h-8 inline-flex items-center gap-1.5 px-4 text-xs font-medium rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white disabled:opacity-50"
          >
            <Save className="h-3.5 w-3.5" />
            {saving ? "Saving..." : "Save Settings"}
          </button>
        </div>
      </form>

      <div className="studio-card p-4 space-y-3">
        <div className="flex flex-wrap items-center justify-between gap-2 border-b border-[var(--studio-border)] pb-2">
          <div className="flex items-center gap-2 text-xs font-semibold text-[var(--studio-ink)]">
            <FileCode2 className="h-3.5 w-3.5 text-[var(--studio-primary)]" />
            4. Raw .env Editor (Advanced)
          </div>
          <div className="flex flex-wrap items-center gap-1.5">
            {!envOpen ? (
              <button
                type="button"
                disabled={envLoading}
                onClick={() => void loadRawEnv()}
                className="h-7 inline-flex items-center gap-1.5 px-2.5 text-[11px] font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] disabled:opacity-50"
              >
                <Eye className="h-3 w-3" />
                {envLoading ? "Loading..." : "Load & Edit .env"}
              </button>
            ) : (
              <>
                <button
                  type="button"
                  disabled={envLoading}
                  onClick={() => void loadRawEnv()}
                  className="h-7 inline-flex items-center gap-1 px-2 text-[11px] font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] disabled:opacity-50"
                >
                  <RefreshCw className={`h-3 w-3 ${envLoading ? "animate-spin" : ""}`} />
                  Reload
                </button>
                {envExample && !envContent.trim() && (
                  <button
                    type="button"
                    onClick={() => setEnvContent(envExample)}
                    className="h-7 inline-flex items-center gap-1 px-2 text-[11px] font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)]"
                  >
                    Load .env.example
                  </button>
                )}
                <button
                  type="button"
                  onClick={() => setEnvOpen(false)}
                  className="h-7 inline-flex items-center gap-1 px-2 text-[11px] font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)]"
                >
                  <EyeOff className="h-3 w-3" />
                  Hide
                </button>
              </>
            )}
          </div>
        </div>

        <p className="text-[11px] text-[var(--studio-muted)]">
          Edit your workspace <span className="font-mono">.env</span> file directly from the app. Saved with <span className="font-mono">0600</span> permissions and applied immediately to the running studio.
        </p>

        {envOpen && (
          <div className="space-y-2.5">
            <div className="flex flex-wrap items-center justify-between gap-2 text-[11px] text-[var(--studio-muted)]">
              <span className="font-mono truncate" title={envPath}>
                {envPath || ".env"}
              </span>
              <span className="inline-flex items-center gap-1.5">
                <span
                  className={`h-2 w-2 rounded-full ${envExists ? "bg-[#16A34A]" : "bg-[#D97706]"}`}
                />
                {envExists ? "File exists" : "Not created yet — saving will create .env"}
              </span>
            </div>

            <textarea
              rows={14}
              spellCheck={false}
              value={envContent}
              onChange={(e) => setEnvContent(e.target.value)}
              placeholder={"# Paste or edit KEY=VALUE pairs here\nGEMINI_API_KEY=...\nFACEBOOK_PAGE_ID=..."}
              className="w-full p-3 text-xs font-mono leading-relaxed rounded-[3px] border border-[var(--studio-border)] bg-white focus:outline-none focus:border-[var(--studio-primary)]"
            />

            <div className="flex flex-wrap items-center justify-between gap-2">
              <span className="text-[11px] text-[var(--studio-muted)]">
                Lines starting with <span className="font-mono">#</span> are treated as comments. Never commit <span className="font-mono">.env</span> to Git.
              </span>
              <button
                type="button"
                disabled={envSaving}
                onClick={() => void handleSaveRawEnv()}
                className="h-8 inline-flex items-center gap-1.5 px-4 text-xs font-medium rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white disabled:opacity-50"
              >
                <Save className="h-3.5 w-3.5" />
                {envSaving ? "Saving .env..." : "Save .env"}
              </button>
            </div>
          </div>
        )}
      </div>
    </div>
  );
};
