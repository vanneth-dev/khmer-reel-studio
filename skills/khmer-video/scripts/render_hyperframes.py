#!/usr/bin/env python3
"""
render_hyperframes.py — Deterministic HyperFrames (HTML/CSS/SVG/GSAP) motion-graphics
runner, scaffold, and zero-Chromium native dark-glow 3D-card renderer for khmer-video.

Supports `--engine auto|chromium|native`:
  - `chromium`: renders `hyperframes/index.html` via `npx hyperframes` (Apache 2.0).
  - `native`: zero-Chromium 30fps dark-glow 3D-card / glowing-ring / kinetic-highlight-box
    motion-graphics engine (PIL + NumPy + Apple CoreText on macOS / HarfBuzz RAQM on Linux).
  - `auto`: scaffolds `hyperframes/index.html` + `assets/style_dna.json`, tries `hyperframes`
    CLI if available and not sandbox-blocked, and seamlessly falls back to `native`.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import math
import os
import shutil
import struct
import subprocess
import sys
import tempfile
import wave
from pathlib import Path
from typing import Any

ASPECT_DIMENSIONS: dict[str, tuple[int, int]] = {
    "9:16": (1080, 1920),
    "16:9": (1920, 1080),
    "1:1": (1080, 1080),
}

DEFAULT_STYLE_DNA: dict[str, Any] = {
    "name": "dark-glow-ui-explainer",
    "bg_primary": "#06080F",
    "bg_radial": "#12214A",
    "accent_primary": "#3B82F6",
    "accent_secondary": "#FACC15",
    "accent_success": "#22C55E",
    "accent_danger": "#EF4444",
    "card_bg": "rgba(15, 22, 38, 0.92)",
    "card_border": "rgba(255, 255, 255, 0.16)",
    "caption_style": "selection-box",
    "caption_box_bg": "#1D4ED8",
    "caption_text": "#FFFFFF",
    "beat_interval_sec": 1.8,
    "font_khmer": "Kantumruy Pro",
    "font_latin": "Inter",
}

SCENE_PALETTES: dict[str, dict[str, Any]] = {
    "hook": {
        "bg": (6, 9, 18),
        "glow": (29, 78, 216),
        "accent": (59, 130, 246),
        "accent2": (250, 204, 21),
        "badge": "HOOK · ភូមិសប្បាយ",
        "visual": "warning_sign",
    },
    "meet_amao": {
        "bg": (8, 12, 22),
        "glow": (15, 118, 110),
        "accent": (20, 184, 166),
        "accent2": (245, 158, 11),
        "badge": "SCENE 01 · ផ្លូវដីក្រហម",
        "visual": "map_route",
    },
    "po_sok_asks": {
        "bg": (9, 12, 24),
        "glow": (37, 99, 235),
        "accent": (96, 165, 250),
        "accent2": (250, 204, 21),
        "badge": "SCENE 02 · សួរផ្លូវ",
        "visual": "question_card",
    },
    "amao_chet_neng": {
        "bg": (7, 15, 14),
        "glow": (22, 163, 74),
        "accent": (34, 197, 94),
        "accent2": (250, 204, 21),
        "badge": "SCENE 03 · ជិតហ្នឹង!",
        "visual": "chet_neng_badge",
    },
    "long_walk_sunset": {
        "bg": (18, 10, 8),
        "glow": (217, 119, 6),
        "accent": (245, 158, 11),
        "accent2": (251, 146, 60),
        "badge": "SCENE 04 · ដើរដល់ថ្ងៃលិច",
        "visual": "sunset_progress",
    },
    "remork_encounter": {
        "bg": (20, 8, 12),
        "glow": (220, 38, 38),
        "accent": (239, 68, 68),
        "accent2": (250, 204, 21),
        "badge": "SCENE 05 · ជួបរ៉ឺម៉ក់!",
        "visual": "remork_speed",
    },
    "amao_twist": {
        "bg": (12, 9, 24),
        "glow": (124, 58, 237),
        "accent": (167, 139, 250),
        "accent2": (250, 204, 21),
        "badge": "PLOT TWIST!",
        "visual": "vs_twist",
    },
    "frozen_outro": {
        "bg": (6, 10, 22),
        "glow": (29, 78, 216),
        "accent": (59, 130, 246),
        "accent2": (250, 204, 21),
        "badge": "COMMENT · ជិតហ្នឹង",
        "visual": "comment_cta",
    },
}


def _ensure_homebrew_path() -> None:
    extra = ["/opt/homebrew/bin", "/usr/local/bin"]
    cur = os.environ.get("PATH", "")
    parts = [p for p in cur.split(os.pathsep) if p]
    for p in extra:
        if os.path.isdir(p) and p not in parts:
            parts.insert(0, p)
    os.environ["PATH"] = os.pathsep.join(parts)


_ensure_homebrew_path()


def probe_duration(audio_path: Path) -> float:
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


def load_timings_full(timings_path: Path | None) -> tuple[list[dict[str, Any]], list[dict[str, Any]]]:
    """Return (captions, scenes) from timings.json."""
    if not timings_path or not timings_path.is_file():
        return [], []
    try:
        raw = json.loads(timings_path.read_text(encoding="utf-8"))
        if isinstance(raw, list):
            return raw, []
        if isinstance(raw, dict):
            caps = []
            for key in ("captions", "clauses", "cues", "segments", "items"):
                if isinstance(raw.get(key), list):
                    caps = raw[key]
                    break
            scenes = raw.get("scenes", []) if isinstance(raw.get("scenes"), list) else []
            return caps, scenes
    except Exception as exc:
        print(f"[hyperframes] Warning: failed to read {timings_path}: {exc}", file=sys.stderr)
    return [], []


def load_storyboard(project_dir: Path) -> dict[str, Any]:
    sb = project_dir / "storyboard.json"
    if sb.is_file():
        try:
            return json.loads(sb.read_text(encoding="utf-8"))
        except Exception:
            pass
    return {}


def normalize_cues(raw_cues: list[dict[str, Any]]) -> list[dict[str, Any]]:
    out: list[dict[str, Any]] = []
    for idx, c in enumerate(raw_cues):
        start = float(c.get("startSec", c.get("start", c.get("s0", idx * 2.0))))
        end = float(c.get("endSec", c.get("end", c.get("s1", start + 2.0))))
        text = str(c.get("text", c.get("display", ""))).strip()
        if text and text != "...":
            out.append({"start": round(start, 3), "end": round(end, 3), "text": text})
    return out


def compute_audio_rms(audio_path: Path, fps: int, total_frames: int) -> list[float]:
    """Compute normalized [0..1] per-frame audio RMS from a mono/stereo PCM WAV."""
    if not audio_path.is_file():
        return [0.25] * total_frames
    try:
        with wave.open(str(audio_path), "rb") as wf:
            n_channels = wf.getnchannels()
            sampwidth = wf.getsampwidth()
            framerate = wf.getframerate()
            n_frames = wf.getnframes()
            raw = wf.readframes(n_frames)
        if sampwidth != 2:
            return [0.25] * total_frames
        total_samples = len(raw) // 2
        samples = struct.unpack(f"<{total_samples}h", raw)
        if n_channels > 1:
            samples = samples[::n_channels]
        spf = max(1, int(framerate / fps))
        rms_vals: list[float] = []
        peak = 1.0
        for fi in range(total_frames):
            s0 = fi * spf
            s1 = min(len(samples), s0 + spf)
            if s0 >= len(samples):
                rms_vals.append(0.0)
                continue
            chunk = samples[s0:s1]
            val = math.sqrt(sum(x * x for x in chunk) / max(1, len(chunk)))
            rms_vals.append(val)
            if val > peak:
                peak = val
        return [min(1.0, v / (peak * 0.72 + 1e-6)) for v in rms_vals]
    except Exception:
        return [0.25] * total_frames


def build_font_face_css(fonts_dir: Path | None, html_dir: Path) -> str:
    if not fonts_dir or not fonts_dir.is_dir():
        return ""
    rules: list[str] = []
    mapping = [
        ("Kantumruy Pro", "KantumruyPro-Bold.ttf", 700),
        ("Inter", "Inter-Variable.ttf", 700),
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
    """Generate deterministic seekable HyperFrames HTML/CSS/SVG + assets/style_dna.json."""
    html_path.parent.mkdir(parents=True, exist_ok=True)
    fonts_dir = find_studio_fonts_dir(project_dir)
    font_css = build_font_face_css(fonts_dir, html_path.parent)
    normalized_cues = cues or [
        {"start": 0.0, "end": 2.2, "text": "ធ្វើវីដេអូ Animation ហ្វ្រី ១០០%"},
        {"start": 2.2, "end": 4.8, "text": "ប្រើ HyperFrames + FFmpeg + Khmer Charon"},
    ]
    caption_y = 1360 if height > width else int(height * 0.80)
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
    }}
    * {{ box-sizing: border-box; margin: 0; padding: 0; }}
    html, body {{
      width: {width}px; height: {height}px; overflow: hidden;
      background: radial-gradient(circle at 50% 42%, var(--bg-radial) 0%, var(--bg-primary) 72%);
      color: #FFFFFF;
      font-family: '{dna["font_khmer"]}', '{dna["font_latin"]}', sans-serif;
    }}
    #stage {{ position: relative; width: {width}px; height: {height}px; overflow: hidden; }}
    .glow-ring {{
      position: absolute; left: 50%; top: 56%; width: 640px; height: 200px;
      transform: translate(-50%, -50%); border-radius: 50%;
      border: 3px solid rgba(59, 130, 246, 0.65);
      box-shadow: 0 0 70px rgba(59, 130, 246, 0.45), inset 0 0 40px rgba(59, 130, 246, 0.25);
    }}
    .hero-card {{
      position: absolute; left: 50%; top: 44%; width: {int(width * 0.80)}px;
      padding: 48px 40px; border-radius: 36px;
      background: var(--card-bg); border: 2px solid var(--card-border);
      box-shadow: 0 32px 90px rgba(0, 0, 0, 0.72), 0 0 48px rgba(59, 130, 246, 0.22);
      transform: translate(-50%, -50%); text-align: center;
    }}
    .step-badge {{
      display: inline-block; padding: 10px 26px; border-radius: 999px;
      background: linear-gradient(135deg, var(--accent), #60A5FA);
      font-weight: 700; font-size: 28px; margin-bottom: 24px;
    }}
    .card-title {{ font-size: 52px; font-weight: 700; line-height: 1.38; color: #F8FAFC; }}
    .caption-wrap {{
      position: absolute; left: 72px; right: 72px; top: {caption_y}px; text-align: center;
    }}
    .caption-pill {{
      display: inline-block; padding: 14px 28px; border-radius: 14px;
      background: rgba(29, 78, 216, 0.86); border: 2px solid #93C5FD;
      font-size: 46px; font-weight: 700; line-height: 1.4; color: #FFFFFF;
    }}
  </style>
</head>
<body>
  <div id="stage" data-fps="{fps}" data-duration="{duration:.3f}">
    <div class="glow-ring" id="ring"></div>
    <div class="hero-card" id="card">
      <div class="step-badge" id="badge">HYPERFRAMES</div>
      <div class="card-title" id="cardTitle"></div>
    </div>
    <div class="caption-wrap"><div class="caption-pill" id="caption"></div></div>
  </div>
  <script>
    const CUES = {json.dumps(normalized_cues, ensure_ascii=False)};
    const ring = document.getElementById('ring');
    const card = document.getElementById('card');
    const badge = document.getElementById('badge');
    const cardTitle = document.getElementById('cardTitle');
    const caption = document.getElementById('caption');
    function easeOutBack(x) {{ const c1 = 1.70158, c3 = c1 + 1; return 1 + c3 * Math.pow(x - 1, 3) + c1 * Math.pow(x - 1, 2); }}
    window.__seek = function(t) {{
      let activeIdx = 0;
      for (let i = 0; i < CUES.length; i++) if (t >= CUES[i].start) activeIdx = i;
      const cue = CUES[activeIdx] || CUES[0];
      const pop = easeOutBack(Math.min(1, Math.max(0, t - cue.start) / 0.35));
      badge.textContent = 'BEAT ' + String(activeIdx + 1).padStart(2, '0');
      cardTitle.textContent = cue.text;
      caption.textContent = cue.text;
      card.style.transform = `translate(-50%, calc(-50% + ${{(Math.sin(t * 2.4) * 10).toFixed(1)}}px)) scale(${{(0.92 + 0.08 * pop).toFixed(4)}})`;
      ring.style.transform = `translate(-50%, -50%) scale(${{(1 + 0.08 * Math.sin(t * 4.0)).toFixed(4)}})`;
    }};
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


# ---------------------------------------------------------------------------
# Zero-Chromium Native Dark-Glow HyperFrames Motion Renderer (30 fps)
# ---------------------------------------------------------------------------

def ease_out_back(x: float) -> float:
    x = max(0.0, min(1.0, x))
    c1 = 1.70158
    c3 = c1 + 1.0
    return 1.0 + c3 * ((x - 1.0) ** 3) + c1 * ((x - 1.0) ** 2)


def ease_out_cubic(x: float) -> float:
    x = max(0.0, min(1.0, x))
    return 1.0 - (1.0 - x) ** 3


def lerp_rgb(a: tuple[int, int, int], b: tuple[int, int, int], k: float) -> tuple[int, int, int]:
    k = max(0.0, min(1.0, k))
    return (
        int(a[0] + (b[0] - a[0]) * k),
        int(a[1] + (b[1] - a[1]) * k),
        int(a[2] + (b[2] - a[2]) * k),
    )


class TextCache:
    """Cached Khmer/Unicode text renderer using Apple CoreText on macOS or PIL RAQM on Linux."""

    def __init__(self, script_dir: Path, fonts_dir: Path | None, cache_dir: Path) -> None:
        self.swift_script = script_dir / "render_text_macos.swift"
        self.use_swift = sys.platform == "darwin" and self.swift_script.is_file() and bool(shutil.which("swift"))
        self.fonts_dir = fonts_dir
        self.cache_dir = cache_dir
        self.cache_dir.mkdir(parents=True, exist_ok=True)
        self._mem: dict[str, Any] = {}

    def render(
        self,
        text: str,
        max_width: int,
        font_size: int,
        stroke_width: int = 4,
        fill_hex: str = "#FFFFFF",
        stroke_hex: str = "#000000",
    ):
        from PIL import Image, ImageDraw, ImageFont

        key_raw = f"{text}|{max_width}|{font_size}|{stroke_width}|{fill_hex}|{stroke_hex}"
        h = hashlib.md5(key_raw.encode("utf-8")).hexdigest()
        if h in self._mem:
            return self._mem[h]

        out_png = self.cache_dir / f"txt_{h}.png"
        if not out_png.is_file():
            if self.use_swift:
                res = subprocess.run(
                    [
                        "swift",
                        str(self.swift_script),
                        str(out_png),
                        str(max_width),
                        str(font_size),
                        str(stroke_width),
                        fill_hex,
                        stroke_hex,
                        text,
                    ],
                    capture_output=True,
                    text=True,
                )
                if res.returncode != 0 or not out_png.is_file():
                    self.use_swift = False

            if not out_png.is_file():
                font_path = None
                if self.fonts_dir and (self.fonts_dir / "KantumruyPro-Bold.ttf").is_file():
                    font_path = str(self.fonts_dir / "KantumruyPro-Bold.ttf")
                try:
                    font = ImageFont.truetype(font_path, font_size) if font_path else ImageFont.load_default()
                except Exception:
                    font = ImageFont.load_default()
                dummy = Image.new("RGBA", (max_width + 40, font_size * 4), (0, 0, 0, 0))
                d = ImageDraw.Draw(dummy)
                bbox = d.textbbox((20, 20), text, font=font, stroke_width=stroke_width)
                w = max(2, bbox[2] - bbox[0] + 40)
                h_px = max(2, bbox[3] - bbox[1] + 40)
                img = Image.new("RGBA", (w, h_px), (0, 0, 0, 0))
                d2 = ImageDraw.Draw(img)
                d2.text(
                    (20 - bbox[0], 20 - bbox[1]),
                    text,
                    font=font,
                    fill=fill_hex,
                    stroke_width=stroke_width,
                    stroke_fill=stroke_hex,
                )
                img.save(out_png)

        img = Image.open(out_png).convert("RGBA")
        self._mem[h] = img
        return img


def make_radial_bg(width: int, height: int, bg_rgb: tuple[int, int, int], glow_rgb: tuple[int, int, int]):
    import numpy as np
    from PIL import Image

    sw, sh = width // 4, height // 4
    yy, xx = np.mgrid[0:sh, 0:sw].astype(np.float32)
    nx = (xx / sw - 0.5) * 1.9
    ny = (yy / sh - 0.44) * 1.55
    dist = np.sqrt(nx * nx + ny * ny)
    spot = np.clip(1.0 - dist, 0.0, 1.0) ** 2.1

    # Subtle floor glow near y = 0.65
    fx = (xx / sw - 0.5) * 1.8
    fy = (yy / sh - 0.66) * 4.5
    fspot = np.clip(1.0 - np.sqrt(fx * fx + fy * fy), 0.0, 1.0) ** 2.0 * 0.55

    w_glow = np.clip(spot * 0.62 + fspot, 0.0, 1.0)
    arr = np.zeros((sh, sw, 3), dtype=np.uint8)
    for c in range(3):
        arr[:, :, c] = np.clip(bg_rgb[c] + (glow_rgb[c] - bg_rgb[c]) * w_glow, 0, 255).astype(np.uint8)
    return Image.fromarray(arr, mode="RGB").resize((width, height), Image.Resampling.BILINEAR).convert("RGBA")


def draw_selection_box_caption(
    base_img,
    txt_img,
    cx: int,
    cy: int,
    accent_rgb: tuple[int, int, int],
    pop: float,
) -> None:
    """Render @theromanknox-style kinetic selection-box caption with 4 corner handles."""
    from PIL import Image, ImageDraw

    scale = 0.88 + 0.12 * pop
    tw = max(4, int(txt_img.width * scale))
    th = max(4, int(txt_img.height * scale))
    scaled_txt = txt_img.resize((tw, th), Image.Resampling.LANCZOS) if abs(scale - 1.0) > 0.01 else txt_img

    pad_x, pad_y = 26, 12
    bw = tw + pad_x * 2
    bh = th + pad_y * 2
    x0 = cx - bw // 2
    y0 = cy - bh // 2
    x1 = x0 + bw
    y1 = y0 + bh

    overlay = Image.new("RGBA", base_img.size, (0, 0, 0, 0))
    od = ImageDraw.Draw(overlay)

    # Outer soft glow
    od.rounded_rectangle(
        [x0 - 6, y0 - 6, x1 + 6, y1 + 6],
        radius=18,
        fill=(accent_rgb[0], accent_rgb[1], accent_rgb[2], 70),
    )
    # Crisp dark-tinted selection fill + bright border
    od.rounded_rectangle(
        [x0, y0, x1, y1],
        radius=14,
        fill=(10, 18, 36, 225),
        outline=(min(255, accent_rgb[0] + 70), min(255, accent_rgb[1] + 70), min(255, accent_rgb[2] + 70), 255),
        width=3,
    )
    # 4 white corner selection handles (signature motion-graphics UI motif)
    hs = 6
    for hx, hy in ((x0, y0), (x1, y0), (x0, y1), (x1, y1)):
        od.rectangle([hx - hs, hy - hs, hx + hs, hy + hs], fill=(255, 255, 255, 255), outline=(accent_rgb[0], accent_rgb[1], accent_rgb[2], 255), width=2)

    base_img.alpha_composite(overlay)
    base_img.alpha_composite(scaled_txt, (cx - tw // 2, cy - th // 2))


def draw_scene_visual(
    draw,
    visual_type: str,
    cx: int,
    cy: int,
    card_w: int,
    card_h: int,
    local_t: float,
    scene_prog: float,
    t: float,
    accent: tuple[int, int, int],
    accent2: tuple[int, int, int],
    rms: float,
    txt_cache: TextCache,
    base_img,
) -> None:
    """Draw animated vector motion-graphics visuals inside the glossy 3D story card."""
    from PIL import Image, ImageDraw

    ac = (*accent, 255)
    ac2 = (*accent2, 255)
    soft_ac = (*accent, 75)

    if visual_type == "warning_sign":
        # Pulsing shockwaves + glowing diamond road sign + big "ជិតហ្នឹង!" stamp
        for k in range(3):
            rp = (t * 0.85 + k * 0.33) % 1.0
            rad = int(70 + rp * 190)
            alpha = int((1.0 - rp) * 140)
            draw.ellipse([cx - rad, cy - rad, cx + rad, cy + rad], outline=(*accent2, alpha), width=4)
        # Tilted diamond road sign
        s = int(115 * (0.94 + 0.06 * math.sin(t * 6.0)))
        pts = [(cx, cy - s), (cx + s, cy), (cx, cy + s), (cx - s, cy)]
        draw.polygon(pts, fill=(*accent2, 235), outline=(255, 255, 255, 240))
        s2 = s - 14
        pts2 = [(cx, cy - s2), (cx + s2, cy), (cx, cy + s2), (cx - s2, cy)]
        draw.polygon(pts2, outline=(15, 23, 42, 255))
        # Exclamation mark inside sign
        draw.rounded_rectangle([cx - 11, cy - 58, cx + 11, cy + 12], radius=8, fill=(15, 23, 42, 255))
        draw.ellipse([cx - 13, cy + 26, cx + 13, cy + 52], fill=(15, 23, 42, 255))

        stamp = txt_cache.render("« ជិតហ្នឹង! »", 680, 66, 4, "#FACC15", "#0F172A")
        base_img.alpha_composite(stamp, (cx - stamp.width // 2, cy + 145))

    elif visual_type == "map_route":
        # Glowing red-dirt village GPS route with animated moving pin
        x0, x1 = cx - 270, cx + 270
        y_mid = cy + 10
        # Dashed glowing route curve
        pts = []
        for i in range(40):
            u = i / 39.0
            px = x0 + (x1 - x0) * u
            py = y_mid + math.sin(u * math.pi * 2.2) * 58
            pts.append((px, py))
        for i in range(0, len(pts) - 1, 2):
            draw.line([pts[i], pts[i + 1]], fill=ac2, width=8)
        # Destination house pin on right
        hx, hy = int(pts[-1][0]), int(pts[-1][1])
        draw.ellipse([hx - 24, hy - 24, hx + 24, hy + 24], fill=(*accent, 220), outline=(255, 255, 255, 255), width=4)
        # Moving Po Sok marker along route
        idx = min(len(pts) - 1, int(scene_prog * (len(pts) - 1)))
        mx, my = int(pts[idx][0]), int(pts[idx][1])
        pulse_r = int(28 + 14 * math.sin(t * 7.0))
        draw.ellipse([mx - pulse_r, my - pulse_r, mx + pulse_r, my + pulse_r], outline=(*accent2, 170), width=4)
        draw.ellipse([mx - 18, my - 18, mx + 18, my + 18], fill=(255, 255, 255, 255), outline=ac, width=5)

        km_val = round((0.5 + scene_prog * 2.5) * 2) / 2.0
        lbl = txt_cache.render(f"ពូសុខកំពុងដើរ... {km_val:.1f} km", 680, 44, 3, "#E2E8F0", "#0F172A")
        base_img.alpha_composite(lbl, (cx - lbl.width // 2, cy + 135))

    elif visual_type == "question_card":
        # Animated 3D speech bubble + bouncing "?" icon
        bob = int(math.sin(t * 5.0) * 12)
        draw.rounded_rectangle(
            [cx - 180, cy - 120 + bob, cx + 180, cy + 75 + bob],
            radius=40,
            fill=(*accent, 210),
            outline=(255, 255, 255, 230),
            width=4,
        )
        # Bubble tail
        draw.polygon([(cx - 40, cy + 72 + bob), (cx - 15, cy + 118 + bob), (cx + 20, cy + 72 + bob)], fill=(*accent, 210))
        q = txt_cache.render("នៅឆ្ងាយទៀតអត់?", 560, 46, 3, "#FFFFFF", "#0F172A")
        base_img.alpha_composite(q, (cx - q.width // 2, cy - 45 + bob))
        sub = txt_cache.render("ពូសុខ ➔ អាម៉ៅ", 560, 38, 3, "#FACC15", "#0F172A")
        base_img.alpha_composite(sub, (cx - sub.width // 2, cy + 145))

    elif visual_type == "chet_neng_badge":
        # Glowing green/gold "ជិតហ្នឹងទេពូ!" approval badge + pointing arrow rays
        pop = ease_out_back(min(1.0, local_t / 0.45))
        r = int(115 * (0.9 + 0.1 * pop))
        for a_deg in range(0, 360, 30):
            ang = math.radians(a_deg + t * 28)
            x0 = cx + math.cos(ang) * (r + 18)
            y0 = cy - 10 + math.sin(ang) * (r + 18)
            x1 = cx + math.cos(ang) * (r + 48)
            y1 = cy - 10 + math.sin(ang) * (r + 48)
            draw.line([(x0, y0), (x1, y1)], fill=(*accent2, 180), width=5)
        draw.ellipse([cx - r, cy - 10 - r, cx + r, cy - 10 + r], fill=(*accent, 225), outline=(255, 255, 255, 240), width=5)
        # Forward arrow inside circle
        draw.line([(cx - 48, cy - 10), (cx + 42, cy - 10)], fill=(255, 255, 255, 255), width=14)
        draw.polygon([(cx + 58, cy - 10), (cx + 18, cy - 46), (cx + 18, cy + 26)], fill=(255, 255, 255, 255))
        lbl = txt_cache.render("« ជិតហ្នឹងទេពូ! មួយភ្លែតដល់ »", 720, 44, 3, "#4ADE80", "#052E16")
        base_img.alpha_composite(lbl, (cx - lbl.width // 2, cy + 145))

    elif visual_type == "sunset_progress":
        # Animated descending sun + spinning clock + 3-milestone walk progress bar
        sun_y = int(cy - 95 + scene_prog * 115)
        sun_r = 56
        draw.ellipse([cx - sun_r - 22, sun_y - sun_r - 22, cx + sun_r + 22, sun_y + sun_r + 22], fill=(251, 146, 60, 75))
        draw.ellipse([cx - sun_r, sun_y - sun_r, cx + sun_r, sun_y + sun_r], fill=(250, 204, 21, 245))
        # Horizon line
        draw.line([(cx - 290, cy + 40), (cx + 290, cy + 40)], fill=(245, 158, 11, 200), width=4)
        # Progress bar
        bx0, bx1, by = cx - 260, cx + 260, cy + 90
        draw.rounded_rectangle([bx0, by - 14, bx1, by + 14], radius=14, fill=(30, 41, 59, 240), outline=(245, 158, 11, 180), width=3)
        fill_x = int(bx0 + (bx1 - bx0) * max(0.08, scene_prog))
        draw.rounded_rectangle([bx0 + 3, by - 11, fill_x, by + 11], radius=11, fill=(245, 158, 11, 255))
        # 3 milestone dots (ស្រែ, ស្រះឈូក, រទេះគោ)
        for m_i, frac in enumerate((0.25, 0.55, 0.85)):
            mx = int(bx0 + (bx1 - bx0) * frac)
            passed = scene_prog >= frac
            col = (250, 204, 21, 255) if passed else (100, 116, 139, 220)
            draw.ellipse([mx - 14, by - 14, mx + 14, by + 14], fill=col, outline=(255, 255, 255, 240), width=3)
        step_half = int(scene_prog * 8)
        hh = 14 + (step_half // 2)
        mm = 30 if (step_half % 2) else 0
        lbl = txt_cache.render(f"ដើរផុតស្រែ ➔ ស្រះឈូក ➔ រទេះគោ ({hh:02d}:{mm:02d})", 720, 38, 3, "#FDE68A", "#1C1917")
        base_img.alpha_composite(lbl, (cx - lbl.width // 2, cy + 140))

    elif visual_type == "remork_speed":
        # High-speed Remork silhouette + glowing speed lines + red alert badge
        shift = int(((t * 420) % 520) - 260)
        for k in range(5):
            ly = cy - 85 + k * 42
            lx = cx - 260 + ((int(t * 700) + k * 110) % 420)
            draw.line([(lx, ly), (lx + 95, ly)], fill=(250, 204, 21, 160), width=5)
        # Stylized Remork body
        rx = cx + int(math.sin(t * 8.0) * 18)
        ry = cy - 15 + int(math.sin(t * 18.0) * 4)
        draw.rounded_rectangle([rx - 130, ry - 60, rx + 70, ry + 35], radius=18, fill=(15, 118, 110, 240), outline=(255, 255, 255, 230), width=4)
        draw.rounded_rectangle([rx + 60, ry - 25, rx + 130, ry + 35], radius=14, fill=(239, 68, 68, 240), outline=(255, 255, 255, 230), width=4)
        # Wheels
        for wx in (rx - 85, rx + 25, rx + 105):
            draw.ellipse([wx - 24, ry + 18, wx + 24, ry + 66], fill=(15, 23, 42, 255), outline=(250, 204, 21, 255), width=5)
        # Headlight beam
        draw.polygon([(rx + 130, ry), (rx + 250, ry - 45), (rx + 250, ry + 45)], fill=(250, 204, 21, 80))
        lbl = txt_cache.render("អាម៉ៅជិះរ៉ឺម៉ក់កាត់មុខ!!", 700, 48, 3, "#FCA5A5", "#450A0A")
        base_img.alpha_composite(lbl, (cx - lbl.width // 2, cy + 135))

    elif visual_type == "vs_twist":
        # Split VS comparison card: Remork (5 min) VS Walking (8:00 PM)
        # Left card (Remork)
        draw.rounded_rectangle([cx - 310, cy - 115, cx - 20, cy + 95], radius=24, fill=(15, 118, 110, 175), outline=(45, 212, 191, 240), width=3)
        # Right card (Walk)
        draw.rounded_rectangle([cx + 20, cy - 115, cx + 310, cy + 95], radius=24, fill=(185, 28, 28, 175), outline=(248, 113, 113, 240), width=3)
        # VS badge in center
        draw.ellipse([cx - 38, cy - 48, cx + 38, cy + 28], fill=(250, 204, 21, 255), outline=(15, 23, 42, 255), width=4)
        vs_t = txt_cache.render("VS", 100, 32, 2, "#0F172A", "#FACC15")
        base_img.alpha_composite(vs_t, (cx - vs_t.width // 2, cy - 10 - vs_t.height // 2))

        l_txt = txt_cache.render("ជិះរ៉ឺម៉ក់\nជិតហ្នឹង!", 260, 40, 3, "#FFFFFF", "#042F2E")
        r_txt = txt_cache.render("ដើរជើង\nម៉ោង ៨ យប់!", 260, 40, 3, "#FEF08A", "#450A0A")
        base_img.alpha_composite(l_txt, (cx - 165 - l_txt.width // 2, cy - 10 - l_txt.height // 2))
        base_img.alpha_composite(r_txt, (cx + 165 - r_txt.width // 2, cy - 10 - r_txt.height // 2))

        sub = txt_cache.render("ជិតហ្នឹងសម្រាប់អ្នកជិះរ៉ឺម៉ក់តើ!", 720, 40, 3, "#E9D5FF", "#1E1B4B")
        base_img.alpha_composite(sub, (cx - sub.width // 2, cy + 140))

    else:  # comment_cta
        # Night moon + glowing COMMENT CTA button with animated click ring
        draw.ellipse([cx - 58, cy - 125, cx + 58, cy - 9], fill=(250, 204, 21, 240))
        draw.ellipse([cx - 32, cy - 135, cx + 78, cy - 25], fill=(15, 22, 38, 255))
        # Glowing CTA button
        btn_scale = 1.0 + 0.05 * math.sin(t * 7.0)
        bw, bh = int(460 * btn_scale), int(96 * btn_scale)
        draw.rounded_rectangle(
            [cx - bw // 2, cy + 25, cx + bw // 2, cy + 25 + bh],
            radius=28,
            fill=(250, 204, 21, 250),
            outline=(255, 255, 255, 255),
            width=4,
        )
        cta = txt_cache.render("ខំមិន «ជិតហ្នឹង» ប្រាប់គ្នាផង!", 540, 38, 2, "#0F172A", "#FACC15")
        base_img.alpha_composite(cta, (cx - cta.width // 2, cy + 25 + (bh - cta.height) // 2))


def render_native_hyperframes(
    project_dir: Path,
    audio_path: Path,
    timings_path: Path,
    style_path: Path,
    out_path: Path,
    width: int,
    height: int,
    fps: int,
    duration: float,
) -> int:
    from PIL import Image, ImageDraw

    script_dir = Path(__file__).resolve().parent
    fonts_dir = find_studio_fonts_dir(project_dir)
    raw_caps, timing_scenes = load_timings_full(timings_path)
    cues = normalize_cues(raw_caps)
    storyboard = load_storyboard(project_dir)
    scenes = storyboard.get("scenes") or timing_scenes or [
        {"id": "hook", "startSec": 0.0, "endSec": duration}
    ]
    badge_brand = storyboard.get("badge", "ភូមិសប្បាយ")

    total_frames = max(1, int(math.ceil(duration * fps)))
    rms_list = compute_audio_rms(audio_path, fps, total_frames)

    with tempfile.TemporaryDirectory(prefix="hf_native_") as tmpdir:
        txt_cache = TextCache(script_dir, fonts_dir, Path(tmpdir))

        # Precompute radial backgrounds per scene palette
        bg_cache: dict[str, Any] = {}
        for sid, pal in SCENE_PALETTES.items():
            bg_cache[sid] = make_radial_bg(width, height, pal["bg"], pal["glow"])

        # Pre-render optional header brand tag (OFF by default unless storyboard.signature is set)
        sig_txt = str(storyboard.get("signature") or "").strip()
        brand_img = txt_cache.render(sig_txt, 700, 30, 3, "#CBD5E1", "#020617") if sig_txt else None

        # Stream raw RGBA frames directly into FFmpeg (zero disk bloat!)
        out_path.parent.mkdir(parents=True, exist_ok=True)
        ffmpeg_cmd = [
            "ffmpeg",
            "-nostdin",
            "-y",
            "-f",
            "rawvideo",
            "-vcodec",
            "rawvideo",
            "-pix_fmt",
            "rgba",
            "-s",
            f"{width}x{height}",
            "-r",
            str(fps),
            "-i",
            "-",
        ]
        if audio_path.is_file():
            exact_dur = total_frames / float(fps)
            ffmpeg_cmd += [
                "-i", str(audio_path),
                "-map", "0:v:0", "-map", "1:a:0",
                "-af", f"apad=whole_dur={exact_dur:.6f}",
                "-c:a", "aac", "-b:a", "192k",
            ]
        ffmpeg_cmd += [
            "-c:v",
            "libx264",
            "-preset",
            "medium",
            "-crf",
            "18",
            "-pix_fmt",
            "yuv420p",
            "-movflags",
            "+faststart",
            str(out_path),
        ]

        print(f"[hyperframes-native] Rendering {total_frames} frames ({width}x{height} @ {fps}fps, {duration:.2f}s)...")
        proc = subprocess.Popen(ffmpeg_cmd, stdin=subprocess.PIPE, stderr=subprocess.PIPE)
        assert proc.stdin is not None

        cx = width // 2
        card_w = int(width * 0.82)
        card_h = int(height * 0.37) if height > width else int(height * 0.54)
        card_cy = int(height * 0.43) if height > width else int(height * 0.46)
        ring_cy = card_cy + card_h // 2 + 65
        cap_cy = 1410 if height > width else int(height * 0.84)

        for fi in range(total_frames):
            t = fi / fps
            rms = rms_list[fi] if fi < len(rms_list) else 0.2

            # Find active scene
            scene = scenes[0]
            for sc in scenes:
                if t >= float(sc.get("startSec", 0.0)):
                    scene = sc
            sid = str(scene.get("id", "hook"))
            pal = SCENE_PALETTES.get(sid, SCENE_PALETTES["hook"])
            sc_start = float(scene.get("startSec", 0.0))
            sc_end = max(sc_start + 0.1, float(scene.get("endSec", duration)))
            local_t = max(0.0, t - sc_start)
            scene_prog = max(0.0, min(1.0, local_t / (sc_end - sc_start)))

            # Start from cached radial spotlight background
            frame = bg_cache.get(sid, bg_cache["hook"]).copy()
            draw = ImageDraw.Draw(frame, "RGBA")

            accent = pal["accent"]
            accent2 = pal["accent2"]

            # Orbiting background sparks (deterministic, zero randomness)
            for p in range(18):
                ang = p * 2.399 + t * (0.35 + (p % 4) * 0.12)
                rad_x = 180 + (p * 37) % 360
                rad_y = 240 + (p * 53) % 520
                px = int(cx + math.cos(ang) * rad_x)
                py = int(card_cy + math.sin(ang) * rad_y)
                pr = 3 + (p % 3)
                pa = int(70 + 110 * (0.5 + 0.5 * math.sin(t * 3.0 + p)))
                pcol = accent2 if p % 3 == 0 else accent
                draw.ellipse([px - pr, py - pr, px + pr, py + pr], fill=(*pcol, pa))

            # Glowing 3D perspective floor ring (audio-RMS reactive)
            ring_scale = 1.0 + 0.09 * rms + 0.03 * math.sin(t * 3.5)
            rx = int(340 * ring_scale)
            ry = int(88 * ring_scale)
            draw.ellipse([cx - rx - 14, ring_cy - ry - 10, cx + rx + 14, ring_cy + ry + 10], outline=(*accent, 65), width=14)
            draw.ellipse([cx - rx, ring_cy - ry, cx + rx, ring_cy + ry], outline=(*accent, 210), width=5)
            draw.ellipse([cx - int(rx * 0.72), ring_cy - int(ry * 0.72), cx + int(rx * 0.72), ring_cy + int(ry * 0.72)], outline=(*accent2, 130), width=3)

            # Scene transition shockwave ring burst (first 0.55s of each scene)
            if local_t < 0.55:
                bp = ease_out_cubic(local_t / 0.55)
                br = int(120 + bp * 420)
                ba = int((1.0 - bp) * 200)
                draw.ellipse([cx - br, card_cy - br, cx + br, card_cy + br], outline=(*accent2, ba), width=6)

            # Floating glossy 3D-beveled dark glass story card
            pop = ease_out_back(min(1.0, local_t / 0.42))
            float_y = int(math.sin(t * 2.4) * 10)
            cw = int(card_w * (0.90 + 0.10 * pop))
            ch = int(card_h * (0.90 + 0.10 * pop))
            x0, y0 = cx - cw // 2, card_cy + float_y - ch // 2
            x1, y1 = x0 + cw, y0 + ch

            # Soft drop shadow + outer neon edge glow
            draw.rounded_rectangle([x0 - 8, y0 + 18, x1 + 8, y1 + 30], radius=44, fill=(0, 0, 0, 145))
            draw.rounded_rectangle([x0 - 4, y0 - 4, x1 + 4, y1 + 4], radius=40, outline=(*accent, 110), width=6)
            # Card body
            draw.rounded_rectangle(
                [x0, y0, x1, y1],
                radius=36,
                fill=(13, 19, 34, 235),
                outline=(255, 255, 255, 45),
                width=2,
            )
            # Top glossy glass highlight strip
            draw.rounded_rectangle([x0 + 24, y0 + 10, x1 - 24, y0 + 20], radius=5, fill=(255, 255, 255, 38))

            # Scene beat pill at top of card
            badge_img = txt_cache.render(pal["badge"], 640, 30, 2, "#FFFFFF", "#0F172A")
            pw = badge_img.width + 44
            ph = badge_img.height + 14
            px0, py0 = cx - pw // 2, y0 + 28
            draw.rounded_rectangle([px0, py0, px0 + pw, py0 + ph], radius=999, fill=(*accent, 235), outline=(255, 255, 255, 160), width=2)
            frame.alpha_composite(badge_img, (cx - badge_img.width // 2, py0 + 7))

            # Animated scene story graphic inside card
            draw_scene_visual(
                draw=draw,
                visual_type=pal["visual"],
                cx=cx,
                cy=card_cy + float_y + 20,
                card_w=cw,
                card_h=ch,
                local_t=local_t,
                scene_prog=scene_prog,
                t=t,
                accent=accent,
                accent2=accent2,
                rms=rms,
                txt_cache=txt_cache,
                base_img=frame,
            )

            # Audio-reactive waveform equalizer strip below card
            wf_y = ring_cy + 10
            num_bars = 21
            bar_gap = 18
            start_bx = cx - ((num_bars - 1) * bar_gap) // 2
            for bi in range(num_bars):
                dist_c = abs(bi - num_bars // 2) / (num_bars / 2.0)
                wave_mod = 0.35 + 0.65 * abs(math.sin(t * 9.0 + bi * 0.65))
                bh = int(10 + (1.0 - dist_c * 0.65) * 46 * (0.2 + 0.8 * rms) * wave_mod)
                bx = start_bx + bi * bar_gap
                bcol = accent2 if bi % 4 == 0 else accent
                draw.rounded_rectangle([bx - 4, wf_y - bh // 2, bx + 4, wf_y + bh // 2], radius=4, fill=(*bcol, 210))

            # Optional brand watermark safely inside top zone (OFF by default)
            if brand_img is not None:
                frame.alpha_composite(brand_img, (cx - brand_img.width // 2, 165))

            # Active Khmer caption with @theromanknox selection-box + 4 corner handles
            active_cue = None
            for c in cues:
                if c["start"] <= t <= c["end"] + 0.08:
                    active_cue = c
                    break
            if active_cue:
                c_pop = ease_out_back(min(1.0, max(0.0, t - active_cue["start"]) / 0.24))
                cap_img = txt_cache.render(active_cue["text"], 840, 48, 4, "#FFFFFF", "#020617")
                draw_selection_box_caption(frame, cap_img, cx, cap_cy, accent, c_pop)

            proc.stdin.write(frame.tobytes())
            if (fi + 1) % 300 == 0 or fi + 1 == total_frames:
                print(f"  [hyperframes-native] {fi + 1}/{total_frames} frames ({(fi + 1) * 100 // total_frames}%)")

        proc.stdin.close()
        stderr = proc.stderr.read().decode("utf-8", errors="replace") if proc.stderr else ""
        ret = proc.wait()
        if ret != 0:
            print(f"[hyperframes-native] FFmpeg failed:\n{stderr[-800:]}", file=sys.stderr)
            return ret

    print(f"[hyperframes-native] Saved -> {out_path}")
    return 0


def mux_audio(video_in: Path, audio_in: Path, output_mp4: Path, fps: int) -> None:
    if not shutil.which("ffmpeg"):
        raise RuntimeError("ffmpeg not found in PATH.")
    output_mp4.parent.mkdir(parents=True, exist_ok=True)
    cmd = [
        "ffmpeg", "-nostdin", "-y",
        "-i", str(video_in), "-i", str(audio_in),
        "-map", "0:v:0", "-map", "1:a:0",
        "-c:v", "libx264", "-preset", "medium", "-crf", "18",
        "-pix_fmt", "yuv420p", "-r", str(fps),
        "-c:a", "aac", "-b:a", "192k", "-movflags", "+faststart", "-shortest",
        str(output_mp4),
    ]
    res = subprocess.run(cmd, capture_output=True, text=True)
    if res.returncode != 0:
        raise RuntimeError(f"FFmpeg mux failed:\n{res.stderr[-800:]}")


def main() -> int:
    parser = argparse.ArgumentParser(
        description="Scaffold & render deterministic HyperFrames HTML/CSS/SVG/GSAP or native dark-glow Khmer videos."
    )
    parser.add_argument("--project", default=".", help="Project root directory")
    parser.add_argument("--html", default="hyperframes/index.html", help="HyperFrames HTML entry relative to project")
    parser.add_argument("--audio", default="assets/audio/voice.wav", help="Mastered voiceover/mix audio path")
    parser.add_argument("--timings", default="timings.json", help="Audio-verified timings.json path")
    parser.add_argument("--style-dna", default="assets/style_dna.json", help="Optional reference-reel style_dna.json")
    parser.add_argument("--out", default="output/video.mp4", help="Final output MP4 path")
    parser.add_argument("--aspect", choices=["9:16", "16:9", "1:1"], default="9:16")
    parser.add_argument("--engine", choices=["auto", "chromium", "native"], default="auto")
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
    raw_caps, _ = load_timings_full(timings_path)
    cues = normalize_cues(raw_caps)

    if args.scaffold or not html_path.is_file():
        scaffold_project(project_dir, html_path, width, height, args.fps, duration, dna, cues)
        print(f"[hyperframes] Scaffolded {html_path} ({width}x{height} @ {args.fps}fps, {duration:.2f}s)")
        if args.scaffold:
            return 0

    if args.engine == "native":
        return render_native_hyperframes(
            project_dir, audio_path, timings_path, style_path, out_path, width, height, args.fps, duration
        )

    hf_bin = shutil.which("hyperframes")
    npx_bin = shutil.which("npx")
    if hf_bin or npx_bin:
        raw_video = project_dir / "cache" / "hyperframes_silent.mp4"
        raw_video.parent.mkdir(parents=True, exist_ok=True)
        cmd = [hf_bin] if hf_bin else [npx_bin, "--yes", "hyperframes"]
        cmd += [
            "render", str(html_path),
            "--output", str(raw_video),
            "--width", str(width),
            "--height", str(height),
            "--fps", str(args.fps),
            "--duration", f"{duration:.3f}",
        ]
        res = subprocess.run(cmd, cwd=str(project_dir), capture_output=True, text=True)
        if res.returncode == 0 and raw_video.is_file():
            if audio_path.is_file():
                mux_audio(raw_video, audio_path, out_path, args.fps)
            else:
                out_path.parent.mkdir(parents=True, exist_ok=True)
                shutil.copy2(raw_video, out_path)
            print(f"[hyperframes] Rendered via Chromium -> {out_path}")
            return 0
        if args.engine == "chromium":
            print(f"[hyperframes] Chromium render failed:\n{(res.stderr or res.stdout)[-1000:]}", file=sys.stderr)
            return res.returncode or 1
        print("[hyperframes] Chromium unavailable/sandbox-blocked -> falling back to native dark-glow engine...")

    return render_native_hyperframes(
        project_dir, audio_path, timings_path, style_path, out_path, width, height, args.fps, duration
    )


if __name__ == "__main__":
    raise SystemExit(main())
