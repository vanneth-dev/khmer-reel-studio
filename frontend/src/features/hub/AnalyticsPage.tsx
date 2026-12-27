import React, { useCallback, useEffect, useState } from "react";
import {
  BarChart3,
  CheckCircle2,
  ExternalLink,
  Eye,
  Heart,
  MessageCircle,
  Plus,
  RefreshCw,
  Save,
  Share2,
  Sparkles,
  TrendingDown,
  TrendingUp,
  XCircle,
} from "lucide-react";
import { extractErrorMessage } from "../../shared/types/studio";
import {
  KpiValueSkeleton,
  TableRowsSkeleton,
} from "../../shared/components/PageLoader";
import {
  getCachedAnalytics,
  getHookAudit,
  PLATFORM_META,
  saveWinningHooksRules,
  syncAnalyticsFromAPIs,
  syncHookAuditCsv,
  type AnalyticsResponse,
  type HookAuditResponse,
  type SocialPlatform,
} from "../../shared/api/hub";

const PLATFORM_TABS: ReadonlyArray<SocialPlatform | "all"> = [
  "all",
  "facebook",
  "youtube",
  "instagram",
  "telegram",
  "tiktok",
];

export const AnalyticsPage: React.FC = () => {
  const [platform, setPlatform] = useState<SocialPlatform | "all">("all");
  const [data, setData] = useState<AnalyticsResponse | null>(null);
  const [audit, setAudit] = useState<HookAuditResponse | null>(null);
  const [rulesDraft, setRulesDraft] = useState("");
  const [rulesDirty, setRulesDirty] = useState(false);

  const [loading, setLoading] = useState(true);
  const [syncing, setSyncing] = useState(false);
  const [syncingAudit, setSyncingAudit] = useState(false);
  const [savingRules, setSavingRules] = useState(false);

  const [manualHook, setManualHook] = useState("");
  const [manualViews, setManualViews] = useState("");
  const [manualStyle, setManualStyle] = useState("R7");

  const [notice, setNotice] = useState<string | null>(null);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  const loadCached = useCallback(async () => {
    setLoading(true);
    try {
      const [res, auditRes] = await Promise.all([
        getCachedAnalytics(platform),
        getHookAudit(platform),
      ]);
      setData(res);
      setAudit(auditRes);
      if (!rulesDirty) {
        setRulesDraft(auditRes.rulesMarkdown);
      }
    } catch (err) {
      setErrorMsg(extractErrorMessage(err));
    } finally {
      setLoading(false);
    }
  }, [platform, rulesDirty]);

  useEffect(() => {
    void loadCached();
  }, [loadCached]);

  const handleSync = async () => {
    setSyncing(true);
    setErrorMsg(null);
    setNotice(null);
    try {
      const res = await syncAnalyticsFromAPIs();
      setNotice(
        `Synced ${res.syncedCount} post(s) from connected platform APIs into local SQLite.` +
          (res.warnings && res.warnings.length > 0
            ? ` Notes: ${res.warnings.join(" | ")}`
            : ""),
      );
      await loadCached();
    } catch (err) {
      setErrorMsg(extractErrorMessage(err));
    } finally {
      setSyncing(false);
    }
  };

  const handleSyncHookAudit = async () => {
    setSyncingAudit(true);
    setErrorMsg(null);
    setNotice(null);
    try {
      const res = await syncHookAuditCsv({
        platform: platform === "all" ? "" : platform,
      });
      setAudit(res);
      setNotice(
        `Synced ${res.totalVideos} hook(s) into ${res.csvPath} and refreshed weekly hook audit.`,
      );
    } catch (err) {
      setErrorMsg(extractErrorMessage(err));
    } finally {
      setSyncingAudit(false);
    }
  };

  const handleAddManualHook = async (e: React.FormEvent) => {
    e.preventDefault();
    const hookText = manualHook.trim();
    const viewsNum = Number(manualViews.replace(/,/g, "").trim());
    if (!hookText || Number.isNaN(viewsNum) || viewsNum < 0) {
      setErrorMsg("Enter a valid hook text and numeric view count.");
      return;
    }
    setSyncingAudit(true);
    setErrorMsg(null);
    setNotice(null);
    try {
      const res = await syncHookAuditCsv({
        platform: platform === "all" ? "reels" : platform,
        hook: hookText,
        views: Math.round(viewsNum),
        style: manualStyle.trim(),
      });
      setAudit(res);
      setManualHook("");
      setManualViews("");
      setNotice(`Added hook to ${res.csvPath} and recalculated medians.`);
    } catch (err) {
      setErrorMsg(extractErrorMessage(err));
    } finally {
      setSyncingAudit(false);
    }
  };

  const handleSaveRules = async () => {
    setSavingRules(true);
    setErrorMsg(null);
    setNotice(null);
    try {
      const res = await saveWinningHooksRules(rulesDraft);
      setRulesDraft(res.rulesMarkdown);
      setRulesDirty(false);
      setNotice(`Saved updated hook rules to ${res.rulesPath} (active for khmer-video).`);
    } catch (err) {
      setErrorMsg(extractErrorMessage(err));
    } finally {
      setSavingRules(false);
    }
  };

  const totals = data?.totals ?? {
    views: 0,
    likes: 0,
    comments: 0,
    shares: 0,
    reach: 0,
  };

  const topLift = audit?.keywordLifts?.[0];

  return (
    <div className="space-y-5">
      <header className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div className="flex items-start gap-3">
          <div className="h-9 w-9 rounded-[3px] bg-[#ECFEFF] border border-[#A5F3FC] flex items-center justify-center shrink-0 mt-0.5">
            <BarChart3 className="h-4.5 w-4.5 text-[#0891B2]" />
          </div>
          <div>
            <h1 className="text-xl font-semibold tracking-tight text-[var(--studio-ink)]">
              Cross-Platform Analytics
            </h1>
            <p className="text-[13px] text-[var(--studio-muted)] mt-0.5 flex items-center gap-1.5">
              <span className="h-2 w-2 rounded-full bg-[#10B981] shrink-0" />
              Served from local SQLite cache (0 API calls) — sync on demand for fresh metrics.
            </p>
          </div>
        </div>

        <button
          type="button"
          onClick={() => void handleSync()}
          disabled={syncing}
          className="h-8 inline-flex items-center gap-1.5 px-3.5 rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white text-xs font-medium disabled:opacity-50 transition-colors self-start sm:self-auto"
        >
          <RefreshCw className={`h-3.5 w-3.5 ${syncing ? "animate-spin" : ""}`} />
          {syncing ? "Syncing APIs..." : "Sync Analytics from APIs"}
        </button>
      </header>

      {errorMsg && (
        <div
          role="alert"
          className="px-4 py-3 rounded-[3px] bg-[var(--studio-danger-bg)] border border-[var(--studio-danger-border)] text-xs text-[var(--studio-danger-ink)] flex items-center gap-2"
        >
          <XCircle className="h-4 w-4 shrink-0" />
          <span>{errorMsg}</span>
        </div>
      )}
      {notice && (
        <div
          role="status"
          className="px-4 py-3 rounded-[3px] bg-[var(--studio-success-bg)] border border-[var(--studio-success-border)] text-xs text-[var(--studio-success-ink)] flex items-center gap-2"
        >
          <CheckCircle2 className="h-4 w-4 shrink-0" />
          <span>{notice}</span>
        </div>
      )}

      <div className="studio-card grid grid-cols-2 lg:grid-cols-4 divide-y sm:divide-y-0 sm:divide-x divide-[var(--studio-border)] overflow-hidden">
        <article className="p-4">
          <div className="flex items-center justify-between">
            <p className="text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
              Total Views
            </p>
            <Eye className="h-3.5 w-3.5 text-[var(--studio-primary)]" />
          </div>
          {loading ? (
            <KpiValueSkeleton className="mt-2 h-7 w-20" />
          ) : (
            <p className="mt-1.5 text-2xl font-semibold tracking-tight text-[var(--studio-primary)] tabular-nums">
              {totals.views.toLocaleString()}
            </p>
          )}
        </article>
        <article className="p-4">
          <div className="flex items-center justify-between">
            <p className="text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
              Total Likes
            </p>
            <Heart className="h-3.5 w-3.5 text-[#E11D48]" />
          </div>
          {loading ? (
            <KpiValueSkeleton className="mt-2 h-7 w-16" />
          ) : (
            <p className="mt-1.5 text-2xl font-semibold tracking-tight text-[#E11D48] tabular-nums">
              {totals.likes.toLocaleString()}
            </p>
          )}
        </article>
        <article className="p-4">
          <div className="flex items-center justify-between">
            <p className="text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
              Total Comments
            </p>
            <MessageCircle className="h-3.5 w-3.5 text-[#059669]" />
          </div>
          {loading ? (
            <KpiValueSkeleton className="mt-2 h-7 w-16" />
          ) : (
            <p className="mt-1.5 text-2xl font-semibold tracking-tight text-[#059669] tabular-nums">
              {totals.comments.toLocaleString()}
            </p>
          )}
        </article>
        <article className="p-4">
          <div className="flex items-center justify-between">
            <p className="text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
              Reach / Subscribers
            </p>
            <Share2 className="h-3.5 w-3.5 text-[#0891B2]" />
          </div>
          {loading ? (
            <KpiValueSkeleton className="mt-2 h-7 w-20" />
          ) : (
            <p className="mt-1.5 text-2xl font-semibold tracking-tight text-[#0891B2] tabular-nums">
              {totals.reach.toLocaleString()}
            </p>
          )}
        </article>
      </div>

      <div
        role="tablist"
        aria-label="Filter analytics by platform"
        className="inline-flex flex-wrap items-center gap-1 p-0.5 rounded-[3px] bg-white border border-[var(--studio-border)]"
      >
        {PLATFORM_TABS.map((p) => (
          <button
            key={p}
            role="tab"
            type="button"
            aria-selected={platform === p}
            onClick={() => setPlatform(p)}
            className={`h-8 px-3 rounded-[2px] text-xs font-medium capitalize transition-colors ${
              platform === p
                ? "bg-[var(--studio-primary)] text-white"
                : "text-[var(--studio-secondary)] hover:bg-[var(--studio-surface-subtle)]"
            }`}
          >
            {p === "all" ? "All Platforms" : PLATFORM_META[p].label}
          </button>
        ))}
      </div>

      {/* Weekly Self-Learning Hook Audit */}
      <section className="studio-card overflow-hidden">
        <div className="px-4 py-3 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
          <div className="flex items-center gap-2">
            <Sparkles className="h-4 w-4 text-[var(--studio-primary)] shrink-0" />
            <div>
              <h2 className="text-xs font-semibold uppercase tracking-wider text-[var(--studio-ink)]">
                Weekly Self-Learning Hook Audit
              </h2>
              <p className="text-[11px] text-[var(--studio-muted)]">
                Combines synced SQLite post stats + <code>studio/analytics/my-reels.csv</code> to refine <code>my-winning-hooks.md</code>.
              </p>
            </div>
          </div>

          <button
            type="button"
            onClick={() => void handleSyncHookAudit()}
            disabled={syncingAudit}
            className="h-8 inline-flex items-center gap-1.5 px-3 rounded-[3px] bg-[var(--studio-ink)] hover:opacity-90 text-white text-xs font-medium disabled:opacity-50 transition-opacity self-start sm:self-auto"
          >
            <RefreshCw className={`h-3.5 w-3.5 ${syncingAudit ? "animate-spin" : ""}`} />
            {syncingAudit ? "Updating CSV..." : "Sync SQLite → my-reels.csv"}
          </button>
        </div>

        <div className="p-4 space-y-4">
          {/* Summary strip */}
          <div className="grid grid-cols-2 lg:grid-cols-4 gap-3">
            <div className="p-3 rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]">
              <p className="text-[10px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
                Hooks Analyzed
              </p>
              <p className="mt-1 text-lg font-semibold text-[var(--studio-ink)] tabular-nums">
                {audit?.totalVideos ?? 0}
              </p>
            </div>
            <div className="p-3 rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]">
              <p className="text-[10px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
                Median Views
              </p>
              <p className="mt-1 text-lg font-semibold text-[var(--studio-primary)] tabular-nums">
                {(audit?.medianViews ?? 0).toLocaleString()}
              </p>
            </div>
            <div className="p-3 rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]">
              <p className="text-[10px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
                Mean Views
              </p>
              <p className="mt-1 text-lg font-semibold text-[var(--studio-ink)] tabular-nums">
                {(audit?.meanViews ?? 0).toLocaleString()}
              </p>
            </div>
            <div className="p-3 rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]">
              <p className="text-[10px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
                Top Keyword Lift
              </p>
              <p className="mt-1 text-lg font-semibold text-[#059669] tabular-nums">
                {topLift ? `${topLift.keyword} (${topLift.lift}x)` : "Need 4+ hooks"}
              </p>
            </div>
          </div>

          {/* Quick Add Hook Form */}
          <form
            onSubmit={(e) => void handleAddManualHook(e)}
            className="grid grid-cols-1 md:grid-cols-12 gap-2 items-center p-3 rounded-[3px] border border-[var(--studio-border)] bg-white"
          >
            <input
              type="text"
              value={manualHook}
              onChange={(e) => setManualHook(e.target.value)}
              placeholder="Log a reel/short hook manually (e.g. Tool ឥតគិតថ្លៃនេះ...)"
              className="md:col-span-6 h-8 px-2.5 rounded-[3px] border border-[var(--studio-border)] text-xs text-[var(--studio-ink)] focus:outline-none focus:border-[var(--studio-primary)]"
            />
            <input
              type="number"
              min={0}
              value={manualViews}
              onChange={(e) => setManualViews(e.target.value)}
              placeholder="Views"
              className="md:col-span-2 h-8 px-2.5 rounded-[3px] border border-[var(--studio-border)] text-xs font-mono text-[var(--studio-ink)] focus:outline-none focus:border-[var(--studio-primary)]"
            />
            <input
              type="text"
              value={manualStyle}
              onChange={(e) => setManualStyle(e.target.value)}
              placeholder="Style (R1/R7)"
              className="md:col-span-2 h-8 px-2.5 rounded-[3px] border border-[var(--studio-border)] text-xs text-[var(--studio-ink)] focus:outline-none focus:border-[var(--studio-primary)]"
            />
            <button
              type="submit"
              disabled={syncingAudit}
              className="md:col-span-2 h-8 inline-flex items-center justify-center gap-1 px-3 rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white text-xs font-medium disabled:opacity-50 transition-colors"
            >
              <Plus className="h-3.5 w-3.5" />
              Add Hook
            </button>
          </form>

          {/* 2-Column Breakdown */}
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
            {/* Left: Length Buckets + Keyword Lift */}
            <div className="space-y-4">
              <div className="rounded-[3px] border border-[var(--studio-border)] overflow-hidden">
                <div className="px-3 py-2 bg-[var(--studio-surface-subtle)] border-b border-[var(--studio-border)] text-[11px] font-semibold uppercase tracking-wider text-[var(--studio-secondary)]">
                  Hook Length Buckets
                </div>
                <table className="w-full text-left text-xs">
                  <thead className="border-b border-[var(--studio-border)] text-[10px] uppercase text-[var(--studio-muted)]">
                    <tr>
                      <th className="px-3 py-1.5">Length</th>
                      <th className="px-3 py-1.5 text-right">Videos</th>
                      <th className="px-3 py-1.5 text-right">Median Views</th>
                      <th className="px-3 py-1.5 text-right">vs Overall</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-[var(--studio-border)]">
                    {(audit?.lengthBuckets?.length ?? 0) === 0 ? (
                      <tr>
                        <td colSpan={4} className="px-3 py-4 text-center text-[var(--studio-muted)]">
                          No hooks tracked yet.
                        </td>
                      </tr>
                    ) : (
                      audit!.lengthBuckets.map((b) => (
                        <tr key={b.label}>
                          <td className="px-3 py-2 font-medium text-[var(--studio-ink)]">{b.label}</td>
                          <td className="px-3 py-2 text-right font-mono tabular-nums">{b.count}</td>
                          <td className="px-3 py-2 text-right font-mono tabular-nums">
                            {b.medianViews.toLocaleString()}
                          </td>
                          <td className="px-3 py-2 text-right font-mono font-semibold tabular-nums text-[var(--studio-primary)]">
                            {b.vsOverall.toFixed(2)}x
                          </td>
                        </tr>
                      ))
                    )}
                  </tbody>
                </table>
              </div>

              <div className="rounded-[3px] border border-[var(--studio-border)] overflow-hidden">
                <div className="px-3 py-2 bg-[var(--studio-surface-subtle)] border-b border-[var(--studio-border)] text-[11px] font-semibold uppercase tracking-wider text-[var(--studio-secondary)]">
                  Keyword &amp; Tool-Name Lift (min 2 videos each)
                </div>
                <table className="w-full text-left text-xs">
                  <thead className="border-b border-[var(--studio-border)] text-[10px] uppercase text-[var(--studio-muted)]">
                    <tr>
                      <th className="px-3 py-1.5">Keyword</th>
                      <th className="px-3 py-1.5 text-right">With</th>
                      <th className="px-3 py-1.5 text-right">Without</th>
                      <th className="px-3 py-1.5 text-right">Lift</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-[var(--studio-border)]">
                    {(audit?.keywordLifts?.length ?? 0) === 0 ? (
                      <tr>
                        <td colSpan={4} className="px-3 py-4 text-center text-[var(--studio-muted)]">
                          Log at least 2 videos with and 2 without a keyword (e.g. Claude, Docker, AI) to see lift multipliers.
                        </td>
                      </tr>
                    ) : (
                      audit!.keywordLifts.map((k) => (
                        <tr key={k.keyword}>
                          <td className="px-3 py-2 font-mono font-medium text-[var(--studio-ink)]">
                            {k.keyword}
                          </td>
                          <td className="px-3 py-2 text-right font-mono tabular-nums">
                            {k.medianWith.toLocaleString()} ({k.withCount})
                          </td>
                          <td className="px-3 py-2 text-right font-mono tabular-nums text-[var(--studio-muted)]">
                            {k.medianWithout.toLocaleString()} ({k.withoutCount})
                          </td>
                          <td
                            className={`px-3 py-2 text-right font-mono font-semibold tabular-nums ${
                              k.lift >= 1.2 ? "text-[#059669]" : "text-[var(--studio-secondary)]"
                            }`}
                          >
                            {k.lift.toFixed(2)}x
                          </td>
                        </tr>
                      ))
                    )}
                  </tbody>
                </table>
              </div>
            </div>

            {/* Right: Top vs Bottom Hooks */}
            <div className="space-y-4">
              <div className="rounded-[3px] border border-[var(--studio-border)] overflow-hidden">
                <div className="px-3 py-2 bg-[#ECFDF5] border-b border-[#A7F3D0] text-[11px] font-semibold uppercase tracking-wider text-[#065F46] flex items-center gap-1.5">
                  <TrendingUp className="h-3.5 w-3.5" />
                  What Worked (Top Hooks)
                </div>
                <ul className="divide-y divide-[var(--studio-border)] text-xs">
                  {(audit?.topHooks?.length ?? 0) === 0 ? (
                    <li className="px-3 py-4 text-center text-[var(--studio-muted)]">
                      No hooks logged yet.
                    </li>
                  ) : (
                    audit!.topHooks.map((h, i) => (
                      <li key={`top-${i}`} className="px-3 py-2 flex items-start justify-between gap-3">
                        <span className="text-[var(--studio-ink)] leading-snug">
                          <span className="font-mono text-[10px] text-[var(--studio-muted)] mr-1.5">
                            #{i + 1}
                          </span>
                          {h.hook}
                        </span>
                        <span className="font-mono font-semibold text-[#059669] tabular-nums shrink-0">
                          {h.views.toLocaleString()}
                        </span>
                      </li>
                    ))
                  )}
                </ul>
              </div>

              {(audit?.bottomHooks?.length ?? 0) > 0 && (
                <div className="rounded-[3px] border border-[var(--studio-border)] overflow-hidden">
                  <div className="px-3 py-2 bg-[#FEF2F2] border-b border-[#FECACA] text-[11px] font-semibold uppercase tracking-wider text-[#991B1B] flex items-center gap-1.5">
                    <TrendingDown className="h-3.5 w-3.5" />
                    Lowest Performers (Audit Why)
                  </div>
                  <ul className="divide-y divide-[var(--studio-border)] text-xs">
                    {audit!.bottomHooks.map((h, i) => (
                      <li key={`bot-${i}`} className="px-3 py-2 flex items-start justify-between gap-3">
                        <span className="text-[var(--studio-secondary)] leading-snug">{h.hook}</span>
                        <span className="font-mono font-medium text-[#B91C1C] tabular-nums shrink-0">
                          {h.views.toLocaleString()}
                        </span>
                      </li>
                    ))}
                  </ul>
                </div>
              )}
            </div>
          </div>

          {/* Editable my-winning-hooks.md */}
          <div className="rounded-[3px] border border-[var(--studio-border)] overflow-hidden">
            <div className="px-3 py-2 bg-[var(--studio-surface-subtle)] border-b border-[var(--studio-border)] flex items-center justify-between gap-2">
              <span className="text-[11px] font-semibold uppercase tracking-wider text-[var(--studio-secondary)]">
                Active Hook Rules (<code>studio/analytics/my-winning-hooks.md</code>)
              </span>
              <button
                type="button"
                onClick={() => void handleSaveRules()}
                disabled={savingRules || !rulesDirty}
                className="h-7 inline-flex items-center gap-1.5 px-2.5 rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white text-[11px] font-medium disabled:opacity-45 transition-colors"
              >
                <Save className="h-3 w-3" />
                {savingRules ? "Saving..." : "Save Rules"}
              </button>
            </div>
            <textarea
              value={rulesDraft}
              onChange={(e) => {
                setRulesDraft(e.target.value);
                setRulesDirty(true);
              }}
              rows={7}
              className="w-full p-3 text-xs font-mono text-[var(--studio-ink)] bg-white focus:outline-none resize-y"
              placeholder="# My Winning Hooks..."
            />
          </div>
        </div>
      </section>

      <div className="studio-card overflow-hidden">
        <div className="px-4 py-2.5 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex items-center justify-between">
          <h2 className="text-xs font-semibold uppercase tracking-wider text-[var(--studio-secondary)]">
            Post Performance Snapshots
          </h2>
          <span className="text-xs text-[var(--studio-muted)] tabular-nums">
            {data?.snapshots.length ?? 0} tracked posts
          </span>
        </div>
        <div className="overflow-x-auto">
          <table className="w-full min-w-[680px] text-left text-[13px]">
            <thead className="bg-[var(--studio-surface-subtle)] border-b border-[var(--studio-border)] text-[11px] uppercase tracking-wider font-medium text-[var(--studio-muted)]">
              <tr>
                <th scope="col" className="px-4 py-2.5">Platform &amp; Account</th>
                <th scope="col" className="px-4 py-2.5">Post / Content</th>
                <th scope="col" className="px-4 py-2.5 text-right">Views</th>
                <th scope="col" className="px-4 py-2.5 text-right">Likes</th>
                <th scope="col" className="px-4 py-2.5 text-right">Comments</th>
                <th scope="col" className="px-4 py-2.5 text-right">Reach</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-[var(--studio-border)]">
              {loading ? (
                <TableRowsSkeleton cols={6} rows={5} />
              ) : !data || data.snapshots.length === 0 ? (
                <tr>
                  <td colSpan={6} className="px-4 py-12 text-center">
                    <p className="text-sm font-medium text-[var(--studio-ink)]">
                      No analytics snapshots cached yet
                    </p>
                    <p className="mt-1 text-xs text-[var(--studio-muted)]">
                      Connect channels and click <strong>Sync Analytics from APIs</strong> above to pull post stats.
                    </p>
                  </td>
                </tr>
              ) : (
                data.snapshots.map((sn) => {
                  const meta = PLATFORM_META[sn.platform] ?? PLATFORM_META.facebook;
                  return (
                    <tr
                      key={`${sn.destinationId}-${sn.remotePostId}`}
                      className="hover:bg-[var(--studio-surface-subtle)] transition-colors"
                    >
                      <td className="px-4 py-2.5 whitespace-nowrap">
                        <span
                          className={`text-[10px] font-semibold px-1.5 py-0.5 rounded-[2px] border mr-2 ${meta.badgeClass}`}
                        >
                          {meta.short}
                        </span>
                        <span className="font-medium text-[var(--studio-ink)]">
                          {sn.accountName}
                        </span>
                      </td>
                      <td className="px-4 py-2.5 max-w-[340px] truncate">
                        {sn.url ? (
                          <a
                            href={sn.url}
                            target="_blank"
                            rel="noreferrer"
                            className="inline-flex items-center gap-1.5 text-[var(--studio-primary)] hover:underline"
                          >
                            <span className="truncate">{sn.title || sn.remotePostId}</span>
                            <ExternalLink className="h-3 w-3 shrink-0" />
                          </a>
                        ) : (
                          <span className="text-[var(--studio-secondary)]">
                            {sn.title || sn.remotePostId}
                          </span>
                        )}
                      </td>
                      <td className="px-4 py-2.5 text-right font-mono font-medium text-[var(--studio-ink)] tabular-nums">
                        {sn.views.toLocaleString()}
                      </td>
                      <td className="px-4 py-2.5 text-right font-mono text-[var(--studio-secondary)] tabular-nums">
                        {sn.likes.toLocaleString()}
                      </td>
                      <td className="px-4 py-2.5 text-right font-mono text-[var(--studio-secondary)] tabular-nums">
                        {sn.comments.toLocaleString()}
                      </td>
                      <td className="px-4 py-2.5 text-right font-mono text-[var(--studio-secondary)] tabular-nums">
                        {sn.reach.toLocaleString()}
                      </td>
                    </tr>
                  );
                })
              )}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
};
