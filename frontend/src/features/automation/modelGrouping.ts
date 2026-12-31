import type { LocalAgentModelItem } from "../settings/api";

export interface ModelEffortVariant {
  id: string;
  effortKey: string;
  effortLabel: string;
  description?: string;
}

export interface GroupedLocalModel {
  key: string;
  baseLabel: string;
  badge?: string;
  variants: ModelEffortVariant[];
}

const EFFORT_RANK: Record<string, number> = {
  low: 1,
  medium: 2,
  high: 3,
  xhigh: 4,
  extra: 5,
  max: 6,
};

function parseTrailingEffort(label: string): {
  baseLabel: string;
  effortKey: string;
  effortLabel: string;
} {
  const trimmed = label.trim();
  const match = /\s*\((Low|Medium|High|XHigh|Extra|Max)\)\s*$/i.exec(trimmed);
  if (!match) {
    return { baseLabel: trimmed, effortKey: "", effortLabel: "" };
  }
  const rawEffort = match[1];
  const lower = rawEffort.toLowerCase();
  const effortKey = lower === "extra" ? "xhigh" : lower;
  const baseLabel = trimmed.slice(0, match.index).trim();
  return {
    baseLabel: baseLabel || trimmed,
    effortKey,
    effortLabel: rawEffort,
  };
}

export function groupLocalAgentModels(
  items: ReadonlyArray<LocalAgentModelItem>,
): GroupedLocalModel[] {
  const groups: GroupedLocalModel[] = [];
  const byKey = new Map<string, GroupedLocalModel>();

  for (const item of items) {
    const label = (item.label || item.id).trim();
    const parsed = parseTrailingEffort(label);
    const groupKey = parsed.baseLabel.toLowerCase();
    let group = byKey.get(groupKey);
    if (!group) {
      group = {
        key: groupKey,
        baseLabel: parsed.baseLabel,
        badge: item.badge,
        variants: [],
      };
      byKey.set(groupKey, group);
      groups.push(group);
    }
    group.variants.push({
      id: item.id,
      effortKey: parsed.effortKey,
      effortLabel: parsed.effortLabel,
      description: item.description || item.id,
    });
  }

  for (const group of groups) {
    group.variants.sort((a, b) => {
      const ra = EFFORT_RANK[a.effortLabel.toLowerCase()] ?? 99;
      const rb = EFFORT_RANK[b.effortLabel.toLowerCase()] ?? 99;
      return ra - rb;
    });
  }

  return groups;
}

export function formatEffortDisplay(effort: string, lang: "en" | "km"): string {
  switch (effort.trim().toLowerCase()) {
    case "low":
      return lang === "km" ? "ទាប (Low)" : "Low";
    case "medium":
      return lang === "km" ? "មធ្យម (Medium)" : "Medium";
    case "high":
      return lang === "km" ? "ខ្ពស់ (High)" : "High";
    case "xhigh":
    case "extra":
      return lang === "km" ? "ខ្ពស់ខ្លាំង (XHigh)" : "XHigh";
    case "max":
      return lang === "km" ? "អតិបរមា (Max)" : "Max";
    default:
      return lang === "km" ? "លំនាំដើម (Auto)" : "Auto";
  }
}

export function formatModelAndEffortLabel(
  modelId: string,
  effort: string,
  models: ReadonlyArray<LocalAgentModelItem>,
  defaultLabel: string,
): string {
  const trimmedModel = modelId.trim();
  if (!trimmedModel) {
    return defaultLabel;
  }
  const matched = models.find((m) => m.id === trimmedModel);
  if (matched) {
    const parsed = parseTrailingEffort(matched.label || matched.id);
    if (parsed.effortLabel) {
      return `${parsed.baseLabel} · ${parsed.effortLabel}`;
    }
    if (effort.trim()) {
      return `${matched.label || matched.id} · ${effort.trim().toUpperCase()}`;
    }
    return matched.label || matched.id;
  }
  if (effort.trim()) {
    return `${trimmedModel} · ${effort.trim().toUpperCase()}`;
  }
  return trimmedModel;
}
