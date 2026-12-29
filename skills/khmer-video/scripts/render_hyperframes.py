#!/usr/bin/env python3
"""
render_hyperframes.py — Deterministic HyperFrames (HTML/CSS/SVG/GSAP) motion-graphics
runner & Khmer dark-glow UI scaffold for khmer-video (Styles R7, Y3, Y4, Y6, Y10).

Workflow (Free Tier 0):
  1. Lock native Phnom Penh Khmer Charon voiceover (`assets/audio/voice.wav`) + `timings.json`.
  2. Optionally extract `assets/style_dna.json` from 1–3 viral reference reels (pacing,
     caption style, colors, glow accents).
  3. Scaffold (`--scaffold`) or edit `hyperframes/index.html` using paused, seekable GSAP/CSS
     timelines driven by `timings.json` timestamps (`Say A -> Animate A`).
  4. Render frames via `npx hyperframes` (Apache 2.0, `heygen-com/hyperframes`) and mux
     mastered audio via FFmpeg into `output/video.mp4` (`30 fps`, H.264 `yuv420p`, `+faststart`).
"""

from __future__ import annotations

import argparse
import json
import os
import shutil
import subprocess
import sys
from pathlib import Path
from typing import Any

ASPECT_DIMENSIONS: dict[str, tuple[int, int]] = {
    "9:16": (1080, 1920),
    "16:9": (1920, 1080),
    "1:1": (1080, 1080),
}

DEFAULT_STYLE_DNA: dict[str, Any] = {
    "name": "dark-glow-ui-explainer",
    "bg_primary": "#07090F",
    "bg_radial": "#111A33",
    "accent_primary": "#3B82F6",
    "accent_secondary": "#FACC15",
    "accent_success": "#22C55E",
    "accent_danger": "#EF4444",
    "card_bg": "rgba(18, 24, 38, 0.90)",
    "card_border": "rgba(255, 255, 255, 0.14)",
    "caption_style": "highlight-box",
    "caption_box_bg": "#1D4ED8",
    "caption_text": "#FFFFFF",
    "beat_interval_sec": 1.8,
    "font_khmer": "Kantumruy Pro",
    "font_latin": "Inter",
}


def probe_duration(audio_path: Path) -> float:
    """Return audio duration in seconds via ffprobe."""
    if not audio_path.is_file() or not shutil.which("ffprobe"):
        return 0.0
    try:
        out = subprocess.check_output(
            [
                "ffprobe",
                "-v",
                "error",
                "-show_entries",
                "format=duration",
                "-of",
                "default=noprint_wrappers=1:nokey=1",
                str(audio_path),
            ],
            text=True,
            timeout=15,
        ).strip()
        return float(out)
    except Exception:
        return 0.0


def find_studio_fonts_dir(start: Path) -> Path | None:
    """Locate `$STUDIO/.video-template/fonts` if present."""
    cur = start.resolve()
    for _ in range(8):
        cand = cur / ".video-template" / "fonts"
        if cand.is_dir():
            return cand
        if cur.parent == cur:
            break
        cur = cur.parent
    return None


def load_style_dna(style_path: Path | None) -> dict[str, Any]:
    dna = dict(DEFAULT_STYLE_DNA)
    if style_path and style_path.is_file():
        try:
            loaded = json.loads(style_path.read_text(encoding="utf-8"))
            if isinstance(loaded, dict):
                dna.update(loaded)
        except Exception as exc:
            print(f"[hyperframes] Warning: failed to parse {style_path}: {exc}", file=sys.stderr)
    return dna


def load_timings(timings_path: Path | None) -> list[dict[str, Any]]:
    if not timings_path or not timings_path.is_file():
        return []
    try:
        raw = json.loads(timings_path.read_text(encoding="utf-8"))
        if isinstance(raw, list):
            return raw
        if isinstance(raw, dict):
            for key in ("clauses", "cues", "segments", "items", "words"):
                if isinstance(raw.get(key), list):
                    return raw[key]
    except Exception as exc:
        print(f"[hyperframes] Warning: failed to read {timings_path}: {exc}", file=sys.stderr)
    return []


def build_font_face_css(fonts_dir: Path | None, html_dir: Path) -> str:
    """Build local @font-face declarations so Chromium never hits the network during capture."""
    if not fonts_dir or not fonts_dir.is_dir():
        return ""
    rules: list[str] = []
    mapping = [
        ("Kantumruy Pro", "KantumruyPro-Bold.ttf", 700),
        ("Kantumruy Pro", "KantumruyPro-SemiBold.ttf", 600),
        ("Kantumruy Pro", "KantumruyPro-Regular.ttf", 400),
        ("Inter", "Inter-Bold.ttf", 700),
        ("Inter", "Inter-Regular.ttf", 400),
        ("JetBrains Mono", "JetBrainsMono-Bold.ttf", 700),
    ]
    for family, filename, weight in mapping:
        fpath = fonts_dir / filename
        if fpath.is_file():
            rel = os.path.relpath(fpath, html_dir).replace("\\", "/")
            rules.append(
                f"@font-face {{\n"
                f"  font-family: '{family}';\n"
                f"  src: url('{rel}') format('truetype');\n"
                f"  font-weight: {weight};\n"
                f"  font-style: normal;\n"
                f"}}"
            )
    return "\n".join(rules)


def scaffold_project(
    project_dir: Path,
    html_path: Path,
    width: int,
    height: int,
    fps: int,
    duration: float,
    dna: dict[str, Any],
    cues: list[dict[str, Any]],
) -> None:
    """Generate a deterministic, seekable HyperFrames HTML/CSS/SVG motion starter."""
    html_path.parent.mkdir(parents=True, exist_ok=True)
    fonts_dir = find_studio_fonts_dir(project_dir)
    font_css = build_font_face_css(fonts_dir, html_path.parent)

    normalized_cues: list[dict[str, Any]] = []
    for idx, c in enumerate(cues):
        start = float(c.get("start", c.get("s0", idx * 2.0)))
        end = float(c.get("end", c.get("s1", start + 2.0)))
        text = str(c.get("text", c.get("display", ""))).strip()
        if text:
            normalized_cues.append({"start": round(start, 3), "end": round(end, 3), "text": text})

    if not normalized_cues:
        normalized_cues = [
            {"start": 0.0, "end": 2.2, "text": "ធ្វើវីដេអូ Animation ហ្វ្រី ១០០%"},
            {"start": 2.2, "end": 4.8, "text": "ប្រើ HyperFrames + FFmpeg + Khmer Charon"},
            {"start": 4.8, "end": 7.5, "text": "លឿន ច្បាស់ ស្អាត ដូច Studio"},
        ]

    safe_top = 220 if height > width else 72
    safe_bottom = 360 if height > width else 90
    caption_y = 1380 if height > width else int(height * 0.80)

    html = f"""<!doctype html>
<html lang="km">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width={width}, height={height}, initial-scale=1" />
  <title>Khmer HyperFrames Motion Stage</title>
  <style>
{font_css}
    :root {{
      --bg-primary: {dna["bg_primary"]};
      --bg-radial: {dna["bg_radial"]};
      --accent: {dna["accent_primary"]};
      --accent-2: {dna["accent_secondary"]};
      --card-bg: {dna["card_bg"]};
      --card-border: {dna["card_border"]};
      --cap-box: {dna["caption_box_bg"]};
      --cap-text: {dna["caption_text"]};
    }}
    * {{ box-sizing: border-box; margin: 0; padding: 0; }}
    html, body {{
      width: {width}px;
      height: {height}px;
      overflow: hidden;
      background: radial-gradient(circle at 50% 42%, var(--bg-radial) 0%, var(--bg-primary) 72%);
      color: #FFFFFF;
      font-family: '{dna["font_khmer"]}', '{dna["font_latin"]}', sans-serif;
    }}
    #stage {{
      position: relative;
      width: {width}px;
      height: {height}px;
      overflow: hidden;
    }}
    .glow-ring {{
      position: absolute;
      left: 50%;
      top: 52%;
      width: 560px;
      height: 180px;
      transform: translate(-50%, -50%);
      border-radius: 50%;
      border: 3px solid rgba(59, 130, 246, 0.55);
      box-shadow: 0 0 60px rgba(59, 130, 246, 0.35), inset 0 0 40px rgba(59, 130, 246, 0.25);
    }}
    .hero-card {{
      position: absolute;
      left: 50%;
      top: 44%;
      width: {int(width * 0.78)}px;
      padding: 44px 40px;
      border-radius: 36px;
      background: var(--card-bg);
      border: 2px solid var(--card-border);
      box-shadow: 0 32px 90px rgba(0, 0, 0, 0.65), 0 0 40px rgba(59, 130, 246, 0.18);
      transform: translate(-50%, -50%);
      text-align: center;
    }}
    .step-badge {{
      display: inline-block;
      padding: 10px 26px;
      border-radius: 999px;
      background: linear-gradient(135deg, var(--accent), #60A5FA);
      font-family: '{dna["font_latin"]}', '{dna["font_khmer"]}', sans-serif;
      font-weight: 700;
      font-size: 30px;
      letter-spacing: 0.06em;
      margin-bottom: 24px;
    }}
    .card-title {{
      font-size: 54px;
      font-weight: 700;
      line-height: 1.35;
      color: #F8FAFC;
    }}
    .caption-wrap {{
      position: absolute;
      left: 72px;
      right: 72px;
      top: {caption_y}px;
      text-align: center;
      pointer-events: none;
    }}
    .caption-pill {{
      display: inline-block;
      padding: 14px 28px;
      border-radius: 18px;
      background: rgba(7, 9, 15, 0.78);
      border: 2px solid rgba(59, 130, 246, 0.55);
      font-size: 46px;
      font-weight: 700;
      line-height: 1.4;
      color: var(--cap-text);
      text-shadow: 0 4px 18px rgba(0, 0, 0, 0.75);
    }}
    .brand-tag {{
      position: absolute;
      top: {safe_top - 90}px;
      left: 50%;
      transform: translateX(-50%);
      font-family: '{dna["font_latin"]}', sans-serif;
      font-size: 24px;
      font-weight: 700;
      color: rgba(255, 255, 255, 0.65);
      letter-spacing: 0.04em;
    }}
  </style>
</head>
<body>
  <div id="stage" data-fps="{fps}" data-duration="{duration:.3f}">
    <div class="brand-tag">@vannethtak · Khmer Tech</div>
    <div class="glow-ring" id="ring"></div>
    <div class="hero-card" id="card">
      <div class="step-badge" id="badge">HYPERFRAMES</div>
      <div class="card-title" id="cardTitle"></div>
    </div>
    <div class="caption-wrap">
      <div class="caption-pill" id="caption"></div>
    </div>
  </div>
  <script>
    // Deterministic seekable timeline (NO Date.now(), NO Math.random(), NO rAF state).
    const CUES = {json.dumps(normalized_cues, ensure_ascii=False)};
    const ring = document.getElementById('ring');
    const card = document.getElementById('card');
    const badge = document.getElementById('badge');
    const cardTitle = document.getElementById('cardTitle');
    const caption = document.getElementById('caption');

    function easeOutBack(x) {{
      const c1 = 1.70158;
      const c3 = c1 + 1;
      return 1 + c3 * Math.pow(x - 1, 3) + c1 * Math.pow(x - 1, 2);
    }}

    window.__seek = function(t) {{
      let activeIdx = 0;
      for (let i = 0; i < CUES.length; i++) {{
        if (t >= CUES[i].start) activeIdx = i;
      }}
      const cue = CUES[activeIdx] || CUES[0];
      const localT = Math.max(0, t - cue.start);
      const pop = easeOutBack(Math.min(1, localT / 0.35));
      const floatY = Math.sin(t * 2.4) * 10;
      const pulse = 1 + 0.08 * Math.sin(t * 4.0);

      badge.textContent = 'BEAT ' + String(activeIdx + 1).padStart(2, '0');
      cardTitle.textContent = cue.text;
      caption.textContent = cue.text;

      card.style.transform = `translate(-50%, calc(-50% + ${{floatY.toFixed(1)}}px)) scale(${{(0.92 + 0.08 * pop).toFixed(4)}})`;
      ring.style.transform = `translate(-50%, -50%) scale(${{pulse.toFixed(4)}})`;
    }};

    // Support HyperFrames frame seek hook & initial paint at t=0.
    window.__seek(0);
  </script>
</body>
</html>
"""
    html_path.write_text(html, encoding="utf-8")

    style_out = project_dir / "assets" / "style_dna.json"
    if not style_out.exists():
        style_out.parent.mkdir(parents=True, exist_ok=True)
        style_out.write_text(json.dumps(dna, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")


def mux_audio(video_in: Path, audio_in: Path, output_mp4: Path, fps: int) -> None:
    """Mux rendered silent HyperFrames video with mastered Khmer voiceover."""
    if not shutil.which("ffmpeg"):
        raise RuntimeError("ffmpeg not found in PATH.")
    output_mp4.parent.mkdir(parents=True, exist_ok=True)
    cmd = [
        "ffmpeg",
        "-nostdin",
        "-y",
        "-i",
        str(video_in),
        "-i",
        str(audio_in),
        "-map",
        "0:v:0",
        "-map",
        "1:a:0",
        "-c:v",
        "libx264",
        "-preset",
        "medium",
        "-crf",
        "18",
        "-pix_fmt",
        "yuv420p",
        "-r",
        str(fps),
        "-c:a",
        "aac",
        "-b:a",
        "192k",
        "-movflags",
        "+faststart",
        "-shortest",
        str(output_mp4),
    ]
    res = subprocess.run(cmd, capture_output=True, text=True)
    if res.returncode != 0:
        raise RuntimeError(f"FFmpeg mux failed:\n{res.stderr[-800:]}")


def main() -> int:
    parser = argparse.ArgumentParser(
        description="Scaffold & render deterministic HyperFrames HTML/CSS/SVG/GSAP Khmer videos."
    )
    parser.add_argument("--project", default=".", help="Project root directory")
    parser.add_argument("--html", default="hyperframes/index.html", help="HyperFrames HTML entry relative to project")
    parser.add_argument("--audio", default="assets/audio/voice.wav", help="Mastered voiceover/mix audio path")
    parser.add_argument("--timings", default="timings.json", help="Audio-verified timings.json path")
    parser.add_argument("--style-dna", default="assets/style_dna.json", help="Optional reference-reel style_dna.json")
    parser.add_argument("--out", default="output/video.mp4", help="Final output MP4 path")
    parser.add_argument("--aspect", choices=["9:16", "16:9", "1:1"], default="9:16")
    parser.add_argument("--fps", type=int, default=30)
    parser.add_argument("--duration", type=float, default=0.0, help="Override duration in seconds (default: audio length)")
    parser.add_argument("--scaffold", action="store_true", help="Create starter hyperframes/index.html + style_dna.json and exit")
    args = parser.parse_args()

    project_dir = Path(args.project).resolve()
    html_path = (project_dir / args.html).resolve()
    audio_path = (project_dir / args.audio).resolve()
    timings_path = (project_dir / args.timings).resolve()
    style_path = (project_dir / args.style_dna).resolve()
    out_path = (project_dir / args.out).resolve()

    width, height = ASPECT_DIMENSIONS[args.aspect]
    duration = args.duration or probe_duration(audio_path) or 10.0
    dna = load_style_dna(style_path)
    cues = load_timings(timings_path)

    if args.scaffold or not html_path.is_file():
        scaffold_project(project_dir, html_path, width, height, args.fps, duration, dna, cues)
        print(f"[hyperframes] Scaffolded {html_path} ({width}x{height} @ {args.fps}fps, {duration:.2f}s)")
        if args.scaffold:
            return 0

    hf_bin = shutil.which("hyperframes")
    npx_bin = shutil.which("npx")
    if not hf_bin and not npx_bin:
        print(
            "[hyperframes] Neither `hyperframes` nor `npx` is available in PATH.\n"
            "Install Node.js and run `npx hyperframes` in your Mac terminal or Cloud VM.",
            file=sys.stderr,
        )
        return 1

    raw_video = project_dir / "cache" / "hyperframes_silent.mp4"
    raw_video.parent.mkdir(parents=True, exist_ok=True)

    cmd = [hf_bin] if hf_bin else [npx_bin, "--yes", "hyperframes"]
    cmd += [
        "render",
        str(html_path),
        "--output",
        str(raw_video),
        "--width",
        str(width),
        "--height",
        str(height),
        "--fps",
        str(args.fps),
        "--duration",
        f"{duration:.3f}",
    ]

    print(f"[hyperframes] Rendering {width}x{height} @ {args.fps}fps ({duration:.2f}s)...")
    res = subprocess.run(cmd, cwd=str(project_dir), capture_output=True, text=True)
    if res.returncode != 0:
        err = (res.stderr or res.stdout)[-1200:]
        print(f"[hyperframes] Render failed:\n{err}", file=sys.stderr)
        if "MachPortRendezvousServer" in err or "Permission denied" in err:
            print(
                "[hyperframes] Hint: macOS sandbox blocked headless Chromium. "
                "Run this exact command in your local Mac terminal or in the Cloud VM.",
                file=sys.stderr,
            )
        return res.returncode

    if audio_path.is_file():
        mux_audio(raw_video, audio_path, out_path, args.fps)
        print(f"[hyperframes] Muxed audio -> {out_path}")
    else:
        out_path.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(raw_video, out_path)
        print(f"[hyperframes] Saved silent video -> {out_path}")

    return 0


if __name__ == "__main__":
    raise SystemExit(main())
