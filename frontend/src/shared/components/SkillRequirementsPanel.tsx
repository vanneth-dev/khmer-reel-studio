import React, { useEffect, useRef, useState } from "react";
import {
  CheckCircle2,
  ChevronDown,
  ChevronUp,
  Download,
  Loader2,
  RefreshCw,
  ShieldCheck,
  Terminal,
  XCircle,
} from "lucide-react";
import { useI18n } from "../i18n/I18nContext";
import {
  cancelInstallJob,
  getInstallStatus,
  installAllSkillDeps,
  installSkillDep,
  type AppSettingsResponse,
  type InstallJobSnapshot,
  type SkillDependencyStatus,
} from "../../features/settings/api";
import { FriendlyErrorBanner } from "./FriendlyErrorBanner";

interface SkillRequirementsPanelProps {
  settings: AppSettingsResponse | null;
  loading?: boolean;
  compact?: boolean;
  showLocalStorageRow?: boolean;
  onRefresh: () => Promise<void>;
  onSettingsUpdated: (next: AppSettingsResponse) => void;
}

export const SkillRequirementsPanel: React.FC<SkillRequirementsPanelProps> = ({
  settings,
  loading = false,
  compact = false,
  showLocalStorageRow = false,
  onRefresh,
  onSettingsUpdated,
}) => {
  const { lang, t } = useI18n();
  const [activeJob, setActiveJob] = useState<InstallJobSnapshot | null>(null);
  const [starting, setStarting] = useState(false);
  const [showDetails, setShowDetails] = useState(false);
  const [notice, setNotice] = useState("");
  const [errorText, setErrorText] = useState("");
  const lastCompletedIdRef = useRef<string>("");

  const formatElapsed = (sec?: number): string => {
    const s = Math.max(0, Math.floor(sec ?? 0));
    const mm = String(Math.floor(s / 60)).padStart(2, "0");
    const ss = String(s % 60).padStart(2, "0");
    return `${mm}:${ss}`;
  };

  const getDetailsToggleLabel = (): string => {
    if (showDetails) {
      return lang === "km" ? "លាក់លម្អិត" : "Hide details";
    }
    return lang === "km" ? "បង្ហាញលម្អិត" : "Show details";
  };

  const getStageLabel = (stage?: string): string => {
    if (lang === "km") {
      switch (stage) {
        case "preparing":
          return "កំពុងរៀបចំ";
        case "downloading":
          return "កំពុងទាញយក";
        case "verifying":
          return "កំពុងផ្ទៀងផ្ទាត់";
        case "installing":
          return "កំពុងដំឡើង";
        case "retrying":
          return "កំពុងសាកល្បងម្ដងទៀត";
        default:
          return "កំពុងដំណើរការ";
      }
    }
    switch (stage) {
      case "preparing":
        return "Preparing";
      case "downloading":
        return "Downloading";
      case "verifying":
        return "Verifying";
      case "installing":
        return "Installing";
      case "retrying":
        return "Retrying";
      default:
        return "Processing";
    }
  };

  const skillDeps: SkillDependencyStatus[] = settings?.readiness?.skillDeps ?? [];
  const requiredDeps = skillDeps.filter((d) => d.category === "required");
  const recommendedDeps = skillDeps.filter((d) => d.category === "recommended");
  const missingRequiredDeps = requiredDeps.filter((d) => !d.ready);
  const missingAllDeps = skillDeps.filter((d) => !d.ready);

  const isRunning = starting || activeJob?.status === "running";

  // Auto-reconnect to any running background install on mount
  useEffect(() => {
    let mounted = true;
    void getInstallStatus()
      .then((res) => {
        if (!mounted || !res.job) return;
        if (res.job.status === "running") {
          setActiveJob(res.job);
        }
      })
      .catch(() => {});
    return () => {
      mounted = false;
    };
  }, []);

  // Poll live status every 1.2s while background smart installer is running
  useEffect(() => {
    if (activeJob?.status !== "running") return;
    let cancelled = false;

    const timer = window.setInterval(async () => {
      try {
        const res = await getInstallStatus();
        if (cancelled || !res.job) return;
        setActiveJob(res.job);
        if (res.settings) {
          onSettingsUpdated(res.settings);
        }
        if (res.job.status !== "running") {
          window.clearInterval(timer);
          if (lastCompletedIdRef.current !== res.job.id) {
            lastCompletedIdRef.current = res.job.id;
            if (!res.settings) {
              await onRefresh();
            }
            if (res.job.status === "done") {
              setErrorText("");
              setNotice(
                lang === "km"
                  ? "ដំឡើងកម្មវិធីទាំងអស់ដែលត្រូវការបានជោគជ័យ!"
                  : res.job.detail || "All selected studio requirements are installed and ready!"
              );
            } else if (res.job.status === "error") {
              setErrorText(res.job.error || res.job.detail || "Installation finished with warnings.");
            } else if (res.job.status === "cancelled") {
              setNotice(
                lang === "km"
                  ? "បានបោះបង់ការដំឡើង។"
                  : "Installation cancelled."
              );
            }
          }
        }
      } catch {
        // Keep polling gracefully on momentary local hiccup
      }
    }, 1200);

    return () => {
      cancelled = true;
      window.clearInterval(timer);
    };
  }, [activeJob?.status, lang, onRefresh, onSettingsUpdated]);

  const handleInstallSingle = async (dep: SkillDependencyStatus) => {
    setStarting(true);
    setErrorText("");
    setNotice("");
    try {
      const res = await installSkillDep(dep.id);
      if (res.job) {
        setActiveJob(res.job);
        if (res.job.status === "done") {
          await onRefresh();
          setNotice(
            lang === "km"
              ? `${dep.nameKm} រួចរាល់!`
              : res.job.detail || `${dep.name} is ready!`
          );
        }
      } else if (res.settings) {
        onSettingsUpdated(res.settings);
        if (!res.ok) {
          setErrorText(res.error || `Could not install ${dep.name}`);
        } else {
          setNotice(res.message || `${dep.name} installed!`);
        }
      }
    } catch (err) {
      setErrorText(err instanceof Error ? err.message : `Failed to start installing ${dep.name}`);
    } finally {
      setStarting(false);
    }
  };

  const handleInstallBatch = async (mode: "required" | "all") => {
    setStarting(true);
    setErrorText("");
    setNotice("");
    try {
      const res = await installAllSkillDeps(mode === "all");
      if (res.job) {
        setActiveJob(res.job);
        if (res.job.status === "done") {
          await onRefresh();
          setNotice(
            lang === "km"
              ? "កម្មវិធីទាំងអស់ដែលត្រូវការរួចរាល់ហើយ!"
              : res.job.detail || "All selected requirements are already ready!"
          );
        }
      } else if (res.settings) {
        onSettingsUpdated(res.settings);
        if (!res.ok) {
          setErrorText(res.error || "Some tools could not be installed.");
        }
      }
    } catch (err) {
      setErrorText(err instanceof Error ? err.message : "Failed to start smart installation");
    } finally {
      setStarting(false);
    }
  };

  const handleCancel = async () => {
    try {
      const res = await cancelInstallJob();
      setActiveJob(res.job);
      if (res.settings) {
        onSettingsUpdated(res.settings);
      }
    } catch {
      // Ignore cancel errors
    }
  };

  const renderRow = (dep: SkillDependencyStatus, isRecommended = false) => {
    const isInstallingThis =
      activeJob?.status === "running" && activeJob.currentDepId === dep.id;
    return (
      <div
        key={dep.id}
        className={`flex items-center justify-between gap-3 px-4 py-2.5 transition-colors ${
          isInstallingThis ? "bg-indigo-50/60" : "bg-white"
        }`}
      >
        <div className="min-w-0">
          <div className="flex items-center gap-2">
            <p className="text-[13px] font-medium text-slate-900 khmer-safe truncate">
              {lang === "km" ? dep.nameKm : dep.name}
            </p>
            {isInstallingThis && (
              <span className="inline-flex items-center gap-1 rounded-[2px] bg-indigo-100 px-1.5 py-0.5 text-[10.5px] font-medium text-indigo-700 khmer-safe">
                <Loader2 className="h-2.5 w-2.5 animate-spin" />
                {getStageLabel(activeJob?.stage)} · {activeJob?.percent ?? 0}%
              </span>
            )}
            {dep.ready && dep.version && (
              <span className="text-[11px] font-mono text-slate-400 truncate">
                {dep.version}
              </span>
            )}
          </div>
          <p className="text-[11.5px] text-slate-500 khmer-safe">
            {lang === "km" ? dep.purposeKm : dep.purpose}
          </p>
        </div>

        {dep.ready ? (
          <span className="inline-flex shrink-0 items-center gap-1.5 text-[12px] font-medium text-emerald-700">
            <span className="h-2 w-2 rounded-full bg-emerald-500" />
            {t("status.ready")}
          </span>
        ) : dep.canInstall ? (
          <button
            type="button"
            onClick={() => void handleInstallSingle(dep)}
            disabled={isRunning}
            className={`inline-flex shrink-0 items-center gap-1.5 px-2.5 py-1 text-[12px] font-medium disabled:opacity-60 rounded-[2px] ${
              isRecommended
                ? "border border-slate-300 bg-white text-slate-700 hover:bg-slate-50"
                : "bg-[#4F46E5] text-white hover:bg-indigo-700"
            }`}
          >
            {isInstallingThis ? (
              <Loader2 className="h-3.5 w-3.5 animate-spin" />
            ) : (
              <Download className="h-3.5 w-3.5" />
            )}
            <span className="khmer-safe">
              {isInstallingThis
                ? lang === "km"
                  ? "កំពុងដំឡើង..."
                  : "Installing..."
                : lang === "km"
                ? "ដំឡើង"
                : "Install"}
            </span>
          </button>
        ) : (
          <span className="inline-flex shrink-0 items-center gap-1.5 text-[12px] font-medium text-amber-700">
            <span className="h-2 w-2 rounded-full bg-amber-500" />
            {isRecommended
              ? lang === "km"
                ? "ជាជម្រើស"
                : "Optional"
              : t("status.needsAction")}
          </span>
        )}
      </div>
    );
  };

  return (
    <div className="space-y-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex items-center gap-2 text-[13px] font-semibold text-slate-900 khmer-safe">
          <ShieldCheck className="h-4 w-4 text-[#4F46E5]" />
          <span>{t("wizard.systemCheck")}</span>
          {requiredDeps.length > 0 && (
            <span
              className={`rounded-full px-2 py-0.5 text-[11px] font-medium ${
                missingRequiredDeps.length === 0
                  ? "bg-emerald-50 text-emerald-700 border border-emerald-200"
                  : "bg-amber-50 text-amber-800 border border-amber-200"
              }`}
            >
              {requiredDeps.length - missingRequiredDeps.length}/{requiredDeps.length}{" "}
              {lang === "km" ? "ចាំបាច់រួចរាល់" : "Required Ready"}
            </span>
          )}
        </div>

        <div className="flex flex-wrap items-center gap-2">
          {missingRequiredDeps.length > 0 && (
            <button
              type="button"
              onClick={() => void handleInstallBatch("required")}
              disabled={isRunning || loading}
              className="inline-flex items-center gap-1.5 bg-[#4F46E5] px-3 py-1.5 text-[12px] font-medium text-white hover:bg-indigo-700 disabled:opacity-60 rounded-[2px]"
            >
              {isRunning && activeJob?.mode === "required" ? (
                <Loader2 className="h-3.5 w-3.5 animate-spin" />
              ) : (
                <Download className="h-3.5 w-3.5" />
              )}
              <span className="khmer-safe">
                {isRunning && activeJob?.mode === "required"
                  ? lang === "km"
                    ? "កំពុងដំឡើង..."
                    : "Installing Required..."
                  : lang === "km"
                  ? `ដំឡើងទាំងអស់ដែលត្រូវការ (${missingRequiredDeps.length})`
                  : `Install All Required (${missingRequiredDeps.length})`}
              </span>
            </button>
          )}
          {missingAllDeps.length > missingRequiredDeps.length && (
            <button
              type="button"
              onClick={() => void handleInstallBatch("all")}
              disabled={isRunning || loading}
              className="inline-flex items-center gap-1.5 border border-[#4F46E5]/40 bg-indigo-50/70 px-2.5 py-1.5 text-[12px] font-medium text-[#4F46E5] hover:bg-indigo-100/70 disabled:opacity-60 rounded-[2px]"
            >
              {isRunning && activeJob?.mode === "all" ? (
                <Loader2 className="h-3.5 w-3.5 animate-spin" />
              ) : (
                <Download className="h-3.5 w-3.5" />
              )}
              <span className="khmer-safe">
                {isRunning && activeJob?.mode === "all"
                  ? lang === "km"
                    ? "កំពុងដំឡើងទាំងអស់..."
                    : "Installing All..."
                  : lang === "km"
                  ? `ដំឡើងទាំងអស់ (${missingAllDeps.length})`
                  : `Install All (${missingAllDeps.length})`}
              </span>
            </button>
          )}
          <button
            type="button"
            onClick={() => void onRefresh()}
            disabled={loading || isRunning}
            className="inline-flex items-center gap-1.5 border border-slate-200 bg-white px-2.5 py-1.5 text-[12px] text-slate-700 hover:bg-slate-50 disabled:opacity-60 rounded-[2px]"
          >
            <RefreshCw className={`h-3.5 w-3.5 ${loading ? "animate-spin" : ""}`} />
            <span>{t("common.refresh")}</span>
          </button>
        </div>
      </div>

      {activeJob?.status === "running" && (
        <div className="rounded-[3px] border border-indigo-200 bg-indigo-50/70 px-3.5 py-2.5 space-y-2">
          <div className="flex items-center justify-between gap-2 text-[12px] text-indigo-900 font-medium khmer-safe">
            <span className="inline-flex items-center gap-2 min-w-0">
              <Loader2 className="h-3.5 w-3.5 shrink-0 animate-spin text-[#4F46E5]" />
              <span className="truncate">
                {activeJob.detail ||
                  (lang === "km"
                    ? `កំពុងដំឡើង (${activeJob.stepIndex}/${activeJob.totalSteps})...`
                    : `Installing (${activeJob.stepIndex}/${activeJob.totalSteps})...`)}
              </span>
              <span className="shrink-0 rounded-[2px] bg-white/90 border border-indigo-200 px-1.5 py-0.5 text-[10.5px] font-medium text-indigo-700">
                {getStageLabel(activeJob.stage)}
              </span>
            </span>
            <div className="flex items-center gap-2 shrink-0">
              <span className="text-[11px] font-mono text-indigo-700">
                {activeJob.percent}% · {formatElapsed(activeJob.elapsedSec)}
              </span>
              <button
                type="button"
                onClick={() => void handleCancel()}
                className="inline-flex items-center gap-1 rounded-[2px] border border-indigo-300 bg-white px-2 py-0.5 text-[11px] text-indigo-700 hover:bg-indigo-100/60"
              >
                <XCircle className="h-3 w-3" />
                <span className="khmer-safe">{lang === "km" ? "បោះបង់" : "Cancel"}</span>
              </button>
            </div>
          </div>
          <div className="h-1.5 w-full overflow-hidden rounded-full bg-indigo-200/70">
            <div
              className="h-full bg-[#4F46E5] transition-all duration-300 animate-pulse"
              style={{
                width: `${Math.max(8, Math.min(100, activeJob.percent))}%`,
              }}
            />
          </div>
          {activeJob.logs && activeJob.logs.length > 0 && (
            <div className="flex items-center justify-between gap-2 pt-0.5 text-[11px] text-indigo-800/80">
              <span className="inline-flex items-center gap-1.5 min-w-0 font-mono truncate">
                <Terminal className="h-3 w-3 shrink-0 text-indigo-500" />
                <span className="truncate">
                  {activeJob.logs[activeJob.logs.length - 1]}
                </span>
              </span>
              <button
                type="button"
                onClick={() => setShowDetails((prev) => !prev)}
                className="inline-flex shrink-0 items-center gap-1 text-[11px] font-medium text-indigo-700 hover:text-indigo-900 khmer-safe"
              >
                <span>{getDetailsToggleLabel()}</span>
                {showDetails ? (
                  <ChevronUp className="h-3 w-3" />
                ) : (
                  <ChevronDown className="h-3 w-3" />
                )}
              </button>
            </div>
          )}
          {showDetails && activeJob.logs && activeJob.logs.length > 0 && (
            <div className="max-h-32 overflow-y-auto rounded-[2px] border border-indigo-200/80 bg-slate-950 px-2.5 py-2 font-mono text-[11px] leading-relaxed text-slate-200 space-y-0.5">
              {activeJob.logs.map((line, idx) => (
                <div key={`${idx}-${line.slice(0, 16)}`} className="break-all">
                  {line}
                </div>
              ))}
            </div>
          )}
        </div>
      )}

      {errorText && (
        <FriendlyErrorBanner error={errorText} onDismiss={() => setErrorText("")} />
      )}

      {notice && (
        <div className="flex items-center gap-2 rounded-[3px] border border-emerald-200 bg-emerald-50 px-3 py-2 text-[12px] text-emerald-800 khmer-safe">
          <CheckCircle2 className="h-4 w-4 shrink-0 text-emerald-600" />
          <span>{notice}</span>
        </div>
      )}

      <div
        className={`${
          compact ? "max-h-[300px] overflow-y-auto pr-0.5" : ""
        } space-y-2.5`}
      >
        <div className="divide-y divide-slate-200 border border-slate-200 rounded-[3px] overflow-hidden">
          <div className="bg-slate-50/80 px-4 py-1.5 text-[11px] font-semibold uppercase tracking-wide text-slate-500 khmer-safe">
            {lang === "km"
              ? "តម្រូវការចាំបាច់សម្រាប់ Skill បង្កើតវីដេអូខ្មែរ"
              : "Required for Khmer Video Skill"}
          </div>
          {requiredDeps.map((dep) => renderRow(dep, false))}
          {showLocalStorageRow && (
            <div className="flex items-center justify-between gap-3 px-4 py-2.5 bg-white">
              <div>
                <p className="text-[13px] font-medium text-slate-900 khmer-safe">
                  {lang === "km" ? "ឃ្លាំងទិន្នន័យសុវត្ថិភាព" : "Encrypted Local Storage"}
                </p>
                <p className="text-[11.5px] text-slate-500 khmer-safe">
                  {lang === "km"
                    ? "គម្រោង និងពាក្យសម្ងាត់ត្រូវបានរក្សាទុកក្នុងម៉ាស៊ីនអ្នកផ្ទាល់"
                    : "Projects and tokens stay encrypted on your computer"}
                </p>
              </div>
              <span className="inline-flex shrink-0 items-center gap-1.5 text-[12px] font-medium text-emerald-700">
                <span className="h-2 w-2 rounded-full bg-emerald-500" />
                {t("status.ready")}
              </span>
            </div>
          )}
        </div>

        {recommendedDeps.length > 0 && (
          <div className="divide-y divide-slate-200 border border-slate-200 rounded-[3px] overflow-hidden">
            <div className="bg-slate-50/80 px-4 py-1.5 text-[11px] font-semibold uppercase tracking-wide text-slate-500 khmer-safe">
              {lang === "km"
                ? "កម្មវិធីបន្ថែមសម្រាប់ 3D / Motion Graphics (ណែនាំ)"
                : "Recommended 3D & Motion Engines ($0 Free Local)"}
            </div>
            {recommendedDeps.map((dep) => renderRow(dep, true))}
          </div>
        )}
      </div>
    </div>
  );
};
