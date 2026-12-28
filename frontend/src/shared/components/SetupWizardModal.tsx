import React, { useCallback, useEffect, useState } from "react";
import {
  CheckCircle2,
  ChevronLeft,
  ChevronRight,
  Download,
  ExternalLink,
  Globe,
  Loader2,
  Play,
  RefreshCw,
  ShieldCheck,
  Sparkles,
  X,
} from "lucide-react";
import { useI18n } from "../i18n/I18nContext";
import {
  getAppSettings,
  installFfmpegAuto,
  saveAppSettings,
  testSettingsConnection,
  type AppSettingsResponse,
} from "../../features/settings/api";
import {
  createGeminiAccount,
  getGeminiAuthStatus,
  getGeminiLoginStatus,
  startGeminiLogin,
  type GeminiAuthStatus,
} from "../../features/gemini-auth/api";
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
  const [installingFfmpeg, setInstallingFfmpeg] = useState(false);
  const [signingIn, setSigningIn] = useState(false);
  const [activeLoginAccountId, setActiveLoginAccountId] = useState<string | null>(null);
  const [testingTarget, setTestingTarget] = useState<string | null>(null);
  const [testResult, setTestResult] = useState<{
    target: string;
    ok: boolean;
    message: string;
    detail?: string;
  } | null>(null);
  const [errorText, setErrorText] = useState("");

  const [fbPageId, setFbPageId] = useState("");
  const [fbPageToken, setFbPageToken] = useState("");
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
      setFbPageId(s.values.facebook_page_id || "");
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
      void loadState();
    }
  }, [open, loadState]);

  useEffect(() => {
    if (!open || !activeLoginAccountId) return;
    const timer = window.setInterval(async () => {
      try {
        const res = await getGeminiLoginStatus(activeLoginAccountId);
        if (res.session && res.session.status !== "waiting_browser") {
          window.clearInterval(timer);
          setActiveLoginAccountId(null);
          await loadState();
          if (res.session.status === "authenticated") {
            setTestResult({
              target: "gemini_web",
              ok: true,
              message: res.session.output || "Gemini connected!",
            });
          } else if (res.session.error) {
            setTestResult({
              target: "gemini_web",
              ok: false,
              message: res.session.error,
            });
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
    }, 1500);
    return () => window.clearInterval(timer);
  }, [open, activeLoginAccountId, loadState]);

  if (!open) return null;

  const readiness = settings?.readiness;
  const primaryAccount =
    geminiStatus?.accounts?.find((a) => a.isActive) ||
    geminiStatus?.accounts?.[0] ||
    null;

  const handleInstallFfmpeg = async () => {
    setInstallingFfmpeg(true);
    setErrorText("");
    try {
      const res = await installFfmpegAuto();
      if (!res.ok) {
        setErrorText(res.error || "Could not install FFmpeg");
      } else if (res.settings) {
        setSettings(res.settings);
      } else {
        await loadState();
      }
    } catch (err) {
      setErrorText(err instanceof Error ? err.message : "Failed to install FFmpeg");
    } finally {
      setInstallingFfmpeg(false);
    }
  };

  const handleOneClickSignIn = async () => {
    setSigningIn(true);
    setErrorText("");
    setTestResult(null);
    try {
      let accountId = primaryAccount?.id || "";
      if (!accountId) {
        const created = await createGeminiAccount("Main Gemini Pro", true);
        accountId = created.id;
      }
      await startGeminiLogin(accountId);
      setActiveLoginAccountId(accountId);
    } catch (err) {
      setErrorText(err instanceof Error ? err.message : "Could not launch browser sign-in");
    } finally {
      setSigningIn(false);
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
      if (target === "facebook") {
        if (fbPageId.trim()) overrides.facebook_page_id = fbPageId.trim();
        if (fbPageToken.trim()) overrides.facebook_page_token = fbPageToken.trim();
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
      if (fbPageId.trim()) values.facebook_page_id = fbPageId.trim();
      if (fbPageToken.trim()) values.facebook_page_token = fbPageToken.trim();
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
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-2 text-[13px] font-semibold text-slate-900 khmer-safe">
                  <ShieldCheck className="h-4 w-4 text-[#4F46E5]" />
                  <span>{t("wizard.systemCheck")}</span>
                </div>
                <button
                  type="button"
                  onClick={() => void loadState()}
                  disabled={loading}
                  className="inline-flex items-center gap-1.5 border border-slate-200 bg-white px-2.5 py-1 text-[12px] text-slate-700 hover:bg-slate-50 rounded-[2px]"
                >
                  <RefreshCw className={`h-3.5 w-3.5 ${loading ? "animate-spin" : ""}`} />
                  <span>{t("common.refresh")}</span>
                </button>
              </div>

              <div className="divide-y divide-slate-200 border border-slate-200 rounded-[3px]">
                <div className="flex items-center justify-between px-4 py-3">
                  <div>
                    <p className="text-[13px] font-medium text-slate-900 khmer-safe">
                      {lang === "km" ? "កម្មវិធីបង្កើតវីដេអូ (FFmpeg)" : "Video Engine (FFmpeg)"}
                    </p>
                    <p className="text-[12px] text-slate-500 khmer-safe">
                      {readiness?.ffmpegReady
                        ? lang === "km"
                          ? "រួចរាល់សម្រាប់កាត់ត និងផ្គុំវីដេអូ"
                          : "Ready for video rendering and audio mixing"
                        : lang === "km"
                        ? "មិនទាន់មាន FFmpeg ទេ — ចុចដំឡើងស្វ័យប្រវត្តិដោយ ១ ចុច"
                        : "Not found — click once to download automatically"}
                    </p>
                  </div>
                  {readiness?.ffmpegReady ? (
                    <span className="inline-flex items-center gap-1.5 text-[12px] font-medium text-emerald-700">
                      <span className="h-2 w-2 rounded-full bg-emerald-500" />
                      {t("status.ready")}
                    </span>
                  ) : (
                    <button
                      type="button"
                      onClick={() => void handleInstallFfmpeg()}
                      disabled={installingFfmpeg}
                      className="inline-flex items-center gap-1.5 bg-[#4F46E5] px-3 py-1.5 text-[12px] font-medium text-white hover:bg-indigo-700 disabled:opacity-60 rounded-[2px]"
                    >
                      {installingFfmpeg ? (
                        <Loader2 className="h-3.5 w-3.5 animate-spin" />
                      ) : (
                        <Download className="h-3.5 w-3.5" />
                      )}
                      <span className="khmer-safe">
                        {installingFfmpeg
                          ? lang === "km"
                            ? "កំពុងដំឡើង..."
                            : "Installing..."
                          : lang === "km"
                          ? "ដំឡើង FFmpeg ស្វ័យប្រវត្តិ"
                          : "Install FFmpeg"}
                      </span>
                    </button>
                  )}
                </div>

                <div className="flex items-center justify-between px-4 py-3">
                  <div>
                    <p className="text-[13px] font-medium text-slate-900 khmer-safe">
                      {lang === "km" ? "កម្មវិធីរុករក (Chrome / Edge)" : "Browser (Chrome / Edge)"}
                    </p>
                    <p className="text-[12px] text-slate-500 khmer-safe">
                      {readiness?.browserReady
                        ? lang === "km"
                          ? "រកឃើញកម្មវិធីរុករកសម្រាប់ភ្ជាប់ Gemini ដោយ ១ ចុច"
                          : "Detected for 1-click Gemini sign-in"
                        : lang === "km"
                        ? "ត្រូវការ Google Chrome ឬ Edge ដើម្បីចូល Gemini"
                        : "Install Google Chrome or Edge to use 1-click sign-in"}
                    </p>
                  </div>
                  <span
                    className={`inline-flex items-center gap-1.5 text-[12px] font-medium ${
                      readiness?.browserReady ? "text-emerald-700" : "text-amber-700"
                    }`}
                  >
                    <span
                      className={`h-2 w-2 rounded-full ${
                        readiness?.browserReady ? "bg-emerald-500" : "bg-amber-500"
                      }`}
                    />
                    {readiness?.browserReady ? t("status.ready") : t("status.needsAction")}
                  </span>
                </div>

                <div className="flex items-center justify-between px-4 py-3">
                  <div>
                    <p className="text-[13px] font-medium text-slate-900 khmer-safe">
                      {lang === "km" ? "ឃ្លាំងទិន្នន័យសុវត្ថិភាព" : "Encrypted Local Storage"}
                    </p>
                    <p className="text-[12px] text-slate-500 khmer-safe">
                      {lang === "km"
                        ? "គម្រោង និងពាក្យសម្ងាត់ត្រូវបានរក្សាទុកក្នុងម៉ាស៊ីនអ្នកផ្ទាល់"
                        : "Projects and tokens stay encrypted on your computer"}
                    </p>
                  </div>
                  <span className="inline-flex items-center gap-1.5 text-[12px] font-medium text-emerald-700">
                    <span className="h-2 w-2 rounded-full bg-emerald-500" />
                    {t("status.ready")}
                  </span>
                </div>
              </div>
            </div>
          )}

          {step === 3 && (
            <div className="space-y-4">
              <div className="rounded-[3px] border border-slate-200 p-4 space-y-3">
                <div className="flex items-center justify-between">
                  <div>
                    <h3 className="text-[14px] font-semibold text-slate-900 khmer-safe">
                      {lang === "km"
                        ? "ភ្ជាប់គណនី Google របស់អ្នក"
                        : "Connect your Google Account"}
                    </h3>
                    <p className="text-[12px] text-slate-500 khmer-safe mt-0.5">
                      {lang === "km"
                        ? "ចុចប៊ូតុងខាងក្រោមដើម្បីបើក Chrome និងចូលគណនី Google Gemini របស់អ្នក។"
                        : "Click below to open Chrome and sign in to Google Gemini. Once signed in, come right back here."}
                    </p>
                  </div>
                  <span
                    className={`inline-flex items-center gap-1.5 text-[12px] font-medium ${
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
                    onClick={() => void handleOneClickSignIn()}
                    disabled={signingIn || Boolean(activeLoginAccountId)}
                    className="inline-flex items-center gap-2 bg-[#4F46E5] px-4 py-2.5 text-[13px] font-medium text-white hover:bg-indigo-700 disabled:opacity-60 rounded-[3px]"
                  >
                    {signingIn || activeLoginAccountId ? (
                      <Loader2 className="h-4 w-4 animate-spin" />
                    ) : (
                      <ExternalLink className="h-4 w-4" />
                    )}
                    <span className="khmer-safe">
                      {activeLoginAccountId
                        ? lang === "km"
                          ? "កំពុងរង់ចាំការចូលគណនីក្នុង Chrome..."
                          : "Waiting for Chrome sign-in..."
                        : lang === "km"
                          ? "ចូលគណនី Google"
                          : "Sign in with Google"}
                    </span>
                  </button>
                  {activeLoginAccountId && (
                    <button
                      type="button"
                      onClick={() => setActiveLoginAccountId(null)}
                      className="inline-flex items-center gap-1.5 border border-slate-200 bg-white px-3 py-2 text-[12px] font-medium text-slate-600 hover:bg-slate-50 rounded-[3px]"
                    >
                      <span className="khmer-safe">{lang === "km" ? "បោះបង់" : "Cancel"}</span>
                    </button>
                  )}
                </div>
                {activeLoginAccountId && (
                  <p className="text-[12px] text-indigo-700 bg-indigo-50 border border-indigo-200 rounded-[2px] px-3 py-2 khmer-safe">
                    {lang === "km"
                      ? "ផ្ទាំង Chrome បានបើកហើយ — សូមចូលគណនី Google របស់អ្នកក្នុងផ្ទាំងនោះ ហើយវានឹងភ្ជាប់ដោយស្វ័យប្រវត្តិ។"
                      : "Chrome sign-in window opened — finish signing into your Google account in the browser window and this screen will connect automatically."}
                  </p>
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
                      ? "▾ លាក់ជម្រើស API Key"
                      : "▾ Hide API Key option"
                    : lang === "km"
                      ? "▸ ជម្រើសបន្ថែម៖ ប្រើ Gemini API Key ជំនួសវិញ"
                      : "▸ Advanced: Use a Gemini API Key instead"}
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
            <div className="space-y-4">
              <p className="text-[13px] text-slate-600 khmer-safe">
                {lang === "km"
                  ? "ជំហាននេះជាជម្រើសបន្ថែម។ អ្នកអាចរំលងវាឥឡូវនេះ ហើយភ្ជាប់ Facebook ឬ YouTube ពេលក្រោយក្នុងទំព័រការកំណត់។"
                  : "This step is optional. You can skip it now and connect Facebook or YouTube later in Settings."}
              </p>

              <div className="rounded-[3px] border border-slate-200 p-4 space-y-3">
                <div className="flex items-center justify-between">
                  <span className="text-[13px] font-semibold text-slate-900">
                    Facebook Page
                  </span>
                  <button
                    type="button"
                    onClick={() => void handleTest("facebook")}
                    disabled={testingTarget === "facebook"}
                    className="inline-flex items-center gap-1.5 border border-slate-200 bg-white px-2.5 py-1 text-[12px] font-medium text-slate-700 hover:bg-slate-50 rounded-[2px]"
                  >
                    {testingTarget === "facebook" ? (
                      <Loader2 className="h-3.5 w-3.5 animate-spin" />
                    ) : (
                      <Play className="h-3.5 w-3.5" />
                    )}
                    <span className="khmer-safe">{t("wizard.testConnection")}</span>
                  </button>
                </div>
                <div className="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
                  <input
                    type="text"
                    value={fbPageId}
                    onChange={(e) => setFbPageId(e.target.value)}
                    placeholder="Facebook Page ID"
                    className="border border-slate-300 bg-white px-3 py-1.5 text-[12px] rounded-[2px] focus:border-[#4F46E5] focus:outline-none"
                  />
                  <input
                    type="password"
                    value={fbPageToken}
                    onChange={(e) => setFbPageToken(e.target.value)}
                    placeholder={
                      settings?.secretsSet?.facebook_page_token
                        ? settings.maskedSecrets.facebook_page_token
                        : "Page Access Token"
                    }
                    className="border border-slate-300 bg-white px-3 py-1.5 text-[12px] rounded-[2px] focus:border-[#4F46E5] focus:outline-none"
                  />
                </div>
                {testResult && testResult.target === "facebook" && (
                  <div
                    className={`rounded-[2px] border px-3 py-2 text-[12px] ${
                      testResult.ok
                        ? "border-emerald-200 bg-emerald-50 text-emerald-800"
                        : "border-amber-200 bg-amber-50 text-amber-900"
                    }`}
                  >
                    {testResult.message}
                  </div>
                )}
              </div>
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
