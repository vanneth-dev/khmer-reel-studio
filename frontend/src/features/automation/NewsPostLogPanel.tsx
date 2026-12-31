import React, { useMemo, useState } from "react";
import {
  Check,
  CheckCircle2,
  Copy,
  Edit3,
  ExternalLink,
  History,
  Loader2,
  RefreshCw,
  Send,
  Trash2,
  XCircle,
} from "lucide-react";
import { useI18n } from "../../shared/i18n/I18nContext";
import { PlatformIcon } from "../../shared/components/PlatformIcon";
import { extractErrorMessage } from "../../shared/types/studio";
import { confirmDangerAction, studioSwal } from "../../shared/utils/swal";
import {
  deleteNewsPostLog,
  publishDevNewsPost,
  type NewsPostLog,
  type SocialDestination,
} from "../../shared/api/hub";

interface NewsPostLogPanelProps {
  logs: NewsPostLog[];
  destinations: SocialDestination[];
  loading: boolean;
  onRefresh: () => Promise<void>;
  onLoadToEditor: (log: NewsPostLog) => void;
  onNotice: (msg: string) => void;
  onError: (msg: string) => void;
}

function formatLogTime(iso: string): string {
  if (!iso) return "—";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleString();
}

export const NewsPostLogPanel: React.FC<NewsPostLogPanelProps> = ({
  logs,
  destinations,
  loading,
  onRefresh,
  onLoadToEditor,
  onNotice,
  onError,
}) => {
  const { lang, t } = useI18n();
  const [expandedId, setExpandedId] = useState<string | null>(null);
  const [selectedByLog, setSelectedByLog] = useState<Record<string, string[]>>({});
  const [postingLogId, setPostingLogId] = useState<string | null>(null);
  const [deletingLogId, setDeletingLogId] = useState<string | null>(null);
  const [copiedId, setCopiedId] = useState<string | null>(null);

  const textDestinations = useMemo(
    () =>
      destinations.filter(
        (d) =>
          d.enabled &&
          (d.platform === "facebook" || d.platform === "telegram"),
      ),
    [destinations],
  );

  const toggleExpand = (log: NewsPostLog) => {
    if (expandedId === log.id) {
      setExpandedId(null);
      return;
    }
    const alreadyPostedIds = new Set(
      log.postedTargets
        .filter((pt) => pt.status === "published")
        .map((pt) => pt.destinationId),
    );
    const unpostedDefaults = textDestinations
      .filter((d) => !alreadyPostedIds.has(d.id))
      .map((d) => d.id);
    setSelectedByLog((prev) => ({
      ...prev,
      [log.id]: prev[log.id] ?? unpostedDefaults,
    }));
    setExpandedId(log.id);
  };

  const toggleDestForLog = (logId: string, destId: string) => {
    setSelectedByLog((prev) => {
      const current = prev[logId] ?? [];
      const next = current.includes(destId)
        ? current.filter((id) => id !== destId)
        : [...current, destId];
      return { ...prev, [logId]: next };
    });
  };

  const handleRepost = async (log: NewsPostLog) => {
    const destIds = selectedByLog[log.id] ?? [];
    if (destIds.length === 0) {
      onError(
        lang === "km"
          ? "សូមជ្រើសរើសយ៉ាងតិច ១ បណ្តាញដើម្បីបង្ហោះ។"
          : "Select at least 1 destination to post.",
      );
      return;
    }
    setPostingLogId(log.id);
    try {
      const res = await publishDevNewsPost({
        logId: log.id,
        source: log.source,
        postText: log.postText,
        sourceUrl: log.sourceUrl,
        destinationIds: destIds,
      });
      await onRefresh();
      if (res.publishedCount > 0) {
        onNotice(
          lang === "km"
            ? `បានបង្ហោះព័ត៌មានបន្តទៅ ${res.publishedCount} បណ្តាញរួចរាល់!`
            : `Posted news to ${res.publishedCount} platform(s) and updated log!`,
        );
        setExpandedId(null);
      } else {
        onError(
          lang === "km"
            ? "មិនអាចបង្ហោះទៅបណ្តាញដែលបានជ្រើសបានទេ។"
            : "Could not publish to the selected destination(s).",
        );
      }
    } catch (err) {
      onError(extractErrorMessage(err, "Failed to post news to other platforms."));
    } finally {
      setPostingLogId(null);
    }
  };

  const handleCopy = async (log: NewsPostLog) => {
    try {
      await navigator.clipboard.writeText(log.postText);
      setCopiedId(log.id);
      window.setTimeout(
        () => setCopiedId((cur) => (cur === log.id ? null : cur)),
        1600,
      );
    } catch {
      return;
    }
  };

  const handleDelete = async (log: NewsPostLog) => {
    const published = log.postedTargets.filter(
      (pt) => pt.status === "published" && Boolean(pt.remoteId),
    );
    const isKm = lang === "km";
    let deleteRemote = false;

    if (published.length > 0) {
      const platformNames = published
        .map((pt) => `${pt.destinationName} (${pt.platform})`)
        .join(", ");
      const result = await studioSwal.fire({
        icon: "warning",
        title: isKm
          ? "លុបព័ត៌មាននេះចេញពីបណ្តាញដែរឬទេ?"
          : "Delete from platforms too?",
        text: isKm
          ? `ព័ត៌មាននេះបានបង្ហោះទៅ៖ ${platformNames}។ ជ្រើសរើសលុបទាំងលើបណ្តាញ និង Log ឬលុបតែ Log ក្នុងកម្មវិធី។`
          : `This post is live on: ${platformNames}. Choose to remove it from all platforms + log, or delete the local log only.`,
        showCancelButton: true,
        showDenyButton: true,
        confirmButtonText: isKm
          ? `លុបទាំងអស់ (${published.length} បណ្តាញ + Log)`
          : `Delete Everywhere (${published.length} + Log)`,
        denyButtonText: isKm ? "លុបតែ Log" : "Log Only",
        cancelButtonText: isKm ? "បោះបង់" : "Cancel",
        reverseButtons: true,
        customClass: {
          popup: "studio-swal-popup khmer-safe",
          title: "studio-swal-title khmer-safe",
          htmlContainer: "studio-swal-html khmer-safe",
          actions: "studio-swal-actions",
          confirmButton: "studio-swal-btn studio-swal-btn-danger khmer-safe",
          denyButton: "studio-swal-btn studio-swal-btn-cancel khmer-safe",
          cancelButton: "studio-swal-btn studio-swal-btn-cancel khmer-safe",
        },
      });
      if (result.isDismissed) {
        return;
      }
      deleteRemote = result.isConfirmed;
    } else {
      const ok = await confirmDangerAction({
        title: isKm ? "លុបកំណត់ត្រាព័ត៌មាននេះ?" : "Delete this news log?",
        text: isKm
          ? "កំណត់ត្រានេះនឹងត្រូវលុបចេញពីបញ្ជី News Post Log។"
          : "This entry will be removed from News Post Log.",
        confirmText: isKm ? "លុប" : "Delete",
        cancelText: isKm ? "បោះបង់" : "Cancel",
      });
      if (!ok) {
        return;
      }
    }

    setDeletingLogId(log.id);
    try {
      const res = await deleteNewsPostLog(log.id, { deleteRemote });
      await onRefresh();
      if (deleteRemote && res.deletedRemoteCount > 0 && res.failedRemoteCount === 0) {
        onNotice(
          isKm
            ? `បានលុប Log និងលុបផុសចេញពី ${res.deletedRemoteCount} បណ្តាញរួចរាល់!`
            : `Deleted log and removed post from ${res.deletedRemoteCount} platform(s)!`,
        );
      } else if (deleteRemote && res.failedRemoteCount > 0) {
        const failedNames = res.remoteResults
          .filter((r) => r.status === "failed")
          .map((r) => `${r.destinationName}: ${r.error || "failed"}`)
          .join(" | ");
        onError(
          isKm
            ? `បានលុប Log (លុបបាន ${res.deletedRemoteCount} បណ្តាញ, បរាជ័យ ${res.failedRemoteCount}): ${failedNames}`
            : `Deleted log (removed from ${res.deletedRemoteCount}, failed ${res.failedRemoteCount}): ${failedNames}`,
        );
      } else {
        onNotice(
          isKm ? "បានលុបកំណត់ត្រាព័ត៌មានរួចរាល់!" : "Deleted news post log.",
        );
      }
    } catch (err) {
      onError(extractErrorMessage(err, "Failed to delete news log."));
    } finally {
      setDeletingLogId(null);
    }
  };

  return (
    <div className="pt-4 border-t border-[var(--studio-border)] space-y-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div>
          <div className="font-semibold text-[var(--studio-ink)] inline-flex items-center gap-1.5 khmer-safe">
            <History className="h-3.5 w-3.5 text-[var(--studio-primary)]" />
            {t("auto.newsLogTitle")} ({logs.length})
          </div>
          <p className="text-[11px] text-[var(--studio-muted)] mt-0.5 khmer-safe">
            {t("auto.newsLogDesc")}
          </p>
        </div>
        <button
          type="button"
          onClick={() => void onRefresh()}
          disabled={loading}
          className="h-7 inline-flex items-center gap-1.5 px-2.5 rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[11px] font-medium text-[var(--studio-ink)] disabled:opacity-50"
        >
          <RefreshCw className={`h-3 w-3 ${loading ? "animate-spin" : ""}`} />
          <span className="khmer-safe">{t("common.refresh")}</span>
        </button>
      </div>

      {logs.length === 0 ? (
        <div className="p-4 rounded-[3px] border border-dashed border-[var(--studio-border-strong)] bg-[var(--studio-surface-subtle)]/50 text-xs text-[var(--studio-muted)] khmer-safe">
          {t("auto.newsLogEmpty")}
        </div>
      ) : (
        <div className="space-y-2.5">
          {logs.map((log) => {
            const publishedTargets = log.postedTargets.filter(
              (pt) => pt.status === "published",
            );
            const failedTargets = log.postedTargets.filter(
              (pt) => pt.status === "failed",
            );
            const publishedIdSet = new Set(
              publishedTargets.map((pt) => pt.destinationId),
            );
            const isExpanded = expandedId === log.id;
            const selectedIds = selectedByLog[log.id] ?? [];

            return (
              <div
                key={log.id}
                className="rounded-[3px] border border-[var(--studio-border)] bg-white p-3.5 space-y-2.5"
              >
                <div className="flex flex-wrap items-start justify-between gap-2">
                  <div className="min-w-0 flex-1 space-y-1">
                    <div className="font-semibold text-xs text-[var(--studio-ink)] khmer-safe line-clamp-2">
                      {log.title || log.postText.slice(0, 90)}
                    </div>
                    <div className="flex flex-wrap items-center gap-2 text-[11px] text-[var(--studio-muted)]">
                      <span className="font-mono">{formatLogTime(log.createdAt)}</span>
                      {log.source && (
                        <span className="px-1.5 py-0.5 rounded-[2px] bg-[var(--studio-surface-subtle)] border border-[var(--studio-border)] text-[10px] font-medium text-[var(--studio-secondary)]">
                          {log.source}
                        </span>
                      )}
                      {log.sourceUrl && (
                        <a
                          href={log.sourceUrl}
                          target="_blank"
                          rel="noreferrer"
                          className="inline-flex items-center gap-1 text-[var(--studio-primary)] hover:underline max-w-[240px] truncate"
                        >
                          <ExternalLink className="h-3 w-3 shrink-0" />
                          <span className="truncate">{log.sourceUrl}</span>
                        </a>
                      )}
                    </div>
                  </div>

                  <div className="flex flex-wrap items-center gap-1.5 shrink-0">
                    <button
                      type="button"
                      onClick={() => toggleExpand(log)}
                      className="h-7 inline-flex items-center gap-1 px-2.5 rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white text-[11px] font-medium"
                    >
                      <Send className="h-3 w-3" />
                      <span className="khmer-safe">{t("auto.newsLogPostOther")}</span>
                    </button>
                    <button
                      type="button"
                      onClick={() => onLoadToEditor(log)}
                      className="h-7 inline-flex items-center gap-1 px-2.5 rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[11px] font-medium text-[var(--studio-ink)]"
                    >
                      <Edit3 className="h-3 w-3" />
                      <span className="khmer-safe">{t("auto.newsLogLoadEditor")}</span>
                    </button>
                    <button
                      type="button"
                      onClick={() => void handleCopy(log)}
                      className="h-7 inline-flex items-center gap-1 px-2 rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[11px] font-medium text-[var(--studio-ink)]"
                    >
                      {copiedId === log.id ? (
                        <Check className="h-3 w-3 text-[#16A34A]" />
                      ) : (
                        <Copy className="h-3 w-3" />
                      )}
                      <span className="khmer-safe">
                        {copiedId === log.id
                          ? t("auto.newsLogCopied")
                          : t("auto.newsLogCopy")}
                      </span>
                    </button>
                    <button
                      type="button"
                      disabled={deletingLogId === log.id}
                      onClick={() => void handleDelete(log)}
                      className="h-7 inline-flex items-center justify-center px-2 rounded-[3px] border border-[var(--studio-border)] bg-white hover:bg-[var(--studio-danger-bg)] text-[var(--studio-muted)] hover:text-[var(--studio-danger-ink)] disabled:opacity-50"
                      title={
                        lang === "km"
                          ? "លុប Log និងផុសលើបណ្តាញ"
                          : "Delete log & platform posts"
                      }
                    >
                      {deletingLogId === log.id ? (
                        <Loader2 className="h-3 w-3 animate-spin" />
                      ) : (
                        <Trash2 className="h-3 w-3" />
                      )}
                    </button>
                  </div>
                </div>

                {/* Posted Platform Status Badges */}
                <div className="flex flex-wrap items-center gap-1.5">
                  {publishedTargets.length === 0 && failedTargets.length === 0 ? (
                    <span className="inline-flex items-center px-2 py-0.5 rounded-[2px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] text-[11px] text-[var(--studio-muted)] khmer-safe">
                      {t("auto.newsLogNotPosted")}
                    </span>
                  ) : (
                    <>
                      {publishedTargets.map((pt) => (
                        <span
                          key={`${log.id}-pub-${pt.destinationId}`}
                          className="inline-flex items-center gap-1 px-2 py-0.5 rounded-[2px] border border-[#BBF7D0] bg-[#F0FDF4] text-[11px] font-medium text-[#15803D]"
                        >
                          <PlatformIcon platform={pt.platform} size={12} />
                          <CheckCircle2 className="h-3 w-3 shrink-0" />
                          <span>{pt.destinationName}</span>
                          {pt.remoteUrl && (
                            <a
                              href={pt.remoteUrl}
                              target="_blank"
                              rel="noreferrer"
                              className="hover:underline"
                            >
                              <ExternalLink className="h-2.5 w-2.5" />
                            </a>
                          )}
                        </span>
                      ))}
                      {failedTargets.map((pt) => (
                        <span
                          key={`${log.id}-fail-${pt.destinationId}`}
                          title={pt.message}
                          className="inline-flex items-center gap-1 px-2 py-0.5 rounded-[2px] border border-[#FECACA] bg-[#FEF2F2] text-[11px] font-medium text-[#B91C1C]"
                        >
                          <PlatformIcon platform={pt.platform} size={12} />
                          <XCircle className="h-3 w-3 shrink-0" />
                          <span>{pt.destinationName}</span>
                        </span>
                      ))}
                    </>
                  )}
                </div>

                {/* Inline Picker to Repost to Other Platforms */}
                {isExpanded && (
                  <div className="p-3 rounded-[3px] border border-[var(--studio-border-strong)] bg-[var(--studio-surface-subtle)]/60 space-y-2.5">
                    {textDestinations.length === 0 ? (
                      <div className="text-xs text-[var(--studio-muted)] khmer-safe">
                        {t("auto.newsLogNoTextDest")}
                      </div>
                    ) : (
                      <>
                        <div className="flex flex-wrap gap-2">
                          {textDestinations.map((dest) => {
                            const checked = selectedIds.includes(dest.id);
                            const alreadyPosted = publishedIdSet.has(dest.id);
                            return (
                              <label
                                key={dest.id}
                                className={`h-8 inline-flex items-center gap-2 px-2.5 rounded-[3px] border text-xs cursor-pointer ${
                                  checked
                                    ? "bg-[var(--studio-indigo-soft)] border-[var(--studio-primary)] text-[var(--studio-indigo-ink)] font-medium"
                                    : "bg-white border-[var(--studio-border)] text-[var(--studio-ink)]"
                                }`}
                              >
                                <input
                                  type="checkbox"
                                  checked={checked}
                                  onChange={() => toggleDestForLog(log.id, dest.id)}
                                  className="h-3.5 w-3.5 rounded accent-[var(--studio-primary)]"
                                />
                                <PlatformIcon platform={dest.platform} size={13} />
                                <span>{dest.name}</span>
                                {alreadyPosted && (
                                  <span className="px-1.5 py-0.5 rounded-[2px] bg-[#DCFCE7] text-[#15803D] text-[10px] font-semibold khmer-safe">
                                    {t("auto.newsLogAlreadyPosted")}
                                  </span>
                                )}
                              </label>
                            );
                          })}
                        </div>
                        <div className="flex items-center gap-2">
                          <button
                            type="button"
                            disabled={postingLogId === log.id || selectedIds.length === 0}
                            onClick={() => void handleRepost(log)}
                            className="h-8 inline-flex items-center gap-1.5 px-3.5 rounded-[3px] bg-[#16A34A] hover:bg-[#15803D] text-white text-xs font-semibold disabled:opacity-50"
                          >
                            {postingLogId === log.id ? (
                              <Loader2 className="h-3.5 w-3.5 animate-spin" />
                            ) : (
                              <Send className="h-3.5 w-3.5" />
                            )}
                            <span className="khmer-safe">
                              {t("auto.newsLogPostSelected")} ({selectedIds.length})
                            </span>
                          </button>
                        </div>
                      </>
                    )}
                  </div>
                )}
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
};
