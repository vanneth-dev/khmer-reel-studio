import React, { useMemo, useState } from "react";
import {
  Activity,
  AlertTriangle,
  Bot,
  CheckCircle2,
  CircleDashed,
  Cpu,
  Send,
  User,
  XCircle,
} from "lucide-react";
import { useI18n } from "../../../shared/i18n/I18nContext";
import type {
  ActivityOverviewMetrics,
  LogsHealthStatus,
} from "../types/logs";
import {
  formatCompactNumber,
  formatLatencyMs,
  formatPercent,
  getSpeedRating,
  getStatusTone,
} from "../utils/formatters";

interface TelemetryFlowDiagramProps {
  overview: ActivityOverviewMetrics | null;
  reliabilityScore: number;
  status: LogsHealthStatus;
}

type FlowNodeId =
  | "user"
  | "agent"
  | "system"
  | "hub"
  | "healthy"
  | "errors"
  | "publish";

interface FlowCardItem {
  id: FlowNodeId;
  title: string;
  count: string;
  subText: string;
  status: LogsHealthStatus;
  detailPrimaryLabel: string;
  detailPrimaryValue: string;
  detailSecondaryLabel: string;
  detailSecondaryValue: string;
  explanation: string;
}

function renderStatusIcon(status: LogsHealthStatus): React.ReactNode {
  if (status === "healthy") {
    return <CheckCircle2 className="h-3.5 w-3.5 shrink-0" />;
  }
  if (status === "warning") {
    return <AlertTriangle className="h-3.5 w-3.5 shrink-0" />;
  }
  if (status === "critical") {
    return <XCircle className="h-3.5 w-3.5 shrink-0" />;
  }
  return <CircleDashed className="h-3.5 w-3.5 shrink-0" />;
}

function renderCardIcon(id: FlowNodeId): React.ReactNode {
  if (id === "user") {
    return <User className="h-3.5 w-3.5 text-[var(--studio-primary)] shrink-0" />;
  }
  if (id === "agent") {
    return <Bot className="h-3.5 w-3.5 text-[#0891B2] shrink-0" />;
  }
  if (id === "system") {
    return <Cpu className="h-3.5 w-3.5 text-[var(--studio-secondary)] shrink-0" />;
  }
  if (id === "hub") {
    return <Activity className="h-4 w-4 text-[var(--studio-primary)] shrink-0" />;
  }
  if (id === "healthy") {
    return <CheckCircle2 className="h-3.5 w-3.5 text-[var(--studio-success-ink)] shrink-0" />;
  }
  if (id === "errors") {
    return <AlertTriangle className="h-3.5 w-3.5 text-[var(--studio-danger-ink)] shrink-0" />;
  }
  return <Send className="h-3.5 w-3.5 text-[var(--studio-primary)] shrink-0" />;
}

function computeShare(part: number, total: number): number {
  if (total <= 0) {
    return 0;
  }
  return (part / total) * 100;
}

function getErrorOutcomeStatus(
  errorCount: number,
  errorRate: number,
): LogsHealthStatus {
  if (errorCount === 0) {
    return "healthy";
  }
  if (errorRate >= 10 || errorCount >= 10) {
    return "critical";
  }
  return "warning";
}

function getPublishOutcomeStatus(
  total: number,
  errorCount: number,
): LogsHealthStatus {
  if (total === 0) {
    return "idle";
  }
  if (errorCount === 0) {
    return "healthy";
  }
  const failRate = (errorCount / total) * 100;
  if (failRate >= 25) {
    return "critical";
  }
  return "warning";
}

export const TelemetryFlowDiagram: React.FC<TelemetryFlowDiagramProps> = ({
  overview,
  reliabilityScore,
  status,
}) => {
  const { t } = useI18n();
  const [selectedId, setSelectedId] = useState<FlowNodeId>("hub");

  const avgLatencyMs = overview?.avgLatencyMs ?? 0;
  const speedRating = getSpeedRating(avgLatencyMs);

  const cards = useMemo(() => {
    const totalEvents = overview?.totalEvents ?? 0;
    const totalErrors = overview?.totalErrors ?? 0;
    const healthyCount = Math.max(0, totalEvents - totalErrors);
    const errorRate = overview?.errorRate ?? 0;
    const userEvents = overview?.userEvents ?? 0;
    const agentEvents = overview?.agentEvents ?? 0;
    const systemEvents = overview?.systemEvents ?? 0;
    const pageViews = overview?.pageViews ?? 0;
    const apiCalls = overview?.apiCalls ?? 0;
    const uiActions = overview?.uiActions ?? 0;
    const publishTotal = overview?.publishTotal ?? 0;
    const publishOk = overview?.publishOkCount ?? 0;
    const publishErrors = overview?.publishErrorCount ?? 0;

    const leftCards: FlowCardItem[] = [
      {
        id: "user",
        title: t("logs.flow.sourceUser"),
        count: formatCompactNumber(userEvents),
        subText: `${formatPercent(computeShare(userEvents, totalEvents))} ${t("logs.flow.ofTotal")}`,
        status: userEvents > 0 ? "healthy" : "idle",
        detailPrimaryLabel: t("logs.flow.eventsLabel"),
        detailPrimaryValue: userEvents.toLocaleString(),
        detailSecondaryLabel: t("logs.flow.pageUiSplit"),
        detailSecondaryValue: `${pageViews.toLocaleString()} / ${uiActions.toLocaleString()}`,
        explanation: t("logs.flow.hintUser"),
      },
      {
        id: "agent",
        title: t("logs.flow.sourceAgent"),
        count: formatCompactNumber(agentEvents),
        subText: `${formatPercent(computeShare(agentEvents, totalEvents))} ${t("logs.flow.ofTotal")}`,
        status: agentEvents > 0 ? "healthy" : "idle",
        detailPrimaryLabel: t("logs.flow.eventsLabel"),
        detailPrimaryValue: agentEvents.toLocaleString(),
        detailSecondaryLabel: t("logs.flow.apiCallsLabel"),
        detailSecondaryValue: apiCalls.toLocaleString(),
        explanation: t("logs.flow.hintAgent"),
      },
      {
        id: "system",
        title: t("logs.flow.sourceSystem"),
        count: formatCompactNumber(systemEvents),
        subText: `${formatPercent(computeShare(systemEvents, totalEvents))} ${t("logs.flow.ofTotal")}`,
        status: systemEvents > 0 ? "healthy" : "idle",
        detailPrimaryLabel: t("logs.flow.eventsLabel"),
        detailPrimaryValue: systemEvents.toLocaleString(),
        detailSecondaryLabel: t("logs.flow.share"),
        detailSecondaryValue: formatPercent(
          computeShare(systemEvents, totalEvents),
        ),
        explanation: t("logs.flow.hintSystem"),
      },
    ];

    const hubCard: FlowCardItem = {
      id: "hub",
      title: t("logs.flow.hubTitle"),
      count: formatCompactNumber(totalEvents),
      subText: `${formatLatencyMs(avgLatencyMs)} · ${t(speedRating.labelKey)}`,
      status,
      detailPrimaryLabel: t("logs.flow.totalEventsLabel"),
      detailPrimaryValue: totalEvents.toLocaleString(),
      detailSecondaryLabel: t("logs.flow.avgLatencyLabel"),
      detailSecondaryValue: `${formatLatencyMs(avgLatencyMs)} (${t(speedRating.labelKey)})`,
      explanation: t("logs.flow.hintHub"),
    };

    const rightCards: FlowCardItem[] = [
      {
        id: "healthy",
        title: t("logs.flow.outcomeHealthy"),
        count: formatCompactNumber(healthyCount),
        subText: `${formatPercent(computeShare(healthyCount, totalEvents))} ${t("logs.flow.workedRate")}`,
        status: healthyCount > 0 ? "healthy" : "idle",
        detailPrimaryLabel: t("logs.flow.healthyEventsLabel"),
        detailPrimaryValue: healthyCount.toLocaleString(),
        detailSecondaryLabel: t("logs.flow.successRateLabel"),
        detailSecondaryValue: formatPercent(
          computeShare(healthyCount, totalEvents),
        ),
        explanation: t("logs.flow.hintHealthy"),
      },
      {
        id: "errors",
        title: t("logs.flow.outcomeErrors"),
        count: formatCompactNumber(totalErrors),
        subText: `${formatPercent(errorRate)} ${t("logs.flow.errorRateShort")}`,
        status: getErrorOutcomeStatus(totalErrors, errorRate),
        detailPrimaryLabel: t("logs.flow.errorEventsLabel"),
        detailPrimaryValue: totalErrors.toLocaleString(),
        detailSecondaryLabel: t("logs.flow.errorRateLabel"),
        detailSecondaryValue: formatPercent(errorRate),
        explanation: t("logs.flow.hintErrors"),
      },
      {
        id: "publish",
        title: t("logs.flow.outcomePublish"),
        count: formatCompactNumber(publishTotal),
        subText: `${publishOk} ${t("logs.flow.okShort")} · ${publishErrors} ${t("logs.flow.errShort")}`,
        status: getPublishOutcomeStatus(publishTotal, publishErrors),
        detailPrimaryLabel: t("logs.flow.publishOkLabel"),
        detailPrimaryValue: publishOk.toLocaleString(),
        detailSecondaryLabel: t("logs.flow.publishErrLabel"),
        detailSecondaryValue: publishErrors.toLocaleString(),
        explanation: t("logs.flow.hintPublish"),
      },
    ];

    return {
      leftCards,
      hubCard,
      rightCards,
      allCards: [...leftCards, hubCard, ...rightCards],
    };
  }, [overview, status, avgLatencyMs, speedRating.labelKey, t]);

  const selectedCard = useMemo(() => {
    const found = cards.allCards.find((card) => card.id === selectedId);
    return found ?? cards.hubCard;
  }, [cards, selectedId]);

  const selectedTone = getStatusTone(selectedCard.status);
  const hubTone = getStatusTone(cards.hubCard.status);

  const renderSmallFlowCard = (card: FlowCardItem): React.ReactNode => {
    const isSelected = selectedCard.id === card.id;
    const tone = getStatusTone(card.status);
    return (
      <button
        key={card.id}
        type="button"
        aria-pressed={isSelected}
        onClick={() => setSelectedId(card.id)}
        className={
          isSelected
            ? "w-full text-left rounded-[3px] border-2 border-[var(--studio-primary)] bg-[var(--studio-surface-subtle)] p-3 flex items-center justify-between gap-3 transition-colors min-w-0"
            : "w-full text-left rounded-[3px] border border-[var(--studio-border)] bg-white hover:bg-[var(--studio-surface-subtle)] p-3 flex items-center justify-between gap-3 transition-colors min-w-0"
        }
      >
        <div className="min-w-0 space-y-0.5">
          <div className="flex items-center gap-1.5">
            {renderCardIcon(card.id)}
            <span className="text-xs font-semibold text-[var(--studio-ink)] whitespace-normal break-words khmer-safe">
              {card.title}
            </span>
          </div>
          <p className="text-[11px] text-[var(--studio-muted)] whitespace-normal break-words khmer-safe">
            {card.subText}
          </p>
        </div>

        <div className="flex items-center gap-2 shrink-0">
          <span className="text-base font-bold text-[var(--studio-ink)] tabular-nums">
            {card.count}
          </span>
          <span
            className="h-2.5 w-2.5 rounded-full shrink-0"
            style={{ backgroundColor: tone.dotColor }}
          />
        </div>
      </button>
    );
  };

  return (
    <section className="studio-card overflow-hidden">
      <div className="px-4 py-3 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h2 className="text-xs font-semibold uppercase tracking-wider text-[var(--studio-ink)] khmer-safe">
            {t("logs.flow.title")}
          </h2>
          <p className="text-xs text-[var(--studio-muted)] mt-0.5 khmer-safe">
            {t("logs.flow.subtitle")}
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-3 text-[11px] text-[var(--studio-secondary)]">
          <span className="inline-flex items-center gap-1.5">
            <span className="h-2 w-2 rounded-full bg-[#047857]" />
            {t("logs.status.healthy")}
          </span>
          <span className="inline-flex items-center gap-1.5">
            <span className="h-2 w-2 rounded-full bg-[#B45309]" />
            {t("logs.status.warning")}
          </span>
          <span className="inline-flex items-center gap-1.5">
            <span className="h-2 w-2 rounded-full bg-[#BE123C]" />
            {t("logs.status.critical")}
          </span>
          <span className="inline-flex items-center gap-1.5">
            <span className="h-2 w-2 rounded-full bg-[#64748B]" />
            {t("logs.status.idle")}
          </span>
        </div>
      </div>

      <div className="p-4 bg-white">
        <div className="grid grid-cols-1 lg:grid-cols-[1fr_auto_1fr_auto_1fr] gap-3 items-stretch">
          <div className="space-y-2 min-w-0">
            <p className="text-[11px] font-semibold uppercase tracking-wider text-[var(--studio-muted)] px-0.5 khmer-safe">
              {t("logs.flow.colWho")}
            </p>
            <div className="space-y-2">
              {cards.leftCards.map((card) => renderSmallFlowCard(card))}
            </div>
          </div>

          <div
            aria-hidden="true"
            className="hidden lg:flex items-center justify-center px-1"
          >
            <svg width="28" height="28" viewBox="0 0 28 28" fill="none">
              <path
                d="M3 14H24M24 14L17 7M24 14L17 21"
                stroke="#94A3B8"
                strokeWidth="1.8"
                strokeLinecap="round"
                strokeLinejoin="round"
              />
            </svg>
          </div>

          <div className="flex flex-col space-y-2 min-w-0">
            <p className="text-[11px] font-semibold uppercase tracking-wider text-[var(--studio-muted)] px-0.5 khmer-safe">
              {t("logs.flow.colCenter")}
            </p>
            <button
              type="button"
              aria-pressed={selectedCard.id === "hub"}
              onClick={() => setSelectedId("hub")}
              className={
                selectedCard.id === "hub"
                  ? "flex-1 w-full text-left rounded-[3px] border-2 border-[var(--studio-primary)] bg-[var(--studio-surface-subtle)] p-4 flex flex-col justify-between gap-3 transition-colors min-w-0"
                  : "flex-1 w-full text-left rounded-[3px] border border-[var(--studio-border)] bg-white hover:bg-[var(--studio-surface-subtle)] p-4 flex flex-col justify-between gap-3 transition-colors min-w-0"
              }
            >
              <div className="flex items-center justify-between gap-2 flex-wrap">
                <div className="flex items-center gap-2">
                  {renderCardIcon("hub")}
                  <span className="text-sm font-semibold text-[var(--studio-ink)] khmer-safe">
                    {cards.hubCard.title}
                  </span>
                </div>
                <span
                  className={`inline-flex items-center gap-1 px-2 py-0.5 rounded-[2px] border text-[11px] font-medium ${hubTone.badgeClass}`}
                >
                  {renderStatusIcon(cards.hubCard.status)}
                  {`${Math.round(reliabilityScore)}/100`}
                </span>
              </div>

              <div className="space-y-1">
                <div className="flex items-baseline gap-2 flex-wrap">
                  <span className="text-3xl font-bold tracking-tight text-[var(--studio-ink)] tabular-nums">
                    {cards.hubCard.count}
                  </span>
                  <span className="text-xs font-medium text-[var(--studio-secondary)] khmer-safe">
                    {t("logs.flow.totalEventsLabel")}
                  </span>
                </div>
              </div>

              <div className="pt-2.5 border-t border-[var(--studio-border)] flex flex-wrap items-center justify-between gap-2 text-xs">
                <span className="text-[var(--studio-muted)] khmer-safe">
                  {t("logs.flow.avgLatencyLabel")}
                </span>
                <div className="flex items-center gap-1.5">
                  <span className="font-mono font-semibold text-[var(--studio-ink)] tabular-nums">
                    {formatLatencyMs(avgLatencyMs)}
                  </span>
                  <span
                    className={`px-1.5 py-0.5 rounded-[2px] border text-[10px] font-semibold ${speedRating.badgeClass}`}
                  >
                    {t(speedRating.labelKey)}
                  </span>
                </div>
              </div>
            </button>
          </div>

          <div
            aria-hidden="true"
            className="hidden lg:flex items-center justify-center px-1"
          >
            <svg width="28" height="28" viewBox="0 0 28 28" fill="none">
              <path
                d="M3 14H24M24 14L17 7M24 14L17 21"
                stroke="#4F46E5"
                strokeWidth="1.8"
                strokeLinecap="round"
                strokeLinejoin="round"
              />
            </svg>
          </div>

          <div className="space-y-2 min-w-0">
            <p className="text-[11px] font-semibold uppercase tracking-wider text-[var(--studio-muted)] px-0.5 khmer-safe">
              {t("logs.flow.colResults")}
            </p>
            <div className="space-y-2">
              {cards.rightCards.map((card) => renderSmallFlowCard(card))}
            </div>
          </div>
        </div>
      </div>

      <div className="px-4 py-3 border-t border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
        <div className="flex flex-wrap items-center gap-2 min-w-0">
          <span
            className={`inline-flex items-center gap-1 px-2 py-0.5 rounded-[2px] border text-[11px] font-medium ${selectedTone.badgeClass}`}
          >
            {renderStatusIcon(selectedCard.status)}
            {t(selectedTone.labelKey)}
          </span>
          <span className="text-xs font-semibold text-[var(--studio-ink)] khmer-safe">
            {selectedCard.title}
          </span>
          <span className="text-xs text-[var(--studio-secondary)] khmer-safe">
            {selectedCard.explanation}
          </span>
        </div>

        <div className="flex flex-wrap items-center gap-4 text-xs shrink-0">
          <div>
            <span className="text-[var(--studio-muted)] mr-1.5">
              {selectedCard.detailPrimaryLabel}:
            </span>
            <span className="font-mono font-semibold text-[var(--studio-ink)] tabular-nums">
              {selectedCard.detailPrimaryValue}
            </span>
          </div>
          <div>
            <span className="text-[var(--studio-muted)] mr-1.5">
              {selectedCard.detailSecondaryLabel}:
            </span>
            <span className="font-mono font-semibold text-[var(--studio-ink)] tabular-nums">
              {selectedCard.detailSecondaryValue}
            </span>
          </div>
        </div>
      </div>
    </section>
  );
};
