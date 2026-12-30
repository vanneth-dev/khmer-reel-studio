import React, { useState } from "react";
import {
  Check,
  Copy,
  Download,
  FileCode,
  FileText,
  FolderOpen,
  Link2,
  RefreshCw,
  Save,
  Sparkles,
} from "lucide-react";
import { useI18n } from "../../../shared/i18n/I18nContext";
import type {
  AnalyticsReportResponse,
  ReportScope,
} from "../types/analytics";
import {
  buildFullApiUrl,
  copyTextToClipboard,
  downloadTextFile,
  formatDateTime,
} from "../utils/formatters";

interface SmartReportPanelProps {
  report: AnalyticsReportResponse | null;
  scope: ReportScope;
  onScopeChange: (scope: ReportScope) => void;
  loading: boolean;
  saving: boolean;
  defaultReportPath: string;
  defaultReportApiPath: string;
  onRefresh: () => Promise<AnalyticsReportResponse | null>;
  onSaveToFile: () => Promise<void>;
}

const REPORT_SCOPES: ReadonlyArray<{ id: ReportScope; labelKey: string }> = [
  { id: "all", labelKey: "analytics.report.scopeAll" },
  { id: "skills", labelKey: "analytics.report.scopeSkills" },
  { id: "system", labelKey: "analytics.report.scopeSystem" },
  { id: "content", labelKey: "analytics.report.scopeContent" },
];

export const SmartReportPanel: React.FC<SmartReportPanelProps> = ({
  report,
  scope,
  onScopeChange,
  loading,
  saving,
  defaultReportPath,
  defaultReportApiPath,
  onRefresh,
  onSaveToFile,
}) => {
  const { t } = useI18n();

  const [viewMode, setViewMode] = useState<"prompt" | "markdown">("prompt");
  const [copiedKey, setCopiedKey] = useState<string | null>(null);

  const markCopied = (key: string) => {
    setCopiedKey(key);
    window.setTimeout(() => {
      setCopiedKey((current) => (current === key ? null : current));
    }, 2000);
  };

  const handleCopyContent = async () => {
    if (!report) {
      return;
    }
    const content = viewMode === "prompt" ? report.aiPrompt : report.markdownReport;
    const ok = await copyTextToClipboard(content);
    if (ok) {
      markCopied("content");
    }
  };

  const handleCopyValue = async (key: string, value: string) => {
    const ok = await copyTextToClipboard(value);
    if (ok) {
      markCopied(key);
    }
  };

  const handleDownloadMarkdown = () => {
    if (!report) {
      return;
    }
    const filename = `khmer-reel-studio-report-${report.scope}-${report.days}d.md`;
    downloadTextFile(filename, report.markdownReport, "text/markdown;charset=utf-8");
  };

  const handleDownloadJson = () => {
    if (!report) {
      return;
    }
    const filename = `khmer-reel-studio-report-${report.scope}-${report.days}d.json`;
    downloadTextFile(
      filename,
      JSON.stringify(report, null, 2),
      "application/json;charset=utf-8",
    );
  };

  const reportFilePath = report?.reportPath || defaultReportPath || "studio/analytics/latest-report.md";
  const baseReportPath = (defaultReportApiPath || "/api/analytics/report").split("?")[0];
  const promptUrl = buildFullApiUrl(
    report?.directPromptUrl || `${baseReportPath}?scope=${scope}&format=prompt`,
  );
  const markdownUrl = buildFullApiUrl(
    report?.directMarkdownUrl || `${baseReportPath}?scope=${scope}&format=markdown`,
  );

  const getActiveText = (): string => {
    if (!report) {
      return "";
    }
    if (viewMode === "prompt") {
      return report.aiPrompt;
    }
    return report.markdownReport;
  };

  const getCopyButtonLabel = (): string => {
    if (copiedKey === "content") {
      return t("analytics.common.copied");
    }
    if (viewMode === "prompt") {
      return t("analytics.report.copyPrompt");
    }
    return t("analytics.report.copyMarkdown");
  };

  const activeText = getActiveText();

  const renderReportBody = (): React.ReactNode => {
    if (loading && !report) {
      return (
        <div className="p-8 text-center text-xs text-[var(--studio-muted)]">
          {t("analytics.report.generating")}
        </div>
      );
    }
    if (!activeText) {
      return (
        <div className="p-8 text-center text-xs text-[var(--studio-muted)]">
          {t("analytics.report.empty")}
        </div>
      );
    }
    return (
      <pre className="p-4 text-xs font-mono text-[var(--studio-ink)] whitespace-pre-wrap break-words max-h-[520px] overflow-y-auto khmer-safe">
        {activeText}
      </pre>
    );
  };

  return (
    <div className="space-y-4">
      <section className="studio-card overflow-hidden">
        <div className="px-4 py-3 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
          <div className="flex items-center gap-2">
            <Sparkles className="h-4 w-4 text-[var(--studio-primary)] shrink-0" />
            <div>
              <h2 className="text-xs font-semibold uppercase tracking-wider text-[var(--studio-ink)]">
                {t("analytics.report.title")}
              </h2>
              <p className="text-[11px] text-[var(--studio-muted)]">
                {t("analytics.report.subtitle")}
              </p>
            </div>
          </div>

          <div
            role="tablist"
            aria-label={t("analytics.report.scopeLabel")}
            className="inline-flex flex-wrap items-center gap-1 p-0.5 rounded-[3px] bg-white border border-[var(--studio-border)]"
          >
            {REPORT_SCOPES.map((item) => {
              const isSelected = scope === item.id;
              return (
                <button
                  key={item.id}
                  role="tab"
                  type="button"
                  aria-selected={isSelected}
                  onClick={() => onScopeChange(item.id)}
                  className={
                    isSelected
                      ? "h-7 px-2.5 rounded-[2px] text-xs font-medium bg-[var(--studio-primary)] text-white transition-colors"
                      : "h-7 px-2.5 rounded-[2px] text-xs font-medium text-[var(--studio-secondary)] hover:bg-[var(--studio-surface-subtle)] transition-colors"
                  }
                >
                  {t(item.labelKey)}
                </button>
              );
            })}
          </div>
        </div>

        <div className="p-4 space-y-4">
          <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <div className="inline-flex items-center gap-1 p-0.5 rounded-[3px] bg-[var(--studio-surface-subtle)] border border-[var(--studio-border)] self-start">
              <button
                type="button"
                onClick={() => setViewMode("prompt")}
                className={
                  viewMode === "prompt"
                    ? "h-7 inline-flex items-center gap-1.5 px-3 rounded-[2px] bg-white text-[var(--studio-ink)] border border-[var(--studio-border)] text-xs font-medium"
                    : "h-7 inline-flex items-center gap-1.5 px-3 rounded-[2px] text-[var(--studio-secondary)] text-xs font-medium hover:text-[var(--studio-ink)]"
                }
              >
                <Sparkles className="h-3.5 w-3.5" />
                {t("analytics.report.viewPrompt")}
              </button>
              <button
                type="button"
                onClick={() => setViewMode("markdown")}
                className={
                  viewMode === "markdown"
                    ? "h-7 inline-flex items-center gap-1.5 px-3 rounded-[2px] bg-white text-[var(--studio-ink)] border border-[var(--studio-border)] text-xs font-medium"
                    : "h-7 inline-flex items-center gap-1.5 px-3 rounded-[2px] text-[var(--studio-secondary)] text-xs font-medium hover:text-[var(--studio-ink)]"
                }
              >
                <FileText className="h-3.5 w-3.5" />
                {t("analytics.report.viewMarkdown")}
              </button>
            </div>

            <div className="flex flex-wrap items-center gap-2">
              <button
                type="button"
                onClick={() => void handleCopyContent()}
                disabled={!report || loading}
                className="h-8 inline-flex items-center gap-1.5 px-3 rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white text-xs font-medium disabled:opacity-50 transition-colors"
              >
                {copiedKey === "content" ? (
                  <Check className="h-3.5 w-3.5" />
                ) : (
                  <Copy className="h-3.5 w-3.5" />
                )}
                {getCopyButtonLabel()}
              </button>

              <button
                type="button"
                onClick={() => void onSaveToFile()}
                disabled={saving || loading}
                className="h-8 inline-flex items-center gap-1.5 px-3 rounded-[3px] bg-[var(--studio-ink)] hover:opacity-90 text-white text-xs font-medium disabled:opacity-50 transition-opacity"
              >
                <Save className="h-3.5 w-3.5" />
                {saving
                  ? t("analytics.report.savingFile")
                  : t("analytics.report.saveFile")}
              </button>

              <button
                type="button"
                onClick={handleDownloadMarkdown}
                disabled={!report || loading}
                className="h-8 inline-flex items-center gap-1.5 px-2.5 rounded-[3px] border border-[var(--studio-border)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] text-xs font-medium disabled:opacity-50 transition-colors"
              >
                <Download className="h-3.5 w-3.5" />
                {t("analytics.report.downloadMd")}
              </button>

              <button
                type="button"
                onClick={handleDownloadJson}
                disabled={!report || loading}
                className="h-8 inline-flex items-center gap-1.5 px-2.5 rounded-[3px] border border-[var(--studio-border)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] text-xs font-medium disabled:opacity-50 transition-colors"
              >
                <FileCode className="h-3.5 w-3.5" />
                {t("analytics.report.downloadJson")}
              </button>

              <button
                type="button"
                onClick={() => void onRefresh()}
                disabled={loading}
                className="h-8 inline-flex items-center gap-1.5 px-2.5 rounded-[3px] border border-[var(--studio-border)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-secondary)] text-xs font-medium disabled:opacity-50 transition-colors"
              >
                <RefreshCw className={`h-3.5 w-3.5 ${loading ? "animate-spin" : ""}`} />
                {t("common.refresh")}
              </button>
            </div>
          </div>

          <div className="rounded-[3px] border border-[var(--studio-indigo-border)] bg-[var(--studio-indigo-soft)] p-3 space-y-2">
            <div className="flex items-center justify-between gap-2">
              <span className="text-[11px] font-semibold uppercase tracking-wider text-[var(--studio-indigo-ink)]">
                {t("analytics.report.agentAccessTitle")}
              </span>
              {report?.saved && (
                <span className="text-[11px] font-medium text-[var(--studio-success-ink)]">
                  {t("analytics.report.savedBadge")}
                </span>
              )}
            </div>

            <div className="grid grid-cols-1 lg:grid-cols-3 gap-2">
              <div className="flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-[2px] bg-white border border-[var(--studio-border)] min-w-0">
                <div className="flex items-center gap-1.5 min-w-0">
                  <FolderOpen className="h-3.5 w-3.5 text-[var(--studio-muted)] shrink-0" />
                  <span className="text-[11px] font-mono text-[var(--studio-ink)] truncate">
                    {reportFilePath}
                  </span>
                </div>
                <button
                  type="button"
                  onClick={() => void handleCopyValue("path", reportFilePath)}
                  className="text-[11px] font-medium text-[var(--studio-primary)] hover:underline shrink-0"
                >
                  {copiedKey === "path"
                    ? t("analytics.common.copied")
                    : t("analytics.common.copy")}
                </button>
              </div>

              <div className="flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-[2px] bg-white border border-[var(--studio-border)] min-w-0">
                <div className="flex items-center gap-1.5 min-w-0">
                  <Link2 className="h-3.5 w-3.5 text-[var(--studio-muted)] shrink-0" />
                  <span className="text-[11px] font-mono text-[var(--studio-ink)] truncate">
                    {promptUrl}
                  </span>
                </div>
                <button
                  type="button"
                  onClick={() => void handleCopyValue("promptUrl", promptUrl)}
                  className="text-[11px] font-medium text-[var(--studio-primary)] hover:underline shrink-0"
                >
                  {copiedKey === "promptUrl"
                    ? t("analytics.common.copied")
                    : t("analytics.report.copyPromptUrl")}
                </button>
              </div>

              <div className="flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-[2px] bg-white border border-[var(--studio-border)] min-w-0">
                <div className="flex items-center gap-1.5 min-w-0">
                  <Link2 className="h-3.5 w-3.5 text-[var(--studio-muted)] shrink-0" />
                  <span className="text-[11px] font-mono text-[var(--studio-ink)] truncate">
                    {markdownUrl}
                  </span>
                </div>
                <button
                  type="button"
                  onClick={() => void handleCopyValue("mdUrl", markdownUrl)}
                  className="text-[11px] font-medium text-[var(--studio-primary)] hover:underline shrink-0"
                >
                  {copiedKey === "mdUrl"
                    ? t("analytics.common.copied")
                    : t("analytics.report.copyMdUrl")}
                </button>
              </div>
            </div>
          </div>

          <div className="rounded-[3px] border border-[var(--studio-border)] overflow-hidden bg-white">
            <div className="px-3 py-2 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex flex-wrap items-center justify-between gap-2 text-[11px] text-[var(--studio-muted)]">
              <span>
                {viewMode === "prompt"
                  ? t("analytics.report.promptHint")
                  : t("analytics.report.markdownHint")}
              </span>
              {report && (
                <span className="font-mono tabular-nums">
                  {`${t("analytics.report.generatedAt")}: ${formatDateTime(report.generatedAt)} · ${t("analytics.kpi.health")}: ${Math.round(report.overallHealthScore)}/100`}
                </span>
              )}
            </div>

            {renderReportBody()}
          </div>
        </div>
      </section>
    </div>
  );
};
