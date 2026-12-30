import React, { useEffect, useMemo, useState } from "react";
import {
  AlertTriangle,
  CheckCircle2,
  CircleDashed,
  GitBranch,
  XCircle,
} from "lucide-react";
import { useI18n } from "../../../shared/i18n/I18nContext";
import type { HealthStatus, PipelineNodeStat } from "../types/analytics";
import { getStatusTone } from "../utils/formatters";

interface SystemPipelineDiagramProps {
  nodes: PipelineNodeStat[];
  hooksTracked: number;
  memoryRulesEnabled: number;
}

const NODE_WIDTH = 136;
const NODE_HEIGHT = 112;
const NODE_GAP = 22;
const START_X = 17;
const NODE_Y = 22;

function getDefaultNodes(t: (key: string) => string): PipelineNodeStat[] {
  return [
    {
      id: "research",
      label: t("analytics.pipeline.stageResearch"),
      stage: 1,
      status: "idle",
      metricLabel: t("analytics.pipeline.events"),
      metricValue: "0",
      subMetric: "-",
      errorCount: 0,
      healthScore: 0,
    },
    {
      id: "skills",
      label: t("analytics.pipeline.stageSkills"),
      stage: 2,
      status: "idle",
      metricLabel: t("analytics.pipeline.skills"),
      metricValue: "0",
      subMetric: "-",
      errorCount: 0,
      healthScore: 0,
    },
    {
      id: "production",
      label: t("analytics.pipeline.stageProduction"),
      stage: 3,
      status: "idle",
      metricLabel: t("analytics.pipeline.voiceVideo"),
      metricValue: "0",
      subMetric: "-",
      errorCount: 0,
      healthScore: 0,
    },
    {
      id: "projects",
      label: t("analytics.pipeline.stageProjects"),
      stage: 4,
      status: "idle",
      metricLabel: t("analytics.pipeline.projects"),
      metricValue: "0",
      subMetric: "-",
      errorCount: 0,
      healthScore: 0,
    },
    {
      id: "publish",
      label: t("analytics.pipeline.stagePublish"),
      stage: 5,
      status: "idle",
      metricLabel: t("analytics.pipeline.publish"),
      metricValue: "0%",
      subMetric: "-",
      errorCount: 0,
      healthScore: 0,
    },
    {
      id: "analytics",
      label: t("analytics.pipeline.stageAnalytics"),
      stage: 6,
      status: "idle",
      metricLabel: t("analytics.pipeline.hooks"),
      metricValue: "0",
      subMetric: "-",
      errorCount: 0,
      healthScore: 0,
    },
  ];
}

function truncateSvgText(value: string, maxChars: number): string {
  if (value.length <= maxChars) {
    return value;
  }
  return `${value.slice(0, maxChars - 1)}…`;
}

function renderStatusIcon(status: HealthStatus): React.ReactNode {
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

export const SystemPipelineDiagram: React.FC<SystemPipelineDiagramProps> = ({
  nodes,
  hooksTracked,
  memoryRulesEnabled,
}) => {
  const { t } = useI18n();

  const stageNodes = useMemo(() => {
    if (nodes.length >= 6) {
      return [...nodes].sort((a, b) => a.stage - b.stage).slice(0, 6);
    }
    const defaults = getDefaultNodes(t);
    if (nodes.length === 0) {
      return defaults;
    }
    const byStage = new Map<number, PipelineNodeStat>();
    for (const item of nodes) {
      byStage.set(item.stage, item);
    }
    return defaults.map((fallback) => byStage.get(fallback.stage) ?? fallback);
  }, [nodes, t]);

  const [selectedId, setSelectedId] = useState<string>(stageNodes[0]?.id ?? "research");

  useEffect(() => {
    const exists = stageNodes.some((node) => node.id === selectedId);
    if (!exists && stageNodes[0]) {
      setSelectedId(stageNodes[0].id);
    }
  }, [selectedId, stageNodes]);

  const selectedNode = useMemo(() => {
    const found = stageNodes.find((item) => item.id === selectedId);
    return found ?? stageNodes[0];
  }, [selectedId, stageNodes]);

  const stage2CenterX = START_X + 1 * (NODE_WIDTH + NODE_GAP) + NODE_WIDTH / 2;
  const stage6CenterX = START_X + 5 * (NODE_WIDTH + NODE_GAP) + NODE_WIDTH / 2;
  const loopBottomY = 196;
  const loopMidX = (stage2CenterX + stage6CenterX) / 2;
  const loopLabel = `${t("analytics.pipeline.feedbackLoop")} · ${hooksTracked} ${t("analytics.pipeline.hooksUnit")} · ${memoryRulesEnabled} ${t("analytics.pipeline.rulesUnit")}`;

  const selectedTone = selectedNode
    ? getStatusTone(selectedNode.status)
    : getStatusTone("idle");

  return (
    <section className="studio-card overflow-hidden">
      <div className="px-4 py-3 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
        <div className="flex items-center gap-2">
          <GitBranch className="h-4 w-4 text-[var(--studio-primary)] shrink-0" />
          <div>
            <h2 className="text-xs font-semibold uppercase tracking-wider text-[var(--studio-ink)]">
              {t("analytics.pipeline.title")}
            </h2>
            <p className="text-[11px] text-[var(--studio-muted)]">
              {t("analytics.pipeline.subtitle")}
            </p>
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-3 text-[11px] text-[var(--studio-secondary)]">
          <span className="inline-flex items-center gap-1.5">
            <span className="h-2 w-2 rounded-full bg-[#047857]" />
            {t("analytics.status.healthy")}
          </span>
          <span className="inline-flex items-center gap-1.5">
            <span className="h-2 w-2 rounded-full bg-[#B45309]" />
            {t("analytics.status.warning")}
          </span>
          <span className="inline-flex items-center gap-1.5">
            <span className="h-2 w-2 rounded-full bg-[#BE123C]" />
            {t("analytics.status.critical")}
          </span>
          <span className="inline-flex items-center gap-1.5">
            <span className="h-2 w-2 rounded-full bg-[#64748B]" />
            {t("analytics.status.idle")}
          </span>
        </div>
      </div>

      <div className="p-4 bg-white overflow-x-auto">
        <svg
          viewBox="0 0 960 230"
          className="w-full min-w-[740px] h-auto block select-none"
          role="img"
          aria-label={t("analytics.pipeline.title")}
        >
          <defs>
            <marker
              id="krs-arrow-forward"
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
              id="krs-arrow-loop"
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

          <path
            d={`M ${stage6CenterX} ${NODE_Y + NODE_HEIGHT} C ${stage6CenterX} ${loopBottomY}, ${stage2CenterX} ${loopBottomY}, ${stage2CenterX} ${NODE_Y + NODE_HEIGHT + 5}`}
            fill="none"
            stroke="#4F46E5"
            strokeWidth="1.75"
            strokeDasharray="5 4"
            markerEnd="url(#krs-arrow-loop)"
          />

          <rect
            x={loopMidX - 155}
            y={loopBottomY - 22}
            width={310}
            height={24}
            rx={3}
            fill="#EEF2FF"
            stroke="#C7D2FE"
            strokeWidth="1"
          />
          <text
            x={loopMidX}
            y={loopBottomY - 6}
            textAnchor="middle"
            fontSize="11"
            fontWeight="600"
            fill="#3730A3"
          >
            {truncateSvgText(loopLabel, 48)}
          </text>

          {stageNodes.map((node, idx) => {
            const x = START_X + idx * (NODE_WIDTH + NODE_GAP);
            const tone = getStatusTone(node.status);
            const isSelected = selectedNode && selectedNode.id === node.id;
            const strokeColor = isSelected ? "#4F46E5" : "#D8DDEF";
            const strokeWidth = isSelected ? 2 : 1;
            const bgColor = isSelected ? "#F6F7FC" : "#FFFFFF";

            return (
              <g key={node.id}>
                {idx < stageNodes.length - 1 && (
                  <line
                    x1={x + NODE_WIDTH + 2}
                    y1={NODE_Y + NODE_HEIGHT / 2}
                    x2={x + NODE_WIDTH + NODE_GAP - 5}
                    y2={NODE_Y + NODE_HEIGHT / 2}
                    stroke="#94A3B8"
                    strokeWidth="1.5"
                    markerEnd="url(#krs-arrow-forward)"
                  />
                )}

                <g
                  role="button"
                  tabIndex={0}
                  aria-pressed={Boolean(isSelected)}
                  aria-label={`${node.stage}. ${node.label}`}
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
                    x={x}
                    y={NODE_Y}
                    width={NODE_WIDTH}
                    height={NODE_HEIGHT}
                    rx={3}
                    fill={bgColor}
                    stroke={strokeColor}
                    strokeWidth={strokeWidth}
                  />

                  <rect
                    x={x}
                    y={NODE_Y}
                    width={NODE_WIDTH}
                    height={3}
                    rx={1}
                    fill={tone.barColor}
                  />

                  <circle cx={x + 14} cy={NODE_Y + 20} r={4} fill={tone.dotColor} />
                  <text
                    x={x + 24}
                    y={NODE_Y + 23.5}
                    fontSize="10"
                    fontWeight="600"
                    fill="#526071"
                  >
                    {`0${node.stage}`}
                  </text>

                  <rect
                    x={x + NODE_WIDTH - 38}
                    y={NODE_Y + 11}
                    width={30}
                    height={17}
                    rx={2}
                    fill={tone.bgSoft}
                    stroke={tone.borderColor}
                    strokeWidth="1"
                  />
                  <text
                    x={x + NODE_WIDTH - 23}
                    y={NODE_Y + 23}
                    textAnchor="middle"
                    fontSize="10"
                    fontWeight="700"
                    fill={tone.textColor}
                  >
                    {Math.round(node.healthScore)}
                  </text>

                  <text
                    x={x + 10}
                    y={NODE_Y + 46}
                    fontSize="11.5"
                    fontWeight="600"
                    fill="#0F172A"
                  >
                    {truncateSvgText(node.label, 17)}
                  </text>

                  <text
                    x={x + 10}
                    y={NODE_Y + 73}
                    fontSize="16"
                    fontWeight="700"
                    fill="#0F172A"
                  >
                    {truncateSvgText(node.metricValue || "0", 12)}
                  </text>

                  <text
                    x={x + 10}
                    y={NODE_Y + 95}
                    fontSize="10"
                    fontWeight="500"
                    fill="#526071"
                  >
                    {truncateSvgText(node.subMetric || node.metricLabel, 19)}
                  </text>
                </g>
              </g>
            );
          })}
        </svg>
      </div>

      {selectedNode && (
        <div className="px-4 py-3 border-t border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex flex-col gap-2.5 sm:flex-row sm:items-center sm:justify-between">
          <div className="flex flex-wrap items-center gap-2.5">
            <span className="text-[11px] font-mono font-semibold text-[var(--studio-muted)]">
              {`${t("analytics.pipeline.stagePrefix")} ${selectedNode.stage}`}
            </span>
            <span className="text-xs font-semibold text-[var(--studio-ink)]">
              {selectedNode.label}
            </span>
            <span
              className={`inline-flex items-center gap-1 px-2 py-0.5 rounded-[2px] border text-[11px] font-medium ${selectedTone.badgeClass}`}
            >
              {renderStatusIcon(selectedNode.status)}
              {t(selectedTone.labelKey)}
            </span>
          </div>

          <div className="flex flex-wrap items-center gap-4 text-xs">
            <div className="flex items-center gap-1.5">
              <span className="text-[var(--studio-muted)]">
                {selectedNode.metricLabel}:
              </span>
              <span className="font-semibold text-[var(--studio-ink)] tabular-nums">
                {selectedNode.metricValue}
              </span>
            </div>

            <div className="flex items-center gap-1.5">
              <span className="text-[var(--studio-muted)]">
                {t("analytics.pipeline.detail")}:
              </span>
              <span className="text-[var(--studio-secondary)]">
                {selectedNode.subMetric}
              </span>
            </div>

            <div className="flex items-center gap-1.5">
              <span className="text-[var(--studio-muted)]">
                {t("analytics.pipeline.healthScore")}:
              </span>
              <span className="font-mono font-semibold text-[var(--studio-ink)] tabular-nums">
                {`${Math.round(selectedNode.healthScore)}/100`}
              </span>
            </div>

            <div className="flex items-center gap-1.5">
              <span className="text-[var(--studio-muted)]">
                {t("analytics.pipeline.errors")}:
              </span>
              <span
                className={
                  selectedNode.errorCount > 0
                    ? "font-mono font-semibold text-[var(--studio-danger-ink)] tabular-nums"
                    : "font-mono text-[var(--studio-secondary)] tabular-nums"
                }
              >
                {selectedNode.errorCount}
              </span>
            </div>
          </div>
        </div>
      )}
    </section>
  );
};
