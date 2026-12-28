import React, { useEffect, useMemo, useRef, useState } from "react";
import { Loader2, Play, RefreshCw, Search, Square, Volume2 } from "lucide-react";
import { useI18n } from "../../shared/i18n/I18nContext";
import { voicePreviewUrl, type VoiceCatalogItem } from "./api";

interface VoicePickerModalProps {
  open: boolean;
  voices: VoiceCatalogItem[];
  selectedVoiceId: string;
  voiceStyle?: string;
  onSelect: (voice: VoiceCatalogItem) => void;
  onClose: () => void;
}

export const VoicePickerModal: React.FC<VoicePickerModalProps> = ({
  open,
  voices,
  selectedVoiceId,
  voiceStyle = "",
  onSelect,
  onClose,
}) => {
  const { lang, t } = useI18n();
  const [voiceSearch, setVoiceSearch] = useState("");
  const [genderFilter, setGenderFilter] = useState<"all" | "male" | "female">("all");
  const [previewingId, setPreviewingId] = useState<string | null>(null);
  const [loadingPreviewId, setLoadingPreviewId] = useState<string | null>(null);
  const [previewError, setPreviewError] = useState<string | null>(null);

  const audioRef = useRef<HTMLAudioElement | null>(null);
  const blobCacheRef = useRef<Record<string, string>>({});

  const stopPreview = () => {
    if (audioRef.current) {
      audioRef.current.pause();
      audioRef.current.currentTime = 0;
      audioRef.current = null;
    }
    setPreviewingId(null);
  };

  useEffect(() => {
    if (!open) {
      stopPreview();
      setPreviewError(null);
    }
  }, [open]);

  useEffect(() => {
    return () => {
      stopPreview();
      Object.values(blobCacheRef.current).forEach((u) => URL.revokeObjectURL(u));
      blobCacheRef.current = {};
    };
  }, []);

  const filteredVoices = useMemo(() => {
    const q = voiceSearch.trim().toLowerCase();
    return voices.filter((v) => {
      if (genderFilter !== "all" && v.gender !== genderFilter) return false;
      if (!q) return true;
      return (
        v.name.toLowerCase().includes(q) ||
        v.nameKm.toLowerCase().includes(q) ||
        v.vibeEn.toLowerCase().includes(q) ||
        v.vibeKm.toLowerCase().includes(q) ||
        v.engine.toLowerCase().includes(q) ||
        v.id.toLowerCase().includes(q)
      );
    });
  }, [voices, voiceSearch, genderFilter]);

  const handleTogglePreview = async (
    e: React.MouseEvent,
    v: VoiceCatalogItem,
    forceRefresh = false,
  ) => {
    e.stopPropagation();
    setPreviewError(null);
    if (!forceRefresh && previewingId === v.id) {
      stopPreview();
      return;
    }
    stopPreview();
    setLoadingPreviewId(v.id);
    try {
      const cacheKey = `${v.id}::${voiceStyle.trim()}`;
      let srcUrl = forceRefresh ? "" : blobCacheRef.current[cacheKey];
      if (forceRefresh && blobCacheRef.current[cacheKey]) {
        URL.revokeObjectURL(blobCacheRef.current[cacheKey]);
        delete blobCacheRef.current[cacheKey];
      }
      if (!srcUrl) {
        const res = await fetch(
          voicePreviewUrl(v.id, { style: voiceStyle, refresh: forceRefresh }),
        );
        if (!res.ok) {
          let detail = `HTTP ${res.status}`;
          try {
            const data = (await res.json()) as { error?: string };
            if (data?.error) detail = data.error;
          } catch {
            // ignore
          }
          throw new Error(detail);
        }
        const blob = await res.blob();
        srcUrl = URL.createObjectURL(blob);
        blobCacheRef.current[cacheKey] = srcUrl;
      }
      const audio = new Audio(srcUrl);
      audioRef.current = audio;
      setPreviewingId(v.id);
      audio.onended = () => {
        setPreviewingId((cur) => (cur === v.id ? null : cur));
      };
      audio.onerror = () => {
        setPreviewingId((cur) => (cur === v.id ? null : cur));
      };
      await audio.play();
    } catch (err) {
      setPreviewError(err instanceof Error ? err.message : "Could not play voice preview.");
      setPreviewingId(null);
    } finally {
      setLoadingPreviewId(null);
    }
  };

  if (!open) return null;

  return (
    <div
      className="fixed inset-0 z-50 bg-slate-900/50 backdrop-blur-[1px] flex items-center justify-center p-4"
      onClick={onClose}
    >
      <div
        className="w-full max-w-4xl max-h-[82vh] bg-white rounded-[4px] border border-[var(--studio-border-strong)] shadow-xl flex flex-col overflow-hidden"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="px-4 py-3 border-b border-[var(--studio-border)] bg-[var(--studio-surface-subtle)] flex flex-wrap items-center justify-between gap-2">
          <div className="flex items-center gap-2">
            <Volume2 className="h-4 w-4 text-[var(--studio-primary)]" />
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
              onClick={onClose}
              className="h-7 px-2.5 rounded-[2px] border border-[var(--studio-border-strong)] bg-white text-xs font-medium text-[var(--studio-ink)] khmer-safe"
            >
              {t("voice.close")}
            </button>
          </div>
        </div>

        {previewError && (
          <div className="px-4 py-2 bg-[var(--studio-danger-bg)] border-b border-[var(--studio-danger-border)] text-xs text-[var(--studio-danger-ink)]">
            {previewError}
          </div>
        )}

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
                onClick={() => {
                  stopPreview();
                  onSelect(v);
                  onClose();
                }}
                onKeyDown={(e) => {
                  if (e.key === "Enter" || e.key === " ") {
                    e.preventDefault();
                    stopPreview();
                    onSelect(v);
                    onClose();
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
                        {lang === "km" && v.nameKm ? v.nameKm : v.name}
                      </span>
                    </div>
                    <span
                      className={`px-1.5 py-0.5 rounded-[2px] text-[10px] font-semibold tabular-nums shrink-0 ${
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
                    <span className="px-1.5 py-0.5 rounded-[2px] bg-slate-100 text-slate-700 khmer-safe">
                      {v.gender === "male" ? t("voice.genderMale") : t("voice.genderFemale")}
                    </span>
                    <span className="px-1.5 py-0.5 rounded-[2px] bg-indigo-50 text-indigo-700 border border-indigo-200 font-medium khmer-safe">
                      {lang === "km" && v.usageLabelKm ? v.usageLabelKm : v.usageLabelEn}
                    </span>
                  </div>

                  <p className="text-[11px] text-[var(--studio-muted)] line-clamp-2 khmer-safe">
                    {lang === "km" && v.vibeKm ? v.vibeKm : v.vibeEn}
                  </p>
                </div>

                <div className="pt-1 flex items-center justify-between gap-2 border-t border-[var(--studio-border)]/60">
                  <div className="inline-flex items-center gap-1">
                    <button
                      type="button"
                      disabled={isLoadingPrev}
                      onClick={(e) => void handleTogglePreview(e, v, false)}
                      className={`h-7 inline-flex items-center gap-1 px-2.5 rounded-[2px] border text-[11px] font-medium khmer-safe ${
                        isPreviewing
                          ? "border-[var(--studio-primary)] bg-[var(--studio-primary)] text-white"
                          : "border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-ink)]"
                      }`}
                    >
                      {isLoadingPrev ? (
                        <Loader2 className="h-3 w-3 animate-spin" />
                      ) : isPreviewing ? (
                        <Square className="h-2.5 w-2.5 fill-current" />
                      ) : (
                        <Play className="h-3 w-3 fill-current" />
                      )}
                      <span>{isPreviewing ? t("voice.stopPreview") : t("voice.preview")}</span>
                    </button>
                    <button
                      type="button"
                      disabled={isLoadingPrev}
                      onClick={(e) => void handleTogglePreview(e, v, true)}
                      title={t("voice.rebuildPreview")}
                      className="h-7 inline-flex items-center justify-center px-2 rounded-[2px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-surface-subtle)] text-[var(--studio-secondary)] hover:text-[var(--studio-ink)] disabled:opacity-50"
                    >
                      <RefreshCw className={`h-3 w-3 ${isLoadingPrev ? "animate-spin" : ""}`} />
                    </button>
                  </div>

                  {selected && (
                    <span className="text-[10px] font-semibold text-[var(--studio-primary)]">
                      ✓ Selected
                    </span>
                  )}
                </div>
              </div>
            );
          })}
        </div>
      </div>
    </div>
  );
};
