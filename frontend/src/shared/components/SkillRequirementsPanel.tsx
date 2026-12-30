import React, { useState } from "react";
import {
  CheckCircle2,
  Download,
  Loader2,
  RefreshCw,
  ShieldCheck,
} from "lucide-react";
import { useI18n } from "../i18n/I18nContext";
import {
  installSkillDep,
  type AppSettingsResponse,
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
  const [installingDepId, setInstallingDepId] = useState<string | null>(null);
  const [installingBatch, setInstallingBatch] = useState<null | "required" | "all">(null);
  const [batchProgress, setBatchProgress] = useState<{
    current: number;
    total: number;
    label: string;
  } | null>(null);
  const [notice, setNotice] = useState("");
  const [errorText, setErrorText] = useState("");

  const skillDeps: SkillDependencyStatus[] = settings?.readiness?.skillDeps ?? [];
  const requiredDeps = skillDeps.filter((d) => d.category === "required");
  const recommendedDeps = skillDeps.filter((d) => d.category === "recommended");
  const missingRequiredDeps = requiredDeps.filter((d) => !d.ready);
  const missingAllDeps = skillDeps.filter((d) => !d.ready);
  const isAnyInstalling = installingDepId !== null || installingBatch !== null;

  const handleInstallSingle = async (dep: SkillDependencyStatus) => {
    setInstallingDepId(dep.id);
    setBatchProgress({
      current: 1,
      total: 1,
      label: lang === "km" ? dep.nameKm : dep.name,
    });
    setErrorText("");
    setNotice("");
    try {
      const res = await installSkillDep(dep.id);
      if (res.settings) {
        onSettingsUpdated(res.settings);
      } else {
        await onRefresh();
      }
      if (!res.ok) {
        setErrorText(res.error || `Could not install ${dep.name}`);
      } else {
        setNotice(
          lang === "km"
            ? `ដំឡើង ${dep.nameKm} រួចរាល់!`
            : res.message || `${dep.name} installed and ready!`
        );
      }
    } catch (err) {
      setErrorText(err instanceof Error ? err.message : `Failed to install ${dep.name}`);
    } finally {
      setInstallingDepId(null);
      setBatchProgress(null);
    }
  };

  const handleInstallBatch = async (mode: "required" | "all") => {
    const targets = mode === "all" ? missingAllDeps : missingRequiredDeps;
    if (targets.length === 0) return;

    setInstallingBatch(mode);
    setErrorText("");
    setNotice("");
    const failures: string[] = [];

    try {
      for (let i = 0; i < targets.length; i++) {
        const dep = targets[i];
        setInstallingDepId(dep.id);
        setBatchProgress({
          current: i + 1,
          total: targets.length,
          label: lang === "km" ? dep.nameKm : dep.name,
        });
        try {
          const res = await installSkillDep(dep.id);
          if (res.settings) {
            onSettingsUpdated(res.settings);
          }
          if (!res.ok) {
            failures.push(`${dep.name}: ${res.error || "failed"}`);
          }
        } catch (err) {
          failures.push(
            `${dep.name}: ${err instanceof Error ? err.message : "failed"}`
          );
        }
      }
      await onRefresh();
      if (failures.length > 0) {
        setErrorText(failures.join(" · "));
      } else {
        setNotice(
          lang === "km"
            ? "ដំឡើងកម្មវិធីទាំងអស់ដែលត្រូវការបានជោគជ័យ!"
            : "All selected studio requirements are installed and ready!"
        );
      }
    } finally {
      setInstallingDepId(null);
      setInstallingBatch(null);
      setBatchProgress(null);
    }
  };

  const renderRow = (dep: SkillDependencyStatus, isRecommended = false) => {
    const isInstallingThis = installingDepId === dep.id;
    return (
      <div
        key={dep.id}
        className="flex items-center justify-between gap-3 px-4 py-2.5 bg-white"
      >
        <div className="min-w-0">
          <div className="flex items-center gap-2">
            <p className="text-[13px] font-medium text-slate-900 khmer-safe truncate">
              {lang === "km" ? dep.nameKm : dep.name}
            </p>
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
            disabled={isAnyInstalling}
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
              disabled={isAnyInstalling || loading}
              className="inline-flex items-center gap-1.5 bg-[#4F46E5] px-3 py-1.5 text-[12px] font-medium text-white hover:bg-indigo-700 disabled:opacity-60 rounded-[2px]"
            >
              {installingBatch === "required" ? (
                <Loader2 className="h-3.5 w-3.5 animate-spin" />
              ) : (
                <Download className="h-3.5 w-3.5" />
              )}
              <span className="khmer-safe">
                {installingBatch === "required"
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
              disabled={isAnyInstalling || loading}
              className="inline-flex items-center gap-1.5 border border-[#4F46E5]/40 bg-indigo-50/70 px-2.5 py-1.5 text-[12px] font-medium text-[#4F46E5] hover:bg-indigo-100/70 disabled:opacity-60 rounded-[2px]"
            >
              {installingBatch === "all" ? (
                <Loader2 className="h-3.5 w-3.5 animate-spin" />
              ) : (
                <Download className="h-3.5 w-3.5" />
              )}
              <span className="khmer-safe">
                {installingBatch === "all"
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
            disabled={loading || isAnyInstalling}
            className="inline-flex items-center gap-1.5 border border-slate-200 bg-white px-2.5 py-1.5 text-[12px] text-slate-700 hover:bg-slate-50 disabled:opacity-60 rounded-[2px]"
          >
            <RefreshCw className={`h-3.5 w-3.5 ${loading ? "animate-spin" : ""}`} />
            <span>{t("common.refresh")}</span>
          </button>
        </div>
      </div>

      {batchProgress && (
        <div className="rounded-[3px] border border-indigo-200 bg-indigo-50/70 px-3.5 py-2.5 space-y-1.5">
          <div className="flex items-center justify-between text-[12px] text-indigo-900 font-medium khmer-safe">
            <span className="inline-flex items-center gap-2">
              <Loader2 className="h-3.5 w-3.5 animate-spin text-[#4F46E5]" />
              {lang === "km"
                ? `កំពុងដំឡើង (${batchProgress.current}/${batchProgress.total}): ${batchProgress.label}`
                : `Installing (${batchProgress.current}/${batchProgress.total}): ${batchProgress.label}`}
            </span>
            <span className="text-[11px] font-mono text-indigo-700">
              {Math.round((batchProgress.current / batchProgress.total) * 100)}%
            </span>
          </div>
          <div className="h-1.5 w-full overflow-hidden rounded-full bg-indigo-200/70">
            <div
              className="h-full bg-[#4F46E5] transition-all duration-300"
              style={{
                width: `${Math.max(12, Math.round((batchProgress.current / batchProgress.total) * 100))}%`,
              }}
            />
          </div>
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
