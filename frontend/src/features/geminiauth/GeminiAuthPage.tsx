import React, { useCallback, useEffect, useState } from "react";
import {
  Activity,
  BookOpen,
  Check,
  Copy,
  ExternalLink,
  Globe,
  KeyRound,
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
import { extractErrorMessage } from "../../shared/types/studio";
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
  openGeminiDesktopApp,
  refreshGeminiAccount,
  saveGeminiEngineConfig,
  startGeminiLogin,
  updateGeminiAccount,
  type GeminiAuthAccount,
  type GeminiAuthStatus,
  type GeminiLoginSession,
} from "./api";

const CHROME_BREW_CMD = "brew install --cask google-chrome";
const CHROME_EXT_PATH =
  "/Users/vannethtak/Development/gemini-tts-studio/chrome-extension";
const OBSCURA_INSTALL_CMD =
  "curl --proto '=https' --tlsv1.2 -LsSf https://github.com/epicsagas/obscura-plugin/releases/latest/download/obscura-plugin-installer.sh | sh";

function formatRelativeTime(iso: string): string {
  if (!iso) return "Never";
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

function statusMeta(status: string): {
  label: string;
  dotClass: string;
  textClass: string;
} {
  switch (status) {
    case "healthy":
      return {
        label: "Healthy",
        dotClass: "bg-[#16A34A]",
        textClass: "text-[#15803D]",
      };
    case "expiring":
      return {
        label: "Expiring Soon",
        dotClass: "bg-[#D97706]",
        textClass: "text-[#B45309]",
      };
    case "expired":
      return {
        label: "Expired",
        dotClass: "bg-[#DC2626]",
        textClass: "text-[#B91C1C]",
      };
    case "error":
      return {
        label: "Error",
        dotClass: "bg-[#DC2626]",
        textClass: "text-[#B91C1C]",
      };
    default:
      return {
        label: "Needs Login",
        dotClass: "bg-[#64748B]",
        textClass: "text-[var(--studio-muted)]",
      };
  }
}

export const GeminiAuthPage: React.FC = () => {
  const [status, setStatus] = useState<GeminiAuthStatus | null>(null);
  const [loading, setLoading] = useState(true);
  const [busyAll, setBusyAll] = useState(false);
  const [busyId, setBusyId] = useState<string | null>(null);
  const [newLabel, setNewLabel] = useState("");
  const [autoKeepAliveNew, setAutoKeepAliveNew] = useState(true);
  const [creating, setCreating] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);
  const [activeLogin, setActiveLogin] = useState<GeminiLoginSession | null>(null);

  const [showGuide, setShowGuide] = useState(false);
  const [copiedKey, setCopiedKey] = useState<string | null>(null);
  const [customBrowserPath, setCustomBrowserPath] = useState("");
  const [customObscuraPath, setCustomObscuraPath] = useState("");
  const [savingEngine, setSavingEngine] = useState(false);
  const [cookieModalId, setCookieModalId] = useState<string | null>(null);
  const [cookieInput, setCookieInput] = useState("");
  const [importingCookies, setImportingCookies] = useState(false);
  const [bridgeReady, setBridgeReady] = useState(false);
  const [syncingBridgeId, setSyncingBridgeId] = useState<string | null>(null);
  const [showManualPaste, setShowManualPaste] = useState(false);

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
      setCustomObscuraPath(data.savedObscuraPath || data.obscuraPath || "");
      if (!data.browserInstalled) {
        setShowGuide(true);
      }
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadStatus();
    const params = new URLSearchParams(window.location.search);
    if (params.get("auth") === "success") {
      const count = params.get("cookies");
      setNotice(
        `Gemini sign-in complete${count ? ` (${count} session cookies saved in background)` : ""} — account verified healthy.`,
      );
      window.history.replaceState({}, "", window.location.pathname);
    }
  }, [loadStatus]);

  useEffect(() => {
    if (document.documentElement.dataset.krsChromeBridge === "1") {
      setBridgeReady(true);
    }
    const onMessage = (event: MessageEvent) => {
      if (event.source !== window || !event.data || typeof event.data !== "object") {
        return;
      }
      const payload = event.data as {
        type?: string;
        ok?: boolean;
        count?: number;
        error?: string;
      };
      if (payload.type === "KRS_BRIDGE_READY") {
        setBridgeReady(true);
      } else if (payload.type === "KRS_SYNC_GEMINI_RESULT") {
        setSyncingBridgeId(null);
        if (payload.ok) {
          setCookieModalId(null);
          setCookieInput("");
          setError(null);
          setNotice(
            `Chrome session auto-connected (${payload.count ?? 0} cookies synced) and verified healthy.`,
          );
          void loadStatus();
        } else {
          setError(payload.error || "Could not auto-sync Chrome session.");
        }
      }
    };
    window.addEventListener("message", onMessage);
    window.postMessage({ type: "KRS_BRIDGE_PING" }, window.location.origin);
    return () => window.removeEventListener("message", onMessage);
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
              setNotice(
                "Browser session saved inside studio/gemini-auth and verified healthy.",
              );
            }
          }
        }
      } catch {
        window.clearInterval(timer);
      }
    }, 2000);
    return () => window.clearInterval(timer);
  }, [activeLogin, loadStatus]);

  const handleCopy = async (key: string, text: string) => {
    try {
      await navigator.clipboard.writeText(text);
      setCopiedKey(key);
      window.setTimeout(() => setCopiedKey(null), 1800);
    } catch {
      setError("Clipboard copy blocked by browser.");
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
        obscuraPath: customObscuraPath.trim(),
      });
      setStatus(next);
      setCustomBrowserPath(next.savedBrowserPath || next.browserPath || "");
      setCustomObscuraPath(next.savedObscuraPath || next.obscuraPath || "");
      if (next.browserInstalled || next.obscuraInstalled) {
        setNotice(
          `Engine detected cleanly: ${next.obscuraInstalled ? "Obscura Stealth CDP" : "Chrome Headless CDP"}.`,
        );
      } else {
        setError(
          "No executable found at those paths yet. Install Chrome or Obscura above, then click Save & Re-Detect.",
        );
      }
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setSavingEngine(false);
    }
  };

  const handleCreateAccount = async (e: React.FormEvent) => {
    e.preventDefault();
    setCreating(true);
    setError(null);
    setNotice(null);
    try {
      const label =
        newLabel.trim() ||
        `Gemini Pro #${(status?.accounts.length ?? 0) + 1}`;
      await createGeminiAccount(label, autoKeepAliveNew);
      setNewLabel("");
      await loadStatus();
      setNotice(
        `Added "${label}". Click "Login in Browser" to open a temporary Chrome window.`,
      );
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setCreating(false);
    }
  };

  const handleCheckAll = async () => {
    setBusyAll(true);
    setError(null);
    setNotice(null);
    try {
      const accounts = await checkAllGeminiAccounts();
      await loadStatus();
      const healthy = accounts.filter(
        (a) => a.status === "healthy" || a.status === "expiring",
      ).length;
      setNotice(
        `Session health check & keep-alive refresh complete: ${healthy}/${accounts.length} healthy.`,
      );
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setBusyAll(false);
    }
  };

  const handleLogin = async (acc: GeminiAuthAccount) => {
    setBusyId(acc.id);
    setError(null);
    setNotice(null);
    try {
      const sess = await startGeminiLogin(acc.id);
      setActiveLogin(sess);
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

  const handleRefresh = async (id: string) => {
    setBusyId(id);
    setError(null);
    setNotice(null);
    try {
      const res = await refreshGeminiAccount(id);
      await loadStatus();
      if (res.ok) {
        setNotice("Browser session refreshed and cookies kept alive.");
      } else if (res.error) {
        setError(res.error);
      }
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
        `Remove "${acc.label}"${acc.email ? ` (${acc.email})` : ""} and delete its stored browser session folder?`,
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
      setNotice(
        "Chrome session cookies connected and verified healthy inside studio/gemini-auth.",
      );
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setImportingCookies(false);
    }
  };

  const handleAutoConnectChrome = (acc: GeminiAuthAccount) => {
    setError(null);
    setNotice(null);
    if (bridgeReady) {
      setSyncingBridgeId(acc.id);
      setNotice(
        "Opened Gemini in a new Chrome tab. Sign in (or wait 1–2s if already signed in) — cookies will save automatically in the background and return you here.",
      );
      window.postMessage(
        {
          type: "KRS_OPEN_AUTH_TAB",
          accountId: acc.id,
          apiBase: window.location.origin,
        },
        window.location.origin,
      );
      return;
    }
    setShowManualPaste(false);
    setCookieModalId(cookieModalId === acc.id ? null : acc.id);
    setCookieInput("");
  };

  const handleOpenDesktop = async (acc: GeminiAuthAccount) => {
    setBusyId(acc.id);
    setError(null);
    setNotice(null);
    try {
      await openGeminiDesktopApp(acc.id);
      setNotice(
        `Opened Gemini Desktop App window for "${acc.label}" with full sidebar & Task menu.`,
      );
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setBusyId(null);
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
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setAssistBusy(false);
    }
  };

  const accounts = status?.accounts ?? [];

  return (
    <div
      className="space-y-4"
      style={{ fontFamily: "'Kantumruy Pro', 'Inter', sans-serif" }}
    >
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 className="text-base font-semibold tracking-tight text-[var(--studio-ink)] flex items-center gap-2">
            <ShieldCheck className="h-4 w-4 text-[var(--studio-primary)]" />
            Gemini Web Session Auth (No CLI · No API Key)
          </h2>
          <p className="text-xs text-[var(--studio-muted)] mt-0.5">
            Sign in via a temporary Chrome window, store isolated sessions in your project folder, auto-refresh in the background, and use Gemini Pro directly inside this portal.
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <button
            type="button"
            onClick={() => setShowGuide((v) => !v)}
            className="h-8 inline-flex items-center gap-1.5 px-3 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-[var(--studio-surface)] hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)]"
          >
            <BookOpen className="h-3.5 w-3.5 text-[var(--studio-primary)]" />
            {showGuide ? "Hide Install & Connect Guide" : "How to Install & Connect"}
          </button>

          <button
            type="button"
            onClick={handleCheckAll}
            disabled={busyAll || accounts.length === 0}
            className="h-8 inline-flex items-center gap-1.5 px-3 text-xs font-medium rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white disabled:opacity-50"
          >
            <RefreshCw className={`h-3.5 w-3.5 ${busyAll ? "animate-spin" : ""}`} />
            {busyAll ? "Checking..." : "Check & Keep-Alive All"}
          </button>
        </div>
      </div>

      {!loading && status && !status.browserInstalled && (
        <div className="studio-card p-3 border-[var(--studio-danger-border)] bg-[var(--studio-danger-bg)] flex flex-wrap items-center justify-between gap-2.5">
          <div className="space-y-0.5">
            <div className="flex items-center gap-2 text-xs font-semibold text-[var(--studio-danger-ink)]">
              <Globe className="h-4 w-4 shrink-0" />
              Chrome / Chromium browser not detected
            </div>
            <p className="text-xs text-[var(--studio-secondary)]">
              Follow the 3-step setup guide below to install Chrome + Obscura (or paste your browser path and click Save & Re-Detect).
            </p>
          </div>
          <div className="flex items-center gap-1.5">
            <a
              href="https://www.google.com/chrome/"
              target="_blank"
              rel="noreferrer"
              className="h-7 inline-flex items-center gap-1 px-2.5 text-xs font-medium rounded-[3px] bg-[var(--studio-primary)] text-white hover:bg-[var(--studio-primary-hover)]"
            >
              Download Chrome <ExternalLink className="h-3 w-3" />
            </a>
            <a
              href="https://github.com/h4ckf0r0day/obscura/releases"
              target="_blank"
              rel="noreferrer"
              className="h-7 inline-flex items-center gap-1 px-2.5 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-[var(--studio-ink)] hover:bg-[var(--studio-surface-subtle)]"
            >
              Get Obscura <ExternalLink className="h-3 w-3" />
            </a>
          </div>
        </div>
      )}

      {showGuide && (
        <div className="studio-card p-3.5 space-y-3 border-[var(--studio-indigo-border)]">
          <div className="flex items-center justify-between gap-2 border-b border-[var(--studio-border)] pb-2">
            <div className="text-xs font-semibold text-[var(--studio-ink)]">
              How to Install & Connect Your Gemini Pro Account (3 Steps)
            </div>
            <button
              type="button"
              onClick={() => setShowGuide(false)}
              className="h-6 w-6 inline-flex items-center justify-center rounded-[3px] text-[var(--studio-muted)] hover:bg-[var(--studio-surface-subtle)]"
              aria-label="Close guide"
            >
              <X className="h-3.5 w-3.5" />
            </button>
          </div>

          <div className="grid grid-cols-1 lg:grid-cols-2 gap-3">
            <div className="p-2.5 rounded-[3px] bg-[var(--studio-surface-subtle)] border border-[var(--studio-border)] space-y-2">
              <div className="flex items-center justify-between gap-2">
                <span className="text-xs font-semibold text-[var(--studio-ink)]">
                  Step 1 · Login Browser (Chrome / Brave / Edge)
                </span>
                <span className="inline-flex items-center gap-1 text-[11px] font-medium">
                  <span
                    className={`h-2 w-2 rounded-full ${
                      status?.browserInstalled ? "bg-[#16A34A]" : "bg-[#DC2626]"
                    }`}
                  />
                  {status?.browserInstalled ? "Installed" : "Required"}
                </span>
              </div>
              <p className="text-[11px] text-[var(--studio-secondary)] leading-relaxed">
                Used once per account to open a real temporary window to gemini.google.com/app so Google Sign-In & 2FA work cleanly.
              </p>
              <div className="flex flex-wrap items-center gap-1.5">
                <a
                  href="https://www.google.com/chrome/"
                  target="_blank"
                  rel="noreferrer"
                  className="h-7 inline-flex items-center gap-1 px-2 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-[var(--studio-ink)] hover:bg-[var(--studio-indigo-soft)]"
                >
                  Google Chrome <ExternalLink className="h-3 w-3" />
                </a>
                <a
                  href="https://brave.com/download/"
                  target="_blank"
                  rel="noreferrer"
                  className="h-7 inline-flex items-center gap-1 px-2 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-[var(--studio-ink)] hover:bg-[var(--studio-indigo-soft)]"
                >
                  Brave <ExternalLink className="h-3 w-3" />
                </a>
                <a
                  href="https://www.microsoft.com/edge"
                  target="_blank"
                  rel="noreferrer"
                  className="h-7 inline-flex items-center gap-1 px-2 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-[var(--studio-ink)] hover:bg-[var(--studio-indigo-soft)]"
                >
                  Edge <ExternalLink className="h-3 w-3" />
                </a>
              </div>
              <div className="flex items-center gap-1.5">
                <code className="flex-1 px-2 py-1 rounded-[3px] bg-[#0F172A] text-[#E2E8F0] text-[11px] font-mono overflow-x-auto whitespace-nowrap">
                  {CHROME_BREW_CMD}
                </code>
                <button
                  type="button"
                  onClick={() => handleCopy("chrome", CHROME_BREW_CMD)}
                  className="h-7 inline-flex items-center gap-1 px-2 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-[var(--studio-ink)] shrink-0"
                >
                  {copiedKey === "chrome" ? (
                    <Check className="h-3 w-3 text-[#16A34A]" />
                  ) : (
                    <Copy className="h-3 w-3" />
                  )}
                  {copiedKey === "chrome" ? "Copied" : "Copy"}
                </button>
              </div>
            </div>

            <div className="p-2.5 rounded-[3px] bg-[var(--studio-surface-subtle)] border border-[var(--studio-border)] space-y-2">
              <div className="flex items-center justify-between gap-2">
                <span className="text-xs font-semibold text-[var(--studio-ink)]">
                  Step 2 · Obscura Fast AI Browser (~50ms Engine)
                </span>
                <span className="inline-flex items-center gap-1 text-[11px] font-medium">
                  <span
                    className={`h-2 w-2 rounded-full ${
                      status?.obscuraInstalled ? "bg-[#16A34A]" : "bg-[#64748B]"
                    }`}
                  />
                  {status?.obscuraInstalled ? "Active" : "Optional"}
                </span>
              </div>
              <p className="text-[11px] text-[var(--studio-secondary)] leading-relaxed">
                Rust/V8 stealth headless browser for ultra-fast keep-alive checks and direct Gemini Pro prompts (auto-falls back to headless Chrome if not installed).
              </p>
              <div className="flex flex-wrap items-center gap-1.5">
                <a
                  href="https://github.com/h4ckf0r0day/obscura/releases"
                  target="_blank"
                  rel="noreferrer"
                  className="h-7 inline-flex items-center gap-1 px-2 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-[var(--studio-ink)] hover:bg-[var(--studio-indigo-soft)]"
                >
                  Obscura Releases <ExternalLink className="h-3 w-3" />
                </a>
                <a
                  href="https://github.com/epicsagas/obscura-plugin"
                  target="_blank"
                  rel="noreferrer"
                  className="h-7 inline-flex items-center gap-1 px-2 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-[var(--studio-ink)] hover:bg-[var(--studio-indigo-soft)]"
                >
                  Obscura Plugin Docs <ExternalLink className="h-3 w-3" />
                </a>
              </div>
              <div className="flex items-center gap-1.5">
                <code className="flex-1 px-2 py-1 rounded-[3px] bg-[#0F172A] text-[#E2E8F0] text-[11px] font-mono overflow-x-auto whitespace-nowrap">
                  {OBSCURA_INSTALL_CMD}
                </code>
                <button
                  type="button"
                  onClick={() => handleCopy("obscura", OBSCURA_INSTALL_CMD)}
                  className="h-7 inline-flex items-center gap-1 px-2 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-[var(--studio-ink)] shrink-0"
                >
                  {copiedKey === "obscura" ? (
                    <Check className="h-3 w-3 text-[#16A34A]" />
                  ) : (
                    <Copy className="h-3 w-3" />
                  )}
                  {copiedKey === "obscura" ? "Copied" : "Copy"}
                </button>
              </div>
            </div>
          </div>

          <form
            onSubmit={handleSaveEngine}
            className="p-2.5 rounded-[3px] bg-[var(--studio-surface-subtle)] border border-[var(--studio-border)] space-y-2"
          >
            <div className="text-xs font-semibold text-[var(--studio-ink)]">
              Step 3 · Connect Custom Path or Re-Detect Live (No Server Restart Needed)
            </div>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-2">
              <label className="block">
                <span className="text-[11px] font-medium text-[var(--studio-secondary)]">
                  Chrome / Brave / Edge Path (leave blank for auto-detect)
                </span>
                <input
                  type="text"
                  value={customBrowserPath}
                  onChange={(e) => setCustomBrowserPath(e.target.value)}
                  placeholder="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
                  className="mt-1 w-full h-8 px-2.5 text-xs font-mono rounded-[3px] border border-[var(--studio-border)] bg-white focus:outline-none focus:border-[var(--studio-primary)]"
                />
              </label>
              <label className="block">
                <span className="text-[11px] font-medium text-[var(--studio-secondary)]">
                  Obscura Binary Path (optional, auto-checks PATH & ~/.gemini)
                </span>
                <input
                  type="text"
                  value={customObscuraPath}
                  onChange={(e) => setCustomObscuraPath(e.target.value)}
                  placeholder="/opt/homebrew/bin/obscura"
                  className="mt-1 w-full h-8 px-2.5 text-xs font-mono rounded-[3px] border border-[var(--studio-border)] bg-white focus:outline-none focus:border-[var(--studio-primary)]"
                />
              </label>
            </div>
            <div className="flex flex-wrap items-center justify-between gap-2 pt-1">
              <span className="text-[11px] text-[var(--studio-muted)]">
                After engine is Ready: Add an Account Slot below → click Login in Browser → sign in to Gemini → session saves automatically!
              </span>
              <button
                type="submit"
                disabled={savingEngine}
                className="h-7 inline-flex items-center gap-1.5 px-3 text-xs font-medium rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white disabled:opacity-50"
              >
                <Save className="h-3.5 w-3.5" />
                {savingEngine ? "Detecting..." : "Save & Re-Detect"}
              </button>
            </div>
          </form>
        </div>
      )}

      {error && (
        <div className="p-2.5 rounded-[3px] bg-[var(--studio-danger-bg)] border border-[var(--studio-danger-border)] text-xs text-[var(--studio-danger-ink)]">
          {error}
        </div>
      )}

      {notice && (
        <div className="p-2.5 rounded-[3px] bg-[var(--studio-indigo-soft)] border border-[var(--studio-indigo-border)] text-xs text-[var(--studio-indigo-ink)]">
          {notice}
        </div>
      )}

      <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
        <div className="studio-card p-3 space-y-1">
          <div className="text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
            Fast AI Browser Engine
          </div>
          <div className="flex items-center gap-2 text-sm font-semibold text-[var(--studio-ink)]">
            <span
              className={`h-2 w-2 rounded-full ${
                status?.obscuraInstalled
                  ? "bg-[#16A34A]"
                  : status?.browserInstalled
                    ? "bg-[#4F46E5]"
                    : "bg-[#DC2626]"
              }`}
            />
            {status?.obscuraInstalled
              ? "Obscura Stealth CDP (~50ms)"
              : status?.browserInstalled
                ? "Chrome Headless CDP"
                : "Browser Missing"}
          </div>
          <div className="text-[11px] font-mono text-[var(--studio-muted)] truncate">
            {status?.obscuraInstalled
              ? status.obscuraPath
              : status?.browserPath || "Click How to Install & Connect above"}
          </div>
        </div>

        <div className="studio-card p-3 space-y-1">
          <div className="text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
            Healthy Sessions
          </div>
          <div className="text-sm font-semibold font-mono tabular-nums text-[var(--studio-ink)]">
            {status?.healthyCount ?? 0} / {status?.totalCount ?? 0} Ready
          </div>
          <div className="text-[11px] text-[var(--studio-muted)]">
            Stored in studio/gemini-auth/&lt;id&gt;/browser-profile
          </div>
        </div>

        <div className="studio-card p-3 space-y-1">
          <div className="text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
            Background Keep-Alive
          </div>
          <div className="flex items-center gap-2 text-sm font-semibold text-[var(--studio-ink)]">
            <span
              className={`h-2 w-2 rounded-full ${
                status?.keepAliveRunning ? "bg-[#16A34A]" : "bg-[#64748B]"
              }`}
            />
            {status?.keepAliveRunning
              ? `Auto every ${status.keepAliveIntervalMin}m`
              : "Stopped"}
          </div>
          <div className="text-[11px] text-[var(--studio-muted)]">
            Last sweep: {formatRelativeTime(status?.lastSweepAt ?? "")}
          </div>
        </div>
      </div>

      <form
        onSubmit={handleCreateAccount}
        className="studio-card p-3 flex flex-wrap items-end gap-2.5"
      >
        <label className="flex-1 min-w-[220px]">
          <span className="text-xs font-medium text-[var(--studio-secondary)]">
            Add Gemini Google Account Slot
          </span>
          <input
            type="text"
            value={newLabel}
            onChange={(e) => setNewLabel(e.target.value)}
            placeholder="e.g. Main Gemini Pro, Backup Gmail #2"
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
          {creating ? "Adding..." : "Add Account"}
        </button>
      </form>

      {activeLogin && (
        <div className="studio-card p-3 space-y-2 border-[var(--studio-indigo-border)] bg-[var(--studio-indigo-soft)]">
          <div className="flex items-center justify-between gap-2 flex-wrap">
            <div className="flex items-center gap-2 text-xs font-semibold text-[var(--studio-indigo-ink)]">
              <KeyRound className="h-3.5 w-3.5" />
              Temporary Browser Login — {activeLogin.status.replace("_", " ")}
            </div>
            {activeLogin.status === "waiting_browser" && (
              <button
                type="button"
                onClick={handleCancelLogin}
                className="h-7 inline-flex items-center gap-1 px-2 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-[var(--studio-ink)] hover:bg-[var(--studio-surface-subtle)]"
              >
                <X className="h-3 w-3" /> Close Window
              </button>
            )}
          </div>
          {activeLogin.currentUrl && (
            <div className="text-[11px] font-mono text-[var(--studio-secondary)] truncate">
              Tab URL: {activeLogin.currentUrl}
            </div>
          )}
          {activeLogin.error && (
            <div className="text-xs text-[var(--studio-danger-ink)]">
              {activeLogin.error}
            </div>
          )}
          <div className="text-xs text-[var(--studio-secondary)]">
            {activeLogin.output}
          </div>
        </div>
      )}

      <div className="space-y-2.5">
        {loading ? (
          <div className="studio-card p-6 text-center text-xs text-[var(--studio-muted)]">
            Loading Gemini Web sessions...
          </div>
        ) : accounts.length === 0 ? (
          <div className="studio-card p-6 text-center space-y-2">
            <div className="text-xs font-medium text-[var(--studio-ink)]">
              No Gemini browser sessions stored yet
            </div>
            <p className="text-xs text-[var(--studio-muted)] max-w-md mx-auto">
              Add an account slot above and click Login in Browser. A temporary Chrome window opens to gemini.google.com/app, saves your session inside your project folder, and closes automatically once signed in.
            </p>
          </div>
        ) : (
          accounts.map((acc) => {
            const meta = statusMeta(acc.status);
            const isBusy = busyId === acc.id;
            return (
              <div
                key={acc.id}
                className={`studio-card p-3.5 space-y-2.5 ${
                  acc.isActive ? "border-[var(--studio-primary)]" : ""
                }`}
              >
                <div className="flex flex-wrap items-start justify-between gap-2">
                  <div className="space-y-1 min-w-0">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className={`h-2 w-2 rounded-full shrink-0 ${meta.dotClass}`} />
                      <span className="text-sm font-semibold text-[var(--studio-ink)]">
                        {acc.label}
                      </span>
                      <span className={`text-xs font-medium ${meta.textClass}`}>
                        {meta.label}
                      </span>
                      {acc.isActive && (
                        <span className="px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-wide rounded-[2px] bg-[var(--studio-indigo-soft)] text-[var(--studio-indigo-ink)] border border-[var(--studio-indigo-border)]">
                          Primary
                        </span>
                      )}
                    </div>
                    <div className="text-xs text-[var(--studio-secondary)]">
                      {acc.email || "Not signed in yet"}
                    </div>
                  </div>

                  <div className="flex flex-wrap items-center gap-1.5">
                    {!status?.inDocker && (
                      <>
                        <button
                          type="button"
                          onClick={() => handleLogin(acc)}
                          disabled={isBusy || !status?.browserInstalled}
                          className="h-7 inline-flex items-center gap-1 px-2.5 text-xs font-medium rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white disabled:opacity-50"
                        >
                          <LogIn className="h-3 w-3" />
                          {acc.status === "healthy" ? "Re-login" : "Login in Desktop App"}
                        </button>
                        <button
                          type="button"
                          onClick={() => void handleOpenDesktop(acc)}
                          disabled={isBusy || !status?.browserInstalled}
                          className="h-7 inline-flex items-center gap-1 px-2.5 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] disabled:opacity-50"
                          title="Open persistent Gemini Desktop App window with full Task menu & sidebar"
                        >
                          <Monitor className="h-3 w-3 text-[var(--studio-primary)]" />
                          Desktop App
                        </button>
                      </>
                    )}

                    <button
                      type="button"
                      onClick={() => handleAutoConnectChrome(acc)}
                      disabled={isBusy || syncingBridgeId === acc.id}
                      className={`h-7 inline-flex items-center gap-1.5 px-2.5 text-xs font-medium rounded-[3px] disabled:opacity-50 ${
                        status?.inDocker
                          ? "bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white"
                          : "border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)]"
                      }`}
                    >
                      {bridgeReady ? (
                        <span className="h-2 w-2 rounded-full bg-[#4ADE80] shrink-0" />
                      ) : (
                        <KeyRound className="h-3 w-3" />
                      )}
                      {syncingBridgeId === acc.id
                        ? "Waiting for Login Tab..."
                        : bridgeReady
                          ? "Login with Gemini Tab"
                          : "Auto-Connect Chrome"}
                    </button>

                    <button
                      type="button"
                      onClick={() => handleCheck(acc.id)}
                      disabled={isBusy}
                      className="h-7 inline-flex items-center gap-1 px-2 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] disabled:opacity-50"
                    >
                      <Activity className="h-3 w-3" />
                      Check
                    </button>

                    <button
                      type="button"
                      onClick={() => handleRefresh(acc.id)}
                      disabled={isBusy || (!status?.browserInstalled && !status?.obscuraInstalled)}
                      className="h-7 inline-flex items-center gap-1 px-2 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] disabled:opacity-50"
                    >
                      <RefreshCw className={`h-3 w-3 ${isBusy ? "animate-spin" : ""}`} />
                      Keep Alive
                    </button>

                    {!acc.isActive && (
                      <button
                        type="button"
                        onClick={() => handleActivate(acc.id)}
                        disabled={isBusy}
                        className="h-7 inline-flex items-center gap-1 px-2 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] disabled:opacity-50"
                      >
                        <Star className="h-3 w-3" />
                        Set Primary
                      </button>
                    )}

                    <button
                      type="button"
                      onClick={() => handleDelete(acc)}
                      disabled={isBusy}
                      className="h-7 w-7 inline-flex items-center justify-center rounded-[3px] border border-[var(--studio-danger-border)] bg-[var(--studio-danger-bg)] text-[var(--studio-danger-ink)] disabled:opacity-50"
                      title="Delete account"
                    >
                      <Trash2 className="h-3.5 w-3.5" />
                    </button>
                  </div>
                </div>

                <div className="grid grid-cols-2 sm:grid-cols-4 gap-2 pt-2 border-t border-[var(--studio-border)] text-[11px]">
                  <div>
                    <span className="text-[var(--studio-muted)] block">Cookie Expiry</span>
                    <span className="font-mono text-[var(--studio-ink)]">
                      {acc.expiresAt ? formatRelativeTime(acc.expiresAt) : "—"}
                    </span>
                  </div>
                  <div>
                    <span className="text-[var(--studio-muted)] block">Session Cookies</span>
                    <span className="font-medium text-[var(--studio-ink)]">
                      {acc.hasRefreshToken ? "Active (Auto-Rotating)" : "Not Stored"}
                    </span>
                  </div>
                  <div>
                    <span className="text-[var(--studio-muted)] block">Last Checked</span>
                    <span className="font-mono text-[var(--studio-ink)]">
                      {formatRelativeTime(acc.lastCheckedAt)}
                    </span>
                  </div>
                  <div className="flex items-center justify-between sm:justify-end gap-2">
                    <label className="inline-flex items-center gap-1.5 text-[11px] text-[var(--studio-secondary)] cursor-pointer select-none">
                      <input
                        type="checkbox"
                        checked={acc.autoKeepAlive}
                        disabled={isBusy}
                        onChange={() => handleToggleKeepAlive(acc)}
                        className="rounded-[2px]"
                      />
                      Auto Keep-Alive
                    </label>
                  </div>
                </div>

                {cookieModalId === acc.id && (
                  <div className="p-3 rounded-[3px] bg-[var(--studio-surface-subtle)] border border-[var(--studio-indigo-border)] space-y-2.5">
                    <div className="flex items-center justify-between gap-2">
                      <span className="text-xs font-semibold text-[var(--studio-ink)]">
                        1-Time Setup: Enable 1-Click Chrome Auto-Sync (Zero Copy-Paste)
                      </span>
                      <button
                        type="button"
                        onClick={() => {
                          setCookieModalId(null);
                          setCookieInput("");
                        }}
                        className="h-5 w-5 inline-flex items-center justify-center rounded-[3px] text-[var(--studio-muted)] hover:bg-white"
                      >
                        <X className="h-3 w-3" />
                      </button>
                    </div>
                    <ol className="text-[11px] text-[var(--studio-secondary)] list-decimal list-inside space-y-1">
                      <li>
                        Open <code className="font-mono text-[var(--studio-ink)]">chrome://extensions</code> in Chrome and toggle <strong>Developer mode</strong> ON.
                      </li>
                      <li>
                        Click <strong>Load unpacked</strong> and select this folder inside your project:
                      </li>
                    </ol>
                    <div className="flex items-center gap-1.5">
                      <code className="flex-1 px-2 py-1 rounded-[3px] bg-[#0F172A] text-[#E2E8F0] text-[11px] font-mono overflow-x-auto whitespace-nowrap">
                        {CHROME_EXT_PATH}
                      </code>
                      <button
                        type="button"
                        onClick={() => handleCopy("ext-path", CHROME_EXT_PATH)}
                        className="h-7 inline-flex items-center gap-1 px-2 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-[var(--studio-ink)] shrink-0"
                      >
                        {copiedKey === "ext-path" ? (
                          <Check className="h-3 w-3 text-[#16A34A]" />
                        ) : (
                          <Copy className="h-3 w-3" />
                        )}
                        {copiedKey === "ext-path" ? "Copied" : "Copy Path"}
                      </button>
                    </div>
                    <p className="text-[11px] text-[var(--studio-muted)]">
                      Refresh this tab once loaded — then clicking <strong>Auto-Connect Chrome</strong> automatically reads your signed-in Gemini session and saves it in 1 click forever.
                    </p>
                    <div className="pt-1 border-t border-[var(--studio-border)]">
                      <button
                        type="button"
                        onClick={() => setShowManualPaste((v) => !v)}
                        className="text-[11px] font-medium text-[var(--studio-primary)] hover:underline"
                      >
                        {showManualPaste ? "Hide manual cookie paste" : "Or paste cookies manually"}
                      </button>
                    </div>
                    {showManualPaste && (
                      <form
                        onSubmit={(e) => handleImportCookies(e, acc.id)}
                        className="space-y-2 pt-1"
                      >
                        <textarea
                          rows={3}
                          value={cookieInput}
                          onChange={(e) => setCookieInput(e.target.value)}
                          placeholder="Paste Cookie header or Cookie-Editor JSON array"
                          className="w-full p-2 text-[11px] font-mono rounded-[3px] border border-[var(--studio-border)] bg-white focus:outline-none focus:border-[var(--studio-primary)]"
                        />
                        <div className="flex justify-end gap-1.5">
                          <button
                            type="submit"
                            disabled={importingCookies || !cookieInput.trim()}
                            className="h-7 inline-flex items-center gap-1 px-3 text-xs font-medium rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white disabled:opacity-50"
                          >
                            <KeyRound className="h-3 w-3" />
                            {importingCookies ? "Connecting..." : "Save & Verify Session"}
                          </button>
                        </div>
                      </form>
                    )}
                  </div>
                )}

                {acc.lastError && (
                  <div className="text-[11px] text-[var(--studio-danger-ink)] bg-[var(--studio-danger-bg)] border border-[var(--studio-danger-border)] rounded-[3px] px-2.5 py-1.5">
                    {acc.lastError}
                  </div>
                )}
              </div>
            );
          })
        )}
      </div>

      <form onSubmit={handleAskAssist} className="studio-card p-3.5 space-y-2.5">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="flex items-center gap-1.5 text-xs font-semibold text-[var(--studio-ink)]">
            <Sparkles className="h-3.5 w-3.5 text-[var(--studio-primary)]" />
            Direct Gemini Pro Portal Assistant (Test & Auto-Assist)
          </div>
          <select
            value={assistAccountId}
            onChange={(e) => setAssistAccountId(e.target.value)}
            className="h-7 px-2 text-xs rounded-[3px] border border-[var(--studio-border)] bg-white text-[var(--studio-ink)]"
          >
            <option value="">Auto (Primary + Healthy Failover)</option>
            {accounts.map((acc) => (
              <option key={acc.id} value={acc.id}>
                {acc.label}{acc.email ? ` (${acc.email})` : ""} — {acc.status}
              </option>
            ))}
          </select>
        </div>

        <div className="flex gap-2">
          <input
            type="text"
            value={assistPrompt}
            onChange={(e) => setAssistPrompt(e.target.value)}
            placeholder="Ask your Gemini Pro session directly (e.g. Write a 45s Khmer Reels hook about AI coding)..."
            className="flex-1 h-8 px-2.5 text-xs rounded-[3px] border border-[var(--studio-border)] bg-white focus:outline-none focus:border-[var(--studio-primary)]"
          />
          <button
            type="submit"
            disabled={assistBusy || !assistPrompt.trim() || (status?.healthyCount ?? 0) === 0}
            className="h-8 inline-flex items-center gap-1.5 px-3 text-xs font-medium rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white disabled:opacity-50"
          >
            <Send className="h-3.5 w-3.5" />
            {assistBusy ? "Asking Gemini..." : "Ask Direct"}
          </button>
        </div>

        {assistReply && (
          <div className="space-y-1">
            <div className="text-[11px] text-[var(--studio-muted)]">
              Answered via {assistReply.accountLabel} (Direct Web Session · No API Key)
            </div>
            <div className="p-2.5 rounded-[3px] bg-[var(--studio-surface-subtle)] border border-[var(--studio-border)] text-xs text-[var(--studio-ink)] whitespace-pre-wrap leading-relaxed">
              {assistReply.text}
            </div>
          </div>
        )}
      </form>
    </div>
  );
};
