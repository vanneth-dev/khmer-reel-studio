import React, { useMemo } from "react";
import {
  Area,
  AreaChart,
  Bar,
  BarChart,
  CartesianGrid,
  Cell,
  ReferenceLine,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
import { Activity, BarChart3, Layers, Sparkles } from "lucide-react";
import type { HookLengthBucket } from "../../../shared/api/hub";
import { useI18n } from "../../../shared/i18n/I18nContext";
import type {
  DailyActivityPoint,
  FeatureUsageStat,
  PlatformPerfStat,
} from "../types/analytics";
import {
  formatCompactNumber,
  formatLatencyMs,
  formatPercent,
  formatShortDate,
  getHealthStatusFromScore,
  getStatusTone,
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
  suffix?: string;
}

const StudioChartTooltip: React.FC<CustomTooltipProps> = ({
  active,
  label,
  payload,
  suffix,
}) => {
  if (!active || !payload || payload.length === 0) {
    return null;
  }

  return (
    <div className="rounded-[3px] border border-[var(--studio-border-strong)] bg-white px-3 py-2 text-xs shadow-sm">
      {label !== undefined && (
        <p className="font-semibold text-[var(--studio-ink)] mb-1">{String(label)}</p>
      )}
      <div className="space-y-1">
        {payload.map((entry, idx) => {
          const numericVal = typeof entry.value === "number" ? entry.value : Number(entry.value ?? 0);
          const displayVal = Number.isFinite(numericVal)
            ? numericVal.toLocaleString()
            : String(entry.value ?? "");
          return (
            <div key={`${entry.name ?? "item"}-${idx}`} className="flex items-center justify-between gap-4">
              <span className="inline-flex items-center gap-1.5 text-[var(--studio-secondary)]">
                <span
                  className="h-2 w-2 rounded-full shrink-0"
                  style={{ backgroundColor: entry.color ?? "#4F46E5" }}
                />
                {entry.name ?? ""}
              </span>
              <span className="font-mono font-semibold text-[var(--studio-ink)] tabular-nums">
                {suffix ? `${displayVal}${suffix}` : displayVal}
              </span>
            </div>
          );
        })}
      </div>
    </div>
  );
};

interface OverviewChartsGridProps {
  dailyActivity: DailyActivityPoint[];
  healthScores: {
    system: number;
    skills: number;
    pipeline: number;
    content: number;
  };
}

export const OverviewChartsGrid: React.FC<OverviewChartsGridProps> = ({
  dailyActivity,
  healthScores,
}) => {
  const { t } = useI18n();

  const formattedDaily = useMemo(() => {
    return dailyActivity.map((point) => ({
      ...point,
      shortDate: formatShortDate(point.date),
    }));
  }, [dailyActivity]);

  const healthBarData = useMemo(() => {
    return [
      {
        key: "system",
        name: t("analytics.health.system"),
        score: Math.round(healthScores.system),
      },
      {
        key: "skills",
        name: t("analytics.health.skills"),
        score: Math.round(healthScores.skills),
      },
      {
        key: "pipeline",
        name: t("analytics.health.pipeline"),
        score: Math.round(healthScores.pipeline),
      },
      {
        key: "content",
        name: t("analytics.health.content"),
        score: Math.round(healthScores.content),
      },
    ];
  }, [healthScores, t]);

  return (
    <div className="grid grid-cols-1 lg:grid-cols-12 gap-4">
      <section className="studio-card lg:col-span-7 overflow-hidden min-w-0">
        <div className="px-4 py-3 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex items-center justify-between gap-2">
          <div className="flex items-center gap-2">
            <Activity className="h-4 w-4 text-[var(--studio-primary)] shrink-0" />
            <div>
              <h3 className="text-xs font-semibold uppercase tracking-wider text-[var(--studio-ink)]">
                {t("analytics.charts.dailyActivityTitle")}
              </h3>
              <p className="text-[11px] text-[var(--studio-muted)]">
                {t("analytics.charts.dailyActivityDesc")}
              </p>
            </div>
          </div>
          <div className="flex items-center gap-3 text-[11px] text-[var(--studio-secondary)]">
            <span className="inline-flex items-center gap-1">
              <span className="h-2 w-2 rounded-full bg-[#4F46E5]" />
              {t("analytics.charts.userEvents")}
            </span>
            <span className="inline-flex items-center gap-1">
              <span className="h-2 w-2 rounded-full bg-[#0891B2]" />
              {t("analytics.charts.agentEvents")}
            </span>
            <span className="inline-flex items-center gap-1">
              <span className="h-2 w-2 rounded-full bg-[#E11D48]" />
              {t("analytics.charts.errors")}
            </span>
          </div>
        </div>

        <div className="p-4 min-w-0">
          {formattedDaily.length === 0 ? (
            <div className="h-[240px] flex items-center justify-center text-xs text-[var(--studio-muted)]">
              {t("analytics.charts.noActivityData")}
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
                  <Tooltip content={<StudioChartTooltip />} />
                  <Area
                    type="monotone"
                    dataKey="userEvents"
                    name={t("analytics.charts.userEvents")}
                    stroke="#4F46E5"
                    strokeWidth={2}
                    fill="#4F46E5"
                    fillOpacity={0.14}
                  />
                  <Area
                    type="monotone"
                    dataKey="agentEvents"
                    name={t("analytics.charts.agentEvents")}
                    stroke="#0891B2"
                    strokeWidth={2}
                    fill="#0891B2"
                    fillOpacity={0.12}
                  />
                  <Area
                    type="monotone"
                    dataKey="errors"
                    name={t("analytics.charts.errors")}
                    stroke="#E11D48"
                    strokeWidth={2}
                    fill="#E11D48"
                    fillOpacity={0.12}
                  />
                </AreaChart>
              </ResponsiveContainer>
            </div>
          )}
        </div>
      </section>

      <section className="studio-card lg:col-span-5 overflow-hidden min-w-0">
        <div className="px-4 py-3 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex items-center gap-2">
          <BarChart3 className="h-4 w-4 text-[var(--studio-primary)] shrink-0" />
          <div>
            <h3 className="text-xs font-semibold uppercase tracking-wider text-[var(--studio-ink)]">
              {t("analytics.charts.healthScoresTitle")}
            </h3>
            <p className="text-[11px] text-[var(--studio-muted)]">
              {t("analytics.charts.healthScoresDesc")}
            </p>
          </div>
        </div>

        <div className="p-4 min-w-0">
          <div className="h-[240px] w-full min-w-0">
            <ResponsiveContainer width="100%" height="100%">
              <BarChart
                data={healthBarData}
                margin={{ top: 10, right: 12, left: -16, bottom: 0 }}
              >
                <CartesianGrid
                  strokeDasharray="3 3"
                  vertical={false}
                  stroke="#E2E8F0"
                />
                <XAxis
                  dataKey="name"
                  tick={{ fontSize: 11, fill: "#334155" }}
                  axisLine={{ stroke: "#D8DDEF" }}
                  tickLine={false}
                />
                <YAxis
                  domain={[0, 100]}
                  tick={{ fontSize: 11, fill: "#526071" }}
                  axisLine={false}
                  tickLine={false}
                />
                <Tooltip content={<StudioChartTooltip suffix="/100" />} />
                <ReferenceLine
                  y={80}
                  stroke="#059669"
                  strokeDasharray="4 4"
                  strokeOpacity={0.7}
                />
                <Bar
                  dataKey="score"
                  name={t("analytics.charts.scoreLabel")}
                  radius={[3, 3, 0, 0]}
                  maxBarSize={44}
                >
                  {healthBarData.map((entry) => {
                    const status = getHealthStatusFromScore(entry.score);
                    const tone = getStatusTone(status);
                    return <Cell key={entry.key} fill={tone.barColor} />;
                  })}
                </Bar>
              </BarChart>
            </ResponsiveContainer>
          </div>
        </div>
      </section>
    </div>
  );
};

interface FeatureTooltipPayloadItem {
  payload?: FeatureUsageStat;
}

interface FeatureTooltipProps {
  active?: boolean;
  payload?: ReadonlyArray<FeatureTooltipPayloadItem>;
  t: (key: string) => string;
}

const FeatureUsageTooltip: React.FC<FeatureTooltipProps> = ({
  active,
  payload,
  t,
}) => {
  if (!active || !payload || payload.length === 0) {
    return null;
  }
  const item = payload[0]?.payload;
  if (!item) {
    return null;
  }

  return (
    <div className="rounded-[3px] border border-[var(--studio-border-strong)] bg-white px-3 py-2 text-xs shadow-sm space-y-1">
      <p className="font-semibold text-[var(--studio-ink)]">{item.label}</p>
      <p className="font-mono text-[10px] text-[var(--studio-muted)]">{item.route}</p>
      <div className="grid grid-cols-2 gap-x-4 gap-y-0.5 pt-1 text-[11px]">
        <span className="text-[var(--studio-muted)]">{t("analytics.charts.userEvents")}:</span>
        <span className="font-mono font-semibold text-right tabular-nums">{item.userEvents}</span>
        <span className="text-[var(--studio-muted)]">{t("analytics.charts.agentEvents")}:</span>
        <span className="font-mono font-semibold text-right tabular-nums">{item.agentEvents}</span>
        <span className="text-[var(--studio-muted)]">{t("analytics.charts.errors")}:</span>
        <span className="font-mono font-semibold text-right tabular-nums text-[var(--studio-danger-ink)]">
          {item.errorCount}
        </span>
        <span className="text-[var(--studio-muted)]">{t("analytics.system.avgLatency")}:</span>
        <span className="font-mono font-semibold text-right tabular-nums">
          {formatLatencyMs(item.avgLatencyMs)}
        </span>
      </div>
    </div>
  );
};

interface SystemFeatureUsageChartProps {
  features: FeatureUsageStat[];
}

export const SystemFeatureUsageChart: React.FC<SystemFeatureUsageChartProps> = ({
  features,
}) => {
  const { t } = useI18n();

  const chartData = useMemo(() => {
    return [...features]
      .sort((a, b) => b.totalEvents - a.totalEvents)
      .slice(0, 10);
  }, [features]);

  return (
    <section className="studio-card overflow-hidden min-w-0">
      <div className="px-4 py-3 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
        <div className="flex items-center gap-2">
          <Layers className="h-4 w-4 text-[var(--studio-primary)] shrink-0" />
          <div>
            <h3 className="text-xs font-semibold uppercase tracking-wider text-[var(--studio-ink)]">
              {t("analytics.charts.featureUsageTitle")}
            </h3>
            <p className="text-[11px] text-[var(--studio-muted)]">
              {t("analytics.charts.featureUsageDesc")}
            </p>
          </div>
        </div>
        <div className="flex items-center gap-3 text-[11px] text-[var(--studio-secondary)]">
          <span className="inline-flex items-center gap-1">
            <span className="h-2 w-2 rounded-full bg-[#4F46E5]" />
            {t("analytics.charts.userEvents")}
          </span>
          <span className="inline-flex items-center gap-1">
            <span className="h-2 w-2 rounded-full bg-[#0891B2]" />
            {t("analytics.charts.agentEvents")}
          </span>
          <span className="inline-flex items-center gap-1">
            <span className="h-2 w-2 rounded-full bg-[#E11D48]" />
            {t("analytics.charts.errors")}
          </span>
        </div>
      </div>

      <div className="p-4 min-w-0">
        {chartData.length === 0 ? (
          <div className="h-[260px] flex items-center justify-center text-xs text-[var(--studio-muted)]">
            {t("analytics.system.noFeatures")}
          </div>
        ) : (
          <div className="h-[280px] w-full min-w-0">
            <ResponsiveContainer width="100%" height="100%">
              <BarChart
                data={chartData}
                layout="vertical"
                margin={{ top: 4, right: 20, left: 12, bottom: 4 }}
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
                  width={126}
                  tick={{ fontSize: 11, fill: "#334155" }}
                  axisLine={false}
                  tickLine={false}
                />
                <Tooltip content={<FeatureUsageTooltip t={t} />} />
                <Bar
                  dataKey="userEvents"
                  stackId="events"
                  fill="#4F46E5"
                  maxBarSize={18}
                />
                <Bar
                  dataKey="agentEvents"
                  stackId="events"
                  fill="#0891B2"
                  maxBarSize={18}
                />
                <Bar
                  dataKey="errorCount"
                  stackId="events"
                  fill="#E11D48"
                  radius={[0, 3, 3, 0]}
                  maxBarSize={18}
                />
              </BarChart>
            </ResponsiveContainer>
          </div>
        )}
      </div>
    </section>
  );
};

interface PlatformTooltipPayloadItem {
  payload?: PlatformPerfStat;
}

interface PlatformTooltipProps {
  active?: boolean;
  payload?: ReadonlyArray<PlatformTooltipPayloadItem>;
  t: (key: string) => string;
}

const PlatformPerfTooltip: React.FC<PlatformTooltipProps> = ({
  active,
  payload,
  t,
}) => {
  if (!active || !payload || payload.length === 0) {
    return null;
  }
  const item = payload[0]?.payload;
  if (!item) {
    return null;
  }

  return (
    <div className="rounded-[3px] border border-[var(--studio-border-strong)] bg-white px-3 py-2 text-xs shadow-sm space-y-1">
      <p className="font-semibold capitalize text-[var(--studio-ink)]">
        {item.platform}
      </p>
      <div className="grid grid-cols-2 gap-x-4 gap-y-0.5 text-[11px]">
        <span className="text-[var(--studio-muted)]">{t("analytics.content.views")}:</span>
        <span className="font-mono font-semibold text-right tabular-nums">
          {item.views.toLocaleString()}
        </span>
        <span className="text-[var(--studio-muted)]">{t("analytics.content.reach")}:</span>
        <span className="font-mono font-semibold text-right tabular-nums">
          {item.reach.toLocaleString()}
        </span>
        <span className="text-[var(--studio-muted)]">{t("analytics.content.engagement")}:</span>
        <span className="font-mono font-semibold text-right tabular-nums text-[#047857]">
          {formatPercent(item.engagementRate)}
        </span>
        <span className="text-[var(--studio-muted)]">{t("analytics.content.posts")}:</span>
        <span className="font-mono font-semibold text-right tabular-nums">
          {item.posts}
        </span>
      </div>
    </div>
  );
};

interface PlatformComparisonChartProps {
  platforms: PlatformPerfStat[];
}

export const PlatformComparisonChart: React.FC<PlatformComparisonChartProps> = ({
  platforms,
}) => {
  const { t } = useI18n();

  return (
    <section className="studio-card overflow-hidden min-w-0">
      <div className="px-4 py-3 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex items-center justify-between gap-2">
        <div className="flex items-center gap-2">
          <BarChart3 className="h-4 w-4 text-[var(--studio-primary)] shrink-0" />
          <div>
            <h3 className="text-xs font-semibold uppercase tracking-wider text-[var(--studio-ink)]">
              {t("analytics.charts.platformPerfTitle")}
            </h3>
            <p className="text-[11px] text-[var(--studio-muted)]">
              {t("analytics.charts.platformPerfDesc")}
            </p>
          </div>
        </div>
      </div>

      <div className="p-4 min-w-0">
        {platforms.length === 0 ? (
          <div className="h-[220px] flex items-center justify-center text-xs text-[var(--studio-muted)]">
            {t("analytics.charts.noPlatformData")}
          </div>
        ) : (
          <div className="h-[220px] w-full min-w-0">
            <ResponsiveContainer width="100%" height="100%">
              <BarChart
                data={platforms}
                margin={{ top: 8, right: 12, left: -10, bottom: 0 }}
              >
                <CartesianGrid
                  strokeDasharray="3 3"
                  vertical={false}
                  stroke="#E2E8F0"
                />
                <XAxis
                  dataKey="platform"
                  tick={{ fontSize: 11, fill: "#334155" }}
                  axisLine={{ stroke: "#D8DDEF" }}
                  tickLine={false}
                />
                <YAxis
                  tick={{ fontSize: 11, fill: "#526071" }}
                  axisLine={false}
                  tickLine={false}
                  tickFormatter={(val: number) => formatCompactNumber(val)}
                />
                <Tooltip content={<PlatformPerfTooltip t={t} />} />
                <Bar
                  dataKey="views"
                  name={t("analytics.content.views")}
                  fill="#4F46E5"
                  radius={[3, 3, 0, 0]}
                  maxBarSize={32}
                />
                <Bar
                  dataKey="reach"
                  name={t("analytics.content.reach")}
                  fill="#0891B2"
                  radius={[3, 3, 0, 0]}
                  maxBarSize={32}
                />
              </BarChart>
            </ResponsiveContainer>
          </div>
        )}
      </div>
    </section>
  );
};

interface HookBucketTooltipPayloadItem {
  payload?: HookLengthBucket;
}

interface HookBucketTooltipProps {
  active?: boolean;
  payload?: ReadonlyArray<HookBucketTooltipPayloadItem>;
  t: (key: string) => string;
}

const HookBucketTooltip: React.FC<HookBucketTooltipProps> = ({
  active,
  payload,
  t,
}) => {
  if (!active || !payload || payload.length === 0) {
    return null;
  }
  const bucket = payload[0]?.payload;
  if (!bucket) {
    return null;
  }

  return (
    <div className="rounded-[3px] border border-[var(--studio-border-strong)] bg-white px-3 py-2 text-xs shadow-sm space-y-1">
      <p className="font-semibold text-[var(--studio-ink)]">{bucket.label}</p>
      <div className="grid grid-cols-2 gap-x-4 gap-y-0.5 text-[11px]">
        <span className="text-[var(--studio-muted)]">{t("analytics.hooks.medianViews")}:</span>
        <span className="font-mono font-semibold text-right tabular-nums">
          {bucket.medianViews.toLocaleString()}
        </span>
        <span className="text-[var(--studio-muted)]">{t("analytics.hooks.videos")}:</span>
        <span className="font-mono font-semibold text-right tabular-nums">
          {bucket.count}
        </span>
        <span className="text-[var(--studio-muted)]">{t("analytics.hooks.vsOverall")}:</span>
        <span className="font-mono font-semibold text-right tabular-nums text-[var(--studio-primary)]">
          {`${bucket.vsOverall.toFixed(2)}x`}
        </span>
      </div>
    </div>
  );
};

interface HookLengthLiftChartProps {
  buckets: HookLengthBucket[];
}

export const HookLengthLiftChart: React.FC<HookLengthLiftChartProps> = ({
  buckets,
}) => {
  const { t } = useI18n();

  return (
    <section className="studio-card overflow-hidden min-w-0">
      <div className="px-4 py-3 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex items-center gap-2">
        <Sparkles className="h-4 w-4 text-[var(--studio-primary)] shrink-0" />
        <div>
          <h3 className="text-xs font-semibold uppercase tracking-wider text-[var(--studio-ink)]">
            {t("analytics.charts.hookLengthTitle")}
          </h3>
          <p className="text-[11px] text-[var(--studio-muted)]">
            {t("analytics.charts.hookLengthDesc")}
          </p>
        </div>
      </div>

      <div className="p-4 min-w-0">
        {buckets.length === 0 ? (
          <div className="h-[220px] flex items-center justify-center text-xs text-[var(--studio-muted)]">
            {t("analytics.hooks.noHooksTracked")}
          </div>
        ) : (
          <div className="h-[220px] w-full min-w-0">
            <ResponsiveContainer width="100%" height="100%">
              <BarChart
                data={buckets}
                margin={{ top: 8, right: 12, left: -10, bottom: 0 }}
              >
                <CartesianGrid
                  strokeDasharray="3 3"
                  vertical={false}
                  stroke="#E2E8F0"
                />
                <XAxis
                  dataKey="label"
                  tick={{ fontSize: 11, fill: "#334155" }}
                  axisLine={{ stroke: "#D8DDEF" }}
                  tickLine={false}
                />
                <YAxis
                  tick={{ fontSize: 11, fill: "#526071" }}
                  axisLine={false}
                  tickLine={false}
                  tickFormatter={(val: number) => formatCompactNumber(val)}
                />
                <Tooltip content={<HookBucketTooltip t={t} />} />
                <Bar
                  dataKey="medianViews"
                  name={t("analytics.hooks.medianViews")}
                  radius={[3, 3, 0, 0]}
                  maxBarSize={42}
                >
                  {buckets.map((bucket) => {
                    const barFill = bucket.vsOverall >= 1 ? "#059669" : "#4F46E5";
                    return <Cell key={bucket.label} fill={barFill} />;
                  })}
                </Bar>
              </BarChart>
            </ResponsiveContainer>
          </div>
        )}
      </div>
    </section>
  );
};
