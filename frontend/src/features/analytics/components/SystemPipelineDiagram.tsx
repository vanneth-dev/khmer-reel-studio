import React, { useEffect, useMemo, useState } from "react";
import {
  AlertTriangle,
  ArrowRight,
  CheckCircle2,
  CircleDashed,
  RefreshCw,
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

type CanonicalStageId =
  | "research"
  | "skills"
  | "studio"
  | "projects"
  | "publish"
  | "analytics";

function normalizeStageId(id: string): CanonicalStageId {
  if (id === "research") {
    return "research";
  }
  if (id === "skills") {
    return "skills";
  }
  if (id === "studio" || id === "production") {
    return "studio";
  }
  if (id === "projects") {
    return "projects";
  }
  if (id === "publish") {
    return "publish";
  }
  return "analytics";
}

function getStageTitleKey(id: CanonicalStageId): string {
  if (id === "research") {
    return "analytics.pipeline.stageResearch";
  }
  if (id === "skills") {
    return "analytics.pipeline.stageSkills";
  }
  if (id === "studio") {
    return "analytics.pipeline.stageProduction";
  }
  if (id === "projects") {
    return "analytics.pipeline.stageProjects";
  }
  if (id === "publish") {
    return "analytics.pipeline.stagePublish";
  }
  return "analytics.pipeline.stageAnalytics";
}

function getStageUnitKey(id: CanonicalStageId): string {
  if (id === "research") {
    return "analytics.pipeline.unitResearch";
  }
  if (id === "skills") {
    return "analytics.pipeline.unitSkills";
  }
  if (id === "studio") {
    return "analytics.pipeline.unitStudio";
  }
  if (id === "projects") {
    return "analytics.pipeline.unitProjects";
  }
  if (id === "publish") {
    return "analytics.pipeline.unitPublish";
  }
  return "analytics.pipeline.unitAnalytics";
}

function getStageWhatItDoesKey(id: CanonicalStageId): string {
  if (id === "research") {
    return "analytics.pipeline.descResearch";
  }
  if (id === "skills") {
    return "analytics.pipeline.descSkills";
  }
  if (id === "studio") {
    return "analytics.pipeline.descStudio";
  }
  if (id === "projects") {
    return "analytics.pipeline.descProjects";
  }
  if (id === "publish") {
    return "analytics.pipeline.descPublish";
  }
  return "analytics.pipeline.descAnalytics";
}

function getStageNextTipKey(
  id: CanonicalStageId,
  status: HealthStatus,
): string {
  if (status === "healthy") {
    return "analytics.pipeline.tipAllGood";
  }
  if (id === "research") {
    return "analytics.pipeline.tipResearch";
  }
  if (id === "skills") {
    return "analytics.pipeline.tipSkills";
  }
  if (id === "studio") {
    return "analytics.pipeline.tipStudio";
  }
  if (id === "projects") {
    return "analytics.pipeline.tipProjects";
  }
  if (id === "publish") {
    return "analytics.pipeline.tipPublish";
  }
  return "analytics.pipeline.tipAnalytics";
}

function getDefaultNodes(t: (key: string) => string): PipelineNodeStat[] {
  return [
    {
      id: "research",
      label: t("analytics.pipeline.stageResearch"),
      stage: 1,
      status: "idle",
      metricLabel: t("analytics.pipeline.unitResearch"),
      metricValue: "0",
      subMetric: t("analytics.pipeline.noActivityYet"),
      errorCount: 0,
      healthScore: 0,
    },
    {
      id: "skills",
      label: t("analytics.pipeline.stageSkills"),
      stage: 2,
      status: "idle",
      metricLabel: t("analytics.pipeline.unitSkills"),
      metricValue: "0/0",
      subMetric: t("analytics.pipeline.noActivityYet"),
      errorCount: 0,
      healthScore: 0,
    },
    {
      id: "studio",
      label: t("analytics.pipeline.stageProduction"),
      stage: 3,
      status: "idle",
      metricLabel: t("analytics.pipeline.unitStudio"),
      metricValue: "0",
      subMetric: t("analytics.pipeline.noActivityYet"),
      errorCount: 0,
      healthScore: 0,
    },
    {
      id: "projects",
      label: t("analytics.pipeline.stageProjects"),
      stage: 4,
      status: "idle",
      metricLabel: t("analytics.pipeline.unitProjects"),
      metricValue: "0/0",
      subMetric: t("analytics.pipeline.noActivityYet"),
      errorCount: 0,
      healthScore: 0,
    },
    {
      id: "publish",
      label: t("analytics.pipeline.stagePublish"),
      stage: 5,
      status: "idle",
      metricLabel: t("analytics.pipeline.unitPublish"),
      metricValue: "0%",
      subMetric: t("analytics.pipeline.noActivityYet"),
      errorCount: 0,
      healthScore: 0,
    },
    {
      id: "analytics",
      label: t("analytics.pipeline.stageAnalytics"),
      stage: 6,
      status: "idle",
      metricLabel: t("analytics.pipeline.unitAnalytics"),
      metricValue: "0",
      subMetric: t("analytics.pipeline.noActivityYet"),
      errorCount: 0,
      healthScore: 0,
    },
  ];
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

  const [selectedId, setSelectedId] = useState<string>(
    stageNodes[0]?.id ?? "research",
  );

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

  const selectedCanonical = selectedNode
    ? normalizeStageId(selectedNode.id)
    : "research";
  const selectedTone = selectedNode
    ? getStatusTone(selectedNode.status)
    : getStatusTone("idle");

  const autoImproveText = t("analytics.pipeline.autoImproveLine").replace(
    "{{hooks}}",
    hooksTracked.toLocaleString(),
  );

  return (
    <section className="studio-card overflow-hidden">
      <div className="px-4 py-3 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h2 className="text-xs font-semibold uppercase tracking-wider text-[var(--studio-ink)] khmer-safe">
            {t("analytics.pipeline.title")}
          </h2>
          <p className="text-xs text-[var(--studio-muted)] mt-0.5 khmer-safe">
            {t("analytics.pipeline.subtitle")}
          </p>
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

      <div className="p-4 bg-white space-y-3">
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-[1fr_auto_1fr_auto_1fr_auto_1fr_auto_1fr_auto_1fr] gap-2.5 items-stretch">
          {stageNodes.map((node, idx) => {
            const canonical = normalizeStageId(node.id);
            const tone = getStatusTone(node.status);
            const isSelected = selectedNode?.id === node.id;
            const titleText = t(getStageTitleKey(canonical));
            const unitText = t(getStageUnitKey(canonical));

            return (
              <React.Fragment key={node.id}>
                <button
                  type="button"
                  aria-pressed={isSelected}
                  onClick={() => setSelectedId(node.id)}
                  className={
                    isSelected
                      ? "text-left rounded-[3px] border-2 border-[var(--studio-primary)] bg-[var(--studio-surface-subtle)] p-3.5 flex flex-col justify-between gap-2.5 transition-colors min-w-0"
                      : "text-left rounded-[3px] border border-[var(--studio-border)] bg-white hover:bg-[var(--studio-surface-subtle)] p-3.5 flex flex-col justify-between gap-2.5 transition-colors min-w-0"
                  }
                >
                  <div className="space-y-2">
                    <div className="flex items-center justify-between gap-2 flex-wrap">
                      <span className="text-[11px] font-semibold text-[var(--studio-muted)] whitespace-nowrap">
                        {`${t("analytics.pipeline.stagePrefix")} ${node.stage}`}
                      </span>
                      <span
                        className={`inline-flex items-center gap-1 px-1.5 py-0.5 rounded-[2px] border text-[10px] font-medium whitespace-nowrap ${tone.badgeClass}`}
                      >
                        {renderStatusIcon(node.status)}
                        {t(tone.labelKey)}
                      </span>
                    </div>

                    <h3 className="text-sm font-semibold text-[var(--studio-ink)] leading-snug whitespace-normal break-words khmer-safe">
                      {titleText}
                    </h3>
                  </div>

                  <div className="space-y-1">
                    <div className="flex items-baseline gap-1.5 flex-wrap">
                      <span className="text-xl font-bold tracking-tight text-[var(--studio-ink)] tabular-nums">
                        {node.metricValue}
                      </span>
                      <span className="text-xs font-medium text-[var(--studio-secondary)] whitespace-normal break-words khmer-safe">
                        {unitText}
                      </span>
                    </div>
                    <p className="text-[11px] text-[var(--studio-muted)] leading-relaxed whitespace-normal break-words khmer-safe">
                      {node.subMetric || t("analytics.pipeline.noActivityYet")}
                    </p>
                  </div>
                </button>

                {idx < stageNodes.length - 1 && (
                  <div
                    aria-hidden="true"
                    className="hidden xl:flex items-center justify-center px-0.5 text-[var(--studio-muted)]"
                  >
                    <svg
                      width="18"
                      height="18"
                      viewBox="0 0 18 18"
                      fill="none"
                      className="shrink-0"
                    >
                      <path
                        d="M2 9H15M15 9L10.5 4.5M15 9L10.5 13.5"
                        stroke="#94A3B8"
                        strokeWidth="1.6"
                        strokeLinecap="round"
                        strokeLinejoin="round"
                      />
                    </svg>
                  </div>
                )}
              </React.Fragment>
            );
          })}
        </div>

        <div className="rounded-[3px] border border-[var(--studio-indigo-border)] bg-[var(--studio-indigo-soft)] px-3.5 py-2.5 flex flex-wrap items-center justify-between gap-2">
          <div className="flex items-center gap-2 min-w-0">
            <RefreshCw className="h-3.5 w-3.5 text-[var(--studio-indigo-ink)] shrink-0" />
            <p className="text-xs font-medium text-[var(--studio-indigo-ink)] whitespace-normal break-words khmer-safe">
              {autoImproveText}
            </p>
          </div>
          {memoryRulesEnabled > 0 && (
            <span className="px-2 py-0.5 rounded-[2px] bg-white border border-[var(--studio-indigo-border)] text-[11px] font-medium text-[var(--studio-indigo-ink)] tabular-nums shrink-0">
              {`${memoryRulesEnabled} ${t("analytics.pipeline.rulesUnit")}`}
            </span>
          )}
        </div>
      </div>

      {selectedNode && (
        <div className="px-4 py-3.5 border-t border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] space-y-2.5">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex flex-wrap items-center gap-2">
              <span className="text-xs font-semibold text-[var(--studio-ink)] khmer-safe">
                {`${t("analytics.pipeline.stagePrefix")} ${selectedNode.stage} · ${t(getStageTitleKey(selectedCanonical))}`}
              </span>
              <span
                className={`inline-flex items-center gap-1 px-2 py-0.5 rounded-[2px] border text-[11px] font-medium ${selectedTone.badgeClass}`}
              >
                {renderStatusIcon(selectedNode.status)}
                {t(selectedTone.labelKey)}
              </span>
            </div>

            <div className="flex flex-wrap items-center gap-4 text-xs">
              <span>
                <span className="text-[var(--studio-muted)] mr-1">
                  {t("analytics.pipeline.healthScore")}:
                </span>
                <span className="font-mono font-semibold text-[var(--studio-ink)] tabular-nums">
                  {`${Math.round(selectedNode.healthScore)}/100`}
                </span>
              </span>
              <span>
                <span className="text-[var(--studio-muted)] mr-1">
                  {t("analytics.pipeline.errors")}:
                </span>
                <span
                  className={
                    selectedNode.errorCount > 0
                      ? "font-mono font-semibold text-[var(--studio-danger-ink)] tabular-nums"
                      : "font-mono font-semibold text-[var(--studio-ink)] tabular-nums"
                  }
                >
                  {selectedNode.errorCount.toLocaleString()}
                </span>
              </span>
            </div>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-3 text-xs">
            <div className="rounded-[3px] border border-[var(--studio-border)] bg-white p-3 space-y-1">
              <p className="text-[11px] font-semibold uppercase tracking-wider text-[var(--studio-muted)]">
                {t("analytics.pipeline.whatItDoesLabel")}
              </p>
              <p className="text-[var(--studio-ink)] leading-relaxed khmer-safe">
                {t(getStageWhatItDoesKey(selectedCanonical))}
              </p>
            </div>

            <div className="rounded-[3px] border border-[var(--studio-border)] bg-white p-3 space-y-1">
              <p className="text-[11px] font-semibold uppercase tracking-wider text-[var(--studio-muted)] flex items-center gap-1">
                <ArrowRight className="h-3 w-3 text-[var(--studio-primary)]" />
                {t("analytics.pipeline.whatToDoLabel")}
              </p>
              <p className="text-[var(--studio-ink)] leading-relaxed khmer-safe">
                {t(getStageNextTipKey(selectedCanonical, selectedNode.status))}
              </p>
            </div>
          </div>
        </div>
      )}
    </section>
  );
};
