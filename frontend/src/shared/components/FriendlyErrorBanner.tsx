import React, { useState } from "react";
import { useNavigate } from "react-router-dom";
import { AlertCircle, ChevronDown, ChevronRight, Download, RefreshCw, Settings, ShieldCheck } from "lucide-react";
import { useI18n } from "../i18n/I18nContext";

interface FriendlyErrorBannerProps {
  rawError?: string | null;
  error?: string | null;
  onDismiss?: () => void;
  onRetry?: () => void;
  onInstallFfmpeg?: () => void;
  installingFfmpeg?: boolean;
  className?: string;
}

interface ParsedFriendlyError {
  titleEn: string;
  titleKm: string;
  hintEn: string;
  hintKm: string;
  action?: "gemini" | "settings" | "ffmpeg" | "retry";
}

function interpretError(raw: string): ParsedFriendlyError {
  const lower = raw.toLowerCase();

  if (lower.includes("address already in use") || lower.includes("8787")) {
    return {
      titleEn: "Khmer Reel Studio is already running",
      titleKm: "Khmer Reel Studio កំពុងដំណើរការរួចហើយ",
      hintEn: "Another window is already open in the background. Check your menu bar (KR) or system tray to bring it back.",
      hintKm: "កម្មវិធីកំពុងបើកនៅផ្ទៃខាងក្រោយរួចហើយ។ សូមចុចរូបតំណាង KR នៅរបារខាងលើ ឬ System Tray ដើម្បីបើកវាឡើងវិញ។",
      action: "retry",
    };
  }

  if (lower.includes("ffmpeg") || lower.includes("avfiltergraph") || lower.includes("subtitles")) {
    return {
      titleEn: "Video engine (FFmpeg) needs attention",
      titleKm: "កម្មវិធីបង្កើតវីដេអូ (FFmpeg) ត្រូវការដំឡើង ឬជួសជុល",
      hintEn: "Click Install FFmpeg Automatically below to set up the video renderer with no terminal commands.",
      hintKm: "ចុចប៊ូតុងដំឡើង FFmpeg ដោយស្វ័យប្រវត្តិខាងក្រោម ដើម្បីដំឡើងដោយមិនបាច់ប្រើ Terminal។",
      action: "ffmpeg",
    };
  }

  if (
    lower.includes("gemini") &&
    (lower.includes("not connected") ||
      lower.includes("expired") ||
      lower.includes("signed out") ||
      lower.includes("no healthy") ||
      lower.includes("no gemini web account"))
  ) {
    return {
      titleEn: "Your Gemini session needs a quick sign-in",
      titleKm: "គណនី Gemini ត្រូវការចូលប្រើឡើងវិញ",
      hintEn: "Open Gemini Sign-In and click 1-Click Sign In to reconnect your account (no API key required).",
      hintKm: "បើកទំព័រភ្ជាប់គណនី Gemini រួចចុចប៊ូតុងចូលប្រើ ១-Click ដើម្បីភ្ជាប់ឡើងវិញ (មិនបាច់ប្រើ API Key)។",
      action: "gemini",
    };
  }

  if (lower.includes("network") || lower.includes("econnrefused") || lower.includes("failed to fetch") || lower.includes("timeout")) {
    return {
      titleEn: "Connection issue — please check your internet or local studio",
      titleKm: "មានបញ្ហាការភ្ជាប់ — សូមពិនិត្យអ៊ីនធឺណិត ឬកម្មវិធីក្នុងម៉ាស៊ីន",
      hintEn: "Make sure your internet connection is active and click Try Again.",
      hintKm: "សូមពិនិត្យមើលការភ្ជាប់អ៊ីនធឺណិតរបស់អ្នក រួចចុច សាកល្បងម្តងទៀត។",
      action: "retry",
    };
  }

  if (lower.includes("token") || lower.includes("oauth") || lower.includes("facebook") || lower.includes("youtube") || lower.includes("api key")) {
    return {
      titleEn: "Channel token or key could not be verified",
      titleKm: "មិនអាចផ្ទៀងផ្ទាត់ Token ឬ API Key បានទេ",
      hintEn: "Open Settings & Setup to update your token and click Test Connection before saving.",
      hintKm: "បើកការកំណត់ និងដំឡើង ដើម្បីកែប្រែ Token រួចចុច តេស្តការភ្ជាប់ មុនពេលរក្សាទុក។",
      action: "settings",
    };
  }

  return {
    titleEn: "Something went wrong",
    titleKm: "មានបញ្ហាបន្តិចបន្តួចបានកើតឡើង",
    hintEn: "Please try again. If it keeps happening, expand Show details to copy the technical message.",
    hintKm: "សូមសាកល្បងម្តងទៀត។ បើនៅតែមានបញ្ហា សូមចុច បង្ហាញព័ត៌មានលម្អិត ដើម្បីមើលមូលហេតុ។",
    action: "retry",
  };
}

export const FriendlyErrorBanner: React.FC<FriendlyErrorBannerProps> = ({
  rawError,
  error,
  onDismiss,
  onRetry,
  onInstallFfmpeg,
  installingFfmpeg = false,
  className = "",
}) => {
  const { lang, t } = useI18n();
  const navigate = useNavigate();
  const [showDetails, setShowDetails] = useState(false);

  const resolvedError = (rawError ?? error ?? "").trim();
  if (!resolvedError) return null;

  const info = interpretError(resolvedError);
  const title = lang === "km" ? info.titleKm : info.titleEn;
  const hint = lang === "km" ? info.hintKm : info.hintEn;

  return (
    <div
      role="alert"
      className={`p-3.5 rounded-[3px] bg-[var(--studio-danger-bg)] border border-[var(--studio-danger-border)] text-[var(--studio-danger-ink)] space-y-2.5 ${className}`}
    >
      <div className="flex items-start gap-2.5">
        <AlertCircle className="h-4 w-4 shrink-0 mt-0.5" />
        <div className="min-w-0 flex-1 space-y-1">
          <div className="text-xs font-semibold">{title}</div>
          <p className="text-xs text-[var(--studio-secondary)]">{hint}</p>
        </div>
      </div>

      <div className="flex flex-wrap items-center gap-2 pl-6">
        {info.action === "gemini" && (
          <button
            type="button"
            onClick={() => navigate("/gemini-auth")}
            className="min-h-8 inline-flex items-center gap-1.5 px-3 py-1 rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white text-xs font-medium"
          >
            <ShieldCheck className="h-3.5 w-3.5" />
            {t("error.openGemini")}
          </button>
        )}
        {info.action === "settings" && (
          <button
            type="button"
            onClick={() => navigate("/settings")}
            className="min-h-8 inline-flex items-center gap-1.5 px-3 py-1 rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white text-xs font-medium"
          >
            <Settings className="h-3.5 w-3.5" />
            {t("error.openSettings")}
          </button>
        )}
        {info.action === "ffmpeg" && onInstallFfmpeg && (
          <button
            type="button"
            disabled={installingFfmpeg}
            onClick={onInstallFfmpeg}
            className="min-h-8 inline-flex items-center gap-1.5 px-3 py-1 rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white text-xs font-medium disabled:opacity-50"
          >
            <Download className="h-3.5 w-3.5" />
            {installingFfmpeg ? t("error.installingFfmpeg") : t("error.installFfmpeg")}
          </button>
        )}
        {onRetry && (
          <button
            type="button"
            onClick={onRetry}
            className="min-h-8 inline-flex items-center gap-1.5 px-3 py-1 rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] text-xs font-medium"
          >
            <RefreshCw className="h-3.5 w-3.5" />
            {t("error.retry")}
          </button>
        )}
        <button
          type="button"
          onClick={() => setShowDetails((prev) => !prev)}
          className="min-h-8 inline-flex items-center gap-1 px-2 py-1 text-[11px] font-medium text-[var(--studio-secondary)] hover:text-[var(--studio-ink)]"
        >
          {showDetails ? <ChevronDown className="h-3.5 w-3.5" /> : <ChevronRight className="h-3.5 w-3.5" />}
          {showDetails ? t("error.hideDetails") : t("error.showDetails")}
        </button>
        {onDismiss && (
          <button
            type="button"
            onClick={onDismiss}
            className="min-h-8 inline-flex items-center gap-1 px-2 py-1 text-[11px] font-medium text-[var(--studio-secondary)] hover:text-[var(--studio-ink)]"
          >
            Dismiss
          </button>
        )}
      </div>

      {showDetails && (
        <pre className="ml-6 p-2.5 rounded-[3px] bg-white/90 border border-[var(--studio-danger-border)] text-[11px] font-mono text-[var(--studio-ink)] whitespace-pre-wrap break-words max-h-40 overflow-y-auto">
          {resolvedError}
        </pre>
      )}
    </div>
  );
};
