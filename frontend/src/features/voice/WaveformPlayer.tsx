import React, { useEffect, useMemo, useRef, useState } from "react";
import {
  Clapperboard,
  Download,
  Pause,
  Play,
  Volume2,
} from "lucide-react";
import { useI18n } from "../../shared/i18n/I18nContext";
import { audioAssetUrl, type VoiceSidecarCue } from "./api";

export interface ActiveAudioTrack {
  baseName: string;
  audioFile: string;
  mp3File?: string;
  wavFile?: string;
  srtFile?: string;
  vttFile?: string;
  txtFile?: string;
  jsonFile?: string;
  voice?: string;
  model?: string;
  durationSec?: number;
  cues: VoiceSidecarCue[];
  script?: string;
}

interface WaveformPlayerProps {
  track: ActiveAudioTrack;
  onUseInVideo: (track: ActiveAudioTrack) => void;
}

const BAR_COUNT = 64;

function formatClock(sec: number): string {
  if (!Number.isFinite(sec) || sec < 0) return "0:00";
  const m = Math.floor(sec / 60);
  const s = Math.floor(sec % 60);
  return `${m}:${s < 10 ? "0" : ""}${s}`;
}

function fallbackBars(seed: string): number[] {
  let h = 2166136261;
  for (let i = 0; i < seed.length; i++) {
    h ^= seed.charCodeAt(i);
    h = Math.imul(h, 16777619);
  }
  const bars: number[] = [];
  for (let i = 0; i < BAR_COUNT; i++) {
    h ^= i * 2654435761;
    h = Math.imul(h, 16777619);
    const norm = ((h >>> 0) % 100) / 100;
    bars.push(0.22 + norm * 0.72);
  }
  return bars;
}

export const WaveformPlayer: React.FC<WaveformPlayerProps> = ({
  track,
  onUseInVideo,
}) => {
  const { t } = useI18n();
  const audioRef = useRef<HTMLAudioElement | null>(null);
  const [playing, setPlaying] = useState(false);
  const [currentTime, setCurrentTime] = useState(0);
  const [duration, setDuration] = useState(track.durationSec || 0);
  const [rate, setRate] = useState(1.0);
  const [peaks, setPeaks] = useState<number[]>(() => fallbackBars(track.baseName));

  const src = useMemo(() => audioAssetUrl(track.audioFile), [track.audioFile]);

  // Decode real waveform peaks from audio bytes (with clean fallback)
  useEffect(() => {
    let canceled = false;
    setPeaks(fallbackBars(track.baseName));
    setCurrentTime(0);
    setPlaying(false);
    setDuration(track.durationSec || 0);

    const decodePeaks = async () => {
      try {
        const res = await fetch(src);
        if (!res.ok) return;
        const buf = await res.arrayBuffer();
        const AudioCtx = window.AudioContext || (window as unknown as { webkitAudioContext: typeof AudioContext }).webkitAudioContext;
        if (!AudioCtx) return;
        const ctx = new AudioCtx();
        try {
          const decoded = await ctx.decodeAudioData(buf.slice(0));
          const ch = decoded.getChannelData(0);
          const blockSize = Math.max(1, Math.floor(ch.length / BAR_COUNT));
          const computed: number[] = [];
          let maxVal = 0.01;
          for (let i = 0; i < BAR_COUNT; i++) {
            const start = i * blockSize;
            let sum = 0;
            for (let j = 0; j < blockSize && start + j < ch.length; j += 4) {
              sum += Math.abs(ch[start + j]);
            }
            const avg = sum / Math.max(1, blockSize / 4);
            if (avg > maxVal) maxVal = avg;
            computed.push(avg);
          }
          if (!canceled) {
            setPeaks(computed.map((v) => Math.max(0.14, Math.min(1, v / maxVal))));
            if (decoded.duration > 0) setDuration(decoded.duration);
          }
        } finally {
          await ctx.close().catch(() => {});
        }
      } catch {
        // keep deterministic fallback bars
      }
    };
    void decodePeaks();
    return () => {
      canceled = true;
    };
  }, [src, track.baseName, track.durationSec]);

  useEffect(() => {
    if (audioRef.current) {
      audioRef.current.playbackRate = rate;
    }
  }, [rate]);

  const togglePlay = async () => {
    const el = audioRef.current;
    if (!el) return;
    if (playing) {
      el.pause();
    } else {
      try {
        await el.play();
      } catch {
        // autoplay blocked
      }
    }
  };

  const seekTo = (ratio: number) => {
    const el = audioRef.current;
    if (!el || !duration) return;
    const clamped = Math.max(0, Math.min(1, ratio));
    el.currentTime = clamped * duration;
    setCurrentTime(el.currentTime);
  };

  const progress = duration > 0 ? Math.min(1, currentTime / duration) : 0;

  const activeCue = useMemo(() => {
    if (!track.cues.length) return null;
    return (
      track.cues.find(
        (c) => currentTime >= c.startSec && currentTime <= c.endSec + 0.15
      ) ?? track.cues[0]
    );
  }, [track.cues, currentTime]);

  const exportItems = [
    track.mp3File ? { label: "MP3", file: track.mp3File } : null,
    track.wavFile ? { label: "WAV", file: track.wavFile } : null,
    track.srtFile ? { label: "SRT", file: track.srtFile } : null,
    track.vttFile ? { label: "VTT", file: track.vttFile } : null,
    track.txtFile ? { label: "TXT", file: track.txtFile } : null,
    track.jsonFile ? { label: "JSON", file: track.jsonFile } : null,
  ].filter(Boolean) as Array<{ label: string; file: string }>;

  return (
    <div className="studio-card p-4 space-y-3 bg-white">
      <audio
        ref={audioRef}
        src={src}
        onPlay={() => setPlaying(true)}
        onPause={() => setPlaying(false)}
        onEnded={() => setPlaying(false)}
        onTimeUpdate={(e) => setCurrentTime(e.currentTarget.currentTime)}
        onLoadedMetadata={(e) => {
          if (e.currentTarget.duration > 0) setDuration(e.currentTarget.duration);
        }}
      />

      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex items-center gap-2 min-w-0">
          <Volume2 className="h-4 w-4 text-[var(--studio-primary)] shrink-0" />
          <span className="text-xs font-semibold text-[var(--studio-ink)] truncate khmer-safe">
            {track.baseName}
          </span>
          {track.voice && (
            <span className="px-1.5 py-0.5 rounded-[2px] bg-[var(--studio-indigo-soft)] border border-[var(--studio-indigo-border)] text-[10px] font-medium text-[var(--studio-indigo-ink)] truncate max-w-[180px]">
              {track.voice}
            </span>
          )}
        </div>

        <button
          type="button"
          onClick={() => onUseInVideo(track)}
          className="h-7 inline-flex items-center gap-1.5 px-2.5 rounded-[3px] bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white text-[11px] font-medium transition-colors khmer-safe"
        >
          <Clapperboard className="h-3.5 w-3.5" />
          {t("voice.useInVideo")}
        </button>
      </div>

      {/* Play button + Interactive Waveform Scrub Bar */}
      <div className="flex items-center gap-3">
        <button
          type="button"
          onClick={() => void togglePlay()}
          className="h-9 w-9 rounded-full bg-[var(--studio-primary)] hover:bg-[var(--studio-primary-hover)] text-white inline-flex items-center justify-center shrink-0 transition-colors"
          aria-label={playing ? "Pause" : "Play"}
        >
          {playing ? <Pause className="h-4 w-4" /> : <Play className="h-4 w-4 ml-0.5" />}
        </button>

        <div className="flex-1 space-y-1">
          <div
            role="slider"
            tabIndex={0}
            aria-label="Audio timeline"
            aria-valuemin={0}
            aria-valuemax={Math.round(duration)}
            aria-valuenow={Math.round(currentTime)}
            onClick={(e) => {
              const rect = e.currentTarget.getBoundingClientRect();
              seekTo((e.clientX - rect.left) / Math.max(1, rect.width));
            }}
            className="h-11 flex items-end gap-[2px] cursor-pointer px-1 py-1 rounded-[3px] bg-[var(--studio-surface-subtle)] border border-[var(--studio-border)]"
          >
            {peaks.map((amp, i) => {
              const barRatio = (i + 0.5) / peaks.length;
              const active = barRatio <= progress;
              return (
                <div
                  key={i}
                  className={`flex-1 rounded-[1px] transition-colors ${
                    active ? "bg-[var(--studio-primary)]" : "bg-slate-300 hover:bg-slate-400"
                  }`}
                  style={{ height: `${Math.round(amp * 100)}%` }}
                />
              );
            })}
          </div>
          <div className="flex items-center justify-between text-[11px] font-mono text-[var(--studio-muted)] tabular-nums">
            <span>
              {formatClock(currentTime)} / {formatClock(duration)}
            </span>
            <div className="inline-flex items-center gap-1">
              {[0.85, 1.0, 1.15].map((r) => (
                <button
                  key={r}
                  type="button"
                  onClick={() => setRate(r)}
                  className={`px-1.5 py-0.5 rounded-[2px] text-[10px] font-medium transition-colors ${
                    rate === r
                      ? "bg-[var(--studio-indigo-soft)] text-[var(--studio-indigo-ink)] border border-[var(--studio-indigo-border)]"
                      : "text-[var(--studio-muted)] hover:text-[var(--studio-ink)]"
                  }`}
                >
                  {r}×
                </button>
              ))}
            </div>
          </div>
        </div>
      </div>

      {/* Live Synced Khmer Subtitle Preview */}
      {activeCue && (
        <div className="rounded-[3px] bg-[#0F1115] px-3.5 py-2.5 text-center space-y-1">
          {activeCue.speaker && (
            <span className="inline-block px-1.5 py-0.5 rounded-[2px] bg-[#3B82F6]/20 text-[#93C5FD] text-[10px] font-semibold">
              {activeCue.speaker}
            </span>
          )}
          <p className="text-sm font-medium text-[#F5F7FA] khmer-safe leading-relaxed">
            {activeCue.text}
          </p>
        </div>
      )}

      {/* 1-Click Multi-Format Exports */}
      {exportItems.length > 0 && (
        <div className="flex flex-wrap items-center gap-1.5 pt-1 border-t border-[var(--studio-border)]">
          <span className="text-[11px] font-medium text-[var(--studio-muted)] mr-1 khmer-safe">
            {t("voice.exportsLabel")}:
          </span>
          {exportItems.map((item) => (
            <a
              key={item.label}
              href={audioAssetUrl(item.file, true)}
              download={item.file}
              className="h-7 inline-flex items-center gap-1 px-2.5 rounded-[2px] border border-[var(--studio-border-strong)] bg-white hover:bg-[var(--studio-indigo-soft)] hover:border-[var(--studio-indigo-border)] hover:text-[var(--studio-indigo-ink)] text-[11px] font-medium text-[var(--studio-secondary)] transition-colors"
            >
              <Download className="h-3 w-3" />
              {item.label}
            </a>
          ))}
        </div>
      )}
    </div>
  );
};
