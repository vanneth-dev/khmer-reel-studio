import type {
  LogsHealthStatus,
  LogsInsightArea,
  LogsInsightSeverity,
} from "../types/logs";

export function formatCompactNumber(value: number): string {
  if (!Number.isFinite(value)) {
    return "0";
  }
  const abs = Math.abs(value);
  if (abs >= 1_000_000) {
    return `${(value / 1_000_000).toFixed(1)}M`;
  }
  if (abs >= 1_000) {
    return `${(value / 1_000).toFixed(1)}K`;
  }
  return Math.round(value).toLocaleString();
}

export function formatPercent(value: number, digits = 1): string {
  if (!Number.isFinite(value)) {
    return "0.0%";
  }
  return `${value.toFixed(digits)}%`;
}

export function formatLatencyMs(ms: number): string {
  if (!Number.isFinite(ms) || ms <= 0) {
    return "0 ms";
  }
  if (ms >= 1000) {
    return `${(ms / 1000).toFixed(2)} s`;
  }
  return `${Math.round(ms)} ms`;
}

export interface SpeedRating {
  labelKey: string;
  badgeClass: string;
}

export function getSpeedRating(ms: number): SpeedRating {
  if (!Number.isFinite(ms) || ms <= 0) {
    return {
      labelKey: "logs.speed.none",
      badgeClass:
        "bg-[var(--studio-surface-subtle)] text-[var(--studio-muted)] border-[var(--studio-border)]",
    };
  }
  if (ms < 300) {
    return {
      labelKey: "logs.speed.fast",
      badgeClass:
        "bg-[var(--studio-success-bg)] text-[var(--studio-success-ink)] border-[var(--studio-success-border)]",
    };
  }
  if (ms <= 1000) {
    return {
      labelKey: "logs.speed.normal",
      badgeClass:
        "bg-[var(--studio-warning-bg)] text-[var(--studio-warning-ink)] border-[var(--studio-warning-border)]",
    };
  }
  return {
    labelKey: "logs.speed.slow",
    badgeClass:
      "bg-[var(--studio-danger-bg)] text-[var(--studio-danger-ink)] border-[var(--studio-danger-border)]",
  };
}

export function formatShortDate(dateStr: string): string {
  if (!dateStr) {
    return "";
  }
  const iso = dateStr.includes("T") ? dateStr : `${dateStr}T00:00:00`;
  const parsed = new Date(iso);
  if (Number.isNaN(parsed.getTime())) {
    return dateStr;
  }
  return parsed.toLocaleDateString("en-US", {
    month: "short",
    day: "numeric",
  });
}

export function formatDateTime(iso: string): string {
  if (!iso) {
    return "-";
  }
  const parsed = new Date(iso);
  if (Number.isNaN(parsed.getTime())) {
    return iso;
  }
  return parsed.toLocaleString("en-US", {
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
}

export function getHealthStatusFromScore(score: number): LogsHealthStatus {
  if (score >= 85) {
    return "healthy";
  }
  if (score >= 60) {
    return "warning";
  }
  if (score > 0) {
    return "critical";
  }
  return "idle";
}

export interface LogsStatusTone {
  badgeClass: string;
  dotColor: string;
  barColor: string;
  textColor: string;
  bgSoft: string;
  borderColor: string;
  labelKey: string;
}

export function getStatusTone(status: LogsHealthStatus): LogsStatusTone {
  if (status === "healthy") {
    return {
      badgeClass:
        "bg-[var(--studio-success-bg)] text-[var(--studio-success-ink)] border-[var(--studio-success-border)]",
      dotColor: "#047857",
      barColor: "#059669",
      textColor: "#047857",
      bgSoft: "#ECFDF5",
      borderColor: "#A7F3D0",
      labelKey: "logs.status.healthy",
    };
  }
  if (status === "warning") {
    return {
      badgeClass:
        "bg-[var(--studio-warning-bg)] text-[var(--studio-warning-ink)] border-[var(--studio-warning-border)]",
      dotColor: "#B45309",
      barColor: "#D97706",
      textColor: "#B45309",
      bgSoft: "#FFFBEB",
      borderColor: "#FDE68A",
      labelKey: "logs.status.warning",
    };
  }
  if (status === "critical") {
    return {
      badgeClass:
        "bg-[var(--studio-danger-bg)] text-[var(--studio-danger-ink)] border-[var(--studio-danger-border)]",
      dotColor: "#BE123C",
      barColor: "#E11D48",
      textColor: "#BE123C",
      bgSoft: "#FFF1F2",
      borderColor: "#FECDD3",
      labelKey: "logs.status.critical",
    };
  }
  return {
    badgeClass:
      "bg-[var(--studio-surface-subtle)] text-[var(--studio-secondary)] border-[var(--studio-border)]",
    dotColor: "#64748B",
    barColor: "#94A3B8",
    textColor: "#475569",
    bgSoft: "#F6F7FC",
    borderColor: "#D8DDEF",
    labelKey: "logs.status.idle",
  };
}

export interface LogsSeverityTone {
  badgeClass: string;
  accentBorderClass: string;
  labelKey: string;
}

export function getSeverityTone(severity: LogsInsightSeverity): LogsSeverityTone {
  if (severity === "high") {
    return {
      badgeClass:
        "bg-[var(--studio-danger-bg)] text-[var(--studio-danger-ink)] border-[var(--studio-danger-border)]",
      accentBorderClass: "border-l-[3px] border-l-[#BE123C]",
      labelKey: "logs.severity.high",
    };
  }
  if (severity === "medium") {
    return {
      badgeClass:
        "bg-[var(--studio-warning-bg)] text-[var(--studio-warning-ink)] border-[var(--studio-warning-border)]",
      accentBorderClass: "border-l-[3px] border-l-[#B45309]",
      labelKey: "logs.severity.medium",
    };
  }
  return {
    badgeClass:
      "bg-[var(--studio-accent-soft)] text-[var(--studio-accent-hover)] border-[#BFDBFE]",
    accentBorderClass: "border-l-[3px] border-l-[#2563EB]",
    labelKey: "logs.severity.low",
  };
}

export function getAreaLabelKey(area: LogsInsightArea): string {
  if (area === "reliability") {
    return "logs.area.reliability";
  }
  if (area === "performance") {
    return "logs.area.performance";
  }
  if (area === "adoption") {
    return "logs.area.adoption";
  }
  return "logs.area.publish";
}

export interface RecommendationMeta {
  badgeClass: string;
  labelKey: string;
  kind: "error" | "improve" | "keep" | "low" | "unused";
}

export function getRecommendationMeta(recommendation: string): RecommendationMeta {
  if (recommendation === "fix_errors") {
    return {
      badgeClass:
        "bg-[var(--studio-danger-bg)] text-[var(--studio-danger-ink)] border-[var(--studio-danger-border)]",
      labelKey: "logs.rec.fixErrors",
      kind: "error",
    };
  }
  if (recommendation === "improve_high_usage") {
    return {
      badgeClass:
        "bg-[var(--studio-indigo-soft)] text-[var(--studio-indigo-ink)] border-[var(--studio-indigo-border)]",
      labelKey: "logs.rec.improveHighUsage",
      kind: "improve",
    };
  }
  if (recommendation === "keep") {
    return {
      badgeClass:
        "bg-[var(--studio-success-bg)] text-[var(--studio-success-ink)] border-[var(--studio-success-border)]",
      labelKey: "logs.rec.keep",
      kind: "keep",
    };
  }
  if (recommendation === "low_usage") {
    return {
      badgeClass:
        "bg-[var(--studio-warning-bg)] text-[var(--studio-warning-ink)] border-[var(--studio-warning-border)]",
      labelKey: "logs.rec.lowUsage",
      kind: "low",
    };
  }
  if (recommendation === "unused_delete_candidate") {
    return {
      badgeClass:
        "bg-[var(--studio-surface-subtle)] text-[var(--studio-secondary)] border-[var(--studio-border-strong)]",
      labelKey: "logs.rec.unusedCandidate",
      kind: "unused",
    };
  }
  return {
    badgeClass:
      "bg-[var(--studio-surface-subtle)] text-[var(--studio-secondary)] border-[var(--studio-border-strong)]",
    labelKey: "logs.rec.keep",
    kind: "keep",
  };
}

export async function copyTextToClipboard(text: string): Promise<boolean> {
  if (!text) {
    return false;
  }
  try {
    if (navigator.clipboard && navigator.clipboard.writeText) {
      await navigator.clipboard.writeText(text);
      return true;
    }
  } catch {
    return fallbackCopyText(text);
  }
  return fallbackCopyText(text);
}

function fallbackCopyText(text: string): boolean {
  try {
    const area = document.createElement("textarea");
    area.value = text;
    area.setAttribute("readonly", "true");
    area.style.position = "fixed";
    area.style.opacity = "0";
    document.body.appendChild(area);
    area.select();
    const ok = document.execCommand("copy");
    document.body.removeChild(area);
    return ok;
  } catch {
    return false;
  }
}

export function downloadTextFile(
  filename: string,
  content: string,
  mimeType: string,
): void {
  const blob = new Blob([content], { type: mimeType });
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = filename;
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
  URL.revokeObjectURL(url);
}

export function buildFullApiUrl(path: string): string {
  if (!path) {
    return "";
  }
  if (path.startsWith("http://") || path.startsWith("https://")) {
    return path;
  }
  if (typeof window !== "undefined" && window.location && window.location.origin) {
    const normalized = path.startsWith("/") ? path : `/${path}`;
    return `${window.location.origin}${normalized}`;
  }
  return path;
}
