#!/usr/bin/env python3
import argparse
import json
import math
import subprocess
import sys
from pathlib import Path
from typing import List, Optional, Tuple

import numpy as np
from PIL import Image, ImageDraw


def probe_video(video_path: str) -> Tuple[int, int, float]:
    out = subprocess.check_output(
        [
            "ffprobe", "-v", "error",
            "-show_entries", "format=duration:stream=codec_type,width,height",
            "-of", "json", video_path,
        ],
        text=True,
    )
    info = json.loads(out)
    dur = float(info.get("format", {}).get("duration", 0.0) or 0.0)
    vs = next((s for s in info.get("streams", []) if s.get("codec_type") == "video"), {})
    return int(vs.get("width", 1920)), int(vs.get("height", 1080)), dur


def extract_frame(video_path: str, ts: float, tw: int, th: int) -> Image.Image:
    res = subprocess.run(
        [
            "ffmpeg", "-v", "error", "-ss", f"{max(0.0, ts):.3f}", "-i", video_path,
            "-frames:v", "1", "-vf", f"scale={tw}:{th}:force_original_aspect_ratio=decrease,pad={tw}:{th}:(ow-iw)/2:(oh-ih)/2:color=#0F1115",
            "-f", "rawvideo", "-pix_fmt", "rgb24", "-",
        ],
        stdout=subprocess.PIPE,
        stderr=subprocess.DEVNULL,
        check=False,
    )
    expected = tw * th * 3
    if res.returncode != 0 or len(res.stdout) < expected:
        return Image.new("RGB", (tw, th), (15, 17, 21))
    return Image.frombytes("RGB", (tw, th), res.stdout[:expected])


def extract_audio_window(video_path: str, start: float, dur: float, sr: int = 16000) -> np.ndarray:
    res = subprocess.run(
        [
            "ffmpeg", "-v", "error", "-ss", f"{max(0.0, start):.3f}", "-t", f"{max(0.05, dur):.3f}",
            "-i", video_path, "-ac", "1", "-ar", str(sr), "-f", "s16le", "-",
        ],
        stdout=subprocess.PIPE,
        stderr=subprocess.DEVNULL,
        check=False,
    )
    if res.returncode != 0 or not res.stdout:
        return np.zeros(int(sr * dur), dtype=np.float32)
    return np.frombuffer(res.stdout, dtype=np.int16).astype(np.float32) / 32768.0


def parse_cuts(cuts_arg: Optional[str], timings_arg: Optional[str], dur: float) -> List[float]:
    cuts: List[float] = []
    if cuts_arg:
        for tok in cuts_arg.split(","):
            tok = tok.strip()
            if tok:
                cuts.append(float(tok))
    elif timings_arg:
        data = json.loads(Path(timings_arg).read_text(encoding="utf-8"))
        for sc in data.get("scenes", [])[1:]:
            if "startSec" in sc:
                cuts.append(float(sc["startSec"]))
    return [c for c in sorted(set(cuts)) if 0.05 < c < max(0.1, dur - 0.05)]


def render_sheet(video_path: str, cuts: List[float], window: float, out_path: Path, max_cuts: int) -> None:
    vw, vh, dur = probe_video(video_path)
    is_portrait = vh > vw
    fw, fh = (135, 240) if is_portrait else (240, 135)
    offsets = [-window, -window * 0.3, 0.0, window * 0.3, window]
    n_frames = len(offsets)
    pad = 10
    header_h = 26
    wave_h = 56
    row_w = n_frames * fw + (n_frames + 1) * pad
    row_h = header_h + fh + wave_h + pad * 2
    selected = cuts[:max_cuts]
    canvas = Image.new("RGB", (row_w, row_h * len(selected)), (15, 17, 21))
    draw = ImageDraw.Draw(canvas)

    for idx, cut in enumerate(selected):
        y0 = idx * row_h
        samples = extract_audio_window(video_path, max(0.0, cut - window), window * 2.0)
        peak = float(np.max(np.abs(samples))) if len(samples) else 0.0
        peak_db = 20.0 * math.log10(max(peak, 1e-6))
        label = f"CUT #{idx + 1} @ {cut:.2f}s  (window +/-{window:.2f}s | peak {peak_db:.1f} dBFS)"
        draw.rectangle([0, y0, row_w, y0 + header_h], fill=(24, 28, 38))
        draw.text((pad, y0 + 6), label, fill=(245, 247, 250))

        fy = y0 + header_h + 4
        for j, off in enumerate(offsets):
            fx = pad + j * (fw + pad)
            ts = min(max(0.0, cut + off), max(0.0, dur - 0.02))
            img = extract_frame(video_path, ts, fw, fh)
            canvas.paste(img, (fx, fy))
            border = (239, 68, 68) if j == 2 else (55, 65, 81)
            draw.rectangle([fx, fy, fx + fw - 1, fy + fh - 1], outline=border, width=2 if j == 2 else 1)
            tag = f"{off:+.2f}s" if off != 0 else "CUT 0.00s"
            draw.rectangle([fx + 2, fy + 2, fx + 74, fy + 18], fill=(15, 17, 21))
            draw.text((fx + 6, fy + 4), tag, fill=(250, 204, 21) if j == 2 else (203, 213, 225))

        wy0 = fy + fh + 6
        wy1 = wy0 + wave_h - 4
        mid_y = (wy0 + wy1) // 2
        wx0, wx1 = pad, row_w - pad
        draw.rectangle([wx0, wy0, wx1, wy1], fill=(20, 24, 33), outline=(55, 65, 81), width=1)
        draw.line([(wx0, mid_y), (wx1, mid_y)], fill=(51, 65, 85), width=1)

        width_px = max(1, wx1 - wx0)
        if len(samples) > 0:
            bins = np.array_split(samples, width_px)
            half_h = (wy1 - wy0) / 2.0 - 3.0
            for px, seg in enumerate(bins):
                if len(seg) == 0:
                    continue
                amp = float(np.max(np.abs(seg)))
                h_px = int(min(1.0, amp) * half_h)
                if h_px > 0:
                    draw.line([(wx0 + px, mid_y - h_px), (wx0 + px, mid_y + h_px)], fill=(59, 130, 246), width=1)

        cut_x = (wx0 + wx1) // 2
        draw.line([(cut_x, wy0), (cut_x, wy1)], fill=(239, 68, 68), width=2)

    out_path.parent.mkdir(parents=True, exist_ok=True)
    canvas.save(str(out_path))
    print(f"Wrote {out_path} ({len(selected)} cut(s), {canvas.width}x{canvas.height})")


def main() -> int:
    ap = argparse.ArgumentParser(description="Render cut-boundary filmstrip + waveform inspection PNG.")
    ap.add_argument("--video", required=True, help="Rendered MP4 path")
    ap.add_argument("--cuts", help="Comma-separated cut timestamps in seconds (e.g. 4.2,12.5,28.0)")
    ap.add_argument("--timings", help="Optional timings.json to auto-extract scene boundaries")
    ap.add_argument("--window", type=float, default=0.5, help="Seconds before/after each cut (default: 0.5)")
    ap.add_argument("--max-cuts", type=int, default=12, help="Maximum cuts per sheet (default: 12)")
    ap.add_argument("--out", default="timeline_cuts.png", help="Output PNG path")
    args = ap.parse_args()

    vid = Path(args.video)
    if not vid.is_file():
        print(f"ERROR: Video not found: {vid}", file=sys.stderr)
        return 1

    _, _, dur = probe_video(str(vid))
    cuts = parse_cuts(args.cuts, args.timings, dur)
    if not cuts:
        print("No valid cut boundaries found to inspect.", file=sys.stderr)
        return 0

    render_sheet(str(vid), cuts, args.window, Path(args.out), args.max_cuts)
    return 0


if __name__ == "__main__":
    sys.exit(main())
