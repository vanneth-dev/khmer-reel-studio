import React, { useState } from "react";
import {
  ExternalLink,
  Plus,
  RefreshCw,
  Save,
  Sparkles,
  TrendingDown,
  TrendingUp,
} from "lucide-react";
import { useI18n } from "../../../shared/i18n/I18nContext";
import type { ManualHookInput } from "../hooks/useAnalyticsDashboard";
import {
  PLATFORM_META,
  type AnalyticsResponse,
  type HookAuditResponse,
} from "../services/analyticsApi";
import type { PlatformFilter, PlatformPerfStat } from "../types/analytics";
import {
  HookLengthLiftChart,
  PlatformComparisonChart,
} from "./AnalyticsChartsGrid";

const PLATFORM_TABS: ReadonlyArray<PlatformFilter> = [
  "all",
  "facebook",
  "youtube",
  "instagram",
  "telegram",
  "tiktok",
];

interface ContentHooksSectionProps {
  platform: PlatformFilter;
  onPlatformChange: (platform: PlatformFilter) => void;
  analyticsData: AnalyticsResponse | null;
  hookAudit: HookAuditResponse | null;
  platformBreakdown: PlatformPerfStat[];
  rulesDraft: string;
  rulesDirty: boolean;
  onRulesDraftChange: (value: string) => void;
  loading: boolean;
  syncingAudit: boolean;
  savingRules: boolean;
  onSyncHookAudit: () => Promise<void>;
  onAddManualHook: (input: ManualHookInput) => Promise<boolean>;
  onSaveRules: () => Promise<void>;
}

export const ContentHooksSection: React.FC<ContentHooksSectionProps> = ({
  platform,
  onPlatformChange,
  analyticsData,
  hookAudit,
  platformBreakdown,
  rulesDraft,
  rulesDirty,
  onRulesDraftChange,
  loading,
  syncingAudit,
  savingRules,
  onSyncHookAudit,
  onAddManualHook,
  onSaveRules,
}) => {
  const { t } = useI18n();

  const [manualHook, setManualHook] = useState("");
  const [manualViews, setManualViews] = useState("");
  const [manualStyle, setManualStyle] = useState("R7");

  const handleManualSubmit = async (event: React.FormEvent) => {
    event.preventDefault();
    const viewsNum = Number(manualViews.replace(/,/g, "").trim());
    const added = await onAddManualHook({
      hook: manualHook,
      views: viewsNum,
      style: manualStyle,
    });
    if (added) {
      setManualHook("");
      setManualViews("");
    }
  };

  const topLift = hookAudit?.keywordLifts?.[0];
  const lengthBuckets = hookAudit?.lengthBuckets ?? [];
  const keywordLifts = hookAudit?.keywordLifts ?? [];
  const topHooks = hookAudit?.topHooks ?? [];
  const bottomHooks = hookAudit?.bottomHooks ?? [];
  const snapshots = analyticsData?.snapshots ?? [];

  const renderSnapshotRows = (): React.ReactNode => {
    if (loading && snapshots.length === 0) {
      return (
        <tr>
          <td colSpan={6} className="px-4 py-10 text-center text-xs text-[var(--studio-muted)]">
            {t("analytics.common.loading")}
          </td>
        </tr>
      );
    }
    if (snapshots.length === 0) {
      return (
        <tr>
          <td colSpan={6} className="px-4 py-12 text-center">
            <p className="text-sm font-medium text-[var(--studio-ink)]">
              {t("analytics.content.emptySnapshotsTitle")}
            </p>
            <p className="mt-1 text-xs text-[var(--studio-muted)]">
              {t("analytics.content.emptySnapshotsDesc")}
            </p>
          </td>
        </tr>
      );
    }
    return snapshots.map((snapshot) => {
      const meta = PLATFORM_META[snapshot.platform] ?? PLATFORM_META.facebook;
      return (
        <tr
          key={`${snapshot.destinationId}-${snapshot.remotePostId}`}
          className="hover:bg-[var(--studio-surface-subtle)] transition-colors"
        >
          <td className="px-4 py-2.5 whitespace-nowrap">
            <span
              className={`text-[10px] font-semibold px-1.5 py-0.5 rounded-[2px] border mr-2 ${meta.badgeClass}`}
            >
              {meta.short}
            </span>
            <span className="font-medium text-[var(--studio-ink)]">
              {snapshot.accountName}
            </span>
          </td>
          <td className="px-4 py-2.5 max-w-[340px] truncate">
            {snapshot.url ? (
              <a
                href={snapshot.url}
                target="_blank"
                rel="noreferrer"
                className="inline-flex items-center gap-1.5 text-[var(--studio-primary)] hover:underline"
              >
                <span className="truncate">
                  {snapshot.title || snapshot.remotePostId}
                </span>
                <ExternalLink className="h-3 w-3 shrink-0" />
              </a>
            ) : (
              <span className="text-[var(--studio-secondary)]">
                {snapshot.title || snapshot.remotePostId}
              </span>
            )}
          </td>
          <td className="px-4 py-2.5 text-right font-mono font-medium text-[var(--studio-ink)] tabular-nums">
            {snapshot.views.toLocaleString()}
          </td>
          <td className="px-4 py-2.5 text-right font-mono text-[var(--studio-secondary)] tabular-nums">
            {snapshot.likes.toLocaleString()}
          </td>
          <td className="px-4 py-2.5 text-right font-mono text-[var(--studio-secondary)] tabular-nums">
            {snapshot.comments.toLocaleString()}
          </td>
          <td className="px-4 py-2.5 text-right font-mono text-[var(--studio-secondary)] tabular-nums">
            {snapshot.reach.toLocaleString()}
          </td>
        </tr>
      );
    });
  };

  return (
    <div className="space-y-5">
      <div
        role="tablist"
        aria-label={t("analytics.content.filterByPlatform")}
        className="inline-flex flex-wrap items-center gap-1 p-0.5 rounded-[3px] bg-white border border-[var(--studio-border)]"
      >
        {PLATFORM_TABS.map((item) => {
          const isSelected = platform === item;
          const label =
            item === "all"
              ? t("analytics.content.allPlatforms")
              : PLATFORM_META[item].label;
          return (
            <button
              key={item}
              role="tab"
              type="button"
              aria-selected={isSelected}
              onClick={() => onPlatformChange(item)}
              className={
                isSelected
                  ? "h-8 px-3 rounded-[2px] text-xs font-medium bg-[var(--studio-primary)] text-white transition-colors"
                  : "h-8 px-3 rounded-[2px] text-xs font-medium text-[var(--studio-secondary)] hover:bg-[var(--studio-surface-subtle)] transition-colors"
              }
            >
              {label}
            </button>
          );
        })}
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
        <PlatformComparisonChart platforms={platformBreakdown} />
        <HookLengthLiftChart buckets={lengthBuckets} />
      </div>

      <section className="studio-card overflow-hidden">
        <div className="px-4 py-3 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
          <div className="flex items-center gap-2">
            <Sparkles className="h-4 w-4 text-[var(--studio-primary)] shrink-0" />
            <div>
              <h2 className="text-xs font-semibold uppercase tracking-wider text-[var(--studio-ink)]">
                {t("analytics.hooks.title")}
              </h2>
              <p className="text-[11px] text-[var(--studio-muted)]">
                {t("analytics.hooks.subtitle")}
              </p>
            </div>
          </div>

          <button
            type="button"
            onClick={() => void onSyncHookAudit()}
            disabled={syncingAudit}
            className="h-8 inline-flex items-center gap-1.5 px-3 rounded-[3px] bg-[var(--studio-ink)] hover:opacity-90 text-white text-xs font-medium disabled:opacity-50 transition-opacity self-start sm:self-auto"
          >
            <RefreshCw className={`h-3.5 w-3.5 ${syncingAudit ? "animate-spin" : ""}`} />
            {syncingAudit
              ? t("analytics.hooks.syncingCsv")
              : t("analytics.hooks.syncCsvBtn")}
          </button>
        </div>

        <div className="p-4 space-y-4">
          <div className="grid grid-cols-2 lg:grid-cols-4 gap-3">
            <div className="p-3 rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]">
              <p className="text-[10px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
                {t("analytics.hooks.hooksAnalyzed")}
              </p>
              <p className="mt-1 text-lg font-semibold text-[var(--studio-ink)] tabular-nums">
                {hookAudit?.totalVideos ?? 0}
              </p>
            </div>

            <div className="p-3 rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]">
              <p className="text-[10px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
                {t("analytics.hooks.medianViews")}
              </p>
              <p className="mt-1 text-lg font-semibold text-[var(--studio-primary)] tabular-nums">
                {(hookAudit?.medianViews ?? 0).toLocaleString()}
              </p>
            </div>

            <div className="p-3 rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]">
              <p className="text-[10px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
                {t("analytics.hooks.meanViews")}
              </p>
              <p className="mt-1 text-lg font-semibold text-[var(--studio-ink)] tabular-nums">
                {(hookAudit?.meanViews ?? 0).toLocaleString()}
              </p>
            </div>

            <div className="p-3 rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]">
              <p className="text-[10px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
                {t("analytics.hooks.topKeywordLift")}
              </p>
              <p className="mt-1 text-lg font-semibold text-[var(--studio-success-ink)] tabular-nums">
                {topLift
                  ? `${topLift.keyword} (${topLift.lift}x)`
                  : t("analytics.hooks.needMoreHooks")}
              </p>
            </div>
          </div>

          <form
            onSubmit={(event) => void handleManualSubmit(event)}
            className="grid grid-cols-1 md:grid-cols-12 gap-2 items-center p-3 rounded-[3px] border border-[var(--studio-border)] bg-white"
          >
            <input
              type="text"
              value={manualHook}
              onChange={(event) => setManualHook(event.target.value)}
              placeholder={t("analytics.hooks.hookPlaceholder")}
              className="md:col-span-6 h-8 px-2.5 rounded-[3px] border border-[var(--studio-border)] text-xs text-[var(--studio-ink)] focus:outline-none focus:border-[var(--studio-primary)]"
            />
            <input
              type="number"
              min={0}
              value={manualViews}
              onChange={(event) => setManualViews(event.target.value)}
              placeholder={t("analytics.content.views")}
              className="md:col-span-2 h-8 px-2.5 rounded-[3px] border border-[var(--studio-border)] text-xs font-mono text-[var(--studio-ink)] focus:outline-none focus:border-[var(--studio-primary)]"
            />
            <input
              type="text"
              value={manualStyle}
              onChange={(event) => setManualStyle(event.target.value)}
              placeholder={t("analytics.hooks.stylePlaceholder")}
              className="md:col-span-2 h-8 px-2.5 rounded-[3px] border border-[var(--studio-border)] text-xs text-[var(--studio-ink)] focus:outline-none focus:border-[var(--studio-primary)]"
            />
            <button
              type="submit"
              disabled={syncingAudit}
              className="md:col-span-2 h-8 inline-flex items-center justify-center gap-1 px-3 rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white text-xs font-medium disabled:opacity-50 transition-colors"
            >
              <Plus className="h-3.5 w-3.5" />
              {t("analytics.hooks.addHookBtn")}
            </button>
          </form>

          <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
            <div className="space-y-4">
              <div className="rounded-[3px] border border-[var(--studio-border)] overflow-hidden">
                <div className="px-3 py-2 bg-[var(--studio-surface-subtle)] border-b border-[var(--studio-border)] text-[11px] font-semibold uppercase tracking-wider text-[var(--studio-secondary)]">
                  {t("analytics.hooks.lengthBuckets")}
                </div>
                <table className="w-full text-left text-xs">
                  <thead className="border-b border-[var(--studio-border)] text-[10px] uppercase text-[var(--studio-muted)]">
                    <tr>
                      <th className="px-3 py-1.5">{t("analytics.hooks.length")}</th>
                      <th className="px-3 py-1.5 text-right">{t("analytics.hooks.videos")}</th>
                      <th className="px-3 py-1.5 text-right">{t("analytics.hooks.medianViews")}</th>
                      <th className="px-3 py-1.5 text-right">{t("analytics.hooks.vsOverall")}</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-[var(--studio-border)]">
                    {lengthBuckets.length === 0 ? (
                      <tr>
                        <td colSpan={4} className="px-3 py-4 text-center text-[var(--studio-muted)]">
                          {t("analytics.hooks.noHooksTracked")}
                        </td>
                      </tr>
                    ) : (
                      lengthBuckets.map((bucket) => (
                        <tr key={bucket.label}>
                          <td className="px-3 py-2 font-medium text-[var(--studio-ink)]">
                            {bucket.label}
                          </td>
                          <td className="px-3 py-2 text-right font-mono tabular-nums">
                            {bucket.count}
                          </td>
                          <td className="px-3 py-2 text-right font-mono tabular-nums">
                            {bucket.medianViews.toLocaleString()}
                          </td>
                          <td className="px-3 py-2 text-right font-mono font-semibold tabular-nums text-[var(--studio-primary)]">
                            {`${bucket.vsOverall.toFixed(2)}x`}
                          </td>
                        </tr>
                      ))
                    )}
                  </tbody>
                </table>
              </div>

              <div className="rounded-[3px] border border-[var(--studio-border)] overflow-hidden">
                <div className="px-3 py-2 bg-[var(--studio-surface-subtle)] border-b border-[var(--studio-border)] text-[11px] font-semibold uppercase tracking-wider text-[var(--studio-secondary)]">
                  {t("analytics.hooks.keywordLiftTitle")}
                </div>
                <table className="w-full text-left text-xs">
                  <thead className="border-b border-[var(--studio-border)] text-[10px] uppercase text-[var(--studio-muted)]">
                    <tr>
                      <th className="px-3 py-1.5">{t("analytics.hooks.keyword")}</th>
                      <th className="px-3 py-1.5 text-right">{t("analytics.hooks.with")}</th>
                      <th className="px-3 py-1.5 text-right">{t("analytics.hooks.without")}</th>
                      <th className="px-3 py-1.5 text-right">{t("analytics.hooks.lift")}</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-[var(--studio-border)]">
                    {keywordLifts.length === 0 ? (
                      <tr>
                        <td colSpan={4} className="px-3 py-4 text-center text-[var(--studio-muted)]">
                          {t("analytics.hooks.keywordEmpty")}
                        </td>
                      </tr>
                    ) : (
                      keywordLifts.map((item) => (
                        <tr key={item.keyword}>
                          <td className="px-3 py-2 font-mono font-medium text-[var(--studio-ink)]">
                            {item.keyword}
                          </td>
                          <td className="px-3 py-2 text-right font-mono tabular-nums">
                            {`${item.medianWith.toLocaleString()} (${item.withCount})`}
                          </td>
                          <td className="px-3 py-2 text-right font-mono tabular-nums text-[var(--studio-muted)]">
                            {`${item.medianWithout.toLocaleString()} (${item.withoutCount})`}
                          </td>
                          <td
                            className={
                              item.lift >= 1.2
                                ? "px-3 py-2 text-right font-mono font-semibold tabular-nums text-[var(--studio-success-ink)]"
                                : "px-3 py-2 text-right font-mono font-semibold tabular-nums text-[var(--studio-secondary)]"
                            }
                          >
                            {`${item.lift.toFixed(2)}x`}
                          </td>
                        </tr>
                      ))
                    )}
                  </tbody>
                </table>
              </div>
            </div>

            <div className="space-y-4">
              <div className="rounded-[3px] border border-[var(--studio-border)] overflow-hidden">
                <div className="px-3 py-2 bg-[var(--studio-success-bg)] border-b border-[var(--studio-success-border)] text-[11px] font-semibold uppercase tracking-wider text-[var(--studio-success-ink)] flex items-center gap-1.5">
                  <TrendingUp className="h-3.5 w-3.5" />
                  {t("analytics.hooks.topHooks")}
                </div>
                <ul className="divide-y divide-[var(--studio-border)] text-xs">
                  {topHooks.length === 0 ? (
                    <li className="px-3 py-4 text-center text-[var(--studio-muted)]">
                      {t("analytics.hooks.noHooksTracked")}
                    </li>
                  ) : (
                    topHooks.map((item, idx) => (
                      <li
                        key={`top-${idx}`}
                        className="px-3 py-2 flex items-start justify-between gap-3"
                      >
                        <span className="text-[var(--studio-ink)] leading-snug khmer-safe">
                          <span className="font-mono text-[10px] text-[var(--studio-muted)] mr-1.5">
                            {`#${idx + 1}`}
                          </span>
                          {item.hook}
                        </span>
                        <span className="font-mono font-semibold text-[var(--studio-success-ink)] tabular-nums shrink-0">
                          {item.views.toLocaleString()}
                        </span>
                      </li>
                    ))
                  )}
                </ul>
              </div>

              {bottomHooks.length > 0 && (
                <div className="rounded-[3px] border border-[var(--studio-border)] overflow-hidden">
                  <div className="px-3 py-2 bg-[var(--studio-danger-bg)] border-b border-[var(--studio-danger-border)] text-[11px] font-semibold uppercase tracking-wider text-[var(--studio-danger-ink)] flex items-center gap-1.5">
                    <TrendingDown className="h-3.5 w-3.5" />
                    {t("analytics.hooks.bottomHooks")}
                  </div>
                  <ul className="divide-y divide-[var(--studio-border)] text-xs">
                    {bottomHooks.map((item, idx) => (
                      <li
                        key={`bot-${idx}`}
                        className="px-3 py-2 flex items-start justify-between gap-3"
                      >
                        <span className="text-[var(--studio-secondary)] leading-snug khmer-safe">
                          {item.hook}
                        </span>
                        <span className="font-mono font-medium text-[var(--studio-danger-ink)] tabular-nums shrink-0">
                          {item.views.toLocaleString()}
                        </span>
                      </li>
                    ))}
                  </ul>
                </div>
              )}
            </div>
          </div>

          <div className="rounded-[3px] border border-[var(--studio-border)] overflow-hidden">
            <div className="px-3 py-2 bg-[var(--studio-surface-subtle)] border-b border-[var(--studio-border)] flex items-center justify-between gap-2">
              <span className="text-[11px] font-semibold uppercase tracking-wider text-[var(--studio-secondary)]">
                {t("analytics.hooks.activeRulesTitle")}{" "}
                <code>studio/analytics/my-winning-hooks.md</code>
              </span>
              <button
                type="button"
                onClick={() => void onSaveRules()}
                disabled={savingRules || !rulesDirty}
                className="h-7 inline-flex items-center gap-1.5 px-2.5 rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white text-[11px] font-medium disabled:opacity-45 transition-colors"
              >
                <Save className="h-3 w-3" />
                {savingRules
                  ? t("analytics.hooks.savingRules")
                  : t("analytics.hooks.saveRules")}
              </button>
            </div>
            <textarea
              value={rulesDraft}
              onChange={(event) => onRulesDraftChange(event.target.value)}
              rows={7}
              className="w-full p-3 text-xs font-mono text-[var(--studio-ink)] bg-white focus:outline-none resize-y khmer-safe"
              placeholder="# My Winning Hooks..."
            />
          </div>
        </div>
      </section>

      <section className="studio-card overflow-hidden">
        <div className="px-4 py-2.5 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex items-center justify-between">
          <h2 className="text-xs font-semibold uppercase tracking-wider text-[var(--studio-secondary)]">
            {t("analytics.content.snapshotsTitle")}
          </h2>
          <span className="text-xs text-[var(--studio-muted)] tabular-nums">
            {`${snapshots.length} ${t("analytics.content.trackedPosts")}`}
          </span>
        </div>
        <div className="overflow-x-auto">
          <table className="w-full min-w-[680px] text-left text-[13px]">
            <thead className="bg-[var(--studio-surface-subtle)] border-b border-[var(--studio-border)] text-[11px] uppercase tracking-wider font-medium text-[var(--studio-muted)]">
              <tr>
                <th scope="col" className="px-4 py-2.5">
                  {t("analytics.content.colPlatform")}
                </th>
                <th scope="col" className="px-4 py-2.5">
                  {t("analytics.content.colPost")}
                </th>
                <th scope="col" className="px-4 py-2.5 text-right">
                  {t("analytics.content.views")}
                </th>
                <th scope="col" className="px-4 py-2.5 text-right">
                  {t("analytics.content.likes")}
                </th>
                <th scope="col" className="px-4 py-2.5 text-right">
                  {t("analytics.content.comments")}
                </th>
                <th scope="col" className="px-4 py-2.5 text-right">
                  {t("analytics.content.reach")}
                </th>
              </tr>
            </thead>
            <tbody className="divide-y divide-[var(--studio-border)]">
              {renderSnapshotRows()}
            </tbody>
          </table>
        </div>
      </section>
    </div>
  );
};
