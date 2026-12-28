import React, { useCallback, useEffect, useMemo, useState } from "react";
import { useNavigate } from "react-router-dom";
import {
  ArrowRight,
  Bot,
  CalendarClock,
  Check,
  CheckCircle2,
  ChevronDown,
  ChevronRight,
  Clapperboard,
  Clock,
  Globe,
  Loader2,
  Newspaper,
  OctagonAlert,
  Pause,
  Play,
  Plus,
  RefreshCw,
  Save,
  Search,
  ShieldCheck,
  SlidersHorizontal,
  Sparkles,
  Terminal,
  XCircle,
} from "lucide-react";
import {
  emergencyStopAutomation,
  getAutoGenStatus,
  getAutomationState,
  listDestinationGroups,
  listDestinations,
  pauseAutomation,
  researchCambodiaTopics,
  resumeAutomation,
  runAutoGenNow,
  saveAutomationConfig,
  type AutoGenLiveState,
  type AutomationConfig,
  type AutomationRun,
  type DestinationGroup,
  type ResearchTopicIdea,
  type SocialDestination,
} from "../../shared/api/hub";
import {
  getGeminiAuthStatus,
  type GeminiAuthStatus,
} from "../gemini-auth/api";
import { AutomationPageSkeleton } from "../../shared/components/PageLoader";
import { FriendlyErrorBanner } from "../../shared/components/FriendlyErrorBanner";
import { PlatformIcon } from "../../shared/components/PlatformIcon";
import { useI18n } from "../../shared/i18n/I18nContext";

interface ScheduleOption {
  id: AutomationConfig["preset"];
  labelEn: string;
  labelKm: string;
  descEn: string;
  descKm: string;
  times: string[];
  dailyTarget: number;
}

const SCHEDULE_OPTIONS: ScheduleOption[] = [
  {
    id: "one_per_day",
    labelEn: "1 Video / Day",
    labelKm: "១ វីដេអូ / ថ្ងៃ",
    descEn: "Every evening at 7:30 PM ICT",
    descKm: "រៀងរាល់ល្ងាច ម៉ោង 7:30 PM",
    times: ["19:30"],
    dailyTarget: 1,
  },
  {
    id: "two_per_day",
    labelEn: "2 Videos / Day",
    labelKm: "២ វីដេអូ / ថ្ងៃ",
    descEn: "Lunch (12:00 PM) + Evening (7:30 PM)",
    descKm: "ថ្ងៃត្រង់ (12:00 PM) + ល្ងាច (7:30 PM)",
    times: ["12:00", "19:30"],
    dailyTarget: 2,
  },
  {
    id: "weekdays_only",
    labelEn: "Weekdays Only",
    labelKm: "ច័ន្ទ – សុក្រ",
    descEn: "Mon–Fri at 7:30 PM ICT",
    descKm: "ថ្ងៃច័ន្ទដល់សុក្រ ម៉ោង 7:30 PM",
    times: ["19:30"],
    dailyTarget: 1,
  },
  {
    id: "weekends_only",
    labelEn: "Weekends Only",
    labelKm: "សៅរ៍ – អាទិត្យ",
    descEn: "Sat–Sun at 10:30 AM & 7:30 PM",
    descKm: "សៅរ៍–អាទិត្យ ម៉ោង 10:30 AM និង 7:30 PM",
    times: ["10:30", "19:30"],
    dailyTarget: 2,
  },
];

const QUICK_NICHES = [
  "Khmer tech, AI tools & productivity tips",
  "Khmer coding comedy & developer life",
  "Cambodia digital safety, Telegram & Facebook tips",
];

const NEWS_TOPIC_PRESETS = [
  "Cambodia breaking news, AI & tech updates today",
  "Global AI, software & gadget news for Cambodia",
  "Cambodia business, economy, KHQR & startup news",
  "World trending & viral daily news in Khmer",
];

const AUTO_GEN_STYLES = [
  { id: "AI recommendation", label: "AI Recommendation (Best for Topic)" },
  { id: "stickman", label: "#1 Story Stick-Cartoon" },
  { id: "2d-story", label: "#2 2D Story / Paper Cutout" },
  { id: "pixar-3d", label: "#3 3D Pixar Story" },
  { id: "coding-tutorial", label: "#4 Coding / UI-UX / AI News" },
  { id: "chibi-story", label: "#7 Chibi Story 2D" },
  { id: "cartoon-3d-world", label: "#9 2D Card-in-3D World" },
];

function formatICT(iso?: string): string {
  if (!iso) return "";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleString("en-US", {
    timeZone: "Asia/Phnom_Penh",
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
}

function formatSlotTime(hhmm: string): string {
  const parts = hhmm.split(":");
  if (parts.length !== 2) return hhmm;
  const h = Number(parts[0]);
  const m = parts[1];
  if (Number.isNaN(h)) return hhmm;
  const suffix = h >= 12 ? "PM" : "AM";
  const h12 = h % 12 === 0 ? 12 : h % 12;
  return `${h12}:${m} ${suffix}`;
}

export const AutomationPage: React.FC = () => {
  const navigate = useNavigate();
  const { lang, t } = useI18n();
  const [config, setConfig] = useState<AutomationConfig | null>(null);
  const [savedSnapshot, setSavedSnapshot] = useState<string>("");
  const [runs, setRuns] = useState<AutomationRun[]>([]);
  const [groups, setGroups] = useState<DestinationGroup[]>([]);
  const [destinations, setDestinations] = useState<SocialDestination[]>([]);
  const [live, setLive] = useState<AutoGenLiveState | null>(null);
  const [jobLog, setJobLog] = useState("");
  const [activeTab, setActiveTab] = useState<"overview" | "news">("overview");
  const [geminiStatus, setGeminiStatus] = useState<GeminiAuthStatus | null>(null);
  const [testingNews, setTestingNews] = useState(false);
  const [newsPreview, setNewsPreview] = useState<ResearchTopicIdea[]>([]);
  const [newsSource, setNewsSource] = useState("");

  const [advancedOpen, setAdvancedOpen] = useState(false);
  const [logsOpen, setLogsOpen] = useState(false);
  const [showTerminal, setShowTerminal] = useState(false);

  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [toggling, setToggling] = useState(false);
  const [triggering, setTriggering] = useState(false);
  const [stoppingEmergency, setStoppingEmergency] = useState(false);
  const [confirmEmergencyStop, setConfirmEmergencyStop] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);
  const [historyFilter, setHistoryFilter] = useState<
    "all" | "auto_video" | "completed" | "failed" | "research"
  >("all");

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const [state, groupList, destList, gemAuth] = await Promise.all([
        getAutomationState(),
        listDestinationGroups(),
        listDestinations().catch(() => [] as SocialDestination[]),
        getGeminiAuthStatus().catch(() => null),
      ]);
      setConfig(state.config);
      setSavedSnapshot(JSON.stringify(state.config));
      setRuns(state.runs ?? []);
      setGroups(groupList);
      setDestinations(destList);
      setLive(state.autoGenLive ?? null);
      setGeminiStatus(gemAuth);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Failed to load automation state.",
      );
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  useEffect(() => {
    if (!live?.running) return;
    const id = window.setInterval(async () => {
      try {
        const res = await getAutoGenStatus();
        setLive(res.live);
        setJobLog(res.jobLog);
        if (!res.live.running) {
          void load();
        }
      } catch {
        return;
      }
    }, 4000);
    return () => window.clearInterval(id);
  }, [live?.running, load]);

  const showNotice = (msg: string) => {
    setNotice(msg);
    window.setTimeout(() => setNotice(null), 4000);
  };

  const hasUnsavedChanges = useMemo(() => {
    if (!config || !savedSnapshot) return false;
    return JSON.stringify(config) !== savedSnapshot;
  }, [config, savedSnapshot]);

  const connectedDestinations = useMemo(
    () =>
      destinations.filter(
        (d) =>
          d.enabled && d.status !== "needs_reconnect" && d.status !== "error",
      ),
    [destinations],
  );

  const youtubeDestinations = useMemo(
    () => connectedDestinations.filter((d) => d.platform === "youtube"),
    [connectedDestinations],
  );

  const facebookDestinations = useMemo(
    () => connectedDestinations.filter((d) => d.platform === "facebook"),
    [connectedDestinations],
  );

  const otherDestinations = useMemo(
    () =>
      connectedDestinations.filter(
        (d) => d.platform !== "youtube" && d.platform !== "facebook",
      ),
    [connectedDestinations],
  );

  const selectedDestSet = useMemo(
    () => new Set(config?.defaultDestinationIds ?? []),
    [config?.defaultDestinationIds],
  );

  const activeGeminiAccount = useMemo(
    () =>
      geminiStatus?.accounts?.find(
        (a) => a.isActive && (a.status === "healthy" || a.status === "expiring"),
      ) ??
      geminiStatus?.accounts?.find(
        (a) => a.status === "healthy" || a.status === "expiring",
      ) ??
      null,
    [geminiStatus],
  );

  const toggleDestinationId = (destId: string) => {
    if (!config) return;
    const current = new Set(config.defaultDestinationIds ?? []);
    if (current.has(destId)) {
      current.delete(destId);
    } else {
      current.add(destId);
    }
    setConfig({
      ...config,
      defaultDestinationIds: Array.from(current),
    });
  };

  const togglePlatformDestinations = (
    items: SocialDestination[],
    selectAll: boolean,
  ) => {
    if (!config) return;
    const current = new Set(config.defaultDestinationIds ?? []);
    for (const item of items) {
      if (selectAll) {
        current.add(item.id);
      } else {
        current.delete(item.id);
      }
    }
    setConfig({
      ...config,
      defaultDestinationIds: Array.from(current),
    });
  };

  const handleRunNewsAndPostNow = async () => {
    if (!config || triggering || live?.running) return;
    setTriggering(true);
    setError(null);
    try {
      // Save latest news topics + checked YouTube/Facebook destinations before running
      const saved = await saveAutomationConfig({
        ...config,
        newsResearchEnabled: true,
        autoGenScheduleAfter: true,
      });
      setConfig(saved);
      setSavedSnapshot(JSON.stringify(saved));
      const res = await runAutoGenNow({
        niche: saved.newsResearchTopics || saved.autoGenNiche,
        style: saved.autoGenStyle,
      });
      setLive(res.live);
      setShowTerminal(true);
      setActiveTab("overview");
      showNotice(
        lang === "km"
          ? "កំពុងស្រាវជ្រាវព័ត៌មាន បង្កើតវីដេអូ និងបង្ហោះទៅបណ្តាញដែលបានធីក..."
          : "Started: Research News → Create Video → Post to checked channels!",
      );
    } catch (err) {
      setError(
        err instanceof Error
          ? err.message
          : "Could not start News Research & Post.",
      );
    } finally {
      setTriggering(false);
    }
  };

  const updateSlotTime = (index: number, value: string) => {
    if (!config) return;
    const next = [...config.times];
    next[index] = value;
    setConfig({ ...config, times: next });
  };

  const addSlotTime = () => {
    if (!config || config.times.length >= 4) return;
    setConfig({ ...config, times: [...config.times, "12:00"] });
  };

  const removeSlotTime = (index: number) => {
    if (!config || config.times.length <= 1) return;
    setConfig({ ...config, times: config.times.filter((_, i) => i !== index) });
  };

  const handleTestNewsResearch = async () => {
    if (!config || testingNews) return;
    setTestingNews(true);
    setError(null);
    try {
      const query =
        config.newsResearchTopics?.trim() ||
        "Cambodia breaking news, AI & tech updates today";
      const res = await researchCambodiaTopics(query, {
        newsMode: true,
        useGeminiWeb: config.newsUseGeminiWeb ?? true,
      });
      setNewsPreview(res.ideas ?? []);
      setNewsSource(res.source || "Gemini Web Auth");
      showNotice(
        lang === "km"
          ? `រកឃើញព័ត៌មានថ្មីៗ ${res.ideas?.length ?? 0} រឿង!`
          : `Found ${res.ideas?.length ?? 0} fresh news ideas via ${res.source}!`,
      );
    } catch (err) {
      setError(
        err instanceof Error
          ? err.message
          : "Failed to run Auto News Research.",
      );
    } finally {
      setTestingNews(false);
    }
  };

  const applyScheduleOption = (opt: ScheduleOption) => {
    if (!config) return;
    setConfig({
      ...config,
      preset: opt.id,
      times: opt.times,
      autoGenDailyTarget: opt.dailyTarget,
      timezone: "Asia/Phnom_Penh",
    });
  };

  const handleSave = async () => {
    if (!config) return;
    setSaving(true);
    setError(null);
    try {
      const saved = await saveAutomationConfig(config);
      setConfig(saved);
      setSavedSnapshot(JSON.stringify(saved));
      showNotice(
        lang === "km"
          ? "បានរក្សាទុកការកំណត់ស្វ័យប្រវត្តិរួចរាល់!"
          : "Autopilot settings saved!",
      );
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Failed to save automation settings.",
      );
    } finally {
      setSaving(false);
    }
  };

  const handleToggleEnabled = async () => {
    if (!config) return;
    setToggling(true);
    setError(null);
    try {
      const updated = config.enabled
        ? await pauseAutomation()
        : await resumeAutomation();
      setConfig(updated);
      setSavedSnapshot(JSON.stringify(updated));
      showNotice(
        updated.enabled
          ? lang === "km"
            ? "បានបើកដំណើរការស្វ័យប្រវត្តិ!"
            : "Autopilot is now ON."
          : lang === "km"
            ? "បានផ្អាកស្វ័យប្រវត្តិសិន។"
            : "Autopilot is now Paused.",
      );
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Could not update Autopilot status.",
      );
    } finally {
      setToggling(false);
    }
  };

  const handleRunAutoGenNow = async () => {
    if (!config || triggering || live?.running) return;
    setTriggering(true);
    setError(null);
    try {
      const res = await runAutoGenNow({
        niche: config.autoGenNiche,
        style: config.autoGenStyle,
      });
      setLive(res.live);
      setShowTerminal(true);
      showNotice(
        lang === "km"
          ? "កំពុងចាប់ផ្តើមបង្កើតវីដេអូសាកល្បង ១..."
          : "Started creating 1 video now: Research → Render MP4 → Schedule.",
      );
    } catch (err) {
      setError(
        err instanceof Error
          ? err.message
          : "Could not start video generation.",
      );
    } finally {
      setTriggering(false);
    }
  };

  const handleEmergencyStop = async () => {
    setStoppingEmergency(true);
    setError(null);
    try {
      const res = await emergencyStopAutomation();
      setConfig(res.config);
      setSavedSnapshot(JSON.stringify(res.config));
      setConfirmEmergencyStop(false);
      showNotice(res.detail);
      void load();
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Emergency stop request failed.",
      );
    } finally {
      setStoppingEmergency(false);
    }
  };

  const filteredRuns = useMemo(() => {
    return runs.filter((r) => {
      if (historyFilter === "auto_video") return r.runType === "auto_video_gen";
      if (historyFilter === "completed") {
        return r.status === "completed" || r.status === "ok";
      }
      if (historyFilter === "failed") {
        return r.status !== "completed" && r.status !== "ok";
      }
      if (historyFilter === "research") {
        return r.runType.toLowerCase().includes("research");
      }
      return true;
    });
  }, [runs, historyFilter]);

  const planSummary = useMemo(() => {
    if (!config) return "";
    const styleObj = AUTO_GEN_STYLES.find((s) => s.id === config.autoGenStyle);
    const styleName = styleObj ? styleObj.label : config.autoGenStyle || "AI Recommendation";
    const dailyCount = config.autoGenDailyTarget || 1;
    const formatName = config.autoGenFormat || "9:16";
    const slotText =
      config.times.length > 0
        ? config.times.map(formatSlotTime).join(" & ")
        : "7:30 PM";
    const channelCount = connectedDestinations.length;

    if (lang === "km") {
      const createPart = config.autoGenEnabled
        ? `បង្កើតវីដេអូ ${formatName} ចំនួន ${dailyCount}/ថ្ងៃ (${styleName})`
        : "ប្រើវីដេអូដែលអ្នកបង្កើតដោយខ្លួនឯង";
      const channelPart =
        channelCount > 0
          ? `បង្ហោះទៅ ${channelCount} ឆានែល ម៉ោង ${slotText} ICT`
          : `កំណត់ម៉ោង ${slotText} ICT (មិនទាន់ភ្ជាប់ឆានែល)`;
      const approvalPart = config.requireApproval
        ? "ហើយរង់ចាំការយល់ព្រមពីអ្នកមុនបង្ហោះ។"
        : "ហើយបង្ហោះដោយស្វ័យប្រវត្តិពេញលេញ។";
      return `${createPart} · ${channelPart} · ${approvalPart}`;
    }

    const createPart = config.autoGenEnabled
      ? `Creates ${dailyCount} Khmer ${formatName} video${dailyCount > 1 ? "s" : ""}/day (${styleName})`
      : "Schedules your manually created videos";
    const channelPart =
      channelCount > 0
        ? `posts to ${channelCount} connected channel${channelCount > 1 ? "s" : ""} at ${slotText} ICT`
        : `at ${slotText} ICT (connect a channel to publish)`;
    const approvalPart = config.requireApproval
      ? "and asks for your approval first."
      : "and publishes automatically.";
    return `${createPart}, ${channelPart}, ${approvalPart}`;
  }, [config, connectedDestinations.length, lang]);

  return (
    <div className="space-y-5 pb-10">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold tracking-tight text-[var(--studio-ink)] flex items-center gap-2 khmer-safe">
            <Bot className="h-5 w-5 text-[var(--studio-primary)] shrink-0" />
            {t("auto.title")}
          </h1>
          <p className="text-xs text-[var(--studio-muted)] mt-1 khmer-safe">
            {t("auto.subtitle")}
          </p>
        </div>

        <button
          type="button"
          onClick={() => void load()}
          disabled={loading}
          className="h-8 inline-flex items-center gap-1.5 px-3 rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-xs font-medium text-[var(--studio-ink)] disabled:opacity-50"
        >
          <RefreshCw className={`h-3.5 w-3.5 ${loading ? "animate-spin" : ""}`} />
          <span className="khmer-safe">{t("common.refresh")}</span>
        </button>
      </div>

      {error && (
        <FriendlyErrorBanner
          rawError={error}
          onRetry={() => void load()}
        />
      )}

      {notice && (
        <div className="flex items-center gap-2 px-4 py-2.5 rounded-[3px] bg-[var(--studio-success-bg)] border border-[var(--studio-success-border)] text-xs font-medium text-[var(--studio-success-ink)] khmer-safe">
          <CheckCircle2 className="h-4 w-4 shrink-0" />
          <span>{notice}</span>
        </div>
      )}

      {loading || !config ? (
        <AutomationPageSkeleton />
      ) : (
        <>
          {/* Autopilot Setup Menu */}
          <div className="flex flex-wrap items-center gap-2 border-b border-[var(--studio-border)] pb-3">
            <button
              type="button"
              onClick={() => setActiveTab("overview")}
              className={`h-9 inline-flex items-center gap-2 px-3.5 rounded-[3px] text-xs font-semibold border transition-colors ${
                activeTab === "overview"
                  ? "bg-[var(--studio-primary)] border-[var(--studio-primary)] text-white"
                  : "bg-white border-[var(--studio-border-strong)] text-[var(--studio-ink)] hover:bg-[var(--studio-surface-subtle)]"
              }`}
            >
              <CalendarClock className="h-3.5 w-3.5" />
              <span className="khmer-safe">{t("auto.menuOverview")}</span>
            </button>

            <button
              type="button"
              onClick={() => setActiveTab("news")}
              className={`h-9 inline-flex items-center gap-2 px-3.5 rounded-[3px] text-xs font-semibold border transition-colors ${
                activeTab === "news"
                  ? "bg-[var(--studio-primary)] border-[var(--studio-primary)] text-white"
                  : "bg-white border-[var(--studio-border-strong)] text-[var(--studio-ink)] hover:bg-[var(--studio-surface-subtle)]"
              }`}
            >
              <Newspaper className="h-3.5 w-3.5" />
              <span className="khmer-safe">{t("auto.menuNews")}</span>
              {config.newsResearchEnabled && (
                <span
                  className={`px-1.5 py-0.5 rounded-[2px] text-[10px] font-semibold ${
                    activeTab === "news"
                      ? "bg-white/20 text-white"
                      : "bg-[#DCFCE7] text-[#15803D]"
                  }`}
                >
                  ON
                </span>
              )}
            </button>
          </div>

          {activeTab === "news" && (
            <section className="studio-card overflow-hidden">
              <div className="px-5 py-3.5 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex flex-wrap items-center justify-between gap-3">
                <div className="flex items-start gap-3">
                  <span className="h-6 w-6 rounded-[3px] bg-[var(--studio-primary)] text-white flex items-center justify-center shrink-0 mt-0.5">
                    <Newspaper className="h-3.5 w-3.5" />
                  </span>
                  <div>
                    <h2 className="text-sm font-semibold text-[var(--studio-ink)] khmer-safe">
                      {t("auto.newsTitle")}
                    </h2>
                    <p className="text-xs text-[var(--studio-muted)] mt-0.5 khmer-safe">
                      {t("auto.newsDesc")}
                    </p>
                  </div>
                </div>
              </div>

              <div className="p-5 space-y-5 text-xs">
                {/* Gemini Auth Web Session Status Banner */}
                <div
                  className={`p-3.5 rounded-[3px] border flex flex-wrap items-center justify-between gap-3 ${
                    activeGeminiAccount
                      ? "bg-[#F0FDF4] border-[#BBF7D0]"
                      : "bg-[#FFFBEB] border-[#FDE68A]"
                  }`}
                >
                  <div className="flex items-center gap-2.5">
                    <Globe
                      className={`h-4 w-4 shrink-0 ${
                        activeGeminiAccount ? "text-[#16A34A]" : "text-[#D97706]"
                      }`}
                    />
                    <div>
                      <div className="font-semibold text-[var(--studio-ink)] khmer-safe">
                        {activeGeminiAccount
                          ? t("auto.newsGeminiConnected")
                          : t("auto.newsGeminiDisconnected")}
                      </div>
                      <div className="text-[11px] text-[var(--studio-secondary)]">
                        {activeGeminiAccount
                          ? `${activeGeminiAccount.label || activeGeminiAccount.email}${
                              activeGeminiAccount.activeModel
                                ? ` · ${activeGeminiAccount.activeModel}`
                                : ""
                            }`
                          : "Sign in to Gemini Web Auth to research live daily news without API fees."}
                      </div>
                    </div>
                  </div>
                  <button
                    type="button"
                    onClick={() => navigate("/gemini-auth")}
                    className="h-8 inline-flex items-center gap-1.5 px-3 rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-xs font-medium text-[var(--studio-ink)]"
                  >
                    <span className="khmer-safe">{t("auto.newsOpenGeminiAuth")}</span>
                    <ArrowRight className="h-3 w-3" />
                  </button>
                </div>

                {/* Enable Auto News Research + Use Gemini Web Session */}
                <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
                  <label className="flex items-start justify-between gap-3 p-3.5 rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]/50 cursor-pointer">
                    <div className="space-y-0.5">
                      <div className="font-semibold text-[var(--studio-ink)] khmer-safe">
                        {t("auto.newsEnableLabel")}
                      </div>
                      <div className="text-[11px] text-[var(--studio-muted)] khmer-safe">
                        {t("auto.newsEnableHint")}
                      </div>
                    </div>
                    <input
                      type="checkbox"
                      checked={Boolean(config.newsResearchEnabled)}
                      onChange={(e) =>
                        setConfig({
                          ...config,
                          newsResearchEnabled: e.target.checked,
                        })
                      }
                      className="h-4 w-4 mt-0.5 rounded border-[var(--studio-border-strong)] accent-[var(--studio-primary)] shrink-0"
                    />
                  </label>

                  <label className="flex items-start justify-between gap-3 p-3.5 rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]/50 cursor-pointer">
                    <div className="space-y-0.5">
                      <div className="font-semibold text-[var(--studio-ink)] khmer-safe">
                        {t("auto.newsUseWebLabel")}
                      </div>
                      <div className="text-[11px] text-[var(--studio-muted)] khmer-safe">
                        {t("auto.newsUseWebHint")}
                      </div>
                    </div>
                    <input
                      type="checkbox"
                      checked={config.newsUseGeminiWeb ?? true}
                      onChange={(e) =>
                        setConfig({
                          ...config,
                          newsUseGeminiWeb: e.target.checked,
                        })
                      }
                      className="h-4 w-4 mt-0.5 rounded border-[var(--studio-border-strong)] accent-[var(--studio-primary)] shrink-0"
                    />
                  </label>
                </div>

                {/* News Topics Input + Quick Presets */}
                <div className="space-y-2">
                  <label className="block space-y-1">
                    <span className="font-medium text-[var(--studio-secondary)] khmer-safe">
                      {t("auto.newsTopicsLabel")}
                    </span>
                    <input
                      type="text"
                      value={config.newsResearchTopics || ""}
                      onChange={(e) =>
                        setConfig({
                          ...config,
                          newsResearchTopics: e.target.value,
                        })
                      }
                      placeholder={t("auto.newsTopicsPlaceholder")}
                      className="w-full h-9 px-3 rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-xs text-[var(--studio-ink)] focus:outline-none focus:border-[var(--studio-primary)]"
                    />
                  </label>

                  <div className="flex flex-wrap gap-1.5">
                    {NEWS_TOPIC_PRESETS.map((preset) => (
                      <button
                        key={preset}
                        type="button"
                        onClick={() =>
                          setConfig({ ...config, newsResearchTopics: preset })
                        }
                        className={`h-7 px-2.5 rounded-[3px] border text-[11px] transition-colors ${
                          config.newsResearchTopics === preset
                            ? "bg-[var(--studio-indigo-soft)] border-[var(--studio-indigo-border)] text-[var(--studio-indigo-ink)] font-medium"
                            : "bg-white border-[var(--studio-border)] text-[var(--studio-secondary)] hover:bg-[var(--studio-surface-subtle)]"
                        }`}
                      >
                        + {preset}
                      </button>
                    ))}
                  </div>
                </div>

                {/* Checkboxes: Post to YouTube Channels & Facebook Pages */}
                <div className="space-y-3 pt-4 border-t border-[var(--studio-border)]">
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <div>
                      <div className="font-semibold text-[var(--studio-ink)] khmer-safe">
                        {t("auto.channelsLabel")} (
                        {selectedDestSet.size > 0
                          ? `${selectedDestSet.size} ${t("auto.selectedCount")}`
                          : t("auto.allEnabledFallback")}
                        )
                      </div>
                      <p className="text-[11px] text-[var(--studio-muted)] mt-0.5 khmer-safe">
                        {t("auto.destCheckHint")}
                      </p>
                    </div>
                    <button
                      type="button"
                      onClick={() => navigate("/accounts")}
                      className="text-xs font-medium text-[var(--studio-primary)] hover:underline khmer-safe"
                    >
                      {t("auto.manageChannels")} →
                    </button>
                  </div>

                  {connectedDestinations.length === 0 ? (
                    <div className="p-4 rounded-[3px] border border-dashed border-[var(--studio-border-strong)] bg-[var(--studio-surface-subtle)] flex flex-wrap items-center justify-between gap-3">
                      <div>
                        <div className="font-semibold text-[var(--studio-ink)] khmer-safe">
                          {t("auto.noChannelsTitle")}
                        </div>
                        <p className="text-[11px] text-[var(--studio-muted)] mt-0.5 khmer-safe">
                          {t("auto.noChannelsDesc")}
                        </p>
                      </div>
                      <button
                        type="button"
                        onClick={() => navigate("/accounts")}
                        className="h-8 inline-flex items-center gap-1.5 px-3 rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white text-xs font-medium"
                      >
                        <Plus className="h-3.5 w-3.5" />
                        <span className="khmer-safe">{t("auto.connectChannel")}</span>
                      </button>
                    </div>
                  ) : (
                    <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
                      {/* YouTube Channels Checkboxes */}
                      <div className="p-3.5 rounded-[3px] border border-[var(--studio-border)] bg-white space-y-2.5">
                        <div className="flex items-center justify-between gap-2">
                          <span className="font-semibold text-[var(--studio-ink)] inline-flex items-center gap-1.5 khmer-safe">
                            <PlatformIcon platform="youtube" size={14} />
                            {t("auto.youtubeChannels")} ({youtubeDestinations.length})
                          </span>
                          {youtubeDestinations.length > 0 && (
                            <div className="flex items-center gap-2 text-[11px]">
                              <button
                                type="button"
                                onClick={() =>
                                  togglePlatformDestinations(youtubeDestinations, true)
                                }
                                className="text-[var(--studio-primary)] hover:underline"
                              >
                                {t("auto.selectAll")}
                              </button>
                              <button
                                type="button"
                                onClick={() =>
                                  togglePlatformDestinations(youtubeDestinations, false)
                                }
                                className="text-[var(--studio-muted)] hover:underline"
                              >
                                {t("auto.clearAll")}
                              </button>
                            </div>
                          )}
                        </div>
                        {youtubeDestinations.length === 0 ? (
                          <div className="text-[11px] text-[var(--studio-muted)]">
                            No YouTube channel connected yet.
                          </div>
                        ) : (
                          <div className="space-y-1.5">
                            {youtubeDestinations.map((dest) => {
                              const checked = selectedDestSet.has(dest.id);
                              return (
                                <label
                                  key={dest.id}
                                  className={`flex items-center justify-between gap-2 px-2.5 py-2 rounded-[3px] border cursor-pointer transition-colors ${
                                    checked
                                      ? "bg-[var(--studio-indigo-soft)] border-[var(--studio-primary)]"
                                      : "bg-[var(--studio-surface-subtle)]/40 border-[var(--studio-border)] hover:bg-[var(--studio-surface-subtle)]"
                                  }`}
                                >
                                  <span className="flex items-center gap-2 min-w-0">
                                    <input
                                      type="checkbox"
                                      checked={checked}
                                      onChange={() => toggleDestinationId(dest.id)}
                                      className="h-3.5 w-3.5 rounded accent-[var(--studio-primary)] shrink-0"
                                    />
                                    <span className="font-medium text-[var(--studio-ink)] truncate">
                                      {dest.name}
                                    </span>
                                  </span>
                                  {dest.handle && (
                                    <span className="text-[11px] text-[var(--studio-muted)] truncate">
                                      {dest.handle}
                                    </span>
                                  )}
                                </label>
                              );
                            })}
                          </div>
                        )}
                      </div>

                      {/* Facebook Pages Checkboxes */}
                      <div className="p-3.5 rounded-[3px] border border-[var(--studio-border)] bg-white space-y-2.5">
                        <div className="flex items-center justify-between gap-2">
                          <span className="font-semibold text-[var(--studio-ink)] inline-flex items-center gap-1.5 khmer-safe">
                            <PlatformIcon platform="facebook" size={14} />
                            {t("auto.facebookPages")} ({facebookDestinations.length})
                          </span>
                          {facebookDestinations.length > 0 && (
                            <div className="flex items-center gap-2 text-[11px]">
                              <button
                                type="button"
                                onClick={() =>
                                  togglePlatformDestinations(facebookDestinations, true)
                                }
                                className="text-[var(--studio-primary)] hover:underline"
                              >
                                {t("auto.selectAll")}
                              </button>
                              <button
                                type="button"
                                onClick={() =>
                                  togglePlatformDestinations(facebookDestinations, false)
                                }
                                className="text-[var(--studio-muted)] hover:underline"
                              >
                                {t("auto.clearAll")}
                              </button>
                            </div>
                          )}
                        </div>
                        {facebookDestinations.length === 0 ? (
                          <div className="text-[11px] text-[var(--studio-muted)]">
                            No Facebook page connected yet.
                          </div>
                        ) : (
                          <div className="space-y-1.5">
                            {facebookDestinations.map((dest) => {
                              const checked = selectedDestSet.has(dest.id);
                              return (
                                <label
                                  key={dest.id}
                                  className={`flex items-center justify-between gap-2 px-2.5 py-2 rounded-[3px] border cursor-pointer transition-colors ${
                                    checked
                                      ? "bg-[var(--studio-indigo-soft)] border-[var(--studio-primary)]"
                                      : "bg-[var(--studio-surface-subtle)]/40 border-[var(--studio-border)] hover:bg-[var(--studio-surface-subtle)]"
                                  }`}
                                >
                                  <span className="flex items-center gap-2 min-w-0">
                                    <input
                                      type="checkbox"
                                      checked={checked}
                                      onChange={() => toggleDestinationId(dest.id)}
                                      className="h-3.5 w-3.5 rounded accent-[var(--studio-primary)] shrink-0"
                                    />
                                    <span className="font-medium text-[var(--studio-ink)] truncate">
                                      {dest.name}
                                    </span>
                                  </span>
                                  {dest.handle && (
                                    <span className="text-[11px] text-[var(--studio-muted)] truncate">
                                      {dest.handle}
                                    </span>
                                  )}
                                </label>
                              );
                            })}
                          </div>
                        )}
                      </div>

                      {otherDestinations.length > 0 && (
                        <div className="md:col-span-2 p-3.5 rounded-[3px] border border-[var(--studio-border)] bg-white space-y-2">
                          <div className="font-semibold text-[var(--studio-ink)] khmer-safe">
                            {t("auto.otherChannels")} ({otherDestinations.length})
                          </div>
                          <div className="flex flex-wrap gap-2">
                            {otherDestinations.map((dest) => {
                              const checked = selectedDestSet.has(dest.id);
                              return (
                                <label
                                  key={dest.id}
                                  className={`h-8 inline-flex items-center gap-2 px-3 rounded-[3px] border text-xs cursor-pointer ${
                                    checked
                                      ? "bg-[var(--studio-indigo-soft)] border-[var(--studio-primary)] text-[var(--studio-indigo-ink)] font-medium"
                                      : "bg-[var(--studio-surface-subtle)]/40 border-[var(--studio-border)] text-[var(--studio-ink)]"
                                  }`}
                                >
                                  <input
                                    type="checkbox"
                                    checked={checked}
                                    onChange={() => toggleDestinationId(dest.id)}
                                    className="h-3.5 w-3.5 rounded accent-[var(--studio-primary)]"
                                  />
                                  <PlatformIcon platform={dest.platform} size={13} />
                                  <span>{dest.name}</span>
                                </label>
                              );
                            })}
                          </div>
                        </div>
                      )}
                    </div>
                  )}
                </div>

                {/* When to Research News & Post (Schedule + Custom Time) */}
                <div className="space-y-3 pt-4 border-t border-[var(--studio-border)]">
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <span className="font-semibold text-[var(--studio-ink)] inline-flex items-center gap-1.5 khmer-safe">
                      <Clock className="h-3.5 w-3.5 text-[var(--studio-primary)]" />
                      {t("auto.newsWhenTitle")}
                    </span>
                    <span className="text-[11px] font-mono text-[var(--studio-primary)]">
                      {config.times.map(formatSlotTime).join(" · ")} ICT
                    </span>
                  </div>

                  <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-2">
                    {SCHEDULE_OPTIONS.map((opt) => {
                      const active = config.preset === opt.id;
                      return (
                        <button
                          key={opt.id}
                          type="button"
                          onClick={() => applyScheduleOption(opt)}
                          className={`p-3 rounded-[3px] border text-left transition-colors ${
                            active
                              ? "bg-[var(--studio-indigo-soft)] border-[var(--studio-primary)]"
                              : "bg-white border-[var(--studio-border-strong)] hover:bg-[var(--studio-surface-subtle)]"
                          }`}
                        >
                          <div className="font-semibold text-[var(--studio-ink)] khmer-safe">
                            {lang === "km" ? opt.labelKm : opt.labelEn}
                          </div>
                          <div className="text-[11px] font-mono text-[var(--studio-primary)] mt-1">
                            {opt.times.map(formatSlotTime).join(" · ")}
                          </div>
                        </button>
                      );
                    })}
                  </div>

                  <div className="flex flex-wrap items-center gap-2">
                    <span className="text-[11px] font-medium text-[var(--studio-secondary)] khmer-safe">
                      {t("auto.newsCustomTimeLabel")}:
                    </span>
                    {config.times.map((tm, idx) => (
                      <div key={idx} className="inline-flex items-center gap-1">
                        <input
                          type="time"
                          value={tm}
                          onChange={(e) => updateSlotTime(idx, e.target.value)}
                          className="h-8 px-2 rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-xs font-mono text-[var(--studio-ink)]"
                        />
                        {config.times.length > 1 && (
                          <button
                            type="button"
                            onClick={() => removeSlotTime(idx)}
                            className="h-8 px-1.5 rounded-[3px] border border-[var(--studio-border)] text-[11px] text-[var(--studio-muted)] hover:text-[#B91C1C]"
                          >
                            ×
                          </button>
                        )}
                      </div>
                    ))}
                    {config.times.length < 4 && (
                      <button
                        type="button"
                        onClick={addSlotTime}
                        className="h-8 px-2.5 rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[11px] font-medium text-[var(--studio-ink)] khmer-safe"
                      >
                        {t("auto.newsAddTime")}
                      </button>
                    )}
                  </div>
                </div>

                {/* Actions: Test News Research Now + Research & Post Now + Save */}
                <div className="pt-4 border-t border-[var(--studio-border)] flex flex-wrap items-center justify-between gap-3">
                  <div className="flex flex-wrap items-center gap-2">
                    <button
                      type="button"
                      disabled={testingNews}
                      onClick={() => void handleTestNewsResearch()}
                      className="h-9 inline-flex items-center gap-1.5 px-3.5 rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-xs font-semibold text-[var(--studio-ink)] disabled:opacity-50"
                    >
                      {testingNews ? (
                        <Loader2 className="h-3.5 w-3.5 animate-spin text-[var(--studio-primary)]" />
                      ) : (
                        <Search className="h-3.5 w-3.5 text-[var(--studio-primary)]" />
                      )}
                      <span className="khmer-safe">
                        {testingNews
                          ? t("auto.newsTestingBtn")
                          : t("auto.newsTestBtn")}
                      </span>
                    </button>

                    <button
                      type="button"
                      disabled={triggering || Boolean(live?.running)}
                      onClick={() => void handleRunNewsAndPostNow()}
                      className="h-9 inline-flex items-center gap-1.5 px-3.5 rounded-[3px] bg-[#16A34A] hover:bg-[#15803D] text-white text-xs font-semibold transition-colors disabled:opacity-50"
                    >
                      {triggering || live?.running ? (
                        <Loader2 className="h-3.5 w-3.5 animate-spin" />
                      ) : (
                        <Sparkles className="h-3.5 w-3.5" />
                      )}
                      <span className="khmer-safe">
                        {live?.running
                          ? t("auto.runningNow")
                          : t("auto.newsRunPostNow")}
                      </span>
                    </button>
                  </div>

                  <div className="flex items-center gap-3">
                    <span
                      className={`text-xs font-medium khmer-safe ${
                        hasUnsavedChanges
                          ? "text-[#B45309]"
                          : "text-[var(--studio-muted)]"
                      }`}
                    >
                      {hasUnsavedChanges ? t("auto.unsaved") : t("auto.saved")}
                    </span>
                    <button
                      type="button"
                      disabled={saving}
                      onClick={() => void handleSave()}
                      className="h-9 inline-flex items-center gap-1.5 px-5 rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white text-xs font-semibold transition-colors disabled:opacity-50"
                    >
                      {saving ? (
                        <Loader2 className="h-3.5 w-3.5 animate-spin" />
                      ) : (
                        <Save className="h-3.5 w-3.5" />
                      )}
                      <span className="khmer-safe">
                        {saving ? t("auto.savingBtn") : t("auto.saveBtn")}
                      </span>
                    </button>
                  </div>
                </div>

                {/* Live Researched News Preview */}
                {newsPreview.length > 0 && (
                  <div className="pt-4 border-t border-[var(--studio-border)] space-y-2.5">
                    <div className="flex items-center justify-between gap-2">
                      <span className="font-semibold text-[var(--studio-ink)] khmer-safe">
                        {t("auto.newsPreviewTitle")} ({newsPreview.length})
                      </span>
                      {newsSource && (
                        <span className="px-2 py-0.5 rounded-[2px] bg-[var(--studio-indigo-soft)] border border-[var(--studio-indigo-border)] text-[11px] font-medium text-[var(--studio-indigo-ink)]">
                          {newsSource}
                        </span>
                      )}
                    </div>
                    <div className="space-y-2">
                      {newsPreview.map((item, idx) => (
                        <div
                          key={item.id || `${item.titleKhmer}-${idx}`}
                          className="p-3 rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]/40 space-y-1"
                        >
                          <div className="font-semibold text-[var(--studio-ink)] khmer-safe">
                            {item.titleKhmer}
                          </div>
                          {item.hookKhmer && (
                            <div className="text-[11px] text-[var(--studio-secondary)] khmer-safe">
                              {item.hookKhmer}
                            </div>
                          )}
                        </div>
                      ))}
                    </div>
                  </div>
                )}
              </div>
            </section>
          )}

          {activeTab === "overview" && (
            <>
          <section
            className={`studio-card p-5 flex flex-col lg:flex-row lg:items-center lg:justify-between gap-4 border ${
              config.enabled
                ? "border-[#BBF7D0] bg-[#F0FDF4]/60"
                : "border-[var(--studio-border-strong)] bg-white"
            }`}
          >
            <div className="flex items-start gap-3.5 min-w-0">
              <div
                className={`h-10 w-10 rounded-[3px] flex items-center justify-center shrink-0 border ${
                  config.enabled
                    ? "bg-[#16A34A] border-[#15803D] text-white"
                    : "bg-[var(--studio-surface-subtle)] border-[var(--studio-border-strong)] text-[var(--studio-muted)]"
                }`}
              >
                {config.enabled ? (
                  <Play className="h-4 w-4" />
                ) : (
                  <Pause className="h-4 w-4" />
                )}
              </div>

              <div className="space-y-1 min-w-0">
                <div className="flex flex-wrap items-center gap-2">
                  <span className="text-sm font-semibold text-[var(--studio-ink)] khmer-safe">
                    {config.enabled
                      ? t("auto.statusActive")
                      : t("auto.statusPaused")}
                  </span>
                  <span
                    className={`inline-flex items-center gap-1.5 px-2 py-0.5 rounded-[2px] text-[11px] font-medium border ${
                      config.enabled
                        ? "bg-white border-[#BBF7D0] text-[#15803D]"
                        : "bg-[var(--studio-surface-subtle)] border-[var(--studio-border)] text-[var(--studio-secondary)]"
                    }`}
                  >
                    <span
                      className={`h-1.5 w-1.5 rounded-full ${
                        config.enabled ? "bg-[#16A34A]" : "bg-[#D97706]"
                      }`}
                    />
                    {config.enabled ? "ON" : "OFF"}
                  </span>
                </div>

                <p className="text-xs text-[var(--studio-secondary)] khmer-safe">
                  {config.enabled
                    ? t("auto.statusActiveDesc")
                    : t("auto.statusPausedDesc")}
                </p>

                <div className="pt-1 flex flex-wrap items-center gap-x-4 gap-y-1 text-[11px] text-[var(--studio-muted)]">
                  <span className="inline-flex items-center gap-1.5 font-mono text-[var(--studio-ink)]">
                    <Clock className="h-3.5 w-3.5 text-[var(--studio-primary)]" />
                    <span className="font-sans text-[var(--studio-muted)] khmer-safe">
                      {t("auto.nextSlots")}:
                    </span>{" "}
                    {config.times.map(formatSlotTime).join(" · ")}
                  </span>
                </div>
              </div>
            </div>

            <div className="flex flex-wrap items-center gap-2.5 shrink-0">
              <button
                type="button"
                disabled={toggling}
                onClick={() => void handleToggleEnabled()}
                className={`h-9 inline-flex items-center gap-1.5 px-4 rounded-[3px] text-xs font-semibold transition-colors disabled:opacity-50 ${
                  config.enabled
                    ? "border border-[#FECACA] bg-white hover:bg-[#FEF2F2] text-[#B91C1C]"
                    : "bg-[#16A34A] hover:bg-[#15803D] text-white"
                }`}
              >
                {toggling ? (
                  <Loader2 className="h-3.5 w-3.5 animate-spin" />
                ) : config.enabled ? (
                  <Pause className="h-3.5 w-3.5" />
                ) : (
                  <Play className="h-3.5 w-3.5" />
                )}
                <span className="khmer-safe">
                  {config.enabled ? t("auto.turnOff") : t("auto.turnOn")}
                </span>
              </button>

              <button
                type="button"
                disabled={triggering || Boolean(live?.running)}
                onClick={() => void handleRunAutoGenNow()}
                className="h-9 inline-flex items-center gap-1.5 px-4 rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white text-xs font-semibold transition-colors disabled:opacity-50"
              >
                {triggering || live?.running ? (
                  <Loader2 className="h-3.5 w-3.5 animate-spin" />
                ) : (
                  <Sparkles className="h-3.5 w-3.5" />
                )}
                <span className="khmer-safe">
                  {live?.running ? t("auto.runningNow") : t("auto.runOnce")}
                </span>
              </button>
            </div>
          </section>

          {live && (live.running || live.step === "done" || live.step === "error") && (
            <section
              className={`rounded-[3px] border px-4 py-3.5 space-y-2.5 ${
                live.running
                  ? "bg-[var(--studio-indigo-soft)] border-[var(--studio-indigo-border)]"
                  : live.step === "error"
                    ? "bg-[var(--studio-danger-bg)] border-[var(--studio-danger-border)]"
                    : "bg-[var(--studio-success-bg)] border-[var(--studio-success-border)]"
              }`}
            >
              <div className="flex flex-wrap items-center justify-between gap-2">
                <div className="flex items-center gap-2.5 text-xs">
                  {live.running ? (
                    <Loader2 className="h-4 w-4 animate-spin text-[var(--studio-primary)] shrink-0" />
                  ) : live.step === "error" ? (
                    <XCircle className="h-4 w-4 text-[var(--studio-danger-ink)] shrink-0" />
                  ) : (
                    <CheckCircle2 className="h-4 w-4 text-[var(--studio-success-ink)] shrink-0" />
                  )}
                  <div>
                    <span className="font-semibold text-[var(--studio-ink)] capitalize">
                      {live.step || "running"}
                    </span>
                    {live.topic && (
                      <span className="ml-2 text-[var(--studio-secondary)]">
                        · {live.topic}
                      </span>
                    )}
                  </div>
                </div>

                <div className="flex items-center gap-2 text-xs">
                  {live.projectSlug && (
                    <button
                      type="button"
                      onClick={() => navigate(`/projects/${live.projectSlug}`)}
                      className="font-mono text-[var(--studio-primary)] hover:underline"
                    >
                      {live.projectSlug}
                    </button>
                  )}
                  {jobLog && (
                    <button
                      type="button"
                      onClick={() => setShowTerminal((v) => !v)}
                      className="h-7 inline-flex items-center gap-1 px-2.5 rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-[11px] font-medium text-[var(--studio-ink)]"
                    >
                      <Terminal className="h-3 w-3" />
                      {showTerminal ? t("error.hideDetails") : t("error.showDetails")}
                    </button>
                  )}
                </div>
              </div>

              {live.lastError && (
                <div className="text-xs text-[var(--studio-danger-ink)]">
                  {live.lastError}
                </div>
              )}

              {showTerminal && jobLog && (
                <pre className="p-3 rounded-[3px] bg-[#0F172A] text-[#E2E8F0] text-[11px] font-mono max-h-48 overflow-auto whitespace-pre-wrap">
                  {jobLog}
                </pre>
              )}
            </section>
          )}

          <section className="studio-card overflow-hidden">
            <div className="px-5 py-3.5 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex items-start gap-3">
              <span className="h-6 w-6 rounded-[3px] bg-[var(--studio-primary)] text-white text-xs font-bold flex items-center justify-center shrink-0 mt-0.5">
                1
              </span>
              <div>
                <h2 className="text-sm font-semibold text-[var(--studio-ink)] flex items-center gap-1.5 khmer-safe">
                  <Clapperboard className="h-4 w-4 text-[var(--studio-primary)]" />
                  {t("auto.step1Title")}
                </h2>
                <p className="text-xs text-[var(--studio-muted)] mt-0.5 khmer-safe">
                  {t("auto.step1Desc")}
                </p>
              </div>
            </div>

            <div className="p-5 space-y-4 text-xs">
              <label className="flex items-start justify-between gap-4 p-3.5 rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]/50 cursor-pointer">
                <div className="space-y-0.5">
                  <div className="font-semibold text-[var(--studio-ink)] khmer-safe">
                    {t("auto.dailyGenLabel")}
                  </div>
                  <div className="text-[11px] text-[var(--studio-muted)] khmer-safe">
                    {t("auto.dailyGenHint")}
                  </div>
                </div>
                <input
                  type="checkbox"
                  checked={Boolean(config.autoGenEnabled)}
                  onChange={(e) =>
                    setConfig({ ...config, autoGenEnabled: e.target.checked })
                  }
                  className="h-4 w-4 mt-0.5 rounded border-[var(--studio-border-strong)] accent-[var(--studio-primary)] shrink-0"
                />
              </label>

              <div className="space-y-2">
                <label className="block space-y-1">
                  <span className="font-medium text-[var(--studio-secondary)] khmer-safe">
                    {t("auto.topicLabel")}
                  </span>
                  <input
                    type="text"
                    value={config.autoGenNiche || ""}
                    onChange={(e) =>
                      setConfig({ ...config, autoGenNiche: e.target.value })
                    }
                    placeholder={t("auto.topicPlaceholder")}
                    className="w-full h-9 px-3 rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-xs text-[var(--studio-ink)] focus:outline-none focus:border-[var(--studio-primary)]"
                  />
                </label>

                <div className="flex flex-wrap gap-1.5">
                  {QUICK_NICHES.map((niche) => (
                    <button
                      key={niche}
                      type="button"
                      onClick={() =>
                        setConfig({ ...config, autoGenNiche: niche })
                      }
                      className={`h-7 px-2.5 rounded-[3px] border text-[11px] transition-colors ${
                        config.autoGenNiche === niche
                          ? "bg-[var(--studio-indigo-soft)] border-[var(--studio-indigo-border)] text-[var(--studio-indigo-ink)] font-medium"
                          : "bg-white border-[var(--studio-border)] text-[var(--studio-secondary)] hover:bg-[var(--studio-surface-subtle)]"
                      }`}
                    >
                      + {niche}
                    </button>
                  ))}
                </div>
              </div>

              <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                <label className="block space-y-1.5">
                  <span className="font-medium text-[var(--studio-secondary)] khmer-safe">
                    {t("auto.styleLabel")}
                  </span>
                  <select
                    value={config.autoGenStyle || "AI recommendation"}
                    onChange={(e) =>
                      setConfig({ ...config, autoGenStyle: e.target.value })
                    }
                    className="w-full h-9 px-2.5 rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-xs text-[var(--studio-ink)] focus:outline-none focus:border-[var(--studio-primary)]"
                  >
                    {AUTO_GEN_STYLES.map((st) => (
                      <option key={st.id} value={st.id}>
                        {st.label}
                      </option>
                    ))}
                  </select>
                </label>

                <div className="space-y-1.5">
                  <span className="block font-medium text-[var(--studio-secondary)] khmer-safe">
                    {t("auto.perDayLabel")}
                  </span>
                  <div className="grid grid-cols-2 gap-1.5">
                    {[1, 2].map((count) => {
                      const active = (config.autoGenDailyTarget || 1) === count;
                      return (
                        <button
                          key={count}
                          type="button"
                          onClick={() =>
                            setConfig({ ...config, autoGenDailyTarget: count })
                          }
                          className={`h-9 rounded-[3px] border text-xs font-medium transition-colors ${
                            active
                              ? "bg-[var(--studio-indigo-soft)] border-[var(--studio-primary)] text-[var(--studio-indigo-ink)]"
                              : "bg-white border-[var(--studio-border-strong)] text-[var(--studio-secondary)] hover:bg-[var(--studio-surface-subtle)]"
                          }`}
                        >
                          {count} / day
                        </button>
                      );
                    })}
                  </div>
                </div>

                <div className="space-y-1.5">
                  <span className="block font-medium text-[var(--studio-secondary)] khmer-safe">
                    {t("auto.formatLabel")}
                  </span>
                  <div className="grid grid-cols-2 gap-1.5">
                    {[
                      { id: "9:16", label: "9:16 Reel" },
                      { id: "16:9", label: "16:9 Wide" },
                    ].map((fmt) => {
                      const active = (config.autoGenFormat || "9:16") === fmt.id;
                      return (
                        <button
                          key={fmt.id}
                          type="button"
                          onClick={() =>
                            setConfig({ ...config, autoGenFormat: fmt.id })
                          }
                          className={`h-9 rounded-[3px] border text-xs font-medium transition-colors ${
                            active
                              ? "bg-[var(--studio-indigo-soft)] border-[var(--studio-primary)] text-[var(--studio-indigo-ink)]"
                              : "bg-white border-[var(--studio-border-strong)] text-[var(--studio-secondary)] hover:bg-[var(--studio-surface-subtle)]"
                          }`}
                        >
                          {fmt.label}
                        </button>
                      );
                    })}
                  </div>
                </div>
              </div>
            </div>
          </section>

          <section className="studio-card overflow-hidden">
            <div className="px-5 py-3.5 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex items-start gap-3">
              <span className="h-6 w-6 rounded-[3px] bg-[var(--studio-primary)] text-white text-xs font-bold flex items-center justify-center shrink-0 mt-0.5">
                2
              </span>
              <div>
                <h2 className="text-sm font-semibold text-[var(--studio-ink)] flex items-center gap-1.5 khmer-safe">
                  <CalendarClock className="h-4 w-4 text-[var(--studio-primary)]" />
                  {t("auto.step2Title")}
                </h2>
                <p className="text-xs text-[var(--studio-muted)] mt-0.5 khmer-safe">
                  {t("auto.step2Desc")}
                </p>
              </div>
            </div>

            <div className="p-5 space-y-5 text-xs">
              <div className="space-y-2">
                <div className="flex items-center justify-between gap-2">
                  <span className="font-medium text-[var(--studio-secondary)] khmer-safe">
                    {t("auto.scheduleLabel")}
                  </span>
                  <span className="text-[11px] font-mono text-[var(--studio-muted)]">
                    Asia/Phnom_Penh
                  </span>
                </div>

                <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-2.5">
                  {SCHEDULE_OPTIONS.map((opt) => {
                    const active = config.preset === opt.id;
                    return (
                      <button
                        key={opt.id}
                        type="button"
                        onClick={() => applyScheduleOption(opt)}
                        className={`p-3.5 rounded-[3px] border text-left transition-colors flex flex-col justify-between gap-2 ${
                          active
                            ? "bg-[var(--studio-indigo-soft)] border-[var(--studio-primary)]"
                            : "bg-white border-[var(--studio-border-strong)] hover:bg-[var(--studio-surface-subtle)]"
                        }`}
                      >
                        <div className="space-y-1">
                          <div className="flex items-center justify-between gap-2">
                            <span className="font-semibold text-[var(--studio-ink)] khmer-safe">
                              {lang === "km" ? opt.labelKm : opt.labelEn}
                            </span>
                            {active && (
                              <Check className="h-3.5 w-3.5 text-[var(--studio-primary)] shrink-0" />
                            )}
                          </div>
                          <p className="text-[11px] text-[var(--studio-secondary)] khmer-safe">
                            {lang === "km" ? opt.descKm : opt.descEn}
                          </p>
                        </div>
                        <div className="text-[11px] font-mono text-[var(--studio-primary)]">
                          {opt.times.map(formatSlotTime).join(" · ")}
                        </div>
                      </button>
                    );
                  })}
                </div>
              </div>

              <div className="space-y-2 pt-4 border-t border-[var(--studio-border)]">
                <div className="flex items-center justify-between gap-2">
                  <span className="font-medium text-[var(--studio-secondary)] khmer-safe">
                    {t("auto.channelsLabel")} ({connectedDestinations.length})
                  </span>
                  <button
                    type="button"
                    onClick={() => navigate("/accounts")}
                    className="text-xs font-medium text-[var(--studio-primary)] hover:underline khmer-safe"
                  >
                    {t("auto.manageChannels")} →
                  </button>
                </div>

                {connectedDestinations.length === 0 ? (
                  <div className="p-4 rounded-[3px] border border-dashed border-[var(--studio-border-strong)] bg-[var(--studio-surface-subtle)] flex flex-wrap items-center justify-between gap-3">
                    <div>
                      <div className="font-semibold text-[var(--studio-ink)] khmer-safe">
                        {t("auto.noChannelsTitle")}
                      </div>
                      <p className="text-[11px] text-[var(--studio-muted)] mt-0.5 khmer-safe">
                        {t("auto.noChannelsDesc")}
                      </p>
                    </div>
                    <button
                      type="button"
                      onClick={() => navigate("/accounts")}
                      className="h-8 inline-flex items-center gap-1.5 px-3 rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white text-xs font-medium"
                    >
                      <Plus className="h-3.5 w-3.5" />
                      <span className="khmer-safe">{t("auto.connectChannel")}</span>
                    </button>
                  </div>
                ) : (
                  <div className="space-y-2">
                    <p className="text-[11px] text-[var(--studio-muted)] khmer-safe">
                      {t("auto.destCheckHint")}
                    </p>
                    <div className="flex flex-wrap gap-2">
                      {connectedDestinations.map((dest) => {
                        const checked = selectedDestSet.has(dest.id);
                        return (
                          <label
                            key={dest.id}
                            className={`h-8 inline-flex items-center gap-2 px-3 rounded-[3px] border text-xs font-medium cursor-pointer transition-colors ${
                              checked
                                ? "bg-[var(--studio-indigo-soft)] border-[var(--studio-primary)] text-[var(--studio-indigo-ink)]"
                                : "border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] hover:bg-white"
                            }`}
                          >
                            <input
                              type="checkbox"
                              checked={checked}
                              onChange={() => toggleDestinationId(dest.id)}
                              className="h-3.5 w-3.5 rounded accent-[var(--studio-primary)]"
                            />
                            <PlatformIcon platform={dest.platform} size={14} />
                            <span>{dest.name}</span>
                          </label>
                        );
                      })}
                    </div>
                  </div>
                )}
              </div>

              <div className="pt-4 border-t border-[var(--studio-border)]">
                <label className="flex items-start justify-between gap-4 p-3.5 rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]/50 cursor-pointer">
                  <div className="flex items-start gap-2.5">
                    <ShieldCheck className="h-4 w-4 text-[var(--studio-primary)] shrink-0 mt-0.5" />
                    <div className="space-y-0.5">
                      <div className="font-semibold text-[var(--studio-ink)] khmer-safe">
                        {t("auto.approvalLabel")}
                      </div>
                      <div className="text-[11px] text-[var(--studio-muted)] khmer-safe">
                        {config.requireApproval
                          ? t("auto.approvalHintOn")
                          : t("auto.approvalHintOff")}
                      </div>
                    </div>
                  </div>
                  <input
                    type="checkbox"
                    checked={config.requireApproval}
                    onChange={(e) =>
                      setConfig({ ...config, requireApproval: e.target.checked })
                    }
                    className="h-4 w-4 mt-0.5 rounded border-[var(--studio-border-strong)] accent-[var(--studio-primary)] shrink-0"
                  />
                </label>
              </div>
            </div>
          </section>

          <section className="studio-card overflow-hidden">
            <div className="px-5 py-3.5 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex items-start gap-3">
              <span className="h-6 w-6 rounded-[3px] bg-[var(--studio-primary)] text-white text-xs font-bold flex items-center justify-center shrink-0 mt-0.5">
                3
              </span>
              <div>
                <h2 className="text-sm font-semibold text-[var(--studio-ink)] khmer-safe">
                  {t("auto.step3Title")}
                </h2>
                <p className="text-xs text-[var(--studio-muted)] mt-0.5 khmer-safe">
                  {t("auto.step3Desc")}
                </p>
              </div>
            </div>

            <div className="p-5 flex flex-col md:flex-row md:items-center md:justify-between gap-4">
              <div className="p-3.5 rounded-[3px] bg-[var(--studio-indigo-soft)]/70 border border-[var(--studio-indigo-border)] text-xs text-[var(--studio-indigo-ink)] flex-1 khmer-safe leading-relaxed">
                {planSummary}
              </div>

              <div className="flex items-center gap-3 shrink-0">
                <span
                  className={`text-xs font-medium khmer-safe ${
                    hasUnsavedChanges
                      ? "text-[#B45309]"
                      : "text-[var(--studio-muted)]"
                  }`}
                >
                  {hasUnsavedChanges ? t("auto.unsaved") : t("auto.saved")}
                </span>
                <button
                  type="button"
                  disabled={saving}
                  onClick={() => void handleSave()}
                  className="h-9 inline-flex items-center gap-1.5 px-5 rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white text-xs font-semibold transition-colors disabled:opacity-50"
                >
                  {saving ? (
                    <Loader2 className="h-3.5 w-3.5 animate-spin" />
                  ) : (
                    <Save className="h-3.5 w-3.5" />
                  )}
                  <span className="khmer-safe">
                    {saving ? t("auto.savingBtn") : t("auto.saveBtn")}
                  </span>
                </button>
              </div>
            </div>
          </section>

          <section className="studio-card overflow-hidden">
            <button
              type="button"
              onClick={() => setAdvancedOpen((v) => !v)}
              aria-expanded={advancedOpen}
              className="w-full px-5 py-3.5 flex items-center justify-between gap-3 text-left hover:bg-[var(--studio-surface-subtle)] transition-colors"
            >
              <div className="flex items-start gap-2.5">
                <SlidersHorizontal className="h-4 w-4 text-[var(--studio-muted)] shrink-0 mt-0.5" />
                <div>
                  <div className="text-xs font-semibold text-[var(--studio-ink)] khmer-safe">
                    {t("auto.advancedTitle")}
                  </div>
                  <div className="text-[11px] text-[var(--studio-muted)] mt-0.5 khmer-safe">
                    {t("auto.advancedDesc")}
                  </div>
                </div>
              </div>
              {advancedOpen ? (
                <ChevronDown className="h-4 w-4 text-[var(--studio-muted)] shrink-0" />
              ) : (
                <ChevronRight className="h-4 w-4 text-[var(--studio-muted)] shrink-0" />
              )}
            </button>

            {advancedOpen && (
              <div className="px-5 py-4 border-t border-[var(--studio-border)] space-y-4 text-xs">
                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                  <label className="flex items-center gap-2.5 p-3 rounded-[3px] border border-[var(--studio-border)] cursor-pointer">
                    <input
                      type="checkbox"
                      checked={Boolean(config.autoGenScheduleAfter)}
                      onChange={(e) =>
                        setConfig({
                          ...config,
                          autoGenScheduleAfter: e.target.checked,
                        })
                      }
                      className="h-4 w-4 rounded border-[var(--studio-border-strong)] accent-[var(--studio-primary)]"
                    />
                    <span className="text-[var(--studio-ink)] khmer-safe">
                      {t("auto.autoScheduleLabel")}
                    </span>
                  </label>

                  <label className="flex items-center justify-between gap-3 p-3 rounded-[3px] border border-[var(--studio-border)]">
                    <span className="font-medium text-[var(--studio-secondary)] khmer-safe">
                      {t("auto.groupLabel")}
                    </span>
                    <select
                      value={config.defaultGroupId}
                      onChange={(e) =>
                        setConfig({ ...config, defaultGroupId: e.target.value })
                      }
                      className="h-8 px-2.5 rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-xs text-[var(--studio-ink)]"
                    >
                      <option value="">{t("auto.allChannels")}</option>
                      {groups.map((g) => (
                        <option key={g.id} value={g.id}>
                          {g.name} ({g.destinationIds.length})
                        </option>
                      ))}
                    </select>
                  </label>
                </div>

                <div className="pt-3 border-t border-[var(--studio-border)] flex flex-wrap items-center justify-between gap-3">
                  <button
                    type="button"
                    onClick={() => navigate("/research")}
                    className="h-8 inline-flex items-center gap-1.5 px-3 rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-xs font-medium text-[var(--studio-ink)]"
                  >
                    <Sparkles className="h-3.5 w-3.5 text-[var(--studio-primary)]" />
                    <span className="khmer-safe">{t("auto.openResearch")}</span>
                    <ArrowRight className="h-3 w-3 text-[var(--studio-muted)]" />
                  </button>

                  <div className="flex flex-wrap items-center gap-3">
                    <span className="text-[11px] text-[var(--studio-muted)] khmer-safe">
                      {t("auto.emergencyHint")}
                    </span>
                    <button
                      type="button"
                      onClick={() => setConfirmEmergencyStop(true)}
                      className="h-8 inline-flex items-center gap-1.5 px-3 rounded-[3px] bg-[#DC2626] hover:bg-[#B91C1C] text-white text-xs font-semibold"
                    >
                      <OctagonAlert className="h-3.5 w-3.5" />
                      <span className="khmer-safe">{t("auto.emergencyStop")}</span>
                    </button>
                  </div>
                </div>
              </div>
            )}
          </section>

          <section className="studio-card overflow-hidden">
            <button
              type="button"
              onClick={() => setLogsOpen((v) => !v)}
              aria-expanded={logsOpen}
              className="w-full px-5 py-3.5 flex items-center justify-between gap-3 text-left hover:bg-[var(--studio-surface-subtle)] transition-colors"
            >
              <div className="flex items-start gap-2.5">
                <Terminal className="h-4 w-4 text-[var(--studio-muted)] shrink-0 mt-0.5" />
                <div>
                  <div className="text-xs font-semibold text-[var(--studio-ink)] flex items-center gap-2 khmer-safe">
                    {t("auto.logsTitle")}
                    <span className="px-1.5 py-0.5 rounded-[2px] bg-[var(--studio-surface-subtle)] border border-[var(--studio-border)] text-[11px] font-mono text-[var(--studio-secondary)]">
                      {runs.length}
                    </span>
                  </div>
                  <div className="text-[11px] text-[var(--studio-muted)] mt-0.5 khmer-safe">
                    {t("auto.logsDesc")}
                  </div>
                </div>
              </div>
              {logsOpen ? (
                <ChevronDown className="h-4 w-4 text-[var(--studio-muted)] shrink-0" />
              ) : (
                <ChevronRight className="h-4 w-4 text-[var(--studio-muted)] shrink-0" />
              )}
            </button>

            {logsOpen && (
              <div className="border-t border-[var(--studio-border)]">
                <div className="px-5 py-2.5 bg-[var(--studio-surface-subtle)] border-b border-[var(--studio-border)] flex flex-wrap items-center justify-between gap-2">
                  <div className="inline-flex rounded-[3px] border border-[var(--studio-border)] p-0.5 bg-white text-[11px]">
                    {(
                      [
                        { id: "all", label: "All" },
                        { id: "auto_video", label: "Auto Video" },
                        { id: "research", label: "Research" },
                        { id: "completed", label: "Success" },
                        { id: "failed", label: "Failed" },
                      ] as const
                    ).map((f) => (
                      <button
                        key={f.id}
                        type="button"
                        onClick={() => setHistoryFilter(f.id)}
                        className={`px-2.5 py-1 rounded-[2px] font-medium ${
                          historyFilter === f.id
                            ? "bg-[var(--studio-indigo-soft)] text-[var(--studio-indigo-ink)]"
                            : "text-[var(--studio-muted)] hover:text-[var(--studio-ink)]"
                        }`}
                      >
                        {f.label}
                      </button>
                    ))}
                  </div>
                </div>

                {filteredRuns.length === 0 ? (
                  <div className="p-8 text-center text-xs text-[var(--studio-muted)] khmer-safe">
                    {t("auto.noRuns")}
                  </div>
                ) : (
                  <div className="divide-y divide-[var(--studio-border)]">
                    {filteredRuns.slice(0, 20).map((run) => {
                      const ok =
                        run.status === "completed" || run.status === "ok";
                      return (
                        <div
                          key={run.id}
                          className="px-5 py-3 flex flex-col sm:flex-row sm:items-center justify-between gap-2 text-xs hover:bg-[var(--studio-surface-subtle)]/60"
                        >
                          <div className="min-w-0 space-y-0.5">
                            <div className="flex items-center gap-2">
                              <span className="font-mono text-[10px] uppercase px-1.5 py-0.5 rounded-[2px] bg-[var(--studio-surface-subtle)] border border-[var(--studio-border)] text-[var(--studio-secondary)]">
                                {run.runType}
                              </span>
                              <span className="font-medium text-[var(--studio-ink)] truncate">
                                {run.topic || run.campaignId || "Scheduled run"}
                              </span>
                              {run.projectSlug && (
                                <button
                                  type="button"
                                  onClick={() =>
                                    navigate(`/projects/${run.projectSlug}`)
                                  }
                                  className="text-[11px] font-mono text-[var(--studio-primary)] hover:underline shrink-0"
                                >
                                  {run.projectSlug}
                                </button>
                              )}
                            </div>
                            {run.errorMessage && (
                              <div className="text-[11px] text-[var(--studio-danger-ink)]">
                                {run.errorMessage}
                              </div>
                            )}
                          </div>

                          <div className="flex items-center gap-3 shrink-0">
                            <span className="text-[11px] font-mono text-[var(--studio-muted)]">
                              {formatICT(run.startedAt)} ICT
                            </span>
                            <span
                              className={`inline-flex items-center gap-1 px-2 py-0.5 rounded-[2px] text-[10px] font-medium ${
                                ok
                                  ? "bg-[var(--studio-success-bg)] text-[var(--studio-success-ink)]"
                                  : "bg-[var(--studio-danger-bg)] text-[var(--studio-danger-ink)]"
                              }`}
                            >
                              {ok ? (
                                <CheckCircle2 className="h-3 w-3" />
                              ) : (
                                <XCircle className="h-3 w-3" />
                              )}
                              {run.status}
                            </span>
                          </div>
                        </div>
                      );
                    })}
                  </div>
                )}
              </div>
            )}
          </section>
            </>
          )}
        </>
      )}

      {confirmEmergencyStop && (
        <div
          className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4"
          role="dialog"
          aria-modal="true"
          aria-labelledby="emergency-stop-title"
        >
          <div className="w-full max-w-md rounded-[3px] bg-white border border-[var(--studio-border)] overflow-hidden">
            <div className="px-5 py-4 border-b border-[#FECACA] bg-[#FEF2F2] flex items-center gap-2.5">
              <OctagonAlert className="h-5 w-5 text-[#DC2626] shrink-0" />
              <div>
                <h3
                  id="emergency-stop-title"
                  className="text-sm font-semibold text-[#991B1B]"
                >
                  Trigger Emergency Stop?
                </h3>
                <p className="text-[11px] text-[#B91C1C] khmer-safe">
                  បញ្ឈប់ស្វ័យប្រវត្តិកម្មទាំងអស់ជាបន្ទាន់
                </p>
              </div>
            </div>

            <div className="px-5 py-4 space-y-2.5 text-xs text-[var(--studio-secondary)]">
              <p>This will immediately:</p>
              <ul className="list-disc pl-5 space-y-1">
                <li>Pause Autopilot background publishing.</li>
                <li>Turn off daily automatic video generation.</li>
                <li>Cancel any currently running local video render.</li>
                <li>Turn on manual approval for all future scheduled posts.</li>
              </ul>
              <p className="text-[11px] text-[var(--studio-muted)] pt-1">
                Already published posts and saved projects will not be deleted.
              </p>
            </div>

            <div className="px-5 py-3 bg-[var(--studio-surface-subtle)] border-t border-[var(--studio-border)] flex items-center justify-end gap-2">
              <button
                type="button"
                disabled={stoppingEmergency}
                onClick={() => setConfirmEmergencyStop(false)}
                className="h-8 px-3.5 rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-xs font-medium text-[var(--studio-ink)] disabled:opacity-50"
              >
                Cancel
              </button>
              <button
                type="button"
                disabled={stoppingEmergency}
                onClick={() => void handleEmergencyStop()}
                className="h-8 inline-flex items-center gap-1.5 px-3.5 rounded-[3px] bg-[#DC2626] hover:bg-[#B91C1C] text-white text-xs font-semibold disabled:opacity-50"
              >
                {stoppingEmergency ? (
                  <Loader2 className="h-3.5 w-3.5 animate-spin" />
                ) : (
                  <OctagonAlert className="h-3.5 w-3.5" />
                )}
                {stoppingEmergency ? "Stopping..." : "Confirm Emergency Stop"}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
