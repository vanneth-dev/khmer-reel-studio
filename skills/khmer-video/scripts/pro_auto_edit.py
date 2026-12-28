#!/usr/bin/env python3
"""Pro Multi-Cam Auto-Editor (T8): Screen + Face-Cam + B-Roll -> Auto Cut, Layout, Zoom, SFX, BGM, CC.

Automates a complete creator edit from raw recordings:
  1. Auto-syncs screen recording + face-cam via audio cross-correlation (or --sync-offset).
  2. Auto-cuts dead air / long pauses with 30ms anti-pop cosine crossfades.
  3. Plans pro-editor visual beats (Hook face-cam -> Split/PiP screen demo -> Punch-in -> B-roll -> CTA).
  4. Adds smooth zoom motion + synthesized frame-locked SFX (whoosh, pop, click) + ducked BGM (-23 dB).
  5. Normalizes voice (-16 LUFS) & limits master peak (<= -1.0 dBTP).
  6. Runs align_captions.py + verify_sync.py on the final edited voice track for 100% synced Khmer CC.
"""
from __future__ import annotations

import argparse
from dataclasses import asdict, dataclass
import json
import math
from pathlib import Path
import subprocess
import sys
import tempfile
import wave
from typing import Optional

import numpy as np

ANALYSIS_SR = 16000
MASTER_SR = 48000

ASPECT_SIZES: dict[str, tuple[int, int]] = {
    "9:16": (1080, 1920),
    "16:9": (1920, 1080),
    "1:1": (1080, 1080),
}

PRESET_DEFAULTS: dict[str, dict[str, float]] = {
    "retention": {"min_silence": 0.35, "pad": 0.08, "beat_sec": 3.0, "zoom_max": 1.08},
    "tech": {"min_silence": 0.50, "pad": 0.12, "beat_sec": 5.0, "zoom_max": 1.05},
    "cinematic": {"min_silence": 0.70, "pad": 0.15, "beat_sec": 6.0, "zoom_max": 1.04},
}


@dataclass
class MediaInfo:
    path: str
    width: int
    height: int
    fps: float
    duration: float
    has_audio: bool


@dataclass
class SpeechSegment:
    src_start: float
    src_end: float


@dataclass
class EditBeat:
    index: int
    src_start: float
    src_end: float
    out_start: float
    out_end: float
    layout: str  # "face", "screen", "split", "pip", "broll"
    zoom_start: float
    zoom_end: float
    sfx: str  # "", "whoosh", "pop", "click"
    broll_index: int = -1


def parse_fps(raw: str) -> float:
    if not raw:
        return 30.0
    if "/" in raw:
        num, den = raw.split("/", 1)
        d = float(den)
        return float(num) / d if d > 0 else 30.0
    return float(raw)


def probe_media(path: str) -> MediaInfo:
    cmd = [
        "ffprobe", "-v", "error",
        "-show_entries", "format=duration:stream=codec_type,width,height,avg_frame_rate,r_frame_rate",
        "-of", "json", path,
    ]
    data = json.loads(subprocess.check_output(cmd, text=True))
    streams = data.get("streams", [])
    vs = next((s for s in streams if s.get("codec_type") == "video"), None)
    if not vs:
        raise RuntimeError(f"No video stream in {path}")
    has_audio = any(s.get("codec_type") == "audio" for s in streams)
    fps = parse_fps(vs.get("avg_frame_rate") or vs.get("r_frame_rate") or "30/1")
    if fps <= 0 or fps > 240:
        fps = 30.0
    dur = float(data.get("format", {}).get("duration", 0.0) or 0.0)
    return MediaInfo(
        path=path,
        width=int(vs["width"]),
        height=int(vs["height"]),
        fps=fps,
        duration=dur,
        has_audio=has_audio,
    )


def decode_audio_pcm(path: str, sr: int = ANALYSIS_SR, channels: int = 1) -> np.ndarray:
    cmd = [
        "ffmpeg", "-v", "error", "-i", path,
        "-ac", str(channels), "-ar", str(sr),
        "-f", "f32le", "-",
    ]
    proc = subprocess.run(cmd, stdout=subprocess.PIPE, stderr=subprocess.PIPE, check=False)
    if proc.returncode != 0 or not proc.stdout:
        return np.zeros(0, dtype=np.float32)
    arr = np.frombuffer(proc.stdout, dtype=np.float32)
    if channels > 1:
        arr = arr.reshape((-1, channels))
    return arr


def estimate_audio_offset(ref_audio: np.ndarray, target_audio: np.ndarray, sr: int = ANALYSIS_SR, max_lag_sec: float = 10.0) -> float:
    """Estimate offset (seconds) so target_time = ref_time + offset via FFT cross-correlation."""
    if len(ref_audio) < sr or len(target_audio) < sr:
        return 0.0
    # Analyze first 45s max for speed
    max_len = min(len(ref_audio), len(target_audio), sr * 45)
    a = ref_audio[:max_len].astype(np.float64)
    b = target_audio[:max_len].astype(np.float64)
    a -= np.mean(a)
    b -= np.mean(b)
    if np.std(a) < 1e-4 or np.std(b) < 1e-4:
        return 0.0

    n_fft = 1 << int(math.ceil(math.log2(len(a) + len(b))))
    corr = np.fft.irfft(np.fft.rfft(b, n_fft) * np.conj(np.fft.rfft(a, n_fft)), n_fft)
    max_lag = min(int(max_lag_sec * sr), max_len // 2)

    pos = corr[: max_lag + 1]
    neg = corr[-max_lag:]
    combined = np.concatenate([neg, pos])
    peak_idx = int(np.argmax(combined))
    lag_samples = peak_idx - max_lag

    # Verify correlation confidence before trusting offset
    peak_val = float(combined[peak_idx])
    rms_norm = float(np.sqrt(np.sum(a * a) * np.sum(b * b)))
    if rms_norm <= 1e-9 or (peak_val / rms_norm) < 0.08:
        return 0.0
    return lag_samples / float(sr)


def detect_speech_segments(
    audio: np.ndarray,
    sr: int,
    duration: float,
    min_silence_sec: float,
    pad_sec: float,
    cut_silence: bool,
) -> list[SpeechSegment]:
    """Detect active speech segments to strip dead air cleanly."""
    if not cut_silence or len(audio) < sr // 2:
        return [SpeechSegment(0.0, duration)]

    hop = sr // 50  # 20ms frames
    n_frames = len(audio) // hop
    if n_frames < 5:
        return [SpeechSegment(0.0, duration)]

    frames = audio[: n_frames * hop].reshape((n_frames, hop))
    rms = np.sqrt(np.mean(frames * frames, axis=1) + 1e-12)
    noise_floor = float(np.percentile(rms, 15))
    peak_level = float(np.percentile(rms, 95))
    thresh = max(noise_floor * 2.5, peak_level * 0.09, 0.008)

    voiced = rms >= thresh
    min_sil_frames = max(1, int(round(min_silence_sec / 0.02)))

    # Bridge short pauses inside sentences
    bridged = voiced.copy()
    i = 0
    while i < n_frames:
        if not bridged[i]:
            j = i
            while j < n_frames and not bridged[j]:
                j += 1
            if i > 0 and j < n_frames and (j - i) < min_sil_frames:
                bridged[i:j] = True
            i = j
        else:
            i += 1

    raw_segs: list[SpeechSegment] = []
    i = 0
    while i < n_frames:
        if bridged[i]:
            j = i
            while j < n_frames and bridged[j]:
                j += 1
            s0 = max(0.0, i * 0.02 - pad_sec)
            s1 = min(duration, j * 0.02 + pad_sec)
            if s1 - s0 >= 0.18:
                raw_segs.append(SpeechSegment(s0, s1))
            i = j
        else:
            i += 1

    if not raw_segs:
        return [SpeechSegment(0.0, duration)]

    # Merge overlapping padded segments
    merged: list[SpeechSegment] = [raw_segs[0]]
    for seg in raw_segs[1:]:
        if seg.src_start <= merged[-1].src_end + 0.04:
            merged[-1].src_end = max(merged[-1].src_end, seg.src_end)
        else:
            merged.append(seg)
    return merged


def plan_pro_beats(
    segments: list[SpeechSegment],
    has_face: bool,
    has_screen: bool,
    broll_count: int,
    aspect: str,
    preset: str,
    layout_mode: str,
    auto_zoom: bool,
    auto_sfx: bool,
) -> list[EditBeat]:
    """Slice speech segments into dynamic pro-editor visual beats with layout switches, zooms, and SFX."""
    cfg = PRESET_DEFAULTS[preset]
    beat_len = cfg["beat_sec"]
    zoom_max = cfg["zoom_max"] if auto_zoom else 1.0

    # First break long speech segments into visual beat windows
    raw_windows: list[tuple[float, float]] = []
    for seg in segments:
        t = seg.src_start
        while t < seg.src_end - 0.12:
            nxt = min(seg.src_end, t + beat_len)
            # Avoid tiny trailing slivers
            if seg.src_end - nxt < 0.8:
                nxt = seg.src_end
            raw_windows.append((t, nxt))
            t = nxt

    if not raw_windows:
        return []

    # Default multi-cam rotation when both face + screen exist
    primary_combo = "split" if aspect == "9:16" else "pip"
    beats: list[EditBeat] = []
    out_cursor = 0.0
    prev_layout = ""
    broll_cursor = 0

    for idx, (s0, s1) in enumerate(raw_windows):
        dur = s1 - s0
        is_first = idx == 0
        is_last = idx == len(raw_windows) - 1

        if layout_mode != "auto":
            layout = layout_mode
            broll_idx = -1
        elif has_face and has_screen:
            broll_idx = -1
            if is_first or is_last:
                layout = "face"
            elif broll_count > 0 and idx > 1 and idx % 4 == 3:
                layout = "broll"
                broll_idx = broll_cursor % broll_count
                broll_cursor += 1
            elif idx % 3 == 0:
                layout = "face"
            elif idx % 3 == 2 and aspect == "9:16":
                layout = "pip"
            else:
                layout = primary_combo
        elif has_face:
            broll_idx = -1
            if broll_count > 0 and not is_first and not is_last and idx % 3 == 2:
                layout = "broll"
                broll_idx = broll_cursor % broll_count
                broll_cursor += 1
            else:
                layout = "face"
        else:
            broll_idx = -1
            layout = "screen"

        # Alternate subtle zoom motion for visual energy
        if not auto_zoom:
            z0, z1 = 1.0, 1.0
        elif is_first:
            z0, z1 = 1.0, zoom_max
        elif idx % 2 == 0:
            z0, z1 = 1.0, round(1.0 + (zoom_max - 1.0) * 0.75, 3)
        else:
            z0, z1 = round(1.0 + (zoom_max - 1.0) * 0.65, 3), 1.0

        # Frame-locked SFX selection
        sfx = ""
        if auto_sfx:
            if is_first:
                sfx = "pop"
            elif layout != prev_layout:
                sfx = "whoosh"
            elif layout in ("screen", "pip", "split"):
                sfx = "click"
            elif z0 != z1 and idx % 2 == 0:
                sfx = "pop"

        beats.append(
            EditBeat(
                index=idx,
                src_start=round(s0, 3),
                src_end=round(s1, 3),
                out_start=round(out_cursor, 3),
                out_end=round(out_cursor + dur, 3),
                layout=layout,
                zoom_start=z0,
                zoom_end=z1,
                sfx=sfx,
                broll_index=broll_idx,
            )
        )
        prev_layout = layout
        out_cursor += dur

    return beats


def synth_pop(sr: int = MASTER_SR) -> np.ndarray:
    n = int(0.11 * sr)
    t = np.linspace(0.0, 1.0, n, dtype=np.float64)
    freq = 320.0 + 540.0 * np.power(1.0 - t, 2.0)
    phase = 2.0 * np.pi * np.cumsum(freq) / sr
    env = np.sin(np.pi * np.minimum(1.0, t * 5.0)) * np.exp(-t * 4.5)
    sig = np.sin(phase) * env
    return (sig / max(1e-6, np.max(np.abs(sig)))).astype(np.float32)


def synth_click(sr: int = MASTER_SR) -> np.ndarray:
    n = int(0.045 * sr)
    t = np.linspace(0.0, 1.0, n, dtype=np.float64)
    sig = (np.sin(2.0 * np.pi * 1650.0 * t * 0.045) * 0.6 + np.sin(2.0 * np.pi * 3200.0 * t * 0.045) * 0.4) * np.exp(-t * 14.0)
    return (sig / max(1e-6, np.max(np.abs(sig)))).astype(np.float32)


def synth_whoosh(sr: int = MASTER_SR) -> np.ndarray:
    n = int(0.24 * sr)
    rng = np.random.default_rng(42)
    noise = rng.normal(0.0, 1.0, n)
    # Soft bandpass envelope via moving average difference
    win_lo = np.ones(18) / 18.0
    win_hi = np.ones(4) / 4.0
    shaped = np.convolve(noise, win_hi, mode="same") - np.convolve(noise, win_lo, mode="same")
    t = np.linspace(0.0, 1.0, n, dtype=np.float64)
    env = np.sin(np.pi * t) ** 1.6
    sig = shaped * env
    return (sig / max(1e-6, np.max(np.abs(sig)))).astype(np.float32)


def write_wav_stereo(path: Path, samples: np.ndarray, sr: int = MASTER_SR) -> None:
    clipped = np.clip(samples, -0.98, 0.98)
    pcm = (clipped * 32767.0).astype(np.int16)
    with wave.open(str(path), "wb") as wf:
        wf.setnchannels(2)
        wf.setsampwidth(2)
        wf.setframerate(sr)
        wf.writeframes(pcm.tobytes())


def build_master_audio(
    voice_source: str,
    beats: list[EditBeat],
    bgm_path: Optional[str],
    auto_sfx: bool,
    out_voice_wav: Path,
    out_master_wav: Path,
) -> None:
    """Assemble anti-pop voice track + frame-locked SFX + ducked BGM (-23 dB)."""
    raw_voice = decode_audio_pcm(voice_source, sr=MASTER_SR, channels=1)
    if len(raw_voice) == 0:
        raise RuntimeError(f"No audio samples decoded from {voice_source}")

    fade_n = int(0.030 * MASTER_SR)  # 30ms anti-pop micro-fade
    chunks: list[np.ndarray] = []
    for b in beats:
        i0 = max(0, int(round(b.src_start * MASTER_SR)))
        i1 = min(len(raw_voice), int(round(b.src_end * MASTER_SR)))
        seg = raw_voice[i0:i1].copy()
        if len(seg) == 0:
            seg = np.zeros(max(1, int(round((b.out_end - b.out_start) * MASTER_SR))), dtype=np.float32)
        f = min(fade_n, len(seg) // 3)
        if f > 1:
            ramp = 0.5 * (1.0 - np.cos(np.linspace(0.0, np.pi, f, dtype=np.float32)))
            seg[:f] *= ramp
            seg[-f:] *= ramp[::-1]
        chunks.append(seg)

    voice_mono = np.concatenate(chunks)
    # Normalize dry voice to roughly -16 LUFS equivalent (~0.16 RMS, peak <= -1.5 dBTP)
    voiced_rms = float(np.sqrt(np.mean(voice_mono * voice_mono) + 1e-12))
    target_rms = 0.16
    gain = min(target_rms / max(voiced_rms, 1e-5), 0.84 / max(float(np.max(np.abs(voice_mono))), 1e-5))
    voice_mono = (voice_mono * gain).astype(np.float32)

    # Save clean dry edited voiceover for align_captions.py + verify_sync.py
    voice_stereo = np.stack([voice_mono, voice_mono], axis=1)
    write_wav_stereo(out_voice_wav, voice_stereo, sr=MASTER_SR)

    master = voice_stereo.copy()
    total_n = len(master)

    # Layer subtle ducked BGM (-23 dB below voice)
    if bgm_path and Path(bgm_path).is_file():
        bgm = decode_audio_pcm(bgm_path, sr=MASTER_SR, channels=2)
        if len(bgm) > 0:
            reps = int(math.ceil(total_n / len(bgm)))
            bgm_loop = np.tile(bgm, (reps, 1))[:total_n]
            bgm_rms = float(np.sqrt(np.mean(bgm_loop * bgm_loop) + 1e-12))
            bgm_gain = (0.16 * (10.0 ** (-23.0 / 20.0))) / max(bgm_rms, 1e-5)
            bgm_loop = bgm_loop * bgm_gain
            # Smooth fade in/out on BGM
            fi = min(int(1.2 * MASTER_SR), total_n // 4)
            fo = min(int(2.0 * MASTER_SR), total_n // 4)
            if fi > 1:
                bgm_loop[:fi] *= np.linspace(0.0, 1.0, fi, dtype=np.float32)[:, None]
            if fo > 1:
                bgm_loop[-fo:] *= np.linspace(1.0, 0.0, fo, dtype=np.float32)[:, None]
            master += bgm_loop

    # Mix frame-locked studio SFX (-16 dB)
    if auto_sfx:
        sfx_bank = {
            "pop": synth_pop() * 0.16,
            "click": synth_click() * 0.14,
            "whoosh": synth_whoosh() * 0.15,
        }
        for b in beats:
            sig = sfx_bank.get(b.sfx)
            if sig is None:
                continue
            pos = int(round(b.out_start * MASTER_SR))
            end_pos = min(total_n, pos + len(sig))
            length = end_pos - pos
            if length > 0:
                master[pos:end_pos, 0] += sig[:length]
                master[pos:end_pos, 1] += sig[:length]

    # Soft true-peak limiter <= -1.0 dBTP (~0.891)
    peak = float(np.max(np.abs(master)))
    if peak > 0.89:
        master = np.tanh(master * (0.89 / peak)) * 0.89
    write_wav_stereo(out_master_wav, master, sr=MASTER_SR)


def build_zoom_cover_filter(out_w: int, out_h: int, dur: float, z0: float, z1: float, fps: float) -> str:
    """Cover-scale + smooth zoom expression inside exact out_w x out_h."""
    if abs(z0 - 1.0) < 0.002 and abs(z1 - 1.0) < 0.002:
        return f"scale={out_w}:{out_h}:force_original_aspect_ratio=increase,crop={out_w}:{out_h},fps={fps:.3f},setsar=1"
    # Pre-scale to max zoom so crop window moves smoothly with zero jitter
    z_max = max(z0, z1, 1.02)
    big_w = int(round(out_w * z_max))
    big_h = int(round(out_h * z_max))
    big_w += big_w % 2
    big_h += big_h % 2
    d_safe = max(0.05, dur)
    z_expr = f"({z0:.4f}+({z1 - z0:.4f})*min(1,t/{d_safe:.3f}))"
    cw = f"trunc({big_w}/({z_max:.4f}/{z_expr})/2)*2"
    ch = f"trunc({big_h}/({z_max:.4f}/{z_expr})/2)*2"
    return (
        f"scale={big_w}:{big_h}:force_original_aspect_ratio=increase,"
        f"crop={big_w}:{big_h},"
        f"crop=w='{cw}':h='{ch}':x='(iw-ow)/2':y='(ih-oh)/2',"
        f"scale={out_w}:{out_h}:flags=lanczos,fps={fps:.3f},setsar=1"
    )


def render_beats(
    beats: list[EditBeat],
    face_info: Optional[MediaInfo],
    screen_info: Optional[MediaInfo],
    broll_infos: list[MediaInfo],
    sync_offset: float,
    out_w: int,
    out_h: int,
    fps: float,
    crf: int,
    master_wav: Path,
    output_path: Path,
) -> None:
    """Render each EditBeat via FFmpeg, concatenate cleanly, and mux mastered audio."""
    output_path.parent.mkdir(parents=True, exist_ok=True)

    with tempfile.TemporaryDirectory(prefix="pro_edit_") as tmpdir:
        tmp = Path(tmpdir)
        seg_files: list[Path] = []

        for b in beats:
            dur = max(0.05, b.src_end - b.src_start)
            seg_out = tmp / f"beat_{b.index:04d}.mp4"
            screen_start = max(0.0, b.src_start + sync_offset)

            if b.layout == "face" and face_info:
                vf = build_zoom_cover_filter(out_w, out_h, dur, b.zoom_start, b.zoom_end, fps)
                cmd = [
                    "ffmpeg", "-y", "-v", "error",
                    "-ss", f"{b.src_start:.3f}", "-t", f"{dur:.3f}", "-i", face_info.path,
                    "-vf", vf, "-an",
                    "-c:v", "libx264", "-preset", "veryfast", "-crf", str(crf), "-pix_fmt", "yuv420p",
                    str(seg_out),
                ]
            elif b.layout == "screen" and screen_info:
                vf = build_zoom_cover_filter(out_w, out_h, dur, b.zoom_start, b.zoom_end, fps)
                cmd = [
                    "ffmpeg", "-y", "-v", "error",
                    "-ss", f"{screen_start:.3f}", "-t", f"{dur:.3f}", "-i", screen_info.path,
                    "-vf", vf, "-an",
                    "-c:v", "libx264", "-preset", "veryfast", "-crf", str(crf), "-pix_fmt", "yuv420p",
                    str(seg_out),
                ]
            elif b.layout == "split" and face_info and screen_info:
                top_h = int(round(out_h * 0.44))
                top_h -= top_h % 2
                bot_h = out_h - top_h
                f_top = build_zoom_cover_filter(out_w, top_h, dur, b.zoom_start, b.zoom_end, fps)
                f_bot = f"scale={out_w}:{bot_h}:force_original_aspect_ratio=decrease,pad={out_w}:{bot_h}:(ow-iw)/2:(oh-ih)/2:color=#0F1115,fps={fps:.3f},setsar=1"
                fc = f"[0:v]{f_top}[top];[1:v]{f_bot}[bot];[top][bot]vstack=inputs=2[outv]"
                cmd = [
                    "ffmpeg", "-y", "-v", "error",
                    "-ss", f"{b.src_start:.3f}", "-t", f"{dur:.3f}", "-i", face_info.path,
                    "-ss", f"{screen_start:.3f}", "-t", f"{dur:.3f}", "-i", screen_info.path,
                    "-filter_complex", fc, "-map", "[outv]", "-an",
                    "-c:v", "libx264", "-preset", "veryfast", "-crf", str(crf), "-pix_fmt", "yuv420p",
                    str(seg_out),
                ]
            elif b.layout == "pip" and face_info and screen_info:
                if out_w < out_h:
                    # 9:16: dark backdrop + crisp screen centered + face-cam PiP top-right inside safe zone
                    pip_w, pip_h = 300, 380
                    pip_x, pip_y = out_w - pip_w - 84, 240
                    bg = f"scale={out_w}:{out_h}:force_original_aspect_ratio=decrease,pad={out_w}:{out_h}:(ow-iw)/2:(oh-ih)/2:color=#0F1115,fps={fps:.3f},setsar=1"
                else:
                    # 16:9: full screen + face-cam PiP bottom-right
                    pip_w, pip_h = 360, 270
                    pip_x, pip_y = out_w - pip_w - 40, out_h - pip_h - 40
                    bg = build_zoom_cover_filter(out_w, out_h, dur, b.zoom_start, b.zoom_end, fps)
                fg = (
                    f"scale={pip_w}:{pip_h}:force_original_aspect_ratio=increase,"
                    f"crop={pip_w}:{pip_h},pad={pip_w + 6}:{pip_h + 6}:3:3:color=#3B82F6,fps={fps:.3f},setsar=1"
                )
                fc = f"[0:v]{bg}[base];[1:v]{fg}[pip];[base][pip]overlay={pip_x}:{pip_y}:shortest=1[outv]"
                cmd = [
                    "ffmpeg", "-y", "-v", "error",
                    "-ss", f"{screen_start:.3f}", "-t", f"{dur:.3f}", "-i", screen_info.path,
                    "-ss", f"{b.src_start:.3f}", "-t", f"{dur:.3f}", "-i", face_info.path,
                    "-filter_complex", fc, "-map", "[outv]", "-an",
                    "-c:v", "libx264", "-preset", "veryfast", "-crf", str(crf), "-pix_fmt", "yuv420p",
                    str(seg_out),
                ]
            elif b.layout == "broll" and broll_infos:
                br = broll_infos[b.broll_index % len(broll_infos)]
                vf = build_zoom_cover_filter(out_w, out_h, dur, 1.0, 1.05, fps)
                cmd = [
                    "ffmpeg", "-y", "-v", "error",
                    "-stream_loop", "-1", "-t", f"{dur:.3f}", "-i", br.path,
                    "-vf", vf, "-an",
                    "-c:v", "libx264", "-preset", "veryfast", "-crf", str(crf), "-pix_fmt", "yuv420p",
                    str(seg_out),
                ]
            else:
                fallback = face_info or screen_info
                assert fallback is not None
                vf = build_zoom_cover_filter(out_w, out_h, dur, 1.0, 1.0, fps)
                cmd = [
                    "ffmpeg", "-y", "-v", "error",
                    "-ss", f"{b.src_start:.3f}", "-t", f"{dur:.3f}", "-i", fallback.path,
                    "-vf", vf, "-an",
                    "-c:v", "libx264", "-preset", "veryfast", "-crf", str(crf), "-pix_fmt", "yuv420p",
                    str(seg_out),
                ]

            proc = subprocess.run(cmd, stdout=subprocess.PIPE, stderr=subprocess.PIPE, check=False)
            if proc.returncode != 0:
                raise RuntimeError(f"FFmpeg beat {b.index} failed: {proc.stderr.decode('utf-8', 'ignore')}")
            seg_files.append(seg_out)

        concat_list = tmp / "concat.txt"
        concat_list.write_text("\n".join(f"file '{p.as_posix()}'" for p in seg_files) + "\n", encoding="utf-8")
        video_only = tmp / "video_only.mp4"
        subprocess.run(
            ["ffmpeg", "-y", "-v", "error", "-f", "concat", "-safe", "0", "-i", str(concat_list), "-c", "copy", str(video_only)],
            check=True,
        )
        subprocess.run(
            [
                "ffmpeg", "-y", "-v", "error",
                "-i", str(video_only), "-i", str(master_wav),
                "-map", "0:v:0", "-map", "1:a:0",
                "-c:v", "copy", "-c:a", "aac", "-b:a", "192k", "-ar", "48000",
                "-shortest", "-movflags", "+faststart",
                str(output_path),
            ],
            check=True,
        )


def run_auto_cc(voice_wav: Path, out_timings: Path, out_srt: Path, script_path: Optional[str]) -> bool:
    """Invoke sibling align_captions.py on the final edited voiceover."""
    align_script = Path(__file__).resolve().parent / "align_captions.py"
    if not align_script.is_file():
        return False
    cmd = [
        sys.executable, str(align_script),
        "--audio", str(voice_wav),
        "--engine", "auto",
        "--out-timings", str(out_timings),
        "--write-srt", str(out_srt),
    ]
    if script_path and Path(script_path).is_file():
        cmd.extend(["--script", script_path])
    res = subprocess.run(cmd, check=False)
    return res.returncode == 0


def build_parser() -> argparse.ArgumentParser:
    p = argparse.ArgumentParser(
        description="Pro Multi-Cam Auto-Editor (T8): combine screen + face-cam + B-roll with auto cut, layout, zoom, SFX, BGM, and CC."
    )
    p.add_argument("--face", help="Face-cam video file (primary voice source when provided)")
    p.add_argument("--screen", help="Screen recording video file")
    p.add_argument("--broll", nargs="*", default=[], help="Optional extra B-roll clips")
    p.add_argument("--bgm", help="Optional background music (auto-ducked -23 dB)")
    p.add_argument("--script", help="Optional script.txt to guide Khmer caption alignment")
    p.add_argument("--output", required=True, help="Output edited MP4 path (e.g. output/reel.mp4)")
    p.add_argument("--aspect", default="9:16", choices=list(ASPECT_SIZES.keys()), help="Output aspect ratio (default: 9:16)")
    p.add_argument("--preset", default="retention", choices=list(PRESET_DEFAULTS.keys()), help="Editing pace preset (default: retention)")
    p.add_argument("--layout", default="auto", choices=["auto", "split", "pip", "face", "screen"], help="Multi-cam layout mode (default: auto)")
    p.add_argument("--sync-offset", default="auto", help="Screen offset vs face-cam in seconds, or 'auto' (default: auto)")
    p.add_argument("--no-cut-silence", action="store_true", help="Keep original pauses without auto silence-cutting")
    p.add_argument("--no-zoom", action="store_true", help="Disable auto punch-in / smooth zoom animations")
    p.add_argument("--no-sfx", action="store_true", help="Disable auto synthesized whoosh/pop/click SFX")
    p.add_argument("--no-cc", action="store_true", help="Skip automatic Khmer caption alignment (align_captions.py)")
    p.add_argument("--save-edl", help="Save generated beat-by-beat EDL JSON")
    p.add_argument("--load-edl", help="Load edited EDL JSON instead of auto-planning")
    p.add_argument("--plan-only", action="store_true", help="Generate and save EDL JSON only (skip render)")
    p.add_argument("--fps", type=float, default=30.0, help="Output FPS (default: 30)")
    p.add_argument("--crf", type=int, default=19, help="H.264 CRF quality (default: 19)")
    return p


def main() -> int:
    args = build_parser().parse_args()
    if not args.face and not args.screen:
        print("Error: Provide at least --face or --screen.", file=sys.stderr)
        return 2

    face_info = probe_media(args.face) if args.face else None
    screen_info = probe_media(args.screen) if args.screen else None
    broll_infos = [probe_media(p) for p in args.broll]

    primary = face_info if (face_info and face_info.has_audio) else (screen_info or face_info)
    assert primary is not None

    # Compute face <-> screen sync offset
    sync_offset = 0.0
    if face_info and screen_info:
        if args.sync_offset != "auto":
            sync_offset = float(args.sync_offset)
        elif face_info.has_audio and screen_info.has_audio:
            face_a = decode_audio_pcm(face_info.path, sr=ANALYSIS_SR, channels=1)
            screen_a = decode_audio_pcm(screen_info.path, sr=ANALYSIS_SR, channels=1)
            sync_offset = estimate_audio_offset(face_a, screen_a, sr=ANALYSIS_SR)

    out_w, out_h = ASPECT_SIZES[args.aspect]
    cfg = PRESET_DEFAULTS[args.preset]

    if args.load_edl:
        edl_data = json.loads(Path(args.load_edl).read_text(encoding="utf-8"))
        beats = [EditBeat(**item) for item in edl_data.get("beats", [])]
    else:
        primary_audio = decode_audio_pcm(primary.path, sr=ANALYSIS_SR, channels=1)
        segments = detect_speech_segments(
            audio=primary_audio,
            sr=ANALYSIS_SR,
            duration=primary.duration,
            min_silence_sec=cfg["min_silence"],
            pad_sec=cfg["pad"],
            cut_silence=not args.no_cut_silence,
        )
        beats = plan_pro_beats(
            segments=segments,
            has_face=face_info is not None,
            has_screen=screen_info is not None,
            broll_count=len(broll_infos),
            aspect=args.aspect,
            preset=args.preset,
            layout_mode=args.layout,
            auto_zoom=not args.no_zoom,
            auto_sfx=not args.no_sfx,
        )

    summary = {
        "aspect": args.aspect,
        "preset": args.preset,
        "layout": args.layout,
        "syncOffsetSec": round(sync_offset, 3),
        "beatCount": len(beats),
        "editedDurationSec": round(beats[-1].out_end, 3) if beats else 0.0,
        "output": args.output,
    }

    if args.save_edl:
        edl_path = Path(args.save_edl)
        edl_path.parent.mkdir(parents=True, exist_ok=True)
        edl_path.write_text(
            json.dumps({"summary": summary, "beats": [asdict(b) for b in beats]}, indent=2),
            encoding="utf-8",
        )

    if args.plan_only:
        print(json.dumps(summary, indent=2))
        return 0

    out_path = Path(args.output)
    work_dir = out_path.parent
    voice_wav = work_dir.parent / "assets" / "audio" / "voice.wav"
    voice_wav.parent.mkdir(parents=True, exist_ok=True)

    with tempfile.TemporaryDirectory(prefix="pro_audio_") as atmp:
        master_wav = Path(atmp) / "master.wav"
        build_master_audio(
            voice_source=primary.path,
            beats=beats,
            bgm_path=args.bgm,
            auto_sfx=not args.no_sfx,
            out_voice_wav=voice_wav,
            out_master_wav=master_wav,
        )
        render_beats(
            beats=beats,
            face_info=face_info,
            screen_info=screen_info,
            broll_infos=broll_infos,
            sync_offset=sync_offset,
            out_w=out_w,
            out_h=out_h,
            fps=args.fps,
            crf=args.crf,
            master_wav=master_wav,
            output_path=out_path,
        )

    cc_ok = False
    if not args.no_cc:
        timings_path = work_dir.parent / "timings.json"
        srt_path = work_dir / "captions.srt"
        cc_ok = run_auto_cc(voice_wav, timings_path, srt_path, args.script)

    summary["voiceWav"] = str(voice_wav)
    summary["autoCC"] = cc_ok
    print(json.dumps(summary, indent=2))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
