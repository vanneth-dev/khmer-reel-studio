import React from "react";
import {
  Eye,
  EyeOff,
  FileCode2,
  RefreshCw,
  Save,
  ShieldCheck,
} from "lucide-react";
import { useI18n } from "../../../shared/i18n/I18nContext";

interface SettingsAdvancedSectionProps {
  inDocker: boolean;
  envOpen: boolean;
  envLoading: boolean;
  envSaving: boolean;
  envPath: string;
  envExists: boolean;
  envContent: string;
  envExample: string;
  onLoadRawEnv: () => Promise<void>;
  onHideRawEnv: () => void;
  onEnvContentChange: (value: string) => void;
  onUseEnvExample: () => void;
  onSaveRawEnv: () => Promise<void>;
}

export const SettingsAdvancedSection: React.FC<SettingsAdvancedSectionProps> = ({
  inDocker,
  envOpen,
  envLoading,
  envSaving,
  envPath,
  envExists,
  envContent,
  envExample,
  onLoadRawEnv,
  onHideRawEnv,
  onEnvContentChange,
  onUseEnvExample,
  onSaveRawEnv,
}) => {
  const { t } = useI18n();

  const renderEnvActions = (): React.ReactNode => {
    if (!envOpen) {
      return (
        <button
          type="button"
          disabled={envLoading}
          onClick={() => void onLoadRawEnv()}
          className="h-8 inline-flex items-center gap-1.5 px-3 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] disabled:opacity-50 transition-colors khmer-safe"
        >
          <Eye className="h-3.5 w-3.5" />
          {envLoading
            ? t("settings.advanced.loadingEnv")
            : t("settings.advanced.openEnvBtn")}
        </button>
      );
    }

    return (
      <>
        <button
          type="button"
          disabled={envLoading}
          onClick={() => void onLoadRawEnv()}
          className="h-8 inline-flex items-center gap-1.5 px-2.5 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] disabled:opacity-50 transition-colors khmer-safe"
        >
          <RefreshCw
            className={
              envLoading ? "h-3.5 w-3.5 animate-spin" : "h-3.5 w-3.5"
            }
          />
          {t("settings.advanced.reloadEnvBtn")}
        </button>
        {envExample && !envContent.trim() && (
          <button
            type="button"
            onClick={onUseEnvExample}
            className="h-8 inline-flex items-center gap-1.5 px-2.5 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] transition-colors khmer-safe"
          >
            {t("settings.advanced.loadExampleBtn")}
          </button>
        )}
        <button
          type="button"
          onClick={onHideRawEnv}
          className="h-8 inline-flex items-center gap-1.5 px-2.5 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] transition-colors khmer-safe"
        >
          <EyeOff className="h-3.5 w-3.5" />
          {t("settings.advanced.hideEnvBtn")}
        </button>
      </>
    );
  };

  return (
    <div className="space-y-4">
      <section className="studio-card overflow-hidden">
        <div className="px-5 py-3.5 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]">
          <h3 className="text-sm font-semibold text-[var(--studio-ink)] flex items-center gap-2 khmer-safe">
            <ShieldCheck className="h-4 w-4 text-[#16A34A] shrink-0" />
            <span>{t("settings.advanced.storageTitle")}</span>
          </h3>
        </div>

        <div className="divide-y divide-[var(--studio-border)]">
          <div className="px-5 py-3.5 flex flex-col gap-1 sm:flex-row sm:items-center sm:justify-between">
            <div className="space-y-0.5 max-w-[60ch]">
              <div className="text-xs font-semibold text-[var(--studio-ink)] khmer-safe">
                {t("settings.advanced.encryptionLabel")}
              </div>
              <p className="text-xs text-[var(--studio-muted)] khmer-safe">
                {t("settings.advanced.encryptionDesc")}
              </p>
            </div>
            <span className="inline-flex items-center gap-1.5 text-xs font-medium text-[var(--studio-success-ink)] shrink-0">
              <span className="h-2 w-2 rounded-full bg-[#16A34A]" />
              <span className="font-mono text-[11px]">studio/studio.db</span>
            </span>
          </div>

          <div className="px-5 py-3.5 flex flex-col gap-1 sm:flex-row sm:items-center sm:justify-between">
            <div className="text-xs font-semibold text-[var(--studio-ink)] khmer-safe">
              {t("settings.advanced.runtimeLabel")}
            </div>
            <span className="text-xs text-[var(--studio-secondary)] khmer-safe">
              {inDocker
                ? t("settings.advanced.runtimeDocker")
                : t("settings.advanced.runtimeNative")}
            </span>
          </div>
        </div>
      </section>

      <section className="studio-card overflow-hidden">
        <div className="px-5 py-3.5 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex flex-wrap items-center justify-between gap-2">
          <div>
            <h3 className="text-sm font-semibold text-[var(--studio-ink)] flex items-center gap-2 khmer-safe">
              <FileCode2 className="h-4 w-4 text-[var(--studio-primary)] shrink-0" />
              <span>{t("settings.advanced.envTitle")}</span>
            </h3>
            <p className="mt-0.5 text-xs text-[var(--studio-muted)] max-w-[60ch] khmer-safe">
              {t("settings.advanced.envDesc")}
            </p>
          </div>

          <div className="flex flex-wrap items-center gap-1.5 shrink-0">
            {renderEnvActions()}
          </div>
        </div>

        {envOpen && (
          <div className="p-5 space-y-3">
            <div className="flex flex-wrap items-center justify-between gap-2 text-xs text-[var(--studio-muted)]">
              <span className="font-mono truncate" title={envPath}>
                {envPath || ".env"}
              </span>
              <span className="inline-flex items-center gap-1.5 khmer-safe">
                <span
                  className={
                    envExists
                      ? "h-2 w-2 rounded-full bg-[#16A34A]"
                      : "h-2 w-2 rounded-full bg-[#D97706]"
                  }
                />
                {envExists
                  ? t("settings.advanced.envExists")
                  : t("settings.advanced.envWillCreate")}
              </span>
            </div>

            <textarea
              rows={13}
              spellCheck={false}
              value={envContent}
              onChange={(event) => onEnvContentChange(event.target.value)}
              placeholder={"# KEY=VALUE\nGEMINI_API_KEY=...\nFACEBOOK_PAGE_ID=..."}
              className="w-full p-3 text-xs font-mono leading-relaxed rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-[var(--studio-ink)] focus:outline-none focus:border-[var(--studio-primary)]"
            />

            <div className="flex flex-wrap items-center justify-between gap-2">
              <span className="text-xs text-[var(--studio-muted)] khmer-safe">
                {t("settings.advanced.envSafetyNote")}
              </span>
              <button
                type="button"
                disabled={envSaving}
                onClick={() => void onSaveRawEnv()}
                className="h-8 inline-flex items-center gap-1.5 px-4 text-xs font-medium rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white disabled:opacity-50 transition-colors khmer-safe"
              >
                <Save className="h-3.5 w-3.5" />
                {envSaving
                  ? t("settings.advanced.savingEnv")
                  : t("settings.advanced.saveEnvBtn")}
              </button>
            </div>
          </div>
        )}
      </section>
    </div>
  );
};
