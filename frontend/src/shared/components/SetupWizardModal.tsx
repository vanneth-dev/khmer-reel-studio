import React, { useCallback, useEffect, useState } from "react";
import {
  CheckCircle2,
  ChevronLeft,
  ChevronRight,
  Download,
  ExternalLink,
  Globe,
  Loader2,
  Monitor,
  RefreshCw,
  ShieldCheck,
  Sparkles,
  X,
} from "lucide-react";
import { useI18n } from "../i18n/I18nContext";
import {
  getAppSettings,
  installSkillDep,
  saveAppSettings,
  testSettingsConnection,
  type AppSettingsResponse,
  type SkillDependencyStatus,
} from "../../features/settings/api";
import {
  cancelGeminiLogin,
  createGeminiAccount,
  getGeminiAuthStatus,
  getGeminiLoginStatus,
  openGeminiDefaultBrowser,
  startGeminiLogin,
  type GeminiAuthStatus,
  type GeminiLoginSession,
} from "../../features/gemini-auth/api";
import { SignInProgressCard } from "../../features/gemini-auth/SignInProgressCard";
import { ChannelConnectGrid } from "./ChannelConnectGrid";
import { FriendlyErrorBanner } from "./FriendlyErrorBanner";

interface SetupWizardModalProps {
  open: boolean;
  onClose: () => void;
  onCompleted?: () => void;
}

export const SetupWizardModal: React.FC<SetupWizardModalProps> = ({
  open,
  onClose,
  onCompleted,
}) => {
  const { lang, setLang, t } = useI18n();
  const [step, setStep] = useState(1);
  const [settings, setSettings] = useState<AppSettingsResponse | null>(null);
  const [geminiStatus, setGeminiStatus] = useState<GeminiAuthStatus | null>(null);
  const [loading, setLoading] = useState(false);
  const [installingDepId, setInstallingDepId] = useState<string | null>(null);
  const [installingBatch, setInstallingBatch] = useState<null | "required" | "all">(null);
  const [installNotice, setInstallNotice] = useState<string>("");
  const [signingIn, setSigningIn] = useState(false);
  const [activeLoginAccountId, setActiveLoginAccountId] = useState<string | null>(null);
  const [activeSession, setActiveSession] = useState<GeminiLoginSession | null>(null);
  const [lastLoginMode, setLastLoginMode] = useState<"chrome" | "desktop">("chrome");
  const [testingTarget, setTestingTarget] = useState<string | null>(null);
  const [testResult, setTestResult] = useState<{
    target: string;
    ok: boolean;
    message: string;
    detail?: string;
  } | null>(null);
  const [errorText, setErrorText] = useState("");

  const [geminiApiKey, setGeminiApiKey] = useState("");
  const [showAdvancedApiKey, setShowAdvancedApiKey] = useState(false);
  const [saving, setSaving] = useState(false);

  const loadState = useCallback(async () => {
    setLoading(true);
    try {
      const [s, g] = await Promise.all([
        getAppSettings(),
        getGeminiAuthStatus().catch(() => null),
      ]);
      setSettings(s);
      setGeminiStatus(g);
    } catch (err) {
      setErrorText(err instanceof Error ? err.message : "Failed to load setup state");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    if (open) {
      setStep(1);
      setErrorText("");
      setTestResult(null);
      setActiveLoginAccountId(null);
      setActiveSession(null);
      void loadState();
    }
  }, [open, loadState]);

  useEffect(() => {
    if (!open || !activeLoginAccountId) return;
    const timer = window.setInterval(async () => {
      try {
        const res = await getGeminiLoginStatus(activeLoginAccountId);
        if (res.session) {
          setActiveSession(res.session);
          if (res.session.status !== "waiting_browser") {
            window.clearInterval(timer);
            setActiveLoginAccountId(null);
            await loadState();
          }
        } else if (res.account && (res.account.status === "healthy" || res.account.status === "expiring")) {
          window.clearInterval(timer);
          setActiveLoginAccountId(null);
          await loadState();
        }
      } catch {
        window.clearInterval(timer);
        setActiveLoginAccountId(null);
      }
    }, 1200);
    return () => window.clearInterval(timer);
  }, [open, activeLoginAccountId, loadState]);

  if (!open) return null;

  const readiness = settings?.readiness;
  const skillDeps: SkillDependencyStatus[] = readiness?.skillDeps ?? [];
  const requiredDeps = skillDeps.filter((d) => d.category === "required");
  const recommendedDeps = skillDeps.filter((d) => d.category === "recommended");
  const missingRequiredDeps = requiredDeps.filter((d) => !d.ready);
  const missingAllDeps = skillDeps.filter((d) => !d.ready);
  const isAnyInstalling = installingDepId !== null || installingBatch !== null;

  const primaryAccount =
    geminiStatus?.accounts?.find((a) => a.isActive) ||
    geminiStatus?.accounts?.[0] ||
    null;

  const handleInstallSingleDep = async (dep: SkillDependencyStatus) => {
    setInstallingDepId(dep.id);
    setErrorText("");
    setInstallNotice("");
    try {
      const res = await installSkillDep(dep.id);
      if (res.settings) {
        setSettings(res.settings);
      } else {
        await loadState();
      }
      if (!res.ok) {
        setErrorText(res.error || `Could not install ${dep.name}`);
      } else if (res.message) {
        setInstallNotice(res.message);
      }
    } catch (err) {
      setErrorText(err instanceof Error ? err.message : `Failed to install ${dep.name}`);
    } finally {
      setInstallingDepId(null);
    }
  };

  const handleInstallBatch = async (mode: "required" | "all") => {
    const targets = mode === "all" ? missingAllDeps : missingRequiredDeps;
    if (targets.length === 0) return;
    setInstallingBatch(mode);
    setErrorText("");
    setInstallNotice("");
    const failures: string[] = [];
    try {
      for (const dep of targets) {
        setInstallingDepId(dep.id);
        try {
          const res = await installSkillDep(dep.id);
          if (res.settings) {
            setSettings(res.settings);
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
      await loadState();
      if (failures.length > 0) {
        setErrorText(failures.join(" · "));
      } else {
        setInstallNotice(
          lang === "km"
            ? "ដំឡើងកម្មវិធីទាំងអស់ដែលត្រូវការបានជោគជ័យ!"
            : "All selected studio requirements are installed and ready!"
        );
      }
    } finally {
      setInstallingDepId(null);
      setInstallingBatch(null);
    }
  };

  const handleOneClickSignIn = async (mode: "chrome" | "desktop" = "chrome") => {
    setSigningIn(true);
    setLastLoginMode(mode);
    setErrorText("");
    setTestResult(null);
    setActiveSession(null);
    try {
      let accountId = primaryAccount?.id || "";
      if (!accountId) {
        const created = await createGeminiAccount("Main Gemini Pro", true);
        accountId = created.id;
      }
      const sess = await startGeminiLogin(accountId, { mode });
      setActiveSession(sess);
      setActiveLoginAccountId(accountId);
    } catch (err) {
      setErrorText(err instanceof Error ? err.message : "Could not open sign-in window");
    } finally {
      setSigningIn(false);
    }
  };

  const handleCancelSignIn = async () => {
    const id = activeLoginAccountId || activeSession?.accountId;
    if (id) {
      await cancelGeminiLogin(id).catch(() => {});
    }
    setActiveLoginAccountId(null);
    setActiveSession(null);
  };

  const handleOpenDefaultBrowser = async () => {
    try {
      await openGeminiDefaultBrowser();
      setTestResult({
        target: "gemini_web",
        ok: true,
        message: t("gemini.defaultBrowserHint"),
      });
    } catch (err) {
      setErrorText(err instanceof Error ? err.message : "Could not open default browser");
    }
  };

  const handleTest = async (
    target: "gemini_web" | "gemini_api_key" | "facebook" | "youtube"
  ) => {
    setTestingTarget(target);
    setTestResult(null);
    setErrorText("");
    try {
      const overrides: Record<string, string> = {};
      if (target === "gemini_api_key" && geminiApiKey.trim()) {
        overrides.gemini_api_key = geminiApiKey.trim();
      }
      const res = await testSettingsConnection(target, overrides);
      setTestResult({
        target,
        ok: res.ok,
        message: res.message,
        detail: res.detail,
      });
      if (target === "gemini_web") {
        await loadState();
      }
    } catch (err) {
      setTestResult({
        target,
        ok: false,
        message: err instanceof Error ? err.message : "Connection test failed",
      });
    } finally {
      setTestingTarget(null);
    }
  };

  const handleFinish = async () => {
    setSaving(true);
    setErrorText("");
    try {
      const values: Record<string, string> = {
        setup_dismissed: "true",
        timezone: settings?.values.timezone || "Asia/Phnom_Penh",
      };
      if (geminiApiKey.trim()) values.gemini_api_key = geminiApiKey.trim();
      await saveAppSettings({ values });
      onCompleted?.();
      onClose();
    } catch (err) {
      setErrorText(err instanceof Error ? err.message : "Could not save setup preferences");
    } finally {
      setSaving(false);
    }
  };

  const steps = [
    { id: 1, label: t("wizard.step1") },
    { id: 2, label: t("wizard.step2") },
    { id: 3, label: t("wizard.step3") },
    { id: 4, label: t("wizard.step4") },
  ];

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/55 p-4 backdrop-blur-[2px]">
      <div className="w-full max-w-2xl border border-slate-200 bg-white shadow-2xl rounded-[3px] overflow-hidden">
        <div className="flex items-center justify-between border-b border-slate-200 px-5 py-4 bg-slate-50/70">
          <div className="flex items-center gap-2.5">
            <div className="flex h-8 w-8 items-center justify-center rounded-[2px] bg-[#4F46E5] text-white">
              <Sparkles className="h-4 w-4" />
            </div>
            <div>
              <h2 className="text-[15px] font-semibold text-slate-900 khmer-safe">
                {t("wizard.title")}
              </h2>
              <p className="text-[12px] text-slate-500 khmer-safe">
                {t("wizard.subtitle")}
              </p>
            </div>
          </div>
          <button
            type="button"
            onClick={onClose}
            className="flex h-7 w-7 items-center justify-center rounded-[2px] text-slate-400 hover:bg-slate-200/70 hover:text-slate-700"
            aria-label="Close"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        <div className="grid grid-cols-4 border-b border-slate-200 bg-white px-5 py-2.5 gap-2">
          {steps.map((item) => {
            const active = item.id === step;
            const done = item.id < step;
            return (
              <button
                key={item.id}
                type="button"
                onClick={() => setStep(item.id)}
                className={`flex items-center gap-2 rounded-[2px] px-2 py-1.5 text-left text-[12px] transition-colors ${
                  active
                    ? "bg-indigo-50 text-[#4F46E5] font-semibold"
                    : done
                    ? "text-emerald-700 hover:bg-slate-50"
                    : "text-slate-500 hover:bg-slate-50"
                }`}
              >
                <span
                  className={`flex h-5 w-5 shrink-0 items-center justify-center rounded-full text-[11px] font-bold ${
                    active
                      ? "bg-[#4F46E5] text-white"
                      : done
                      ? "bg-emerald-600 text-white"
                      : "bg-slate-200 text-slate-600"
                  }`}
                >
                  {done ? "✓" : item.id}
                </span>
                <span className="truncate khmer-safe">{item.label}</span>
              </button>
            );
          })}
        </div>

        <div className="p-5 min-h-[290px] space-y-4">
          {errorText && (
            <FriendlyErrorBanner
              error={errorText}
              onDismiss={() => setErrorText("")}
            />
          )}

          {step === 1 && (
            <div className="space-y-4">
              <div className="flex items-center gap-2 text-[13px] font-semibold text-slate-900 khmer-safe">
                <Globe className="h-4 w-4 text-[#4F46E5]" />
                <span>{t("wizard.chooseLanguage")}</span>
              </div>
              <div className="grid grid-cols-2 gap-3">
                <button
                  type="button"
                  onClick={() => setLang("km")}
                  className={`flex flex-col items-start gap-1 border p-4 rounded-[3px] text-left transition-all ${
                    lang === "km"
                      ? "border-[#4F46E5] bg-indigo-50/60 ring-1 ring-[#4F46E5]"
                      : "border-slate-200 hover:border-slate-300"
                  }`}
                >
                  <span className="text-[15px] font-semibold text-slate-900 khmer-safe">
                    ភាសាខ្មែរ (Khmer)
                  </span>
                  <span className="text-[12px] text-slate-500 khmer-safe">
                    ចំណុចប្រទាក់ងាយស្រួលអាន ប្រើពុម្ពអក្សរ Kantumruy Pro
                  </span>
                </button>
                <button
                  type="button"
                  onClick={() => setLang("en")}
                  className={`flex flex-col items-start gap-1 border p-4 rounded-[3px] text-left transition-all ${
                    lang === "en"
                      ? "border-[#4F46E5] bg-indigo-50/60 ring-1 ring-[#4F46E5]"
                      : "border-slate-200 hover:border-slate-300"
                  }`}
                >
                  <span className="text-[15px] font-semibold text-slate-900">
                    English
                  </span>
                  <span className="text-[12px] text-slate-500">
                    Clean creator workspace with Cambodia timezone defaults
                  </span>
                </button>
              </div>
              <div className="rounded-[3px] border border-slate-200 bg-slate-50/80 p-3.5 text-[12px] text-slate-600 khmer-safe">
                {lang === "km"
                  ? "ការកំណត់លំនាំដើមមានសុវត្ថិភាពរួចជាស្រេច៖ ម៉ោងភ្នំពេញ (Asia/Phnom_Penh) សំឡេង Charon ធម្មជាតិ និងទិន្នន័យរក្សាទុកក្នុងម៉ាស៊ីនផ្ទាល់។"
                  : "Safe defaults are pre-configured: Asia/Phnom_Penh timezone, natural Khmer Charon voiceover, and encrypted local storage."}
              </div>
            </div>
          )}

          {step === 2 && (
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
                <div className="flex items-center gap-2">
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
                    onClick={() => void loadState()}
                    disabled={loading || isAnyInstalling}
                    className="inline-flex items-center gap-1.5 border border-slate-200 bg-white px-2.5 py-1.5 text-[12px] text-slate-700 hover:bg-slate-50 disabled:opacity-60 rounded-[2px]"
                  >
                    <RefreshCw className={`h-3.5 w-3.5 ${loading ? "animate-spin" : ""}`} />
                    <span>{t("common.refresh")}</span>
                  </button>
                </div>
              </div>

              {installNotice && (
                <div className="rounded-[3px] border border-emerald-200 bg-emerald-50 px-3 py-2 text-[12px] text-emerald-800 khmer-safe">
                  {installNotice}
                </div>
              )}

              <div className="max-h-[310px] overflow-y-auto space-y-2.5 pr-0.5">
                <div className="divide-y divide-slate-200 border border-slate-200 rounded-[3px]">
                  <div className="bg-slate-50/80 px-4 py-1.5 text-[11px] font-semibold uppercase tracking-wide text-slate-500 khmer-safe">
                    {lang === "km"
                      ? "តម្រូវការចាំបាច់សម្រាប់ Skill បង្កើតវីដេអូខ្មែរ"
                      : "Required for Khmer Video Skill"}
                  </div>
                  {requiredDeps.map((dep) => {
                    const isInstallingThis = installingDepId === dep.id;
                    return (
                      <div
                        key={dep.id}
                        className="flex items-center justify-between gap-3 px-4 py-2.5"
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
                            onClick={() => void handleInstallSingleDep(dep)}
                            disabled={isAnyInstalling}
                            className="inline-flex shrink-0 items-center gap-1.5 bg-[#4F46E5] px-2.5 py-1 text-[12px] font-medium text-white hover:bg-indigo-700 disabled:opacity-60 rounded-[2px]"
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
                            {t("status.needsAction")}
                          </span>
                        )}
                      </div>
                    );
                  })}

                  <div className="flex items-center justify-between gap-3 px-4 py-2.5">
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
                </div>

                {recommendedDeps.length > 0 && (
                  <div className="divide-y divide-slate-200 border border-slate-200 rounded-[3px]">
                    <div className="bg-slate-50/80 px-4 py-1.5 text-[11px] font-semibold uppercase tracking-wide text-slate-500 khmer-safe">
                      {lang === "km"
                        ? "កម្មវិធីបន្ថែមសម្រាប់ 3D / Motion Graphics (ណែនាំ)"
                        : "Recommended 3D & Motion Engines ($0 Free Local)"}
                    </div>
                    {recommendedDeps.map((dep) => {
                      const isInstallingThis = installingDepId === dep.id;
                      return (
                        <div
                          key={dep.id}
                          className="flex items-center justify-between gap-3 px-4 py-2.5"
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
                              onClick={() => void handleInstallSingleDep(dep)}
                              disabled={isAnyInstalling}
                              className="inline-flex shrink-0 items-center gap-1.5 border border-slate-300 bg-white px-2.5 py-1 text-[12px] font-medium text-slate-700 hover:bg-slate-50 disabled:opacity-60 rounded-[2px]"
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
                            <span className="inline-flex shrink-0 items-center gap-1.5 text-[12px] font-medium text-slate-500">
                              {lang === "km" ? "ជាជម្រើស" : "Optional"}
                            </span>
                          )}
                        </div>
                      );
                    })}
                  </div>
                )}
              </div>
            </div>
          )}

          {step === 3 && (
            <div className="space-y-4">
              <div className="rounded-[3px] border border-slate-200 p-4 space-y-3">
                <div className="flex items-center justify-between gap-2">
                  <div>
                    <h3 className="text-[14px] font-semibold text-slate-900 khmer-safe">
                      {t("gemini.title")}
                    </h3>
                    <p className="text-[12px] text-slate-500 khmer-safe mt-0.5">
                      {t("gemini.subtitle")}
                    </p>
                    {readiness?.geminiReady && primaryAccount?.email && (
                      <p className="text-[12px] font-medium text-emerald-700 mt-1">
                        {primaryAccount.email}
                      </p>
                    )}
                  </div>
                  <span
                    className={`inline-flex items-center gap-1.5 text-[12px] font-medium shrink-0 ${
                      readiness?.geminiReady ? "text-emerald-700" : "text-amber-700"
                    }`}
                  >
                    <span
                      className={`h-2 w-2 rounded-full ${
                        readiness?.geminiReady ? "bg-emerald-500" : "bg-amber-500"
                      }`}
                    />
                    {readiness?.geminiReady
                      ? t("status.connected")
                      : t("status.notConnected")}
                  </span>
                </div>

                <div className="flex flex-wrap items-center gap-2">
                  <button
                    type="button"
                    onClick={() => void handleOneClickSignIn("chrome")}
                    disabled={signingIn || Boolean(activeLoginAccountId)}
                    className="inline-flex items-center gap-2 bg-[#4F46E5] px-4 py-2 text-[13px] font-medium text-white hover:bg-indigo-700 disabled:opacity-60 rounded-[3px]"
                  >
                    {signingIn && lastLoginMode === "chrome" ? (
                      <Loader2 className="h-4 w-4 animate-spin" />
                    ) : (
                      <ExternalLink className="h-4 w-4" />
                    )}
                    <span className="khmer-safe">
                      {t("gemini.signInChrome")}
                      {geminiStatus?.browserName ? ` (${geminiStatus.browserName})` : ""}
                    </span>
                  </button>

                  <button
                    type="button"
                    onClick={() => void handleOneClickSignIn("desktop")}
                    disabled={signingIn || Boolean(activeLoginAccountId)}
                    className="inline-flex items-center gap-2 border border-slate-300 bg-white px-3.5 py-2 text-[13px] font-medium text-slate-800 hover:bg-slate-50 disabled:opacity-60 rounded-[3px]"
                  >
                    {signingIn && lastLoginMode === "desktop" ? (
                      <Loader2 className="h-4 w-4 animate-spin" />
                    ) : (
                      <Monitor className="h-4 w-4 text-[#4F46E5]" />
                    )}
                    <span className="khmer-safe">{t("gemini.signInDesktop")}</span>
                    {(geminiStatus?.desktopAppInstalled || geminiStatus?.desktopAppRunning) && (
                      <span className="h-2 w-2 rounded-full bg-emerald-500" />
                    )}
                  </button>
                </div>

                {(geminiStatus?.desktopAppInstalled || geminiStatus?.desktopAppRunning) && (
                  <p className="text-[11px] text-emerald-700 khmer-safe">
                    {geminiStatus.desktopAppRunning
                      ? `${t("gemini.desktopDetected")} · ${t("gemini.desktopRunning")}`
                      : t("gemini.desktopDetected")}
                  </p>
                )}

                {activeSession && (
                  <SignInProgressCard
                    session={activeSession}
                    onCancel={() => void handleCancelSignIn()}
                    onRetry={() => void handleOneClickSignIn(lastLoginMode)}
                    onOpenDefaultBrowser={() => void handleOpenDefaultBrowser()}
                  />
                )}
              </div>

              <div className="rounded-[3px] border border-slate-200/80 bg-slate-50/50 px-4 py-3">
                <button
                  type="button"
                  onClick={() => setShowAdvancedApiKey((v) => !v)}
                  className="text-[12px] font-medium text-slate-600 hover:text-slate-900 khmer-safe"
                >
                  {showAdvancedApiKey
                    ? lang === "km"
                      ? "▾ លាក់ការកំណត់កម្រិតខ្ពស់"
                      : "▾ Hide Advanced"
                    : lang === "km"
                      ? "▸ ការកំណត់កម្រិតខ្ពស់ (ជម្រើសបន្ថែម)"
                      : "▸ Advanced (Optional)"}
                </button>
                {showAdvancedApiKey && (
                  <div className="mt-2.5 flex gap-2">
                    <input
                      type="password"
                      value={geminiApiKey}
                      onChange={(e) => setGeminiApiKey(e.target.value)}
                      placeholder={
                        settings?.secretsSet?.gemini_api_key
                          ? settings.maskedSecrets.gemini_api_key
                          : "AIza..."
                      }
                      className="flex-1 border border-slate-300 bg-white px-3 py-1.5 text-[12px] rounded-[2px] focus:border-[#4F46E5] focus:outline-none"
                    />
                    <button
                      type="button"
                      onClick={() => void handleTest("gemini_api_key")}
                      disabled={testingTarget === "gemini_api_key"}
                      className="inline-flex items-center gap-1.5 border border-slate-200 bg-white px-3 py-1.5 text-[12px] font-medium text-slate-700 hover:bg-slate-100 rounded-[2px]"
                    >
                      {testingTarget === "gemini_api_key" ? (
                        <Loader2 className="h-3.5 w-3.5 animate-spin" />
                      ) : (
                        <CheckCircle2 className="h-3.5 w-3.5" />
                      )}
                      <span className="khmer-safe">{t("wizard.testConnection")}</span>
                    </button>
                  </div>
                )}
              </div>

              {testResult &&
                (testResult.target === "gemini_web" ||
                  testResult.target === "gemini_api_key") && (
                  <div
                    className={`rounded-[3px] border px-3.5 py-2.5 text-[12px] ${
                      testResult.ok
                        ? "border-emerald-200 bg-emerald-50 text-emerald-800"
                        : "border-amber-200 bg-amber-50 text-amber-900"
                    }`}
                  >
                    <p className="font-medium khmer-safe">{testResult.message}</p>
                    {testResult.detail && (
                      <p className="mt-1 font-mono text-[11px] opacity-80 break-all">
                        {testResult.detail}
                      </p>
                    )}
                  </div>
                )}
            </div>
          )}

          {step === 4 && (
            <div className="space-y-3">
              <p className="text-[12px] text-slate-600 khmer-safe">
                {lang === "km"
                  ? "ជំហាននេះជាជម្រើសបន្ថែម។ អ្នកអាចភ្ជាប់ឆានែលឥឡូវនេះដោយ ១ ចុច ឬរំលងវាសិនហើយភ្ជាប់ពេលក្រោយ។"
                  : "This step is optional. Connect any channel in 1 click now, or skip and connect later in Channels."}
              </p>
              <ChannelConnectGrid compact onChanged={() => void loadState()} />
            </div>
          )}
        </div>

        <div className="flex items-center justify-between border-t border-slate-200 bg-slate-50/70 px-5 py-3.5">
          <button
            type="button"
            onClick={() => (step > 1 ? setStep(step - 1) : onClose())}
            className="inline-flex items-center gap-1.5 border border-slate-200 bg-white px-3.5 py-1.5 text-[12px] font-medium text-slate-700 hover:bg-slate-50 rounded-[2px]"
          >
            <ChevronLeft className="h-3.5 w-3.5" />
            <span className="khmer-safe">
              {step > 1 ? t("wizard.back") : t("wizard.skipForNow")}
            </span>
          </button>

          <div className="flex items-center gap-2">
            {step < 4 ? (
              <button
                type="button"
                onClick={() => setStep(step + 1)}
                className="inline-flex items-center gap-1.5 bg-[#4F46E5] px-4 py-1.5 text-[12px] font-medium text-white hover:bg-indigo-700 rounded-[2px]"
              >
                <span className="khmer-safe">{t("wizard.next")}</span>
                <ChevronRight className="h-3.5 w-3.5" />
              </button>
            ) : (
              <button
                type="button"
                onClick={() => void handleFinish()}
                disabled={saving}
                className="inline-flex items-center gap-1.5 bg-[#4F46E5] px-4 py-1.5 text-[12px] font-medium text-white hover:bg-indigo-700 disabled:opacity-60 rounded-[2px]"
              >
                {saving && <Loader2 className="h-3.5 w-3.5 animate-spin" />}
                <span className="khmer-safe">{t("wizard.finish")}</span>
              </button>
            )}
          </div>
        </div>
      </div>
    </div>
  );
};
