import React, { useEffect, useMemo, useState } from "react";
import {
  AlertCircle,
  CheckCircle2,
  Clock,
  Eye,
  ExternalLink,
  Film,
  Filter,
  Heart,
  Loader2,
  MessageSquare,
  Pencil,
  RefreshCw,
  RotateCcw,
  Search,
  Send,
  ShieldCheck,
  Trash2,
  X,
} from "lucide-react";
import {
  approveCampaign,
  deleteCampaign,
  deleteCampaignJob,
  deleteDestinationRemotePost,
  editCampaign,
  editCampaignJob,
  editDestinationRemotePost,
  editFacebookPost,
  editYouTubeVideo,
  getJobCapabilities,
  refreshCampaignJobStatus,
  refreshDestinationRemotePost,
  retryCampaignFailed,
  type CampaignJob,
  type PublishCampaign,
  type PublishedRemoteVideo,
} from "../../shared/api/hub";
import { PlatformIcon, PLATFORM_NAMES } from "../../shared/components/PlatformIcon";
import { ListRowsSkeleton } from "../../shared/components/PageLoader";
import { useI18n } from "../../shared/i18n/I18nContext";
import { extractErrorMessage } from "../../shared/types/studio";
import {
  confirmDangerAction,
  openSelectPickerSwal,
  studioSwal,
  type SelectPickerOption,
} from "../../shared/utils/swal";
import {
  deleteFacebookScheduledPost,
  type FacebookScheduledPost,
} from "../facebook/api";
import {
  deleteYouTubeVideo,
  type YouTubeVideoItem,
} from "../youtube/api";

interface PublishQueuePanelProps {
  campaigns: PublishCampaign[];
  remotePublishedVideos?: PublishedRemoteVideo[];
  remoteYtVideos?: YouTubeVideoItem[];
  remoteFbPosts?: FacebookScheduledPost[];
  loading: boolean;
  onRefresh: () => Promise<void>;
  onRepostProject?: (projectSlug: string) => void;
  onNotice: (msg: string) => void;
  onError: (msg: string) => void;
}

interface RemoteQueueItem {
  id: string;
  remotePostId: string;
  destinationId?: string;
  platform: string;
  accountName: string;
  title: string;
  caption?: string;
  status: "scheduled" | "published";
  isoTime: string;
  thumbnailUrl?: string;
  externalUrl?: string;
  views?: number;
  likes?: number;
  comments?: number;
  canEdit: boolean;
  canDelete: boolean;
  canRefresh: boolean;
  capabilityNote?: string;
  source: "destination" | "env_youtube" | "env_facebook";
}

type QueueFilter = "all" | "published" | "scheduled" | "pending_approval" | "failed";

function formatICT(iso?: string): string {
  if (!iso) return "Immediate";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return (
    d.toLocaleString("en-US", {
      timeZone: "Asia/Phnom_Penh",
      month: "short",
      day: "numeric",
      hour: "numeric",
      minute: "2-digit",
    }) + " ICT"
  );
}

function formatCompactCount(val?: number): string {
  if (!val || val <= 0) return "0";
  if (val >= 1_000_000) return `${(val / 1_000_000).toFixed(1)}M`;
  if (val >= 1_000) return `${(val / 1_000).toFixed(1)}K`;
  return String(val);
}

function toDateTimeLocal(iso?: string): string {
  const d = iso ? new Date(iso) : new Date(Date.now() + 30 * 60 * 1000);
  if (Number.isNaN(d.getTime())) return "";
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

function statusMeta(status: string, isKm: boolean): { label: string; cls: string } {
  switch (status) {
    case "published":
    case "completed":
      return {
        label: isKm ? "បានផ្សាយ" : status === "completed" ? "Completed" : "Published",
        cls: "bg-[var(--studio-success-bg)] text-[var(--studio-success-ink)] border-[var(--studio-success-border)]",
      };
    case "scheduled_remote":
      return {
        label: isKm ? "កំណត់ម៉ោង" : "Scheduled",
        cls: "bg-[var(--studio-accent-soft)] text-[var(--studio-accent)] border-[#BFDBFE]",
      };
    case "publishing":
    case "running":
      return {
        label: isKm ? "កំពុងផ្សាយ" : "Publishing",
        cls: "bg-[var(--studio-accent-soft)] text-[var(--studio-accent)] border-[#BFDBFE]",
      };
    case "queued":
    case "pending":
      return {
        label: isKm ? "រង់ចាំ" : "Queued",
        cls: "bg-[var(--studio-surface-subtle)] text-[var(--studio-secondary)] border-[var(--studio-border)]",
      };
    case "partial_failed":
      return {
        label: isKm ? "បរាជ័យខ្លះ" : "Partial Failure",
        cls: "bg-[var(--studio-warning-bg)] text-[var(--studio-warning-ink)] border-[var(--studio-warning-border)]",
      };
    case "failed":
      return {
        label: isKm ? "បរាជ័យ" : "Failed",
        cls: "bg-[var(--studio-danger-bg)] text-[var(--studio-danger-ink)] border-[var(--studio-danger-border)]",
      };
    case "canceled":
      return {
        label: isKm ? "បានបោះបង់" : "Canceled",
        cls: "bg-[var(--studio-surface-subtle)] text-[var(--studio-muted)] border-[var(--studio-border)]",
      };
    default:
      return {
        label: status,
        cls: "bg-[var(--studio-surface-subtle)] text-[var(--studio-secondary)] border-[var(--studio-border)]",
      };
  }
}

export const PublishQueuePanel: React.FC<PublishQueuePanelProps> = ({
  campaigns,
  remotePublishedVideos = [],
  remoteYtVideos = [],
  remoteFbPosts = [],
  loading,
  onRefresh,
  onRepostProject,
  onNotice,
  onError,
}) => {
  const { lang } = useI18n();
  const isKm = lang === "km";

  const [filter, setFilter] = useState<QueueFilter>("all");
  const [platformFilter, setPlatformFilter] = useState<string>("all");
  const [search, setSearch] = useState("");
  const [busyId, setBusyId] = useState<string | null>(null);

  const [editingCampaign, setEditingCampaign] = useState<PublishCampaign | null>(null);
  const [editTitle, setEditTitle] = useState("");
  const [editCaption, setEditCaption] = useState("");
  const [editSchedule, setEditSchedule] = useState("");
  const [savingEdit, setSavingEdit] = useState(false);

  const [editingJob, setEditingJob] = useState<{
    campaign: PublishCampaign;
    job: CampaignJob;
  } | null>(null);
  const [editJobTitle, setEditJobTitle] = useState("");
  const [editJobCaption, setEditJobCaption] = useState("");

  const [editingRemote, setEditingRemote] = useState<RemoteQueueItem | null>(null);
  const [editRemoteTitle, setEditRemoteTitle] = useState("");
  const [editRemoteCaption, setEditRemoteCaption] = useState("");

  useEffect(() => {
    if (!editingCampaign && !editingJob && !editingRemote) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape" && !savingEdit) {
        setEditingCampaign(null);
        setEditingJob(null);
        setEditingRemote(null);
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [editingCampaign, editingJob, editingRemote, savingEdit]);

  const safeCampaigns = useMemo(
    () => (campaigns ?? []).map((c) => ({ ...c, jobs: c.jobs ?? [] })),
    [campaigns],
  );

  const remoteItems = useMemo<RemoteQueueItem[]>(() => {
    const seen = new Set<string>();
    for (const c of safeCampaigns) {
      for (const j of c.jobs) {
        if (j.remotePostId) seen.add(`${j.platform}:${j.remotePostId}`);
      }
    }
    const nowMs = Date.now();
    const out: RemoteQueueItem[] = [];

    for (const rv of remotePublishedVideos) {
      const key = `${rv.platform}:${rv.remotePostId}`;
      if (seen.has(key)) continue;
      seen.add(key);
      out.push({
        id: `dest:${rv.destinationId}:${rv.remotePostId}`,
        remotePostId: rv.remotePostId,
        destinationId: rv.destinationId,
        platform: rv.platform,
        accountName: rv.destinationName || PLATFORM_NAMES[rv.platform] || rv.platform,
        title: rv.title || `${rv.platform} (${rv.remotePostId})`,
        caption: rv.title,
        status: "published",
        isoTime: rv.syncedAt || "",
        externalUrl: rv.url,
        views: rv.views,
        likes: rv.likes,
        comments: rv.comments,
        canEdit: rv.canEdit,
        canDelete: rv.canDelete,
        canRefresh: rv.canRefresh,
        capabilityNote: rv.capabilityNote,
        source: "destination",
      });
    }

    for (const v of remoteYtVideos) {
      const key = `youtube:${v.id}`;
      if (seen.has(key)) continue;
      seen.add(key);
      const iso = v.publishAt || v.publishedAt || "";
      const pubMs = v.publishAt ? new Date(v.publishAt).getTime() : 0;
      const isScheduled = Boolean(v.publishAt) && !Number.isNaN(pubMs) && pubMs > nowMs;
      out.push({
        id: `yt:${v.id}`,
        remotePostId: v.id,
        platform: "youtube",
        accountName: v.channelTitle || "YouTube Channel",
        title: v.title || `YouTube Video (${v.id})`,
        caption: v.description || "",
        status: isScheduled ? "scheduled" : "published",
        isoTime: iso,
        thumbnailUrl: v.thumbnailUrl,
        externalUrl: v.watchUrl,
        canEdit: true,
        canDelete: true,
        canRefresh: false,
        source: "env_youtube",
      });
    }

    for (const p of remoteFbPosts) {
      const key = `facebook:${p.id}`;
      if (seen.has(key)) continue;
      seen.add(key);
      const iso = p.scheduled_publish_time
        ? new Date(p.scheduled_publish_time * 1000).toISOString()
        : p.created_time || "";
      const isScheduled =
        Boolean(p.scheduled_publish_time) && p.scheduled_publish_time! * 1000 > nowMs;
      out.push({
        id: `fb:${p.id}`,
        remotePostId: p.id,
        platform: "facebook",
        accountName: "Facebook Page",
        title: p.message || `Facebook Post (${p.id})`,
        caption: p.message || "",
        status: isScheduled ? "scheduled" : "published",
        isoTime: iso,
        thumbnailUrl: p.full_picture,
        externalUrl: p.permalink_url,
        canEdit: true,
        canDelete: true,
        canRefresh: false,
        source: "env_facebook",
      });
    }

    out.sort((a, b) => {
      if (a.status !== b.status) return a.status === "scheduled" ? -1 : 1;
      return (new Date(b.isoTime).getTime() || 0) - (new Date(a.isoTime).getTime() || 0);
    });
    return out;
  }, [safeCampaigns, remotePublishedVideos, remoteYtVideos, remoteFbPosts]);

  const isCampaignScheduled = (c: PublishCampaign) =>
    c.status !== "canceled" &&
    (c.status === "pending" ||
      c.status === "running" ||
      c.jobs.some((j) => j.status === "queued" || j.status === "scheduled_remote"));

  const isCampaignPublished = (c: PublishCampaign) =>
    c.status !== "canceled" &&
    c.jobs.some((j) => j.status === "published") &&
    !c.jobs.some(
      (j) =>
        j.status === "queued" ||
        j.status === "publishing" ||
        j.status === "scheduled_remote",
    );

  const counts = useMemo(() => {
    let scheduled = 0;
    let pendingApproval = 0;
    let published = 0;
    let failed = 0;
    for (const c of safeCampaigns) {
      if (c.status === "canceled") continue;
      if (c.approvalStatus === "pending_approval") pendingApproval++;
      if (isCampaignPublished(c)) published++;
      if (c.status === "failed" || c.status === "partial_failed") failed++;
      if (isCampaignScheduled(c)) scheduled++;
    }
    for (const r of remoteItems) {
      if (r.status === "scheduled") scheduled++;
      else published++;
    }
    return {
      all: safeCampaigns.length + remoteItems.length,
      scheduled,
      pendingApproval,
      published,
      failed,
    };
  }, [safeCampaigns, remoteItems]);

  const filtered = useMemo(() => {
    const q = search.trim().toLowerCase();
    return safeCampaigns.filter((c) => {
      if (filter === "pending_approval" && c.approvalStatus !== "pending_approval") {
        return false;
      }
      if (filter === "published" && !isCampaignPublished(c)) {
        return false;
      }
      if (filter === "failed" && c.status !== "failed" && c.status !== "partial_failed") {
        return false;
      }
      if (filter === "scheduled" && !isCampaignScheduled(c)) {
        return false;
      }
      if (
        platformFilter !== "all" &&
        !c.jobs.some((j) => j.platform.toLowerCase() === platformFilter)
      ) {
        return false;
      }
      if (!q) return true;
      return (
        c.title.toLowerCase().includes(q) ||
        c.projectSlug.toLowerCase().includes(q) ||
        c.jobs.some(
          (j) =>
            j.destinationName.toLowerCase().includes(q) ||
            j.platform.toLowerCase().includes(q),
        )
      );
    });
  }, [safeCampaigns, filter, platformFilter, search]);

  const filteredRemote = useMemo(() => {
    if (filter === "pending_approval" || filter === "failed") return [];
    const q = search.trim().toLowerCase();
    return remoteItems.filter((r) => {
      if (filter === "scheduled" && r.status !== "scheduled") return false;
      if (filter === "published" && r.status !== "published") return false;
      if (platformFilter !== "all" && r.platform.toLowerCase() !== platformFilter) {
        return false;
      }
      if (!q) return true;
      return (
        r.title.toLowerCase().includes(q) ||
        r.accountName.toLowerCase().includes(q) ||
        r.platform.toLowerCase().includes(q)
      );
    });
  }, [remoteItems, filter, platformFilter, search]);

  const openPlatformPicker = async () => {
    const options: SelectPickerOption[] = [
      {
        value: "all",
        label: isKm ? "គ្រប់បណ្តាញទាំងអស់" : "All Platforms",
        description: isKm
          ? "បង្ហាញវីដេអូទាំងអស់ពីគ្រប់បណ្តាញដែលបានភ្ជាប់"
          : "Show published & scheduled videos across every connected channel",
        code: "ALL",
      },
      { value: "youtube", label: "YouTube", description: "Shorts & Videos (Edit + Delete)", code: "YT" },
      { value: "facebook", label: "Facebook", description: "Page Videos, Reels & Posts (Edit + Delete)", code: "FB" },
      { value: "telegram", label: "Telegram", description: "Channels & Groups (Edit + Delete)", code: "TG" },
      { value: "tiktok", label: "TikTok", description: "Status sync (TikTok API blocks remote delete)", code: "TT" },
      { value: "instagram", label: "Instagram", description: "Status sync (IG API blocks remote delete)", code: "IG" },
    ];
    const picked = await openSelectPickerSwal({
      title: isKm ? "ជ្រើសរើសបណ្តាញ" : "Filter by Platform",
      subtitle: isKm
        ? "គ្រប់គ្រងវីដេអូដែលបានផ្សាយតាមបណ្តាញនីមួយៗ"
        : "Manage published and scheduled videos by platform",
      currentValue: platformFilter,
      options,
      lang,
    });
    if (picked) {
      setPlatformFilter(picked);
    }
  };

  const handleApprove = async (c: PublishCampaign) => {
    setBusyId(c.id);
    try {
      await approveCampaign(c.id);
      onNotice(
        isKm
          ? `បានអនុម័ត "${c.title || c.projectSlug}" រួចរាល់។`
          : `Approved "${c.title || c.projectSlug}" for publishing.`,
      );
      await onRefresh();
    } catch (err) {
      onError(extractErrorMessage(err));
    } finally {
      setBusyId(null);
    }
  };

  const handleRetry = async (campaignId: string, jobId?: string) => {
    setBusyId(jobId ?? campaignId);
    try {
      const res = await retryCampaignFailed(campaignId, jobId);
      onNotice(
        isKm
          ? `បានដាក់សាកល្បងឡើងវិញ ${res.retried} បណ្តាញ។`
          : `Queued ${res.retried} failed job(s) for retry.`,
      );
      await onRefresh();
    } catch (err) {
      onError(extractErrorMessage(err));
    } finally {
      setBusyId(null);
    }
  };

  const handleRefreshJob = async (campaignId: string, job: CampaignJob) => {
    setBusyId(job.id);
    try {
      const res = await refreshCampaignJobStatus(campaignId, job.id);
      onNotice(
        res.detail ||
          `${PLATFORM_NAMES[job.platform] ?? job.platform} status: ${res.status}`,
      );
      await onRefresh();
    } catch (err) {
      onError(extractErrorMessage(err));
    } finally {
      setBusyId(null);
    }
  };

  const handleRefreshRemoteItem = async (item: RemoteQueueItem) => {
    if (!item.destinationId) return;
    setBusyId(item.id);
    try {
      const res = await refreshDestinationRemotePost(item.destinationId, item.remotePostId);
      onNotice(
        res.detail ||
          `${PLATFORM_NAMES[item.platform] ?? item.platform} status: ${res.status}`,
      );
      await onRefresh();
    } catch (err) {
      onError(extractErrorMessage(err));
    } finally {
      setBusyId(null);
    }
  };

  const openCampaignEdit = (c: PublishCampaign) => {
    setEditingCampaign(c);
    setEditTitle(c.title);
    setEditCaption(c.baseCaption);
    setEditSchedule(toDateTimeLocal(c.scheduledAt));
  };

  const handleSaveCampaignEdit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!editingCampaign) return;
    setSavingEdit(true);
    try {
      const iso = editSchedule ? new Date(editSchedule).toISOString() : undefined;
      const res = await editCampaign(editingCampaign.id, {
        title: editTitle.trim(),
        baseCaption: editCaption.trim(),
        scheduledAt: iso,
      });
      setEditingCampaign(null);
      if (res.warnings && res.warnings.length > 0) {
        onNotice(`Updated locally. Note: ${res.warnings[0]}`);
      } else {
        onNotice(
          isKm
            ? "បានកែសម្រួលព័ត៌មានវីដេអូរួចរាល់។"
            : "Updated video post details across supported platforms.",
        );
      }
      await onRefresh();
    } catch (err) {
      onError(extractErrorMessage(err));
    } finally {
      setSavingEdit(false);
    }
  };

  const handleSaveJobEdit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!editingJob) return;
    setSavingEdit(true);
    try {
      const res = await editCampaignJob(editingJob.campaign.id, editingJob.job.id, {
        title: editJobTitle.trim() || undefined,
        caption: editJobCaption.trim() || undefined,
      });
      setEditingJob(null);
      onNotice(res.detail || "Updated post on platform.");
      await onRefresh();
    } catch (err) {
      onError(extractErrorMessage(err));
    } finally {
      setSavingEdit(false);
    }
  };

  const handleSaveRemoteEdit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!editingRemote) return;
    setSavingEdit(true);
    try {
      if (editingRemote.source === "destination" && editingRemote.destinationId) {
        await editDestinationRemotePost(
          editingRemote.destinationId,
          editingRemote.remotePostId,
          {
            title: editRemoteTitle.trim() || undefined,
            caption: editRemoteCaption.trim() || undefined,
          },
        );
      } else if (editingRemote.source === "env_youtube") {
        await editYouTubeVideo(editingRemote.remotePostId, {
          title: editRemoteTitle.trim() || editingRemote.title,
          description: editRemoteCaption.trim(),
        });
      } else if (editingRemote.source === "env_facebook") {
        await editFacebookPost(
          editingRemote.remotePostId,
          editRemoteCaption.trim() || editRemoteTitle.trim(),
        );
      }
      setEditingRemote(null);
      onNotice(
        isKm
          ? "បានកែសម្រួលវីដេអូលើបណ្តាញរួចរាល់។"
          : `Updated "${editRemoteTitle.trim() || editingRemote.title}" on ${PLATFORM_NAMES[editingRemote.platform] ?? editingRemote.platform}.`,
      );
      await onRefresh();
    } catch (err) {
      onError(extractErrorMessage(err));
    } finally {
      setSavingEdit(false);
    }
  };

  const requestDeleteCampaign = async (c: PublishCampaign) => {
    const liveJobs = c.jobs.filter(
      (j) =>
        (j.status === "published" || j.status === "scheduled_remote") &&
        Boolean(j.remotePostId),
    );
    let deleteRemote = false;

    if (liveJobs.length > 0) {
      const targetNames = liveJobs
        .map((j) => `${j.destinationName} (${PLATFORM_NAMES[j.platform] ?? j.platform})`)
        .join(", ");
      const result = await studioSwal.fire({
        icon: "warning",
        title: isKm
          ? "លុបវីដេអូនេះចេញពីបណ្តាញដែរឬទេ?"
          : "Delete video from platforms too?",
        text: isKm
          ? `វីដេអូនេះមាននៅលើ៖ ${targetNames}។ ជ្រើសរើសលុបទាំងលើបណ្តាញ និងក្នុងប្រព័ន្ធ ឬលុបតែកំណត់ត្រាក្នុងប្រព័ន្ធ។ (ឯកសារ MP4 ក្នុងកុំព្យូទ័រមិនត្រូវបានលុបទេ)`
          : `This video is live/scheduled on: ${targetNames}. Choose to delete from all supported platforms + studio record, or studio record only. (Your local MP4 file is kept safe.)`,
        showCancelButton: true,
        showDenyButton: true,
        confirmButtonText: isKm
          ? `លុបទាំងអស់ (${liveJobs.length} បណ្តាញ + ប្រព័ន្ធ)`
          : `Delete Everywhere (${liveJobs.length} + Record)`,
        denyButtonText: isKm ? "លុបតែក្នុងប្រព័ន្ធ" : "Record Only",
        cancelButtonText: isKm ? "បោះបង់" : "Cancel",
        reverseButtons: true,
        focusCancel: true,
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
      if (result.isDismissed) return;
      deleteRemote = result.isConfirmed;
    } else {
      const ok = await confirmDangerAction({
        title: isKm ? "លុបកំណត់ត្រាវីដេអូ?" : `Delete "${c.title || c.projectSlug}"?`,
        text: isKm
          ? "វានឹងដកការកំណត់ម៉ោងនេះចេញពីប្រព័ន្ធ។ ឯកសារ MP4 ក្នុងកុំព្យូទ័រមិនត្រូវបានលុបទេ។"
          : "Removes this scheduled/queued record from studio. Your local MP4 file is kept safe.",
        confirmText: isKm ? "លុប" : "Delete",
        cancelText: isKm ? "បោះបង់" : "Cancel",
      });
      if (!ok) return;
    }

    setBusyId(c.id);
    try {
      const res = await deleteCampaign(c.id, { deleteRemote });
      if (deleteRemote && res.failedRemoteCount > 0) {
        const failedNames = (res.remoteResults ?? [])
          .filter((r) => r.status === "failed")
          .map((r) => `${r.destinationName}: ${r.error ?? "failed"}`)
          .join("; ");
        onNotice(
          isKm
            ? `បានលុបលើ ${res.deletedRemoteCount} បណ្តាញ និងកំណត់ត្រា។ បណ្តាញ ${res.failedRemoteCount} មិនអាចលុបបាន (${failedNames})។`
            : `Deleted on ${res.deletedRemoteCount} platform(s) + record. ${res.failedRemoteCount} could not be removed remotely (${failedNames}).`,
        );
      } else if (deleteRemote && res.deletedRemoteCount > 0) {
        onNotice(
          isKm
            ? `បានលុបវីដេអូចេញពី ${res.deletedRemoteCount} បណ្តាញ និងប្រព័ន្ធរួចរាល់!`
            : `Deleted video from ${res.deletedRemoteCount} platform(s) and studio record!`,
        );
      } else {
        onNotice(
          isKm
            ? `បានលុបកំណត់ត្រា "${c.title || c.projectSlug}"។`
            : `Deleted record "${c.title || c.projectSlug}".`,
        );
      }
      await onRefresh();
    } catch (err) {
      onError(extractErrorMessage(err));
    } finally {
      setBusyId(null);
    }
  };

  const requestDeleteJob = async (c: PublishCampaign, job: CampaignJob) => {
    const isRemote =
      (job.status === "published" || job.status === "scheduled_remote") &&
      Boolean(job.remotePostId);
    const platLabel = PLATFORM_NAMES[job.platform] ?? job.platform;
    let modalTitle = `Remove ${job.destinationName} from schedule?`;
    let modalText =
      "Removes this destination from the pending schedule. Your local MP4 file stays safe.";
    if (isRemote && isKm) {
      modalTitle = `លុបវីដេអូចេញពី ${job.destinationName}?`;
      modalText = `ប្រព័ន្ធនឹងលុបវីដេអូនេះចេញពី ${platLabel} ដោយផ្ទាល់។ បណ្តាញផ្សេង និងឯកសារ MP4 មិនត្រូវបានលុបទេ។`;
    } else if (isRemote) {
      modalTitle = `Delete video from ${job.destinationName}?`;
      modalText = `Calls ${platLabel} API to delete this video permanently. Other platforms and your local MP4 file stay safe.`;
    } else if (isKm) {
      modalTitle = `ដក ${job.destinationName} ចេញពីជួរ?`;
      modalText = "ដកបណ្តាញនេះចេញពីការកំណត់ម៉ោង។ ឯកសារ MP4 មិនត្រូវបានលុបទេ។";
    }
    const ok = await confirmDangerAction({
      title: modalTitle,
      text: modalText,
      confirmText: isKm ? "លុប" : "Delete",
      cancelText: isKm ? "បោះបង់" : "Cancel",
    });
    if (!ok) return;

    setBusyId(job.id);
    try {
      await deleteCampaignJob(c.id, job.id);
      onNotice(
        isKm
          ? `បានលុបចេញពី ${job.destinationName} រួចរាល់។`
          : `Deleted video on ${job.destinationName}.`,
      );
      await onRefresh();
    } catch (err) {
      onError(extractErrorMessage(err));
    } finally {
      setBusyId(null);
    }
  };

  const requestDeleteRemoteItem = async (item: RemoteQueueItem) => {
    const platLabel = PLATFORM_NAMES[item.platform] ?? item.platform;
    const ok = await confirmDangerAction({
      title: isKm
        ? `លុបវីដេអូចេញពី ${platLabel}?`
        : `Delete video from ${platLabel}?`,
      text: isKm
        ? `លុប "${item.title}" ចេញពី ${item.accountName} ដោយផ្ទាល់ និងដកចេញពីបញ្ជីប្រព័ន្ធ។`
        : `Permanently deletes "${item.title}" from ${item.accountName} via ${platLabel} API and removes it from this list.`,
      confirmText: isKm ? `លុបពី ${platLabel}` : `Delete from ${platLabel}`,
      cancelText: isKm ? "បោះបង់" : "Cancel",
    });
    if (!ok) return;

    setBusyId(item.id);
    try {
      if (item.source === "destination" && item.destinationId) {
        await deleteDestinationRemotePost(item.destinationId, item.remotePostId);
      } else if (item.source === "env_youtube") {
        await deleteYouTubeVideo(item.remotePostId);
      } else if (item.source === "env_facebook") {
        await deleteFacebookScheduledPost(item.remotePostId);
      }
      onNotice(
        isKm
          ? `បានលុប "${item.title}" ចេញពី ${item.accountName} រួចរាល់!`
          : `Deleted "${item.title}" from ${item.accountName}!`,
      );
      await onRefresh();
    } catch (err) {
      onError(extractErrorMessage(err));
    } finally {
      setBusyId(null);
    }
  };

  const hasFilters = filter !== "all" || platformFilter !== "all" || search.trim() !== "";
  let activePlatformLabel = PLATFORM_NAMES[platformFilter] ?? platformFilter;
  if (platformFilter === "all") {
    activePlatformLabel = isKm ? "គ្រប់បណ្តាញ" : "All Platforms";
  }

  let emptyStateText =
    "Publish a video in Compose or click Sync Platforms to pull live videos from your connected channels.";
  if (hasFilters && isKm) {
    emptyStateText = "សម្អាតតម្រង ឬពាក្យស្វែងរក ដើម្បីមើលវីដេអូទាំងអស់។";
  } else if (hasFilters) {
    emptyStateText =
      "Clear your active filter or search term to see all published and scheduled videos.";
  } else if (isKm) {
    emptyStateText = "ប្រើ Compose ដើម្បីផ្សាយវីដេអូ ឬចុច Sync Platforms ដើម្បីទាញវីដេអូពីបណ្តាញ។";
  }

  let saveLabel = isKm ? "រក្សាទុក" : "Save Changes";
  if (savingEdit) {
    saveLabel = isKm ? "កំពុងរក្សាទុក..." : "Saving...";
  }
  let updatePlatformLabel = isKm ? "អាប់ដេតលើបណ្តាញ" : "Update on Platform";
  if (savingEdit) {
    updatePlatformLabel = isKm ? "កំពុងអាប់ដេត..." : "Updating...";
  }

  return (
    <div className="space-y-4">
      <div className="grid grid-cols-2 sm:grid-cols-4 gap-2.5">
        <div className="studio-card px-3.5 py-2.5">
          <div className="text-[11px] text-[var(--studio-muted)] khmer-safe">
            {isKm ? "វីដេអូសរុប" : "Total Tracked"}
          </div>
          <div className="text-lg font-semibold font-mono tabular-nums text-[var(--studio-ink)]">
            {counts.all}
          </div>
        </div>
        <div className="studio-card px-3.5 py-2.5">
          <div className="text-[11px] text-[var(--studio-muted)] khmer-safe">
            {isKm ? "បានផ្សាយលើបណ្តាញ" : "Published Live"}
          </div>
          <div className="text-lg font-semibold font-mono tabular-nums text-[var(--studio-success-ink)]">
            {counts.published}
          </div>
        </div>
        <div className="studio-card px-3.5 py-2.5">
          <div className="text-[11px] text-[var(--studio-muted)] khmer-safe">
            {isKm ? "កំណត់ម៉ោងទុក" : "Scheduled"}
          </div>
          <div className="text-lg font-semibold font-mono tabular-nums text-[var(--studio-accent)]">
            {counts.scheduled}
          </div>
        </div>
        <div className="studio-card px-3.5 py-2.5">
          <div className="text-[11px] text-[var(--studio-muted)] khmer-safe">
            {isKm ? "ត្រូវពិនិត្យ / បរាជ័យ" : "Needs Attention"}
          </div>
          <div className="text-lg font-semibold font-mono tabular-nums text-[var(--studio-danger-ink)]">
            {counts.failed + counts.pendingApproval}
          </div>
        </div>
      </div>

      <div className="studio-card p-3 flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap items-center gap-1">
          {(
            [
              ["all", isKm ? "ទាំងអស់" : "All", counts.all],
              ["published", isKm ? "បានផ្សាយ" : "Published", counts.published],
              ["scheduled", isKm ? "កំណត់ម៉ោង" : "Scheduled", counts.scheduled],
              ["pending_approval", isKm ? "រង់ចាំអនុម័ត" : "Pending", counts.pendingApproval],
              ["failed", isKm ? "បរាជ័យ" : "Failed", counts.failed],
            ] as const
          ).map(([key, label, count]) => (
            <button
              key={key}
              type="button"
              onClick={() => setFilter(key)}
              className={`h-8 px-2.5 rounded-[3px] text-xs font-medium border transition-colors khmer-safe ${
                filter === key
                  ? "bg-[var(--studio-primary)] text-white border-[var(--studio-primary)]"
                  : "bg-white text-[var(--studio-secondary)] border-[var(--studio-border)] hover:bg-[var(--studio-surface-subtle)]"
              }`}
            >
              {label}
              <span
                className={`ml-1.5 font-mono tabular-nums ${
                  filter === key ? "text-white/75" : "text-[var(--studio-muted)]"
                }`}
              >
                {count}
              </span>
            </button>
          ))}
        </div>

        <div className="flex flex-wrap items-center gap-2 w-full sm:w-auto">
          <button
            type="button"
            onClick={() => void openPlatformPicker()}
            className="h-8 inline-flex items-center gap-1.5 px-2.5 rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-xs font-medium text-[var(--studio-ink)] khmer-safe shrink-0"
          >
            <Filter className="h-3.5 w-3.5 text-[var(--studio-muted)]" />
            {activePlatformLabel}
          </button>

          <div className="relative flex-1 sm:w-52">
            <label htmlFor="queue-search" className="sr-only">
              Search published videos
            </label>
            <Search className="h-3.5 w-3.5 text-[var(--studio-muted)] absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
            <input
              id="queue-search"
              type="search"
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder={isKm ? "ស្វែងរកចំណងជើង ឬបណ្តាញ..." : "Search title, video, or account..."}
              className="w-full h-8 pl-8 pr-7 rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-xs text-[var(--studio-ink)] placeholder:text-[var(--studio-muted)] khmer-safe"
            />
            {search && (
              <button
                type="button"
                onClick={() => setSearch("")}
                aria-label="Clear search"
                className="absolute right-2 top-1/2 -translate-y-1/2 text-[var(--studio-muted)] hover:text-[var(--studio-ink)]"
              >
                <X className="h-3.5 w-3.5" />
              </button>
            )}
          </div>

          <button
            type="button"
            onClick={() => void onRefresh()}
            disabled={loading}
            className="h-8 inline-flex items-center gap-1.5 px-3 rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-xs font-medium text-[var(--studio-ink)] disabled:opacity-50 shrink-0 khmer-safe"
          >
            <RefreshCw className={`h-3.5 w-3.5 ${loading ? "animate-spin" : ""}`} />
            {isKm ? "ស៊ីងបណ្តាញ" : "Sync Platforms"}
          </button>
        </div>
      </div>

      {loading && safeCampaigns.length === 0 && remoteItems.length === 0 ? (
        <div className="studio-card overflow-hidden">
          <ListRowsSkeleton
            rows={4}
            label={isKm ? "កំពុងទាញបញ្ជីវីដេអូ..." : "Loading published videos..."}
            detail="Campaigns, YouTube, Facebook & Connected Channels"
          />
        </div>
      ) : filtered.length === 0 && filteredRemote.length === 0 ? (
        <div className="studio-card p-10 text-center space-y-2">
          <Clock className="h-6 w-6 mx-auto text-[var(--studio-muted)]" />
          <p className="text-sm font-medium text-[var(--studio-ink)] khmer-safe">
            {isKm ? "មិនមានវីដេអូត្រូវនឹងការស្វែងរកនេះទេ" : "No videos match this view"}
          </p>
          <p className="text-xs text-[var(--studio-muted)] khmer-safe">
            {emptyStateText}
          </p>
          {hasFilters && (
            <button
              type="button"
              onClick={() => {
                setFilter("all");
                setPlatformFilter("all");
                setSearch("");
              }}
              className="mt-2 h-8 px-3 rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-xs font-medium text-[var(--studio-ink)] khmer-safe"
            >
              {isKm ? "សម្អាតតម្រង" : "Clear Filters"}
            </button>
          )}
        </div>
      ) : (
        <div className="space-y-3">
          {filtered.map((c) => {
      let effectiveCampaignStatus = c.status;
      if (c.status === "completed" && isCampaignScheduled(c)) {
        effectiveCampaignStatus = "scheduled_remote";
      } else if (c.status === "completed" && isCampaignPublished(c)) {
        effectiveCampaignStatus = "published";
      }
            const cMeta = statusMeta(effectiveCampaignStatus, isKm);
            const hasFailed = c.jobs.some((j) => j.status === "failed");
            const thumbUrl = c.projectSlug
              ? `/api/projects/${encodeURIComponent(c.projectSlug)}/thumbnail`
              : "";

            return (
              <article key={c.id} className="studio-card overflow-hidden">
                <div className="px-4 py-3 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex flex-wrap items-start justify-between gap-3">
                  <div className="flex items-start gap-3 min-w-0 flex-1">
                    {thumbUrl ? (
                      <img
                        src={thumbUrl}
                        alt=""
                        onError={(e) => {
                          e.currentTarget.style.display = "none";
                        }}
                        className="h-11 w-11 rounded-[2px] object-cover bg-[#18181B] border border-[var(--studio-border)] shrink-0"
                      />
                    ) : (
                      <div className="h-11 w-11 rounded-[2px] bg-white border border-[var(--studio-border)] flex items-center justify-center shrink-0">
                        <Film className="h-4 w-4 text-[var(--studio-muted)]" />
                      </div>
                    )}
                    <div className="min-w-0 flex-1 space-y-1">
                      <div className="flex flex-wrap items-center gap-2">
                        <h3 className="text-sm font-semibold text-[var(--studio-ink)] truncate khmer-safe">
                          {c.title || c.projectSlug}
                        </h3>
                        <span
                          className={`text-xs font-medium px-2 py-0.5 rounded-[2px] border khmer-safe ${cMeta.cls}`}
                        >
                          {cMeta.label}
                        </span>
                        {c.approvalStatus === "pending_approval" && (
                          <span className="text-xs font-medium px-2 py-0.5 rounded-[2px] border bg-[var(--studio-warning-bg)] text-[var(--studio-warning-ink)] border-[var(--studio-warning-border)] khmer-safe">
                            {isKm ? "រង់ចាំអនុម័ត" : "Awaiting Approval"}
                          </span>
                        )}
                      </div>
                      <div className="flex flex-wrap items-center gap-3 text-xs text-[var(--studio-muted)]">
                        <span className="font-mono">{c.projectSlug}</span>
                        <span className="inline-flex items-center gap-1 font-mono tabular-nums">
                          <Clock className="h-3 w-3" />
                          {formatICT(c.scheduledAt || c.createdAt)}
                        </span>
                        <span className="khmer-safe">
                          {c.jobs.length}{" "}
                          {isKm ? "បណ្តាញ" : c.jobs.length === 1 ? "channel" : "channels"}
                        </span>
                      </div>
                    </div>
                  </div>

                  <div className="flex flex-wrap items-center gap-1.5">
                    {c.approvalStatus === "pending_approval" && (
                      <button
                        type="button"
                        disabled={busyId === c.id}
                        onClick={() => void handleApprove(c)}
                        className="h-7 inline-flex items-center gap-1 px-2.5 rounded-[3px] bg-[var(--studio-success-ink)] hover:bg-[#14532D] text-white text-xs font-medium disabled:opacity-50 khmer-safe"
                      >
                        <ShieldCheck className="h-3.5 w-3.5" />
                        {isKm ? "អនុម័ត" : "Approve"}
                      </button>
                    )}
                    {hasFailed && (
                      <button
                        type="button"
                        disabled={busyId === c.id}
                        onClick={() => void handleRetry(c.id)}
                        className="h-7 inline-flex items-center gap-1 px-2.5 rounded-[3px] border border-[var(--studio-warning-border)] bg-[var(--studio-warning-bg)] text-[var(--studio-warning-ink)] text-xs font-medium disabled:opacity-50 khmer-safe"
                      >
                        <RotateCcw className="h-3 w-3" />
                        {isKm ? "សាកម្តងទៀត" : "Retry Failed"}
                      </button>
                    )}
                    {onRepostProject && c.projectSlug && (
                      <button
                        type="button"
                        onClick={() => onRepostProject(c.projectSlug)}
                        className="h-7 inline-flex items-center gap-1 px-2.5 rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] text-xs font-medium khmer-safe"
                      >
                        <Send className="h-3 w-3 text-[var(--studio-accent)]" />
                        {isKm ? "ផ្សាយបន្ត" : "Repost"}
                      </button>
                    )}
                    <button
                      type="button"
                      onClick={() => openCampaignEdit(c)}
                      className="h-7 inline-flex items-center gap-1 px-2.5 rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] text-xs font-medium khmer-safe"
                    >
                      <Pencil className="h-3 w-3" />
                      {isKm ? "កែសម្រួល" : "Edit"}
                    </button>
                    <button
                      type="button"
                      disabled={busyId === c.id}
                      onClick={() => void requestDeleteCampaign(c)}
                      className="h-7 w-7 inline-flex items-center justify-center rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-danger-bg)] hover:text-[var(--studio-danger-ink)] hover:border-[var(--studio-danger-border)] text-[var(--studio-muted)] disabled:opacity-50"
                      aria-label="Delete campaign"
                      title={isKm ? "លុបវីដេអូ" : "Delete from platforms & log"}
                    >
                      {busyId === c.id ? (
                        <Loader2 className="h-3.5 w-3.5 animate-spin" />
                      ) : (
                        <Trash2 className="h-3.5 w-3.5" />
                      )}
                    </button>
                  </div>
                </div>

                <div className="divide-y divide-[var(--studio-border)]">
                  {c.jobs.map((job) => {
                    const jMeta = statusMeta(job.status, isKm);
                    const caps = getJobCapabilities(job);
                    return (
                      <div
                        key={job.id}
                        className="px-4 py-2.5 flex flex-wrap items-center justify-between gap-2 text-xs hover:bg-[var(--studio-surface-subtle)]"
                      >
                        <div className="flex items-center gap-2.5 min-w-0 flex-1">
                          <PlatformIcon platform={job.platform} size={16} />
                          <div className="min-w-0 flex-1">
                            <div className="flex flex-wrap items-center gap-2">
                              <span className="font-medium text-[var(--studio-ink)] truncate">
                                {job.destinationName}
                              </span>
                              <span
                                className={`text-xs font-medium px-1.5 py-0.5 rounded-[2px] border khmer-safe ${jMeta.cls}`}
                              >
                                {jMeta.label}
                              </span>
                              {job.status === "publishing" && (
                                <Loader2 className="h-3.5 w-3.5 animate-spin text-[var(--studio-accent)]" />
                              )}
                              {job.status === "published" && (
                                <CheckCircle2 className="h-3.5 w-3.5 text-[var(--studio-success-ink)]" />
                              )}
                            </div>
                            {job.errorMessage &&
                              !(job.status === "published" || job.status === "scheduled_remote") && (
                                <p className="mt-1 text-xs text-[var(--studio-danger-ink)] flex items-start gap-1">
                                  <AlertCircle className="h-3.5 w-3.5 shrink-0 mt-0.5" />
                                  <span className="break-words">{job.errorMessage}</span>
                                </p>
                              )}
                          </div>
                        </div>

                        <div className="flex items-center gap-1.5 shrink-0">
                          {job.remoteUrl && (
                            <a
                              href={job.remoteUrl}
                              target="_blank"
                              rel="noreferrer"
                              className="h-7 inline-flex items-center gap-1 px-2 rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-xs text-[var(--studio-accent)] font-medium khmer-safe"
                            >
                              {isKm ? "មើល" : "View"} <ExternalLink className="h-3 w-3" />
                            </a>
                          )}
                          {job.status === "failed" && (
                            <button
                              type="button"
                              disabled={busyId === job.id}
                              onClick={() => void handleRetry(c.id, job.id)}
                              className="h-7 inline-flex items-center gap-1 px-2 rounded-[3px] border border-[var(--studio-warning-border)] bg-[var(--studio-warning-bg)] text-xs text-[var(--studio-warning-ink)] font-medium disabled:opacity-50 khmer-safe"
                            >
                              <RotateCcw className="h-3 w-3" />
                              {isKm ? "សាកទៀត" : "Retry"}
                            </button>
                          )}
                          {caps.canRefresh && (
                            <button
                              type="button"
                              disabled={busyId === job.id}
                              onClick={() => void handleRefreshJob(c.id, job)}
                              className="h-7 w-7 inline-flex items-center justify-center rounded-[3px] text-[var(--studio-muted)] hover:text-[var(--studio-accent)] hover:bg-[var(--studio-accent-soft)]"
                              aria-label="Refresh live status"
                              title={isKm ? "ពិនិត្យស្ថានភាពផ្ទាល់" : "Refresh live status"}
                            >
                              <RefreshCw
                                className={`h-3.5 w-3.5 ${busyId === job.id ? "animate-spin" : ""}`}
                              />
                            </button>
                          )}
                          {caps.canEditRemote && (
                            <button
                              type="button"
                              onClick={() => {
                                setEditingJob({ campaign: c, job });
                                setEditJobTitle(c.title);
                                setEditJobCaption(c.baseCaption);
                              }}
                              className="h-7 w-7 inline-flex items-center justify-center rounded-[3px] text-[var(--studio-muted)] hover:text-[var(--studio-accent)] hover:bg-[var(--studio-accent-soft)]"
                              aria-label="Edit live post"
                              title={isKm ? "កែសម្រួលលើបណ្តាញ" : "Edit on platform"}
                            >
                              <Pencil className="h-3.5 w-3.5" />
                            </button>
                          )}
                          {caps.canDeleteRemote && (
                            <button
                              type="button"
                              disabled={busyId === job.id}
                              onClick={() => void requestDeleteJob(c, job)}
                              className="h-7 w-7 inline-flex items-center justify-center rounded-[3px] text-[var(--studio-muted)] hover:text-[var(--studio-danger-ink)] hover:bg-[var(--studio-danger-bg)] disabled:opacity-50"
                              aria-label="Delete destination post"
                              title={isKm ? "លុបចេញពីបណ្តាញនេះ" : "Delete from this platform"}
                            >
                              {busyId === job.id ? (
                                <Loader2 className="h-3.5 w-3.5 animate-spin" />
                              ) : (
                                <Trash2 className="h-3.5 w-3.5" />
                              )}
                            </button>
                          )}
                        </div>
                      </div>
                    );
                  })}
                </div>
              </article>
            );
          })}

          {filteredRemote.length > 0 && (
            <section className="studio-card overflow-hidden">
              <div className="px-4 py-2.5 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex flex-wrap items-center justify-between gap-2">
                <span className="text-xs font-semibold text-[var(--studio-ink)] khmer-safe">
                  {isKm
                    ? `វីដេអូដែលបានផ្សាយលើបណ្តាញ (${filteredRemote.length})`
                    : `Synced Platform Videos (${filteredRemote.length})`}
                </span>
                <span className="text-xs text-[var(--studio-muted)] khmer-safe">
                  {isKm
                    ? "គ្រប់គ្រង កែសម្រួល និងលុបវីដេអូផ្ទាល់ពី YouTube, Facebook និងបណ្តាញដែលបានភ្ជាប់"
                    : "Edit, refresh, or delete live videos across all connected channels"}
                </span>
              </div>
              <div className="divide-y divide-[var(--studio-border)]">
                {filteredRemote.map((item) => {
                  const meta =
                    item.status === "scheduled"
                      ? statusMeta("scheduled_remote", isKm)
                      : statusMeta("published", isKm);
                  return (
                    <div
                      key={item.id}
                      className="px-4 py-3 flex flex-wrap items-center justify-between gap-3 text-xs hover:bg-[var(--studio-surface-subtle)]"
                    >
                      <div className="flex items-center gap-3 min-w-0 flex-1">
                        {item.thumbnailUrl ? (
                          <img
                            src={item.thumbnailUrl}
                            alt=""
                            className="h-10 w-10 rounded-[2px] object-cover bg-[#18181B] border border-[var(--studio-border)] shrink-0"
                          />
                        ) : (
                          <div className="h-10 w-10 rounded-[2px] bg-[var(--studio-surface-subtle)] border border-[var(--studio-border)] flex items-center justify-center shrink-0">
                            <PlatformIcon platform={item.platform} size={18} />
                          </div>
                        )}
                        <div className="min-w-0 flex-1 space-y-0.5">
                          <div className="flex flex-wrap items-center gap-2">
                            <span className="font-semibold text-[var(--studio-ink)] truncate khmer-safe">
                              {item.title}
                            </span>
                            <span
                              className={`text-xs font-medium px-1.5 py-0.5 rounded-[2px] border khmer-safe ${meta.cls}`}
                            >
                              {meta.label}
                            </span>
                          </div>
                          <div className="flex flex-wrap items-center gap-3 text-xs text-[var(--studio-muted)]">
                            <span className="inline-flex items-center gap-1">
                              <PlatformIcon platform={item.platform} size={13} />
                              {item.accountName}
                            </span>
                            {item.isoTime && (
                              <span className="inline-flex items-center gap-1 font-mono tabular-nums">
                                <Clock className="h-3 w-3" />
                                {formatICT(item.isoTime)}
                              </span>
                            )}
                            {typeof item.views === "number" && (
                              <span className="inline-flex items-center gap-1 font-mono tabular-nums">
                                <Eye className="h-3 w-3" />
                                {formatCompactCount(item.views)}
                              </span>
                            )}
                            {typeof item.likes === "number" && item.likes > 0 && (
                              <span className="inline-flex items-center gap-1 font-mono tabular-nums">
                                <Heart className="h-3 w-3" />
                                {formatCompactCount(item.likes)}
                              </span>
                            )}
                            {typeof item.comments === "number" && item.comments > 0 && (
                              <span className="inline-flex items-center gap-1 font-mono tabular-nums">
                                <MessageSquare className="h-3 w-3" />
                                {formatCompactCount(item.comments)}
                              </span>
                            )}
                          </div>
                        </div>
                      </div>

                      <div className="flex items-center gap-1.5 shrink-0">
                        {item.externalUrl && (
                          <a
                            href={item.externalUrl}
                            target="_blank"
                            rel="noreferrer"
                            className="h-7 inline-flex items-center gap-1 px-2.5 rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-xs text-[var(--studio-accent)] font-medium khmer-safe"
                          >
                            {isKm ? "មើល" : "View"} <ExternalLink className="h-3 w-3" />
                          </a>
                        )}
                        {item.canRefresh && item.destinationId && (
                          <button
                            type="button"
                            disabled={busyId === item.id}
                            onClick={() => void handleRefreshRemoteItem(item)}
                            className="h-7 w-7 inline-flex items-center justify-center rounded-[3px] text-[var(--studio-muted)] hover:text-[var(--studio-accent)] hover:bg-[var(--studio-accent-soft)] disabled:opacity-50"
                            aria-label="Refresh remote video status"
                            title={isKm ? "ពិនិត្យស្ថានភាពផ្ទាល់" : "Refresh live status"}
                          >
                            <RefreshCw
                              className={`h-3.5 w-3.5 ${busyId === item.id ? "animate-spin" : ""}`}
                            />
                          </button>
                        )}
                        {item.canEdit && (
                          <button
                            type="button"
                            onClick={() => {
                              setEditingRemote(item);
                              setEditRemoteTitle(item.title);
                              setEditRemoteCaption(item.caption || item.title);
                            }}
                            className="h-7 w-7 inline-flex items-center justify-center rounded-[3px] text-[var(--studio-muted)] hover:text-[var(--studio-accent)] hover:bg-[var(--studio-accent-soft)]"
                            aria-label="Edit remote video"
                            title={isKm ? "កែសម្រួលលើបណ្តាញ" : "Edit on platform"}
                          >
                            <Pencil className="h-3.5 w-3.5" />
                          </button>
                        )}
                        {item.canDelete ? (
                          <button
                            type="button"
                            disabled={busyId === item.id}
                            onClick={() => void requestDeleteRemoteItem(item)}
                            className="h-7 w-7 inline-flex items-center justify-center rounded-[3px] text-[var(--studio-muted)] hover:text-[var(--studio-danger-ink)] hover:bg-[var(--studio-danger-bg)] disabled:opacity-50"
                            aria-label="Delete remote video"
                            title={isKm ? "លុបចេញពីបណ្តាញ" : "Delete from platform"}
                          >
                            {busyId === item.id ? (
                              <Loader2 className="h-3.5 w-3.5 animate-spin" />
                            ) : (
                              <Trash2 className="h-3.5 w-3.5" />
                            )}
                          </button>
                        ) : (
                          item.capabilityNote && (
                            <span
                              title={item.capabilityNote}
                              className="text-[11px] text-[var(--studio-muted)] px-1.5"
                            >
                              {isKm ? "លុបក្នុង App" : "In-app only"}
                            </span>
                          )
                        )}
                      </div>
                    </div>
                  );
                })}
              </div>
            </section>
          )}
        </div>
      )}

      {editingCampaign && (
        <div
          className="fixed inset-0 z-50 flex items-center justify-center bg-black/45 p-4"
          role="dialog"
          aria-modal="true"
          aria-labelledby="edit-campaign-title"
        >
          <form
            onSubmit={(e) => void handleSaveCampaignEdit(e)}
            className="w-full max-w-md bg-[var(--studio-surface)] border border-[var(--studio-border-strong)] rounded-[3px] overflow-hidden"
          >
            <div className="px-4 py-3 border-b border-[var(--studio-border)] flex items-center justify-between bg-[var(--studio-surface-subtle)]">
              <h2 id="edit-campaign-title" className="text-xs font-semibold text-[var(--studio-ink)] khmer-safe">
                {isKm ? "កែសម្រួលវីដេអូ" : "Edit Video Post"}
              </h2>
              <button
                type="button"
                onClick={() => setEditingCampaign(null)}
                aria-label="Close modal"
                className="h-7 w-7 flex items-center justify-center rounded-[3px] text-[var(--studio-muted)] hover:bg-[var(--studio-border)]"
              >
                <X className="h-4 w-4" />
              </button>
            </div>
            <div className="p-4 space-y-3 text-xs">
              <label className="block">
                <span className="font-medium text-[var(--studio-secondary)] khmer-safe">
                  {isKm ? "ចំណងជើង" : "Title"}
                </span>
                <input
                  type="text"
                  maxLength={100}
                  value={editTitle}
                  onChange={(e) => setEditTitle(e.target.value)}
                  className="mt-1 w-full h-9 px-3 rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-xs text-[var(--studio-ink)] khmer-safe"
                />
              </label>
              <label className="block">
                <span className="font-medium text-[var(--studio-secondary)] khmer-safe">
                  {isKm ? "អត្ថបទ / ការពិពណ៌នា" : "Caption"}
                </span>
                <textarea
                  rows={4}
                  value={editCaption}
                  onChange={(e) => setEditCaption(e.target.value)}
                  className="mt-1 w-full px-3 py-2 rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-xs text-[var(--studio-ink)] khmer-safe"
                />
              </label>
              <label className="block">
                <span className="font-medium text-[var(--studio-secondary)] khmer-safe">
                  {isKm ? "ម៉ោងកំណត់ផ្សាយ (ICT)" : "Scheduled Time (ICT · Asia/Phnom_Penh)"}
                </span>
                <input
                  type="datetime-local"
                  value={editSchedule}
                  onChange={(e) => setEditSchedule(e.target.value)}
                  className="mt-1 w-full h-9 px-3 rounded-[3px] border border-[var(--studio-border-strong)] bg-white font-mono text-xs text-[var(--studio-ink)]"
                />
              </label>
            </div>
            <div className="px-4 py-3 border-t border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex justify-end gap-2">
              <button
                type="button"
                onClick={() => setEditingCampaign(null)}
                className="h-8 px-3 rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-xs font-medium text-[var(--studio-ink)] khmer-safe"
              >
                {isKm ? "បោះបង់" : "Cancel"}
              </button>
              <button
                type="submit"
                disabled={savingEdit}
                className="h-8 px-3.5 rounded-[3px] bg-[var(--studio-accent)] hover:bg-[var(--studio-accent-hover)] text-white text-xs font-medium disabled:opacity-50 khmer-safe"
              >
                {saveLabel}
              </button>
            </div>
          </form>
        </div>
      )}

      {editingJob && (
        <div
          className="fixed inset-0 z-50 flex items-center justify-center bg-black/45 p-4"
          role="dialog"
          aria-modal="true"
          aria-labelledby="edit-job-title"
        >
          <form
            onSubmit={(e) => void handleSaveJobEdit(e)}
            className="w-full max-w-md bg-[var(--studio-surface)] border border-[var(--studio-border-strong)] rounded-[3px] overflow-hidden"
          >
            <div className="px-4 py-3 border-b border-[var(--studio-border)] flex items-center justify-between bg-[var(--studio-surface-subtle)]">
              <div className="flex items-center gap-2">
                <PlatformIcon platform={editingJob.job.platform} size={16} />
                <h2 id="edit-job-title" className="text-xs font-semibold text-[var(--studio-ink)] khmer-safe">
                  {isKm ? "កែសម្រួលលើ " : "Edit Post on "}
                  {editingJob.job.destinationName}
                </h2>
              </div>
              <button
                type="button"
                onClick={() => setEditingJob(null)}
                aria-label="Close modal"
                className="h-7 w-7 flex items-center justify-center rounded-[3px] text-[var(--studio-muted)] hover:bg-[var(--studio-border)]"
              >
                <X className="h-4 w-4" />
              </button>
            </div>
            <div className="p-4 space-y-3 text-xs">
              {(editingJob.job.platform === "youtube" || editingJob.job.platform === "facebook") && (
                <label className="block">
                  <span className="font-medium text-[var(--studio-secondary)] khmer-safe">
                    {isKm ? "ចំណងជើង" : "Title"}
                  </span>
                  <input
                    type="text"
                    maxLength={100}
                    required={editingJob.job.platform === "youtube"}
                    value={editJobTitle}
                    onChange={(e) => setEditJobTitle(e.target.value)}
                    className="mt-1 w-full h-9 px-3 rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-xs text-[var(--studio-ink)] khmer-safe"
                  />
                </label>
              )}
              <label className="block">
                <span className="font-medium text-[var(--studio-secondary)] khmer-safe">
                  {isKm ? "ការពិពណ៌នា / Caption" : "Caption / Description"}
                </span>
                <textarea
                  rows={5}
                  value={editJobCaption}
                  onChange={(e) => setEditJobCaption(e.target.value)}
                  className="mt-1 w-full px-3 py-2 rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-xs text-[var(--studio-ink)] khmer-safe"
                />
              </label>
            </div>
            <div className="px-4 py-3 border-t border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex justify-end gap-2">
              <button
                type="button"
                onClick={() => setEditingJob(null)}
                className="h-8 px-3 rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-xs font-medium text-[var(--studio-ink)] khmer-safe"
              >
                {isKm ? "បោះបង់" : "Cancel"}
              </button>
              <button
                type="submit"
                disabled={savingEdit}
                className="h-8 px-3.5 rounded-[3px] bg-[var(--studio-accent)] hover:bg-[var(--studio-accent-hover)] text-white text-xs font-medium disabled:opacity-50 khmer-safe"
              >
                {updatePlatformLabel}
              </button>
            </div>
          </form>
        </div>
      )}

      {editingRemote && (
        <div
          className="fixed inset-0 z-50 flex items-center justify-center bg-black/45 p-4"
          role="dialog"
          aria-modal="true"
          aria-labelledby="edit-remote-title"
        >
          <form
            onSubmit={(e) => void handleSaveRemoteEdit(e)}
            className="w-full max-w-md bg-[var(--studio-surface)] border border-[var(--studio-border-strong)] rounded-[3px] overflow-hidden"
          >
            <div className="px-4 py-3 border-b border-[var(--studio-border)] flex items-center justify-between bg-[var(--studio-surface-subtle)]">
              <div className="flex items-center gap-2">
                <PlatformIcon platform={editingRemote.platform} size={16} />
                <h2 id="edit-remote-title" className="text-xs font-semibold text-[var(--studio-ink)] khmer-safe">
                  {isKm ? "កែសម្រួលវីដេអូលើ " : "Edit Video on "}
                  {editingRemote.accountName}
                </h2>
              </div>
              <button
                type="button"
                onClick={() => setEditingRemote(null)}
                aria-label="Close modal"
                className="h-7 w-7 flex items-center justify-center rounded-[3px] text-[var(--studio-muted)] hover:bg-[var(--studio-border)]"
              >
                <X className="h-4 w-4" />
              </button>
            </div>
            <div className="p-4 space-y-3 text-xs">
              {(editingRemote.platform === "youtube" || editingRemote.platform === "facebook") && (
                <label className="block">
                  <span className="font-medium text-[var(--studio-secondary)] khmer-safe">
                    {isKm ? "ចំណងជើង" : "Title"}
                  </span>
                  <input
                    type="text"
                    maxLength={100}
                    required={editingRemote.platform === "youtube"}
                    value={editRemoteTitle}
                    onChange={(e) => setEditRemoteTitle(e.target.value)}
                    className="mt-1 w-full h-9 px-3 rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-xs text-[var(--studio-ink)] khmer-safe"
                  />
                </label>
              )}
              <label className="block">
                <span className="font-medium text-[var(--studio-secondary)] khmer-safe">
                  {isKm ? "ការពិពណ៌នា / Caption" : "Caption / Description"}
                </span>
                <textarea
                  rows={5}
                  value={editRemoteCaption}
                  onChange={(e) => setEditRemoteCaption(e.target.value)}
                  className="mt-1 w-full px-3 py-2 rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-xs text-[var(--studio-ink)] khmer-safe"
                />
              </label>
            </div>
            <div className="px-4 py-3 border-t border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex justify-end gap-2">
              <button
                type="button"
                onClick={() => setEditingRemote(null)}
                className="h-8 px-3 rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-xs font-medium text-[var(--studio-ink)] khmer-safe"
              >
                {isKm ? "បោះបង់" : "Cancel"}
              </button>
              <button
                type="submit"
                disabled={savingEdit}
                className="h-8 px-3.5 rounded-[3px] bg-[var(--studio-accent)] hover:bg-[var(--studio-accent-hover)] text-white text-xs font-medium disabled:opacity-50 khmer-safe"
              >
                {updatePlatformLabel}
              </button>
            </div>
          </form>
        </div>
      )}
    </div>
  );
};
