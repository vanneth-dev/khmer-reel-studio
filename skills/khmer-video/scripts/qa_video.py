#!/usr/bin/env python3
import argparse
import json
import math
import re
import subprocess
import sys
from pathlib import Path
from typing import List, Optional, Tuple

import numpy as np


def ffprobe_streams(media_path: str) -> dict:
    out = subprocess.check_output(
        [
            "ffprobe",
            "-v", "error",
            "-show_entries", "format=duration,bit_rate:stream=codec_type,codec_name,width,height,pix_fmt,r_frame_rate,duration,sample_rate",
            "-of", "json",
            media_path,
        ],
        text=True,
    )
    return json.loads(out)


def sample_luma(video_path: str, ts: float) -> Optional[np.ndarray]:
    res = subprocess.run(
        [
            "ffmpeg", "-v", "error", "-ss", f"{ts:.3f}", "-i", video_path,
            "-frames:v", "1", "-vf", "scale=160:90,format=gray",
            "-f", "rawvideo", "-",
        ],
        stdout=subprocess.PIPE,
        stderr=subprocess.DEVNULL,
        check=False,
    )
    if res.returncode != 0 or len(res.stdout) < 160 * 90:
        return None
    return np.frombuffer(res.stdout[: 160 * 90], dtype=np.uint8).astype(np.float32)


def decode_audio_16k(video_path: str) -> Optional[np.ndarray]:
    res = subprocess.run(
        ["ffmpeg", "-v", "error", "-i", video_path, "-ac", "1", "-ar", "16000", "-f", "s16le", "-"],
        stdout=subprocess.PIPE,
        stderr=subprocess.DEVNULL,
        check=False,
    )
    if res.returncode != 0 or not res.stdout:
        return None
    return np.frombuffer(res.stdout, dtype=np.int16).astype(np.float32) / 32768.0


def check_faststart(mp4_path: Path) -> bool:
    try:
        with mp4_path.open("rb") as f:
            head = f.read(65536)
        moov = head.find(b"moov")
        mdat = head.find(b"mdat")
        if moov == -1:
            return False
        if mdat != -1 and mdat < moov:
            return False
        return True
    except OSError:
        return True


def validate_post_txt(post_path: Path) -> Tuple[List[str], List[str]]:
    bugs: List[str] = []
    warnings: List[str] = []
    text = post_path.read_text(encoding="utf-8", errors="replace")
    lines = text.splitlines()

    if "===" in text:
        bugs.append("post.txt contains platform divider '===' (must be strict 1-option schema)")
    if re.search(r"(?im)^\s*(option\s+[ab12]|version\s+[12])\b", text):
        bugs.append("post.txt contains multiple options (must contain only 1 final ready-to-publish post)")

    fields = {}
    caption_idx = -1
    for i, line in enumerate(lines):
        m = re.match(r"^(TITLE|TAGS|FIRST_COMMENT|CAPTION):\s*(.*)$", line)
        if m:
            key = m.group(1)
            fields[key] = m.group(2).strip()
            if key == "CAPTION":
                caption_idx = i
                break

    for req in ("TITLE", "TAGS", "FIRST_COMMENT", "CAPTION"):
        if req not in fields:
            bugs.append(f"post.txt missing required field '{req}:'")

    title = fields.get("TITLE", "")
    if "TITLE" in fields:
        if not title:
            bugs.append("post.txt TITLE: is empty")
        elif len(title) >= 100:
            bugs.append(f"post.txt TITLE: is {len(title)} chars (must be strictly < 100 chars for YouTube)")
        elif len(title) > 85:
            warnings.append(f"post.txt TITLE: is {len(title)} chars (recommended <= 85 chars)")

    if caption_idx != -1:
        cap_body = "\n".join([fields.get("CAPTION", "")] + lines[caption_idx + 1 :]).strip()
        if not cap_body:
            bugs.append("post.txt CAPTION: body is empty")

    return bugs, warnings


def validate_thumbnail(thumb_path: Path, vid_w: int, vid_h: int) -> Tuple[List[str], List[str]]:
    bugs: List[str] = []
    warnings: List[str] = []
    try:
        info = ffprobe_streams(str(thumb_path))
        s = next((x for x in info.get("streams", []) if x.get("codec_type") == "video"), None)
        if not s:
            bugs.append("thumbnail.png is not a valid image stream")
            return bugs, warnings
        tw, th = int(s.get("width", 0)), int(s.get("height", 0))
        if tw < 540 or th < 540:
            bugs.append(f"thumbnail.png resolution too low ({tw}x{th})")
        vid_land = vid_w > vid_h
        vid_port = vid_h > vid_w
        if vid_land and th > tw:
            bugs.append(f"thumbnail.png is portrait ({tw}x{th}) for landscape video ({vid_w}x{vid_h})")
        elif vid_port and tw > th:
            bugs.append(f"thumbnail.png is landscape ({tw}x{th}) for portrait video ({vid_w}x{vid_h})")
    except Exception as exc:
        bugs.append(f"Failed to probe thumbnail.png: {exc}")
    return bugs, warnings


def main() -> int:
    ap = argparse.ArgumentParser(description="Automated video & publishing bundle quality audit.")
    ap.add_argument("--video", required=True, help="Rendered MP4 path")
    ap.add_argument("--audio", help="Optional master dry voiceover path (runs verify_sync.py)")
    ap.add_argument("--timings", help="Optional timings.json path (runs verify_sync.py)")
    ap.add_argument("--srt", help="Optional captions.srt path (runs verify_sync.py)")
    ap.add_argument("--post", help="Optional post.txt path (auto-detected beside video if present)")
    ap.add_argument("--thumbnail", help="Optional thumbnail.png path (auto-detected beside video if present)")
    ap.add_argument("--skip-bundle", action="store_true", help="Skip output/ bundle checks (post.txt, thumbnail, tmp dirs)")
    ap.add_argument("--allow-silent", action="store_true", help="Allow video without audio stream")
    args = ap.parse_args()

    vid = Path(args.video)
    if not vid.is_file():
        print(f"QA FAIL: Missing video file: {vid}", file=sys.stderr)
        return 1

    bugs: List[str] = []
    warnings: List[str] = []

    info = ffprobe_streams(str(vid))
    streams = info.get("streams", [])
    v_stream = next((s for s in streams if s.get("codec_type") == "video"), None)
    a_stream = next((s for s in streams if s.get("codec_type") == "audio"), None)

    if not v_stream:
        bugs.append("No video stream found")
        print("\n".join(f"BUG: {b}" for b in bugs), file=sys.stderr)
        return 1

    v_codec = v_stream.get("codec_name", "")
    pix_fmt = v_stream.get("pix_fmt", "")
    w, h = int(v_stream.get("width", 0)), int(v_stream.get("height", 0))
    if v_codec != "h264":
        bugs.append(f"Video codec is '{v_codec}', expected 'h264'")
    if pix_fmt != "yuv420p":
        bugs.append(f"Pixel format is '{pix_fmt}', expected 'yuv420p' for mobile/web compatibility")
    if w < 540 or h < 540:
        bugs.append(f"Resolution too low ({w}x{h})")
    if vid.suffix.lower() == ".mp4" and not check_faststart(vid):
        warnings.append("MP4 moov atom not at front (add -movflags +faststart)")

    fmt_dur = float(info.get("format", {}).get("duration", 0.0) or 0.0)
    v_dur = float(v_stream.get("duration", fmt_dur) or fmt_dur)
    if fmt_dur <= 0.2:
        bugs.append(f"Video duration too short ({fmt_dur:.2f}s)")

    if not a_stream and not args.allow_silent:
        bugs.append("Missing audio stream")
    elif a_stream:
        a_codec = a_stream.get("codec_name", "")
        sr = int(a_stream.get("sample_rate", 0) or 0)
        a_dur = float(a_stream.get("duration", fmt_dur) or fmt_dur)
        if a_codec != "aac":
            warnings.append(f"Audio codec is '{a_codec}' (preferred 'aac')")
        if sr and sr != 48000:
            warnings.append(f"Audio sample rate is {sr}Hz (preferred 48000Hz)")
        if abs(v_dur - a_dur) > 0.15:
            bugs.append(f"A/V duration mismatch: video={v_dur:.3f}s vs audio={a_dur:.3f}s (diff={abs(v_dur - a_dur):.3f}s > 0.15s)")

    f0 = sample_luma(str(vid), min(0.05, fmt_dur * 0.1))
    if f0 is None:
        bugs.append("Failed to decode Frame 0")
    elif float(np.mean(f0)) < 5.0 and float(np.std(f0)) < 3.0:
        bugs.append("Frame 0 is solid black (dead intro frame)")

    if fmt_dur >= 1.5:
        pts = [fmt_dur * 0.15, fmt_dur * 0.50, fmt_dur * 0.85]
        frames = [sample_luma(str(vid), p) for p in pts]
        valid = [fr for fr in frames if fr is not None]
        if len(valid) >= 2:
            diffs = [float(np.mean(np.abs(valid[i + 1] - valid[i]))) for i in range(len(valid) - 1)]
            if max(diffs) < 0.25:
                bugs.append("Video appears completely frozen (zero visual change across 15%->85%)")

    if a_stream:
        samples = decode_audio_16k(str(vid))
        if samples is None or len(samples) == 0:
            bugs.append("Failed to decode audio samples")
        else:
            peak = float(np.max(np.abs(samples)))
            rms = float(np.sqrt(np.mean(samples * samples) + 1e-12))
            peak_db = 20.0 * math.log10(max(peak, 1e-6))
            rms_db = 20.0 * math.log10(max(rms, 1e-6))
            if rms_db < -42.0:
                bugs.append(f"Audio track is silent or way too quiet (RMS {rms_db:.1f} dBFS)")
            if peak_db > -0.1:
                warnings.append(f"Audio peak near 0 dBFS ({peak_db:.2f} dBFS) — risk of clipping")
            hop = 1600
            n_bins = len(samples) // hop
            tail_silent = 0
            for idx in range(n_bins - 1, -1, -1):
                seg = samples[idx * hop : (idx + 1) * hop]
                if float(np.sqrt(np.mean(seg * seg))) < 0.002:
                    tail_silent += 1
                else:
                    break
            if tail_silent * 0.1 > 2.0:
                warnings.append(f"Trailing silence of {tail_silent * 0.1:.1f}s at end of video")

    if args.audio and args.timings:
        verify_script = Path(__file__).resolve().parent / "verify_sync.py"
        if verify_script.exists():
            cmd = [
                sys.executable, str(verify_script),
                "--audio", args.audio,
                "--timings", args.timings,
                "--video", str(vid),
            ]
            if args.srt:
                cmd += ["--srt", args.srt]
            res = subprocess.run(cmd, stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True, check=False)
            if res.returncode != 0:
                msg = (res.stderr or res.stdout or "verify_sync.py failed").strip()
                bugs.append(f"Sync gate failed: {msg}")

    if not args.skip_bundle:
        out_dir = vid.parent
        if out_dir.name == "output":
            for child in out_dir.iterdir():
                if child.is_dir() and child.name.lower().startswith("tmp"):
                    bugs.append(f"Leftover temp folder inside output/: {child.name}")

        post_path = Path(args.post) if args.post else (out_dir / "post.txt")
        if post_path.is_file():
            p_bugs, p_warns = validate_post_txt(post_path)
            bugs.extend(p_bugs)
            warnings.extend(p_warns)
        elif args.post:
            bugs.append(f"Missing specified post.txt: {post_path}")

        thumb_path = Path(args.thumbnail) if args.thumbnail else (out_dir / "thumbnail.png")
        if thumb_path.is_file():
            t_bugs, t_warns = validate_thumbnail(thumb_path, w, h)
            bugs.extend(t_bugs)
            warnings.extend(t_warns)
        elif args.thumbnail:
            bugs.append(f"Missing specified thumbnail.png: {thumb_path}")

    for w_msg in warnings:
        print(f"WARN: {w_msg}")

    if bugs:
        for b in bugs:
            print(f"BUG: {b}", file=sys.stderr)
        print(f"QA FAIL ({len(bugs)} bug(s), {len(warnings)} warning(s))", file=sys.stderr)
        return 1

    print(f"QA PASS: {vid.name} ({w}x{h}, {v_codec}/{pix_fmt}, {fmt_dur:.2f}s, {len(warnings)} warning(s))")
    return 0


if __name__ == "__main__":
    sys.exit(main())
