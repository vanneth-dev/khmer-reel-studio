import React, { useState } from "react";
import {
  Bot,
  ChevronDown,
  ChevronUp,
  Plus,
  RefreshCw,
  Save,
  Sparkles,
} from "lucide-react";
import { useI18n } from "../../../shared/i18n/I18nContext";
import type { LocalAgentOption } from "../../../shared/types/studio";

interface SettingsAgentsSectionProps {
  geminiReady: boolean;
  geminiHealthyCount: number;
  browserLabel: string;
  browserPath: string;
  onOpenGeminiAuth: () => void;
  form: Record<string, string>;
  localAgentCatalog: LocalAgentOption[];
  enabledAgentIds: string[];
  hasScannedAgents: boolean;
  scanningAgents: boolean;
  savingAgentList: boolean;
  saving: boolean;
  onScanAgents: () => Promise<void>;
  onToggleAddedAgent: (agentId: string, add: boolean) => Promise<void>;
  onFieldChange: (key: string, value: string) => void;
  onSave: (event: React.FormEvent) => Promise<void>;
}

export const SettingsAgentsSection: React.FC<SettingsAgentsSectionProps> = ({
  geminiReady,
  geminiHealthyCount,
  browserLabel,
  browserPath,
  onOpenGeminiAuth,
  form,
  localAgentCatalog,
  enabledAgentIds,
  hasScannedAgents,
  scanningAgents,
  savingAgentList,
  saving,
  onScanAgents,
  onToggleAddedAgent,
  onFieldChange,
  onSave,
}) => {
  const { t } = useI18n();
  const [showMoreAgents, setShowMoreAgents] = useState(false);

  const agenticCatalog = localAgentCatalog.filter(
    (agent) => agent.category !== "local_llm" && agent.supportsVideo !== false,
  );
  const detectedOnPc = agenticCatalog.filter((agent) => agent.installed);
  const notInstalledOnPc = agenticCatalog.filter((agent) => !agent.installed);
  const addedAgents = enabledAgentIds.map((id) => {
    const found = agenticCatalog.find((agent) => agent.id === id);
    if (found) {
      return found;
    }
    return {
      id,
      label: id,
      installed: true,
      supportsVideo: true,
    };
  });

  const renderDetectedAgents = (): React.ReactNode => {
    if (!hasScannedAgents && detectedOnPc.length === 0) {
      return (
        <div className="p-3 rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] text-xs text-[var(--studio-secondary)] khmer-safe">
          {t("settings.agents.scanPrompt")}
        </div>
      );
    }
    if (detectedOnPc.length === 0) {
      return (
        <div className="p-3 rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] text-xs text-[var(--studio-secondary)] khmer-safe">
          {t("settings.agents.noneDetected")}
        </div>
      );
    }
    return (
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-2">
        {detectedOnPc.map((agent) => {
          const isAdded = enabledAgentIds.includes(agent.id);
          return (
            <div
              key={agent.id}
              className="p-3 rounded-[3px] border border-[var(--studio-border)] bg-white space-y-1.5"
            >
              <div className="flex items-center justify-between gap-2">
                <span className="text-xs font-semibold text-[var(--studio-ink)] truncate">
                  {agent.label}
                </span>
                {isAdded ? (
                  <span className="px-1.5 py-0.5 rounded-[2px] bg-[var(--studio-success-bg)] border border-[var(--studio-success-border)] text-[10px] font-medium text-[var(--studio-success-ink)] shrink-0 khmer-safe">
                    {t("settings.agents.addedBadge")}
                  </span>
                ) : (
                  <button
                    type="button"
                    disabled={savingAgentList}
                    onClick={() => void onToggleAddedAgent(agent.id, true)}
                    className="h-6 inline-flex items-center gap-1 px-2 rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white text-[11px] font-medium shrink-0 disabled:opacity-50 khmer-safe"
                  >
                    <Plus className="h-3 w-3" />
                    {t("settings.agents.addBtn")}
                  </button>
                )}
              </div>
              {agent.path && (
                <div
                  className="text-[11px] font-mono text-[var(--studio-muted)] truncate"
                  title={agent.path}
                >
                  {agent.path}
                </div>
              )}
            </div>
          );
        })}
      </div>
    );
  };

  return (
    <div className="space-y-4">
      <section className="studio-card overflow-hidden">
        <div className="px-5 py-3.5 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]">
          <h3 className="text-sm font-semibold text-[var(--studio-ink)] flex items-center gap-2 khmer-safe">
            <Sparkles className="h-4 w-4 text-[var(--studio-primary)] shrink-0" />
            <span>{t("settings.agents.geminiTitle")}</span>
          </h3>
          <p className="mt-0.5 text-xs text-[var(--studio-muted)] max-w-[60ch] khmer-safe">
            {t("settings.agents.geminiDesc")}
          </p>
        </div>

        <div className="divide-y divide-[var(--studio-border)]">
          <div className="px-5 py-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <div className="space-y-1 max-w-[60ch]">
              <div className="flex flex-wrap items-center gap-2 text-xs font-semibold text-[var(--studio-ink)]">
                <span
                  className={
                    geminiReady
                      ? "h-2 w-2 rounded-full bg-[#16A34A]"
                      : "h-2 w-2 rounded-full bg-[#64748B]"
                  }
                />
                <span className="khmer-safe">
                  {geminiReady
                    ? `${geminiHealthyCount} ${t("settings.status.connectedUnit")}`
                    : t("settings.status.notConnected")}
                </span>
              </div>
              <p className="text-xs text-[var(--studio-muted)] khmer-safe">
                {t("settings.agents.geminiHint")}
              </p>
            </div>

            <button
              type="button"
              onClick={onOpenGeminiAuth}
              className="h-8 px-3 rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white text-xs font-medium transition-colors self-start sm:self-auto shrink-0 khmer-safe"
            >
              {t("settings.agents.openGeminiBtn")}
            </button>
          </div>

          <div className="px-5 py-3.5 flex flex-col gap-1 sm:flex-row sm:items-center sm:justify-between">
            <div className="text-xs font-medium text-[var(--studio-secondary)] khmer-safe">
              {t("settings.agents.browserEngineLabel")}
            </div>
            <div className="flex flex-col sm:items-end gap-0.5 min-w-0">
              <span className="text-xs font-medium text-[var(--studio-ink)] khmer-safe">
                {browserLabel}
              </span>
              {browserPath && (
                <span
                  className="text-[11px] font-mono text-[var(--studio-muted)] truncate max-w-full sm:max-w-xs"
                  title={browserPath}
                >
                  {browserPath}
                </span>
              )}
            </div>
          </div>
        </div>
      </section>

      <form onSubmit={(event) => void onSave(event)}>
        <section className="studio-card overflow-hidden">
          <div className="px-5 py-3.5 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex flex-wrap items-center justify-between gap-2">
            <div>
              <h3 className="text-sm font-semibold text-[var(--studio-ink)] flex flex-wrap items-center gap-2 khmer-safe">
                <Bot className="h-4 w-4 text-[var(--studio-primary)] shrink-0" />
                <span>{t("settings.agents.localTitle")}</span>
                <span className="px-2 py-0.5 rounded-[2px] bg-[var(--studio-indigo-soft)] border border-[var(--studio-indigo-border)] text-[var(--studio-indigo-ink)] text-[11px] font-medium">
                  {`${addedAgents.length} ${t("settings.agents.addedCountUnit")}`}
                </span>
              </h3>
              <p className="mt-0.5 text-xs text-[var(--studio-muted)] max-w-[60ch] khmer-safe">
                {t("settings.agents.localDesc")}
              </p>
            </div>

            <button
              type="button"
              disabled={scanningAgents}
              onClick={() => void onScanAgents()}
              className="h-8 inline-flex items-center gap-1.5 px-3 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] disabled:opacity-50 transition-colors khmer-safe shrink-0"
            >
              <RefreshCw
                className={
                  scanningAgents ? "h-3.5 w-3.5 animate-spin" : "h-3.5 w-3.5"
                }
              />
              {scanningAgents
                ? t("settings.agents.scanningBtn")
                : t("settings.agents.scanBtn")}
            </button>
          </div>

          <div className="p-5 space-y-4">
            {addedAgents.length > 0 && (
              <div className="space-y-3 pb-4 border-b border-[var(--studio-border)]">
                <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
                  <label
                    htmlFor="settings-default-agent"
                    className="text-xs font-semibold text-[var(--studio-ink)] khmer-safe"
                  >
                    {t("settings.agents.defaultAgentLabel")}
                  </label>
                  <select
                    id="settings-default-agent"
                    value={form.local_ai_agent ?? "auto"}
                    onChange={(event) =>
                      onFieldChange("local_ai_agent", event.target.value)
                    }
                    className="w-full sm:w-72 h-9 px-3 text-xs rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-[var(--studio-ink)] focus:outline-none focus:border-[var(--studio-primary)]"
                  >
                    <option value="auto">{t("settings.agents.autoOption")}</option>
                    <option value="gemini-web">
                      {t("settings.agents.geminiOnlyOption")}
                    </option>
                    {addedAgents.map((agent) => (
                      <option key={agent.id} value={agent.id}>
                        {agent.label}
                      </option>
                    ))}
                  </select>
                </div>

                <div className="space-y-2">
                  <div className="text-xs font-medium text-[var(--studio-secondary)] khmer-safe">
                    {t("settings.agents.connectedListTitle")}
                  </div>
                  <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-2">
                    {addedAgents.map((agent) => (
                      <div
                        key={agent.id}
                        className="p-3 rounded-[3px] border border-[var(--studio-success-border)] bg-[var(--studio-success-bg)]/50 space-y-1"
                      >
                        <div className="flex items-center justify-between gap-2">
                          <span className="inline-flex items-center gap-1.5 text-xs font-semibold text-[var(--studio-ink)] truncate">
                            <span className="h-2 w-2 rounded-full bg-[#16A34A] shrink-0" />
                            {agent.label}
                          </span>
                          <button
                            type="button"
                            disabled={savingAgentList}
                            onClick={() => void onToggleAddedAgent(agent.id, false)}
                            className="text-[11px] font-medium text-[var(--studio-danger-ink)] hover:underline shrink-0 disabled:opacity-50 khmer-safe"
                          >
                            {t("settings.agents.removeBtn")}
                          </button>
                        </div>
                        {agent.path && (
                          <div
                            className="text-[11px] font-mono text-[var(--studio-muted)] truncate"
                            title={agent.path}
                          >
                            {agent.path}
                          </div>
                        )}
                      </div>
                    ))}
                  </div>
                </div>
              </div>
            )}

            <div className="space-y-2">
              <div className="text-xs font-medium text-[var(--studio-secondary)] khmer-safe">
                {`${t("settings.agents.foundOnPcTitle")} (${detectedOnPc.length})`}
              </div>
              {renderDetectedAgents()}
            </div>

            {notInstalledOnPc.length > 0 && (
              <div className="pt-1">
                <button
                  type="button"
                  onClick={() => setShowMoreAgents((prev) => !prev)}
                  className="inline-flex items-center gap-1 text-xs font-medium text-[var(--studio-primary)] hover:underline khmer-safe"
                >
                  {showMoreAgents ? (
                    <ChevronUp className="h-3.5 w-3.5" />
                  ) : (
                    <ChevronDown className="h-3.5 w-3.5" />
                  )}
                  {showMoreAgents
                    ? t("settings.agents.hideMoreBtn")
                    : `${t("settings.agents.showMorePrefix")} ${notInstalledOnPc.length} ${t("settings.agents.showMoreSuffix")}`}
                </button>

                {showMoreAgents && (
                  <div className="mt-2.5 grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-2">
                    {notInstalledOnPc.map((agent) => (
                      <div
                        key={agent.id}
                        className="p-2.5 rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]/70 space-y-1"
                      >
                        <div className="text-xs font-medium text-[var(--studio-ink)] truncate">
                          {agent.label}
                        </div>
                        <div className="text-[11px] text-[var(--studio-muted)]">
                          {agent.description}
                        </div>
                        {agent.installHint && (
                          <div
                            className="text-[10px] font-mono text-[var(--studio-secondary)] bg-white px-2 py-1 rounded-[2px] border border-[var(--studio-border)] truncate"
                            title={agent.installHint}
                          >
                            {agent.installHint}
                          </div>
                        )}
                      </div>
                    ))}
                  </div>
                )}
              </div>
            )}
          </div>

          {addedAgents.length > 0 && (
            <div className="px-5 py-3 border-t border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex items-center justify-end">
              <button
                type="submit"
                disabled={saving}
                className="h-8 inline-flex items-center gap-1.5 px-4 text-xs font-medium rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white disabled:opacity-50 transition-colors khmer-safe"
              >
                <Save className="h-3.5 w-3.5" />
                {saving
                  ? t("settings.common.saving")
                  : t("settings.common.saveChanges")}
              </button>
            </div>
          )}
        </section>
      </form>
    </div>
  );
};
