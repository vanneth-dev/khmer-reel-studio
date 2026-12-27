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
        label: "Connected",
        dotClass: "bg-[#16A34A]",
        textClass: "text-[#15803D]",
      };
    case "expiring":
      return {
        label: "Refreshing Soon",
        dotClass: "bg-[#D97706]",
        textClass: "text-[#B45309]",
      };
    case "expired":
      return {
        label: "Sign In Again",
        dotClass: "bg-[#DC2626]",
        textClass: "text-[#B91C1C]",
      };
    case "error":
      return {
        label: "Needs Attention",
        dotClass: "bg-[#DC2626]",
        textClass: "text-[#B91C1C]",
      };
    default:
      return {
        label: "Not Signed In",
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
  const [quickSigningIn, setQuickSigningIn] = useState(false);
  const [newLabel, setNewLabel] = useState("");
  const [autoKeepAliveNew, setAutoKeepAliveNew] = useState(true);
  const [creating, setCreating] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);
  const [activeLogin, setActiveLogin] = useState<GeminiLoginSession | null>(null);

  const [showGuide, setShowGuide] = useState(false);
  const [copiedKey, setCopiedKey] = useState<string | null>(null);
  const [customBrowserPath, setCustomBrowserPath] = useState("");
  const [selectedChromeProfile, setSelectedChromeProfile] = useState<string>("auto");
  const [customObscuraPath, setCustomObscuraPath] = useState("");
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
      setCustomObscuraPath(data.savedObscuraPath || data.obscuraPath || "");
      if (data.chromeProfiles && data.chromeProfiles.length > 0) {
        setSelectedChromeProfile((prev) =>
          prev === "auto" ? data.chromeProfiles![0].id : prev,
        );
      }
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
                "Signed in! Your Gemini session is saved privately on your computer and ready for AI Research, Voice TTS, and Video Studio.",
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
          `Browser engine ready: ${next.obscuraInstalled ? "Obscura Fast Engine" : "Chrome Desktop Engine"}.`,
        );
      } else {
        setError(
          "No browser found at that path. Install Google Chrome above, then click Save & Re-Detect.",
        );
      }
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setSavingEngine(false);
    }
  };

  const handleOneClickSignIn = async () => {
    setQuickSigningIn(true);
    setError(null);
    setNotice(null);
    try {
      const created = await createGeminiAccount("Main Gemini Pro", true);
      await loadStatus();
      const sess = await startGeminiLogin(created.id, selectedChromeProfile);
      setActiveLogin(sess);
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setQuickSigningIn(false);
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
        `Added "${label}". Click "1-Click Sign In" to sign in via the Gemini Desktop window.`,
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
        `Session health check complete: ${healthy}/${accounts.length} connected.`,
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
      const sess = await startGeminiLogin(acc.id, selectedChromeProfile);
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
        setNotice("Session refreshed and kept alive.");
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
      setNotice("Session cookies saved and verified.");
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setImportingCookies(false);
    }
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
      const modelSuffix = res.account.activeModel ? ` · ${res.account.activeModel}` : "";
      setAssistReply({
        text: res.reply,
        accountLabel: res.account.email
          ? `${res.account.label} (${res.account.email})${modelSuffix}`
          : `${res.account.label}${modelSuffix}`,
      });
      await loadStatus();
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
            Gemini Desktop Auth (1-Click Sign In · No API Key · No Extension)
          </h2>
          <p className="text-xs text-[var(--studio-muted)] mt-0.5">
            Sign in once in a normal Gemini desktop window — powers AI Topic Research, Voice TTS, and Video Studio automatically with zero setup.
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <button
            type="button"
            onClick={() => setShowGuide((v) => !v)}
            className="h-8 inline-flex items-center gap-1.5 px-3 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-[var(--studio-surface)] hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)]"
          >
            <BookOpen className="h-3.5 w-3.5 text-[var(--studio-primary)]" />
            {showGuide ? "Hide Engine Setup" : "Browser Engine Setup"}
          </button>

          <button
            type="button"
            onClick={handleCheckAll}
            disabled={busyAll || accounts.length === 0}
            className="h-8 inline-flex items-center gap-1.5 px-3 text-xs font-medium rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white disabled:opacity-50"
          >
            <RefreshCw className={`h-3.5 w-3.5 ${busyAll ? "animate-spin" : ""}`} />
            {busyAll ? "Checking..." : "Refresh All"}
          </button>
        </div>
      </div>

      {!loading && status?.inDocker && (
        <div className="studio-card p-3 border-[var(--studio-warning-border)] bg-[var(--studio-warning-bg)] flex flex-wrap items-center justify-between gap-2.5">
          <div className="space-y-0.5">
            <div className="flex items-center gap-2 text-xs font-semibold text-[var(--studio-warning-ink)]">
              <Monitor className="h-4 w-4 shrink-0" />
              Running inside Docker — 1-Click Desktop Sign-In needs the native app
            </div>
            <p className="text-xs text-[var(--studio-secondary)]">
              Docker containers cannot open a Chrome sign-in window on your Mac/PC. Open the native app at <strong>http://localhost:8787/gemini-auth</strong> (or double-click <code>Start Khmer Reel Studio.command</code>) for 1-Click Sign In.
            </p>
          </div>
          <a
            href="http://localhost:8787/gemini-auth"
            className="h-7 inline-flex items-center gap-1 px-2.5 text-xs font-medium rounded-[3px] bg-[var(--studio-primary)] text-white hover:bg-[var(--studio-primary-hover)] shrink-0"
          >
            Open Native App (:8787) <ExternalLink className="h-3 w-3" />
          </a>
        </div>
      )}

      {!loading && status && !status.browserInstalled && (
        <div className="studio-card p-3 border-[var(--studio-danger-border)] bg-[var(--studio-danger-bg)] flex flex-wrap items-center justify-between gap-2.5">
          <div className="space-y-0.5">
            <div className="flex items-center gap-2 text-xs font-semibold text-[var(--studio-danger-ink)]">
              <Globe className="h-4 w-4 shrink-0" />
              Google Chrome not found on this computer
            </div>
            <p className="text-xs text-[var(--studio-secondary)]">
              Install Google Chrome (or Brave / Edge) so the 1-Click Gemini sign-in window can open.
            </p>
          </div>
          <a
            href="https://www.google.com/chrome/"
            target="_blank"
            rel="noreferrer"
            className="h-7 inline-flex items-center gap-1 px-2.5 text-xs font-medium rounded-[3px] bg-[var(--studio-primary)] text-white hover:bg-[var(--studio-primary-hover)]"
          >
            Download Chrome <ExternalLink className="h-3 w-3" />
          </a>
        </div>
      )}

      {showGuide && (
        <div className="studio-card p-3.5 space-y-3 border-[var(--studio-indigo-border)]">
          <div className="flex items-center justify-between gap-2 border-b border-[var(--studio-border)] pb-2">
            <div className="text-xs font-semibold text-[var(--studio-ink)]">
              Optional Browser Engine Settings (Usually Automatic)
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
                  Step 1 · Chrome / Brave / Edge
                </span>
                <span className="inline-flex items-center gap-1 text-[11px] font-medium">
                  <span
                    className={`h-2 w-2 rounded-full ${
                      status?.browserInstalled ? "bg-[#16A34A]" : "bg-[#DC2626]"
                    }`}
                  />
                  {status?.browserInstalled ? "Ready" : "Required"}
                </span>
              </div>
              <p className="text-[11px] text-[var(--studio-secondary)] leading-relaxed">
                Opens a real Gemini Desktop window for 1-click Google Sign-In — no Chrome extension needed.
              </p>
              <div className="flex items-center gap-1.5">
                <code className="flex-1 px-2 py-1 rounded-[3px] bg-[#0F172A] text-[#E2E8F0] text-[11px] font-mono overflow-x-auto whitespace-nowrap">
                  {CHROME_BREW_CMD}
                </code>
                <button
                  type="button"
                  onClick={() => handleCopy("chrome", CHROME_BREW_CMD)}
                  className="h-7 inline-flex items-center gap-1 px-2 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-[var(--studio-ink)] shrink-0"
                >
                  {copiedKey === "chrome" ? <Check className="h-3 w-3 text-[#16A34A]" /> : <Copy className="h-3 w-3" />}
                  {copiedKey === "chrome" ? "Copied" : "Copy"}
                </button>
              </div>
            </div>

            <div className="p-2.5 rounded-[3px] bg-[var(--studio-surface-subtle)] border border-[var(--studio-border)] space-y-2">
              <div className="flex items-center justify-between gap-2">
                <span className="text-xs font-semibold text-[var(--studio-ink)]">
                  Step 2 · Obscura Fast Engine (Optional)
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
                Speeds up background checks & AI calls (Chrome works automatically if Obscura is not installed).
              </p>
              <div className="flex items-center gap-1.5">
                <code className="flex-1 px-2 py-1 rounded-[3px] bg-[#0F172A] text-[#E2E8F0] text-[11px] font-mono overflow-x-auto whitespace-nowrap">
                  {OBSCURA_INSTALL_CMD}
                </code>
                <button
                  type="button"
                  onClick={() => handleCopy("obscura", OBSCURA_INSTALL_CMD)}
                  className="h-7 inline-flex items-center gap-1 px-2 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-[var(--studio-ink)] shrink-0"
                >
                  {copiedKey === "obscura" ? <Check className="h-3 w-3 text-[#16A34A]" /> : <Copy className="h-3 w-3" />}
                  {copiedKey === "obscura" ? "Copied" : "Copy"}
                </button>
              </div>
            </div>
          </div>

          <form
            onSubmit={handleSaveEngine}
            className="p-2.5 rounded-[3px] bg-[var(--studio-surface-subtle)] border border-[var(--studio-border)] space-y-2"
          >
            <div className="grid grid-cols-1 md:grid-cols-2 gap-2">
              <label className="block">
                <span className="text-[11px] font-medium text-[var(--studio-secondary)]">
                  Custom Browser Path (leave blank for auto-detect)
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
                  Custom Obscura Path (optional)
                </span>
                <input
                  type="text"
                  value={customObscuraPath}
                  onChange={(e) => setCustomObscuraPath(e.target.value)}
                  placeholder="Auto-detected from ~/.cargo/bin"
                  className="mt-1 w-full h-8 px-2.5 text-xs font-mono rounded-[3px] border border-[var(--studio-border)] bg-white focus:outline-none focus:border-[var(--studio-primary)]"
                />
              </label>
            </div>
            <div className="flex justify-end">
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
            Desktop Browser Engine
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
              ? "Obscura + Chrome Ready"
              : status?.browserInstalled
                ? "Chrome Desktop Ready"
                : "Chrome Missing"}
          </div>
          <div className="text-[11px] text-[var(--studio-muted)] truncate">
            No Chrome extension required
          </div>
        </div>

        <div className="studio-card p-3 space-y-1">
          <div className="text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
            Connected Accounts
          </div>
          <div className="text-sm font-semibold font-mono tabular-nums text-[var(--studio-ink)]">
            {status?.healthyCount ?? 0} / {status?.totalCount ?? 0} Ready
          </div>
          <div className="text-[11px] text-[var(--studio-muted)]">
            Saved privately on your computer only
          </div>
        </div>

        <div className="studio-card p-3 space-y-1">
          <div className="text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
            Auto Keep-Alive
          </div>
          <div className="flex items-center gap-2 text-sm font-semibold text-[var(--studio-ink)]">
            <span
              className={`h-2 w-2 rounded-full ${
                status?.keepAliveRunning ? "bg-[#16A34A]" : "bg-[#64748B]"
              }`}
            />
            {status?.keepAliveRunning
              ? `Every ${status.keepAliveIntervalMin}m`
              : "Stopped"}
          </div>
          <div className="text-[11px] text-[var(--studio-muted)]">
            Last check: {formatRelativeTime(status?.lastSweepAt ?? "")}
          </div>
        </div>
      </div>

      {activeLogin && (
        <div className="studio-card p-3 space-y-2 border-[var(--studio-indigo-border)] bg-[var(--studio-indigo-soft)]">
          <div className="flex items-center justify-between gap-2 flex-wrap">
            <div className="flex items-center gap-2 text-xs font-semibold text-[var(--studio-indigo-ink)]">
              <KeyRound className="h-3.5 w-3.5" />
              Gemini Sign-In Window — {activeLogin.status.replace("_", " ")}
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

      {!status?.inDocker && (status?.chromeProfiles?.length ?? 0) > 0 && (
        <div className="studio-card p-3 flex flex-wrap items-center justify-between gap-2.5">
          <div className="space-y-0.5">
            <div className="text-xs font-semibold text-[var(--studio-ink)]">
              Chrome Profile for Sign-In
            </div>
            <p className="text-[11px] text-[var(--studio-muted)]">
              Uses your existing Chrome profile session so you don&apos;t have to sign in from scratch.
            </p>
          </div>
          <select
            value={selectedChromeProfile}
            onChange={(e) => setSelectedChromeProfile(e.target.value)}
            className="h-8 px-2.5 text-xs rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-[var(--studio-ink)] min-w-[240px]"
          >
            {status?.chromeProfiles?.map((p) => (
              <option key={p.id} value={p.id}>
                {p.browser} · {p.displayName}
                {p.email ? ` (${p.email})` : ` [${p.profileDir}]`}
              </option>
            ))}
            <option value="fresh">Fresh Isolated Profile (New Sign-In)</option>
          </select>
        </div>
      )}

      <div className="space-y-2.5">
        {loading ? (
          <div className="studio-card p-6 text-center text-xs text-[var(--studio-muted)]">
            Loading Gemini accounts...
          </div>
        ) : accounts.length === 0 ? (
          <div className="studio-card p-6 text-center space-y-3">
            <div className="text-sm font-semibold text-[var(--studio-ink)]">
              Connect Your Gemini Account in 1 Click
            </div>
            <p className="text-xs text-[var(--studio-muted)] max-w-md mx-auto">
              Click the button below to open a normal Gemini desktop window. Sign in to Google once — the studio saves your session automatically and closes the window. No API keys, no `.env`, and no Chrome extension needed.
            </p>
            <div>
              <button
                type="button"
                onClick={() => void handleOneClickSignIn()}
                disabled={quickSigningIn || !status?.browserInstalled}
                className="h-9 inline-flex items-center gap-2 px-4 text-xs font-semibold rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white disabled:opacity-50"
              >
                <LogIn className="h-4 w-4" />
                {quickSigningIn ? "Opening Gemini Sign-In..." : "1-Click Sign In with Gemini"}
              </button>
            </div>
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
                      {acc.activeModel && (
                        <span className="inline-flex items-center gap-1 px-1.5 py-0.5 text-[10px] font-semibold rounded-[2px] bg-[#FDF4FF] text-[#A21CAF] border border-[#F5D0FE]">
                          <Sparkles className="h-2.5 w-2.5" />
                          {acc.activeModel}
                        </span>
                      )}
                    </div>
                    <div className="text-xs text-[var(--studio-secondary)]">
                      {acc.email || "Click 1-Click Sign In to connect"}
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
                          {acc.status === "healthy" ? "Re-Sign In" : "1-Click Sign In"}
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

                    {status?.inDocker && (
                      <button
                        type="button"
                        onClick={() => {
                          setCookieModalId(cookieModalId === acc.id ? null : acc.id);
                          setCookieInput("");
                        }}
                        className="h-7 inline-flex items-center gap-1 px-2 text-xs font-medium rounded-[3px] bg-[var(--studio-primary)] text-white"
                      >
                        <KeyRound className="h-3 w-3" />
                        Paste Cookies
                      </button>
                    )}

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
                    <span className="text-[var(--studio-muted)] block">Session Expiry</span>
                    <span className="font-mono text-[var(--studio-ink)]">
                      {acc.expiresAt ? formatRelativeTime(acc.expiresAt) : "—"}
                    </span>
                  </div>
                  <div>
                    <span className="text-[var(--studio-muted)] block">Session Status</span>
                    <span className="font-medium text-[var(--studio-ink)]">
                      {acc.hasRefreshToken ? "Active (Auto-Refreshing)" : "Not Signed In"}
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
                  <form
                    onSubmit={(e) => handleImportCookies(e, acc.id)}
                    className="p-3 rounded-[3px] bg-[var(--studio-surface-subtle)] border border-[var(--studio-indigo-border)] space-y-2"
                  >
                    <div className="flex items-center justify-between">
                      <span className="text-xs font-semibold text-[var(--studio-ink)]">
                        Advanced: Paste Gemini Cookies (Docker / Headless Only)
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

      {accounts.length > 0 && (
        <form
          onSubmit={handleCreateAccount}
          className="studio-card p-3 flex flex-wrap items-end gap-2.5"
        >
          <label className="flex-1 min-w-[220px]">
            <span className="text-xs font-medium text-[var(--studio-secondary)]">
              Add Another Backup Gemini Account (Optional)
            </span>
            <input
              type="text"
              value={newLabel}
              onChange={(e) => setNewLabel(e.target.value)}
              placeholder="e.g. Backup Gmail #2"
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
      )}

      <form onSubmit={handleAskAssist} className="studio-card p-3.5 space-y-2.5">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="flex items-center gap-1.5 text-xs font-semibold text-[var(--studio-ink)]">
            <Sparkles className="h-3.5 w-3.5 text-[var(--studio-primary)]" />
            Quick Test: Ask Gemini Directly (No API Key)
          </div>
          <select
            value={assistAccountId}
            onChange={(e) => setAssistAccountId(e.target.value)}
            className="h-7 px-2 text-xs rounded-[3px] border border-[var(--studio-border)] bg-white text-[var(--studio-ink)]"
          >
            <option value="">Auto (Primary + Backup Failover)</option>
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
            placeholder="Try asking Gemini anything (e.g. Write a 30s Khmer Reels hook about AI)..."
            className="flex-1 h-8 px-2.5 text-xs rounded-[3px] border border-[var(--studio-border)] bg-white focus:outline-none focus:border-[var(--studio-primary)]"
          />
          <button
            type="submit"
            disabled={assistBusy || !assistPrompt.trim() || (status?.healthyCount ?? 0) === 0}
            className="h-8 inline-flex items-center gap-1.5 px-3 text-xs font-medium rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white disabled:opacity-50"
          >
            <Send className="h-3.5 w-3.5" />
            {assistBusy ? "Asking..." : "Ask Gemini"}
          </button>
        </div>

        {assistReply && (
          <div className="space-y-1">
            <div className="text-[11px] text-[var(--studio-muted)]">
              Answered via {assistReply.accountLabel} (No API Key)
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
