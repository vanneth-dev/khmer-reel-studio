import React from "react";
import { Save, SlidersHorizontal } from "lucide-react";
import { useI18n } from "../../../shared/i18n/I18nContext";

interface SelectOptionItem {
  id: string;
  label: string;
}

const VOICE_OPTIONS: ReadonlyArray<SelectOptionItem> = [
  { id: "Gemini-Desktop-TTS", label: "Gemini Text-to-Speech (Default)" },
  { id: "Charon", label: "Charon (Native Phnom Penh Male · Gemini 3.8)" },
  { id: "Kore", label: "Kore (Native Khmer Female · Gemini 3.8)" },
  { id: "km-KH-PisethNeural", label: "Piseth (Native Khmer Male — Free Edge Backup)" },
  { id: "km-KH-SreymomNeural", label: "Sreymom (Native Khmer Female — Free Edge Backup)" },
];

const STYLE_OPTIONS: ReadonlyArray<SelectOptionItem> = [
  { id: "charon-first-take", label: "Phnom Penh Brother (Default)" },
  { id: "edge-clean-khmer", label: "Clean Natural Khmer (No API Key)" },
  { id: "khmer-phnom-penh-charon-funny", label: "Khmer Comedy Bro" },
  { id: "english-tutorial", label: "English Tech Tutorial" },
];

const TIMEZONE_OPTIONS: ReadonlyArray<SelectOptionItem> = [
  { id: "Asia/Phnom_Penh", label: "Phnom Penh (UTC+7)" },
  { id: "Asia/Bangkok", label: "Bangkok (UTC+7)" },
  { id: "Asia/Ho_Chi_Minh", label: "Ho Chi Minh (UTC+7)" },
  { id: "Asia/Singapore", label: "Singapore (UTC+8)" },
  { id: "UTC", label: "UTC (Universal Time)" },
];

const VIDEO_FORMAT_OPTIONS: ReadonlyArray<SelectOptionItem> = [
  { id: "9:16", label: "9:16 Shorts / Reels / TikTok" },
  { id: "16:9", label: "16:9 YouTube Long / Documentary" },
];

const REVIEW_MODE_OPTIONS: ReadonlyArray<SelectOptionItem> = [
  { id: "true", label: "Manual Review First (Pause before VoiceOver & Render)" },
  { id: "false", label: "Auto-All (Run end-to-end without pausing)" },
];

interface SettingsPreferencesSectionProps {
  form: Record<string, string>;
  saving: boolean;
  onFieldChange: (key: string, value: string) => void;
  onSave: (event: React.FormEvent) => Promise<void>;
}

export const SettingsPreferencesSection: React.FC<SettingsPreferencesSectionProps> = ({
  form,
  saving,
  onFieldChange,
  onSave,
}) => {
  const { t } = useI18n();

  return (
    <form onSubmit={(event) => void onSave(event)}>
      <section className="studio-card overflow-hidden">
        <div className="px-5 py-3.5 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]">
          <h3 className="text-sm font-semibold text-[var(--studio-ink)] flex items-center gap-2 khmer-safe">
            <SlidersHorizontal className="h-4 w-4 text-[var(--studio-primary)] shrink-0" />
            <span>{t("settings.section.preferencesTitle")}</span>
          </h3>
          <p className="mt-0.5 text-xs text-[var(--studio-muted)] max-w-[60ch] khmer-safe">
            {t("settings.section.preferencesDesc")}
          </p>
        </div>

        <div className="divide-y divide-[var(--studio-border)]">
          <div className="px-5 py-4 flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
            <label
              htmlFor="settings-studio-name"
              className="space-y-0.5 max-w-[52ch]"
            >
              <span className="block text-xs font-semibold text-[var(--studio-ink)] khmer-safe">
                {t("settings.prefs.studioName")}
              </span>
              <span className="block text-xs text-[var(--studio-muted)] khmer-safe">
                {t("settings.prefs.studioNameDesc")}
              </span>
            </label>
            <input
              id="settings-studio-name"
              type="text"
              value={form.studio_name ?? "Khmer Reel Studio"}
              onChange={(event) => onFieldChange("studio_name", event.target.value)}
              className="w-full sm:w-72 h-9 px-3 text-xs rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-[var(--studio-ink)] focus:outline-none focus:border-[var(--studio-primary)]"
            />
          </div>

          <div className="px-5 py-4 flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
            <label
              htmlFor="settings-timezone"
              className="space-y-0.5 max-w-[52ch]"
            >
              <span className="block text-xs font-semibold text-[var(--studio-ink)] khmer-safe">
                {t("settings.prefs.timezone")}
              </span>
              <span className="block text-xs text-[var(--studio-muted)] khmer-safe">
                {t("settings.prefs.timezoneDesc")}
              </span>
            </label>
            <select
              id="settings-timezone"
              value={form.timezone ?? "Asia/Phnom_Penh"}
              onChange={(event) => onFieldChange("timezone", event.target.value)}
              className="w-full sm:w-72 h-9 px-3 text-xs rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-[var(--studio-ink)] focus:outline-none focus:border-[var(--studio-primary)]"
            >
              {TIMEZONE_OPTIONS.map((tz) => (
                <option key={tz.id} value={tz.id}>
                  {tz.label}
                </option>
              ))}
            </select>
          </div>

          <div className="px-5 py-4 flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
            <label
              htmlFor="settings-default-voice"
              className="space-y-0.5 max-w-[52ch]"
            >
              <span className="block text-xs font-semibold text-[var(--studio-ink)] khmer-safe">
                {t("settings.prefs.defaultVoice")}
              </span>
              <span className="block text-xs text-[var(--studio-muted)] khmer-safe">
                {t("settings.prefs.defaultVoiceDesc")}
              </span>
            </label>
            <select
              id="settings-default-voice"
              value={form.default_voice === "Gemini-Desktop-Listen" ? "Gemini-Desktop-TTS" : (form.default_voice || "Gemini-Desktop-TTS")}
              onChange={(event) => onFieldChange("default_voice", event.target.value)}
              className="w-full sm:w-72 h-9 px-3 text-xs rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-[var(--studio-ink)] focus:outline-none focus:border-[var(--studio-primary)]"
            >
              {VOICE_OPTIONS.map((voice) => (
                <option key={voice.id} value={voice.id}>
                  {voice.label}
                </option>
              ))}
            </select>
          </div>

          <div className="px-5 py-4 flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
            <label
              htmlFor="settings-default-style"
              className="space-y-0.5 max-w-[52ch]"
            >
              <span className="block text-xs font-semibold text-[var(--studio-ink)] khmer-safe">
                {t("settings.prefs.defaultStyle")}
              </span>
              <span className="block text-xs text-[var(--studio-muted)] khmer-safe">
                {t("settings.prefs.defaultStyleDesc")}
              </span>
            </label>
            <select
              id="settings-default-style"
              value={form.default_style ?? "charon-first-take"}
              onChange={(event) => onFieldChange("default_style", event.target.value)}
              className="w-full sm:w-72 h-9 px-3 text-xs rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-[var(--studio-ink)] focus:outline-none focus:border-[var(--studio-primary)]"
            >
              {STYLE_OPTIONS.map((style) => (
                <option key={style.id} value={style.id}>
                  {style.label}
                </option>
              ))}
            </select>
          </div>

          <div className="px-5 py-4 flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
            <label
              htmlFor="settings-default-video-format"
              className="space-y-0.5 max-w-[52ch]"
            >
              <span className="block text-xs font-semibold text-[var(--studio-ink)] khmer-safe">
                Default Video Format
              </span>
              <span className="block text-xs text-[var(--studio-muted)] khmer-safe">
                Pre-selected aspect ratio in Video Studio (change anytime here instead of in code).
              </span>
            </label>
            <select
              id="settings-default-video-format"
              value={form.default_video_format || "9:16"}
              onChange={(event) => onFieldChange("default_video_format", event.target.value)}
              className="w-full sm:w-72 h-9 px-3 text-xs rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-[var(--studio-ink)] focus:outline-none focus:border-[var(--studio-primary)]"
            >
              {VIDEO_FORMAT_OPTIONS.map((fmt) => (
                <option key={fmt.id} value={fmt.id}>
                  {fmt.label}
                </option>
              ))}
            </select>
          </div>

          <div className="px-5 py-4 flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
            <label
              htmlFor="settings-manual-review-first"
              className="space-y-0.5 max-w-[52ch]"
            >
              <span className="block text-xs font-semibold text-[var(--studio-ink)] khmer-safe">
                Manual Workflow Mode
              </span>
              <span className="block text-xs text-[var(--studio-muted)] khmer-safe">
                Choose whether manual runs pause for your review before VoiceOver &amp; render or run Auto-All.
              </span>
            </label>
            <select
              id="settings-manual-review-first"
              value={form.manual_review_first === "false" ? "false" : "true"}
              onChange={(event) => onFieldChange("manual_review_first", event.target.value)}
              className="w-full sm:w-72 h-9 px-3 text-xs rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-[var(--studio-ink)] focus:outline-none focus:border-[var(--studio-primary)]"
            >
              {REVIEW_MODE_OPTIONS.map((mode) => (
                <option key={mode.id} value={mode.id}>
                  {mode.label}
                </option>
              ))}
            </select>
          </div>
        </div>

        <div className="px-5 py-3 border-t border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex items-center justify-end">
          <button
            type="submit"
            disabled={saving}
            className="h-8 inline-flex items-center gap-1.5 px-4 text-xs font-medium rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white disabled:opacity-50 transition-colors khmer-safe"
          >
            <Save className="h-3.5 w-3.5" />
            {saving ? t("settings.common.saving") : t("settings.common.saveChanges")}
          </button>
        </div>
      </section>
    </form>
  );
};
