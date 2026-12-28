import React, { useState } from "react";
import {
  AlertCircle,
  Check,
  CheckCircle2,
  Copy,
  ExternalLink,
  Loader2,
  RefreshCw,
  X,
} from "lucide-react";
import { useI18n } from "../../shared/i18n/I18nContext";
import type { GeminiLoginSession } from "./api";

interface SignInProgressCardProps {
  session: GeminiLoginSession;
  onCancel?: () => void;
  onRetry?: () => void;
  onOpenDefaultBrowser?: () => void;
  onOpenPrivacySettings?: () => void;
}

function stepIndexFromStage(stage?: string, status?: string): number {
  if (status === "authenticated" || stage === "authenticated") return 3;
  switch (stage) {
    case "capturing":
    case "verifying":
      return 2;
    case "waiting_signin":
      return 1;
    default:
      return 0;
  }
}

export const SignInProgressCard: React.FC<SignInProgressCardProps> = ({
  session,
  onCancel,
  onRetry,
  onOpenDefaultBrowser,
  onOpenPrivacySettings,
}) => {
  const { t } = useI18n();
  const [copiedInspect, setCopiedInspect] = useState(false);
  const activeIdx = stepIndexFromStage(session.stage, session.status);
  const needsRemoteDebugging =
    session.errorCode === "chrome_remote_debugging_required";
  const needsMacPermission =
    session.errorCode === "chrome_macos_permission_required";

  const handleCopyInspectUrl = async () => {
    try {
      await navigator.clipboard.writeText("chrome://inspect/#remote-debugging");
      setCopiedInspect(true);
      window.setTimeout(() => setCopiedInspect(false), 1800);
    } catch {
      return;
    }
  };

  if (session.status === "error") {
    return (
      <div className="rounded-[3px] border border-amber-200 bg-amber-50/90 p-3.5 space-y-2.5">
        <div className="flex items-start gap-2.5">
          <AlertCircle className="h-4 w-4 text-amber-700 shrink-0 mt-0.5" />
          <div className="min-w-0 flex-1 space-y-1.5">
            <p className="text-[12px] font-medium text-amber-950 khmer-safe">
              {session.error || session.output}
            </p>
            {needsRemoteDebugging && (
              <div className="flex flex-wrap items-center gap-2">
                <code className="rounded-[2px] border border-amber-300 bg-white px-2 py-0.5 text-[11px] font-mono text-slate-800">
                  chrome://inspect/#remote-debugging
                </code>
                <button
                  type="button"
                  onClick={() => void handleCopyInspectUrl()}
                  className="inline-flex items-center gap-1 rounded-[2px] border border-amber-300 bg-white px-2 py-0.5 text-[11px] font-medium text-amber-900 hover:bg-amber-100"
                >
                  {copiedInspect ? (
                    <Check className="h-3 w-3 text-emerald-600" />
                  ) : (
                    <Copy className="h-3 w-3" />
                  )}
                  <span className="khmer-safe">
                    {copiedInspect
                      ? t("gemini.copiedInspectUrl")
                      : t("gemini.copyInspectUrl")}
                  </span>
                </button>
              </div>
            )}
          </div>
        </div>
        <div className="flex flex-wrap items-center gap-2 pl-6">
          {needsMacPermission && onOpenPrivacySettings && (
            <button
              type="button"
              onClick={onOpenPrivacySettings}
              className="inline-flex items-center gap-1.5 rounded-[3px] bg-amber-600 px-3 py-1.5 text-[12px] font-medium text-white hover:bg-amber-700"
            >
              <ExternalLink className="h-3.5 w-3.5" />
              <span className="khmer-safe">{t("gemini.openPrivacySettings")}</span>
            </button>
          )}
          {onRetry && (
            <button
              type="button"
              onClick={onRetry}
              className="inline-flex items-center gap-1.5 rounded-[3px] bg-[#4F46E5] px-3 py-1.5 text-[12px] font-medium text-white hover:bg-indigo-700"
            >
              <RefreshCw className="h-3.5 w-3.5" />
              <span className="khmer-safe">{t("gemini.tryAgain")}</span>
            </button>
          )}
          {onOpenDefaultBrowser && (
            <button
              type="button"
              onClick={onOpenDefaultBrowser}
              className="inline-flex items-center gap-1.5 rounded-[3px] border border-slate-300 bg-white px-3 py-1.5 text-[12px] font-medium text-slate-700 hover:bg-slate-50"
            >
              <ExternalLink className="h-3.5 w-3.5" />
              <span className="khmer-safe">{t("gemini.openDefaultBrowser")}</span>
            </button>
          )}
        </div>
      </div>
    );
  }

  if (session.status === "authenticated") {
    return (
      <div className="rounded-[3px] border border-emerald-200 bg-emerald-50 px-3.5 py-2.5 flex items-center gap-2 text-[12px] text-emerald-800">
        <CheckCircle2 className="h-4 w-4 shrink-0 text-emerald-600" />
        <span className="font-medium khmer-safe">
          {session.output || t("gemini.connectedSuccess")}
        </span>
      </div>
    );
  }

  const steps = [
    t("gemini.stepLaunching"),
    t("gemini.stepWaiting"),
    t("gemini.stepSaving"),
  ];

  return (
    <div className="rounded-[3px] border border-indigo-200 bg-indigo-50/70 p-3.5 space-y-2.5">
      <div className="flex items-center justify-between gap-2">
        <div className="flex items-center gap-2 text-[12px] font-semibold text-indigo-900 khmer-safe">
          <Loader2 className="h-3.5 w-3.5 animate-spin text-[#4F46E5]" />
          <span>{session.output || t("gemini.stepWaiting")}</span>
        </div>
        {onCancel && (
          <button
            type="button"
            onClick={onCancel}
            className="inline-flex items-center gap-1 rounded-[2px] border border-slate-200 bg-white px-2 py-1 text-[11px] font-medium text-slate-600 hover:bg-slate-50"
          >
            <X className="h-3 w-3" />
            <span className="khmer-safe">{t("gemini.cancel")}</span>
          </button>
        )}
      </div>

      <div className="grid grid-cols-1 sm:grid-cols-3 gap-2">
        {steps.map((label, idx) => {
          const done = idx < activeIdx;
          const current = idx === activeIdx;
          return (
            <div
              key={label}
              className={`flex items-center gap-2 rounded-[2px] border px-2.5 py-1.5 text-[11px] ${
                done
                  ? "border-emerald-200 bg-emerald-50 text-emerald-800"
                  : current
                    ? "border-indigo-300 bg-white text-indigo-900 font-medium"
                    : "border-slate-200/80 bg-white/60 text-slate-400"
              }`}
            >
              {done ? (
                <CheckCircle2 className="h-3.5 w-3.5 shrink-0 text-emerald-600" />
              ) : current ? (
                <Loader2 className="h-3.5 w-3.5 shrink-0 animate-spin text-[#4F46E5]" />
              ) : (
                <span className="h-3.5 w-3.5 shrink-0 rounded-full border border-slate-300" />
              )}
              <span className="truncate khmer-safe">{label}</span>
            </div>
          );
        })}
      </div>
    </div>
  );
};
