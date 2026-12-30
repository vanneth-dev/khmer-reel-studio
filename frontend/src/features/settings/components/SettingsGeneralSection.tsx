import React from "react";
import {
  Download,
  Globe,
  Power,
  RefreshCw,
  RotateCw,
  Zap,
} from "lucide-react";
import { useI18n } from "../../../shared/i18n/I18nContext";
import type { UILang } from "../../../shared/i18n/translations";
import type { UpdateInfo } from "../api";

interface SettingsGeneralSectionProps {
  platformName: string;
  appVersion: string;
  bgEnabled: boolean;
  togglingBackground: boolean;
  onToggleBackground: () => Promise<void>;
  autoStartEnabled: boolean;
  autoStartSupported: boolean;
  togglingAutoStart: boolean;
  onToggleAutoStart: () => Promise<void>;
  autopilotEnabled: boolean;
  onOpenAutopilot: () => void;
  updateInfo: UpdateInfo | null;
  checkingUpdate: boolean;
  applyingUpdate: boolean;
  restartingApp: boolean;
  onCheckUpdate: () => Promise<void>;
  onRestartApp: () => Promise<void>;
}

interface ToggleSwitchProps {
  checked: boolean;
  disabled: boolean;
  label: string;
  onLabel: string;
  offLabel: string;
  onToggle: () => void;
}

const ToggleSwitch: React.FC<ToggleSwitchProps> = ({
  checked,
  disabled,
  label,
  onLabel,
  offLabel,
  onToggle,
}) => {
  return (
    <div className="inline-flex items-center gap-2.5 shrink-0">
      <span
        className={
          checked
            ? "text-xs font-medium text-[var(--studio-success-ink)] khmer-safe"
            : "text-xs font-medium text-[var(--studio-muted)] khmer-safe"
        }
      >
        {checked ? onLabel : offLabel}
      </span>
      <button
        type="button"
        role="switch"
        aria-checked={checked}
        aria-label={label}
        disabled={disabled}
        onClick={onToggle}
        className={
          checked
            ? "relative inline-flex h-6 w-11 items-center rounded-full bg-[#16A34A] transition-colors disabled:opacity-50 focus:outline-none focus:ring-2 focus:ring-[var(--studio-primary)] focus:ring-offset-1"
            : "relative inline-flex h-6 w-11 items-center rounded-full bg-[#CBD5E1] transition-colors disabled:opacity-50 focus:outline-none focus:ring-2 focus:ring-[var(--studio-primary)] focus:ring-offset-1"
        }
      >
        <span
          className={
            checked
              ? "inline-block h-4.5 w-4.5 transform rounded-full bg-white shadow-sm transition-transform translate-x-[22px]"
              : "inline-block h-4.5 w-4.5 transform rounded-full bg-white shadow-sm transition-transform translate-x-[3px]"
          }
        />
      </button>
    </div>
  );
};

function getUpdateStatusDescription(
  applyingUpdate: boolean,
  updateInfo: UpdateInfo | null,
  t: (key: string) => string,
): string {
  if (applyingUpdate) {
    return t("settings.general.updateApplyingDesc");
  }
  if (updateInfo?.updateAvailable) {
    return `${t("settings.general.updateAvailableDesc")} (${updateInfo.latestVersion})`;
  }
  if (updateInfo?.currentVersion) {
    return `${t("settings.general.updateUpToDateDesc")} (${updateInfo.currentVersion})`;
  }
  return t("settings.general.updateAutoDesc");
}

function getCheckUpdateLabel(
  applyingUpdate: boolean,
  checkingUpdate: boolean,
  t: (key: string) => string,
): string {
  if (applyingUpdate) {
    return t("settings.general.updatingBtn");
  }
  if (checkingUpdate) {
    return t("settings.general.checkingBtn");
  }
  return t("settings.general.checkUpdatesBtn");
}

export const SettingsGeneralSection: React.FC<SettingsGeneralSectionProps> = ({
  platformName,
  appVersion,
  bgEnabled,
  togglingBackground,
  onToggleBackground,
  autoStartEnabled,
  autoStartSupported,
  togglingAutoStart,
  onToggleAutoStart,
  autopilotEnabled,
  onOpenAutopilot,
  updateInfo,
  checkingUpdate,
  applyingUpdate,
  restartingApp,
  onCheckUpdate,
  onRestartApp,
}) => {
  const { lang, setLang, t } = useI18n();

  const languageOptions: ReadonlyArray<{ id: UILang; label: string }> = [
    { id: "km", label: "ខ្មែរ" },
    { id: "en", label: "English" },
  ];

  return (
    <div className="space-y-4">
      <section className="studio-card overflow-hidden">
        <div className="px-5 py-3.5 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]">
          <h3 className="text-sm font-semibold text-[var(--studio-ink)] flex items-center gap-2 khmer-safe">
            <Power className="h-4 w-4 text-[var(--studio-primary)] shrink-0" />
            <span>{t("settings.section.backgroundTitle")}</span>
          </h3>
          <p className="mt-0.5 text-xs text-[var(--studio-muted)] max-w-[60ch] khmer-safe">
            {t("settings.section.backgroundDesc")}
          </p>
        </div>

        <div className="divide-y divide-[var(--studio-border)]">
          <div className="px-5 py-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <div className="space-y-0.5 max-w-[60ch]">
              <div className="text-xs font-semibold text-[var(--studio-ink)] khmer-safe">
                {t("settings.bgTitle")}
              </div>
              <p className="text-xs text-[var(--studio-muted)] leading-relaxed khmer-safe">
                {t("settings.bgSubtitle")}
              </p>
            </div>

            <ToggleSwitch
              checked={bgEnabled}
              disabled={togglingBackground}
              label={t("settings.bgTitle")}
              onLabel={t("settings.bgOn")}
              offLabel={t("settings.bgOff")}
              onToggle={() => void onToggleBackground()}
            />
          </div>

          <div className="px-5 py-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <div className="space-y-0.5 max-w-[60ch]">
              <div className="text-xs font-semibold text-[var(--studio-ink)] khmer-safe">
                {`${t("settings.bgAutoStartLabel")} (${platformName})`}
              </div>
              <p className="text-xs text-[var(--studio-muted)] leading-relaxed khmer-safe">
                {t("settings.general.autoStartDesc")}
              </p>
            </div>

            <ToggleSwitch
              checked={autoStartEnabled}
              disabled={togglingAutoStart || !autoStartSupported}
              label={t("settings.bgAutoStartLabel")}
              onLabel={t("settings.bgOn")}
              offLabel={t("settings.bgOff")}
              onToggle={() => void onToggleAutoStart()}
            />
          </div>

          <div className="px-5 py-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <div className="space-y-0.5 max-w-[60ch]">
              <div className="text-xs font-semibold text-[var(--studio-ink)] flex items-center gap-2 khmer-safe">
                <Zap className="h-3.5 w-3.5 text-[var(--studio-primary)] shrink-0" />
                <span>{t("settings.bgAutopilotLabel")}</span>
                <span
                  className={
                    autopilotEnabled
                      ? "inline-flex items-center gap-1 px-2 py-0.5 rounded-[2px] bg-[var(--studio-success-bg)] border border-[var(--studio-success-border)] text-[var(--studio-success-ink)] text-[11px] font-medium"
                      : "inline-flex items-center gap-1 px-2 py-0.5 rounded-[2px] bg-[var(--studio-surface-subtle)] border border-[var(--studio-border)] text-[var(--studio-secondary)] text-[11px] font-medium"
                  }
                >
                  <span
                    className={
                      autopilotEnabled
                        ? "h-1.5 w-1.5 rounded-full bg-[#16A34A]"
                        : "h-1.5 w-1.5 rounded-full bg-[#64748B]"
                    }
                  />
                  {autopilotEnabled
                    ? t("settings.bgAutopilotRunning")
                    : t("settings.bgAutopilotPaused")}
                </span>
              </div>
              <p className="text-xs text-[var(--studio-muted)] leading-relaxed khmer-safe">
                {t("settings.general.autopilotDesc")}
              </p>
            </div>

            <button
              type="button"
              onClick={onOpenAutopilot}
              className="h-8 px-3 rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-xs font-medium text-[var(--studio-ink)] transition-colors self-start sm:self-auto shrink-0 khmer-safe"
            >
              {t("settings.bgOpenAutopilot")}
            </button>
          </div>
        </div>
      </section>

      <section className="studio-card overflow-hidden">
        <div className="px-5 py-3.5 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]">
          <h3 className="text-sm font-semibold text-[var(--studio-ink)] flex items-center gap-2 khmer-safe">
            <Globe className="h-4 w-4 text-[var(--studio-primary)] shrink-0" />
            <span>{t("settings.general.appGroupTitle")}</span>
          </h3>
        </div>

        <div className="divide-y divide-[var(--studio-border)]">
          <div className="px-5 py-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <div className="space-y-0.5 max-w-[60ch]">
              <div className="text-xs font-semibold text-[var(--studio-ink)] khmer-safe">
                {t("settings.general.languageLabel")}
              </div>
              <p className="text-xs text-[var(--studio-muted)] leading-relaxed khmer-safe">
                {t("settings.general.languageDesc")}
              </p>
            </div>

            <div
              role="group"
              aria-label={t("settings.general.languageLabel")}
              className="inline-flex items-center gap-1 p-0.5 rounded-[3px] bg-[var(--studio-surface-subtle)] border border-[var(--studio-border)] self-start sm:self-auto shrink-0"
            >
              {languageOptions.map((option) => {
                const selected = lang === option.id;
                return (
                  <button
                    key={option.id}
                    type="button"
                    aria-pressed={selected}
                    onClick={() => setLang(option.id)}
                    className={
                      selected
                        ? "h-7 px-3 rounded-[2px] bg-[var(--studio-primary)] text-white text-xs font-medium transition-colors khmer-safe"
                        : "h-7 px-3 rounded-[2px] text-[var(--studio-secondary)] hover:text-[var(--studio-ink)] text-xs font-medium transition-colors khmer-safe"
                    }
                  >
                    {option.label}
                  </button>
                );
              })}
            </div>
          </div>

          <div className="px-5 py-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <div className="space-y-0.5 max-w-[60ch]">
              <div className="text-xs font-semibold text-[var(--studio-ink)] flex flex-wrap items-center gap-2 khmer-safe">
                <Download className="h-3.5 w-3.5 text-[var(--studio-primary)] shrink-0" />
                <span>{t("settings.general.updatesLabel")}</span>
                <span className="font-mono text-[11px] font-normal text-[var(--studio-muted)]">
                  {appVersion}
                </span>
                <span className="inline-flex items-center gap-1 px-1.5 py-0.5 rounded-[2px] bg-[var(--studio-success-bg)] border border-[var(--studio-success-border)] text-[var(--studio-success-ink)] text-[10px] font-medium">
                  <span className="h-1.5 w-1.5 rounded-full bg-[#16A34A]" />
                  {t("settings.general.autoUpdateOn")}
                </span>
              </div>
              <p className="text-xs text-[var(--studio-muted)] leading-relaxed khmer-safe">
                {getUpdateStatusDescription(applyingUpdate, updateInfo, t)}
              </p>
            </div>

            <div className="flex flex-wrap items-center gap-2 shrink-0">
              <button
                type="button"
                disabled={checkingUpdate || applyingUpdate || restartingApp}
                onClick={() => void onCheckUpdate()}
                className="h-8 inline-flex items-center gap-1.5 px-3 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] disabled:opacity-50 transition-colors khmer-safe"
              >
                <RefreshCw
                  className={
                    checkingUpdate || applyingUpdate
                      ? "h-3.5 w-3.5 animate-spin"
                      : "h-3.5 w-3.5"
                  }
                />
                {getCheckUpdateLabel(applyingUpdate, checkingUpdate, t)}
              </button>

              <button
                type="button"
                disabled={restartingApp || applyingUpdate}
                onClick={() => void onRestartApp()}
                className="h-8 inline-flex items-center gap-1.5 px-3 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] disabled:opacity-50 transition-colors khmer-safe"
              >
                <RotateCw
                  className={
                    restartingApp ? "h-3.5 w-3.5 animate-spin" : "h-3.5 w-3.5"
                  }
                />
                {restartingApp
                  ? t("settings.restarting")
                  : t("settings.restartApp")}
              </button>
            </div>
          </div>
        </div>
      </section>
    </div>
  );
};
