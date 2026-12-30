import React from "react";
import { AlertTriangle, Clock, Send, XCircle } from "lucide-react";
import { useI18n } from "../../../shared/i18n/I18nContext";
import type {
  ActionErrorStat,
  PublishErrorItem,
  SlowActionStat,
} from "../types/logs";
import {
  formatDateTime,
  formatLatencyMs,
  formatPercent,
} from "../utils/formatters";

interface DiagnosticsHotspotsPanelProps {
  topFailingActions: ActionErrorStat[];
  slowestActions: SlowActionStat[];
  recentPublishErrors: PublishErrorItem[];
}

function formatSlowErrorLabel(
  errorCount: number,
  t: (key: string) => string,
): string {
  if (errorCount > 0) {
    return `${errorCount} ${t("logs.hotspots.errorsUnit")}`;
  }
  return t("logs.hotspots.zeroErrors");
}

function renderSlowestActionsList(
  items: SlowActionStat[],
  t: (key: string) => string,
): React.ReactNode {
  if (items.length === 0) {
    return (
      <div className="p-6 text-center text-xs text-[var(--studio-muted)]">
        {t("logs.hotspots.noSlowest")}
      </div>
    );
  }
  return items.map((item, idx) => (
    <div
      key={`${item.action}-${item.path}-${idx}`}
      className="p-3.5 space-y-1.5 hover:bg-[var(--studio-surface-subtle)] transition-colors"
    >
      <div className="flex items-start justify-between gap-2">
        <div className="min-w-0">
          <div className="flex items-center gap-1.5 flex-wrap">
            {item.method && (
              <span className="px-1.5 py-0.5 rounded-[2px] bg-[var(--studio-surface-subtle)] border border-[var(--studio-border)] font-mono text-[10px] font-semibold text-[var(--studio-ink)]">
                {item.method}
              </span>
            )}
            <span className="font-mono text-xs font-medium text-[var(--studio-ink)] break-all">
              {item.path || item.action}
            </span>
          </div>
          <div className="mt-1 flex items-center gap-2 text-[11px] text-[var(--studio-muted)]">
            <span className="px-1.5 py-0.5 rounded-[2px] bg-[var(--studio-surface-subtle)] border border-[var(--studio-border)] text-[var(--studio-secondary)]">
              {item.feature}
            </span>
            <span className="font-mono tabular-nums">
              {`${item.calls.toLocaleString()} ${t("logs.hotspots.callsUnit")}`}
            </span>
          </div>
        </div>
        <span className="px-2 py-0.5 rounded-[2px] border border-[var(--studio-warning-border)] bg-[var(--studio-warning-bg)] text-[var(--studio-warning-ink)] text-[11px] font-mono font-semibold tabular-nums shrink-0">
          {formatLatencyMs(item.avgLatencyMs)}
        </span>
      </div>

      <div className="flex items-center justify-between gap-2 text-[11px] text-[var(--studio-muted)] font-mono tabular-nums">
        <span>
          {`${t("logs.hotspots.maxLatency")}: ${formatLatencyMs(item.maxLatencyMs)}`}
        </span>
        <span>{formatSlowErrorLabel(item.errorCount, t)}</span>
      </div>
    </div>
  ));
}

export const DiagnosticsHotspotsPanel: React.FC<DiagnosticsHotspotsPanelProps> = ({
  topFailingActions,
  slowestActions,
  recentPublishErrors,
}) => {
  const { t } = useI18n();

  return (
    <div className="grid grid-cols-1 xl:grid-cols-3 gap-4">
      <section className="studio-card overflow-hidden flex flex-col min-w-0">
        <div className="px-4 py-3 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex items-center justify-between gap-2">
          <div className="flex items-center gap-2 min-w-0">
            <AlertTriangle className="h-4 w-4 text-[var(--studio-danger-ink)] shrink-0" />
            <div className="min-w-0">
              <h3 className="text-xs font-semibold uppercase tracking-wider text-[var(--studio-ink)] truncate">
                {t("logs.hotspots.failingTitle")}
              </h3>
              <p className="text-[11px] text-[var(--studio-muted)] truncate">
                {t("logs.hotspots.failingDesc")}
              </p>
            </div>
          </div>
          <span className="px-1.5 py-0.5 rounded-[2px] border border-[var(--studio-border)] bg-white text-[11px] font-mono text-[var(--studio-secondary)] tabular-nums shrink-0">
            {topFailingActions.length}
          </span>
        </div>

        <div className="divide-y divide-[var(--studio-border)] flex-1">
          {topFailingActions.length === 0 ? (
            <div className="p-6 text-center text-xs text-[var(--studio-muted)]">
              {t("logs.hotspots.noFailing")}
            </div>
          ) : (
            topFailingActions.map((item, idx) => (
              <div
                key={`${item.action}-${item.path}-${idx}`}
                className="p-3.5 space-y-1.5 hover:bg-[var(--studio-surface-subtle)] transition-colors"
              >
                <div className="flex items-start justify-between gap-2">
                  <div className="min-w-0">
                    <div className="flex items-center gap-1.5 flex-wrap">
                      {item.method && (
                        <span className="px-1.5 py-0.5 rounded-[2px] bg-[var(--studio-surface-subtle)] border border-[var(--studio-border)] font-mono text-[10px] font-semibold text-[var(--studio-ink)]">
                          {item.method}
                        </span>
                      )}
                      <span className="font-mono text-xs font-medium text-[var(--studio-ink)] break-all">
                        {item.path || item.action}
                      </span>
                    </div>
                    <div className="mt-1 flex items-center gap-2 text-[11px] text-[var(--studio-muted)]">
                      <span className="px-1.5 py-0.5 rounded-[2px] bg-[var(--studio-surface-subtle)] border border-[var(--studio-border)] text-[var(--studio-secondary)]">
                        {item.feature}
                      </span>
                      <span className="tabular-nums">
                        {`${t("logs.hotspots.httpStatus")} ${item.lastStatusCode}`}
                      </span>
                    </div>
                  </div>
                  <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-[2px] border border-[var(--studio-danger-border)] bg-[var(--studio-danger-bg)] text-[var(--studio-danger-ink)] text-[11px] font-mono font-semibold tabular-nums shrink-0">
                    <XCircle className="h-3 w-3" />
                    {formatPercent(item.errorRate)}
                  </span>
                </div>

                <div className="flex items-center justify-between gap-2 text-[11px] text-[var(--studio-muted)] font-mono tabular-nums">
                  <span>
                    {`${item.errorCount}/${item.totalCount} ${t("logs.hotspots.errorsUnit")}`}
                  </span>
                  <span>
                    {`${formatLatencyMs(item.avgLatencyMs)} · ${formatDateTime(item.lastSeenAt)}`}
                  </span>
                </div>
              </div>
            ))
          )}
        </div>
      </section>

      <section className="studio-card overflow-hidden flex flex-col min-w-0">
        <div className="px-4 py-3 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex items-center justify-between gap-2">
          <div className="flex items-center gap-2 min-w-0">
            <Clock className="h-4 w-4 text-[var(--studio-warning-ink)] shrink-0" />
            <div className="min-w-0">
              <h3 className="text-xs font-semibold uppercase tracking-wider text-[var(--studio-ink)] truncate">
                {t("logs.hotspots.slowestTitle")}
              </h3>
              <p className="text-[11px] text-[var(--studio-muted)] truncate">
                {t("logs.hotspots.slowestDesc")}
              </p>
            </div>
          </div>
          <span className="px-1.5 py-0.5 rounded-[2px] border border-[var(--studio-border)] bg-white text-[11px] font-mono text-[var(--studio-secondary)] tabular-nums shrink-0">
            {slowestActions.length}
          </span>
        </div>

        <div className="divide-y divide-[var(--studio-border)] flex-1">
          {renderSlowestActionsList(slowestActions, t)}
        </div>
      </section>

      <section className="studio-card overflow-hidden flex flex-col min-w-0">
        <div className="px-4 py-3 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex items-center justify-between gap-2">
          <div className="flex items-center gap-2 min-w-0">
            <Send className="h-4 w-4 text-[var(--studio-primary)] shrink-0" />
            <div className="min-w-0">
              <h3 className="text-xs font-semibold uppercase tracking-wider text-[var(--studio-ink)] truncate">
                {t("logs.hotspots.publishTitle")}
              </h3>
              <p className="text-[11px] text-[var(--studio-muted)] truncate">
                {t("logs.hotspots.publishDesc")}
              </p>
            </div>
          </div>
          <span className="px-1.5 py-0.5 rounded-[2px] border border-[var(--studio-border)] bg-white text-[11px] font-mono text-[var(--studio-secondary)] tabular-nums shrink-0">
            {recentPublishErrors.length}
          </span>
        </div>

        <div className="divide-y divide-[var(--studio-border)] flex-1">
          {recentPublishErrors.length === 0 ? (
            <div className="p-6 text-center text-xs text-[var(--studio-muted)]">
              {t("logs.hotspots.noPublishErrors")}
            </div>
          ) : (
            recentPublishErrors.map((item) => (
              <div
                key={item.id}
                className="p-3.5 space-y-1.5 hover:bg-[var(--studio-surface-subtle)] transition-colors"
              >
                <div className="flex items-center justify-between gap-2">
                  <div className="flex items-center gap-1.5 min-w-0">
                    <span className="px-1.5 py-0.5 rounded-[2px] bg-[var(--studio-surface-subtle)] border border-[var(--studio-border)] text-[10px] font-semibold uppercase text-[var(--studio-secondary)] shrink-0">
                      {item.platform}
                    </span>
                    <span className="font-mono text-xs text-[var(--studio-ink)] truncate">
                      {item.action}
                    </span>
                  </div>
                  <span className="font-mono text-[11px] text-[var(--studio-muted)] tabular-nums shrink-0">
                    {formatDateTime(item.createdAt)}
                  </span>
                </div>

                {item.target && (
                  <p className="text-xs font-medium text-[var(--studio-ink)] truncate">
                    {item.target}
                  </p>
                )}

                {item.errorMessage && (
                  <p className="text-xs text-[var(--studio-danger-ink)] break-words">
                    {item.errorMessage}
                  </p>
                )}

                {item.detail && (
                  <p className="text-[11px] text-[var(--studio-secondary)] break-words">
                    {item.detail}
                  </p>
                )}
              </div>
            ))
          )}
        </div>
      </section>
    </div>
  );
};
