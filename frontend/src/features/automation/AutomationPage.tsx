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
  Volume2,
  Download,
  XCircle,
} from "lucide-react";
import {
  emergencyStopAutomation,
  generateDevNewsPost,
  generateNewsVideo,
  generateNewsVoice,
  getAutoGenStatus,
  getAutomationState,
  listDestinationGroups,
  listDestinations,
  listNewsPostLogs,
  pauseAutomation,
  previewNewsUrl,
  publishDevNewsPost,
  resumeAutomation,
  runAutoGenNow,
  saveAutomationConfig,
  type AutoGenLiveState,
  type AutomationConfig,
  type AutomationRun,
  type DestinationGroup,
  type DevNewsHistoryItem,
  type DevNewsPublishResult,
  type NewsLinkPreview,
  type NewsPostLog,
  type SocialDestination,
} from "../../shared/api/hub";
import { NewsPostLogPanel } from "./NewsPostLogPanel";
import {
  formatNewsStyleBadge,
  getNewsVideoStyleOption,
  openNewsStylePickerSwal,
} from "./NewsStylePickerSwal";
import {
  formatEffortDisplay,
  formatModelAndEffortLabel,
  groupLocalAgentModels,
} from "./modelGrouping";
import {
  openSelectPickerSwal,
  showErrorAlert,
  showSuccessToast,
  studioSwal,
  type SelectPickerOption,
} from "../../shared/utils/swal";
import {
  getGeminiAuthStatus,
  type GeminiAuthStatus,
} from "../gemini-auth/api";
import {
  listLocalAgentModels,
  scanLocalAgents,
  type LocalAgentModelItem,
} from "../settings/api";
import {
  getVoiceCatalog,
  voicePreviewUrl,
  type TonePresetItem,
  type VoiceCatalogItem,
} from "../voice/api";
import { VoicePickerModal } from "../voice/VoicePickerModal";
import { AutomationPageSkeleton } from "../../shared/components/PageLoader";
import { FriendlyErrorBanner } from "../../shared/components/FriendlyErrorBanner";
import { PlatformIcon } from "../../shared/components/PlatformIcon";
import { useI18n } from "../../shared/i18n/I18nContext";
import {
  extractErrorMessage,
  type LocalAgentOption,
} from "../../shared/types/studio";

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

const NEWS_INTERVAL_OPTIONS = [
  { minutes: 0, labelEn: "✨ Auto (Smart)", labelKm: "✨ ស្វ័យប្រវត្តិឆ្លាតវៃ" },
  { minutes: 15, labelEn: "Every 15 min", labelKm: "រៀងរាល់ ១៥ នាទី" },
  { minutes: 30, labelEn: "Every 30 min", labelKm: "រៀងរាល់ ៣០ នាទី" },
  { minutes: 60, labelEn: "Every 1 hour", labelKm: "រៀងរាល់ ១ ម៉ោង" },
  { minutes: 120, labelEn: "Every 2 hours", labelKm: "រៀងរាល់ ២ ម៉ោង" },
  { minutes: 180, labelEn: "Every 3 hours", labelKm: "រៀងរាល់ ៣ ម៉ោង" },
];

const AUTO_GEN_STYLES = [
  { id: "AI recommendation", label: "AI Recommendation (Best for Topic · Blender)" },
  { id: "stickman", label: "#1 Story Stick-Cartoon · Blender" },
  { id: "2d-story", label: "#2 2D Story / Paper Cutout · Blender" },
  { id: "pixar-3d", label: "#3 3D Pixar Story · Blender 3D" },
  { id: "coding-tutorial", label: "#4 Coding / UI-UX / AI News · Blender + UI" },
  { id: "chibi-story", label: "#7 Chibi Story 2D · Blender" },
  { id: "cartoon-3d-world", label: "R10 · 3D Animated Shorts Kit (2D-in-3D · Blender 3D)" },
  { id: "cambodia-folktale-25d", label: "R9 · Khmer 2.5D Tales (ភូមិសប្បាយ · Blender 3D)" },
  { id: "game-tactics-explainer", label: "R11 · Game & eFootball Tactics Explainer · Blender + UI" },
  { id: "N1", label: "N1 · Khmer Broadcast News Desk (Blender 3D)" },
  { id: "N2", label: "N2 · Khmer Breaking Flash News · Blender + UI" },
  { id: "N3", label: "N3 · Khmer Tech & AI News Digest · Blender + UI" },
  { id: "N4", label: "N4 · Newspaper Highlighter News · Blender + UI" },
  { id: "N5", label: "N5 · Geo-Map / ASEAN News · Blender 3D" },
  { id: "N6", label: "N6 · Economy & Market Data News · Blender + UI" },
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
  const [localAgents, setLocalAgents] = useState<LocalAgentOption[]>([]);
  const [defaultLocalAgent, setDefaultLocalAgent] = useState<string>("");
  const [loadingModels, setLoadingModels] = useState(false);
  const [modelCache, setModelCache] = useState<Record<string, LocalAgentModelItem[]>>({});
  const [testingNews, setTestingNews] = useState(false);
  const [loadingDevNews, setLoadingDevNews] = useState(false);
  const [postingNewsText, setPostingNewsText] = useState(false);
  const [newsDraftText, setNewsDraftText] = useState("");
  const [newsDraftUrl, setNewsDraftUrl] = useState("");
  const [newsDraftLogId, setNewsDraftLogId] = useState<string>("");
  const [newsLinkPreview, setNewsLinkPreview] = useState<NewsLinkPreview | null>(null);
  const [loadingPreview, setLoadingPreview] = useState(false);
  const [newsSource, setNewsSource] = useState("");
  const [newsQASummary, setNewsQASummary] = useState("");
  const [generatingNewsVoice, setGeneratingNewsVoice] = useState(false);
  const [generatingNewsVideo, setGeneratingNewsVideo] = useState(false);
  const [newsVoiceUrl, setNewsVoiceUrl] = useState("");
  const [newsVoicePath, setNewsVoicePath] = useState("");
  const [voiceCatalog, setVoiceCatalog] = useState<VoiceCatalogItem[]>([]);
  const [tonePresets, setTonePresets] = useState<TonePresetItem[]>([]);
  const [voicePickerOpen, setVoicePickerOpen] = useState(false);
  const [previewingNewsVoice, setPreviewingNewsVoice] = useState(false);
  const [newsPreviewAudio, setNewsPreviewAudio] = useState<HTMLAudioElement | null>(null);
  const [devNewsHistory, setDevNewsHistory] = useState<DevNewsHistoryItem[]>([]);
  const [newsPublishResults, setNewsPublishResults] = useState<DevNewsPublishResult[]>([]);
  const [newsPostLogs, setNewsPostLogs] = useState<NewsPostLog[]>([]);
  const [loadingNewsLogs, setLoadingNewsLogs] = useState(false);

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

  const loadNewsLogs = useCallback(async () => {
    setLoadingNewsLogs(true);
    try {
      const items = await listNewsPostLogs(50);
      setNewsPostLogs(items);
    } catch {
      // non-fatal
    } finally {
      setLoadingNewsLogs(false);
    }
  }, []);

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const [state, groupList, destList, gemAuth, newsLogs, voiceCat, localScan] = await Promise.all([
        getAutomationState(),
        listDestinationGroups(),
        listDestinations().catch(() => [] as SocialDestination[]),
        getGeminiAuthStatus().catch(() => null),
        listNewsPostLogs(50).catch(() => [] as NewsPostLog[]),
        getVoiceCatalog().catch(() => null),
        scanLocalAgents().catch(() => null),
      ]);
      setConfig(state.config);
      setSavedSnapshot(JSON.stringify(state.config));
      setRuns(state.runs ?? []);
      setGroups(groupList);
      setDestinations(destList);
      setLive(state.autoGenLive ?? null);
      setGeminiStatus(gemAuth);
      setNewsPostLogs(newsLogs);
      if (voiceCat) {
        setVoiceCatalog(voiceCat.voices ?? []);
        setTonePresets(voiceCat.tonePresets ?? []);
      }
      if (localScan) {
        setLocalAgents(localScan.installed ?? []);
        setDefaultLocalAgent(localScan.defaultAgent ?? "");
      }
    } catch (err) {
      setError(extractErrorMessage(err, "Failed to load automation state."));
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

  const facebookDestinations = useMemo(
    () => connectedDestinations.filter((d) => d.platform === "facebook"),
    [connectedDestinations],
  );

  const telegramDestinations = useMemo(
    () => connectedDestinations.filter((d) => d.platform === "telegram"),
    [connectedDestinations],
  );

  const newsDestinations = useMemo(
    () =>
      connectedDestinations.filter(
        (d) => d.platform === "facebook" || d.platform === "telegram",
      ),
    [connectedDestinations],
  );

  const selectedDestSet = useMemo(
    () => new Set(config?.defaultDestinationIds ?? []),
    [config?.defaultDestinationIds],
  );

  const selectedNewsDestIds = useMemo(
    () =>
      newsDestinations
        .filter((d) => selectedDestSet.has(d.id))
        .map((d) => d.id),
    [newsDestinations, selectedDestSet],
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

  useEffect(() => {
    const u = newsDraftUrl.trim();
    if (!u || !u.startsWith("http")) {
      setNewsLinkPreview(null);
      return;
    }
    let cancelled = false;
    setLoadingPreview(true);
    void previewNewsUrl(u)
      .then((res) => {
        if (!cancelled) setNewsLinkPreview(res);
      })
      .catch(() => {
        if (!cancelled) setNewsLinkPreview(null);
      })
      .finally(() => {
        if (!cancelled) setLoadingPreview(false);
      });
    return () => {
      cancelled = true;
    };
  }, [newsDraftUrl]);

  const handleLoadFromDevNewsKH = async () => {
    if (loadingDevNews) return;
    setLoadingDevNews(true);
    setError(null);
    setNewsPublishResults([]);
    try {
      const res = await generateDevNewsPost({ source: "devnewskh" });
      setNewsDraftText(res.postText);
      setNewsDraftUrl(res.sourceUrl);
      setNewsDraftLogId(res.logId ?? "");
      setNewsSource(res.source);
      setNewsQASummary(res.qaSummary ?? "");
      setDevNewsHistory(res.historyList);
      void loadNewsLogs();
      showNotice(
        lang === "km"
          ? "បានទាញអត្ថបទព័ត៌មានចុងក្រោយពី DevNewsKH រួចរាល់!"
          : `Loaded latest @devnewskh post (${res.source})!`,
      );
    } catch (err) {
      setError(extractErrorMessage(err, "Could not load DevNewsKH history."));
    } finally {
      setLoadingDevNews(false);
    }
  };

  const handleGenerateNewsVoice = async () => {
    const text = newsDraftText.trim();
    if (!text || generatingNewsVoice) return;
    setGeneratingNewsVoice(true);
    setError(null);
    try {
      const res = await generateNewsVoice(text, {
        voice: config?.newsVoice || undefined,
        voiceStyle: config?.newsVoiceStyle || undefined,
        voiceFormat: config?.newsVoiceFormat || "ogg",
      });
      setNewsVoiceUrl(res.audioUrl);
      setNewsVoicePath(res.audioPath);
      showNotice(
        lang === "km"
          ? "បានបង្កើតសំឡេងអានព័ត៌មានភាសាខ្មែររួចរាល់!"
          : `Generated Khmer Voice News audio (${res.engine})!`,
      );
    } catch (err) {
      setError(extractErrorMessage(err, "Could not generate Khmer voice news."));
    } finally {
      setGeneratingNewsVoice(false);
    }
  };

  const handlePickNewsVideoStyle = async () => {
    if (!config) {
      return;
    }
    const picked = await openNewsStylePickerSwal(
      config.newsVideoStyle || "AUTO",
      lang,
    );
    if (!picked) {
      return;
    }
    setConfig({ ...config, newsVideoStyle: picked });
    const pickedOption = getNewsVideoStyleOption(picked);
    const pickedLabel =
      lang === "km" ? pickedOption.labelKm : pickedOption.labelEn;
    void showSuccessToast(`${t("auto.newsVideoStyleSelected")}: ${pickedLabel}`);
  };

  const handleGenerateNewsVideoNow = async () => {
    const text = newsDraftText.trim();
    if (!text || !config || generatingNewsVideo || live?.running) return;
    setGeneratingNewsVideo(true);
    setError(null);
    try {
      const requestedStyle = config.newsVideoStyle || "AUTO";
      const requestedFormat = config.newsVideoFormat || "9:16";
      const firstLine = text.split("\n").find((l) => l.trim().length > 0)?.trim() || "Khmer News Video";
      const res = await generateNewsVideo({
        title: firstLine.slice(0, 120),
        postText: text,
        sourceUrl: newsDraftUrl.trim() || undefined,
        style: requestedStyle,
        format: requestedFormat,
        duration: config.newsVideoDuration || "45-60s",
        scheduleAfter: config.newsVideoScheduleAfter ?? true,
      });
      setLive(res.live);
      let styleSummary = formatNewsStyleBadge(requestedStyle);
      if (requestedStyle.toUpperCase() === "AUTO" && res.resolvedStyle) {
        styleSummary = `Auto -> ${res.resolvedStyle}`;
      } else if (res.resolvedStyle) {
        styleSummary = res.resolvedStyle;
      }
      const successMsg =
        lang === "km"
          ? `បានចាប់ផ្តើមបង្កើតវីដេអូព័ត៌មាន (${styleSummary} · ${requestedFormat}) រួចរាល់!`
          : `Started rendering Khmer News Video (${styleSummary} · ${requestedFormat})!`;
      showNotice(successMsg);
      void showSuccessToast(successMsg);
    } catch (err) {
      const msg = extractErrorMessage(err, "Could not start News Video render.");
      setError(msg);
      void showErrorAlert(t("auto.newsVideoErrorTitle"), msg);
    } finally {
      setGeneratingNewsVideo(false);
    }
  };

  const handleRunNewsAndPostNow = async () => {
    if (!config || postingNewsText) return;
    setPostingNewsText(true);
    setError(null);
    setNewsPublishResults([]);
    try {
      let textToPost = newsDraftText.trim();
      let urlToPost = newsDraftUrl.trim();
      let activeLogId = newsDraftLogId;
      let activeSource = newsSource;
      if (!textToPost) {
        const activeEngine = config.aiEngine || "auto";
        const gen = await generateDevNewsPost({
          source: activeEngine === "gemini_web" ? "gemini" : "auto",
          topics: config.newsResearchTopics || "Software engineering, AI, cybersecurity & dev hardware",
          aiEngine: activeEngine,
          localAiAgent: config.localAiAgent || "auto",
          localAiModel: config.localAiModel || "",
          localAiEffort: config.localAiEffort || "",
          useGeminiWeb: activeEngine !== "local_agent",
        });
        textToPost = gen.postText;
        urlToPost = gen.sourceUrl;
        activeLogId = gen.logId ?? "";
        activeSource = gen.source;
        setNewsDraftText(textToPost);
        setNewsDraftUrl(urlToPost);
        setNewsDraftLogId(activeLogId);
        setNewsSource(gen.source);
        setNewsQASummary(gen.qaSummary ?? "");
        setDevNewsHistory(gen.historyList);
      }
      const res = await publishDevNewsPost({
        logId: activeLogId || undefined,
        source: activeSource || undefined,
        postText: textToPost,
        sourceUrl: urlToPost,
        destinationIds: selectedNewsDestIds,
        includeVoice: Boolean(config.newsVoiceEnabled),
        voiceAudioPath: newsVoicePath || undefined,
        voice: config.newsVoice || undefined,
        voiceStyle: config.newsVoiceStyle || undefined,
        voiceFormat: config.newsVoiceFormat || "ogg",
      });
      if (res.logId) {
        setNewsDraftLogId(res.logId);
      }
      if (res.voiceAudioUrl) {
        setNewsVoiceUrl(res.voiceAudioUrl);
      }
      if (res.voiceAudioPath) {
        setNewsVoicePath(res.voiceAudioPath);
      }
      setNewsPublishResults(res.results ?? []);
      void loadNewsLogs();
      if (res.publishedCount > 0) {
        showNotice(
          lang === "km"
            ? `បានបង្ហោះអត្ថបទព័ត៌មានទៅ ${res.publishedCount} បណ្តាញរួចរាល់!`
            : `Published @devnewskh text post to ${res.publishedCount} channel(s)!`,
        );
      } else {
        setError(
          "No text post was published — check at least one connected Facebook Page or Telegram Channel.",
        );
      }
    } catch (err) {
      setError(extractErrorMessage(err, "Could not publish text news post."));
    } finally {
      setPostingNewsText(false);
    }
  };

  const handleTestNewsResearch = async () => {
    if (!config || testingNews) return;
    setTestingNews(true);
    setError(null);
    setNewsPublishResults([]);
    try {
      const query =
        config.newsResearchTopics?.trim() ||
        "Software engineering, AI/LLM coding agents, cybersecurity CVEs & dev hardware";
      const activeEngine = config.aiEngine || "auto";
      const res = await generateDevNewsPost({
        source: activeEngine === "gemini_web" ? "gemini" : "auto",
        topics: query,
        aiEngine: activeEngine,
        localAiAgent: config.localAiAgent || "auto",
        localAiModel: config.localAiModel || "",
        localAiEffort: config.localAiEffort || "",
        useGeminiWeb: activeEngine !== "local_agent",
      });
      setNewsDraftText(res.postText);
      setNewsDraftUrl(res.sourceUrl);
      setNewsDraftLogId(res.logId ?? "");
      setNewsSource(res.source);
      setNewsQASummary(res.qaSummary ?? "");
      setDevNewsHistory(res.historyList);
      void loadNewsLogs();
      showNotice(
        lang === "km"
          ? `បានស្រាវជ្រាវអត្ថបទ @devnewskh តាម ${res.source}!`
          : `Generated @devnewskh text post via ${res.source}!`,
      );
    } catch (err) {
      setError(extractErrorMessage(err, "Failed to run Auto News Research."));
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
      setError(extractErrorMessage(err, "Failed to save automation settings."));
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
      setError(extractErrorMessage(err, "Could not update Autopilot status."));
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
      setError(extractErrorMessage(err, "Could not start video generation."));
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
      setError(extractErrorMessage(err, "Emergency stop request failed."));
    } finally {
      setStoppingEmergency(false);
    }
  };

  const effectiveDefaultLocalAgent = useMemo(() => {
    const def = (defaultLocalAgent || "").trim();
    if (def && def !== "gemini-web" && def !== "none" && def !== "auto") {
      return def;
    }
    return localAgents[0]?.id ?? "";
  }, [defaultLocalAgent, localAgents]);

  const activeLocalAgentLabel = useMemo(() => {
    const current = config?.localAiAgent || "auto";
    if (current === "auto") {
      if (effectiveDefaultLocalAgent) {
        return `${t("auto.aiLocalAgentDefault")} · ${effectiveDefaultLocalAgent}`;
      }
      return t("auto.aiLocalAgentDefault");
    }
    const matched = localAgents.find((a) => a.id === current);
    if (matched) {
      return matched.label;
    }
    return current;
  }, [config?.localAiAgent, effectiveDefaultLocalAgent, localAgents, t]);

  const handlePickLocalAgent = async () => {
    if (!config) return;
    const isKm = lang === "km";
    const defaultLabel = defaultLocalAgent
      ? `${t("auto.aiLocalAgentDefault")} · ${defaultLocalAgent}`
      : t("auto.aiLocalAgentDefault");

    const options: SelectPickerOption[] = [
      {
        value: "auto",
        code: "AUTO",
        label: defaultLabel,
        description: isKm
          ? "ប្រើ Local AI Agent លំនាំដើមពី Settings ឬរើស Agent ដែលបានដំឡើងដោយស្វ័យប្រវត្តិ។"
          : "Uses your default Local AI Agent from Settings or the first installed agent automatically.",
        badge: isKm ? "ណែនាំ" : "Recommended",
      },
    ];

    for (const agent of localAgents) {
      let badge = "Text";
      if (agent.supportsVideo) {
        badge = isKm ? "វីដេអូ + អត្ថបទ" : "Video + Text";
      } else if (isKm) {
        badge = "អត្ថបទ";
      }
      options.push({
        value: agent.id,
        code: agent.id.toUpperCase(),
        label: agent.label,
        description: agent.description || agent.path || undefined,
        badge,
      });
    }

    const picked = await openSelectPickerSwal({
      title: isKm ? "ជ្រើសរើស Local AI Agent" : "Choose Local AI Agent",
      subtitle: isKm
        ? "រើស Agent លើកុំព្យូទ័រសម្រាប់ដំណើរការការងារ Autopilot ទាំងអស់។"
        : "Pick which local AI agent on this computer powers your Autopilot jobs.",
      currentValue: config.localAiAgent || "auto",
      options,
      lang,
    });
    if (picked !== null) {
      const changed = picked !== (config.localAiAgent || "auto");
      setConfig({
        ...config,
        localAiAgent: picked,
        localAiModel: changed ? "" : config.localAiModel || "",
        localAiEffort: changed ? "" : config.localAiEffort || "",
      });
    }
  };

  const activeLocalModelLabel = useMemo(() => {
    const agentKey = config?.localAiAgent || "auto";
    const cached = modelCache[agentKey] ?? [];
    return formatModelAndEffortLabel(
      config?.localAiModel || "",
      config?.localAiEffort || "",
      cached,
      t("auto.aiLocalModelDefault"),
    );
  }, [config?.localAiModel, config?.localAiEffort, config?.localAiAgent, modelCache, t]);

  const pickEffortForModel = async (
    baseName: string,
    currentEffort: string,
    isKm: boolean,
  ): Promise<string | null> => {
    const effortOptions: SelectPickerOption[] = [
      {
        value: "",
        code: "AUTO",
        label: formatEffortDisplay("", lang),
        description: isKm
          ? "ប្រើកម្រិតគិតលំនាំដើមរបស់ម៉ូដែល។"
          : "Use the model's default reasoning effort.",
        badge: isKm ? "ណែនាំ" : "Recommended",
      },
      {
        value: "low",
        code: "LOW",
        label: formatEffortDisplay("low", lang),
        description: isKm
          ? "ឆ្លើយលឿនបំផុត សមសម្រាប់ព័ត៌មានខ្លី និង QA។"
          : "Fastest response time, great for quick news and checks.",
      },
      {
        value: "medium",
        code: "MED",
        label: formatEffortDisplay("medium", lang),
        description: isKm
          ? "តុល្យភាពល្អរវាងល្បឿន និងគុណភាព។"
          : "Balanced speed and writing quality.",
      },
      {
        value: "high",
        code: "HIGH",
        label: formatEffortDisplay("high", lang),
        description: isKm
          ? "គិតជ្រៅ និងសរសេរបានច្បាស់លាស់បំផុត។"
          : "Deepest reasoning and highest writing quality.",
      },
    ];
    return openSelectPickerSwal({
      title: isKm ? `ជ្រើសរើសកម្រិត Effort · ${baseName}` : `Choose Effort · ${baseName}`,
      subtitle: isKm
        ? "ជំហានទី ២/២៖ រើសកម្រិតគិត (Effort) សម្រាប់ម៉ូដែលនេះ។"
        : "Step 2/2: Pick reasoning effort for this model.",
      currentValue: currentEffort,
      options: effortOptions,
      lang,
      width: "520px",
    });
  };

  const handlePickLocalModel = async () => {
    if (!config || loadingModels) return;
    const isKm = lang === "km";
    const agentKey = config.localAiAgent || "auto";
    let models: LocalAgentModelItem[] = [];
    let resolvedAgentLabel = activeLocalAgentLabel;

    setLoadingModels(true);
    try {
      const res = await listLocalAgentModels(agentKey);
      models = res.models ?? [];
      if (res.agentLabel) {
        resolvedAgentLabel = res.agentLabel;
      }
      setModelCache((prev) => ({ ...prev, [agentKey]: models }));
    } catch {
      models = modelCache[agentKey] ?? [];
    } finally {
      setLoadingModels(false);
    }

    const currentModel = (config.localAiModel || "").trim();
    const currentEffort = (config.localAiEffort || "").trim();
    const groups = groupLocalAgentModels(models);

    let activeGroupKey = "";
    for (const grp of groups) {
      if (grp.variants.some((v) => v.id === currentModel)) {
        activeGroupKey = grp.key;
        break;
      }
    }

    const step1Options: SelectPickerOption[] = [
      {
        value: "__auto__",
        code: "AUTO",
        label: t("auto.aiLocalModelDefault"),
        description: isKm
          ? "ប្រើម៉ូដែលលំនាំដើមរបស់ Agent ដោយស្វ័យប្រវត្តិ។"
          : "Let the selected Local AI Agent choose its default model automatically.",
        badge: isKm ? "ណែនាំ" : "Recommended",
      },
    ];

    for (const grp of groups) {
      const effortNames = grp.variants
        .map((v) => v.effortLabel)
        .filter((e) => e.length > 0);
      let desc = grp.variants[0]?.id ?? grp.baseLabel;
      if (effortNames.length > 1) {
        const prefix = isKm ? "កម្រិត Effort៖ " : "Efforts: ";
        desc = prefix + effortNames.join(" · ");
      }
      step1Options.push({
        value: `group::${grp.key}`,
        label: grp.baseLabel,
        description: desc,
        badge: grp.badge,
      });
    }

    if (currentModel && !activeGroupKey) {
      step1Options.push({
        value: `raw::${currentModel}`,
        code: "CUSTOM",
        label: currentModel,
        description: isKm ? "ម៉ូដែលផ្ទាល់ខ្លួនដែលកំពុងប្រើ" : "Current custom model",
      });
    }

    step1Options.push({
      value: "__custom__",
      code: "EDIT",
      label: isKm ? "បញ្ចូលឈ្មោះម៉ូដែលផ្ទាល់ខ្លួន..." : "Enter custom model ID...",
      description: isKm
        ? "វាយឈ្មោះម៉ូដែលផ្ទាល់ (ឧ. sonnet, gpt-5.4, qwen3:14b)"
        : "Type any exact model ID supported by your agent (e.g. sonnet, gpt-5.4, qwen3:14b).",
    });

    let currentStep1Value = "__auto__";
    if (activeGroupKey) {
      currentStep1Value = `group::${activeGroupKey}`;
    } else if (currentModel) {
      currentStep1Value = `raw::${currentModel}`;
    }

    const pickedModel = await openSelectPickerSwal({
      title: isKm ? "ជ្រើសរើសម៉ូដែល AI" : "Choose AI Model",
      subtitle: isKm
        ? `ជំហានទី ១/២៖ រើសម៉ូដែលសម្រាប់ ${resolvedAgentLabel} (រួមទាំង BYOM Studio)`
        : `Step 1/2: Pick a model for ${resolvedAgentLabel} (includes BYOM Studio)`,
      currentValue: currentStep1Value,
      options: step1Options,
      lang,
      width: "560px",
    });
    if (pickedModel === null) return;

    if (pickedModel === "__auto__") {
      setConfig({
        ...config,
        localAiModel: "",
        localAiEffort: "",
      });
      return;
    }

    if (pickedModel === "__custom__") {
      const customResult = await studioSwal.fire({
        title: isKm ? "បញ្ចូលឈ្មោះម៉ូដែល" : "Enter Model ID",
        input: "text",
        inputValue: currentModel,
        inputPlaceholder: "e.g. sonnet, gpt-5.4, byom/gpt-6-luna-high",
        showCancelButton: true,
        confirmButtonText: isKm ? "បន្តរើស Effort" : "Next: Effort",
        cancelButtonText: isKm ? "បោះបង់" : "Cancel",
      });
      if (!customResult.isConfirmed) return;
      const customId = String(customResult.value ?? "").trim();
      if (!customId) {
        setConfig({ ...config, localAiModel: "", localAiEffort: "" });
        return;
      }
      const effortChoice = await pickEffortForModel(customId, currentEffort, isKm);
      if (effortChoice === null) return;
      setConfig({
        ...config,
        localAiModel: customId,
        localAiEffort: effortChoice,
      });
      return;
    }

    if (pickedModel.startsWith("raw::")) {
      const rawId = pickedModel.slice("raw::".length);
      const effortChoice = await pickEffortForModel(rawId, currentEffort, isKm);
      if (effortChoice === null) return;
      setConfig({
        ...config,
        localAiModel: rawId,
        localAiEffort: effortChoice,
      });
      return;
    }

    const chosenGroupKey = pickedModel.slice("group::".length);
    const chosenGroup = groups.find((g) => g.key === chosenGroupKey);
    if (!chosenGroup || chosenGroup.variants.length === 0) return;

    const hasNamedEfforts =
      chosenGroup.variants.length > 1 ||
      (chosenGroup.variants.length === 1 && chosenGroup.variants[0].effortLabel !== "");

    if (hasNamedEfforts) {
      const variantOptions: SelectPickerOption[] = chosenGroup.variants.map((v) => ({
        value: v.id,
        code: (v.effortLabel || "STD").toUpperCase(),
        label: formatEffortDisplay(v.effortKey || v.effortLabel, lang),
        description: v.id,
        badge: chosenGroup.badge,
      }));
      const pickedVariantId = await openSelectPickerSwal({
        title: isKm
          ? `ជ្រើសរើសកម្រិត Effort · ${chosenGroup.baseLabel}`
          : `Choose Effort · ${chosenGroup.baseLabel}`,
        subtitle: isKm
          ? "ជំហានទី ២/២៖ រើសកម្រិតគិត (Effort) សម្រាប់ម៉ូដែលនេះ។"
          : "Step 2/2: Pick reasoning effort for this model.",
        currentValue: currentModel,
        options: variantOptions,
        lang,
        width: "520px",
      });
      if (pickedVariantId === null) return;
      const chosenVariant = chosenGroup.variants.find((v) => v.id === pickedVariantId);
      setConfig({
        ...config,
        localAiModel: pickedVariantId,
        localAiEffort: chosenVariant?.effortKey ?? "",
      });
      return;
    }

    const singleVariant = chosenGroup.variants[0];
    const effortChoice = await pickEffortForModel(
      chosenGroup.baseLabel,
      currentEffort,
      isKm,
    );
    if (effortChoice === null) return;
    setConfig({
      ...config,
      localAiModel: singleVariant.id,
      localAiEffort: effortChoice,
    });
  };

  const activeVoiceStyleMeta = useMemo(() => {
    const current = (config?.newsVoiceStyle || "").trim();
    const matched = tonePresets.find((tp) => tp.prompt === current);
    if (matched) {
      return {
        label: matched.labelKm || matched.labelEn,
        desc: matched.vibeKm || matched.vibeEn,
      };
    }
    if (current) {
      return {
        label: "រចនាប័ទ្មផ្ទាល់ខ្លួន",
        desc: current,
      };
    }
    return {
      label: "រចនាប័ទ្មលំនាំដើមរបស់ Studio",
      desc: "ប្រើសំនៀងលំនាំដើមរបស់កម្មវិធី (1.0×)",
    };
  }, [config?.newsVoiceStyle, tonePresets]);

  const handlePickNewsVoiceStyle = async () => {
    if (!config) return;
    const options: SelectPickerOption[] = [
      {
        value: "",
        code: "AUTO",
        label: "រចនាប័ទ្មលំនាំដើមរបស់ Studio",
        description:
          "ប្រើសំនៀងលំនាំដើមរបស់កម្មវិធី (បងប្រុសភ្នំពេញ ធម្មជាតិ 1.0×) ដោយស្វ័យប្រវត្តិ។",
        badge: "ណែនាំ",
      },
    ];

    for (const tp of tonePresets) {
      options.push({
        value: tp.prompt,
        code: `${tp.defaultSpeed}x`,
        label: tp.labelKm || tp.labelEn,
        description: tp.vibeKm || tp.vibeEn,
        badge: tp.labelEn,
      });
    }

    const currentStyle = config.newsVoiceStyle || "";
    if (
      currentStyle &&
      !tonePresets.some((tp) => tp.prompt === currentStyle)
    ) {
      options.push({
        value: currentStyle,
        code: "CUSTOM",
        label: "រចនាប័ទ្មផ្ទាល់ខ្លួន",
        description: currentStyle,
      });
    }

    const picked = await openSelectPickerSwal({
      title: "ជ្រើសរើសរចនាប័ទ្មសំឡេង (Voice Style / Tone)",
      subtitle:
        "រើសសំនៀង និងអារម្មណ៍សំឡេងសម្រាប់អានព័ត៌មាន ដើម្បីឱ្យស្តាប់ទៅធម្មជាតិ និងត្រូវនឹងប្រភេទមាតិកា។",
      currentValue: currentStyle,
      options,
      lang: "km",
      width: "560px",
    });
    if (picked !== null) {
      setConfig({ ...config, newsVoiceStyle: picked });
      setNewsVoicePath("");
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
          {/* Autopilot AI Engine Picker (Applies to All Autopilot Jobs) */}
          <section className="studio-card p-4 space-y-3">
            <div className="flex flex-wrap items-start justify-between gap-3">
              <div className="flex items-start gap-2.5">
                <span className="h-6 w-6 rounded-[3px] bg-[var(--studio-indigo-soft)] border border-[var(--studio-indigo-border)] text-[var(--studio-primary)] flex items-center justify-center shrink-0 mt-0.5">
                  <Bot className="h-3.5 w-3.5" />
                </span>
                <div>
                  <div className="text-xs font-semibold text-[var(--studio-ink)] khmer-safe">
                    {t("auto.aiEngineTitle")}
                  </div>
                  <p className="text-[11px] text-[var(--studio-muted)] mt-0.5 khmer-safe">
                    {t("auto.aiEngineDesc")}
                  </p>
                </div>
              </div>

              <div className="flex flex-wrap items-center gap-2">
                <span
                  className={`inline-flex items-center gap-1.5 px-2.5 py-1 rounded-[3px] text-[11px] font-medium border ${
                    localAgents.length > 0
                      ? "bg-[#F0FDF4] border-[#BBF7D0] text-[#15803D]"
                      : "bg-[#FFFBEB] border-[#FDE68A] text-[#B45309]"
                  }`}
                >
                  <span
                    className={`h-1.5 w-1.5 rounded-full ${
                      localAgents.length > 0 ? "bg-[#16A34A]" : "bg-[#D97706]"
                    }`}
                  />
                  <span className="khmer-safe">
                    {localAgents.length > 0
                      ? `${t("auto.aiLocalReady")} (${localAgents.length})`
                      : t("auto.aiLocalMissing")}
                  </span>
                </span>
                <button
                  type="button"
                  onClick={() => navigate("/settings")}
                  className="h-7 inline-flex items-center gap-1 px-2.5 rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[11px] font-medium text-[var(--studio-ink)]"
                >
                  <span className="khmer-safe">{t("auto.aiManageAgents")}</span>
                  <ArrowRight className="h-3 w-3" />
                </button>
              </div>
            </div>

            <div className="flex flex-wrap items-center justify-between gap-3 pt-1">
              <div className="inline-flex flex-wrap items-center gap-1.5">
                {(
                  [
                    { id: "local_agent", label: t("auto.aiEngineLocal") },
                    { id: "auto", label: t("auto.aiEngineAuto") },
                    { id: "gemini_web", label: t("auto.aiEngineGemini") },
                  ] as const
                ).map((opt) => {
                  const selected = (config.aiEngine || "auto") === opt.id;
                  return (
                    <button
                      key={opt.id}
                      type="button"
                      onClick={() =>
                        setConfig({
                          ...config,
                          aiEngine: opt.id,
                          newsUseGeminiWeb: opt.id !== "local_agent",
                        })
                      }
                      className={`h-8 px-3 rounded-[3px] text-xs font-medium border transition-colors khmer-safe ${
                        selected
                          ? "bg-[var(--studio-primary)] border-[var(--studio-primary)] text-white"
                          : "bg-white border-[var(--studio-border-strong)] text-[var(--studio-ink)] hover:bg-[var(--studio-surface-subtle)]"
                      }`}
                    >
                      {opt.label}
                    </button>
                  );
                })}
              </div>

              {(config.aiEngine || "auto") !== "gemini_web" && (
                <div className="flex flex-wrap items-center gap-3">
                  <div className="flex items-center gap-2">
                    <span className="text-[11px] font-medium text-[var(--studio-secondary)] khmer-safe">
                      {t("auto.aiLocalAgentLabel")}:
                    </span>
                    <button
                      type="button"
                      onClick={() => void handlePickLocalAgent()}
                      className="h-8 inline-flex items-center gap-2 px-2.5 rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-xs font-medium text-[var(--studio-ink)] khmer-safe"
                    >
                      <span>{activeLocalAgentLabel}</span>
                      <ChevronDown className="h-3.5 w-3.5 text-[var(--studio-muted)] shrink-0" />
                    </button>
                  </div>

                  <div className="flex items-center gap-2">
                    <span className="text-[11px] font-medium text-[var(--studio-secondary)] khmer-safe">
                      {t("auto.aiLocalModelLabel")}:
                    </span>
                    <button
                      type="button"
                      disabled={loadingModels}
                      onClick={() => void handlePickLocalModel()}
                      className="h-8 inline-flex items-center gap-2 px-2.5 rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] disabled:opacity-60 text-xs font-medium text-[var(--studio-ink)] khmer-safe"
                    >
                      {loadingModels && (
                        <Loader2 className="h-3 w-3 animate-spin text-[var(--studio-primary)] shrink-0" />
                      )}
                      <span className="max-w-[220px] truncate">{activeLocalModelLabel}</span>
                      <ChevronDown className="h-3.5 w-3.5 text-[var(--studio-muted)] shrink-0" />
                    </button>
                  </div>
                </div>
              )}
            </div>
          </section>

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

                {/* Enable Auto News Research + Voice News (TTS) + News as Video */}
                <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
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
                      <div className="font-semibold text-[var(--studio-ink)] inline-flex items-center gap-1.5 khmer-safe">
                        <Volume2 className="h-3.5 w-3.5 text-[var(--studio-primary)]" />
                        {t("auto.newsVoiceLabel")}
                      </div>
                      <div className="text-[11px] text-[var(--studio-muted)] khmer-safe">
                        {t("auto.newsVoiceHint")}
                      </div>
                    </div>
                    <input
                      type="checkbox"
                      checked={Boolean(config.newsVoiceEnabled)}
                      onChange={(e) =>
                        setConfig({
                          ...config,
                          newsVoiceEnabled: e.target.checked,
                        })
                      }
                      className="h-4 w-4 mt-0.5 rounded border-[var(--studio-border-strong)] accent-[var(--studio-primary)] shrink-0"
                    />
                  </label>

                  <label className="flex items-start justify-between gap-3 p-3.5 rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]/50 cursor-pointer">
                    <div className="space-y-0.5">
                      <div className="font-semibold text-[var(--studio-ink)] inline-flex items-center gap-1.5 khmer-safe">
                        <Clapperboard className="h-3.5 w-3.5 text-[var(--studio-primary)]" />
                        {t("auto.newsVideoLabel")}
                      </div>
                      <div className="text-[11px] text-[var(--studio-muted)] khmer-safe">
                        {t("auto.newsVideoHint")}
                      </div>
                    </div>
                    <input
                      type="checkbox"
                      checked={Boolean(config.newsVideoEnabled)}
                      onChange={(e) =>
                        setConfig({
                          ...config,
                          newsVideoEnabled: e.target.checked,
                        })
                      }
                      className="h-4 w-4 mt-0.5 rounded border-[var(--studio-border-strong)] accent-[var(--studio-primary)] shrink-0"
                    />
                  </label>
                </div>

                {/* News as Video Settings Card (shown when News as Video is checked) */}
                {config.newsVideoEnabled && (
                  <div className="rounded-[4px] border border-[var(--studio-indigo-border)] bg-white overflow-hidden shadow-[0_1px_2px_rgba(15,23,42,0.04)]">
                    <div className="px-4 py-2.5 bg-[var(--studio-indigo-soft)]/55 border-b border-[var(--studio-border)] flex flex-wrap items-center justify-between gap-2">
                      <div className="flex items-center gap-2.5 min-w-0">
                        <span className="h-6 w-6 rounded-[3px] bg-[var(--studio-primary)] text-white flex items-center justify-center shrink-0">
                          <Clapperboard className="h-3.5 w-3.5" />
                        </span>
                        <div className="flex flex-wrap items-center gap-2 min-w-0">
                          <span className="text-xs font-semibold text-[var(--studio-ink)] khmer-safe">
                            {t("auto.newsVideoConfigTitle")}
                          </span>
                          <span className="px-1.5 py-0.5 rounded-[2px] bg-white border border-[var(--studio-indigo-border)] text-[10px] font-mono font-semibold text-[var(--studio-indigo-ink)]">
                            {formatNewsStyleBadge(config.newsVideoStyle || "AUTO")} · {config.newsVideoFormat || "9:16"} · $0 Local
                          </span>
                        </div>
                      </div>
                      <span className="text-[11px] text-[var(--studio-muted)]">
                        Gemini Text-to-Speech · Dry Voice · No Outro SFX
                      </span>
                    </div>

                    <div className="p-4 space-y-3.5">
                      <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
                        <div className="space-y-1">
                          <span className="block text-[11px] font-semibold text-[var(--studio-secondary)] khmer-safe">
                            {t("auto.newsVideoStyleLabel")}
                          </span>
                          {(() => {
                            const activeNewsStyle = getNewsVideoStyleOption(
                              config.newsVideoStyle || "AUTO",
                            );
                            const activeStyleLabel =
                              lang === "km"
                                ? activeNewsStyle.labelKm
                                : activeNewsStyle.labelEn;
                            const activeStyleDesc =
                              lang === "km"
                                ? activeNewsStyle.descKm
                                : activeNewsStyle.descEn;
                            return (
                              <>
                                <button
                                  type="button"
                                  onClick={() => void handlePickNewsVideoStyle()}
                                  className="w-full h-9 px-2.5 rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] hover:border-[var(--studio-primary)] text-xs text-[var(--studio-ink)] flex items-center justify-between gap-2 transition-colors text-left"
                                >
                                  <span className="flex items-center gap-2 min-w-0">
                                    <span className="px-1.5 py-0.5 rounded-[2px] bg-[var(--studio-indigo-soft)] border border-[var(--studio-indigo-border)] font-mono text-[10px] font-bold text-[var(--studio-indigo-ink)] shrink-0">
                                      {activeNewsStyle.code}
                                    </span>
                                    <span className="truncate font-medium khmer-safe">
                                      {activeStyleLabel}
                                    </span>
                                  </span>
                                  <span className="inline-flex items-center gap-1 text-[11px] font-medium text-[var(--studio-primary)] shrink-0 khmer-safe">
                                    {t("auto.newsVideoStylePick")}
                                    <ChevronDown className="h-3.5 w-3.5" />
                                  </span>
                                </button>
                                <p className="text-[11px] text-[var(--studio-muted)] leading-snug khmer-safe">
                                  {activeStyleDesc}
                                </p>
                              </>
                            );
                          })()}
                        </div>

                        <div className="space-y-1">
                          <span className="block text-[11px] font-semibold text-[var(--studio-secondary)] khmer-safe">
                            {t("auto.newsVideoFormatLabel")}
                          </span>
                          <div className="grid grid-cols-2 gap-1.5">
                            {([
                              { id: "9:16", label: "9:16 Reel" },
                              { id: "16:9", label: "16:9 Wide" },
                            ] as const).map((fmt) => {
                              const active = (config.newsVideoFormat || "9:16") === fmt.id;
                              return (
                                <button
                                  key={fmt.id}
                                  type="button"
                                  onClick={() =>
                                    setConfig({ ...config, newsVideoFormat: fmt.id })
                                  }
                                  className={`h-9 rounded-[3px] border text-xs font-medium transition-colors ${
                                    active
                                      ? "bg-[var(--studio-indigo-soft)] border-[var(--studio-primary)] text-[var(--studio-indigo-ink)] font-semibold"
                                      : "bg-white border-[var(--studio-border-strong)] text-[var(--studio-secondary)] hover:bg-[var(--studio-surface-subtle)]"
                                  }`}
                                >
                                  {fmt.label}
                                </button>
                              );
                            })}
                          </div>
                        </div>

                        <div className="space-y-1">
                          <span className="block text-[11px] font-semibold text-[var(--studio-secondary)] khmer-safe">
                            {t("auto.newsVideoDurationLabel")}
                          </span>
                          <div className="grid grid-cols-3 gap-1.5">
                            {(["45-60s", "60-90s", "2-4m"] as const).map((dur) => {
                              const active = (config.newsVideoDuration || "45-60s") === dur;
                              return (
                                <button
                                  key={dur}
                                  type="button"
                                  onClick={() =>
                                    setConfig({ ...config, newsVideoDuration: dur })
                                  }
                                  className={`h-9 rounded-[3px] border text-xs font-mono font-medium transition-colors ${
                                    active
                                      ? "bg-[var(--studio-indigo-soft)] border-[var(--studio-primary)] text-[var(--studio-indigo-ink)] font-semibold"
                                      : "bg-white border-[var(--studio-border-strong)] text-[var(--studio-secondary)] hover:bg-[var(--studio-surface-subtle)]"
                                  }`}
                                >
                                  {dur}
                                </button>
                              );
                            })}
                          </div>
                        </div>
                      </div>

                      <label className="flex items-center gap-2.5 pt-2.5 border-t border-[var(--studio-border)] cursor-pointer">
                        <input
                          type="checkbox"
                          checked={config.newsVideoScheduleAfter ?? true}
                          onChange={(e) =>
                            setConfig({
                              ...config,
                              newsVideoScheduleAfter: e.target.checked,
                            })
                          }
                          className="h-3.5 w-3.5 rounded accent-[var(--studio-primary)] shrink-0"
                        />
                        <span className="text-xs font-medium text-[var(--studio-ink)] khmer-safe">
                          {t("auto.newsVideoScheduleLabel")}
                        </span>
                      </label>
                    </div>
                  </div>
                )}

                {/* Voice & Voice Style Picker (shown when Voice News TTS is checked) */}
                {config.newsVoiceEnabled && (() => {
                  const normalizedNewsVoice =
                    config.newsVoice === "Gemini-Desktop-Listen"
                      ? "Gemini-Desktop-TTS"
                      : config.newsVoice || "";
                  const activeVoice =
                    voiceCatalog.find((v) => v.id === normalizedNewsVoice) ||
                    voiceCatalog.find((v) => v.isDefault) ||
                    voiceCatalog[0] ||
                    null;
                  const activeFormat = config.newsVoiceFormat || "ogg";
                  const activeTone = tonePresets.find(
                    (tp) => tp.prompt === (config.newsVoiceStyle || ""),
                  );
                  const playNewsPreview = async (refresh = false) => {
                    if (!activeVoice) return;
                    if (!refresh && previewingNewsVoice && newsPreviewAudio) {
                      newsPreviewAudio.pause();
                      setPreviewingNewsVoice(false);
                      setNewsPreviewAudio(null);
                      return;
                    }
                    if (newsPreviewAudio) {
                      newsPreviewAudio.pause();
                      setNewsPreviewAudio(null);
                    }
                    try {
                      setPreviewingNewsVoice(true);
                      const base = voicePreviewUrl(activeVoice.id, {
                        refresh,
                        style: config.newsVoiceStyle || "",
                      });
                      const src = refresh ? `${base}&_t=${Date.now()}` : base;
                      const audio = new Audio(src);
                      setNewsPreviewAudio(audio);
                      audio.onended = () => {
                        setPreviewingNewsVoice(false);
                        setNewsPreviewAudio(null);
                      };
                      audio.onerror = () => {
                        setPreviewingNewsVoice(false);
                        setNewsPreviewAudio(null);
                      };
                      await audio.play();
                    } catch {
                      setPreviewingNewsVoice(false);
                      setNewsPreviewAudio(null);
                    }
                  };

                  return (
                    <div className="rounded-[4px] border border-[var(--studio-indigo-border)] bg-white overflow-hidden shadow-[0_1px_2px_rgba(15,23,42,0.04)]">
                      {/* Header Bar */}
                      <div className="px-4 py-2.5 bg-[var(--studio-indigo-soft)]/55 border-b border-[var(--studio-border)] flex flex-wrap items-center justify-between gap-2">
                        <div className="flex items-center gap-2.5 min-w-0">
                          <span className="h-6 w-6 rounded-[3px] bg-[var(--studio-primary)] text-white flex items-center justify-center shrink-0">
                            <Volume2 className="h-3.5 w-3.5" />
                          </span>
                          <div className="flex flex-wrap items-center gap-2 min-w-0">
                            <span className="text-xs font-semibold text-[var(--studio-ink)] khmer-safe">
                              {t("auto.newsVoiceSelectLabel")}
                            </span>
                            <span className="px-1.5 py-0.5 rounded-[2px] bg-white border border-[var(--studio-indigo-border)] text-[10px] font-mono font-semibold text-[var(--studio-indigo-ink)] uppercase">
                              .{activeFormat}
                            </span>
                          </div>
                        </div>

                        <button
                          type="button"
                          onClick={() => setVoicePickerOpen(true)}
                          className="h-7 inline-flex items-center gap-1.5 px-2.5 rounded-[3px] border border-[var(--studio-indigo-border)] bg-white hover:bg-[var(--studio-indigo-soft)] text-[11px] font-semibold text-[var(--studio-primary)] transition-colors khmer-safe"
                        >
                          <span>
                            {t("voice.allVoicesTitle")} ({voiceCatalog.length})
                          </span>
                          <ChevronRight className="h-3 w-3" />
                        </button>
                      </div>

                      {/* Body */}
                      <div className="p-4 space-y-4">
                        <div className="grid grid-cols-1 lg:grid-cols-12 gap-4 items-stretch">
                          {/* Active Speaker Card */}
                          <div className="lg:col-span-7 flex flex-col justify-between p-3 rounded-[4px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]/40 hover:border-[var(--studio-primary)]/40 transition-colors gap-3">
                            <div className="flex items-center justify-between gap-3">
                              <button
                                type="button"
                                onClick={() => setVoicePickerOpen(true)}
                                className="flex items-center gap-3 min-w-0 text-left flex-1 group"
                              >
                                <span
                                  className="h-10 w-10 rounded-full flex items-center justify-center shrink-0 border border-black/10 shadow-xs"
                                  style={{
                                    backgroundColor: activeVoice?.badgeColor
                                      ? `${activeVoice.badgeColor}20`
                                      : "var(--studio-indigo-soft)",
                                  }}
                                >
                                  <span
                                    className="h-3.5 w-3.5 rounded-full"
                                    style={{
                                      backgroundColor:
                                        activeVoice?.badgeColor ||
                                        "var(--studio-primary)",
                                    }}
                                  />
                                </span>

                                <div className="min-w-0 space-y-0.5">
                                  <div className="flex items-center gap-1.5 flex-wrap">
                                    <span className="text-[13px] font-semibold text-[var(--studio-ink)] group-hover:text-[var(--studio-primary)] transition-colors truncate khmer-safe">
                                      {activeVoice
                                        ? lang === "km" && activeVoice.nameKm
                                          ? activeVoice.nameKm
                                          : activeVoice.name
                                        : t("auto.newsVoiceDefault")}
                                    </span>
                                    {activeVoice && (
                                      <span className="px-1.5 py-0.5 rounded-[2px] bg-white border border-[var(--studio-border)] text-[10px] font-medium text-[var(--studio-secondary)] capitalize">
                                        {activeVoice.gender} · {activeVoice.engine}
                                      </span>
                                    )}
                                  </div>
                                  <div className="text-[11px] text-[var(--studio-muted)] truncate khmer-safe">
                                    {activeVoice
                                      ? (lang === "km" && activeVoice.vibeKm
                                          ? activeVoice.vibeKm
                                          : activeVoice.vibeEn) || activeVoice.accentTag
                                      : "Click to choose a Khmer TTS speaker"}
                                  </div>
                                </div>
                              </button>

                              {activeVoice && (
                                <div className="flex items-center gap-1.5 shrink-0">
                                  <button
                                    type="button"
                                    onClick={() => void playNewsPreview(false)}
                                    className={`h-8 px-3 rounded-[3px] text-xs font-semibold inline-flex items-center gap-1.5 transition-colors khmer-safe ${
                                      previewingNewsVoice
                                        ? "bg-[var(--studio-primary)] text-white"
                                        : "border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)]"
                                    }`}
                                  >
                                    {previewingNewsVoice ? (
                                      <Pause className="h-3 w-3 fill-current" />
                                    ) : (
                                      <Play className="h-3 w-3 fill-current" />
                                    )}
                                    <span>
                                      {previewingNewsVoice
                                        ? t("voice.stopPreview")
                                        : t("voice.preview")}
                                    </span>
                                  </button>

                                  <button
                                    type="button"
                                    title={t("voice.rebuildPreview")}
                                    aria-label={t("voice.rebuildPreview")}
                                    onClick={() => void playNewsPreview(true)}
                                    className="h-8 w-8 rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-secondary)] hover:text-[var(--studio-ink)] inline-flex items-center justify-center transition-colors"
                                  >
                                    <RefreshCw className="h-3.5 w-3.5" />
                                  </button>
                                </div>
                              )}
                            </div>
                          </div>

                          {/* Voice Style / Tone */}
                          <div className="lg:col-span-5 flex flex-col justify-between p-3 rounded-[4px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]/40 gap-2">
                            <div className="flex items-center justify-between gap-2">
                              <span className="text-[11px] font-semibold text-[var(--studio-secondary)] inline-flex items-center gap-1.5 khmer-safe">
                                <SlidersHorizontal className="h-3 w-3 text-[var(--studio-primary)]" />
                                {t("auto.newsVoiceStyleLabel")}
                              </span>
                              {activeTone && (
                                <span className="text-[10px] font-mono text-[var(--studio-muted)]">
                                  {activeTone.defaultSpeed}x
                                </span>
                              )}
                            </div>

                            <button
                              type="button"
                              onClick={() => void handlePickNewsVoiceStyle()}
                              className="w-full min-h-9 px-2.5 py-1.5 rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-left flex items-center justify-between gap-2 transition-colors"
                            >
                              <div className="min-w-0">
                                <div className="text-xs font-medium text-[var(--studio-ink)] truncate khmer-safe">
                                  {activeVoiceStyleMeta.label}
                                </div>
                                <div className="text-[11px] text-[var(--studio-muted)] truncate khmer-safe">
                                  {activeVoiceStyleMeta.desc}
                                </div>
                              </div>
                              <ChevronDown className="h-3.5 w-3.5 text-[var(--studio-muted)] shrink-0" />
                            </button>
                          </div>
                        </div>

                        {/* Telegram Audio Format Selector */}
                        <div className="pt-3.5 border-t border-[var(--studio-border)] space-y-2">
                          <div className="flex items-center justify-between gap-2">
                            <span className="text-[11px] font-semibold text-[var(--studio-secondary)] khmer-safe">
                              {t("auto.newsVoiceFormatLabel")}
                            </span>
                            <span className="text-[10px] text-[var(--studio-muted)]">
                              Telegram Voice / Audio Output
                            </span>
                          </div>

                          <div className="grid grid-cols-1 sm:grid-cols-3 gap-2">
                            {([
                              {
                                id: "ogg",
                                label: ".ogg",
                                title: "Voice Note",
                                hint: "Default · Telegram waveform",
                              },
                              {
                                id: "mp3",
                                label: ".mp3",
                                title: "Audio File",
                                hint: "Universal playback",
                              },
                              {
                                id: "wav",
                                label: ".wav",
                                title: "Lossless",
                                hint: "Uncompressed studio",
                              },
                            ] as const).map((fmt) => {
                              const active = activeFormat === fmt.id;
                              return (
                                <label
                                  key={fmt.id}
                                  className={`flex items-center justify-between gap-2.5 px-3 py-2.5 rounded-[4px] border cursor-pointer transition-all ${
                                    active
                                      ? "bg-[var(--studio-indigo-soft)]/80 border-[var(--studio-primary)] shadow-[0_1px_2px_rgba(79,70,229,0.08)]"
                                      : "bg-white border-[var(--studio-border)] hover:border-[var(--studio-border-strong)] hover:bg-[var(--studio-surface-subtle)]/50"
                                  }`}
                                >
                                  <span className="flex items-center gap-2.5 min-w-0">
                                    <input
                                      type="checkbox"
                                      checked={active}
                                      onChange={() => {
                                        setConfig({ ...config, newsVoiceFormat: fmt.id });
                                        setNewsVoicePath("");
                                      }}
                                      className="h-3.5 w-3.5 rounded accent-[var(--studio-primary)] shrink-0"
                                    />
                                    <span className="min-w-0">
                                      <span className="flex items-center gap-1.5">
                                        <span className="font-mono text-xs font-semibold text-[var(--studio-ink)]">
                                          {fmt.label}
                                        </span>
                                        <span
                                          className={`text-[11px] font-medium ${
                                            active
                                              ? "text-[var(--studio-indigo-ink)]"
                                              : "text-[var(--studio-secondary)]"
                                          }`}
                                        >
                                          {fmt.title}
                                        </span>
                                      </span>
                                      <span className="block text-[10px] text-[var(--studio-muted)] truncate">
                                        {fmt.hint}
                                      </span>
                                    </span>
                                  </span>
                                </label>
                              );
                            })}
                          </div>
                        </div>
                      </div>

                      <VoicePickerModal
                        open={voicePickerOpen}
                        voices={voiceCatalog}
                        selectedVoiceId={normalizedNewsVoice}
                        voiceStyle={config.newsVoiceStyle || ""}
                        onSelect={(v) => {
                          setConfig({ ...config, newsVoice: v.id });
                          setNewsVoicePath("");
                        }}
                        onClose={() => setVoicePickerOpen(false)}
                      />
                    </div>
                  );
                })()}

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

                {/* Checkboxes: Post to Facebook Pages & Telegram Channels only */}
                <div className="space-y-3 pt-4 border-t border-[var(--studio-border)]">
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <div>
                      <div className="font-semibold text-[var(--studio-ink)] khmer-safe">
                        {t("auto.channelsLabel")} (
                        {selectedNewsDestIds.length > 0
                          ? `${selectedNewsDestIds.length} ${t("auto.selectedCount")}`
                          : t("auto.allEnabledFallback")}
                        )
                      </div>
                      <p className="text-[11px] text-[var(--studio-muted)] mt-0.5 khmer-safe">
                        {t("auto.newsDestCheckHint")}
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

                  {newsDestinations.length === 0 ? (
                    <div className="p-4 rounded-[3px] border border-dashed border-[var(--studio-border-strong)] bg-[var(--studio-surface-subtle)] flex flex-wrap items-center justify-between gap-3">
                      <div>
                        <div className="font-semibold text-[var(--studio-ink)] khmer-safe">
                          {t("auto.noChannelsTitle")}
                        </div>
                        <p className="text-[11px] text-[var(--studio-muted)] mt-0.5 khmer-safe">
                          {t("auto.newsLogNoTextDest")}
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

                      {/* Telegram Channels Checkboxes */}
                      <div className="p-3.5 rounded-[3px] border border-[var(--studio-border)] bg-white space-y-2.5">
                        <div className="flex items-center justify-between gap-2">
                          <span className="font-semibold text-[var(--studio-ink)] inline-flex items-center gap-1.5 khmer-safe">
                            <PlatformIcon platform="telegram" size={14} />
                            {t("auto.telegramChannels")} ({telegramDestinations.length})
                          </span>
                          {telegramDestinations.length > 0 && (
                            <div className="flex items-center gap-2 text-[11px]">
                              <button
                                type="button"
                                onClick={() =>
                                  togglePlatformDestinations(telegramDestinations, true)
                                }
                                className="text-[var(--studio-primary)] hover:underline"
                              >
                                {t("auto.selectAll")}
                              </button>
                              <button
                                type="button"
                                onClick={() =>
                                  togglePlatformDestinations(telegramDestinations, false)
                                }
                                className="text-[var(--studio-muted)] hover:underline"
                              >
                                {t("auto.clearAll")}
                              </button>
                            </div>
                          )}
                        </div>
                        {telegramDestinations.length === 0 ? (
                          <div className="text-[11px] text-[var(--studio-muted)]">
                            No Telegram channel connected yet.
                          </div>
                        ) : (
                          <div className="space-y-1.5">
                            {telegramDestinations.map((dest) => {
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
                    </div>
                  )}
                </div>

                {/* Auto-Post Text News Interval (Minutes / Hours) */}
                <div className="space-y-3 pt-4 border-t border-[var(--studio-border)]">
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <span className="font-semibold text-[var(--studio-ink)] inline-flex items-center gap-1.5 khmer-safe">
                      <Clock className="h-3.5 w-3.5 text-[var(--studio-primary)]" />
                      {t("auto.newsWhenTitle")}
                    </span>
                    <span className="text-[11px] font-mono text-[var(--studio-primary)]">
                      {(() => {
                        const mins = config.newsIntervalMinutes ?? 0;
                        if (mins === 0) {
                          return "Smart Auto (60–120m · 2.5h post gap)";
                        }
                        return mins >= 60 && mins % 60 === 0
                          ? `Every ${mins / 60}h (${mins} min)`
                          : `Every ${mins} min`;
                      })()}
                    </span>
                  </div>

                  <div className="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6 gap-2">
                    {NEWS_INTERVAL_OPTIONS.map((opt) => {
                      const active = (config.newsIntervalMinutes ?? 0) === opt.minutes;
                      return (
                        <button
                          key={opt.minutes}
                          type="button"
                          onClick={() =>
                            setConfig({ ...config, newsIntervalMinutes: opt.minutes })
                          }
                          className={`h-9 px-2.5 rounded-[3px] border text-xs font-medium transition-colors khmer-safe ${
                            active
                              ? "bg-[var(--studio-indigo-soft)] border-[var(--studio-primary)] text-[var(--studio-indigo-ink)] font-semibold"
                              : "bg-white border-[var(--studio-border-strong)] text-[var(--studio-ink)] hover:bg-[var(--studio-surface-subtle)]"
                          }`}
                        >
                          {lang === "km" ? opt.labelKm : opt.labelEn}
                        </button>
                      );
                    })}
                  </div>

                  <div className="flex flex-wrap items-center gap-4">
                    <label className="inline-flex items-center gap-2 text-[11px] font-medium text-[var(--studio-secondary)] khmer-safe">
                      <span>{t("auto.newsCustomTimeLabel")}:</span>
                      <input
                        type="number"
                        min={0}
                        max={1440}
                        step={5}
                        value={config.newsIntervalMinutes ?? 0}
                        onChange={(e) => {
                          const raw = Number(e.target.value);
                          const val = Number.isNaN(raw) || raw <= 0 ? 0 : Math.max(10, Math.min(1440, raw));
                          setConfig({ ...config, newsIntervalMinutes: val });
                        }}
                        className="w-20 h-8 px-2.5 rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-xs font-mono text-[var(--studio-ink)]"
                      />
                      <span className="text-[var(--studio-muted)]">min (0 = Smart Auto)</span>
                    </label>

                    <label className="inline-flex items-center gap-2 text-[11px] font-medium text-[var(--studio-secondary)] khmer-safe">
                      <span>{t("auto.newsMaxPerDayLabel")}:</span>
                      <input
                        type="number"
                        min={1}
                        max={12}
                        value={config.newsMaxPerDay || 4}
                        onChange={(e) => {
                          const val = Math.max(1, Math.min(12, Number(e.target.value) || 4));
                          setConfig({ ...config, newsMaxPerDay: val });
                        }}
                        className="w-16 h-8 px-2.5 rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-xs font-mono text-[var(--studio-ink)]"
                      />
                      <span className="text-[var(--studio-muted)]">/ day</span>
                    </label>

                    <div className="inline-flex items-center gap-1.5 text-[11px] font-medium text-[var(--studio-secondary)] khmer-safe">
                      <span>{t("auto.newsActiveHoursLabel")}:</span>
                      <select
                        value={config.newsActiveStartHour ?? 7}
                        onChange={(e) =>
                          setConfig({ ...config, newsActiveStartHour: Number(e.target.value) })
                        }
                        className="h-8 px-2 rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-xs font-mono text-[var(--studio-ink)]"
                      >
                        {Array.from({ length: 24 }, (_, h) => (
                          <option key={h} value={h}>
                            {String(h).padStart(2, "0")}:00
                          </option>
                        ))}
                      </select>
                      <span>–</span>
                      <select
                        value={config.newsActiveEndHour ?? 22}
                        onChange={(e) =>
                          setConfig({ ...config, newsActiveEndHour: Number(e.target.value) })
                        }
                        className="h-8 px-2 rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-xs font-mono text-[var(--studio-ink)]"
                      >
                        {Array.from({ length: 24 }, (_, i) => i + 1).map((h) => (
                          <option key={h} value={h}>
                            {String(h).padStart(2, "0")}:00
                          </option>
                        ))}
                      </select>
                    </div>
                  </div>

                  <p className="text-[11px] text-[var(--studio-muted)] khmer-safe">
                    🛡️ {t("auto.newsQualityNote")}
                  </p>
                </div>

                {/* Actions: Load DevNewsKH + Research via Gemini Web + Post Text Now + Save */}
                <div className="pt-4 border-t border-[var(--studio-border)] flex flex-wrap items-center justify-between gap-3">
                  <div className="flex flex-wrap items-center gap-2">
                    <button
                      type="button"
                      disabled={loadingDevNews}
                      onClick={() => void handleLoadFromDevNewsKH()}
                      className="h-9 inline-flex items-center gap-1.5 px-3.5 rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-xs font-semibold text-[var(--studio-ink)] disabled:opacity-50"
                    >
                      {loadingDevNews ? (
                        <Loader2 className="h-3.5 w-3.5 animate-spin text-[var(--studio-primary)]" />
                      ) : (
                        <Newspaper className="h-3.5 w-3.5 text-[var(--studio-primary)]" />
                      )}
                      <span className="khmer-safe">{t("auto.newsLoadDevNews")}</span>
                    </button>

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
                      disabled={postingNewsText || testingNews}
                      onClick={() => void handleRunNewsAndPostNow()}
                      className="h-9 inline-flex items-center gap-1.5 px-3.5 rounded-[3px] bg-[#16A34A] hover:bg-[#15803D] text-white text-xs font-semibold transition-colors disabled:opacity-50"
                    >
                      {postingNewsText ? (
                        <Loader2 className="h-3.5 w-3.5 animate-spin" />
                      ) : (
                        <Sparkles className="h-3.5 w-3.5" />
                      )}
                      <span className="khmer-safe">
                        {postingNewsText
                          ? t("auto.newsPostingBtn")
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

                {/* @devnewskh Text Post Editor & Publish Results */}
                {(newsDraftText || devNewsHistory.length > 0) && (
                  <div className="pt-4 border-t border-[var(--studio-border)] space-y-3">
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <span className="font-semibold text-[var(--studio-ink)] khmer-safe">
                        {t("auto.newsDraftLabel")} ({newsDraftText.length} chars)
                      </span>
                      <div className="flex flex-wrap items-center gap-1.5">
                        {newsQASummary && (
                          <span className="px-2 py-0.5 rounded-[2px] bg-[#DCFCE7] border border-[#BBF7D0] text-[11px] font-medium text-[#15803D]">
                            ✓ {newsQASummary}
                          </span>
                        )}
                        {newsSource && (
                          <span className="px-2 py-0.5 rounded-[2px] bg-[var(--studio-indigo-soft)] border border-[var(--studio-indigo-border)] text-[11px] font-medium text-[var(--studio-indigo-ink)]">
                            {newsSource}
                          </span>
                        )}
                      </div>
                    </div>

                    {devNewsHistory.length > 1 && (
                      <div className="flex flex-wrap gap-1.5">
                        {devNewsHistory.slice(0, 5).map((item, idx) => (
                          <button
                            key={`${item.runStamp}-${idx}`}
                            type="button"
                            onClick={() => {
                              setNewsDraftText(item.postText);
                              setNewsDraftUrl(item.sourceUrl);
                              setNewsSource(`DevNewsKH (${item.runStamp})`);
                            }}
                            className="h-7 px-2.5 rounded-[3px] border border-[var(--studio-border)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[11px] text-[var(--studio-secondary)] max-w-[260px] truncate khmer-safe"
                          >
                            {item.title}
                          </button>
                        ))}
                      </div>
                    )}

                    {/* Live Link Preview Card at TOP (matches Telegram show_above_text: true) */}
                    {newsDraftUrl && (
                      <div className="rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]/50 overflow-hidden">
                        <div className="px-3 py-2 border-b border-[var(--studio-border)] flex items-center justify-between gap-2 text-[11px]">
                          <span className="font-semibold text-[var(--studio-ink)]">
                            Link Preview (Top · Telegram &amp; Facebook)
                          </span>
                          {loadingPreview ? (
                            <span className="inline-flex items-center gap-1 text-[var(--studio-muted)]">
                              <Loader2 className="h-3 w-3 animate-spin" />
                              Checking preview...
                            </span>
                          ) : newsLinkPreview?.available ? (
                            <span className="px-1.5 py-0.5 rounded-[2px] bg-[#DCFCE7] text-[#15803D] font-medium">
                              Preview OK (HTTP {newsLinkPreview.status})
                            </span>
                          ) : (
                            <span className="px-1.5 py-0.5 rounded-[2px] bg-[#FEF3C7] text-[#B45309] font-medium">
                              No Preview / Blocked{newsLinkPreview?.status ? ` (HTTP ${newsLinkPreview.status})` : ""}
                            </span>
                          )}
                        </div>
                        {newsLinkPreview?.available && (
                          <div className="p-3 flex flex-col sm:flex-row gap-3 items-start">
                            {newsLinkPreview.image && (
                              <img
                                src={newsLinkPreview.image}
                                alt={newsLinkPreview.title || "Link preview"}
                                className="w-full sm:w-44 h-24 object-cover rounded-[2px] border border-[var(--studio-border)] shrink-0 bg-white"
                              />
                            )}
                            <div className="min-w-0 space-y-1">
                              {newsLinkPreview.siteName && (
                                <div className="text-[10px] font-semibold uppercase tracking-wide text-[var(--studio-primary)]">
                                  {newsLinkPreview.siteName}
                                </div>
                              )}
                              <div className="text-xs font-semibold text-[var(--studio-ink)] line-clamp-2">
                                {newsLinkPreview.title || newsDraftUrl}
                              </div>
                              {newsLinkPreview.description && (
                                <div className="text-[11px] text-[var(--studio-secondary)] line-clamp-2">
                                  {newsLinkPreview.description}
                                </div>
                              )}
                              <div className="text-[10px] font-mono text-[var(--studio-muted)] truncate">
                                {newsDraftUrl}
                              </div>
                            </div>
                          </div>
                        )}
                      </div>
                    )}

                    <textarea
                      rows={12}
                      value={newsDraftText}
                      onChange={(e) => {
                        setNewsDraftText(e.target.value);
                        setNewsVoicePath("");
                      }}
                      className="w-full p-3 rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-xs text-[var(--studio-ink)] leading-relaxed khmer-safe focus:outline-none focus:border-[var(--studio-primary)]"
                    />

                    {/* Khmer Voice News (TTS) Generator & Audio Player */}
                    {(config.newsVoiceEnabled || newsVoiceUrl) && (
                      <div className="p-3 rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]/60 flex flex-wrap items-center justify-between gap-3">
                        <div className="flex items-center gap-2">
                          <button
                            type="button"
                            disabled={generatingNewsVoice || !newsDraftText.trim()}
                            onClick={() => void handleGenerateNewsVoice()}
                            className="h-8 inline-flex items-center gap-1.5 px-3 rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white text-xs font-medium disabled:opacity-50"
                          >
                            {generatingNewsVoice ? (
                              <Loader2 className="h-3.5 w-3.5 animate-spin" />
                            ) : (
                              <Volume2 className="h-3.5 w-3.5" />
                            )}
                            <span className="khmer-safe">
                              {generatingNewsVoice
                                ? t("auto.newsVoiceBusy")
                                : t("auto.newsVoiceBtn")}
                            </span>
                          </button>
                          {newsVoiceUrl && (
                            <a
                              href={newsVoiceUrl}
                              download
                              className="h-8 inline-flex items-center gap-1.5 px-3 rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-xs font-medium text-[var(--studio-ink)]"
                            >
                              <Download className="h-3.5 w-3.5" />
                              <span className="khmer-safe">{t("auto.newsVoiceDownload")}</span>
                            </a>
                          )}
                        </div>
                        {newsVoiceUrl && (
                          <audio
                            controls
                            src={newsVoiceUrl}
                            className="h-8 flex-1 min-w-[220px]"
                          />
                        )}
                      </div>
                    )}

                    {/* News as Video (N1-N6) Render Action & Live Status */}
                    <div className="p-3 rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]/60 flex flex-wrap items-center justify-between gap-3">
                      <div className="flex flex-wrap items-center gap-2">
                        <button
                          type="button"
                          disabled={generatingNewsVideo || Boolean(live?.running) || !newsDraftText.trim()}
                          onClick={() => void handleGenerateNewsVideoNow()}
                          className="h-8 inline-flex items-center gap-1.5 px-3 rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white text-xs font-medium disabled:opacity-50"
                        >
                          {generatingNewsVideo || live?.running ? (
                            <Loader2 className="h-3.5 w-3.5 animate-spin" />
                          ) : (
                            <Clapperboard className="h-3.5 w-3.5" />
                          )}
                          <span className="khmer-safe">
                            {generatingNewsVideo || live?.running
                              ? t("auto.newsVideoBusy")
                              : t("auto.newsVideoBtn")}
                          </span>
                        </button>
                        <span className="px-2 py-0.5 rounded-[2px] bg-white border border-[var(--studio-border)] text-[11px] font-mono text-[var(--studio-secondary)]">
                          {formatNewsStyleBadge(config.newsVideoStyle || "AUTO")} · {config.newsVideoFormat || "9:16"} · {config.newsVideoDuration || "45-60s"}
                        </span>
                      </div>

                      {live && (live.projectSlug?.startsWith("news_") || live.trigger?.startsWith("news_video")) && (
                        <div className="flex items-center gap-2 text-xs">
                          {live.running ? (
                            <span className="inline-flex items-center gap-1.5 text-[var(--studio-primary)] font-medium">
                              <Loader2 className="h-3.5 w-3.5 animate-spin" />
                              {live.step || "rendering"}
                            </span>
                          ) : live.step === "error" ? (
                            <span className="inline-flex items-center gap-1 text-[var(--studio-danger-ink)] font-medium">
                              <XCircle className="h-3.5 w-3.5" />
                              {live.lastError || "Render failed"}
                            </span>
                          ) : (
                            <span className="inline-flex items-center gap-1 text-[var(--studio-success-ink)] font-medium">
                              <CheckCircle2 className="h-3.5 w-3.5" />
                              Ready
                            </span>
                          )}
                          {live.projectSlug && (
                            <button
                              type="button"
                              onClick={() => navigate(`/projects/${live.projectSlug}`)}
                              className="font-mono text-[var(--studio-primary)] hover:underline"
                            >
                              {live.projectSlug}
                            </button>
                          )}
                        </div>
                      )}
                    </div>

                    {newsPublishResults.length > 0 && (
                      <div className="space-y-1.5">
                        {newsPublishResults.map((r) => (
                          <div
                            key={r.destinationId}
                            className={`px-3 py-2 rounded-[3px] border text-xs flex items-center justify-between gap-2 ${
                              r.status === "published"
                                ? "bg-[var(--studio-success-bg)] border-[var(--studio-success-border)] text-[var(--studio-success-ink)]"
                                : r.status === "skipped"
                                  ? "bg-[var(--studio-surface-subtle)] border-[var(--studio-border)] text-[var(--studio-secondary)]"
                                  : "bg-[var(--studio-danger-bg)] border-[var(--studio-danger-border)] text-[var(--studio-danger-ink)]"
                            }`}
                          >
                            <span className="font-medium">
                              {r.destinationName} ({r.platform}) — {r.status}
                            </span>
                            <span className="text-[11px] truncate">
                              {r.remoteUrl || r.message || r.remoteId}
                            </span>
                          </div>
                        ))}
                      </div>
                    )}
                  </div>
                )}

                <NewsPostLogPanel
                  logs={newsPostLogs}
                  destinations={destinations}
                  loading={loadingNewsLogs}
                  onRefresh={loadNewsLogs}
                  onLoadToEditor={(log) => {
                    setNewsDraftText(log.postText);
                    setNewsDraftUrl(log.sourceUrl || "");
                    setNewsDraftLogId(log.id);
                    setNewsSource(log.source || "Saved Log");
                    setNewsPublishResults([]);
                  }}
                  onNotice={(msg) => showNotice(msg)}
                  onError={(msg) => setError(msg)}
                />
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
