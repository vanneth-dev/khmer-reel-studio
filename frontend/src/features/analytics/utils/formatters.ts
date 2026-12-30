import type { HealthStatus, InsightSeverity } from "../types/analytics";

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

export function formatShortDate(dateStr: string): string {
  if (!dateStr) {
    return "";
  }
  const parsed = new Date(dateStr.includes("T") ? dateStr : `${dateStr}T00:00:00`);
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

export function getHealthStatusFromScore(score: number): HealthStatus {
  if (score >= 80) {
    return "healthy";
  }
  if (score >= 55) {
    return "warning";
  }
  if (score > 0) {
    return "critical";
  }
  return "idle";
}

export interface StatusTone {
  badgeClass: string;
  dotColor: string;
  barColor: string;
  textColor: string;
  bgSoft: string;
  borderColor: string;
  labelKey: string;
}

export function getStatusTone(status: HealthStatus): StatusTone {
  if (status === "healthy") {
    return {
      badgeClass:
        "bg-[var(--studio-success-bg)] text-[var(--studio-success-ink)] border-[var(--studio-success-border)]",
      dotColor: "#047857",
      barColor: "#059669",
      textColor: "#047857",
      bgSoft: "#ECFDF5",
      borderColor: "#A7F3D0",
      labelKey: "analytics.status.healthy",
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
      labelKey: "analytics.status.warning",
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
      labelKey: "analytics.status.critical",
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
    labelKey: "analytics.status.idle",
  };
}

export interface SeverityTone {
  badgeClass: string;
  accentBorderClass: string;
  labelKey: string;
}

export function getSeverityTone(severity: InsightSeverity): SeverityTone {
  if (severity === "high") {
    return {
      badgeClass:
        "bg-[var(--studio-danger-bg)] text-[var(--studio-danger-ink)] border-[var(--studio-danger-border)]",
      accentBorderClass: "border-l-[3px] border-l-[#BE123C]",
      labelKey: "analytics.severity.high",
    };
  }
  if (severity === "medium") {
    return {
      badgeClass:
        "bg-[var(--studio-warning-bg)] text-[var(--studio-warning-ink)] border-[var(--studio-warning-border)]",
      accentBorderClass: "border-l-[3px] border-l-[#B45309]",
      labelKey: "analytics.severity.medium",
    };
  }
  return {
    badgeClass:
      "bg-[var(--studio-accent-soft)] text-[var(--studio-accent-hover)] border-[#BFDBFE]",
    accentBorderClass: "border-l-[3px] border-l-[#2563EB]",
    labelKey: "analytics.severity.low",
  };
}

export interface RecommendationTone {
  badgeClass: string;
  labelKey: string;
}

export function getRecommendationTone(recommendation: string): RecommendationTone {
  if (recommendation === "fix_errors") {
    return {
      badgeClass:
        "bg-[var(--studio-danger-bg)] text-[var(--studio-danger-ink)] border-[var(--studio-danger-border)]",
      labelKey: "analytics.rec.fixErrors",
    };
  }
  if (recommendation === "improve_high_usage") {
    return {
      badgeClass:
        "bg-[var(--studio-indigo-soft)] text-[var(--studio-indigo-ink)] border-[var(--studio-indigo-border)]",
      labelKey: "analytics.rec.improveHighUsage",
    };
  }
  if (recommendation === "unused_delete_candidate") {
    return {
      badgeClass:
        "bg-[var(--studio-warning-bg)] text-[var(--studio-warning-ink)] border-[var(--studio-warning-border)]",
      labelKey: "analytics.rec.unusedCandidate",
    };
  }
  if (recommendation === "low_usage") {
    return {
      badgeClass:
        "bg-[var(--studio-surface-subtle)] text-[var(--studio-secondary)] border-[var(--studio-border-strong)]",
      labelKey: "analytics.rec.lowUsage",
    };
  }
  return {
    badgeClass:
      "bg-[var(--studio-success-bg)] text-[var(--studio-success-ink)] border-[var(--studio-success-border)]",
    labelKey: "analytics.rec.keepHealthy",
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
