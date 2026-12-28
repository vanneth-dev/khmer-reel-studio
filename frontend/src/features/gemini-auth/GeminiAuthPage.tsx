import React, { useCallback, useEffect, useState } from "react";
import {
  Activity,
  ChevronDown,
  ChevronRight,
  ExternalLink,
  Globe,
  KeyRound,
  Loader2,
  LogIn,
  Monitor,
  Plus,
  RefreshCw,
  Save,
  Send,
  ShieldCheck,
  Sparkles,
  Star,
  Trash2,
  X,
} from "lucide-react";
import { useI18n } from "../../shared/i18n/I18nContext";
import { extractErrorMessage } from "../../shared/types/studio";
import { FriendlyErrorBanner } from "../../shared/components/FriendlyErrorBanner";
import {
  activateGeminiAccount,
  askGeminiWeb,
  cancelGeminiLogin,
  checkAllGeminiAccounts,
  checkGeminiAccount,
  createGeminiAccount,
  deleteGeminiAccount,
  getGeminiAuthStatus,
  getGeminiLoginStatus,
  importGeminiCookies,
  openGeminiDefaultBrowser,
  openMacPrivacySettings,
  saveGeminiEngineConfig,
  startGeminiLogin,
  updateGeminiAccount,
  type GeminiAuthAccount,
  type GeminiAuthStatus,
  type GeminiLoginSession,
} from "./api";
import { SignInProgressCard } from "./SignInProgressCard";

function formatRelativeTime(iso: string): string {
  if (!iso) return "—";
  const ts = Date.parse(iso);
  if (Number.isNaN(ts)) return iso;
  const diffSec = Math.round((ts - Date.now()) / 1000);
  if (Math.abs(diffSec) < 60) {
    return diffSec >= 0 ? `in ${diffSec}s` : `${Math.abs(diffSec)}s ago`;
  }
  const diffMin = Math.round(diffSec / 60);
  if (Math.abs(diffMin) < 60) {
    return diffMin >= 0 ? `in ${diffMin}m` : `${Math.abs(diffMin)}m ago`;
  }
  const diffHr = Math.round(diffMin / 60);
  if (Math.abs(diffHr) < 48) {
    return diffHr >= 0 ? `in ${diffHr}h` : `${Math.abs(diffHr)}h ago`;
  }
  const diffDay = Math.round(diffHr / 24);
  if (Math.abs(diffDay) < 60) {
    return diffDay >= 0 ? `in ${diffDay}d` : `${Math.abs(diffDay)}d ago`;
  }
  return new Date(ts).toLocaleDateString();
}

export const GeminiAuthPage: React.FC = () => {
  const { t } = useI18n();
  const [status, setStatus] = useState<GeminiAuthStatus | null>(null);
  const [loading, setLoading] = useState(true);
  const [busyAll, setBusyAll] = useState(false);
  const [busyId, setBusyId] = useState<string | null>(null);
  const [quickSigningIn, setQuickSigningIn] = useState<"chrome" | "desktop" | null>(null);
  const [lastMode, setLastMode] = useState<"chrome" | "desktop">("chrome");
  const [lastAccountId, setLastAccountId] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);
  const [activeLogin, setActiveLogin] = useState<GeminiLoginSession | null>(null);

  const [showAdvanced, setShowAdvanced] = useState(false);
  const [newLabel, setNewLabel] = useState("");
  const [autoKeepAliveNew, setAutoKeepAliveNew] = useState(true);
  const [creating, setCreating] = useState(false);
  const [selectedChromeProfile, setSelectedChromeProfile] = useState<string>("fresh");
  const [customBrowserPath, setCustomBrowserPath] = useState("");
  const [savingEngine, setSavingEngine] = useState(false);
  const [cookieModalId, setCookieModalId] = useState<string | null>(null);
  const [cookieInput, setCookieInput] = useState("");
  const [importingCookies, setImportingCookies] = useState(false);

  const [assistPrompt, setAssistPrompt] = useState("");
  const [assistAccountId, setAssistAccountId] = useState("");
  const [assistBusy, setAssistBusy] = useState(false);
  const [assistReply, setAssistReply] = useState<{
    text: string;
    accountLabel: string;
  } | null>(null);

  const loadStatus = useCallback(async () => {
    try {
      const data = await getGeminiAuthStatus();
      setStatus(data);
      setCustomBrowserPath(data.savedBrowserPath || data.browserPath || "");
      if (data.platform !== "windows" && data.chromeProfiles && data.chromeProfiles.length > 0) {
        setSelectedChromeProfile((prev) =>
          prev === "fresh" ? data.chromeProfiles![0].id : prev,
        );
      }
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadStatus();
  }, [loadStatus]);

  useEffect(() => {
    if (!activeLogin || activeLogin.status !== "waiting_browser") {
      return;
    }
    const timer = window.setInterval(async () => {
      try {
        const res = await getGeminiLoginStatus(activeLogin.accountId);
        if (res.session) {
          setActiveLogin(res.session);
          if (res.session.status !== "waiting_browser") {
            window.clearInterval(timer);
            await loadStatus();
            if (res.session.status === "authenticated") {
              setNotice(res.session.output || t("gemini.connectedSuccess"));
            }
          }
        }
      } catch {
        window.clearInterval(timer);
      }
    }, 1200);
    return () => window.clearInterval(timer);
  }, [activeLogin, loadStatus, t]);

  const statusMeta = (st: string) => {
    switch (st) {
      case "healthy":
        return {
          label: t("gemini.connected"),
          dotClass: "bg-[#16A34A]",
          textClass: "text-[#15803D]",
        };
      case "expiring":
        return {
          label: t("gemini.refreshingSoon"),
          dotClass: "bg-[#D97706]",
          textClass: "text-[#B45309]",
        };
      case "expired":
        return {
          label: t("gemini.signInAgain"),
          dotClass: "bg-[#DC2626]",
          textClass: "text-[#B91C1C]",
        };
      case "error":
        return {
          label: t("gemini.needsAttention"),
          dotClass: "bg-[#DC2626]",
          textClass: "text-[#B91C1C]",
        };
      default:
        return {
          label: t("gemini.notConnected"),
          dotClass: "bg-[#64748B]",
          textClass: "text-[var(--studio-muted)]",
        };
    }
  };

  const accounts = status?.accounts ?? [];
  const primaryAccount = accounts.find((a) => a.isActive) || accounts[0] || null;
  const isWaitingLogin = activeLogin?.status === "waiting_browser";

  const startLoginFlow = async (accountId: string, mode: "chrome" | "desktop") => {
    setError(null);
    setNotice(null);
    setLastMode(mode);
    setLastAccountId(accountId);
    const chromeProfile =
      status?.platform === "windows" ? undefined : selectedChromeProfile;
    const sess = await startGeminiLogin(accountId, { mode, chromeProfile });
    setActiveLogin(sess);
  };

  const handleQuickSignIn = async (mode: "chrome" | "desktop") => {
    setQuickSigningIn(mode);
    setError(null);
    setNotice(null);
    try {
      let accountId = primaryAccount?.id || "";
      if (!accountId) {
        const created = await createGeminiAccount("Main Gemini Pro", true);
        accountId = created.id;
        await loadStatus();
      }
      await startLoginFlow(accountId, mode);
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setQuickSigningIn(null);
    }
  };

  const handleAccountSignIn = async (acc: GeminiAuthAccount, mode: "chrome" | "desktop") => {
    setBusyId(acc.id);
    try {
      await startLoginFlow(acc.id, mode);
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setBusyId(null);
    }
  };

  const handleCancelLogin = async () => {
    if (!activeLogin) return;
    try {
      await cancelGeminiLogin(activeLogin.accountId);
      setActiveLogin(null);
      await loadStatus();
    } catch (err) {
      setError(extractErrorMessage(err));
    }
  };

  const handleRetryLogin = async () => {
    const targetId = lastAccountId || primaryAccount?.id;
    if (!targetId) {
      await handleQuickSignIn(lastMode);
      return;
    }
    setBusyId(targetId);
    try {
      await startLoginFlow(targetId, lastMode);
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setBusyId(null);
    }
  };

  const handleOpenDefaultBrowser = async () => {
    setError(null);
    try {
      await openGeminiDefaultBrowser();
      setNotice(t("gemini.defaultBrowserHint"));
    } catch (err) {
      setError(extractErrorMessage(err));
    }
  };

  const handleCheckAll = async () => {
    setBusyAll(true);
    setError(null);
    setNotice(null);
    try {
      const updated = await checkAllGeminiAccounts();
      await loadStatus();
      const healthy = updated.filter(
        (a) => a.status === "healthy" || a.status === "expiring",
      ).length;
      setNotice(`${healthy}/${updated.length} ${t("gemini.connected")}`);
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setBusyAll(false);
    }
  };

  const handleCheck = async (id: string) => {
    setBusyId(id);
    setError(null);
    try {
      await checkGeminiAccount(id);
      await loadStatus();
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setBusyId(null);
    }
  };

  const handleActivate = async (id: string) => {
    setBusyId(id);
    setError(null);
    try {
      await activateGeminiAccount(id);
      await loadStatus();
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setBusyId(null);
    }
  };

  const handleToggleKeepAlive = async (acc: GeminiAuthAccount) => {
    setBusyId(acc.id);
    setError(null);
    try {
      await updateGeminiAccount(acc.id, {
        autoKeepAlive: !acc.autoKeepAlive,
      });
      await loadStatus();
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setBusyId(null);
    }
  };

  const handleDelete = async (acc: GeminiAuthAccount) => {
    if (
      !window.confirm(
        `Remove "${acc.label}"${acc.email ? ` (${acc.email})` : ""} and delete its local session?`,
      )
    ) {
      return;
    }
    setBusyId(acc.id);
    setError(null);
    try {
      await deleteGeminiAccount(acc.id);
      await loadStatus();
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setBusyId(null);
    }
  };

  const handleCreateAccount = async (e: React.FormEvent) => {
    e.preventDefault();
    setCreating(true);
    setError(null);
    setNotice(null);
    try {
      const label =
        newLabel.trim() || `Gemini Account #${(status?.accounts.length ?? 0) + 1}`;
      await createGeminiAccount(label, autoKeepAliveNew);
      setNewLabel("");
      await loadStatus();
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setCreating(false);
    }
  };

  const handleSaveEngine = async (e: React.FormEvent) => {
    e.preventDefault();
    setSavingEngine(true);
    setError(null);
    setNotice(null);
    try {
      const next = await saveGeminiEngineConfig({
        browserPath: customBrowserPath.trim(),
        obscuraPath: status?.savedObscuraPath || "",
      });
      setStatus(next);
      setCustomBrowserPath(next.savedBrowserPath || next.browserPath || "");
      if (next.browserInstalled) {
        setNotice(`${next.browserName || "Browser"} is ready.`);
      } else {
        setError(t("gemini.noBrowserDesc"));
      }
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setSavingEngine(false);
    }
  };

  const handleImportCookies = async (e: React.FormEvent, id: string) => {
    e.preventDefault();
    if (!cookieInput.trim()) return;
    setImportingCookies(true);
    setError(null);
    setNotice(null);
    try {
      await importGeminiCookies(id, cookieInput.trim());
      setCookieModalId(null);
      setCookieInput("");
      await loadStatus();
      setNotice(t("gemini.connectedSuccess"));
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setImportingCookies(false);
    }
  };

  const handleAskAssist = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!assistPrompt.trim()) return;
    setAssistBusy(true);
    setError(null);
    try {
      const res = await askGeminiWeb(assistPrompt.trim(), assistAccountId);
      setAssistReply({
        text: res.reply,
        accountLabel: res.account.email
          ? `${res.account.label} (${res.account.email})`
          : res.account.label,
      });
      await loadStatus();
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setAssistBusy(false);
    }
  };

  return (
    <div
      className="space-y-4"
      style={{ fontFamily: "'Kantumruy Pro', 'Inter', sans-serif" }}
    >
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 className="text-base font-semibold tracking-tight text-[var(--studio-ink)] flex items-center gap-2 khmer-safe">
            <ShieldCheck className="h-4 w-4 text-[var(--studio-primary)]" />
            {t("gemini.title")}
          </h2>
          <p className="text-xs text-[var(--studio-muted)] mt-0.5 khmer-safe">
            {t("gemini.subtitle")}
          </p>
        </div>

        <button
          type="button"
          onClick={handleCheckAll}
          disabled={busyAll || accounts.length === 0}
          className="h-8 inline-flex items-center gap-1.5 px-3 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-[var(--studio-surface)] hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] disabled:opacity-50"
        >
          <RefreshCw className={`h-3.5 w-3.5 ${busyAll ? "animate-spin" : ""}`} />
          <span className="khmer-safe">
            {busyAll ? t("gemini.checking") : t("gemini.refreshAll")}
          </span>
        </button>
      </div>

      {!loading && status && !status.browserInstalled && !status.desktopAppInstalled && (
        <div className="studio-card p-3.5 border-[var(--studio-danger-border)] bg-[var(--studio-danger-bg)] flex flex-wrap items-center justify-between gap-2.5">
          <div className="space-y-0.5">
            <div className="flex items-center gap-2 text-xs font-semibold text-[var(--studio-danger-ink)] khmer-safe">
              <Globe className="h-4 w-4 shrink-0" />
              {t("gemini.noBrowserTitle")}
            </div>
            <p className="text-xs text-[var(--studio-secondary)] khmer-safe">
              {t("gemini.noBrowserDesc")}
            </p>
          </div>
          <a
            href="https://www.google.com/chrome/"
            target="_blank"
            rel="noreferrer"
            className="h-8 inline-flex items-center gap-1.5 px-3 text-xs font-medium rounded-[3px] bg-[var(--studio-primary)] text-white hover:bg-[var(--studio-primary-hover)]"
          >
            <span className="khmer-safe">{t("gemini.downloadChrome")}</span>
            <ExternalLink className="h-3 w-3" />
          </a>
        </div>
      )}

      {error && (
        <FriendlyErrorBanner
          rawError={error}
          onDismiss={() => setError(null)}
          onRetry={() => void handleRetryLogin()}
        />
      )}

      {notice && (
        <div className="p-3 rounded-[3px] bg-emerald-50 border border-emerald-200 text-xs text-emerald-800 khmer-safe">
          {notice}
        </div>
      )}

      {/* Primary 1-Click Sign-In Card */}
      <div className="studio-card p-4 space-y-3">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="space-y-1">
            <div className="flex items-center gap-2 text-sm font-semibold text-[var(--studio-ink)] khmer-safe">
              <span
                className={`h-2.5 w-2.5 rounded-full ${
                  (status?.healthyCount ?? 0) > 0 ? "bg-[#16A34A]" : "bg-[#D97706]"
                }`}
              />
              {(status?.healthyCount ?? 0) > 0
                ? `${t("gemini.connected")}${primaryAccount?.email ? ` · ${primaryAccount.email}` : ""}`
                : t("gemini.notConnected")}
            </div>
            {(status?.desktopAppInstalled || status?.desktopAppRunning) && (
              <p className="text-[11px] text-emerald-700 khmer-safe">
                {status.desktopAppRunning
                  ? `${t("gemini.desktopDetected")} · ${t("gemini.desktopRunning")}`
                  : t("gemini.desktopDetected")}
              </p>
            )}
            {status?.liveChromeConnected ? (
              <p className="text-[11px] text-emerald-700 khmer-safe">
                {status.liveChromeBrowser || "Google Chrome"} · {t("gemini.liveChromeReady")}
              </p>
            ) : status?.liveChromePermissionDenied ? (
              <div className="flex flex-wrap items-center gap-2 text-[11px] text-amber-800 khmer-safe">
                <span>{t("gemini.liveChromePermissionHint")}</span>
                <button
                  type="button"
                  onClick={() => void openMacPrivacySettings()}
                  className="inline-flex items-center gap-1 rounded-[2px] border border-amber-300 bg-amber-50 px-2 py-0.5 text-[11px] font-medium text-amber-900 hover:bg-amber-100"
                >
                  <ExternalLink className="h-3 w-3" />
                  <span>{t("gemini.openPrivacySettings")}</span>
                </button>
              </div>
            ) : !loading && status ? (
              <p className="text-[11px] text-amber-800 khmer-safe">
                {t("gemini.liveChromeNeededTitle")}:{" "}
                <code className="rounded-[2px] border border-amber-200 bg-amber-50 px-1.5 py-0.5 font-mono text-[10px]">
                  {status.liveChromeHintUrl || "chrome://inspect/#remote-debugging"}
                </code>
              </p>
            ) : null}
          </div>

          <div className="flex flex-wrap items-center gap-2">
            <button
              type="button"
              onClick={() => void handleQuickSignIn("chrome")}
              disabled={quickSigningIn !== null || isWaitingLogin || !status?.browserInstalled}
              className="h-9 inline-flex items-center gap-2 px-4 text-xs font-semibold rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white disabled:opacity-50"
            >
              {quickSigningIn === "chrome" ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : (
                <LogIn className="h-4 w-4" />
              )}
              <span className="khmer-safe">
                {t("gemini.signInChrome")}
                {status?.browserName ? ` (${status.browserName})` : ""}
              </span>
            </button>

            <button
              type="button"
              onClick={() => void handleQuickSignIn("desktop")}
              disabled={
                quickSigningIn !== null ||
                isWaitingLogin ||
                (!status?.desktopAppInstalled && !status?.browserInstalled)
              }
              className="h-9 inline-flex items-center gap-2 px-3.5 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] disabled:opacity-50"
            >
              {quickSigningIn === "desktop" ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : (
                <Monitor className="h-4 w-4 text-[var(--studio-primary)]" />
              )}
              <span className="khmer-safe">{t("gemini.signInDesktop")}</span>
              {(status?.desktopAppInstalled || status?.desktopAppRunning) && (
                <span className="h-2 w-2 rounded-full bg-[#16A34A]" />
              )}
            </button>
          </div>
        </div>

        {activeLogin && (
          <SignInProgressCard
            session={activeLogin}
            onCancel={() => void handleCancelLogin()}
            onRetry={() => void handleRetryLogin()}
            onOpenDefaultBrowser={() => void handleOpenDefaultBrowser()}
            onOpenPrivacySettings={() => void openMacPrivacySettings()}
          />
        )}
      </div>

      {/* Connected Accounts List */}
      {!loading && accounts.length > 0 && (
        <div className="space-y-2.5">
          {accounts.map((acc) => {
            const meta = statusMeta(acc.status);
            const isBusy = busyId === acc.id;
            return (
              <div
                key={acc.id}
                className={`studio-card p-3.5 space-y-2.5 ${
                  acc.isActive ? "border-[var(--studio-primary)]" : ""
                }`}
              >
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div className="space-y-0.5 min-w-0">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className={`h-2 w-2 rounded-full shrink-0 ${meta.dotClass}`} />
                      <span className="text-sm font-semibold text-[var(--studio-ink)]">
                        {acc.label}
                      </span>
                      <span className={`text-xs font-medium khmer-safe ${meta.textClass}`}>
                        {meta.label}
                      </span>
                      {acc.isActive && (
                        <span className="px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-wide rounded-[2px] bg-[var(--studio-indigo-soft)] text-[var(--studio-indigo-ink)] border border-[var(--studio-indigo-border)] khmer-safe">
                          {t("gemini.primary")}
                        </span>
                      )}
                      {acc.activeModel && (
                        <span className="inline-flex items-center gap-1 px-1.5 py-0.5 text-[10px] font-semibold rounded-[2px] bg-[#FDF4FF] text-[#A21CAF] border border-[#F5D0FE]">
                          <Sparkles className="h-2.5 w-2.5" />
                          {acc.activeModel}
                        </span>
                      )}
                    </div>
                    <div className="text-xs text-[var(--studio-secondary)]">
                      {acc.email || t("gemini.notConnected")}
                      {acc.lastCheckedAt && (
                        <span className="ml-2 text-[11px] text-[var(--studio-muted)]">
                          · {formatRelativeTime(acc.lastCheckedAt)}
                        </span>
                      )}
                    </div>
                  </div>

                  <div className="flex flex-wrap items-center gap-1.5">
                    <button
                      type="button"
                      onClick={() => void handleAccountSignIn(acc, "chrome")}
                      disabled={isBusy || isWaitingLogin || !status?.browserInstalled}
                      className="h-7 inline-flex items-center gap-1 px-2.5 text-xs font-medium rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white disabled:opacity-50"
                    >
                      <LogIn className="h-3 w-3" />
                      <span className="khmer-safe">
                        {acc.status === "healthy"
                          ? t("gemini.reconnect")
                          : t("gemini.signInChrome")}
                      </span>
                    </button>

                    <button
                      type="button"
                      onClick={() => void handleCheck(acc.id)}
                      disabled={isBusy}
                      className="h-7 inline-flex items-center gap-1 px-2 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] disabled:opacity-50"
                    >
                      <Activity className="h-3 w-3" />
                      <span className="khmer-safe">{t("gemini.checkNow")}</span>
                    </button>

                    {!acc.isActive && (
                      <button
                        type="button"
                        onClick={() => void handleActivate(acc.id)}
                        disabled={isBusy}
                        className="h-7 inline-flex items-center gap-1 px-2 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] disabled:opacity-50"
                      >
                        <Star className="h-3 w-3" />
                        <span className="khmer-safe">{t("gemini.setPrimary")}</span>
                      </button>
                    )}

                    <button
                      type="button"
                      onClick={() => void handleDelete(acc)}
                      disabled={isBusy}
                      className="h-7 w-7 inline-flex items-center justify-center rounded-[3px] border border-[var(--studio-danger-border)] bg-[var(--studio-danger-bg)] text-[var(--studio-danger-ink)] disabled:opacity-50"
                      title="Delete account"
                    >
                      <Trash2 className="h-3.5 w-3.5" />
                    </button>
                  </div>
                </div>

                {cookieModalId === acc.id && (
                  <form
                    onSubmit={(e) => handleImportCookies(e, acc.id)}
                    className="p-3 rounded-[3px] bg-[var(--studio-surface-subtle)] border border-[var(--studio-indigo-border)] space-y-2"
                  >
                    <div className="flex items-center justify-between">
                      <span className="text-xs font-semibold text-[var(--studio-ink)]">
                        Manual Cookie Import
                      </span>
                      <button
                        type="button"
                        onClick={() => setCookieModalId(null)}
                        className="h-5 w-5 inline-flex items-center justify-center rounded-[3px] text-[var(--studio-muted)]"
                      >
                        <X className="h-3 w-3" />
                      </button>
                    </div>
                    <textarea
                      rows={3}
                      value={cookieInput}
                      onChange={(e) => setCookieInput(e.target.value)}
                      placeholder="Paste Cookie header or JSON array"
                      className="w-full p-2 text-[11px] font-mono rounded-[3px] border border-[var(--studio-border)] bg-white"
                    />
                    <div className="flex justify-end">
                      <button
                        type="submit"
                        disabled={importingCookies || !cookieInput.trim()}
                        className="h-7 inline-flex items-center gap-1 px-3 text-xs font-medium rounded-[3px] bg-[var(--studio-primary)] text-white disabled:opacity-50"
                      >
                        <KeyRound className="h-3 w-3" />
                        {importingCookies ? "Saving..." : "Save & Verify"}
                      </button>
                    </div>
                  </form>
                )}
              </div>
            );
          })}
        </div>
      )}

      {/* Collapsed Advanced Settings (keeps power tools accessible without clutter) */}
      <div className="studio-card overflow-hidden">
        <button
          type="button"
          onClick={() => setShowAdvanced((v) => !v)}
          className="w-full flex items-center justify-between px-4 py-2.5 text-xs font-medium text-[var(--studio-secondary)] hover:bg-[var(--studio-surface-subtle)]"
        >
          <span className="flex items-center gap-1.5 khmer-safe">
            {showAdvanced ? (
              <ChevronDown className="h-3.5 w-3.5" />
            ) : (
              <ChevronRight className="h-3.5 w-3.5" />
            )}
            {showAdvanced ? t("gemini.hideAdvanced") : t("gemini.advancedOptions")}
          </span>
        </button>

        {showAdvanced && (
          <div className="border-t border-[var(--studio-border)] p-4 space-y-4">
            {/* Add Backup Account */}
            <form onSubmit={handleCreateAccount} className="flex flex-wrap items-end gap-2.5">
              <label className="flex-1 min-w-[200px]">
                <span className="text-xs font-medium text-[var(--studio-secondary)] khmer-safe">
                  {t("gemini.addAccount")}
                </span>
                <input
                  type="text"
                  value={newLabel}
                  onChange={(e) => setNewLabel(e.target.value)}
                  placeholder={t("gemini.addAccountPlaceholder")}
                  className="mt-1 w-full h-8 px-2.5 text-xs rounded-[3px] border border-[var(--studio-border)] bg-white focus:outline-none focus:border-[var(--studio-primary)]"
                />
              </label>

              <label className="h-8 inline-flex items-center gap-2 px-2.5 rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] text-xs text-[var(--studio-secondary)] cursor-pointer select-none">
                <input
                  type="checkbox"
                  checked={autoKeepAliveNew}
                  onChange={(e) => setAutoKeepAliveNew(e.target.checked)}
                  className="rounded-[2px]"
                />
                Auto Keep-Alive
              </label>

              <button
                type="submit"
                disabled={creating}
                className="h-8 inline-flex items-center gap-1.5 px-3 text-xs font-medium rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white disabled:opacity-50"
              >
                <Plus className="h-3.5 w-3.5" />
                <span className="khmer-safe">{creating ? "..." : t("gemini.addAccount")}</span>
              </button>
            </form>

            {/* Chrome Profile Picker (macOS / Linux only — disabled on Windows to avoid DPAPI/locking) */}
            {status?.platform !== "windows" && (status?.chromeProfiles?.length ?? 0) > 0 && (
              <div className="flex flex-wrap items-center justify-between gap-2 pt-2 border-t border-[var(--studio-border)]">
                <span className="text-xs font-medium text-[var(--studio-secondary)]">
                  Chrome Profile
                </span>
                <select
                  value={selectedChromeProfile}
                  onChange={(e) => setSelectedChromeProfile(e.target.value)}
                  className="h-8 px-2.5 text-xs rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-[var(--studio-ink)] min-w-[220px]"
                >
                  <option value="fresh">Fresh Isolated Profile</option>
                  {status?.chromeProfiles?.map((p) => (
                    <option key={p.id} value={p.id}>
                      {p.browser} · {p.displayName}
                      {p.email ? ` (${p.email})` : ""}
                    </option>
                  ))}
                </select>
              </div>
            )}

            {/* Custom Browser Path */}
            <form
              onSubmit={handleSaveEngine}
              className="flex flex-wrap items-end gap-2 pt-2 border-t border-[var(--studio-border)]"
            >
              <label className="flex-1 min-w-[240px]">
                <span className="text-xs font-medium text-[var(--studio-secondary)]">
                  Custom Browser Path (optional)
                </span>
                <input
                  type="text"
                  value={customBrowserPath}
                  onChange={(e) => setCustomBrowserPath(e.target.value)}
                  placeholder="Auto-detected"
                  className="mt-1 w-full h-8 px-2.5 text-xs font-mono rounded-[3px] border border-[var(--studio-border)] bg-white focus:outline-none focus:border-[var(--studio-primary)]"
                />
              </label>
              <button
                type="submit"
                disabled={savingEngine}
                className="h-8 inline-flex items-center gap-1.5 px-3 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)]"
              >
                <Save className="h-3.5 w-3.5" />
                {savingEngine ? "Saving..." : "Save"}
              </button>
              {primaryAccount && (
                <button
                  type="button"
                  onClick={() => {
                    setCookieModalId(
                      cookieModalId === primaryAccount.id ? null : primaryAccount.id,
                    );
                    setCookieInput("");
                  }}
                  className="h-8 inline-flex items-center gap-1.5 px-3 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)]"
                >
                  <KeyRound className="h-3.5 w-3.5" />
                  Import Cookies
                </button>
              )}
              {primaryAccount && (
                <label className="h-8 inline-flex items-center gap-1.5 px-2.5 text-xs text-[var(--studio-secondary)] cursor-pointer select-none">
                  <input
                    type="checkbox"
                    checked={primaryAccount.autoKeepAlive}
                    disabled={busyId === primaryAccount.id}
                    onChange={() => void handleToggleKeepAlive(primaryAccount)}
                    className="rounded-[2px]"
                  />
                  Auto Keep-Alive
                </label>
              )}
            </form>

            {/* Quick Test Ask Gemini */}
            <form
              onSubmit={handleAskAssist}
              className="space-y-2 pt-2 border-t border-[var(--studio-border)]"
            >
              <div className="flex flex-wrap items-center justify-between gap-2">
                <span className="text-xs font-semibold text-[var(--studio-ink)] flex items-center gap-1.5">
                  <Sparkles className="h-3.5 w-3.5 text-[var(--studio-primary)]" />
                  Quick Test: Ask Gemini
                </span>
                <select
                  value={assistAccountId}
                  onChange={(e) => setAssistAccountId(e.target.value)}
                  className="h-7 px-2 text-xs rounded-[3px] border border-[var(--studio-border)] bg-white text-[var(--studio-ink)]"
                >
                  <option value="">Auto</option>
                  {accounts.map((acc) => (
                    <option key={acc.id} value={acc.id}>
                      {acc.label}
                      {acc.email ? ` (${acc.email})` : ""}
                    </option>
                  ))}
                </select>
              </div>
              <div className="flex gap-2">
                <input
                  type="text"
                  value={assistPrompt}
                  onChange={(e) => setAssistPrompt(e.target.value)}
                  placeholder="Write a 1-sentence Khmer greeting..."
                  className="flex-1 h-8 px-2.5 text-xs rounded-[3px] border border-[var(--studio-border)] bg-white focus:outline-none focus:border-[var(--studio-primary)]"
                />
                <button
                  type="submit"
                  disabled={
                    assistBusy || !assistPrompt.trim() || (status?.healthyCount ?? 0) === 0
                  }
                  className="h-8 inline-flex items-center gap-1.5 px-3 text-xs font-medium rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white disabled:opacity-50"
                >
                  <Send className="h-3.5 w-3.5" />
                  {assistBusy ? "..." : "Test"}
                </button>
              </div>
              {assistReply && (
                <div className="p-2.5 rounded-[3px] bg-[var(--studio-surface-subtle)] border border-[var(--studio-border)] text-xs text-[var(--studio-ink)] whitespace-pre-wrap leading-relaxed">
                  <div className="text-[11px] text-[var(--studio-muted)] mb-1">
                    {assistReply.accountLabel}
                  </div>
                  {assistReply.text}
                </div>
              )}
            </form>
          </div>
        )}
      </div>
    </div>
  );
};
