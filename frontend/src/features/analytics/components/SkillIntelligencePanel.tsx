import React from "react";
import {
  AlertTriangle,
  Brain,
  CheckCircle2,
  CircleDashed,
  Cpu,
  FileCode2,
  Sparkles,
  Wrench,
  XCircle,
} from "lucide-react";
import { useI18n } from "../../../shared/i18n/I18nContext";
import type {
  HealthStatus,
  MemoryHealthStat,
  SkillDepItem,
  SkillHealthItem,
} from "../types/analytics";
import {
  formatDateTime,
  formatPercent,
  getStatusTone,
} from "../utils/formatters";

interface SkillIntelligencePanelProps {
  skills: SkillHealthItem[];
  dependencies: SkillDepItem[];
  memoryHealth: MemoryHealthStat | null;
  depsReady: number;
  depsTotal: number;
  requiredMissing: number;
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

export const SkillIntelligencePanel: React.FC<SkillIntelligencePanelProps> = ({
  skills,
  dependencies,
  memoryHealth,
  depsReady,
  depsTotal,
  requiredMissing,
}) => {
  const { lang, t } = useI18n();

  const goodRate = memoryHealth ? memoryHealth.goodRate : 0;
  const clampedGoodRate = Math.max(0, Math.min(100, goodRate));

  return (
    <div className="space-y-5">
      <div className="studio-card grid grid-cols-2 lg:grid-cols-4 divide-y sm:divide-y-0 sm:divide-x divide-[var(--studio-border)] overflow-hidden">
        <article className="p-4">
          <p className="text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
            {t("analytics.skills.totalSkills")}
          </p>
          <p className="mt-1.5 text-2xl font-semibold text-[var(--studio-ink)] tabular-nums">
            {skills.length}
          </p>
        </article>

        <article className="p-4">
          <p className="text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
            {t("analytics.skills.depsReady")}
          </p>
          <p className="mt-1.5 text-2xl font-semibold text-[var(--studio-primary)] tabular-nums">
            {`${depsReady}/${depsTotal}`}
          </p>
        </article>

        <article className="p-4">
          <p className="text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
            {t("analytics.skills.requiredMissing")}
          </p>
          <p
            className={
              requiredMissing > 0
                ? "mt-1.5 text-2xl font-semibold text-[var(--studio-danger-ink)] tabular-nums"
                : "mt-1.5 text-2xl font-semibold text-[var(--studio-success-ink)] tabular-nums"
            }
          >
            {requiredMissing}
          </p>
        </article>

        <article className="p-4">
          <p className="text-[11px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
            {t("analytics.skills.voiceGoodRate")}
          </p>
          <p className="mt-1.5 text-2xl font-semibold text-[var(--studio-success-ink)] tabular-nums">
            {formatPercent(goodRate)}
          </p>
        </article>
      </div>

      <section className="space-y-3">
        <div className="flex items-center gap-2">
          <Cpu className="h-4 w-4 text-[var(--studio-primary)] shrink-0" />
          <h2 className="text-xs font-semibold uppercase tracking-wider text-[var(--studio-ink)]">
            {t("analytics.skills.healthCardsTitle")}
          </h2>
        </div>

        {skills.length === 0 ? (
          <div className="studio-card p-8 text-center text-xs text-[var(--studio-muted)]">
            {t("analytics.skills.noSkills")}
          </div>
        ) : (
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            {skills.map((skill) => {
              const tone = getStatusTone(skill.status);
              const clampedScore = Math.max(0, Math.min(100, Math.round(skill.healthScore)));

              return (
                <article
                  key={skill.id}
                  className="studio-card p-4 flex flex-col gap-3"
                >
                  <div className="flex items-start justify-between gap-3">
                    <div className="min-w-0">
                      <div className="flex items-center gap-2 flex-wrap">
                        <h3 className="text-sm font-semibold text-[var(--studio-ink)] font-mono">
                          {skill.name}
                        </h3>
                        <span
                          className={`inline-flex items-center gap-1 px-2 py-0.5 rounded-[2px] border text-[11px] font-medium ${tone.badgeClass}`}
                        >
                          {renderStatusIcon(skill.status)}
                          {t(tone.labelKey)}
                        </span>
                      </div>
                      <p className="mt-1 text-xs text-[var(--studio-secondary)] leading-relaxed">
                        {skill.description}
                      </p>
                    </div>

                    <div className="text-right shrink-0">
                      <span className="text-lg font-semibold font-mono text-[var(--studio-ink)] tabular-nums">
                        {clampedScore}
                      </span>
                      <span className="text-[11px] text-[var(--studio-muted)]">/100</span>
                    </div>
                  </div>

                  <div className="h-1.5 w-full rounded-[2px] bg-[var(--studio-surface-subtle)] overflow-hidden border border-[var(--studio-border)]">
                    <div
                      className="h-full transition-all"
                      style={{
                        width: `${clampedScore}%`,
                        backgroundColor: tone.barColor,
                      }}
                    />
                  </div>

                  <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-[11px] text-[var(--studio-muted)]">
                    <span className="inline-flex items-center gap-1 font-mono tabular-nums">
                      <FileCode2 className="h-3 w-3 shrink-0" />
                      {`${skill.moduleCount} ${t("analytics.skills.modules")}`}
                    </span>
                    <span className="font-mono tabular-nums">
                      {`${skill.lineCount.toLocaleString()} ${t("analytics.skills.lines")}`}
                    </span>
                    <span className="font-mono tabular-nums">
                      {`${skill.sizeKb.toFixed(1)} KB`}
                    </span>
                    <span>
                      {`${t("analytics.skills.updated")} ${formatDateTime(skill.updatedAt)}`}
                    </span>
                  </div>

                  {skill.relativePath && (
                    <p className="text-[11px] font-mono text-[var(--studio-muted)] truncate">
                      {skill.relativePath}
                    </p>
                  )}

                  {skill.signals.length > 0 && (
                    <div className="space-y-1 pt-1 border-t border-[var(--studio-border)]">
                      <p className="text-[10px] font-semibold uppercase tracking-wider text-[var(--studio-success-ink)]">
                        {t("analytics.skills.signals")}
                      </p>
                      <ul className="space-y-1">
                        {skill.signals.map((sig, idx) => (
                          <li
                            key={`${skill.id}-sig-${idx}`}
                            className="text-xs text-[var(--studio-secondary)] flex items-start gap-1.5"
                          >
                            <CheckCircle2 className="h-3.5 w-3.5 text-[var(--studio-success-ink)] shrink-0 mt-0.5" />
                            <span>{sig}</span>
                          </li>
                        ))}
                      </ul>
                    </div>
                  )}

                  {skill.improvements.length > 0 && (
                    <div className="space-y-1 pt-1 border-t border-[var(--studio-border)]">
                      <p className="text-[10px] font-semibold uppercase tracking-wider text-[var(--studio-warning-ink)]">
                        {t("analytics.skills.improvements")}
                      </p>
                      <ul className="space-y-1">
                        {skill.improvements.map((imp, idx) => (
                          <li
                            key={`${skill.id}-imp-${idx}`}
                            className="text-xs text-[var(--studio-ink)] flex items-start gap-1.5"
                          >
                            <Sparkles className="h-3.5 w-3.5 text-[var(--studio-warning-ink)] shrink-0 mt-0.5" />
                            <span>{imp}</span>
                          </li>
                        ))}
                      </ul>
                    </div>
                  )}
                </article>
              );
            })}
          </div>
        )}
      </section>

      <div className="grid grid-cols-1 lg:grid-cols-12 gap-4">
        <section className="studio-card lg:col-span-7 overflow-hidden">
          <div className="px-4 py-3 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex items-center justify-between gap-2">
            <div className="flex items-center gap-2">
              <Wrench className="h-4 w-4 text-[var(--studio-primary)] shrink-0" />
              <h3 className="text-xs font-semibold uppercase tracking-wider text-[var(--studio-ink)]">
                {t("analytics.skills.depsChecklistTitle")}
              </h3>
            </div>
            <span className="text-xs font-mono text-[var(--studio-muted)] tabular-nums">
              {`${depsReady}/${depsTotal}`}
            </span>
          </div>

          {dependencies.length === 0 ? (
            <div className="p-6 text-center text-xs text-[var(--studio-muted)]">
              {t("analytics.skills.noDeps")}
            </div>
          ) : (
            <ul className="divide-y divide-[var(--studio-border)]">
              {dependencies.map((dep) => {
                const displayName = lang === "km" && dep.nameKm ? dep.nameKm : dep.name;
                const displayPurpose =
                  lang === "km" && dep.purposeKm ? dep.purposeKm : dep.purpose;

                return (
                  <li
                    key={dep.id}
                    className="px-4 py-2.5 flex items-start justify-between gap-3"
                  >
                    <div className="min-w-0">
                      <div className="flex items-center gap-2 flex-wrap">
                        <span className="text-xs font-semibold text-[var(--studio-ink)]">
                          {displayName}
                        </span>
                        <span className="text-[10px] px-1.5 py-0.5 rounded-[2px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] text-[var(--studio-muted)] uppercase">
                          {dep.category}
                        </span>
                        {dep.version && (
                          <span className="text-[10px] font-mono text-[var(--studio-muted)]">
                            {dep.version}
                          </span>
                        )}
                      </div>
                      <p className="mt-0.5 text-[11px] text-[var(--studio-muted)]">
                        {displayPurpose}
                      </p>
                    </div>

                    {dep.ready ? (
                      <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-[2px] border bg-[var(--studio-success-bg)] text-[var(--studio-success-ink)] border-[var(--studio-success-border)] text-[11px] font-medium shrink-0">
                        <CheckCircle2 className="h-3 w-3 shrink-0" />
                        {t("status.ready")}
                      </span>
                    ) : (
                      <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-[2px] border bg-[var(--studio-danger-bg)] text-[var(--studio-danger-ink)] border-[var(--studio-danger-border)] text-[11px] font-medium shrink-0">
                        <XCircle className="h-3 w-3 shrink-0" />
                        {t("analytics.skills.missing")}
                      </span>
                    )}
                  </li>
                );
              })}
            </ul>
          )}
        </section>

        <section className="studio-card lg:col-span-5 overflow-hidden">
          <div className="px-4 py-3 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex items-center gap-2">
            <Brain className="h-4 w-4 text-[var(--studio-primary)] shrink-0" />
            <h3 className="text-xs font-semibold uppercase tracking-wider text-[var(--studio-ink)]">
              {t("analytics.skills.memoryPanelTitle")}
            </h3>
          </div>

          {!memoryHealth ? (
            <div className="p-6 text-center text-xs text-[var(--studio-muted)]">
              {t("analytics.skills.noMemoryData")}
            </div>
          ) : (
            <div className="p-4 space-y-4">
              <div className="grid grid-cols-2 gap-3">
                <div className="p-3 rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]">
                  <p className="text-[10px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
                    {t("analytics.skills.preferredVoice")}
                  </p>
                  <p className="mt-1 text-sm font-semibold text-[var(--studio-ink)] truncate">
                    {memoryHealth.preferredVoice || "-"}
                  </p>
                </div>

                <div className="p-3 rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]">
                  <p className="text-[10px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
                    {t("analytics.skills.autoApply")}
                  </p>
                  <p className="mt-1 text-sm font-semibold text-[var(--studio-ink)]">
                    {memoryHealth.autoApply
                      ? t("analytics.common.enabled")
                      : t("analytics.common.disabled")}
                  </p>
                </div>

                <div className="p-3 rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]">
                  <p className="text-[10px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
                    {t("analytics.skills.activeRules")}
                  </p>
                  <p className="mt-1 text-sm font-semibold font-mono text-[var(--studio-ink)] tabular-nums">
                    {`${memoryHealth.enabledRules} / ${memoryHealth.totalRules}`}
                  </p>
                </div>

                <div className="p-3 rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]">
                  <p className="text-[10px] font-medium uppercase tracking-wider text-[var(--studio-muted)]">
                    {t("analytics.skills.pronunciationFixes")}
                  </p>
                  <p className="mt-1 text-sm font-semibold font-mono text-[var(--studio-ink)] tabular-nums">
                    {memoryHealth.pronunciationFixes}
                  </p>
                </div>
              </div>

              <div className="p-3 rounded-[3px] border border-[var(--studio-border)] bg-white space-y-2">
                <div className="flex items-center justify-between text-xs">
                  <span className="font-medium text-[var(--studio-ink)]">
                    {t("analytics.skills.voiceQualityRuns")}
                  </span>
                  <span className="font-mono font-semibold text-[var(--studio-success-ink)] tabular-nums">
                    {formatPercent(memoryHealth.goodRate)}
                  </span>
                </div>

                <div className="h-2 w-full rounded-[2px] bg-[var(--studio-surface-subtle)] overflow-hidden border border-[var(--studio-border)]">
                  <div
                    className="h-full bg-[#059669]"
                    style={{ width: `${clampedGoodRate}%` }}
                  />
                </div>

                <div className="flex items-center justify-between text-[11px] text-[var(--studio-muted)] font-mono tabular-nums">
                  <span>{`${t("analytics.skills.totalRuns")}: ${memoryHealth.totalRuns}`}</span>
                  <span className="text-[var(--studio-success-ink)]">
                    {`${t("analytics.skills.goodRuns")}: ${memoryHealth.goodRuns}`}
                  </span>
                  <span className="text-[var(--studio-danger-ink)]">
                    {`${t("analytics.skills.badRuns")}: ${memoryHealth.badRuns}`}
                  </span>
                </div>
              </div>
            </div>
          )}
        </section>
      </div>
    </div>
  );
};
