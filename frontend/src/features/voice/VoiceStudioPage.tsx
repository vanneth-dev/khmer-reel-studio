import React, { useEffect, useMemo, useRef, useState } from "react";
import { useNavigate } from "react-router-dom";
import {
  AlertCircle,
  ArrowDown,
  ArrowUp,
  Check,
  ChevronDown,
  ChevronRight,
  Clock,
  Copy,
  Download,
  Loader2,
  Mic,
  Pause,
  Pencil,
  Play,
  Plus,
  RotateCcw,
  Search,
  SlidersHorizontal,
  Sparkles,
  Trash2,
  Upload,
  User,
  Users,
  Volume2,
  X,
} from "lucide-react";
import {
  extractErrorMessage,
  type AudioFileItem,
  type StudioConfig,
} from "../../shared/types/studio";
import { useI18n } from "../../shared/i18n/I18nContext";
import {
  SafeDeleteModal,
  type SafeDeleteTarget,
} from "../../shared/components/SafeDeleteModal";
import {
  audioAssetUrl,
  deleteAudioFile,
  deleteVoiceCloneRef,
  fetchVoiceSidecar,
  generateDialogue,
  generateVoice,
  getVoiceCatalog,
  getVoiceCloneStatus,
  renameAudioFile,
  seedGoogleVoiceRef,
  uploadVoiceCloneRef,
  voicePreviewUrl,
  type DialogueTurn,
  type ExampleScriptItem,
  type TonePresetItem,
  type VoiceCatalogItem,
  type VoiceCloneStatus,
} from "./api";
import { WaveformPlayer, type ActiveAudioTrack } from "./WaveformPlayer";

interface VoiceStudioPageProps {
  config: StudioConfig | null;
  files: AudioFileItem[];
  onFilesChanged: () => Promise<void>;
}

const SPEAKER_COLORS = [
  "bg-indigo-50 text-indigo-700 border-indigo-200",
  "bg-rose-50 text-rose-700 border-rose-200",
  "bg-teal-50 text-teal-700 border-teal-200",
  "bg-amber-50 text-amber-800 border-amber-200",
];

const QUICK_VOICE_IDS = [
  "Charon",
  "km-KH-PisethNeural",
  "km-KH-SreymomNeural",
  "Kore",
  "Puck",
];

function voiceBestFor(v: VoiceCatalogItem, lang: string): string {
  const km = lang === "km";
  switch (v.id) {
    case "Charon":
      return km ? "Reels ខ្មែរ · បច្ចេកវិទ្យា" : "Khmer Reels · Tech";
    case "km-KH-PisethNeural":
      return km ? "Reels ឥតគិតថ្លៃ · ពន្យល់" : "Free Reels · Explainer";
    case "km-KH-SreymomNeural":
      return km ? "ផ្សាយលក់ឥតគិតថ្លៃ · អប់រំ" : "Free Ads · Education";
    case "Gemini-Desktop-Listen":
      return km ? "សាកល្បងលឿន · គ្មាន Key" : "Quick Draft · No Key";
    case "Kore":
    case "Despina":
    case "Pulcherrima":
      return km ? "ផ្សាយផលិតផល · Review" : "Product Ads · Reviews";
    case "Puck":
    case "Fenrir":
    case "Laomedeia":
    case "Sadachbia":
      return km ? "កំប្លែង · TikTok Hook" : "Comedy · TikTok Hooks";
    case "Orus":
    case "Rasalgethi":
    case "Gacrux":
      return km ? "ព័ត៌មាន · អាជីវកម្ម" : "News · Business";
    case "Zephyr":
    case "Iapetus":
    case "Erinome":
    case "Sadaltager":
    case "Alnilam":
      return km ? "បង្រៀន AI · មេរៀន" : "AI Tutorials · Lessons";
    case "Aoede":
    case "Leda":
    case "Sulafat":
    case "Callirrhoe":
    case "Umbriel":
    case "Achird":
    case "Zubenelgenubi":
      return km ? "Vlog · ផតខាស · និទានរឿង" : "Vlog · Podcast · Story";
    default:
      return km ? "ឯកសារ · សម្រង់សម្តី" : "Documentary · Quotes";
  }
}

function estimateDurationSec(text: string, speed: number): number {
  const clean = text.trim();
  if (!clean) return 0;
  return Math.max(1, Math.round(clean.length / (13 * Math.max(0.5, speed))));
}

export const VoiceStudioPage: React.FC<VoiceStudioPageProps> = ({
  config,
  files,
  onFilesChanged,
}) => {
  const navigate = useNavigate();
  const { lang, t } = useI18n();

  const [voices, setVoices] = useState<VoiceCatalogItem[]>([]);
  const [tonePresets, setTonePresets] = useState<TonePresetItem[]>([]);
  const [exampleScripts, setExampleScripts] = useState<ExampleScriptItem[]>([]);
  const [voiceDrawerOpen, setVoiceDrawerOpen] = useState(false);
  const [genderFilter, setGenderFilter] = useState<"all" | "male" | "female">("all");
  const [voiceSearch, setVoiceSearch] = useState("");

  const [mode, setMode] = useState<"single" | "dialogue">("single");
  const [selectedVoiceId, setSelectedVoiceId] = useState("Charon");
  const [model, setModel] = useState("gemini-3.8-flash-tts");
  const [selectedToneId, setSelectedToneId] = useState("phnom-penh-bro");
  const [customStyle, setCustomStyle] = useState("");
  const [speed, setSpeed] = useState(1.0);
  const [pauseMs, setPauseMs] = useState(320);
  const [sfxLevel, setSfxLevel] = useState<"off" | "subtle" | "normal">("off");
  const [filename, setFilename] = useState("khmer_reel_take1");
  const [apiKeyOverride, setApiKeyOverride] = useState("");
  const [showAdvanced, setShowAdvanced] = useState(false);

  const [text, setText] = useState("");
  const [turns, setTurns] = useState<DialogueTurn[]>([
    { speaker: "Dara", voice: "Charon", text: "" },
    { speaker: "Sreymom", voice: "Kore", text: "" },
  ]);

  const previewAudioRef = useRef<HTMLAudioElement | null>(null);
  const previewBlobCacheRef = useRef<Record<string, string>>({});
  const [previewingId, setPreviewingId] = useState<string | null>(null);
  const [loadingPreviewId, setLoadingPreviewId] = useState<string | null>(null);
  const [copiedVoiceId, setCopiedVoiceId] = useState<string | null>(null);

  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [activeTrack, setActiveTrack] = useState<ActiveAudioTrack | null>(null);

  const [vcStatus, setVcStatus] = useState<VoiceCloneStatus | null>(null);
  const [vcRef, setVcRef] = useState<string>("");
  const [vcSteps, setVcSteps] = useState<number>(35);
  const [vcUploading, setVcUploading] = useState(false);
  const [vcSeedingGoogle, setVcSeedingGoogle] = useState(false);
  const vcFileInputRef = useRef<HTMLInputElement | null>(null);

  const [libraryQuery, setLibraryQuery] = useState("");
  const [renamingBase, setRenamingBase] = useState<string | null>(null);
  const [renameValue, setRenameValue] = useState("");
  const [deleteTarget, setDeleteTarget] = useState<SafeDeleteTarget | null>(null);

  useEffect(() => {
    void getVoiceCatalog()
      .then((cat) => {
        setVoices(cat.voices ?? []);
        setTonePresets(cat.tonePresets ?? []);
        setExampleScripts(cat.exampleScripts ?? []);
        if (cat.defaultVoice) setSelectedVoiceId(cat.defaultVoice);
        if (cat.defaultModel) setModel(cat.defaultModel);
        if (cat.tonePresets?.[0]) {
          setSelectedToneId(cat.tonePresets[0].id);
          setCustomStyle(cat.tonePresets[0].prompt);
        }
      })
      .catch(() => null);
    void getVoiceCloneStatus()
      .then((st) => setVcStatus(st))
      .catch(() => null);
  }, []);

  useEffect(() => {
    const cache = previewBlobCacheRef.current;
    return () => {
      if (previewAudioRef.current) {
        previewAudioRef.current.pause();
        previewAudioRef.current = null;
      }
      for (const blobUrl of Object.values(cache)) {
        URL.revokeObjectURL(blobUrl);
      }
    };
  }, []);

  const selectedVoice = useMemo(
    () => voices.find((v) => v.id === selectedVoiceId) ?? voices[0] ?? null,
    [voices, selectedVoiceId]
  );

  const quickVoices = useMemo(() => {
    const byId = new Map(voices.map((v) => [v.id, v]));
    const picks = QUICK_VOICE_IDS.map((id) => byId.get(id)).filter(Boolean) as VoiceCatalogItem[];
    if (selectedVoice && !picks.some((p) => p.id === selectedVoice.id)) {
      return [selectedVoice, ...picks.slice(0, 4)];
    }
    return picks;
  }, [voices, selectedVoice]);

  const filteredVoices = useMemo(() => {
    const q = voiceSearch.trim().toLowerCase();
    return voices.filter((v) => {
      if (genderFilter !== "all" && v.gender !== genderFilter) return false;
      if (!q) return true;
      return (
        v.id.toLowerCase().includes(q) ||
        v.name.toLowerCase().includes(q) ||
        v.nameKm.toLowerCase().includes(q) ||
        v.accentTag.toLowerCase().includes(q) ||
        v.vibeEn.toLowerCase().includes(q) ||
        v.vibeKm.toLowerCase().includes(q)
      );
    });
  }, [voices, genderFilter, voiceSearch]);

  const filteredLibrary = useMemo(() => {
    const q = libraryQuery.trim().toLowerCase();
    if (!q) return files;
    return files.filter(
      (f) =>
        f.baseName.toLowerCase().includes(q) ||
        (f.voice || "").toLowerCase().includes(q) ||
        (f.script || "").toLowerCase().includes(q)
    );
  }, [files, libraryQuery]);

  const handleSelectVoice = (v: VoiceCatalogItem, closeDrawer = false) => {
    setSelectedVoiceId(v.id);
    if (v.recommendedModel) setModel(v.recommendedModel);
    if (closeDrawer) setVoiceDrawerOpen(false);
  };

  const handlePreviewVoice = async (e: React.MouseEvent, v: VoiceCatalogItem) => {
    e.stopPropagation();
    setError(null);

    if (previewingId === v.id) {
      previewAudioRef.current?.pause();
      setPreviewingId(null);
      return;
    }
    if (previewAudioRef.current) previewAudioRef.current.pause();

    setLoadingPreviewId(v.id);
    setPreviewingId(null);

    try {
      let srcUrl = previewBlobCacheRef.current[v.id];
      if (!srcUrl) {
        const res = await fetch(voicePreviewUrl(v.id));
        if (!res.ok) {
          let detail = `HTTP ${res.status}`;
          try {
            const data = (await res.json()) as { error?: string };
            if (data?.error) detail = data.error;
          } catch {
            // ignore non-JSON
          }
          setError(detail);
          setLoadingPreviewId(null);
          return;
        }
        const blob = await res.blob();
        srcUrl = URL.createObjectURL(blob);
        previewBlobCacheRef.current[v.id] = srcUrl;
        setVoices((prev) =>
          prev.map((item) => (item.id === v.id ? { ...item, previewCached: true } : item))
        );
      }

      const audio = new Audio(srcUrl);
      previewAudioRef.current = audio;
      audio.onplaying = () => {
        setLoadingPreviewId(null);
        setPreviewingId(v.id);
      };
      audio.onended = () => {
        setPreviewingId(null);
        setLoadingPreviewId(null);
      };
      audio.onerror = () => {
        setPreviewingId(null);
        setLoadingPreviewId(null);
        setError(`Audio playback failed for ${v.name}.`);
      };
      await audio.play();
    } catch (err) {
      setLoadingPreviewId(null);
      setPreviewingId(null);
      setError(extractErrorMessage(err));
    }
  };

  const handleCopyVoiceForAI = async (e: React.MouseEvent, v: VoiceCatalogItem) => {
    e.stopPropagation();
    const activeTone = tonePresets.find((tp) => tp.id === selectedToneId);
    const tonePart = activeTone ? ` style="${activeTone.labelEn}"` : "";
    const snippet = `voice=${v.id} model=${v.recommendedModel}${tonePart} speed=${speed.toFixed(1)}`;
    try {
      await navigator.clipboard.writeText(snippet);
      setCopiedVoiceId(v.id);
      setTimeout(() => {
        setCopiedVoiceId((cur) => (cur === v.id ? null : cur));
      }, 1500);
    } catch {
      // clipboard unavailable
    }
  };

  const handleSelectTone = (tone: TonePresetItem) => {
    setSelectedToneId(tone.id);
    setCustomStyle(tone.prompt);
    if (tone.defaultSpeed > 0) setSpeed(tone.defaultSpeed);
  };

  const handleApplyExample = (ex: ExampleScriptItem) => {
    setError(null);
    const matchedTone = tonePresets.find((tp) => tp.id === ex.toneId);
    if (matchedTone) handleSelectTone(matchedTone);
    if (ex.mode === "dialogue" && ex.turns?.length) {
      setMode("dialogue");
      setTurns(ex.turns.map((turn) => ({ ...turn })));
      setFilename(`dialogue_${ex.id}`);
    } else {
      setMode("single");
      setText(ex.text || "");
      setFilename(`khmer_${ex.id}`);
    }
  };

  const handleUpdateTurn = (idx: number, patch: Partial<DialogueTurn>) => {
    setTurns((prev) => prev.map((item, i) => (i === idx ? { ...item, ...patch } : item)));
  };

  const handleMoveTurn = (idx: number, dir: -1 | 1) => {
    const nextIdx = idx + dir;
    if (nextIdx < 0 || nextIdx >= turns.length) return;
    setTurns((prev) => {
      const cp = [...prev];
      const [moved] = cp.splice(idx, 1);
      cp.splice(nextIdx, 0, moved);
      return cp;
    });
  };

  const handleAddTurn = () => {
    const isEven = turns.length % 2 === 0;
    setTurns((prev) => [
      ...prev,
      { speaker: isEven ? "Dara" : "Sreymom", voice: isEven ? "Charon" : "Kore", text: "" },
    ]);
  };

  const handleRemoveTurn = (idx: number) => {
    if (turns.length <= 1) return;
    setTurns((prev) => prev.filter((_, i) => i !== idx));
  };

  const handleGenerate = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);

    if (mode === "single" && !text.trim()) {
      setError(
        lang === "km"
          ? "សូមបញ្ចូលអត្ថបទ ឬចុចអត្ថបទគំរូខាងលើជាមុនសិន។"
          : "Enter a script or click one of the example chips above first."
      );
      return;
    }
    if (mode === "dialogue" && !turns.some((turn) => turn.text.trim())) {
      setError(
        lang === "km"
          ? "សូមបញ្ចូលអត្ថបទយ៉ាងហោចណាស់ ១ វេនសន្ទនា។"
          : "Enter text for at least one dialogue turn."
      );
      return;
    }

    setBusy(true);
    try {
      const result =
        mode === "dialogue"
          ? await generateDialogue({
              filename: filename.trim() || "khmer_dialogue",
              model,
              style: customStyle,
              speed,
              pauseMs,
              enableSfx: sfxLevel !== "off",
              sfxLevel,
              apiKey: apiKeyOverride.trim() || undefined,
              turns: turns.filter((turn) => turn.text.trim() !== ""),
            })
          : await generateVoice({
              filename: filename.trim() || "khmer_voice",
              model,
              voice: selectedVoiceId,
              style: customStyle,
              text: text.trim(),
              speed,
              enableSfx: sfxLevel !== "off",
              sfxLevel,
              apiKey: apiKeyOverride.trim() || undefined,
              voiceCloneRef: vcRef || undefined,
              voiceCloneSteps: vcRef ? vcSteps : undefined,
            });

      setActiveTrack({
        baseName: result.baseName,
        audioFile: result.mp3File || result.wavFile,
        mp3File: result.mp3File,
        wavFile: result.wavFile,
        srtFile: result.srtFile,
        vttFile: result.vttFile,
        txtFile: result.txtFile,
        jsonFile: result.jsonFile,
        voice: result.voice,
        model: result.modelUsed,
        durationSec: result.durationSec,
        cues: result.cues ?? [],
        script:
          mode === "single"
            ? text.trim()
            : turns.map((x) => `${x.speaker}: ${x.text}`).join("\n"),
      });
      await onFilesChanged();
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setBusy(false);
    }
  };

  const handlePlaySaved = async (item: AudioFileItem) => {
    const audioFile = item.mp3File || item.wavFile;
    if (!audioFile) return;
    const sidecar = item.jsonFile ? await fetchVoiceSidecar(item.baseName) : null;
    setActiveTrack({
      baseName: item.baseName,
      audioFile,
      mp3File: item.mp3File,
      wavFile: item.wavFile,
      srtFile: item.srtFile,
      vttFile: item.vttFile,
      txtFile: item.txtFile,
      jsonFile: item.jsonFile,
      voice: sidecar?.voice || item.voice,
      model: sidecar?.model || item.model,
      durationSec: sidecar?.durationSec || item.durationSec,
      cues: sidecar?.cues ?? [],
      script: sidecar?.script || item.script,
    });
  };

  const handleReuseSaved = async (item: AudioFileItem) => {
    const sidecar = item.jsonFile ? await fetchVoiceSidecar(item.baseName) : null;
    if (sidecar?.mode === "dialogue" && sidecar.turns?.length) {
      setMode("dialogue");
      setTurns(sidecar.turns);
    } else {
      setMode("single");
      setText(sidecar?.script || item.script || "");
    }
    setFilename(`${item.baseName}_v2`);
    if (sidecar?.voice) {
      const matched = voices.find((v) => v.id === sidecar.voice);
      if (matched) handleSelectVoice(matched);
    }
  };

  const handleSaveRename = async (oldBase: string) => {
    const next = renameValue.trim();
    if (!next || next === oldBase) {
      setRenamingBase(null);
      return;
    }
    try {
      await renameAudioFile(oldBase, next);
      setRenamingBase(null);
      await onFilesChanged();
    } catch (err) {
      setError(extractErrorMessage(err));
    }
  };

  const handleDeleteSaved = (baseName: string) => {
    setDeleteTarget({
      scope: "local_video",
      title: `Delete saved voiceover "${baseName}"?`,
      itemName: `${baseName} (.mp3 / .wav / .srt / .vtt / .txt / .json)`,
      consequences: ["Deletes this local audio take and its subtitle files from disk."],
      safeNotes: ["Already-published social media posts are not affected."],
      onConfirm: async () => {
        await deleteAudioFile(baseName);
        if (activeTrack?.baseName === baseName) setActiveTrack(null);
        await onFilesChanged();
      },
    });
  };

  const handleUseInVideo = (track: ActiveAudioTrack) => {
    const params = new URLSearchParams();
    params.set("topic", track.script ? track.script.slice(0, 140) : track.baseName);
    params.set("step", "2");
    navigate(`/video?${params.toString()}`);
  };

  const activeTextForEstimate =
    mode === "single" ? text : turns.map((x) => x.text).join(" ");
  const estSec = estimateDurationSec(activeTextForEstimate, speed);

  return (
    <div className="space-y-5">
      {/* Quiet Studio Header + Mode Toggle */}
      <header className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="flex items-center gap-3">
          <div className="h-9 w-9 rounded-[3px] bg-[var(--studio-indigo-soft)] border border-[var(--studio-indigo-border)] flex items-center justify-center shrink-0">
            <Mic className="h-4.5 w-4.5 text-[var(--studio-primary)]" />
          </div>
          <div>
            <h1 className="text-lg font-semibold tracking-tight text-[var(--studio-ink)] khmer-safe">
              {t("voice.title")}
            </h1>
            <p className="text-xs text-[var(--studio-muted)] khmer-safe">
              {t("voice.subtitle")}
            </p>
          </div>
        </div>

        <div className="inline-flex rounded-[3px] border border-[var(--studio-border-strong)] bg-white p-0.5 self-start sm:self-auto">
          <button
            type="button"
            onClick={() => setMode("single")}
            className={`h-8 inline-flex items-center gap-1.5 px-3 rounded-[2px] text-xs font-medium transition-colors khmer-safe ${
              mode === "single"
                ? "bg-[var(--studio-primary)] text-white"
                : "text-[var(--studio-secondary)] hover:text-[var(--studio-ink)]"
            }`}
          >
            <User className="h-3.5 w-3.5" />
            {t("voice.modeSingle")}
          </button>
          <button
            type="button"
            onClick={() => setMode("dialogue")}
            className={`h-8 inline-flex items-center gap-1.5 px-3 rounded-[2px] text-xs font-medium transition-colors khmer-safe ${
              mode === "dialogue"
                ? "bg-[var(--studio-primary)] text-white"
                : "text-[var(--studio-secondary)] hover:text-[var(--studio-ink)]"
            }`}
          >
            <Users className="h-3.5 w-3.5" />
            {t("voice.modeDialogue")}
          </button>
        </div>
      </header>

      {error && (
        <div
          role="alert"
          className="flex items-start justify-between gap-3 px-4 py-3 rounded-[3px] bg-[var(--studio-danger-bg)] border border-[var(--studio-danger-border)] text-xs text-[var(--studio-danger-ink)]"
        >
          <div className="flex items-start gap-2">
            <AlertCircle className="h-4 w-4 shrink-0 mt-0.5" />
            <span className="khmer-safe">{error}</span>
          </div>
          <button type="button" onClick={() => setError(null)}>
            <X className="h-3.5 w-3.5" />
          </button>
        </div>
      )}

      <div className="grid grid-cols-1 xl:grid-cols-12 gap-5 items-start">
        {/* Left: Script-First Studio Desk */}
        <form onSubmit={(e) => void handleGenerate(e)} className="xl:col-span-8 space-y-4">
          {/* Hero Script Canvas */}
          <section className="studio-card overflow-hidden">
            {/* 1-Click Sample Strip */}
            <div className="px-4 py-2.5 bg-[var(--studio-surface-subtle)] border-b border-[var(--studio-border)] flex flex-wrap items-center gap-1.5">
              <span className="text-[11px] font-medium text-[var(--studio-muted)] inline-flex items-center gap-1 mr-1 khmer-safe">
                <Sparkles className="h-3.5 w-3.5 text-[var(--studio-primary)]" />
                {t("voice.examplesLabel")}
              </span>
              {exampleScripts.map((ex) => (
                <button
                  key={ex.id}
                  type="button"
                  onClick={() => handleApplyExample(ex)}
                  className="h-6 px-2.5 rounded-[2px] border border-[var(--studio-border)] bg-white hover:border-[var(--studio-primary)] hover:text-[var(--studio-primary)] text-[11px] font-medium text-[var(--studio-secondary)] transition-colors khmer-safe"
                >
                  {lang === "km" ? ex.labelKm : ex.labelEn}
                </button>
              ))}
            </div>

            {/* Main Writing Area */}
            <div className="p-4 space-y-4">
              {mode === "single" ? (
                <div className="space-y-2">
                  <textarea
                    rows={6}
                    value={text}
                    onChange={(e) => setText(e.target.value)}
                    placeholder={t("voice.scriptPlaceholder")}
                    className="w-full rounded-[3px] border border-[var(--studio-border)] focus:border-[var(--studio-primary)] bg-white p-3.5 text-[15px] text-[var(--studio-ink)] khmer-safe leading-relaxed placeholder:text-slate-400 resize-y"
                  />
                  <div className="flex items-center justify-between text-[11px] text-[var(--studio-muted)]">
                    <button
                      type="button"
                      onClick={() =>
                        setText((prev) => (prev ? `${prev.trimEnd()} ... ` : "... "))
                      }
                      className="h-6 px-2 rounded-[2px] border border-[var(--studio-border)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[11px] font-medium text-[var(--studio-secondary)] khmer-safe"
                    >
                      {t("voice.insertPause")}
                    </button>
                    <span className="tabular-nums">
                      {text.length} chars ({estSec > 0 ? `~${estSec}s` : "0s"})
                    </span>
                  </div>
                </div>
              ) : (
                <div className="space-y-2.5">
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <span className="text-xs font-semibold text-[var(--studio-ink)] khmer-safe">
                      {t("voice.dialogueTurns")} ({turns.length})
                    </span>
                    <div className="flex items-center gap-2.5">
                      <label className="inline-flex items-center gap-1.5 text-[11px] text-[var(--studio-muted)] khmer-safe">
                        <Clock className="h-3 w-3" />
                        {t("voice.pauseBetween")}
                        <select
                          value={pauseMs}
                          onChange={(e) => setPauseMs(Number(e.target.value))}
                          className="h-6 rounded-[2px] border border-[var(--studio-border)] bg-white px-1.5 text-[11px] text-[var(--studio-ink)]"
                        >
                          <option value={180}>180ms</option>
                          <option value={320}>320ms</option>
                          <option value={500}>500ms</option>
                          <option value={800}>800ms</option>
                        </select>
                      </label>
                      <button
                        type="button"
                        onClick={handleAddTurn}
                        className="h-7 inline-flex items-center gap-1 px-2.5 rounded-[2px] bg-[var(--studio-indigo-soft)] border border-[var(--studio-indigo-border)] text-[11px] font-medium text-[var(--studio-indigo-ink)] hover:bg-indigo-100 khmer-safe"
                      >
                        <Plus className="h-3 w-3" />
                        {t("voice.addTurn")}
                      </button>
                    </div>
                  </div>

                  <div className="space-y-2">
                    {turns.map((turn, idx) => {
                      const colorClass = SPEAKER_COLORS[idx % SPEAKER_COLORS.length];
                      return (
                        <div
                          key={idx}
                          className="rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]/50 p-2.5 space-y-2"
                        >
                          <div className="flex flex-wrap items-center justify-between gap-2">
                            <div className="flex flex-wrap items-center gap-2">
                              <span
                                className={`px-1.5 py-0.5 rounded-[2px] border text-[10px] font-semibold ${colorClass}`}
                              >
                                #{idx + 1}
                              </span>
                              <input
                                type="text"
                                value={turn.speaker}
                                onChange={(e) =>
                                  handleUpdateTurn(idx, { speaker: e.target.value })
                                }
                                placeholder={t("voice.speakerLabel")}
                                className="h-7 w-28 px-2 rounded-[2px] border border-[var(--studio-border-strong)] bg-white text-xs font-medium text-[var(--studio-ink)] khmer-safe"
                              />
                              <select
                                value={turn.voice}
                                onChange={(e) =>
                                  handleUpdateTurn(idx, { voice: e.target.value })
                                }
                                className="h-7 px-2 rounded-[2px] border border-[var(--studio-border-strong)] bg-white text-xs text-[var(--studio-ink)] khmer-safe"
                              >
                                {voices.map((v) => (
                                  <option key={v.id} value={v.id}>
                                    {lang === "km" ? v.nameKm : v.name} ({v.khmerScore}%)
                                  </option>
                                ))}
                              </select>
                            </div>
                            <div className="flex items-center gap-1">
                              <button
                                type="button"
                                onClick={() => handleMoveTurn(idx, -1)}
                                disabled={idx === 0}
                                className="p-1 rounded-[2px] text-[var(--studio-muted)] hover:bg-white disabled:opacity-30"
                              >
                                <ArrowUp className="h-3.5 w-3.5" />
                              </button>
                              <button
                                type="button"
                                onClick={() => handleMoveTurn(idx, 1)}
                                disabled={idx === turns.length - 1}
                                className="p-1 rounded-[2px] text-[var(--studio-muted)] hover:bg-white disabled:opacity-30"
                              >
                                <ArrowDown className="h-3.5 w-3.5" />
                              </button>
                              <button
                                type="button"
                                onClick={() => handleRemoveTurn(idx)}
                                disabled={turns.length <= 1}
                                className="p-1 rounded-[2px] text-[var(--studio-muted)] hover:bg-red-50 hover:text-red-600 disabled:opacity-30"
                              >
                                <Trash2 className="h-3.5 w-3.5" />
                              </button>
                            </div>
                          </div>
                          <textarea
                            rows={2}
                            value={turn.text}
                            onChange={(e) => handleUpdateTurn(idx, { text: e.target.value })}
                            placeholder={t("voice.scriptPlaceholder")}
                            className="w-full rounded-[2px] border border-[var(--studio-border-strong)] bg-white px-2.5 py-1.5 text-sm text-[var(--studio-ink)] khmer-safe leading-relaxed"
                          />
                        </div>
                      );
                    })}
                  </div>
                </div>
              )}

              {/* Compact Voice Selector Row (Single Mode — Zero Wall of Cards!) */}
              {mode === "single" && selectedVoice && (
                <div className="space-y-2.5 pt-2 border-t border-[var(--studio-border)]">
                  <div className="flex flex-wrap items-center justify-between gap-2 rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]/70 px-3 py-2.5">
                    <div className="flex items-center gap-2.5 min-w-0">
                      <span
                        className="h-3 w-3 rounded-full shrink-0"
                        style={{ backgroundColor: selectedVoice.badgeColor }}
                      />
                      <div className="min-w-0">
                        <div className="flex flex-wrap items-center gap-1.5">
                          <span className="text-xs font-semibold text-[var(--studio-ink)] khmer-safe">
                            {lang === "km" ? selectedVoice.nameKm : selectedVoice.name}
                          </span>
                          <span className="px-1.5 py-0.2 rounded-[2px] bg-emerald-50 border border-emerald-200 text-[10px] font-semibold text-emerald-700 tabular-nums">
                            {t("voice.khmerClarity")} {selectedVoice.khmerScore}%
                          </span>
                          <span className="px-1.5 py-0.2 rounded-[2px] bg-white border border-[var(--studio-border)] text-[10px] text-[var(--studio-secondary)] khmer-safe">
                            {lang === "km" ? selectedVoice.usageLabelKm : selectedVoice.usageLabelEn}
                          </span>
                        </div>
                        <p className="text-[11px] text-[var(--studio-muted)] truncate khmer-safe">
                          {lang === "km" ? selectedVoice.vibeKm : selectedVoice.vibeEn}
                        </p>
                      </div>
                    </div>

                    <div className="flex items-center gap-1.5 shrink-0">
                      <button
                        type="button"
                        onClick={(e) => void handleCopyVoiceForAI(e, selectedVoice)}
                        className="h-7 inline-flex items-center gap-1 px-2.5 rounded-[2px] border border-[var(--studio-border-strong)] bg-white hover:border-[var(--studio-primary)] hover:text-[var(--studio-primary)] text-[11px] font-medium text-[var(--studio-secondary)] khmer-safe"
                        title="Copy voice keyword for AI Agent / khmer-video skill"
                      >
                        {copiedVoiceId === selectedVoice.id ? (
                          <Check className="h-3 w-3 text-emerald-600" />
                        ) : (
                          <Copy className="h-3 w-3" />
                        )}
                        {copiedVoiceId === selectedVoice.id ? t("voice.copiedAI") : t("voice.copyForAI")}
                      </button>
                      <button
                        type="button"
                        onClick={(e) => void handlePreviewVoice(e, selectedVoice)}
                        disabled={loadingPreviewId === selectedVoice.id}
                        className="h-7 inline-flex items-center gap-1 px-2.5 rounded-[2px] border border-[var(--studio-border-strong)] bg-white hover:border-[var(--studio-primary)] hover:text-[var(--studio-primary)] text-[11px] font-medium text-[var(--studio-ink)] khmer-safe"
                      >
                        {loadingPreviewId === selectedVoice.id ? (
                          <Loader2 className="h-3 w-3 animate-spin" />
                        ) : previewingId === selectedVoice.id ? (
                          <Pause className="h-3 w-3" />
                        ) : (
                          <Play className="h-3 w-3" />
                        )}
                        {previewingId === selectedVoice.id ? t("voice.stopPreview") : t("voice.preview")}
                      </button>
                      <button
                        type="button"
                        onClick={() => setVoiceDrawerOpen(true)}
                        className="h-7 inline-flex items-center gap-1 px-2.5 rounded-[2px] bg-[var(--studio-indigo-soft)] border border-[var(--studio-indigo-border)] text-[11px] font-medium text-[var(--studio-indigo-ink)] hover:bg-indigo-100 khmer-safe"
                      >
                        <SlidersHorizontal className="h-3 w-3" />
                        {t("voice.changeVoice")}
                      </button>
                    </div>
                  </div>

                  {/* Quick-Pick Favorite Voice Pills */}
                  <div className="flex flex-wrap items-center gap-1.5">
                    <span className="text-[11px] text-[var(--studio-muted)] mr-0.5 khmer-safe">
                      {t("voice.quickVoices")}:
                    </span>
                    {quickVoices.map((v) => {
                      const active = selectedVoiceId === v.id;
                      return (
                        <button
                          key={v.id}
                          type="button"
                          onClick={() => handleSelectVoice(v)}
                          className={`h-7 inline-flex items-center gap-1.5 px-2.5 rounded-[2px] border text-[11px] font-medium transition-colors khmer-safe ${
                            active
                              ? "border-[var(--studio-primary)] bg-[var(--studio-indigo-soft)] text-[var(--studio-indigo-ink)]"
                              : "border-[var(--studio-border)] bg-white text-[var(--studio-secondary)] hover:bg-[var(--studio-surface-subtle)]"
                          }`}
                        >
                          <span
                            className="h-2 w-2 rounded-full"
                            style={{ backgroundColor: v.badgeColor }}
                          />
                          <span>{lang === "km" ? v.nameKm.split(" ")[0] : v.id === "km-KH-PisethNeural" ? "Piseth" : v.id === "km-KH-SreymomNeural" ? "Sreymom" : v.id}</span>
                          <span className="text-[10px] opacity-75 tabular-nums">{v.khmerScore}%</span>
                        </button>
                      );
                    })}
                  </div>
                </div>
              )}

              {/* Tone Pills */}
              <div className="space-y-2 pt-2 border-t border-[var(--studio-border)]">
                <span className="text-xs font-medium text-[var(--studio-secondary)] block khmer-safe">
                  {t("voice.toneLabel")}
                </span>
                <div className="flex flex-wrap gap-1.5">
                  {tonePresets.map((tone) => {
                    const active = selectedToneId === tone.id;
                    return (
                      <button
                        key={tone.id}
                        type="button"
                        onClick={() => handleSelectTone(tone)}
                        title={lang === "km" ? tone.vibeKm : tone.vibeEn}
                        className={`h-7 px-2.5 rounded-[2px] border text-xs font-medium transition-colors khmer-safe ${
                          active
                            ? "border-[var(--studio-primary)] bg-[var(--studio-indigo-soft)] text-[var(--studio-indigo-ink)]"
                            : "border-[var(--studio-border)] bg-white text-[var(--studio-secondary)] hover:bg-[var(--studio-surface-subtle)]"
                        }`}
                      >
                        {lang === "km" ? tone.labelKm : tone.labelEn}
                      </button>
                    );
                  })}
                </div>
              </div>

              {/* Local Human Voice Clone (Seed-VC · Free) */}
              {mode === "single" && vcStatus && (
                <div className="pt-2 border-t border-[var(--studio-border)]">
                  <div className="rounded-[3px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]/70 px-3 py-2.5 flex flex-wrap items-center justify-between gap-2">
                    <div className="min-w-0">
                      <div className="flex items-center gap-1.5">
                        <span className="text-xs font-semibold text-[var(--studio-ink)] khmer-safe">
                          {lang === "km" ? "បម្លែងសំឡេងមនុស្សពិត (Seed-VC · ឥតគិតថ្លៃ)" : "Human Voice Clone (Seed-VC · Local Free)"}
                        </span>
                        <span
                          className={`px-1.5 py-0.2 rounded-[2px] text-[10px] font-semibold border ${
                            vcStatus.installed
                              ? "bg-emerald-50 text-emerald-700 border-emerald-200"
                              : "bg-amber-50 text-amber-800 border-amber-200"
                          }`}
                        >
                          {vcStatus.installed ? "Ready" : "Not installed"}
                        </span>
                      </div>
                      <p className="text-[11px] text-[var(--studio-muted)] khmer-safe">
                        {vcStatus.installed
                          ? lang === "km"
                            ? "បញ្ចូលសំឡេងខ្មែរពិត ៥–១៥ វិនាទី ដើម្បីបម្លែង Piseth ទៅជាសំឡេងមនុស្សពិត ១០០%"
                            : "Upload a clean 5–15s Khmer voice clip to convert Piseth into a real human voice locally"
                          : `Run ${vcStatus.installHint} to enable local Seed-VC voice cloning`}
                      </p>
                    </div>

                    {vcStatus.installed && (
                      <div className="flex flex-wrap items-center gap-1.5">
                        <select
                          value={vcRef}
                          onChange={(e) => setVcRef(e.target.value)}
                          className="h-7 px-2 rounded-[2px] border border-[var(--studio-border-strong)] bg-white text-xs text-[var(--studio-ink)] max-w-[180px]"
                        >
                          <option value="">
                            {lang === "km" ? "បិទ (សំឡេងដើម)" : "Off (original voice)"}
                          </option>
                          {vcStatus.references.map((ref) => (
                            <option key={ref.name} value={ref.name}>
                              {ref.label}{ref.durationSec > 0 ? ` (${ref.durationSec.toFixed(0)}s)` : ""}
                            </option>
                          ))}
                        </select>

                        {vcRef && (
                          <select
                            value={vcSteps}
                            onChange={(e) => setVcSteps(Number(e.target.value))}
                            title="Seed-VC Diffusion Quality"
                            className="h-7 px-2 rounded-[2px] border border-[var(--studio-border-strong)] bg-white text-xs text-[var(--studio-ink)]"
                          >
                            <option value={20}>Fast (20)</option>
                            <option value={35}>Google HD (35)</option>
                            <option value={50}>Ultra (50)</option>
                          </select>
                        )}

                        <button
                          type="button"
                          disabled={vcSeedingGoogle}
                          onClick={async () => {
                            setVcSeedingGoogle(true);
                            setError(null);
                            try {
                              const targetVoice = selectedVoiceId.toLowerCase().includes("sreymom") || selectedVoice?.gender === "female" ? "Kore" : "Charon";
                              const res = await seedGoogleVoiceRef(targetVoice);
                              setVcStatus(res.status);
                              setVcRef(res.uploaded);
                            } catch (err) {
                              setError(extractErrorMessage(err));
                            } finally {
                              setVcSeedingGoogle(false);
                            }
                          }}
                          className="h-7 inline-flex items-center gap-1 px-2.5 rounded-[2px] bg-[var(--studio-indigo-soft)] border border-[var(--studio-indigo-border)] text-[11px] font-medium text-[var(--studio-indigo-ink)] hover:bg-indigo-100 khmer-safe"
                          title="Generate a 1-time Google Gemini TTS (Charon/Kore) reference clip so Piseth sounds like Google TTS offline"
                        >
                          {vcSeedingGoogle ? <Loader2 className="h-3 w-3 animate-spin" /> : <Sparkles className="h-3 w-3" />}
                          {lang === "km" ? "បង្កើតគំរូ Google TTS" : "+ Google TTS Ref"}
                        </button>

                        <input
                          ref={vcFileInputRef}
                          type="file"
                          accept="audio/*"
                          className="hidden"
                          onChange={async (e) => {
                            const file = e.target.files?.[0];
                            e.target.value = "";
                            if (!file) return;
                            setVcUploading(true);
                            setError(null);
                            try {
                              const res = await uploadVoiceCloneRef(file);
                              setVcStatus(res.status);
                              setVcRef(res.uploaded);
                            } catch (err) {
                              setError(extractErrorMessage(err));
                            } finally {
                              setVcUploading(false);
                            }
                          }}
                        />
                        <button
                          type="button"
                          disabled={vcUploading}
                          onClick={() => vcFileInputRef.current?.click()}
                          className="h-7 inline-flex items-center gap-1 px-2.5 rounded-[2px] border border-[var(--studio-border-strong)] bg-white hover:border-[var(--studio-primary)] hover:text-[var(--studio-primary)] text-[11px] font-medium text-[var(--studio-ink)] khmer-safe"
                        >
                          {vcUploading ? <Loader2 className="h-3 w-3 animate-spin" /> : <Upload className="h-3 w-3" />}
                          {lang === "km" ? "បញ្ចូលសំឡេងគំរូ" : "Upload Voice Clip"}
                        </button>

                        {vcRef && (
                          <button
                            type="button"
                            onClick={async () => {
                              try {
                                const next = await deleteVoiceCloneRef(vcRef);
                                setVcStatus(next);
                                setVcRef("");
                              } catch (err) {
                                setError(extractErrorMessage(err));
                              }
                            }}
                            className="h-7 px-1.5 rounded-[2px] border border-[var(--studio-border)] bg-white hover:bg-red-50 hover:text-red-600 text-[var(--studio-muted)]"
                            title="Remove reference voice clip"
                          >
                            <Trash2 className="h-3 w-3" />
                          </button>
                        )}
                      </div>
                    )}
                  </div>
                </div>
              )}

              {/* Clean Footer Action Bar: Speed + SFX + Filename + Primary Generate Button */}
              <div className="flex flex-wrap items-end justify-between gap-3 pt-3 border-t border-[var(--studio-border)]">
                <div className="flex flex-wrap items-center gap-4">
                  <label className="space-y-1">
                    <span className="text-[11px] text-[var(--studio-muted)] flex items-center gap-2 khmer-safe">
                      <span>{t("voice.speedLabel")}</span>
                      <span className="font-semibold text-[var(--studio-ink)] tabular-nums">
                        {speed.toFixed(2)}×
                      </span>
                    </span>
                    <input
                      type="range"
                      min={0.75}
                      max={1.5}
                      step={0.05}
                      value={speed}
                      onChange={(e) => setSpeed(Number(e.target.value))}
                      className="w-28 accent-[var(--studio-primary)]"
                    />
                  </label>

                  <div className="space-y-1">
                    <span className="text-[11px] text-[var(--studio-muted)] block khmer-safe">
                      {t("voice.sfxLabel")}
                    </span>
                    <div className="inline-flex rounded-[2px] border border-[var(--studio-border-strong)] bg-white p-0.5">
                      {(["off", "subtle", "normal"] as const).map((lvl) => (
                        <button
                          key={lvl}
                          type="button"
                          onClick={() => setSfxLevel(lvl)}
                          className={`h-6 px-2 rounded-[2px] text-[11px] font-medium transition-colors khmer-safe ${
                            sfxLevel === lvl
                              ? "bg-[var(--studio-primary)] text-white"
                              : "text-[var(--studio-secondary)]"
                          }`}
                        >
                          {lvl === "off"
                            ? t("voice.sfxOff")
                            : lvl === "subtle"
                              ? t("voice.sfxSubtle")
                              : t("voice.sfxNormal")}
                        </button>
                      ))}
                    </div>
                  </div>

                  <label className="space-y-1">
                    <span className="text-[11px] text-[var(--studio-muted)] block khmer-safe">
                      {t("voice.filenameLabel")}
                    </span>
                    <input
                      type="text"
                      value={filename}
                      onChange={(e) => setFilename(e.target.value)}
                      className="h-7 w-40 px-2 rounded-[2px] border border-[var(--studio-border-strong)] bg-white text-xs text-[var(--studio-ink)]"
                    />
                  </label>
                </div>

                <button
                  type="submit"
                  disabled={busy}
                  className="h-9 inline-flex items-center gap-2 px-5 rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white text-xs font-semibold transition-colors disabled:opacity-50 khmer-safe"
                >
                  {busy ? (
                    <>
                      <Loader2 className="h-4 w-4 animate-spin" />
                      {t("voice.generating")}
                    </>
                  ) : (
                    <>
                      <Volume2 className="h-4 w-4" />
                      {mode === "dialogue" ? t("voice.generateDialogueBtn") : t("voice.generateBtn")}
                    </>
                  )}
                </button>
              </div>

              {/* Tucked-Away Advanced Drawer */}
              <div>
                <button
                  type="button"
                  onClick={() => setShowAdvanced((v) => !v)}
                  className="inline-flex items-center gap-1 text-[11px] text-[var(--studio-muted)] hover:text-[var(--studio-ink)] khmer-safe"
                >
                  {showAdvanced ? (
                    <ChevronDown className="h-3.5 w-3.5" />
                  ) : (
                    <ChevronRight className="h-3.5 w-3.5" />
                  )}
                  {showAdvanced ? t("voice.hideInstructions") : t("voice.customizeInstructions")}
                </button>

                {showAdvanced && (
                  <div className="mt-2.5 space-y-2.5 rounded-[3px] bg-[var(--studio-surface-subtle)] border border-[var(--studio-border)] p-3">
                    <div className="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
                      <label className="space-y-1">
                        <span className="text-[11px] font-medium text-[var(--studio-secondary)]">
                          TTS Engine
                        </span>
                        <select
                          value={model}
                          onChange={(e) => setModel(e.target.value)}
                          className="w-full h-8 px-2 rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-xs text-[var(--studio-ink)]"
                        >
                          {(config?.models ?? []).map((m) => (
                            <option key={m.id} value={m.id}>
                              {m.label}
                            </option>
                          ))}
                        </select>
                      </label>
                      <label className="space-y-1">
                        <span className="text-[11px] font-medium text-[var(--studio-secondary)]">
                          Optional Gemini API Key Override
                        </span>
                        <input
                          type="password"
                          value={apiKeyOverride}
                          onChange={(e) => setApiKeyOverride(e.target.value)}
                          placeholder="Uses .env key automatically if blank"
                          className="w-full h-8 px-2.5 rounded-[3px] border border-[var(--studio-border-strong)] bg-white text-xs text-[var(--studio-ink)]"
                        />
                      </label>
                    </div>
                    <label className="space-y-1 block">
                      <span className="text-[11px] font-medium text-[var(--studio-secondary)]">
                        Custom Voice Style Prompt
                      </span>
                      <textarea
                        rows={3}
                        value={customStyle}
                        onChange={(e) => setCustomStyle(e.target.value)}
                        className="w-full rounded-[3px] border border-[var(--studio-border-strong)] bg-white p-2 text-xs text-[var(--studio-secondary)] khmer-safe"
                      />
                    </label>
                  </div>
                )}
              </div>
            </div>
          </section>

          {/* Waveform Player + Synced Khmer Captions */}
          {activeTrack && (
            <WaveformPlayer track={activeTrack} onUseInVideo={handleUseInVideo} />
          )}
        </form>

        {/* Right: Quiet Saved Takes Library */}
        <aside className="xl:col-span-4 studio-card overflow-hidden xl:sticky xl:top-16">
          <div className="px-4 py-3 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex items-center justify-between gap-2">
            <h2 className="text-xs font-semibold text-[var(--studio-ink)] khmer-safe">
              {t("voice.savedLibrary")} ({files.length})
            </h2>
          </div>

          <div className="p-2.5 border-b border-[var(--studio-border)] bg-white">
            <div className="relative">
              <Search className="h-3.5 w-3.5 text-[var(--studio-muted)] absolute left-2.5 top-1/2 -translate-y-1/2 pointer-events-none" />
              <input
                type="text"
                value={libraryQuery}
                onChange={(e) => setLibraryQuery(e.target.value)}
                placeholder={t("voice.searchSaved")}
                className="w-full h-8 pl-8 pr-2.5 rounded-[2px] border border-[var(--studio-border)] bg-[var(--studio-surface-subtle)]/50 text-xs text-[var(--studio-ink)] placeholder:text-[var(--studio-muted)] khmer-safe"
              />
            </div>
          </div>

          {filteredLibrary.length === 0 ? (
            <div className="p-8 text-center text-xs text-[var(--studio-muted)] khmer-safe">
              {t("voice.noSaved")}
            </div>
          ) : (
            <div className="divide-y divide-[var(--studio-border)] max-h-[620px] overflow-y-auto">
              {filteredLibrary.map((item) => {
                const isActive = activeTrack?.baseName === item.baseName;
                const isRenaming = renamingBase === item.baseName;
                return (
                  <div
                    key={item.baseName}
                    className={`px-3.5 py-3 space-y-2 transition-colors ${
                      isActive
                        ? "bg-[var(--studio-indigo-soft)]/50"
                        : "hover:bg-[var(--studio-surface-subtle)]/60"
                    }`}
                  >
                    <div className="flex items-start justify-between gap-2">
                      <div className="min-w-0 flex-1">
                        {isRenaming ? (
                          <div className="flex items-center gap-1">
                            <input
                              type="text"
                              value={renameValue}
                              onChange={(e) => setRenameValue(e.target.value)}
                              onKeyDown={(e) => {
                                if (e.key === "Enter") void handleSaveRename(item.baseName);
                                if (e.key === "Escape") setRenamingBase(null);
                              }}
                              className="h-6 flex-1 min-w-0 px-1.5 rounded-[2px] border border-[var(--studio-primary)] bg-white text-xs"
                              autoFocus
                            />
                            <button
                              type="button"
                              onClick={() => void handleSaveRename(item.baseName)}
                              className="h-6 px-1.5 rounded-[2px] bg-[var(--studio-primary)] text-white"
                            >
                              <Check className="h-3 w-3" />
                            </button>
                          </div>
                        ) : (
                          <div className="text-xs font-semibold text-[var(--studio-ink)] truncate">
                            {item.baseName}
                          </div>
                        )}
                        <div className="flex flex-wrap items-center gap-1.5 mt-1 text-[10px] text-[var(--studio-muted)]">
                          {item.voice && (
                            <span className="px-1.5 py-0.2 rounded-[2px] bg-slate-100 text-slate-700 font-medium truncate max-w-[140px]">
                              {item.voice}
                            </span>
                          )}
                          {typeof item.durationSec === "number" && item.durationSec > 0 && (
                            <span className="tabular-nums">{item.durationSec.toFixed(1)}s</span>
                          )}
                        </div>
                        {item.script && (
                          <p className="text-[11px] text-[var(--studio-muted)] line-clamp-1 mt-1 khmer-safe">
                            {item.script}
                          </p>
                        )}
                      </div>

                      <button
                        type="button"
                        onClick={() => void handlePlaySaved(item)}
                        className="h-7 w-7 rounded-full bg-[var(--studio-indigo-soft)] border border-[var(--studio-indigo-border)] text-[var(--studio-indigo-ink)] hover:bg-[var(--studio-primary)] hover:text-white inline-flex items-center justify-center shrink-0 transition-colors"
                        title="Play"
                      >
                        <Play className="h-3 w-3 ml-0.5" />
                      </button>
                    </div>

                    <div className="flex items-center justify-between gap-1.5">
                      <div className="flex items-center gap-1">
                        <button
                          type="button"
                          onClick={() => void handleReuseSaved(item)}
                          className="h-6 inline-flex items-center gap-1 px-2 rounded-[2px] border border-[var(--studio-border)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[10px] font-medium text-[var(--studio-secondary)] khmer-safe"
                        >
                          <RotateCcw className="h-2.5 w-2.5" />
                          {t("voice.reuseScript")}
                        </button>
                        <button
                          type="button"
                          onClick={() => {
                            setRenamingBase(item.baseName);
                            setRenameValue(item.baseName);
                          }}
                          className="h-6 px-1.5 rounded-[2px] border border-[var(--studio-border)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-secondary)]"
                          title={t("voice.rename")}
                        >
                          <Pencil className="h-2.5 w-2.5" />
                        </button>
                        {item.mp3File && (
                          <a
                            href={audioAssetUrl(item.mp3File, true)}
                            download={item.mp3File}
                            className="h-6 inline-flex items-center gap-0.5 px-1.5 rounded-[2px] border border-[var(--studio-border)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[10px] text-[var(--studio-secondary)]"
                          >
                            <Download className="h-2.5 w-2.5" />
                            MP3
                          </a>
                        )}
                      </div>
                      <button
                        type="button"
                        onClick={() => handleDeleteSaved(item.baseName)}
                        className="p-1 rounded-[2px] text-[var(--studio-muted)] hover:bg-red-50 hover:text-red-600"
                        title="Delete"
                      >
                        <Trash2 className="h-3 w-3" />
                      </button>
                    </div>
                  </div>
                );
              })}
            </div>
          )}
        </aside>
      </div>

      {/* Slide-Over Modal: All 33 Voices Picker */}
      {voiceDrawerOpen && (
        <div
          className="fixed inset-0 z-50 bg-slate-900/35 flex items-center justify-center p-4"
          onClick={() => setVoiceDrawerOpen(false)}
        >
          <div
            className="w-full max-w-4xl max-h-[82vh] bg-white rounded-[4px] border border-[var(--studio-border-strong)] shadow-xl flex flex-col overflow-hidden"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="px-4 py-3 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex flex-wrap items-center justify-between gap-2">
              <div className="flex items-center gap-2">
                <h2 className="text-sm font-semibold text-[var(--studio-ink)] khmer-safe">
                  {t("voice.allVoicesTitle")} ({filteredVoices.length}/{voices.length})
                </h2>
              </div>
              <div className="flex flex-wrap items-center gap-2">
                <div className="relative">
                  <Search className="h-3.5 w-3.5 text-[var(--studio-muted)] absolute left-2.5 top-1/2 -translate-y-1/2 pointer-events-none" />
                  <input
                    type="text"
                    value={voiceSearch}
                    onChange={(e) => setVoiceSearch(e.target.value)}
                    placeholder={t("voice.searchVoices")}
                    className="h-7 w-44 pl-7 pr-2 rounded-[2px] border border-[var(--studio-border-strong)] bg-white text-xs text-[var(--studio-ink)] khmer-safe"
                  />
                </div>
                <div className="inline-flex items-center gap-1">
                  {(["all", "male", "female"] as const).map((g) => (
                    <button
                      key={g}
                      type="button"
                      onClick={() => setGenderFilter(g)}
                      className={`h-7 px-2.5 rounded-[2px] text-xs font-medium khmer-safe ${
                        genderFilter === g
                          ? "bg-[var(--studio-primary)] text-white"
                          : "bg-white border border-[var(--studio-border)] text-[var(--studio-secondary)]"
                      }`}
                    >
                      {g === "all"
                        ? t("voice.filterAll")
                        : g === "male"
                          ? t("voice.filterMale")
                          : t("voice.filterFemale")}
                    </button>
                  ))}
                </div>
                <button
                  type="button"
                  onClick={() => setVoiceDrawerOpen(false)}
                  className="h-7 px-2.5 rounded-[2px] border border-[var(--studio-border-strong)] bg-white text-xs font-medium text-[var(--studio-ink)] khmer-safe"
                >
                  {t("voice.close")}
                </button>
              </div>
            </div>

            <div className="p-4 overflow-y-auto grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-2.5">
              {filteredVoices.map((v) => {
                const selected = selectedVoiceId === v.id;
                const isPreviewing = previewingId === v.id;
                const isLoadingPrev = loadingPreviewId === v.id;
                return (
                  <div
                    key={v.id}
                    role="button"
                    tabIndex={0}
                    onClick={() => handleSelectVoice(v, true)}
                    onKeyDown={(e) => {
                      if (e.key === "Enter" || e.key === " ") {
                        e.preventDefault();
                        handleSelectVoice(v, true);
                      }
                    }}
                    className={`rounded-[3px] border p-3 text-left transition-colors cursor-pointer flex flex-col justify-between gap-2 ${
                      selected
                        ? "border-[var(--studio-primary)] bg-[var(--studio-indigo-soft)]/60"
                        : "border-[var(--studio-border)] bg-white hover:border-[var(--studio-border-strong)] hover:bg-[var(--studio-surface-subtle)]/50"
                    }`}
                  >
                    <div className="space-y-1.5">
                      <div className="flex items-start justify-between gap-1.5">
                        <div className="flex items-center gap-1.5 min-w-0">
                          <span
                            className="h-2.5 w-2.5 rounded-full shrink-0"
                            style={{ backgroundColor: v.badgeColor }}
                          />
                          <span className="text-xs font-semibold text-[var(--studio-ink)] truncate khmer-safe">
                            {lang === "km" ? v.nameKm : v.name}
                          </span>
                        </div>
                        <span
                          className={`px-1.5 py-0.2 rounded-[2px] text-[10px] font-semibold tabular-nums shrink-0 ${
                            v.khmerScore >= 93
                              ? "bg-emerald-50 text-emerald-700 border border-emerald-200"
                              : v.khmerScore >= 89
                                ? "bg-indigo-50 text-indigo-700 border border-indigo-200"
                                : "bg-amber-50 text-amber-800 border border-amber-200"
                          }`}
                        >
                          {t("voice.khmerClarity")} {v.khmerScore}%
                        </span>
                      </div>

                      <div className="h-1.5 w-full rounded-full bg-slate-100 overflow-hidden">
                        <div
                          className={`h-full rounded-full ${
                            v.khmerScore >= 93
                              ? "bg-emerald-500"
                              : v.khmerScore >= 89
                                ? "bg-indigo-500"
                                : "bg-amber-500"
                          }`}
                          style={{ width: `${Math.max(0, Math.min(100, v.khmerScore))}%` }}
                        />
                      </div>

                      <div className="flex flex-wrap items-center gap-1 text-[10px]">
                        <span className="px-1.5 py-0.2 rounded-[2px] bg-indigo-50 text-indigo-700 border border-indigo-200 font-medium khmer-safe">
                          {voiceBestFor(v, lang)}
                        </span>
                        <span className="px-1.5 py-0.2 rounded-[2px] bg-slate-100 text-slate-700 khmer-safe">
                          {v.gender === "male" ? t("voice.genderMale") : t("voice.genderFemale")}
                        </span>
                        <span
                          className={`px-1.5 py-0.2 rounded-[2px] font-medium khmer-safe ${
                            v.engine === "edge"
                              ? "bg-emerald-50 text-emerald-700 border border-emerald-200"
                              : v.engine === "desktop"
                                ? "bg-blue-50 text-blue-700 border border-blue-200"
                                : "bg-amber-50 text-amber-800 border border-amber-200"
                          }`}
                        >
                          {lang === "km" ? v.usageLabelKm : v.usageLabelEn}
                        </span>
                        {v.previewCached && (
                          <span className="px-1.5 py-0.2 rounded-[2px] bg-slate-100 text-slate-600 khmer-safe">
                            ✓ {t("voice.cachedBadge")}
                          </span>
                        )}
                      </div>

                      <p className="text-[11px] text-[var(--studio-muted)] line-clamp-2 khmer-safe">
                        {lang === "km" ? v.vibeKm : v.vibeEn}
                      </p>
                    </div>

                    <div className="flex items-center justify-between gap-1.5 pt-1.5 border-t border-[var(--studio-border)]/60">
                      <button
                        type="button"
                        onClick={(e) => void handleCopyVoiceForAI(e, v)}
                        className="h-6 inline-flex items-center gap-1 px-2 rounded-[2px] bg-white border border-[var(--studio-border)] text-[10px] font-medium text-[var(--studio-secondary)] hover:border-[var(--studio-primary)] hover:text-[var(--studio-primary)] khmer-safe"
                        title={`voice=${v.id} model=${v.recommendedModel}`}
                      >
                        {copiedVoiceId === v.id ? (
                          <Check className="h-3 w-3 text-emerald-600" />
                        ) : (
                          <Copy className="h-3 w-3" />
                        )}
                        {copiedVoiceId === v.id ? t("voice.copiedAI") : t("voice.copyForAI")}
                      </button>
                      <button
                        type="button"
                        onClick={(e) => void handlePreviewVoice(e, v)}
                        disabled={isLoadingPrev}
                        className={`h-6 inline-flex items-center gap-1 px-2 rounded-[2px] text-[10px] font-medium khmer-safe ${
                          isPreviewing
                            ? "bg-[var(--studio-primary)] text-white"
                            : "bg-white border border-[var(--studio-border-strong)] text-[var(--studio-secondary)] hover:border-[var(--studio-primary)] hover:text-[var(--studio-primary)]"
                        }`}
                      >
                        {isLoadingPrev ? (
                          <Loader2 className="h-3 w-3 animate-spin" />
                        ) : isPreviewing ? (
                          <Pause className="h-3 w-3" />
                        ) : (
                          <Play className="h-3 w-3" />
                        )}
                        {isLoadingPrev
                          ? t("voice.loadingPreview")
                          : isPreviewing
                            ? t("voice.stopPreview")
                            : t("voice.preview")}
                      </button>
                    </div>
                  </div>
                );
              })}
            </div>
          </div>
        </div>
      )}

      <SafeDeleteModal
        target={deleteTarget}
        onClose={() => setDeleteTarget(null)}
      />
    </div>
  );
};
