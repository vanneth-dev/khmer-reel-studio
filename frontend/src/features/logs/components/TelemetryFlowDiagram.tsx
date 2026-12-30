import React, { useMemo, useState } from "react";
import {
  AlertTriangle,
  CheckCircle2,
  CircleDashed,
  GitBranch,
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

interface FlowNodeItem {
  id: FlowNodeId;
  x: number;
  y: number;
  width: number;
  height: number;
  title: string;
  metric: string;
  subMetric: string;
  status: LogsHealthStatus;
  detailPrimaryLabel: string;
  detailPrimaryValue: string;
  detailSecondaryLabel: string;
  detailSecondaryValue: string;
  detailHint: string;
}

function truncateSvg(value: string, maxChars: number): string {
  if (value.length <= maxChars) {
    return value;
  }
  return `${value.slice(0, maxChars - 1)}…`;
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

function computeShare(part: number, total: number): number {
  if (total <= 0) {
    return 0;
  }
  return (part / total) * 100;
}

function getErrorOutcomeStatus(errorCount: number, errorRate: number): LogsHealthStatus {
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

  const nodes = useMemo<FlowNodeItem[]>(() => {
    const totalEvents = overview?.totalEvents ?? 0;
    const totalErrors = overview?.totalErrors ?? 0;
    const healthyCount = Math.max(0, totalEvents - totalErrors);
    const errorRate = overview?.errorRate ?? 0;
    const avgLatencyMs = overview?.avgLatencyMs ?? 0;
    const userEvents = overview?.userEvents ?? 0;
    const agentEvents = overview?.agentEvents ?? 0;
    const systemEvents = overview?.systemEvents ?? 0;
    const pageViews = overview?.pageViews ?? 0;
    const apiCalls = overview?.apiCalls ?? 0;
    const uiActions = overview?.uiActions ?? 0;
    const publishTotal = overview?.publishTotal ?? 0;
    const publishOk = overview?.publishOkCount ?? 0;
    const publishErrors = overview?.publishErrorCount ?? 0;

    const userStatus: LogsHealthStatus = userEvents > 0 ? "healthy" : "idle";
    const agentStatus: LogsHealthStatus = agentEvents > 0 ? "healthy" : "idle";
    const systemStatus: LogsHealthStatus = systemEvents > 0 ? "healthy" : "idle";
    const healthyStatus: LogsHealthStatus =
      healthyCount > 0 ? "healthy" : "idle";
    const errorStatus = getErrorOutcomeStatus(totalErrors, errorRate);
    const publishStatus = getPublishOutcomeStatus(publishTotal, publishErrors);

    return [
      {
        id: "user",
        x: 20,
        y: 16,
        width: 214,
        height: 54,
        title: t("logs.flow.sourceUser"),
        metric: formatCompactNumber(userEvents),
        subMetric: `${formatPercent(computeShare(userEvents, totalEvents))} · ${t("logs.flow.share")}`,
        status: userStatus,
        detailPrimaryLabel: t("logs.flow.eventsLabel"),
        detailPrimaryValue: userEvents.toLocaleString(),
        detailSecondaryLabel: t("logs.flow.pageUiSplit"),
        detailSecondaryValue: `${pageViews.toLocaleString()} / ${uiActions.toLocaleString()}`,
        detailHint: t("logs.flow.hintUser"),
      },
      {
        id: "agent",
        x: 20,
        y: 83,
        width: 214,
        height: 54,
        title: t("logs.flow.sourceAgent"),
        metric: formatCompactNumber(agentEvents),
        subMetric: `${formatPercent(computeShare(agentEvents, totalEvents))} · ${t("logs.flow.share")}`,
        status: agentStatus,
        detailPrimaryLabel: t("logs.flow.eventsLabel"),
        detailPrimaryValue: agentEvents.toLocaleString(),
        detailSecondaryLabel: t("logs.flow.apiCallsLabel"),
        detailSecondaryValue: apiCalls.toLocaleString(),
        detailHint: t("logs.flow.hintAgent"),
      },
      {
        id: "system",
        x: 20,
        y: 150,
        width: 214,
        height: 54,
        title: t("logs.flow.sourceSystem"),
        metric: formatCompactNumber(systemEvents),
        subMetric: `${formatPercent(computeShare(systemEvents, totalEvents))} · ${t("logs.flow.share")}`,
        status: systemStatus,
        detailPrimaryLabel: t("logs.flow.eventsLabel"),
        detailPrimaryValue: systemEvents.toLocaleString(),
        detailSecondaryLabel: t("logs.flow.share"),
        detailSecondaryValue: formatPercent(computeShare(systemEvents, totalEvents)),
        detailHint: t("logs.flow.hintSystem"),
      },
      {
        id: "hub",
        x: 348,
        y: 42,
        width: 264,
        height: 136,
        title: t("logs.flow.hubTitle"),
        metric: formatCompactNumber(totalEvents),
        subMetric: `${formatLatencyMs(avgLatencyMs)} · ${Math.round(reliabilityScore)}/100`,
        status,
        detailPrimaryLabel: t("logs.flow.totalEventsLabel"),
        detailPrimaryValue: totalEvents.toLocaleString(),
        detailSecondaryLabel: t("logs.flow.avgLatencyLabel"),
        detailSecondaryValue: formatLatencyMs(avgLatencyMs),
        detailHint: t("logs.flow.hintHub"),
      },
      {
        id: "healthy",
        x: 726,
        y: 16,
        width: 214,
        height: 54,
        title: t("logs.flow.outcomeHealthy"),
        metric: formatCompactNumber(healthyCount),
        subMetric: `${formatPercent(computeShare(healthyCount, totalEvents))} · 2xx/3xx`,
        status: healthyStatus,
        detailPrimaryLabel: t("logs.flow.healthyEventsLabel"),
        detailPrimaryValue: healthyCount.toLocaleString(),
        detailSecondaryLabel: t("logs.flow.successRateLabel"),
        detailSecondaryValue: formatPercent(computeShare(healthyCount, totalEvents)),
        detailHint: t("logs.flow.hintHealthy"),
      },
      {
        id: "errors",
        x: 726,
        y: 83,
        width: 214,
        height: 54,
        title: t("logs.flow.outcomeErrors"),
        metric: formatCompactNumber(totalErrors),
        subMetric: `${formatPercent(errorRate)} · 4xx/5xx`,
        status: errorStatus,
        detailPrimaryLabel: t("logs.flow.errorEventsLabel"),
        detailPrimaryValue: totalErrors.toLocaleString(),
        detailSecondaryLabel: t("logs.flow.errorRateLabel"),
        detailSecondaryValue: formatPercent(errorRate),
        detailHint: t("logs.flow.hintErrors"),
      },
      {
        id: "publish",
        x: 726,
        y: 150,
        width: 214,
        height: 54,
        title: t("logs.flow.outcomePublish"),
        metric: formatCompactNumber(publishTotal),
        subMetric: `${publishOk} OK · ${publishErrors} ${t("logs.flow.errShort")}`,
        status: publishStatus,
        detailPrimaryLabel: t("logs.flow.publishOkLabel"),
        detailPrimaryValue: publishOk.toLocaleString(),
        detailSecondaryLabel: t("logs.flow.publishErrLabel"),
        detailSecondaryValue: publishErrors.toLocaleString(),
        detailHint: t("logs.flow.hintPublish"),
      },
    ];
  }, [overview, reliabilityScore, status, t]);

  const selectedNode = useMemo(() => {
    const found = nodes.find((node) => node.id === selectedId);
    return found ?? nodes[3];
  }, [nodes, selectedId]);

  const selectedTone = selectedNode
    ? getStatusTone(selectedNode.status)
    : getStatusTone("idle");

  const leftConnectorTargets = [
    { id: "user", y: 43, hubY: 74 },
    { id: "agent", y: 110, hubY: 110 },
    { id: "system", y: 177, hubY: 146 },
  ];

  const rightConnectorTargets = [
    { id: "healthy", y: 43, hubY: 74, color: "#059669" },
    { id: "errors", y: 110, hubY: 110, color: "#E11D48" },
    { id: "publish", y: 177, hubY: 146, color: "#4F46E5" },
  ];

  return (
    <section className="studio-card overflow-hidden">
      <div className="px-4 py-3 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
        <div className="flex items-center gap-2">
          <GitBranch className="h-4 w-4 text-[var(--studio-primary)] shrink-0" />
          <div>
            <h2 className="text-xs font-semibold uppercase tracking-wider text-[var(--studio-ink)]">
              {t("logs.flow.title")}
            </h2>
            <p className="text-[11px] text-[var(--studio-muted)]">
              {t("logs.flow.subtitle")}
            </p>
          </div>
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

      <div className="p-4 bg-white overflow-x-auto">
        <svg
          viewBox="0 0 960 220"
          className="w-full min-w-[740px] h-auto block select-none"
          role="img"
          aria-label={t("logs.flow.title")}
        >
          <defs>
            <marker
              id="krs-log-arrow-in"
              viewBox="0 0 10 10"
              refX="8"
              refY="5"
              markerWidth="6"
              markerHeight="6"
              orient="auto-start-reverse"
            >
              <path d="M 0 1 L 10 5 L 0 9 z" fill="#94A3B8" />
            </marker>
            <marker
              id="krs-log-arrow-ok"
              viewBox="0 0 10 10"
              refX="8"
              refY="5"
              markerWidth="6"
              markerHeight="6"
              orient="auto-start-reverse"
            >
              <path d="M 0 1 L 10 5 L 0 9 z" fill="#059669" />
            </marker>
            <marker
              id="krs-log-arrow-err"
              viewBox="0 0 10 10"
              refX="8"
              refY="5"
              markerWidth="6"
              markerHeight="6"
              orient="auto-start-reverse"
            >
              <path d="M 0 1 L 10 5 L 0 9 z" fill="#E11D48" />
            </marker>
            <marker
              id="krs-log-arrow-pub"
              viewBox="0 0 10 10"
              refX="8"
              refY="5"
              markerWidth="6"
              markerHeight="6"
              orient="auto-start-reverse"
            >
              <path d="M 0 1 L 10 5 L 0 9 z" fill="#4F46E5" />
            </marker>
          </defs>

          {leftConnectorTargets.map((conn) => (
            <path
              key={conn.id}
              d={`M 234 ${conn.y} C 292 ${conn.y}, 292 ${conn.hubY}, 344 ${conn.hubY}`}
              fill="none"
              stroke="#94A3B8"
              strokeWidth="1.6"
              markerEnd="url(#krs-log-arrow-in)"
            />
          ))}

          {rightConnectorTargets.map((conn) => {
            let markerId = "url(#krs-log-arrow-pub)";
            if (conn.id === "healthy") {
              markerId = "url(#krs-log-arrow-ok)";
            } else if (conn.id === "errors") {
              markerId = "url(#krs-log-arrow-err)";
            }
            return (
              <path
                key={conn.id}
                d={`M 612 ${conn.hubY} C 668 ${conn.hubY}, 668 ${conn.y}, 722 ${conn.y}`}
                fill="none"
                stroke={conn.color}
                strokeWidth="1.6"
                markerEnd={markerId}
              />
            );
          })}

          {nodes.map((node) => {
            const tone = getStatusTone(node.status);
            const isSelected = selectedNode && selectedNode.id === node.id;
            const strokeColor = isSelected ? "#4F46E5" : "#D8DDEF";
            const strokeWidth = isSelected ? 2 : 1;
            const fillColor = isSelected ? "#F6F7FC" : "#FFFFFF";
            const isHub = node.id === "hub";

            return (
              <g
                key={node.id}
                role="button"
                tabIndex={0}
                aria-pressed={Boolean(isSelected)}
                aria-label={node.title}
                onClick={() => setSelectedId(node.id)}
                onKeyDown={(event) => {
                  if (event.key === "Enter" || event.key === " ") {
                    event.preventDefault();
                    setSelectedId(node.id);
                  }
                }}
                style={{ cursor: "pointer" }}
              >
                <rect
                  x={node.x}
                  y={node.y}
                  width={node.width}
                  height={node.height}
                  rx={3}
                  fill={fillColor}
                  stroke={strokeColor}
                  strokeWidth={strokeWidth}
                />

                <rect
                  x={node.x}
                  y={node.y}
                  width={node.width}
                  height={3}
                  rx={1}
                  fill={tone.barColor}
                />

                {isHub ? (
                  <>
                    <circle
                      cx={node.x + 16}
                      cy={node.y + 24}
                      r={4.5}
                      fill={tone.dotColor}
                    />
                    <text
                      x={node.x + 28}
                      y={node.y + 28}
                      fontSize="11.5"
                      fontWeight="700"
                      fill="#14171F"
                    >
                      {truncateSvg(node.title, 24)}
                    </text>

                    <rect
                      x={node.x + node.width - 54}
                      y={node.y + 13}
                      width={42}
                      height={20}
                      rx={2}
                      fill={tone.bgSoft}
                      stroke={tone.borderColor}
                      strokeWidth="1"
                    />
                    <text
                      x={node.x + node.width - 33}
                      y={node.y + 27}
                      textAnchor="middle"
                      fontSize="11"
                      fontWeight="700"
                      fill={tone.textColor}
                    >
                      {Math.round(reliabilityScore)}
                    </text>

                    <text
                      x={node.x + 16}
                      y={node.y + 74}
                      fontSize="26"
                      fontWeight="700"
                      fill="#14171F"
                    >
                      {node.metric}
                    </text>
                    <text
                      x={node.x + 16}
                      y={node.y + 94}
                      fontSize="10.5"
                      fontWeight="500"
                      fill="#526071"
                    >
                      {truncateSvg(t("logs.flow.totalEventsLabel"), 28)}
                    </text>

                    <line
                      x1={node.x + 16}
                      y1={node.y + 106}
                      x2={node.x + node.width - 16}
                      y2={node.y + 106}
                      stroke="#E2E8F0"
                      strokeWidth="1"
                    />
                    <text
                      x={node.x + 16}
                      y={node.y + 123}
                      fontSize="10.5"
                      fontWeight="600"
                      fill="#3730A3"
                    >
                      {truncateSvg(node.subMetric, 32)}
                    </text>
                  </>
                ) : (
                  <>
                    <circle
                      cx={node.x + 14}
                      cy={node.y + 21}
                      r={4}
                      fill={tone.dotColor}
                    />
                    <text
                      x={node.x + 24}
                      y={node.y + 25}
                      fontSize="11"
                      fontWeight="600"
                      fill="#14171F"
                    >
                      {truncateSvg(node.title, 20)}
                    </text>

                    <text
                      x={node.x + node.width - 12}
                      y={node.y + 25}
                      textAnchor="end"
                      fontSize="12"
                      fontWeight="700"
                      fill="#14171F"
                    >
                      {node.metric}
                    </text>

                    <text
                      x={node.x + 14}
                      y={node.y + 44}
                      fontSize="10"
                      fontWeight="500"
                      fill="#526071"
                    >
                      {truncateSvg(node.subMetric, 30)}
                    </text>
                  </>
                )}
              </g>
            );
          })}
        </svg>
      </div>

      {selectedNode && (
        <div className="px-4 py-3 border-t border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
          <div className="flex flex-wrap items-center gap-2 min-w-0">
            <span
              className={`inline-flex items-center gap-1 px-2 py-0.5 rounded-[2px] border text-[11px] font-medium ${selectedTone.badgeClass}`}
            >
              {renderStatusIcon(selectedNode.status)}
              {t(selectedTone.labelKey)}
            </span>
            <span className="text-xs font-semibold text-[var(--studio-ink)] khmer-safe">
              {selectedNode.title}
            </span>
            <span className="text-xs text-[var(--studio-muted)] khmer-safe">
              {selectedNode.detailHint}
            </span>
          </div>

          <div className="flex flex-wrap items-center gap-4 text-xs shrink-0">
            <div>
              <span className="text-[var(--studio-muted)] mr-1.5">
                {selectedNode.detailPrimaryLabel}:
              </span>
              <span className="font-mono font-semibold text-[var(--studio-ink)] tabular-nums">
                {selectedNode.detailPrimaryValue}
              </span>
            </div>
            <div>
              <span className="text-[var(--studio-muted)] mr-1.5">
                {selectedNode.detailSecondaryLabel}:
              </span>
              <span className="font-mono font-semibold text-[var(--studio-ink)] tabular-nums">
                {selectedNode.detailSecondaryValue}
              </span>
            </div>
          </div>
        </div>
      )}
    </section>
  );
};
