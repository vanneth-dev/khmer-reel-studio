import React, { useMemo, useState } from "react";
import {
  Area,
  AreaChart,
  Bar,
  BarChart,
  CartesianGrid,
  Cell,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
import { Activity, BarChart3, Layers } from "lucide-react";
import { useI18n } from "../../../shared/i18n/I18nContext";
import type {
  BreakdownSlice,
  DailyActivityPoint,
  ExtendedFeatureUsageStat,
} from "../types/logs";
import {
  formatCompactNumber,
  formatShortDate,
} from "../utils/formatters";

interface TooltipEntry {
  name?: string;
  value?: number | string;
  color?: string;
}

interface CustomTooltipProps {
  active?: boolean;
  label?: string | number;
  payload?: ReadonlyArray<TooltipEntry>;
}

const LogsChartTooltip: React.FC<CustomTooltipProps> = ({
  active,
  label,
  payload,
}) => {
  if (!active || !payload || payload.length === 0) {
    return null;
  }

  return (
    <div className="rounded-[3px] border border-[var(--studio-border-strong)] bg-white px-3 py-2 text-xs shadow-sm">
      {label !== undefined && (
        <p className="font-semibold text-[var(--studio-ink)] mb-1">
          {String(label)}
        </p>
      )}
      <div className="space-y-1">
        {payload.map((entry, idx) => {
          const numericVal =
            typeof entry.value === "number"
              ? entry.value
              : Number(entry.value ?? 0);
          const displayVal = Number.isFinite(numericVal)
            ? numericVal.toLocaleString()
            : String(entry.value ?? "");
          return (
            <div
              key={`${entry.name ?? "item"}-${idx}`}
              className="flex items-center justify-between gap-4"
            >
              <span className="inline-flex items-center gap-1.5 text-[var(--studio-secondary)]">
                <span
                  className="h-2 w-2 rounded-full shrink-0"
                  style={{ backgroundColor: entry.color ?? "#4F46E5" }}
                />
                {entry.name ?? ""}
              </span>
              <span className="font-mono font-semibold text-[var(--studio-ink)] tabular-nums">
                {displayVal}
              </span>
            </div>
          );
        })}
      </div>
    </div>
  );
};

interface LogsChartsGridProps {
  dailyActivity: DailyActivityPoint[];
  features: ExtendedFeatureUsageStat[];
  actorBreakdown: BreakdownSlice[];
  statusBreakdown: BreakdownSlice[];
}

function getBreakdownColor(mode: "actor" | "status", key: string): string {
  const normalized = key.toLowerCase();
  if (mode === "actor") {
    if (normalized.includes("user")) {
      return "#4F46E5";
    }
    if (normalized.includes("agent")) {
      return "#0891B2";
    }
    return "#64748B";
  }
  if (normalized.startsWith("2")) {
    return "#059669";
  }
  if (normalized.startsWith("3")) {
    return "#2563EB";
  }
  if (normalized.startsWith("4")) {
    return "#D97706";
  }
  if (normalized.startsWith("5")) {
    return "#E11D48";
  }
  return "#64748B";
}

function shortenLabel(value: string, maxLen: number): string {
  if (value.length <= maxLen) {
    return value;
  }
  return `${value.slice(0, maxLen - 1)}…`;
}

export const LogsChartsGrid: React.FC<LogsChartsGridProps> = ({
  dailyActivity,
  features,
  actorBreakdown,
  statusBreakdown,
}) => {
  const { t } = useI18n();
  const [breakdownMode, setBreakdownMode] = useState<"actor" | "status">("actor");

  const formattedDaily = useMemo(() => {
    return dailyActivity.map((point) => ({
      ...point,
      shortDate: formatShortDate(point.date),
    }));
  }, [dailyActivity]);

  const activeBreakdown = useMemo(() => {
    const source = breakdownMode === "actor" ? actorBreakdown : statusBreakdown;
    return source.map((slice) => ({
      ...slice,
      shortLabel: shortenLabel(slice.label || slice.key, 16),
      barColor: getBreakdownColor(breakdownMode, slice.key),
    }));
  }, [breakdownMode, actorBreakdown, statusBreakdown]);

  const featureChartData = useMemo(() => {
    return [...features]
      .sort((a, b) => b.totalEvents - a.totalEvents)
      .slice(0, 10)
      .map((item) => {
        const okEvents = Math.max(0, item.totalEvents - item.errorCount);
        return {
          feature: item.feature,
          label: shortenLabel(item.label || item.feature, 22),
          okEvents,
          errorCount: item.errorCount,
          totalEvents: item.totalEvents,
        };
      });
  }, [features]);

  return (
    <div className="space-y-4">
      <div className="grid grid-cols-1 lg:grid-cols-12 gap-4">
        <section className="studio-card lg:col-span-7 overflow-hidden min-w-0">
          <div className="px-4 py-3 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex flex-wrap items-center justify-between gap-2">
            <div className="flex items-center gap-2">
              <Activity className="h-4 w-4 text-[var(--studio-primary)] shrink-0" />
              <div>
                <h3 className="text-xs font-semibold uppercase tracking-wider text-[var(--studio-ink)]">
                  {t("logs.charts.dailyTitle")}
                </h3>
                <p className="text-[11px] text-[var(--studio-muted)]">
                  {t("logs.charts.dailyDesc")}
                </p>
              </div>
            </div>
            <div className="flex flex-wrap items-center gap-3 text-[11px] text-[var(--studio-secondary)]">
              <span className="inline-flex items-center gap-1">
                <span className="h-2 w-2 rounded-full bg-[#4F46E5]" />
                {t("logs.charts.userEvents")}
              </span>
              <span className="inline-flex items-center gap-1">
                <span className="h-2 w-2 rounded-full bg-[#0891B2]" />
                {t("logs.charts.agentEvents")}
              </span>
              <span className="inline-flex items-center gap-1">
                <span className="h-2 w-2 rounded-full bg-[#E11D48]" />
                {t("logs.charts.errors")}
              </span>
            </div>
          </div>

          <div className="p-4 min-w-0">
            {formattedDaily.length === 0 ? (
              <div className="h-[240px] flex items-center justify-center text-xs text-[var(--studio-muted)]">
                {t("logs.charts.noActivityData")}
              </div>
            ) : (
              <div className="h-[240px] w-full min-w-0">
                <ResponsiveContainer width="100%" height="100%">
                  <AreaChart
                    data={formattedDaily}
                    margin={{ top: 8, right: 12, left: -12, bottom: 0 }}
                  >
                    <CartesianGrid
                      strokeDasharray="3 3"
                      vertical={false}
                      stroke="#E2E8F0"
                    />
                    <XAxis
                      dataKey="shortDate"
                      tick={{ fontSize: 11, fill: "#526071" }}
                      axisLine={{ stroke: "#D8DDEF" }}
                      tickLine={false}
                    />
                    <YAxis
                      tick={{ fontSize: 11, fill: "#526071" }}
                      axisLine={false}
                      tickLine={false}
                      tickFormatter={(val: number) => formatCompactNumber(val)}
                    />
                    <Tooltip content={<LogsChartTooltip />} />
                    <Area
                      type="monotone"
                      dataKey="userEvents"
                      name={t("logs.charts.userEvents")}
                      stroke="#4F46E5"
                      strokeWidth={2}
                      fill="#4F46E5"
                      fillOpacity={0.14}
                    />
                    <Area
                      type="monotone"
                      dataKey="agentEvents"
                      name={t("logs.charts.agentEvents")}
                      stroke="#0891B2"
                      strokeWidth={2}
                      fill="#0891B2"
                      fillOpacity={0.12}
                    />
                    <Area
                      type="monotone"
                      dataKey="errors"
                      name={t("logs.charts.errors")}
                      stroke="#E11D48"
                      strokeWidth={2}
                      fill="#E11D48"
                      fillOpacity={0.15}
                    />
                  </AreaChart>
                </ResponsiveContainer>
              </div>
            )}
          </div>
        </section>

        <section className="studio-card lg:col-span-5 overflow-hidden min-w-0">
          <div className="px-4 py-3 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex flex-wrap items-center justify-between gap-2">
            <div className="flex items-center gap-2">
              <BarChart3 className="h-4 w-4 text-[var(--studio-primary)] shrink-0" />
              <div>
                <h3 className="text-xs font-semibold uppercase tracking-wider text-[var(--studio-ink)]">
                  {t("logs.charts.breakdownTitle")}
                </h3>
                <p className="text-[11px] text-[var(--studio-muted)]">
                  {t("logs.charts.breakdownDesc")}
                </p>
              </div>
            </div>

            <div className="inline-flex items-center gap-0.5 p-0.5 rounded-[3px] bg-white border border-[var(--studio-border)]">
              <button
                type="button"
                onClick={() => setBreakdownMode("actor")}
                className={
                  breakdownMode === "actor"
                    ? "h-6 px-2 rounded-[2px] text-[11px] font-medium bg-[var(--studio-primary)] text-white"
                    : "h-6 px-2 rounded-[2px] text-[11px] font-medium text-[var(--studio-secondary)] hover:bg-[var(--studio-surface-subtle)]"
                }
              >
                {t("logs.charts.actorMode")}
              </button>
              <button
                type="button"
                onClick={() => setBreakdownMode("status")}
                className={
                  breakdownMode === "status"
                    ? "h-6 px-2 rounded-[2px] text-[11px] font-medium bg-[var(--studio-primary)] text-white"
                    : "h-6 px-2 rounded-[2px] text-[11px] font-medium text-[var(--studio-secondary)] hover:bg-[var(--studio-surface-subtle)]"
                }
              >
                {t("logs.charts.statusMode")}
              </button>
            </div>
          </div>

          <div className="p-4 min-w-0">
            {activeBreakdown.length === 0 ? (
              <div className="h-[240px] flex items-center justify-center text-xs text-[var(--studio-muted)]">
                {t("logs.charts.noBreakdownData")}
              </div>
            ) : (
              <div className="h-[240px] w-full min-w-0">
                <ResponsiveContainer width="100%" height="100%">
                  <BarChart
                    data={activeBreakdown}
                    margin={{ top: 10, right: 12, left: -12, bottom: 0 }}
                  >
                    <CartesianGrid
                      strokeDasharray="3 3"
                      vertical={false}
                      stroke="#E2E8F0"
                    />
                    <XAxis
                      dataKey="shortLabel"
                      tick={{ fontSize: 11, fill: "#526071" }}
                      axisLine={{ stroke: "#D8DDEF" }}
                      tickLine={false}
                    />
                    <YAxis
                      tick={{ fontSize: 11, fill: "#526071" }}
                      axisLine={false}
                      tickLine={false}
                      tickFormatter={(val: number) => formatCompactNumber(val)}
                    />
                    <Tooltip content={<LogsChartTooltip />} />
                    <Bar
                      dataKey="count"
                      name={t("logs.charts.eventsUnit")}
                      radius={[3, 3, 0, 0]}
                      maxBarSize={44}
                    >
                      {activeBreakdown.map((slice) => (
                        <Cell key={slice.key} fill={slice.barColor} />
                      ))}
                    </Bar>
                  </BarChart>
                </ResponsiveContainer>
              </div>
            )}
          </div>
        </section>
      </div>

      <section className="studio-card overflow-hidden min-w-0">
        <div className="px-4 py-3 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex flex-wrap items-center justify-between gap-2">
          <div className="flex items-center gap-2">
            <Layers className="h-4 w-4 text-[var(--studio-primary)] shrink-0" />
            <div>
              <h3 className="text-xs font-semibold uppercase tracking-wider text-[var(--studio-ink)]">
                {t("logs.charts.featureUsageTitle")}
              </h3>
              <p className="text-[11px] text-[var(--studio-muted)]">
                {t("logs.charts.featureUsageDesc")}
              </p>
            </div>
          </div>

          <div className="flex items-center gap-3 text-[11px] text-[var(--studio-secondary)]">
            <span className="inline-flex items-center gap-1">
              <span className="h-2 w-2 rounded-full bg-[#4F46E5]" />
              {t("logs.charts.okEvents")}
            </span>
            <span className="inline-flex items-center gap-1">
              <span className="h-2 w-2 rounded-full bg-[#E11D48]" />
              {t("logs.charts.errors")}
            </span>
          </div>
        </div>

        <div className="p-4 min-w-0">
          {featureChartData.length === 0 ? (
            <div className="h-[260px] flex items-center justify-center text-xs text-[var(--studio-muted)]">
              {t("logs.charts.noFeatureData")}
            </div>
          ) : (
            <div className="h-[280px] w-full min-w-0">
              <ResponsiveContainer width="100%" height="100%">
                <BarChart
                  data={featureChartData}
                  layout="vertical"
                  margin={{ top: 4, right: 16, left: 10, bottom: 4 }}
                >
                  <CartesianGrid
                    strokeDasharray="3 3"
                    horizontal={false}
                    stroke="#E2E8F0"
                  />
                  <XAxis
                    type="number"
                    tick={{ fontSize: 11, fill: "#526071" }}
                    axisLine={{ stroke: "#D8DDEF" }}
                    tickLine={false}
                    tickFormatter={(val: number) => formatCompactNumber(val)}
                  />
                  <YAxis
                    type="category"
                    dataKey="label"
                    width={136}
                    tick={{ fontSize: 11, fill: "#14171F" }}
                    axisLine={false}
                    tickLine={false}
                  />
                  <Tooltip content={<LogsChartTooltip />} />
                  <Bar
                    dataKey="okEvents"
                    stackId="usage"
                    name={t("logs.charts.okEvents")}
                    fill="#4F46E5"
                    barSize={16}
                    radius={[0, 0, 0, 0]}
                  />
                  <Bar
                    dataKey="errorCount"
                    stackId="usage"
                    name={t("logs.charts.errors")}
                    fill="#E11D48"
                    barSize={16}
                    radius={[0, 3, 3, 0]}
                  />
                </BarChart>
              </ResponsiveContainer>
            </div>
          )}
        </div>
      </section>
    </div>
  );
};
