import React, { useEffect, useMemo, useRef, useState } from "react";
import { useNavigate, useSearchParams } from "react-router-dom";
import {
  ArrowRight,
  Bot,
  Check,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  ChevronUp,
  Copy,
  Film,
  Maximize2,
  Play,
  RefreshCw,
  Search,
  ShieldCheck,
  Sparkles,
  Square,
  X,
} from "lucide-react";
import { FriendlyErrorBanner } from "../../shared/components/FriendlyErrorBanner";
import { useI18n } from "../../shared/i18n/I18nContext";
import {
  VIDEO_STYLES,
  extractErrorMessage,
  getVideoStyleBlenderInfo,
  styleUsesBlender,
  type BlenderUsageMode,
  type StudioConfig,
  type StudioProject,
  type VideoJob,
  type VideoStyleCategory,
  type VideoStyleOption,
} from "../../shared/types/studio";
import {
  SearchableSelect,
  type SelectOption,
} from "../../shared/components/SearchableSelect";
import {
  cancelVideoJob,
  getVideoJob,
  getVideoSkillCatalog,
  startVideoJob,
  type SkillVideoStyleItem,
  type SkillVoiceStyleItem,
} from "./api";
import {
  getGeminiAuthStatus,
  type GeminiAuthStatus,
} from "../gemini-auth/api";
import { scanLocalAgents } from "../settings/api";
import { getStyleIcon, StyleThumbnail } from "./StyleVisualBadge";

const FORMAT_OPTIONS: SelectOption[] = [
  { value: "9:16", label: "9:16 Shorts / Reels" },
  { value: "16:9", label: "16:9 YouTube Long" },
];

const DURATION_OPTIONS: SelectOption[] = [
  { value: "15-20s", label: "15–20s Fast Loop" },
  { value: "30-45s", label: "30–45s Punchy Reel" },
  { value: "45-60s", label: "45–60s Standard Reel" },
  { value: "75-90s", label: "75–90s Deep Story" },
  { value: "5-10min", label: "5–10 min YouTube" },
  { value: "20-60min", label: "20–60+ min Full Book" },
];

type CategoryFilter = "all" | "blender" | VideoStyleCategory;

const CATEGORY_TABS: { id: CategoryFilter; labelKm: string; labelEn: string }[] = [
  { id: "all", labelKm: "ទាំងអស់", labelEn: "All" },
  { id: "blender", labelKm: "ប្រើ Blender", labelEn: "Uses Blender" },
  { id: "reels", labelKm: "Reels", labelEn: "Reels" },
  { id: "youtube", labelKm: "YouTube វែង", labelEn: "YouTube Long" },
  { id: "news", labelKm: "ព័ត៌មាន (News)", labelEn: "News" },
  { id: "classic", labelKm: "Tools & Classic", labelEn: "Tools & Classic" },
];

const FALLBACK_VIDEO_STYLE_BY_CODE = new Map<string, VideoStyleOption>(
  VIDEO_STYLES.map((s) => [s.code.toUpperCase(), s]),
);
const FALLBACK_VIDEO_STYLE_BY_ID = new Map<string, VideoStyleOption>(
  VIDEO_STYLES.map((s) => [s.id, s]),
);

function categoryAccentColor(category: VideoStyleCategory): string {
  switch (category) {
    case "reels":
      return "#F59E0B";
    case "youtube":
      return "#4F46E5";
    case "news":
      return "#DC2626";
    default:
      return "#0EA5E9";
  }
}

function hydrateSkillVideoStyle(item: SkillVideoStyleItem, index: number): VideoStyleOption {
  const codeUpper = item.code.toUpperCase();
  const base =
    FALLBACK_VIDEO_STYLE_BY_CODE.get(codeUpper) ??
    FALLBACK_VIDEO_STYLE_BY_ID.get(item.id);
  if (base) {
    return {
      ...base,
      id: item.id || base.id,
      code: item.code || base.code,
      name: item.name || base.name,
      category: item.category || base.category,
      defaultFormat: item.defaultFormat || base.defaultFormat,
      defaultDuration: item.defaultDuration || base.defaultDuration,
    };
  }
  const accentColor = categoryAccentColor(item.category);
  const engine = item.engine || "Skill Local Pipeline ($0)";
  return {
    id: item.id,
    number: index + 1,
    code: item.code,
    category: item.category,
    defaultFormat: item.defaultFormat,
    defaultDuration: item.defaultDuration,
    accentColor,
    name: item.name,
    khmerLabel: item.name,
    engine,
    summary: item.summary || item.name,
    khmerSummary: item.summary || item.name,
    bestFor: item.name,
    khmerBestFor: item.name,
    visualPreviewHint: `${item.defaultFormat} · ${engine}`,
    speedHint: "Skill ($0)",
    exampleTopics: [item.name],
    exampleProjectSlugs: [],
  };
}

function voiceStyleMatchesCode(voiceStyle: SkillVoiceStyleItem, styleCode: string): boolean {
  const target = styleCode.toUpperCase().trim();
  if (!target || !voiceStyle.appliesTo || voiceStyle.appliesTo.length === 0) {
    return false;
  }
  for (const rawRule of voiceStyle.appliesTo) {
    const rule = rawRule.toUpperCase().replace("–", "-").trim();
    if (rule === target) {
      return true;
    }
    const rangeMatch = rule.match(/^([A-Z]+)(\d+)-([A-Z]*)(\d+)$/);
    const targetMatch = target.match(/^([A-Z]+)(\d+)$/);
    if (rangeMatch && targetMatch) {
      const [, startPrefix, startNumStr, endPrefix, endNumStr] = rangeMatch;
      const [, tPrefix, tNumStr] = targetMatch;
      if (tPrefix === startPrefix && (!endPrefix || endPrefix === startPrefix)) {
        const tNum = Number(tNumStr);
        if (tNum >= Number(startNumStr) && tNum <= Number(endNumStr)) {
          return true;
        }
      }
    }
  }
  return false;
}

function getBlenderBadgeClass(mode: BlenderUsageMode): string {
  if (mode === "primary") {
    return "bg-amber-50 text-amber-800 border-amber-200";
  }
  if (mode === "hybrid") {
    return "bg-sky-50 text-sky-800 border-sky-200";
  }
  return "bg-slate-50 text-slate-600 border-slate-200";
}

interface VideoStudioPageProps {
  config: StudioConfig | null;
  projects: StudioProject[];
  onJobDone: () => Promise<void>;
}

function resolveExampleProjects(
  style: VideoStyleOption,
  projects: StudioProject[],
): StudioProject[] {
  const matched: StudioProject[] = [];
  const seen = new Set<string>();

  for (const proj of projects) {
    if (proj.hasVideo && proj.styleId === style.id && !seen.has(proj.slug)) {
      seen.add(proj.slug);
      matched.push(proj);
      if (matched.length >= 6) {
        return matched;
      }
    }
  }

  const bySlug = new Map<string, StudioProject>();
  for (const proj of projects) {
    if (proj.hasVideo) {
      bySlug.set(proj.slug, proj);
    }
  }

  for (const slug of style.exampleProjectSlugs) {
    if (seen.has(slug)) {
      continue;
    }
    const found = bySlug.get(slug);
    if (found) {
      seen.add(slug);
      matched.push(found);
      if (matched.length >= 6) {
        return matched;
      }
    }
  }

  return matched;
}

export const VideoStudioPage: React.FC<VideoStudioPageProps> = ({
  config,
  projects,
  onJobDone,
}) => {
  const navigate = useNavigate();
  const { lang, t } = useI18n();
  const [searchParams] = useSearchParams();
  const [guidedMode, setGuidedMode] = useState(true);
  const initialStepParam = Number(searchParams.get("step") || "0");
  const initialProjectParam = searchParams.get("project") || "";
  const [guidedStep, setGuidedStep] = useState<1 | 2 | 3 | 4>(() => {
    if (initialStepParam === 2 || initialProjectParam) return 2;
    if (initialStepParam === 3) return 3;
    return 1;
  });
  const [showRawLog, setShowRawLog] = useState(false);
  const initialStyleParam = searchParams.get("style") || "";
  const [skillVideoStyles, setSkillVideoStyles] = useState<VideoStyleOption[] | null>(null);
  const [skillVoiceStyles, setSkillVoiceStyles] = useState<SkillVoiceStyleItem[]>([]);
  const [loadingSkillCatalog, setLoadingSkillCatalog] = useState(false);
  const [skillCatalogSynced, setSkillCatalogSynced] = useState(false);
  const [selectedVoiceStyleId, setSelectedVoiceStyleId] = useState<string>("");
  const [voiceStyleManualPick, setVoiceStyleManualPick] = useState(false);

  const activeVideoStyles = useMemo<VideoStyleOption[]>(() => {
    if (skillVideoStyles !== null) {
      return skillVideoStyles;
    }
    return VIDEO_STYLES;
  }, [skillVideoStyles]);

  const matchedStyle = activeVideoStyles.find(
    (s) =>
      s.id === initialStyleParam ||
      s.code.toLowerCase() === initialStyleParam.toLowerCase(),
  );

  const [categoryFilter, setCategoryFilter] = useState<CategoryFilter>("all");
  const [searchQuery, setSearchQuery] = useState("");
  const [selectedStyleId, setSelectedStyleId] = useState(
    matchedStyle ? matchedStyle.id : VIDEO_STYLES[0].id,
  );
  const [activeExampleSlug, setActiveExampleSlug] = useState<string>("");
  const [topic, setTopic] = useState(() => searchParams.get("topic") || "");
  const [projectName, setProjectName] = useState(() => initialProjectParam);
  const [script, setScript] = useState("");
  const [format, setFormat] = useState<"9:16" | "16:9">(
    matchedStyle
      ? matchedStyle.defaultFormat
      : (config?.defaultVideoFormat ?? VIDEO_STYLES[0].defaultFormat),
  );
  const [duration, setDuration] = useState(
    matchedStyle ? matchedStyle.defaultDuration : VIDEO_STYLES[0].defaultDuration,
  );
  const [voice, setVoice] = useState(
    config?.defaultVoice ?? config?.voices[0]?.id ?? "Gemini-Desktop-TTS",
  );
  const [model, setModel] = useState(
    config?.defaultModel ?? config?.models[0]?.id ?? "gemini-desktop-tts",
  );

  const loadSkillCatalog = async () => {
    setLoadingSkillCatalog(true);
    try {
      const res = await getVideoSkillCatalog();
      if (res && res.ok) {
        const hydrated = (res.videoStyles ?? []).map((item, idx) =>
          hydrateSkillVideoStyle(item, idx),
        );
        setSkillVideoStyles(hydrated);
        setSkillVoiceStyles(res.voiceStyles ?? []);
        setSkillCatalogSynced(true);
        if (hydrated.length > 0) {
          setSelectedStyleId((prev) => {
            if (hydrated.some((s) => s.id === prev)) {
              return prev;
            }
            const paramMatch = initialStyleParam
              ? hydrated.find(
                  (s) =>
                    s.id === initialStyleParam ||
                    s.code.toLowerCase() === initialStyleParam.toLowerCase(),
                )
              : undefined;
            return paramMatch ? paramMatch.id : hydrated[0].id;
          });
        }
        setSelectedVoiceStyleId((prev) => {
          const list = res.voiceStyles ?? [];
          if (prev && list.some((v) => v.id === prev)) {
            return prev;
          }
          return list[0]?.id ?? "";
        });
      }
    } catch {
      // Keep existing/fallback styles if catalog endpoint is unavailable
    } finally {
      setLoadingSkillCatalog(false);
    }
  };

  useEffect(() => {
    void loadSkillCatalog();
  }, []);
  const [job, setJob] = useState<VideoJob | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [copiedAuto, setCopiedAuto] = useState(false);
  const [copiedGuided, setCopiedGuided] = useState(false);
  const [geminiAuth, setGeminiAuth] = useState<GeminiAuthStatus | null>(null);
  const [useWebAuth, setUseWebAuth] = useState(true);
  const [geminiAccountId, setGeminiAccountId] = useState("");
  const [scannedLocalAgents, setScannedLocalAgents] = useState(config?.localAgents ?? []);
  const [selectedLocalAgent, setSelectedLocalAgent] = useState("auto");
  const [scanningLocalAgents, setScanningLocalAgents] = useState(false);
  const [exampleFullscreenOpen, setExampleFullscreenOpen] = useState(false);
  const [exampleResumeTime, setExampleResumeTime] = useState(0);
  const exampleVideoRef = useRef<HTMLVideoElement | null>(null);
  const modalVideoRef = useRef<HTMLVideoElement | null>(null);

  useEffect(() => {
    if (config?.localAgents) {
      setScannedLocalAgents(config.localAgents);
    }
  }, [config?.localAgents]);

  useEffect(() => {
    if (config?.defaultVoice) {
      setVoice(config.defaultVoice);
    }
    if (config?.defaultModel) {
      setModel(config.defaultModel);
    }
    if (!matchedStyle && config?.defaultVideoFormat) {
      setFormat(config.defaultVideoFormat);
    }
  }, [config?.defaultVoice, config?.defaultModel, config?.defaultVideoFormat, matchedStyle]);

  const handleRescanLocalAgents = async () => {
    setScanningLocalAgents(true);
    try {
      const res = await scanLocalAgents();
      setScannedLocalAgents(res.installed ?? []);
    } catch {
      // ignore scan failure; keep previous state
    } finally {
      setScanningLocalAgents(false);
    }
  };

  const openExampleFullscreen = () => {
    const inlineEl = exampleVideoRef.current;
    if (inlineEl) {
      setExampleResumeTime(inlineEl.currentTime || 0);
      inlineEl.pause();
    } else {
      setExampleResumeTime(0);
    }
    setExampleFullscreenOpen(true);
  };

  const triggerNativeFullscreen = () => {
    const el = modalVideoRef.current as (HTMLVideoElement & {
      webkitRequestFullscreen?: () => Promise<void> | void;
      webkitEnterFullscreen?: () => void;
    }) | null;
    if (!el) return;
    if (typeof el.requestFullscreen === "function") {
      void el.requestFullscreen().catch(() => {});
    } else if (typeof el.webkitRequestFullscreen === "function") {
      void el.webkitRequestFullscreen();
    } else if (typeof el.webkitEnterFullscreen === "function") {
      el.webkitEnterFullscreen();
    }
  };

  useEffect(() => {
    if (!exampleFullscreenOpen) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") setExampleFullscreenOpen(false);
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [exampleFullscreenOpen]);

  useEffect(() => {
    void getGeminiAuthStatus()
      .then((res) => setGeminiAuth(res))
      .catch(() => null);
  }, []);

  const selectedStyle =
    activeVideoStyles.find((s) => s.id === selectedStyleId) ??
    activeVideoStyles[0] ??
    VIDEO_STYLES[0];

  useEffect(() => {
    if (voiceStyleManualPick || skillVoiceStyles.length === 0) {
      return;
    }
    const matchedVoiceStyle = skillVoiceStyles.find((vs) =>
      voiceStyleMatchesCode(vs, selectedStyle.code),
    );
    if (matchedVoiceStyle) {
      setSelectedVoiceStyleId(matchedVoiceStyle.id);
    } else if (!selectedVoiceStyleId) {
      setSelectedVoiceStyleId(skillVoiceStyles[0].id);
    }
  }, [selectedStyle.code, skillVoiceStyles, voiceStyleManualPick, selectedVoiceStyleId]);

  const selectedVoiceStyle = useMemo<SkillVoiceStyleItem | null>(() => {
    if (skillVoiceStyles.length === 0) {
      return null;
    }
    return (
      skillVoiceStyles.find((v) => v.id === selectedVoiceStyleId) ??
      skillVoiceStyles[0]
    );
  }, [skillVoiceStyles, selectedVoiceStyleId]);

  const voiceStyleOptions = useMemo<SelectOption[]>(() => {
    return skillVoiceStyles.map((vs) => ({
      value: vs.id,
      label: vs.name,
      description: vs.prompt.slice(0, 120),
    }));
  }, [skillVoiceStyles]);

  const videoCapableLocalAgents = useMemo(
    () => (scannedLocalAgents ?? []).filter((a) => a.supportsVideo !== false && a.category !== "local_llm"),
    [scannedLocalAgents],
  );
  const hasLocalAgents = videoCapableLocalAgents.length > 0;
  const hasHealthyWebAuth =
    ((geminiAuth?.obscuraInstalled ?? false) || (geminiAuth?.browserInstalled ?? false)) &&
    (geminiAuth?.healthyCount ?? 0) > 0;
  const canRunJob = useWebAuth ? hasHealthyWebAuth : hasLocalAgents;

  const categoryCounts = useMemo(() => {
    const counts: Record<CategoryFilter, number> = {
      all: activeVideoStyles.length,
      blender: 0,
      reels: 0,
      youtube: 0,
      news: 0,
      classic: 0,
    };
    for (const s of activeVideoStyles) {
      counts[s.category] = (counts[s.category] ?? 0) + 1;
      if (styleUsesBlender(s.id)) {
        counts.blender += 1;
      }
    }
    return counts;
  }, [activeVideoStyles]);

  const examplesByStyleId = useMemo(() => {
    const map = new Map<string, StudioProject[]>();
    for (const s of activeVideoStyles) {
      map.set(s.id, resolveExampleProjects(s, projects));
    }
    return map;
  }, [activeVideoStyles, projects]);

  const filteredStyles = useMemo(() => {
    const q = searchQuery.trim().toLowerCase();
    return activeVideoStyles.filter((s) => {
      const blenderInfo = getVideoStyleBlenderInfo(s.id);
      if (categoryFilter === "blender") {
        if (blenderInfo.mode === "none") {
          return false;
        }
      } else if (categoryFilter !== "all" && s.category !== categoryFilter) {
        return false;
      }
      if (!q) {
        return true;
      }
      const blenderKeyword = blenderInfo.mode === "none" ? "no blender" : `blender ${blenderInfo.mode}`;
      const haystack = `${s.code} ${s.name} ${s.khmerLabel} ${s.khmerSummary} ${s.khmerBestFor} ${s.engine} ${blenderKeyword}`.toLowerCase();
      return haystack.includes(q);
    });
  }, [activeVideoStyles, categoryFilter, searchQuery]);

  const exampleProjects = useMemo<StudioProject[]>(() => {
    return examplesByStyleId.get(selectedStyle.id) ?? [];
  }, [examplesByStyleId, selectedStyle.id]);

  const activeExample = useMemo<StudioProject | null>(() => {
    if (exampleProjects.length === 0) {
      return null;
    }
    const found = exampleProjects.find((p) => p.slug === activeExampleSlug);
    return found ?? exampleProjects[0];
  }, [activeExampleSlug, exampleProjects]);

  const voiceOptions = useMemo<SelectOption[]>(() => {
    return (config?.voices ?? []).map((v) => ({
      value: v.id,
      label: v.label,
      description: v.description,
    }));
  }, [config?.voices]);

  const modelOptions = useMemo<SelectOption[]>(() => {
    return (config?.models ?? []).map((m) => ({
      value: m.id,
      label: m.label,
      description: m.description,
    }));
  }, [config?.models]);

  const handleSelectStyle = (style: VideoStyleOption) => {
    setSelectedStyleId(style.id);
    setFormat(style.defaultFormat);
    setDuration(style.defaultDuration);
    setVoiceStyleManualPick(false);
    const list = examplesByStyleId.get(style.id) ?? [];
    setActiveExampleSlug(list[0]?.slug ?? "");
  };

  const effectiveTopic =
    topic.trim().length > 0
      ? topic.trim()
      : selectedStyle.exampleTopics[0] ?? "ប្រធានបទរបស់អ្នក";

  let autoPrompt = `ប្រើ khmer-video (Style ${selectedStyle.code}: ${selectedStyle.name}, ${format}, ${duration}, Voice ${voice}) អំពី៖ ${effectiveTopic}`;
  if (selectedStyle.code === "R12") {
    autoPrompt = `ប្រើ khmer-3d-explainer-shorts (Style R12, ${format}, ${duration}, Voice ${voice}) អំពី៖ ${effectiveTopic}`;
  } else if (selectedStyle.code === "Y13") {
    autoPrompt = `ប្រើ khmer-video (Style Y13, 16:9, ${duration}, Voice ${voice}) អានសៀវភៅពេញ៖ ${effectiveTopic}`;
  } else if (selectedStyle.code === "Y14") {
    autoPrompt = `ប្រើ khmer-summary-video (${duration}, Voice ${voice}) សង្ខេបសៀវភៅ/ប្រភព៖ ${effectiveTopic}`;
  }
  if (script.trim().length > 0) {
    autoPrompt = `${autoPrompt}\nScript: ${script.trim()}`;
  }

  const guidedPrompt =
    selectedStyle.code === "R12"
      ? `ប្រើ khmer-3d-explainer-shorts (Style R12, ${format})`
      : selectedStyle.code === "Y14"
        ? `ប្រើ khmer-summary-video`
        : `ប្រើ khmer-video (Style ${selectedStyle.code}: ${selectedStyle.name}, ${format})`;

  useEffect(() => {
    if (!job || job.status !== "running") {
      return;
    }
    const timer = window.setInterval(async () => {
      try {
        const updated = await getVideoJob(job.id);
        setJob(updated);
        if (updated.status !== "running") {
          window.clearInterval(timer);
          await onJobDone();
        }
      } catch {
        window.clearInterval(timer);
      }
    }, 2000);
    return () => window.clearInterval(timer);
  }, [job, onJobDone]);

  const incompleteProjects = useMemo(
    () => projects.filter((p) => !p.hasVideo).slice(0, 4),
    [projects],
  );

  const handleLoadIncompleteProject = (proj: StudioProject) => {
    setProjectName(proj.slug);
    setTopic(proj.name || proj.slug);
    if (proj.styleId) {
      const found = activeVideoStyles.find((s) => s.id === proj.styleId);
      if (found) {
        setSelectedStyleId(found.id);
        setFormat(found.defaultFormat);
        setDuration(found.defaultDuration);
      }
    }
    setError(null);
    if (guidedMode) setGuidedStep(2);
  };

  const runVideoJob = async () => {
    if (!topic.trim() && !script.trim()) {
      setError("សូមបញ្ចូលប្រធានបទ ឬ Script ជាមុនសិន។");
      return;
    }
    setBusy(true);
    setError(null);
    try {
      const created = await startVideoJob({
        voiceStyle: selectedVoiceStyle?.prompt ?? config?.stylePresets[0]?.prompt ?? "",
        topic: topic.trim(),
        script: script.trim(),
        sourceBaseName: "",
        format,
        duration,
        visualStyle: `Style ${selectedStyle.code}: ${selectedStyle.name}`,
        theme: "clean",
        voice,
        model,
        agent: useWebAuth ? "gemini-web" : (selectedLocalAgent || "auto"),
        projectName: projectName.trim(),
        useWebAuth,
        geminiAccountId: useWebAuth ? geminiAccountId : "",
      });
      setJob(created);
      if (guidedMode) setGuidedStep(4);
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setBusy(false);
    }
  };

  const handleStart = async (event: React.FormEvent) => {
    event.preventDefault();
    await runVideoJob();
  };

  const handleCancel = async () => {
    if (!job) {
      return;
    }
    try {
      await cancelVideoJob(job.id);
      const updated = await getVideoJob(job.id);
      setJob(updated);
    } catch (err) {
      setError(extractErrorMessage(err));
    }
  };

  const handleCopyAuto = async () => {
    try {
      await navigator.clipboard.writeText(autoPrompt);
      setCopiedAuto(true);
      window.setTimeout(() => setCopiedAuto(false), 1800);
    } catch {
      setError("Clipboard copy blocked by browser.");
    }
  };

  const handleCopyGuided = async () => {
    try {
      await navigator.clipboard.writeText(guidedPrompt);
      setCopiedGuided(true);
      window.setTimeout(() => setCopiedGuided(false), 1800);
    } catch {
      setError("Clipboard copy blocked by browser.");
    }
  };

  const jobProgress = useMemo(() => {
    if (!job) return { pct: 0, stage: 0, label: "" };
    if (job.status === "error" || job.status === "failed" || Boolean(job.error)) {
      return { pct: 100, stage: 0, label: lang === "km" ? "បរាជ័យ — ការបង្កើតវីដេអូមានបញ្ហា" : "Failed — Video generation error" };
    }
    if (job.status === "canceled") {
      return { pct: 0, stage: 0, label: lang === "km" ? "បានបោះបង់ការបង្កើតវីដេអូ" : "Video generation canceled" };
    }
    if (job.status === "done" || job.status === "completed") {
      return { pct: 100, stage: 4, label: lang === "km" ? "រួចរាល់ — វីដេអូ MP4 រួចជាស្រេច!" : "Done — MP4 ready!" };
    }
    const logText = (job.log || "").toLowerCase();
    if (logText.includes("rendered scene video") || logText.includes("ffmpeg") || logText.includes("rendering final")) {
      return { pct: 82, stage: 4, label: lang === "km" ? "ជំហាន 4/4៖ កំពុងផ្គុំវីដេអូ MP4 និងអក្សររត់..." : "Step 4/4: Rendering final MP4 & captions..." };
    }
    if (logText.includes("render scene") || logText.includes("storyboard.json") || logText.includes("saved assets/script.txt")) {
      return { pct: 58, stage: 3, label: lang === "km" ? "ជំហាន 3/4៖ កំពុងបង្កើតរូបភាព និងឈុតវីដេអូ..." : "Step 3/4: Generating visuals & scenes..." };
    }
    if (logText.includes("generating khmer voiceover") || logText.includes("voiceover staged") || logText.includes("public/audio/voiceover")) {
      return { pct: 35, stage: 2, label: lang === "km" ? "ជំហាន 2/4៖ កំពុងបង្កើតសំឡេងនិយាយខ្មែរ..." : "Step 2/4: Generating Khmer voiceover..." };
    }
    return { pct: 15, stage: 1, label: lang === "km" ? "ជំហាន 1/4៖ កំពុងរៀបចំ Script និងគម្រោង..." : "Step 1/4: Writing script & planning scenes..." };
  }, [job, lang]);

  return (
    <div
      className="space-y-3"
      style={{ fontFamily: "'Kantumruy Pro', 'Inter', sans-serif" }}
    >
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div>
          <h2 className="text-base font-semibold tracking-tight text-[var(--studio-ink)] khmer-safe">
            {t("nav.video")}
          </h2>
          <p className="text-xs text-[var(--studio-muted)] mt-0.5 khmer-safe">
            {skillCatalogSynced
              ? lang === "km"
                ? `ជ្រើសរើស Style (${activeVideoStyles.length}) និង Voice Style (${skillVoiceStyles.length}) ផ្ទាល់ពី Skill — កែ ឬលុបក្នុង Skill នឹងប្ដូរភ្លាមៗ។`
                : `Live from Skill: ${activeVideoStyles.length} video styles & ${skillVoiceStyles.length} voice styles (add or delete in Skill to sync).`
              : lang === "km"
                ? `ប្រើបញ្ជីបម្រុង (${activeVideoStyles.length} Style) — សូម Restart/Rebuild Server ដើម្បី Sync ផ្ទាល់ពី Skill។`
                : `Fallback list (${activeVideoStyles.length} video styles) — restart/rebuild server to sync live from Skill.`}
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <button
            type="button"
            onClick={() => void loadSkillCatalog()}
            disabled={loadingSkillCatalog}
            title={lang === "km" ? "ទាញ Style និង Voice Style ថ្មីៗពី Skill" : "Reload video & voice styles live from skills/khmer-video"}
            className="h-8 inline-flex items-center gap-1.5 px-2.5 rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-xs font-medium text-[var(--studio-ink)] disabled:opacity-50"
          >
            <RefreshCw className={`h-3.5 w-3.5 ${loadingSkillCatalog ? "animate-spin" : ""}`} />
            <span className="khmer-safe">
              {skillCatalogSynced
                ? (lang === "km" ? "Sync ពី Skill" : "Reload Skill")
                : (lang === "km" ? "ទាញពី Skill" : "Load Skill")}
            </span>
          </button>

          <div className="inline-flex rounded-[3px] border border-[var(--studio-border-strong)] bg-white p-0.5">
            <button
              type="button"
              onClick={() => setGuidedMode(true)}
              className={`h-7 px-2.5 rounded-[2px] text-xs font-medium transition-colors khmer-safe ${
                guidedMode
                  ? "bg-[var(--studio-primary)] text-white"
                  : "text-[var(--studio-secondary)] hover:text-[var(--studio-ink)]"
              }`}
            >
              {lang === "km" ? "៤ ជំហានងាយស្រួល" : "Guided Steps"}
            </button>
            <button
              type="button"
              onClick={() => setGuidedMode(false)}
              className={`h-7 px-2.5 rounded-[2px] text-xs font-medium transition-colors khmer-safe ${
                !guidedMode
                  ? "bg-[var(--studio-primary)] text-white"
                  : "text-[var(--studio-secondary)] hover:text-[var(--studio-ink)]"
              }`}
            >
              {lang === "km" ? "មើលទាំងអស់" : "All Controls"}
            </button>
          </div>
        </div>
      </div>

      {incompleteProjects.length > 0 && (
        <div className="studio-card p-3 flex flex-wrap items-center justify-between gap-2 bg-amber-50/40 border-amber-200/80">
          <div className="flex items-center gap-2 text-xs font-semibold text-amber-900 khmer-safe">
            <Film className="h-3.5 w-3.5 text-amber-600 shrink-0" />
            <span>{t("video.continueIncomplete")}:</span>
          </div>
          <div className="flex flex-wrap items-center gap-1.5">
            {incompleteProjects.map((proj) => (
              <button
                key={proj.slug}
                type="button"
                onClick={() => handleLoadIncompleteProject(proj)}
                className={`h-7 inline-flex items-center gap-1.5 px-2.5 rounded-[2px] border text-[11px] font-medium transition-colors khmer-safe ${
                  projectName === proj.slug
                    ? "border-[var(--studio-primary)] bg-[var(--studio-indigo-soft)] text-[var(--studio-indigo-ink)]"
                    : "border-amber-200 bg-white text-slate-700 hover:border-[var(--studio-primary)] hover:text-[var(--studio-primary)]"
                }`}
              >
                <span className="max-w-[160px] truncate">{proj.name || proj.slug}</span>
                <span className="text-[10px] text-[var(--studio-primary)] font-semibold">
                  {t("video.editContinue")}
                </span>
              </button>
            ))}
          </div>
        </div>
      )}

      {guidedMode && (
        <div className="studio-card p-2.5 flex flex-wrap items-center justify-between gap-2">
          <div className="grid grid-cols-2 sm:grid-cols-4 gap-1.5 flex-1">
            {([
              { id: 1 as const, label: lang === "km" ? "១. ជ្រើស Style & គំរូ" : "1. Style & Preview" },
              { id: 2 as const, label: lang === "km" ? "២. ប្រធានបទ & សំឡេង" : "2. Topic & Voice" },
              { id: 3 as const, label: lang === "km" ? "៣. ពិនិត្យមុនបង្កើត" : "3. Review & Export" },
              { id: 4 as const, label: lang === "km" ? "៤. ដំណើរការ & លទ្ធផល" : "4. Progress & Result" },
            ]).map((st) => {
              const active = guidedStep === st.id;
              const done = guidedStep > st.id;
              return (
                <button
                  key={st.id}
                  type="button"
                  onClick={() => setGuidedStep(st.id)}
                  className={`flex items-center gap-2 px-2.5 py-1.5 rounded-[2px] border text-left text-xs transition-colors ${
                    active
                      ? "bg-[var(--studio-indigo-soft)] border-[var(--studio-primary)] text-[var(--studio-indigo-ink)] font-semibold"
                      : done
                        ? "bg-emerald-50/70 border-emerald-200 text-emerald-800"
                        : "bg-white border-[var(--studio-border)] text-[var(--studio-secondary)] hover:bg-[var(--studio-surface-subtle)]"
                  }`}
                >
                  <span
                    className={`h-4 w-4 rounded-full text-[10px] font-bold inline-flex items-center justify-center shrink-0 ${
                      active
                        ? "bg-[var(--studio-primary)] text-white"
                        : done
                          ? "bg-emerald-600 text-white"
                          : "bg-slate-200 text-slate-600"
                    }`}
                  >
                    {done ? "✓" : st.id}
                  </span>
                  <span className="truncate khmer-safe">{st.label}</span>
                </button>
              );
            })}
          </div>
          <div className="flex items-center gap-1.5">
            <button
              type="button"
              disabled={guidedStep === 1}
              onClick={() => setGuidedStep((s) => (s > 1 ? ((s - 1) as 1 | 2 | 3 | 4) : s))}
              className="h-7 inline-flex items-center gap-1 px-2 rounded-[2px] border border-[var(--studio-border-strong)] bg-white text-xs text-[var(--studio-ink)] disabled:opacity-40"
            >
              <ChevronLeft className="h-3.5 w-3.5" />
            </button>
            <button
              type="button"
              disabled={guidedStep === 4}
              onClick={() => setGuidedStep((s) => (s < 4 ? ((s + 1) as 1 | 2 | 3 | 4) : s))}
              className="h-7 inline-flex items-center gap-1 px-2.5 rounded-[2px] bg-[var(--studio-primary)] text-xs font-medium text-white disabled:opacity-40"
            >
              <span className="khmer-safe">{lang === "km" ? "បន្ទាប់" : "Next"}</span>
              <ChevronRight className="h-3.5 w-3.5" />
            </button>
          </div>
        </div>
      )}

      {error && (
        <FriendlyErrorBanner error={error} onDismiss={() => setError(null)} />
      )}

      <div className="studio-card p-3 space-y-2.5">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="flex flex-wrap items-center gap-1">
            {CATEGORY_TABS.map((tab) => {
              const active = categoryFilter === tab.id;
              const tabLabel = lang === "km" ? tab.labelKm : tab.labelEn;
              return (
                <button
                  key={tab.id}
                  type="button"
                  onClick={() => setCategoryFilter(tab.id)}
                  className={`px-2.5 py-1 text-xs font-medium rounded-[3px] border transition-colors ${
                    active
                      ? "bg-[var(--studio-primary)] text-white border-[var(--studio-primary)]"
                      : "bg-white text-[var(--studio-secondary)] border-[var(--studio-border)] hover:bg-[var(--studio-surface-subtle)]"
                  }`}
                >
                  {tabLabel}{" "}
                  <span className={active ? "opacity-75" : "text-[var(--studio-muted)]"}>
                    {categoryCounts[tab.id]}
                  </span>
                </button>
              );
            })}
          </div>

          <div className="relative w-full sm:w-60">
            <Search className="h-3.5 w-3.5 text-[var(--studio-muted)] absolute left-2.5 top-1/2 -translate-y-1/2 pointer-events-none" />
            <input
              type="text"
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              placeholder={
                lang === "km"
                  ? "ស្វែងរក Style (R1, Y10, Blender, សៀវភៅ)..."
                  : "Search styles (R1, Y10, Blender, book)..."
              }
              className="w-full pl-8 pr-2.5 py-1 text-xs rounded-[3px] border border-[var(--studio-border)] bg-white focus:outline-none focus:border-[var(--studio-primary)]"
            />
          </div>
        </div>

        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-2 max-h-[360px] overflow-y-auto pr-0.5">
          {filteredStyles.map((style) => {
            const active = style.id === selectedStyleId;
            const styleExamples = examplesByStyleId.get(style.id) ?? [];
            const previewThumb = styleExamples.find((p) => p.thumbnailUrl)?.thumbnailUrl;
            const blenderInfo = getVideoStyleBlenderInfo(style.id);
            let blenderBadgeText = "";
            if (blenderInfo.mode === "primary") {
              blenderBadgeText = t("video.blenderPrimaryBadge");
            } else if (blenderInfo.mode === "hybrid") {
              blenderBadgeText = t("video.blenderHybridBadge");
            }
            return (
              <button
                key={style.id}
                type="button"
                onClick={() => handleSelectStyle(style)}
                className={`p-2 rounded-[3px] border text-left transition-colors flex items-center gap-2.5 ${
                  active
                    ? "bg-[var(--studio-indigo-soft)] border-[var(--studio-primary)]"
                    : "bg-white border-[var(--studio-border)] hover:bg-[var(--studio-surface-subtle)]"
                }`}
              >
                <StyleThumbnail style={style} thumbnailUrl={previewThumb} size="sm" />
                <div className="min-w-0 flex-1">
                  <div className="flex items-center justify-between gap-1.5">
                    <div className="flex items-center gap-1.5 min-w-0">
                      <span className="text-[11px] font-semibold text-[var(--studio-ink)]">
                        {style.code}
                      </span>
                      <span className="text-[10px] text-[var(--studio-muted)]">
                        {style.defaultFormat}
                      </span>
                      {blenderBadgeText && (
                        <span
                          className={`px-1.5 py-[1px] text-[10px] font-medium rounded-[2px] border leading-tight shrink-0 ${getBlenderBadgeClass(blenderInfo.mode)}`}
                          title={lang === "km" ? blenderInfo.noteKm : blenderInfo.noteEn}
                        >
                          {blenderBadgeText}
                        </span>
                      )}
                    </div>
                    {styleExamples.length > 0 && (
                      <span className="inline-flex items-center gap-1 text-[10px] font-medium text-[var(--studio-success-ink)] shrink-0">
                        <span className="h-1.5 w-1.5 rounded-full bg-[var(--studio-success-ink)]" />
                        គំរូ
                      </span>
                    )}
                  </div>
                  <div className="text-xs font-medium text-[var(--studio-ink)] truncate mt-0.5">
                    {style.khmerLabel}
                  </div>
                  <p className="text-[11px] text-[var(--studio-muted)] truncate mt-0.5">
                    {style.name}
                  </p>
                </div>
              </button>
            );
          })}
          {filteredStyles.length === 0 && (
            <div className="col-span-full py-6 text-center text-xs text-[var(--studio-muted)]">
              រកមិនឃើញ Style «{searchQuery}» ទេ។
            </div>
          )}
        </div>
      </div>

      <div className="studio-card p-3.5 grid grid-cols-1 lg:grid-cols-12 gap-4">
        <div className="lg:col-span-7 space-y-3">
          <div className="space-y-1.5 pb-2.5 border-b border-[var(--studio-border)]">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div className="flex flex-wrap items-center gap-2">
                {(() => {
                  const SelectedIcon = getStyleIcon(selectedStyle.code);
                  return (
                    <span
                      className="h-6 w-6 rounded-[3px] border inline-flex items-center justify-center shrink-0"
                      style={{
                        backgroundColor: `${selectedStyle.accentColor}18`,
                        borderColor: `${selectedStyle.accentColor}55`,
                        color: selectedStyle.accentColor,
                      }}
                    >
                      <SelectedIcon className="h-3.5 w-3.5" />
                    </span>
                  );
                })()}
                <span className="px-2 py-0.5 text-[11px] font-semibold rounded-[3px] bg-[var(--studio-indigo-soft)] text-[var(--studio-indigo-ink)] border border-[var(--studio-indigo-border)]">
                  Style {selectedStyle.code}
                </span>
                <h3 className="text-sm font-semibold text-[var(--studio-ink)]">
                  {selectedStyle.khmerLabel}
                </h3>
              </div>
              <div className="flex items-center gap-1.5 text-[11px] text-[var(--studio-muted)]">
                <span>{selectedStyle.defaultFormat}</span>
                <span>·</span>
                <span>{selectedStyle.engine}</span>
                <span>·</span>
                <span>{selectedStyle.speedHint}</span>
              </div>
            </div>

            <p className="text-xs text-[var(--studio-secondary)] leading-relaxed pt-1">
              {selectedStyle.khmerSummary}
            </p>
            {(() => {
              const selectedBlender = getVideoStyleBlenderInfo(selectedStyle.id);
              let statusLabel = t("video.blenderNoneStatus");
              if (selectedBlender.mode === "primary") {
                statusLabel = t("video.blenderPrimaryStatus");
              } else if (selectedBlender.mode === "hybrid") {
                statusLabel = t("video.blenderHybridStatus");
              }
              const blenderNote =
                lang === "km" ? selectedBlender.noteKm : selectedBlender.noteEn;
              return (
                <div className="flex flex-wrap items-center gap-2 pt-0.5 text-[11px]">
                  <span
                    className={`px-2 py-0.5 font-semibold rounded-[3px] border shrink-0 ${getBlenderBadgeClass(selectedBlender.mode)}`}
                  >
                    {statusLabel}
                  </span>
                  <span className="text-[var(--studio-secondary)]">
                    {blenderNote}
                  </span>
                </div>
              );
            })()}
            <p className="text-[11px] text-[var(--studio-muted)]">
              <span className="font-medium text-[var(--studio-ink)]">
                ស័ក្តិសមសម្រាប់៖{" "}
              </span>
              {selectedStyle.khmerBestFor}
            </p>
          </div>

          <div className="space-y-1.5">
            <div className="flex items-center gap-1.5 text-xs font-medium text-[var(--studio-secondary)]">
              <Sparkles className="h-3.5 w-3.5 text-[var(--studio-primary)]" />
              <span>ប្រធានបទគំរូ (ចុចដើម្បីបំពេញ)</span>
            </div>
            <div className="flex flex-wrap gap-1.5">
              {selectedStyle.exampleTopics.map((exampleTopic) => {
                const isSelectedTopic = topic.trim() === exampleTopic;
                return (
                  <button
                    key={exampleTopic}
                    type="button"
                    onClick={() => setTopic(exampleTopic)}
                    className={`px-2.5 py-1 text-xs rounded-[3px] border text-left transition-colors ${
                      isSelectedTopic
                        ? "bg-[var(--studio-indigo-soft)] border-[var(--studio-primary)] text-[var(--studio-indigo-ink)] font-medium"
                        : "bg-[var(--studio-surface-subtle)] border-[var(--studio-border)] text-[var(--studio-secondary)] hover:bg-white"
                    }`}
                  >
                    {exampleTopic}
                  </button>
                );
              })}
            </div>
          </div>
        </div>

        <div className="lg:col-span-5 space-y-2">
          <div className="flex items-center justify-between gap-2">
            <div className="flex items-center gap-1.5 text-xs font-medium text-[var(--studio-secondary)]">
              <Film className="h-3.5 w-3.5 text-[var(--studio-primary)]" />
              <span>វីដេអូគំរូ</span>
            </div>
            {activeExample && (
              <div className="flex items-center gap-2.5">
                {activeExample.videoUrl && (
                  <button
                    type="button"
                    onClick={openExampleFullscreen}
                    className="inline-flex items-center gap-1 px-2 py-0.5 rounded-[3px] border border-[var(--studio-border)] bg-white hover:bg-[var(--studio-indigo-soft)] hover:border-[var(--studio-primary)] text-[11px] font-medium text-[var(--studio-ink)] transition-colors"
                    title={lang === "km" ? "មើលពេញអេក្រង់" : "Watch Fullscreen"}
                  >
                    <Maximize2 className="h-3 w-3 text-[var(--studio-primary)]" />
                    <span>{lang === "km" ? "ពេញអេក្រង់" : "Fullscreen"}</span>
                  </button>
                )}
                <button
                  type="button"
                  onClick={() => navigate(`/projects/${activeExample.slug}`)}
                  className="inline-flex items-center gap-1 text-[11px] font-medium text-[var(--studio-primary)] hover:underline"
                >
                  បើក Project <ArrowRight className="h-3 w-3" />
                </button>
              </div>
            )}
          </div>

          {activeExample && activeExample.videoUrl ? (
            <div className="space-y-2">
              <div className="relative group rounded-[3px] overflow-hidden border border-[var(--studio-border)] bg-[#0F172A]">
                <video
                  ref={exampleVideoRef}
                  key={activeExample.videoUrl}
                  src={activeExample.videoUrl}
                  poster={activeExample.thumbnailUrl}
                  controls
                  playsInline
                  preload="metadata"
                  onDoubleClick={openExampleFullscreen}
                  className="w-full max-h-[240px] object-contain bg-[#0F172A]"
                />
                <button
                  type="button"
                  onClick={openExampleFullscreen}
                  aria-label={lang === "km" ? "មើលពេញអេក្រង់" : "Watch Fullscreen"}
                  title={lang === "km" ? "មើលពេញអេក្រង់" : "Watch Fullscreen"}
                  className="absolute top-2 right-2 h-7 w-7 rounded-[3px] bg-black/65 hover:bg-black/85 text-white inline-flex items-center justify-center opacity-85 group-hover:opacity-100 transition-opacity"
                >
                  <Maximize2 className="h-3.5 w-3.5" />
                </button>
              </div>
              {exampleProjects.length > 1 && (
                <div className="flex flex-wrap gap-1.5">
                  {exampleProjects.map((proj) => {
                    const isCurrent = proj.slug === activeExample.slug;
                    return (
                      <button
                        key={proj.slug}
                        type="button"
                        onClick={() => setActiveExampleSlug(proj.slug)}
                        className={`px-2 py-0.5 text-[11px] rounded-[3px] border transition-colors ${
                          isCurrent
                            ? "bg-[var(--studio-indigo-soft)] border-[var(--studio-primary)] text-[var(--studio-indigo-ink)] font-medium"
                            : "bg-white border-[var(--studio-border)] text-[var(--studio-secondary)] hover:bg-[var(--studio-surface-subtle)]"
                        }`}
                      >
                        {proj.name || proj.slug}
                      </button>
                    );
                  })}
                </div>
              )}
            </div>
          ) : (
            <div className="rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] p-3 space-y-2.5 flex flex-col justify-between">
              <StyleThumbnail style={selectedStyle} size="lg" />
              <p className="text-xs text-[var(--studio-secondary)] leading-relaxed">
                {selectedStyle.visualPreviewHint}
              </p>
              <button
                type="button"
                onClick={handleCopyAuto}
                className="inline-flex items-center justify-center gap-1.5 px-2.5 py-1.5 text-xs font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-[var(--studio-ink)] hover:bg-[var(--studio-indigo-soft)] w-full transition-colors"
              >
                {copiedAuto ? (
                  <Check className="h-3.5 w-3.5 text-[var(--studio-success-ink)]" />
                ) : (
                  <Copy className="h-3.5 w-3.5" />
                )}
                {copiedAuto ? "បាន Copy Prompt!" : "Copy Prompt បង្កើតគំរូដំបូង"}
              </button>
            </div>
          )}
        </div>
      </div>

      <form onSubmit={handleStart} className="studio-card p-3 space-y-2.5">
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-2.5">
          <label className="block sm:col-span-2">
            <span className="text-xs font-medium text-[var(--studio-secondary)]">
              ប្រធានបទ (Topic)
            </span>
            <input
              type="text"
              value={topic}
              onChange={(e) => setTopic(e.target.value)}
              placeholder="ឧ. សង្ខេបសៀវភៅ The Secret ឬប្រធានបទរបស់អ្នក"
              className="mt-1 w-full px-2.5 py-1.5 text-xs rounded-[3px] border border-[var(--studio-border)] focus:outline-none focus:border-[var(--studio-primary)]"
            />
          </label>

          <SearchableSelect
            label="Format"
            options={FORMAT_OPTIONS}
            value={format}
            onChange={(val) => setFormat(val as "9:16" | "16:9")}
            searchPlaceholder="Search format..."
          />

          <SearchableSelect
            label="Duration"
            options={DURATION_OPTIONS}
            value={duration}
            onChange={setDuration}
            searchPlaceholder="Search duration..."
          />

          <label className="block">
            <span className="text-xs font-medium text-[var(--studio-secondary)]">
              Project Slug (optional)
            </span>
            <input
              type="text"
              value={projectName}
              onChange={(e) => setProjectName(e.target.value)}
              placeholder="my-video-slug"
              className="mt-1 w-full px-2.5 py-1.5 text-xs rounded-[3px] border border-[var(--studio-border)]"
            />
          </label>

          <SearchableSelect
            label="Voice"
            options={voiceOptions}
            value={voice}
            onChange={setVoice}
            searchPlaceholder="Search voices..."
          />

          <SearchableSelect
            label="TTS Model"
            options={modelOptions}
            value={model}
            onChange={setModel}
            searchPlaceholder="Search models..."
            className="sm:col-span-2"
          />

          {voiceStyleOptions.length > 0 && (
            <SearchableSelect
              label={lang === "km" ? "Voice Style (ផ្ទាល់ពី Skill)" : "Voice Style (Live from Skill)"}
              options={voiceStyleOptions}
              value={selectedVoiceStyle?.id ?? ""}
              onChange={(val) => {
                setSelectedVoiceStyleId(val);
                setVoiceStyleManualPick(true);
              }}
              searchPlaceholder="Search voice styles from skill..."
              className="sm:col-span-2 lg:col-span-4"
            />
          )}
        </div>

        <label className="block">
          <span className="text-xs font-medium text-[var(--studio-secondary)]">
            Optional Draft Script
          </span>
          <textarea
            rows={2}
            value={script}
            onChange={(e) => setScript(e.target.value)}
            placeholder="ទុកទទេ ដើម្បីឱ្យ Skill សរសេរ Script ភាសាខ្មែរដោយស្វ័យប្រវត្តិ..."
            className="mt-1 w-full px-2.5 py-1.5 text-xs rounded-[3px] border border-[var(--studio-border)]"
          />
        </label>

        <div className="grid grid-cols-1 lg:grid-cols-2 gap-2.5">
          <div className="p-2.5 rounded-[3px] bg-[var(--studio-surface-subtle)] border border-[var(--studio-border)] space-y-1.5">
            <div className="flex items-center justify-between gap-2">
              <span className="text-xs font-medium text-[var(--studio-ink)]">
                AUTO MODE Prompt
              </span>
              <button
                type="button"
                onClick={handleCopyAuto}
                className="inline-flex items-center gap-1 px-2 py-0.5 text-xs font-medium rounded-[3px] border border-[var(--studio-border)] bg-white text-[var(--studio-secondary)] hover:bg-[var(--studio-indigo-soft)] shrink-0"
              >
                {copiedAuto ? (
                  <Check className="h-3 w-3 text-[var(--studio-success-ink)]" />
                ) : (
                  <Copy className="h-3 w-3" />
                )}
                {copiedAuto ? "Copied" : "Copy"}
              </button>
            </div>
            <div className="p-2.5 rounded-[3px] bg-white border border-[var(--studio-border)] text-xs khmer-safe text-[var(--studio-secondary)] break-words whitespace-pre-wrap">
              {autoPrompt}
            </div>
          </div>

          <div className="p-2.5 rounded-[3px] bg-[var(--studio-surface-subtle)] border border-[var(--studio-border)] space-y-1.5">
            <div className="flex items-center justify-between gap-2">
              <span className="text-xs font-medium text-[var(--studio-ink)]">
                Guided Mode Prompt
              </span>
              <button
                type="button"
                onClick={handleCopyGuided}
                className="inline-flex items-center gap-1 px-2 py-0.5 text-xs font-medium rounded-[3px] border border-[var(--studio-border)] bg-white text-[var(--studio-secondary)] hover:bg-[var(--studio-indigo-soft)] shrink-0"
              >
                {copiedGuided ? (
                  <Check className="h-3 w-3 text-[var(--studio-success-ink)]" />
                ) : (
                  <Copy className="h-3 w-3" />
                )}
                {copiedGuided ? "Copied" : "Copy"}
              </button>
            </div>
            <div className="p-2.5 rounded-[3px] bg-white border border-[var(--studio-border)] text-xs khmer-safe text-[var(--studio-secondary)] break-words">
              {guidedPrompt}
            </div>
          </div>
        </div>

        <div className="p-2.5 rounded-[3px] bg-[var(--studio-surface-subtle)] border border-[var(--studio-border)] space-y-2">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="inline-flex rounded-[3px] border border-[var(--studio-border-strong)] bg-white p-0.5">
              <button
                type="button"
                onClick={() => setUseWebAuth(true)}
                className={`h-7 px-2.5 rounded-[2px] text-xs font-medium inline-flex items-center gap-1.5 transition-colors ${
                  useWebAuth
                    ? "bg-[var(--studio-primary)] text-white"
                    : "text-[var(--studio-secondary)] hover:text-[var(--studio-ink)]"
                }`}
              >
                <ShieldCheck className="h-3.5 w-3.5" />
                <span>Gemini Web Session (Default)</span>
              </button>
              <button
                type="button"
                onClick={() => setUseWebAuth(false)}
                className={`h-7 px-2.5 rounded-[2px] text-xs font-medium inline-flex items-center gap-1.5 transition-colors ${
                  !useWebAuth
                    ? "bg-[var(--studio-primary)] text-white"
                    : "text-[var(--studio-secondary)] hover:text-[var(--studio-ink)]"
                }`}
              >
                <Bot className="h-3.5 w-3.5" />
                <span>Local Agentic AI (Optional · {videoCapableLocalAgents.length})</span>
              </button>
            </div>

            <div className="flex items-center gap-2.5">
              {!useWebAuth && (
                <button
                  type="button"
                  onClick={() => void handleRescanLocalAgents()}
                  disabled={scanningLocalAgents}
                  className="h-7 inline-flex items-center gap-1 px-2 text-[11px] font-medium rounded-[3px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)] disabled:opacity-50"
                >
                  <RefreshCw className={`h-3 w-3 ${scanningLocalAgents ? "animate-spin" : ""}`} />
                  Re-scan PC
                </button>
              )}
              <button
                type="button"
                onClick={() => navigate(useWebAuth ? "/gemini-auth" : "/settings")}
                className="text-xs font-medium text-[var(--studio-primary)] hover:underline"
              >
                {useWebAuth ? "Manage Gemini Auth Accounts →" : "Manage Local AI in Settings →"}
              </button>
            </div>
          </div>

          {useWebAuth ? (
            <div className="flex flex-wrap items-center gap-2">
              <span className="text-[11px] text-[var(--studio-muted)]">
                Works on any PC (no local CLI or API key required):
              </span>
              <select
                value={geminiAccountId}
                onChange={(e) => setGeminiAccountId(e.target.value)}
                className="h-7 px-2 text-xs rounded-[3px] border border-[var(--studio-border)] bg-white text-[var(--studio-ink)]"
              >
                <option value="">
                  Auto (Primary + Healthy Failover · {geminiAuth?.healthyCount ?? 0}/{geminiAuth?.totalCount ?? 0})
                </option>
                {(geminiAuth?.accounts ?? []).map((acc) => (
                  <option key={acc.id} value={acc.id}>
                    {acc.label}{acc.email ? ` (${acc.email})` : ""} — {acc.status}
                  </option>
                ))}
              </select>
            </div>
          ) : videoCapableLocalAgents.length > 0 ? (
            <div className="flex flex-wrap items-center gap-2">
              <span className="text-[11px] text-[var(--studio-muted)]">
                Connected on this PC:
              </span>
              <select
                value={selectedLocalAgent}
                onChange={(e) => setSelectedLocalAgent(e.target.value)}
                className="h-7 px-2 text-xs rounded-[3px] border border-[var(--studio-border)] bg-white text-[var(--studio-ink)]"
              >
                <option value="auto">
                  Auto (Best Connected · {videoCapableLocalAgents[0]?.label})
                </option>
                {videoCapableLocalAgents.map((agent) => (
                  <option key={agent.id} value={agent.id}>
                    {agent.label}
                  </option>
                ))}
              </select>
            </div>
          ) : (
            <div className="flex flex-wrap items-center justify-between gap-2 text-[11px] text-[var(--studio-secondary)]">
              <span>
                No local agentic CLI detected on this PC (optional). Install Claude Code, Codex, Antigravity, Gemini CLI, OpenCode, Cursor, Aider, Goose, Copilot, Qwen, or Kiro — or switch back to Gemini Web Session.
              </span>
            </div>
          )}
        </div>

        <div className="flex flex-wrap items-center justify-end gap-2">
          {job?.status === "running" && (
            <button
              type="button"
              onClick={handleCancel}
              className="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-medium rounded-[3px] border border-[var(--studio-danger-border)] text-[var(--studio-danger-ink)] bg-[var(--studio-danger-bg)]"
            >
              <Square className="h-3.5 w-3.5" /> Cancel Job
            </button>
          )}
          <button
            type="submit"
            disabled={busy || !canRunJob}
            title={
              canRunJob
                ? useWebAuth
                  ? "Run via Gemini Pro Web OAuth (No API Key)"
                  : "Run via local studio agent"
                : useWebAuth
                  ? "Sign in with a Gemini Google account on /gemini-auth first"
                  : "No local agent registered on :8787 — copy AUTO MODE prompt instead"
            }
            className="inline-flex items-center gap-1.5 px-3.5 py-1.5 text-xs font-medium rounded-[3px] bg-[var(--studio-primary)] text-white hover:bg-[var(--studio-primary-hover)] disabled:opacity-50"
          >
            <Play className="h-3.5 w-3.5" />
            {busy
              ? "Starting..."
              : useWebAuth
                ? "Run Video (Gemini Web Auth)"
                : "Run Auto Video Job"}
          </button>
        </div>
      </form>

      {job && (
        <div className="studio-card p-3.5 space-y-3">
          <div className="flex flex-wrap items-center justify-between gap-2 text-xs">
            <div className="flex items-center gap-2">
              <span
                className={`h-2 w-2 rounded-full ${
                  job.status === "running"
                    ? "bg-[#4F46E5] animate-pulse"
                    : job.status === "error" || job.status === "failed" || job.error
                      ? "bg-[#DC2626]"
                      : "bg-[#16A34A]"
                }`}
              />
              <span className="font-semibold text-[var(--studio-ink)] khmer-safe">
                {jobProgress.label || `Job #${job.id} · ${job.status.toUpperCase()}`}
              </span>
            </div>
            <span className="font-mono text-[11px] text-[var(--studio-muted)]">
              {jobProgress.pct}%
            </span>
          </div>

          <div className="h-2 w-full rounded-[2px] bg-slate-200 overflow-hidden">
            <div
              className={`h-full transition-all duration-500 ${
                job.status === "error" || job.status === "failed" || job.error ? "bg-[#DC2626]" : "bg-[#4F46E5]"
              }`}
              style={{ width: `${jobProgress.pct}%` }}
            />
          </div>

          {(job.error || job.status === "error" || job.status === "failed") && (
            <FriendlyErrorBanner
              rawError={job.error || "Video generation failed without an error message."}
            />
          )}

          {(job.status === "error" || job.status === "canceled") && (
            <div className="flex flex-wrap items-center gap-2 pt-1">
              <button
                type="button"
                onClick={() => {
                  if (guidedMode) setGuidedStep(2);
                }}
                className="h-8 inline-flex items-center gap-1.5 px-3 rounded-[2px] border border-[var(--studio-border-strong)] bg-white text-[var(--studio-ink)] text-xs font-medium hover:bg-[var(--studio-surface-subtle)] khmer-safe"
              >
                {t("video.editPrompt")}
              </button>
              <button
                type="button"
                disabled={busy || !canRunJob}
                onClick={() => void runVideoJob()}
                className="h-8 inline-flex items-center gap-1.5 px-3 rounded-[2px] bg-[var(--studio-primary)] text-white text-xs font-medium hover:bg-[var(--studio-primary-hover)] disabled:opacity-50 khmer-safe"
              >
                <Play className="h-3.5 w-3.5" />
                {t("video.retryGenerate")}
              </button>
            </div>
          )}

          {(job.status === "done" || job.status === "completed") && (
            <div className="flex flex-wrap items-center gap-2 pt-1">
              <button
                type="button"
                onClick={() => navigate("/projects")}
                className="h-8 inline-flex items-center gap-1.5 px-3 rounded-[2px] bg-[var(--studio-primary)] text-white text-xs font-medium hover:bg-[var(--studio-primary-hover)]"
              >
                <Film className="h-3.5 w-3.5" />
                <span className="khmer-safe">
                  {lang === "km" ? "មើលវីដេអូក្នុងបណ្ណាល័យ" : "Open in Library"}
                </span>
              </button>
              <button
                type="button"
                onClick={() => navigate("/publish")}
                className="h-8 inline-flex items-center gap-1.5 px-3 rounded-[2px] border border-[var(--studio-border-strong)] bg-white text-[var(--studio-ink)] text-xs font-medium hover:bg-[var(--studio-surface-subtle)]"
              >
                <ArrowRight className="h-3.5 w-3.5" />
                <span className="khmer-safe">
                  {lang === "km" ? "បង្ហោះទៅ Facebook / YouTube" : "Publish Video"}
                </span>
              </button>
            </div>
          )}

          <div>
            <button
              type="button"
              onClick={() => setShowRawLog((v) => !v)}
              className="inline-flex items-center gap-1 text-[11px] font-medium text-[var(--studio-muted)] hover:text-[var(--studio-ink)]"
            >
              {showRawLog ? <ChevronUp className="h-3.5 w-3.5" /> : <ChevronDown className="h-3.5 w-3.5" />}
              <span className="khmer-safe">
                {showRawLog ? t("error.hideDetails") : t("error.showDetails")}
              </span>
            </button>
            {showRawLog && (
              <pre className="mt-2 p-2.5 rounded-[3px] bg-[#0F172A] text-[#E2E8F0] text-xs overflow-auto max-h-60">
                {job.log || "Waiting for output..."}
              </pre>
            )}
          </div>
        </div>
      )}

      {exampleFullscreenOpen && activeExample && activeExample.videoUrl && (
        <div
          className="fixed inset-0 z-50 bg-black/95 flex flex-col"
          role="dialog"
          aria-modal="true"
          aria-label={activeExample.name || activeExample.slug}
          onClick={() => setExampleFullscreenOpen(false)}
        >
          <div
            className="flex items-center justify-between gap-3 px-4 py-3 border-b border-white/10 bg-black/70"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="flex items-center gap-2 min-w-0 text-white">
              <Film className="h-4 w-4 text-indigo-400 shrink-0" />
              <span className="text-xs sm:text-sm font-semibold truncate khmer-safe">
                {activeExample.name || activeExample.slug}
              </span>
              <span className="hidden sm:inline px-1.5 py-0.5 rounded-[2px] bg-white/10 text-[10px] text-white/80">
                Style {selectedStyle.code}
              </span>
            </div>
            <div className="flex items-center gap-2 shrink-0">
              <button
                type="button"
                onClick={triggerNativeFullscreen}
                className="h-8 inline-flex items-center gap-1.5 px-2.5 rounded-[3px] border border-white/20 bg-white/10 hover:bg-white/20 text-xs font-medium text-white transition-colors"
              >
                <Maximize2 className="h-3.5 w-3.5" />
                <span>{lang === "km" ? "ពេញអេក្រង់ OS" : "OS Fullscreen"}</span>
              </button>
              <button
                type="button"
                onClick={() => setExampleFullscreenOpen(false)}
                aria-label="Close"
                className="h-8 inline-flex items-center gap-1 px-2.5 rounded-[3px] bg-white/15 hover:bg-white/25 text-xs font-medium text-white transition-colors"
              >
                <X className="h-4 w-4" />
                <span>ESC</span>
              </button>
            </div>
          </div>
          <div
            className="flex-1 min-h-0 flex items-center justify-center p-3 sm:p-6"
            onClick={(e) => e.stopPropagation()}
          >
            <video
              ref={modalVideoRef}
              key={`modal-${activeExample.videoUrl}`}
              src={activeExample.videoUrl}
              poster={activeExample.thumbnailUrl}
              controls
              autoPlay
              playsInline
              onLoadedMetadata={(e) => {
                if (exampleResumeTime > 0) {
                  e.currentTarget.currentTime = exampleResumeTime;
                }
              }}
              className="max-w-full max-h-full w-auto h-full object-contain rounded-[3px] bg-black shadow-2xl"
            />
          </div>
        </div>
      )}
    </div>
  );
};
