import React, { useState } from "react";
import {
  CheckCircle2,
  Eye,
  EyeOff,
  Lock,
  Save,
  Trash2,
} from "lucide-react";
import { useI18n } from "../../../shared/i18n/I18nContext";

export type TestConnectionTarget = "facebook" | "youtube" | "gemini_api_key";

export interface ConnectionTestResult {
  target: string;
  ok: boolean;
  message: string;
  detail?: string;
}

interface ConnectionFieldItem {
  key: string;
  labelKey: string;
  placeholderKey: string;
  secret: boolean;
}

const CONNECTION_FIELDS: ReadonlyArray<ConnectionFieldItem> = [
  {
    key: "facebook_page_id",
    labelKey: "settings.conn.fbPageId",
    placeholderKey: "settings.conn.fbPageIdPlaceholder",
    secret: false,
  },
  {
    key: "facebook_page_token",
    labelKey: "settings.conn.fbToken",
    placeholderKey: "settings.conn.keepExistingPlaceholder",
    secret: true,
  },
  {
    key: "youtube_client_id",
    labelKey: "settings.conn.ytClientId",
    placeholderKey: "settings.conn.ytClientIdPlaceholder",
    secret: false,
  },
  {
    key: "youtube_client_secret",
    labelKey: "settings.conn.ytClientSecret",
    placeholderKey: "settings.conn.keepExistingSecretPlaceholder",
    secret: true,
  },
  {
    key: "youtube_refresh_token",
    labelKey: "settings.conn.ytRefreshToken",
    placeholderKey: "settings.conn.keepExistingPlaceholder",
    secret: true,
  },
  {
    key: "gemini_api_key",
    labelKey: "settings.conn.geminiKey",
    placeholderKey: "settings.conn.geminiKeyPlaceholder",
    secret: true,
  },
];

const TEST_TARGETS: ReadonlyArray<TestConnectionTarget> = [
  "facebook",
  "youtube",
  "gemini_api_key",
];

function getTestButtonLabel(
  target: TestConnectionTarget,
  testingTarget: string | null,
  t: (key: string) => string,
): string {
  if (testingTarget === target) {
    return t("settings.conn.testingBtn");
  }
  if (target === "facebook") {
    return t("settings.conn.testFacebook");
  }
  if (target === "youtube") {
    return t("settings.conn.testYoutube");
  }
  return t("settings.conn.testGemini");
}

interface SettingsConnectionsSectionProps {
  form: Record<string, string>;
  secretsSet: Record<string, boolean>;
  maskedSecrets: Record<string, string>;
  saving: boolean;
  testingTarget: string | null;
  testResult: ConnectionTestResult | null;
  onFieldChange: (key: string, value: string) => void;
  onClearSecret: (key: string, label: string) => Promise<void>;
  onTestConnection: (target: TestConnectionTarget) => Promise<void>;
  onSave: (event: React.FormEvent) => Promise<void>;
}

export const SettingsConnectionsSection: React.FC<SettingsConnectionsSectionProps> = ({
  form,
  secretsSet,
  maskedSecrets,
  saving,
  testingTarget,
  testResult,
  onFieldChange,
  onClearSecret,
  onTestConnection,
  onSave,
}) => {
  const { t } = useI18n();
  const [showSecrets, setShowSecrets] = useState(false);

  return (
    <form onSubmit={(event) => void onSave(event)}>
      <section className="studio-card overflow-hidden">
        <div className="px-5 py-3.5 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex flex-wrap items-center justify-between gap-2">
          <div>
            <h3 className="text-sm font-semibold text-[var(--studio-ink)] flex items-center gap-2 khmer-safe">
              <Lock className="h-4 w-4 text-[var(--studio-primary)] shrink-0" />
              <span>{t("settings.section.connectionsTitle")}</span>
            </h3>
            <p className="mt-0.5 text-xs text-[var(--studio-muted)] max-w-[60ch] khmer-safe">
              {t("settings.section.connectionsDesc")}
            </p>
          </div>

          <button
            type="button"
            onClick={() => setShowSecrets((prev) => !prev)}
            className="h-8 inline-flex items-center gap-1.5 px-2.5 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] transition-colors khmer-safe shrink-0"
          >
            {showSecrets ? (
              <EyeOff className="h-3.5 w-3.5" />
            ) : (
              <Eye className="h-3.5 w-3.5" />
            )}
            {showSecrets
              ? t("settings.conn.hideKeys")
              : t("settings.conn.showKeys")}
          </button>
        </div>

        <div className="px-5 py-3 border-b border-[var(--studio-border)] bg-white flex flex-wrap items-center justify-between gap-2">
          <span className="text-xs text-[var(--studio-muted)] khmer-safe">
            {t("settings.conn.testHint")}
          </span>
          <div className="flex flex-wrap items-center gap-1.5">
            {TEST_TARGETS.map((target) => (
              <button
                key={target}
                type="button"
                disabled={testingTarget === target}
                onClick={() => void onTestConnection(target)}
                className="h-7 inline-flex items-center gap-1.5 px-2.5 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] disabled:opacity-50 transition-colors khmer-safe"
              >
                <CheckCircle2 className="h-3 w-3 text-[var(--studio-primary)]" />
                {getTestButtonLabel(target, testingTarget, t)}
              </button>
            ))}
          </div>
        </div>

        {testResult && (
          <div className="px-5 pt-3.5">
            <div
              className={
                testResult.ok
                  ? "p-3 rounded-[3px] border border-[var(--studio-success-border)] bg-[var(--studio-success-bg)] text-xs text-[var(--studio-success-ink)]"
                  : "p-3 rounded-[3px] border border-[var(--studio-warning-border)] bg-[var(--studio-warning-bg)] text-xs text-[var(--studio-warning-ink)]"
              }
            >
              <div className="font-medium khmer-safe">{testResult.message}</div>
              {testResult.detail && (
                <div className="mt-1 font-mono text-[11px] opacity-85 break-all">
                  {testResult.detail}
                </div>
              )}
            </div>
          </div>
        )}

        <div className="divide-y divide-[var(--studio-border)]">
          {CONNECTION_FIELDS.map((field) => {
            const label = t(field.labelKey);
            const isSet = field.secret && Boolean(secretsSet[field.key]);
            const masked = field.secret ? maskedSecrets[field.key] ?? "" : "";
            const inputType = field.secret && !showSecrets ? "password" : "text";
            return (
              <div
                key={field.key}
                className="px-5 py-3.5 flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between"
              >
                <div className="space-y-1 max-w-[46ch]">
                  <label
                    htmlFor={`settings-conn-${field.key}`}
                    className="block text-xs font-semibold text-[var(--studio-ink)] khmer-safe"
                  >
                    {label}
                  </label>
                  {isSet && (
                    <div className="inline-flex items-center gap-1.5 text-[11px] text-[var(--studio-success-ink)]">
                      <CheckCircle2 className="h-3 w-3 shrink-0" />
                      <span className="khmer-safe">{t("settings.conn.savedLabel")}</span>
                      {masked && (
                        <span className="font-mono text-[11px]">({masked})</span>
                      )}
                      <button
                        type="button"
                        onClick={() => void onClearSecret(field.key, label)}
                        className="inline-flex items-center gap-1 text-[var(--studio-danger-ink)] hover:underline ml-1 khmer-safe"
                      >
                        <Trash2 className="h-3 w-3" />
                        <span>{t("settings.conn.clearSecret")}</span>
                      </button>
                    </div>
                  )}
                </div>

                <input
                  id={`settings-conn-${field.key}`}
                  type={inputType}
                  value={form[field.key] ?? ""}
                  onChange={(event) =>
                    onFieldChange(field.key, event.target.value)
                  }
                  placeholder={t(field.placeholderKey)}
                  className="w-full sm:w-80 h-9 px-3 text-xs font-mono rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-[var(--studio-ink)] placeholder:font-sans placeholder:text-[var(--studio-muted)] focus:outline-none focus:border-[var(--studio-primary)]"
                />
              </div>
            );
          })}
        </div>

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
      </section>
    </form>
  );
};
