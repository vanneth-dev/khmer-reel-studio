#!/usr/bin/env python3
"""Zero-Chromium Real 2.5D Articulated Puppet & Parallax World Animator.

Reads the exact same storyboard.json + timings.json + voice.wav used by
render_cartoon3d.py (Remotion/Three.js) and renders true 30fps character animation:
  - Multi-layer 2.5D Cambodian village / night market parallax world
  - Swaying sugar palms, drifting clouds, evening lanterns, fireflies, dust puffs
  - Articulated 2D puppet characters (walking legs, hip bob, breathing, 2-segment
    gesturing arms for every pose, blinking eyes, expression swaps, and real
    Khmer lip-sync driven by timings.json + voice.wav RMS energy)
  - HarfBuzz-shaped Kantumruy Pro Bold Khmer captions & top-left series badge
"""

import argparse
import json
import math
import os
import shutil
import subprocess
import sys
import tempfile
import wave
from pathlib import Path

import numpy as np
from PIL import Image, ImageDraw, ImageFont


def hex_to_rgb(h: str, fallback=(120, 120, 120)) -> tuple[int, int, int]:
    s = (h or "").strip().lstrip("#")
    if len(s) == 6:
        try:
            return (int(s[0:2], 16), int(s[2:4], 16), int(s[4:6], 16))
        except ValueError:
            pass
    return fallback


def shade(rgb: tuple[int, int, int], factor: float) -> tuple[int, int, int]:
    return (
        max(0, min(255, int(rgb[0] * factor))),
        max(0, min(255, int(rgb[1] * factor))),
        max(0, min(255, int(rgb[2] * factor))),
    )


def lerp(a: float, b: float, t: float) -> float:
    return a + (b - a) * t


def smoothstep(t: float) -> float:
    t = max(0.0, min(1.0, t))
    return t * t * (3.0 - 2.0 * t)


def find_fonts() -> tuple[str | None, str | None]:
    here = Path(__file__).resolve()
    kh_candidates = []
    en_candidates = []
    for p in here.parents:
        vt = p / ".video-template" / "fonts"
        if vt.is_dir():
            kh_candidates.append(vt / "KantumruyPro-Bold.ttf")
            en_candidates.append(vt / "Inter-Variable.ttf")
    kh_candidates.extend([
        Path("/Users/vannethtak/Development/khmer-reel-studio/.video-template/fonts/KantumruyPro-Bold.ttf"),
        Path("/System/Library/Fonts/Supplemental/Khmer Sangam MN.ttf"),
        Path("/usr/share/fonts/truetype/noto/NotoSansKhmer-Bold.ttf"),
    ])
    en_candidates.extend([
        Path("/Users/vannethtak/Development/khmer-reel-studio/.video-template/fonts/Inter-Variable.ttf"),
        Path("/usr/share/fonts/opentype/inter/Inter-Bold.otf"),
        Path("/System/Library/Fonts/Helvetica.ttc"),
        Path("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf"),
    ])
    kh = next((str(p) for p in kh_candidates if p.exists()), None)
    en = next((str(p) for p in en_candidates if p.exists()), None)
    return kh, en


def load_font(path: str | None, size: int):
    if not path:
        return ImageFont.load_default()
    try:
        return ImageFont.truetype(path, size, layout_engine=ImageFont.Layout.RAQM)
    except Exception:
        return ImageFont.truetype(path, size)


def compute_audio_rms_per_frame(audio_path: str | None, fps: int, total_frames: int) -> np.ndarray:
    if not audio_path or not Path(audio_path).exists():
        return np.zeros(total_frames, dtype=np.float32)
    ffmpeg = shutil.which("ffmpeg")
    if not ffmpeg:
        return np.zeros(total_frames, dtype=np.float32)
    with tempfile.NamedTemporaryFile(suffix=".wav", delete=True) as tmp:
        subprocess.run(
            [ffmpeg, "-y", "-v", "error", "-i", audio_path, "-ac", "1", "-ar", "16000", "-sample_fmt", "s16", tmp.name],
            check=True,
        )
        with wave.open(tmp.name, "rb") as wf:
            samples = np.frombuffer(wf.readframes(wf.getnframes()), dtype=np.int16).astype(np.float32) / 32768.0
    spf = 16000.0 / fps
    rms = np.zeros(total_frames, dtype=np.float32)
    for f in range(total_frames):
        s0 = int(f * spf)
        s1 = min(len(samples), int((f + 1) * spf))
        if s1 > s0:
            rms[f] = float(np.sqrt(np.mean(samples[s0:s1] ** 2) + 1e-12))
    p95 = float(np.percentile(rms, 95)) if len(rms) else 1.0
    return np.clip(rms / max(p95, 1e-4), 0.0, 1.0)


def draw_sky_gradient(draw: ImageDraw.ImageDraw, w: int, h: int, top_col, mid_col, bot_col, horizon_y: int):
    for y in range(0, horizon_y, 2):
        t = y / max(1, horizon_y)
        if t < 0.55:
            u = t / 0.55
            col = tuple(int(lerp(top_col[i], mid_col[i], u)) for i in range(3))
        else:
            u = (t - 0.55) / 0.45
            col = tuple(int(lerp(mid_col[i], bot_col[i], u)) for i in range(3))
        draw.rectangle([0, y, w, y + 2], fill=col)


def draw_sugar_palm(draw: ImageDraw.ImageDraw, x: float, base_y: float, height: float, sway: float, is_night: bool, scale: float = 1.0):
    trunk_col = (58, 44, 34) if is_night else (112, 82, 56)
    trunk_hi = shade(trunk_col, 1.2)
    frond_col = (28, 62, 42) if is_night else (62, 118, 52)
    frond_hi = (42, 84, 54) if is_night else (96, 152, 64)

    segs = 9
    pts = []
    for i in range(segs + 1):
        u = i / segs
        px = x + sway * (u ** 1.7) * 28 * scale + math.sin(u * 2.2) * 8 * scale
        py = base_y - u * height
        pts.append((px, py))

    for i in range(segs):
        u = i / segs
        w_bot = max(4, (18 - u * 10) * scale)
        w_top = max(3, (18 - (u + 1 / segs) * 10) * scale)
        x0, y0 = pts[i]
        x1, y1 = pts[i + 1]
        poly = [
            (x0 - w_bot / 2, y0),
            (x0 + w_bot / 2, y0),
            (x1 + w_top / 2, y1),
            (x1 - w_top / 2, y1),
        ]
        draw.polygon(poly, fill=trunk_col if i % 2 == 0 else trunk_hi, outline=(32, 24, 18))

    cx, cy = pts[-1]
    # Sugar palm fruit cluster
    fruit_col = (44, 32, 20) if is_night else (92, 64, 34)
    for dx, dy in [(-12, 10), (0, 14), (12, 10), (-6, 20), (6, 20)]:
        r = 8 * scale
        draw.ellipse([cx + dx * scale - r, cy + dy * scale - r, cx + dx * scale + r, cy + dy * scale + r], fill=fruit_col, outline=(25, 18, 12))

    # Fan-shaped palm fronds swaying smoothly
    angles = [-2.55, -2.15, -1.75, -1.35, -0.95, -0.55, -0.15, 0.25, 0.65, 2.85]
    for idx, ang in enumerate(angles):
        a = ang + sway * 0.12 * math.sin(idx + 1.3)
        flen = (88 + (idx % 3) * 14) * scale
        tip_x = cx + math.cos(a) * flen
        tip_y = cy + math.sin(a) * flen + 18 * scale
        mid_x = cx + math.cos(a) * (flen * 0.55)
        mid_y = cy + math.sin(a) * (flen * 0.55) - 10 * scale
        perp_x = -math.sin(a) * 18 * scale
        perp_y = math.cos(a) * 18 * scale
        poly = [
            (cx, cy),
            (mid_x + perp_x, mid_y + perp_y),
            (tip_x, tip_y),
            (mid_x - perp_x, mid_y - perp_y),
        ]
        draw.polygon(poly, fill=frond_col if idx % 2 == 0 else frond_hi, outline=(22, 42, 26))


def draw_stilt_house(draw: ImageDraw.ImageDraw, x: float, ground_y: float, scale: float, is_night: bool, t: float):
    wood = (76, 56, 40) if is_night else (142, 102, 68)
    wood_dark = shade(wood, 0.72)
    roof = (118, 52, 34) if is_night else (196, 88, 46)
    roof_dark = shade(roof, 0.78)
    outline = (36, 24, 18)

    bw = 210 * scale
    bh = 105 * scale
    stilt_h = 85 * scale
    floor_y = ground_y - stilt_h

    # Stilts
    for sx in [-0.42, -0.14, 0.14, 0.42]:
        px = x + sx * bw
        draw.rectangle([px - 6 * scale, floor_y, px + 6 * scale, ground_y], fill=wood_dark, outline=outline)

    # House body
    draw.rectangle([x - bw / 2, floor_y - bh, x + bw / 2, floor_y], fill=wood, outline=outline, width=2)
    # Horizontal planks
    for py in range(1, 5):
        ly = floor_y - bh + py * (bh / 5)
        draw.line([(x - bw / 2, ly), (x + bw / 2, ly)], fill=wood_dark, width=2)

    # Window + warm lantern glow at night/golden hour
    wx0, wy0 = x - 26 * scale, floor_y - bh * 0.72
    wx1, wy1 = x + 26 * scale, floor_y - bh * 0.25
    win_col = (255, 206, 92) if is_night else (74, 52, 38)
    draw.rectangle([wx0, wy0, wx1, wy1], fill=win_col, outline=outline, width=2)
    if is_night:
        # Hanging lantern glow
        lx, ly = x + bw * 0.34, floor_y - bh * 0.35
        pulse = 1.0 + 0.08 * math.sin(t * 5.0 + x)
        r_glow = 26 * scale * pulse
        draw.ellipse([lx - r_glow, ly - r_glow, lx + r_glow, ly + r_glow], fill=(255, 190, 60, 75))
        draw.ellipse([lx - 7 * scale, ly - 9 * scale, lx + 7 * scale, ly + 9 * scale], fill=(255, 232, 140), outline=outline)

    # Traditional Khmer pitched clay-tile roof
    roof_poly = [
        (x - bw * 0.62, floor_y - bh + 8 * scale),
        (x - bw * 0.42, floor_y - bh - 76 * scale),
        (x + bw * 0.42, floor_y - bh - 76 * scale),
        (x + bw * 0.62, floor_y - bh + 8 * scale),
    ]
    draw.polygon(roof_poly, fill=roof, outline=outline)
    draw.line([(x - bw * 0.42, floor_y - bh - 76 * scale), (x + bw * 0.42, floor_y - bh - 76 * scale)], fill=roof_dark, width=4)

    # Wooden ladder
    lad_x = x - bw * 0.32
    draw.line([(lad_x, floor_y), (lad_x - 28 * scale, ground_y)], fill=wood_dark, width=max(2, int(4 * scale)))
    draw.line([(lad_x + 22 * scale, floor_y), (lad_x - 6 * scale, ground_y)], fill=wood_dark, width=max(2, int(4 * scale)))
    for step in range(1, 5):
        u = step / 5
        rx0 = lerp(lad_x, lad_x - 28 * scale, u)
        ry = lerp(floor_y, ground_y, u)
        draw.line([(rx0, ry), (rx0 + 22 * scale, ry)], fill=wood, width=max(2, int(3 * scale)))


def draw_ox_cart(draw: ImageDraw.ImageDraw, x: float, y: float, scale: float, is_night: bool):
    wood = (74, 52, 36) if is_night else (138, 96, 58)
    outline = (30, 20, 14)
    # Bed
    draw.rectangle([x - 75 * scale, y - 55 * scale, x + 75 * scale, y - 22 * scale], fill=wood, outline=outline, width=2)
    # Side rails
    for rx in range(-60, 65, 24):
        draw.line([(x + rx * scale, y - 82 * scale), (x + rx * scale, y - 55 * scale)], fill=wood, width=max(2, int(4 * scale)))
    draw.line([(x - 70 * scale, y - 82 * scale), (x + 70 * scale, y - 82 * scale)], fill=wood, width=max(2, int(5 * scale)))
    # Shafts
    draw.line([(x - 75 * scale, y - 34 * scale), (x - 145 * scale, y - 10 * scale)], fill=wood, width=max(2, int(5 * scale)))
    # Big wooden spoked wheel
    wx, wy, r = x + 10 * scale, y - 28 * scale, 34 * scale
    draw.ellipse([wx - r, wy - r, wx + r, wy + r], outline=outline, width=max(3, int(6 * scale)))
    draw.ellipse([wx - r + 3, wy - r + 3, wx + r - 3, wy + r - 3], outline=wood, width=max(2, int(4 * scale)))
    for k in range(8):
        a = k * math.pi / 4
        draw.line([(wx, wy), (wx + math.cos(a) * r, wy + math.sin(a) * r)], fill=wood, width=max(2, int(3 * scale)))


def draw_remork(draw: ImageDraw.ImageDraw, x: float, y: float, scale: float, wheel_angle: float, color_hex: str, is_night: bool, t: float, moving: bool):
    body_col = hex_to_rgb(color_hex, (15, 118, 110))
    if is_night:
        body_col = shade(body_col, 0.72)
    body_dark = shade(body_col, 0.72)
    outline = (22, 24, 28)
    bounce = math.sin(t * 22.0) * 3.5 * scale if moving else math.sin(t * 3.0) * 1.0 * scale
    yy = y + bounce

    # Shadow
    draw.ellipse([x - 155 * scale, y + 6 * scale, x + 165 * scale, y + 36 * scale], fill=(0, 0, 0, 85))

    # Trailer carriage (right)
    draw.rounded_rectangle([x - 10 * scale, yy - 95 * scale, x + 145 * scale, yy - 25 * scale], radius=12, fill=body_col, outline=outline, width=3)
    # Seat cushions
    draw.rounded_rectangle([x + 15 * scale, yy - 122 * scale, x + 125 * scale, yy - 85 * scale], radius=8, fill=(138, 88, 52), outline=outline, width=2)
    # Canopy poles + curved roof
    for px in [x + 2 * scale, x + 135 * scale]:
        draw.line([(px, yy - 95 * scale), (px, yy - 210 * scale)], fill=(45, 52, 58), width=max(3, int(5 * scale)))
    draw.chord([x - 14 * scale, yy - 238 * scale, x + 156 * scale, yy - 178 * scale], start=180, end=360, fill=body_dark, outline=outline, width=3)

    # Moto front (left)
    draw.polygon([
        (x - 120 * scale, yy - 35 * scale),
        (x - 95 * scale, yy - 128 * scale),
        (x - 55 * scale, yy - 128 * scale),
        (x - 25 * scale, yy - 45 * scale),
    ], fill=body_col, outline=outline)
    # Headlight
    hl_col = (255, 245, 180) if is_night else (235, 240, 245)
    draw.rounded_rectangle([x - 110 * scale, yy - 124 * scale, x - 78 * scale, yy - 102 * scale], radius=5, fill=hl_col, outline=outline, width=2)
    if is_night:
        draw.polygon([
            (x - 110 * scale, yy - 118 * scale),
            (x - 290 * scale, yy - 165 * scale),
            (x - 290 * scale, yy - 55 * scale),
            (x - 110 * scale, yy - 105 * scale),
        ], fill=(255, 238, 150, 55))

    # Handlebars
    draw.line([(x - 82 * scale, yy - 128 * scale), (x - 58 * scale, yy - 152 * scale)], fill=outline, width=max(3, int(5 * scale)))

    # Wheels with spinning spokes
    for wx in [x - 98 * scale, x + 98 * scale]:
        wy = yy - 16 * scale
        r = 34 * scale
        draw.ellipse([wx - r, wy - r, wx + r, wy + r], fill=(38, 40, 44), outline=outline, width=3)
        draw.ellipse([wx - r * 0.65, wy - r * 0.65, wx + r * 0.65, wy + r * 0.65], fill=(175, 182, 190), outline=outline, width=2)
        for k in range(6):
            a = wheel_angle + k * math.pi / 3
            draw.line([(wx, wy), (wx + math.cos(a) * r * 0.62, wy + math.sin(a) * r * 0.62)], fill=(55, 60, 66), width=2)

    # Golden dust puffs when moving
    if moving:
        for i in range(4):
            phase = (t * 2.5 + i * 0.25) % 1.0
            dx = x + 135 * scale + phase * 110 * scale
            dy = y - 10 * scale - phase * 24 * scale
            dr = (12 + phase * 20) * scale
            alpha = int(125 * (1.0 - phase))
            draw.ellipse([dx - dr, dy - dr, dx + dr, dy + dr], fill=(224, 178, 120, alpha))


def draw_world(img: Image.Image, time_of_day: str, cam_zoom: float, cam_pan_x: float, t: float, props: list, scene_id: str):
    w, h = img.size
    draw = ImageDraw.Draw(img, "RGBA")
    is_night = time_of_day == "night"
    is_golden = time_of_day == "golden_hour"
    horizon_y = int(h * 0.50)

    if is_night:
        draw_sky_gradient(draw, w, h, (16, 22, 54), (48, 36, 82), (112, 74, 88), horizon_y)
        # Twinkling stars
        for i in range(36):
            sx = ((i * 197 + 43) % (w - 40)) + 20
            sy = ((i * 89 + 31) % int(horizon_y * 0.72)) + 20
            tw = 0.5 + 0.5 * math.sin(t * 3.0 + i * 1.7)
            r = 1.5 + tw * 2.0
            draw.ellipse([sx - r, sy - r, sx + r, sy + r], fill=(255, 250, 225, int(120 + 135 * tw)))
    elif is_golden:
        draw_sky_gradient(draw, w, h, (214, 102, 52), (244, 166, 78), (255, 222, 138), horizon_y)
        # Glowing sunset sun
        sun_x = w * 0.74 - cam_pan_x * 18
        sun_y = horizon_y - 160
        for rr, aa in [(165, 35), (115, 65), (72, 180)]:
            draw.ellipse([sun_x - rr, sun_y - rr, sun_x + rr, sun_y + rr], fill=(255, 232, 145, aa))
    else:
        draw_sky_gradient(draw, w, h, (118, 178, 224), (196, 224, 218), (248, 226, 170), horizon_y)
        # Drifting warm clouds
        for ci, (cx0, cy, sc) in enumerate([(220, 260, 1.0), (680, 190, 1.25), (960, 320, 0.9)]):
            cx = (cx0 + t * (10 + ci * 4) - cam_pan_x * 16) % (w + 260) - 130
            for ox, oy, rx, ry in [(0, 0, 75, 32), (-52, 12, 52, 24), (54, 10, 56, 26)]:
                draw.ellipse([cx + ox * sc - rx * sc, cy + oy * sc - ry * sc, cx + ox * sc + rx * sc, cy + oy * sc + ry * sc], fill=(255, 249, 235, 165))

    # Distant tree line & rice paddies (parallax 0.25)
    px_far = -cam_pan_x * 35
    hill_col = (28, 44, 34) if is_night else ((98, 112, 56) if is_golden else (106, 148, 72))
    draw.rectangle([0, horizon_y - 12, w, h], fill=(38, 56, 36) if is_night else ((118, 138, 58) if is_golden else (132, 174, 72)))
    for i in range(-1, 8):
        hx = i * 190 + px_far
        draw.ellipse([hx - 120, horizon_y - 55, hx + 120, horizon_y + 40], fill=hill_col)

    # Winding Cambodian red laterite dirt road (parallax 0.55)
    px_mid = -cam_pan_x * 75
    road_col = (110, 62, 42) if is_night else ((188, 106, 56) if is_golden else (206, 124, 68))
    road_edge = shade(road_col, 0.78)
    road_poly = [
        (w * 0.45 + px_mid * 0.35, horizon_y),
        (w * 0.55 + px_mid * 0.35, horizon_y),
        (w * 0.92 + px_mid, h),
        (w * 0.08 + px_mid, h),
    ]
    draw.polygon(road_poly, fill=road_col, outline=road_edge)

    # Lotus pond on right mid-ground
    pond_x = w * 0.84 + px_mid * 0.7
    pond_y = h * 0.67
    pond_col = (34, 58, 78) if is_night else ((96, 134, 128) if is_golden else (92, 162, 166))
    draw.ellipse([pond_x - 210, pond_y - 58, pond_x + 210, pond_y + 68], fill=pond_col, outline=(48, 76, 52), width=3)
    for lx, ly in [(-85, -8), (-20, 14), (45, -12), (95, 18)]:
        draw.ellipse([pond_x + lx - 26, pond_y + ly - 10, pond_x + lx + 26, pond_y + ly + 10], fill=(46, 108, 56))
        # Pink lotus flower
        draw.polygon([
            (pond_x + lx - 12, pond_y + ly - 2),
            (pond_x + lx, pond_y + ly - 20),
            (pond_x + lx + 12, pond_y + ly - 2),
        ], fill=(244, 144, 174))

    # Stilt houses left & right (parallax 0.48)
    draw_stilt_house(draw, 130 + px_mid * 0.6, horizon_y + 185, 0.82 * cam_zoom ** 0.2, is_night, t)
    draw_stilt_house(draw, w - 115 + px_mid * 0.6, horizon_y + 175, 0.78 * cam_zoom ** 0.2, is_night, t)

    # Swaying Cambodian sugar palms
    sway = math.sin(t * 1.45)
    draw_sugar_palm(draw, 125 + px_mid * 0.75, horizon_y + 235, 510, sway, is_night, 1.05)
    draw_sugar_palm(draw, w - 175 + px_mid * 0.75, horizon_y + 205, 445, sway * 0.9 + 0.2, is_night, 0.92)
    draw_sugar_palm(draw, w * 0.36 + px_far * 0.8, horizon_y + 75, 290, sway * 0.7, is_night, 0.62)

    # Story props: ox_cart and animated remork
    if any(p.get("type") == "ox_cart" for p in props):
        draw_ox_cart(draw, w * 0.82 + px_mid * 0.65, horizon_y + 265, 0.85, is_night)

    if any(p.get("type") == "remork" for p in props) and scene_id in ("remork_encounter", "amao_twist", "frozen_outro"):
        remork_spec = next(p for p in props if p.get("type") == "remork")
        moving = scene_id == "remork_encounter"
        rx = w * 0.74 + px_mid * 0.85
        if moving:
            # Rolls in smoothly from right
            rx = lerp(w * 1.08, w * 0.72, smoothstep((t - 35.9) / 2.2))
        draw_remork(draw, rx, h * 0.69, 0.95, -t * (9.0 if moving else 0.0), remork_spec.get("color", "#0F766E"), is_night, t, moving)

    # Warm floating evening fireflies at night / golden hour
    if is_night or is_golden:
        n_flies = 22 if is_night else 10
        for i in range(n_flies):
            fx = (i * 157 + math.sin(t * 1.2 + i) * 45) % w
            fy = horizon_y - 40 + ((i * 97) % 620) + math.cos(t * 1.6 + i * 2.1) * 28
            glow = 0.4 + 0.6 * math.sin(t * 4.5 + i * 1.9)
            r = 4 + glow * 4
            draw.ellipse([fx - r * 2.2, fy - r * 2.2, fx + r * 2.2, fy + r * 2.2], fill=(255, 224, 110, int(65 * glow)))
            draw.ellipse([fx - r * 0.6, fy - r * 0.6, fx + r * 0.6, fy + r * 0.6], fill=(255, 250, 210, int(220 * glow)))


def draw_character(
    draw: ImageDraw.ImageDraw,
    cast_spec: dict,
    char_spec: dict,
    x: float,
    foot_y: float,
    scale: float,
    t: float,
    frame: int,
    is_walking: bool,
    walk_phase: float,
    mouth_open: float,
    char_idx: int,
    is_night: bool,
):
    outline = (26, 20, 18)
    lw = max(3, int(4.5 * scale))
    skin = hex_to_rgb(cast_spec.get("skin", "#E8B48A"), (232, 180, 138))
    shirt = hex_to_rgb(cast_spec.get("shirt", "#1D4ED8"), (29, 78, 216))
    accent = hex_to_rgb(cast_spec.get("accent", "#F59E0B"), (245, 158, 11))
    hat_col = hex_to_rgb(cast_spec.get("hatColor", "#0F766E"), (15, 118, 110))
    hair_col = hex_to_rgb(cast_spec.get("hairColor", "#231E1C"), (35, 30, 28))
    pants_col = (54, 52, 50)
    if is_night:
        skin = shade(skin, 0.86)
        shirt = shade(shirt, 0.86)

    pose = char_spec.get("pose", "idle")
    expr = char_spec.get("expression", "neutral")

    # Walk bob & breathing
    bob = abs(math.sin(walk_phase)) * (-16 * scale) if is_walking else math.sin(t * 2.8 + char_idx) * 4 * scale
    if pose == "celebrate":
        bob -= abs(math.sin(t * 8.5)) * 22 * scale
    elif pose == "panic":
        bob += math.sin(t * 20.0) * 4 * scale

    hip_y = foot_y - 135 * scale + bob
    sh_y = hip_y - 122 * scale
    head_y = sh_y - 58 * scale
    head_tilt = math.sin(t * 5.0) * 4 * scale if mouth_open > 0.15 else 0.0

    # Ground shadow
    draw.ellipse([x - 68 * scale, foot_y - 14 * scale, x + 68 * scale, foot_y + 18 * scale], fill=(0, 0, 0, 92))

    # --- LEGS (Real Walking Stride Cycle!) ---
    stride = math.sin(walk_phase) * 46 * scale if is_walking else 0.0
    lift_l = max(0.0, math.cos(walk_phase)) * 24 * scale if is_walking else 0.0
    lift_r = max(0.0, -math.cos(walk_phase)) * 24 * scale if is_walking else 0.0

    for side, sx, st, lf in [(-1, -24 * scale, stride, lift_l), (1, 24 * scale, -stride, lift_r)]:
        hx = x + sx
        fx = hx + st
        fy = foot_y - lf
        knee_x = (hx + fx) / 2 + (12 * scale if is_walking else 0)
        knee_y = (hip_y + fy) / 2 - 4 * scale
        leg_w = max(14, int(26 * scale))
        draw.line([(hx, hip_y), (knee_x, knee_y), (fx, fy - 10 * scale)], fill=pants_col, width=leg_w, joint="curve")
        draw.line([(hx, hip_y), (knee_x, knee_y), (fx, fy - 10 * scale)], fill=outline, width=max(2, int(3 * scale)))
        # Sandal / foot
        draw.rounded_rectangle([fx - 22 * scale, fy - 16 * scale, fx + 26 * scale, fy + 4 * scale], radius=8, fill=skin, outline=outline, width=lw)
        draw.line([(fx - 20 * scale, fy + 2 * scale), (fx + 24 * scale, fy + 2 * scale)], fill=(86, 56, 36), width=max(3, int(5 * scale)))

    # --- TORSO (Traditional Jacket or Polka-Dot Shirt) ---
    tw = 56 * scale
    draw.rounded_rectangle([x - tw, sh_y, x + tw, hip_y + 18 * scale], radius=int(24 * scale), fill=shirt, outline=outline, width=lw)

    shirt_style = cast_spec.get("shirtStyle", "plain")
    if shirt_style == "polka":
        for dy in [25, 58, 92]:
            for dx in [-32, 0, 32]:
                r = 6.5 * scale
                px = x + dx * scale + (12 * scale if dy == 58 else 0)
                if abs(px - x) < tw - 12 * scale:
                    draw.ellipse([px - r, sh_y + dy * scale - r, px + r, sh_y + dy * scale + r], fill=accent)
    elif shirt_style == "jacket":
        # Center traditional button placket + pockets
        draw.line([(x, sh_y + 12 * scale), (x, hip_y + 14 * scale)], fill=shade(shirt, 0.65), width=max(2, int(3 * scale)))
        for by in [36, 64, 92]:
            draw.line([(x - 10 * scale, sh_y + by * scale), (x + 10 * scale, sh_y + by * scale)], fill=outline, width=max(2, int(3 * scale)))
        draw.rounded_rectangle([x - 42 * scale, hip_y - 34 * scale, x - 12 * scale, hip_y - 4 * scale], radius=5, fill=shade(shirt, 0.9), outline=shade(shirt, 0.6), width=2)
        draw.rounded_rectangle([x + 12 * scale, hip_y - 34 * scale, x + 42 * scale, hip_y - 4 * scale], radius=5, fill=shade(shirt, 0.9), outline=shade(shirt, 0.6), width=2)

    # Krama scarf around neck if hat == "krama"
    if cast_spec.get("hat") == "krama":
        draw.rounded_rectangle([x - 44 * scale, sh_y - 10 * scale, x + 44 * scale, sh_y + 22 * scale], radius=12, fill=hat_col, outline=outline, width=lw)
        # Checkered gold stripes on krama
        for kx in range(-32, 36, 16):
            draw.line([(x + kx * scale, sh_y - 8 * scale), (x + kx * scale, sh_y + 20 * scale)], fill=accent, width=max(2, int(4 * scale)))
        # Hanging krama tail
        tail_sway = math.sin(t * 4.0) * 6 * scale
        draw.polygon([
            (x + 18 * scale, sh_y + 14 * scale),
            (x + 42 * scale, sh_y + 14 * scale),
            (x + 46 * scale + tail_sway, sh_y + 92 * scale),
            (x + 22 * scale + tail_sway, sh_y + 92 * scale),
        ], fill=hat_col, outline=outline)
        for ky in [34, 54, 74]:
            draw.line([(x + 20 * scale, sh_y + ky * scale), (x + 44 * scale, sh_y + ky * scale)], fill=accent, width=max(2, int(3 * scale)))

    # --- ARTICULATED ARMS (2-Segment Upper+Forearm Poses!) ---
    arm_w = max(12, int(22 * scale))
    sh_l = (x - tw + 6 * scale, sh_y + 22 * scale)
    sh_r = (x + tw - 6 * scale, sh_y + 22 * scale)

    def draw_arm(sh_pt, elb_pt, hand_pt):
        draw.line([sh_pt, elb_pt], fill=shirt, width=arm_w + 4)
        draw.line([elb_pt, hand_pt], fill=skin, width=arm_w)
        draw.line([sh_pt, elb_pt, hand_pt], fill=outline, width=max(2, int(3 * scale)))
        hr = 14 * scale
        draw.ellipse([hand_pt[0] - hr, hand_pt[1] - hr, hand_pt[0] + hr, hand_pt[1] + hr], fill=skin, outline=outline, width=lw)

    if is_walking:
        sw = math.sin(walk_phase) * 34 * scale
        draw_arm(sh_l, (sh_l[0] - 18 * scale, sh_l[1] + 52 * scale), (sh_l[0] - 12 * scale - sw, sh_l[1] + 102 * scale))
        draw_arm(sh_r, (sh_r[0] + 18 * scale, sh_r[1] + 52 * scale), (sh_r[0] + 12 * scale + sw, sh_r[1] + 102 * scale))
    elif pose == "wave":
        wv = math.sin(t * 11.0) * 28 * scale
        draw_arm(sh_l, (sh_l[0] - 16 * scale, sh_l[1] + 54 * scale), (sh_l[0] - 10 * scale, sh_l[1] + 104 * scale))
        draw_arm(sh_r, (sh_r[0] + 44 * scale, sh_r[1] - 12 * scale), (sh_r[0] + 58 * scale + wv, sh_r[1] - 88 * scale))
    elif pose == "point":
        pt_bob = math.sin(t * 6.0) * 8 * scale
        draw_arm(sh_l, (sh_l[0] - 22 * scale, sh_l[1] + 50 * scale), (sh_l[0] - 10 * scale, sh_l[1] + 92 * scale))
        draw_arm(sh_r, (sh_r[0] + 52 * scale, sh_r[1] - 18 * scale), (sh_r[0] + 112 * scale, sh_r[1] - 42 * scale + pt_bob))
    elif pose == "panic":
        shk = math.sin(t * 18.0) * 14 * scale
        draw_arm(sh_l, (sh_l[0] - 44 * scale, sh_l[1] - 28 * scale), (sh_l[0] - 68 * scale - shk, sh_l[1] - 105 * scale))
        draw_arm(sh_r, (sh_r[0] + 44 * scale, sh_r[1] - 28 * scale), (sh_r[0] + 68 * scale + shk, sh_r[1] - 105 * scale))
        # Comic panic lines !!
        for dx, col in [(-78 * scale, (239, 68, 68)), (78 * scale, (250, 204, 21))]:
            draw.line([(x + dx, head_y - 72 * scale), (x + dx * 1.12, head_y - 108 * scale)], fill=col, width=max(3, int(6 * scale)))
    elif pose == "shrug":
        draw_arm(sh_l, (sh_l[0] - 38 * scale, sh_l[1] + 36 * scale), (sh_l[0] - 74 * scale, sh_l[1] - 8 * scale))
        draw_arm(sh_r, (sh_r[0] + 38 * scale, sh_r[1] + 36 * scale), (sh_r[0] + 74 * scale, sh_r[1] - 8 * scale))
    elif pose == "think":
        # Hand scratching forehead / wiping sweat
        draw_arm(sh_l, (sh_l[0] - 16 * scale, sh_l[1] + 54 * scale), (sh_l[0] - 12 * scale, sh_l[1] + 104 * scale))
        draw_arm(sh_r, (sh_r[0] + 48 * scale, sh_r[1] - 22 * scale), (x + 26 * scale, head_y - 26 * scale))
    elif pose == "celebrate":
        cb = abs(math.sin(t * 9.0)) * 22 * scale
        draw_arm(sh_l, (sh_l[0] - 42 * scale, sh_l[1] - 22 * scale), (sh_l[0] - 58 * scale, sh_l[1] - 96 * scale - cb))
        draw_arm(sh_r, (sh_r[0] + 42 * scale, sh_r[1] - 22 * scale), (sh_r[0] + 58 * scale, sh_r[1] - 96 * scale - cb))
    elif pose == "talk":
        g = math.sin(t * 8.5) * 20 * scale if mouth_open > 0.1 else math.sin(t * 2.5) * 6 * scale
        draw_arm(sh_l, (sh_l[0] - 26 * scale, sh_l[1] + 44 * scale), (sh_l[0] - 44 * scale, sh_l[1] + 14 * scale - g))
        draw_arm(sh_r, (sh_r[0] + 28 * scale, sh_r[1] + 40 * scale), (sh_r[0] + 56 * scale, sh_r[1] + 6 * scale + g))
    else:
        draw_arm(sh_l, (sh_l[0] - 16 * scale, sh_l[1] + 52 * scale), (sh_l[0] - 14 * scale, sh_l[1] + 102 * scale))
        draw_arm(sh_r, (sh_r[0] + 16 * scale, sh_r[1] + 52 * scale), (sh_r[0] + 14 * scale, sh_r[1] + 102 * scale))

    # --- HEAD & EXPRESSIVE FACE + KHMER LIP-SYNC ---
    hr = 52 * scale
    hx, hy = x, head_y + head_tilt
    # Ears
    for ex in [-hr, hr]:
        draw.ellipse([hx + ex - 10 * scale, hy - 12 * scale, hx + ex + 10 * scale, hy + 14 * scale], fill=skin, outline=outline, width=lw)
    # Head circle
    draw.ellipse([hx - hr, hy - hr, hx + hr, hy + hr], fill=skin, outline=outline, width=lw)
    # Hair cap
    draw.chord([hx - hr - 2, hy - hr - 4, hx + hr + 2, hy + 8 * scale], start=185, end=355, fill=hair_col, outline=outline, width=lw)

    # Straw hat if hat == "straw"
    if cast_spec.get("hat") == "straw":
        draw.ellipse([hx - 96 * scale, hy - 56 * scale, hx + 96 * scale, hy - 16 * scale], fill=hat_col, outline=outline, width=lw)
        draw.polygon([
            (hx - 54 * scale, hy - 38 * scale),
            (hx, hy - 96 * scale),
            (hx + 54 * scale, hy - 38 * scale),
        ], fill=shade(hat_col, 1.06), outline=outline)
        draw.line([(hx - 52 * scale, hy - 40 * scale), (hx + 52 * scale, hy - 40 * scale)], fill=accent, width=max(3, int(6 * scale)))

    # Eye blinking (every ~3.2s)
    blink_cycle = (frame + char_idx * 37) % 96
    is_blinking = blink_cycle in (0, 1, 2, 3)

    eye_y = hy - 4 * scale
    for side in (-1, 1):
        ex = hx + side * 20 * scale
        if is_blinking or expr == "laugh":
            draw.arc([ex - 11 * scale, eye_y - 6 * scale, ex + 11 * scale, eye_y + 10 * scale], start=190, end=350, fill=outline, width=max(3, int(4 * scale)))
        else:
            er = (11 if expr in ("shocked", "surprised") else 8.5) * scale
            draw.ellipse([ex - er, eye_y - er, ex + er, eye_y + er], fill=(255, 255, 255), outline=outline, width=max(2, int(3 * scale)))
            pr = (4.0 if expr in ("shocked", "surprised") else 5.0) * scale
            draw.ellipse([ex - pr, eye_y - pr, ex + pr, eye_y + pr], fill=outline)
            draw.ellipse([ex - pr * 0.5, eye_y - pr * 0.7, ex, eye_y - pr * 0.2], fill=(255, 255, 255))

        # Eyebrows
        by0 = eye_y - 18 * scale
        if expr == "angry":
            draw.line([(ex - side * 12 * scale, by0 - 4 * scale), (ex + side * 10 * scale, by0 + 8 * scale)], fill=hair_col, width=max(3, int(5 * scale)))
        elif expr in ("worried", "sad"):
            draw.line([(ex - side * 12 * scale, by0 + 6 * scale), (ex + side * 10 * scale, by0 - 5 * scale)], fill=hair_col, width=max(3, int(5 * scale)))
        elif expr in ("shocked", "surprised"):
            draw.arc([ex - 12 * scale, by0 - 12 * scale, ex + 12 * scale, by0 + 2 * scale], start=190, end=350, fill=hair_col, width=max(3, int(4 * scale)))
        else:
            draw.line([(ex - 11 * scale, by0), (ex + 11 * scale, by0 - 2 * scale)], fill=hair_col, width=max(3, int(4 * scale)))

    # Mustache
    if cast_spec.get("mustache"):
        my = hy + 15 * scale
        draw.chord([hx - 20 * scale, my - 6 * scale, hx + 20 * scale, my + 10 * scale], start=180, end=360, fill=hair_col, outline=outline, width=2)

    # MOUTH: Real Khmer Lip-Sync driven by timings.json + voice RMS!
    my = hy + 24 * scale
    if mouth_open > 0.12:
        mw = (12 + 10 * math.sin(frame * 0.9 + char_idx)) * scale
        mh = (7 + 16 * mouth_open) * scale
        draw.ellipse([hx - mw, my - mh * 0.4, hx + mw, my + mh], fill=(148, 36, 44), outline=outline, width=max(2, int(3 * scale)))
        # Tongue highlight
        draw.chord([hx - mw * 0.65, my + mh * 0.2, hx + mw * 0.65, my + mh * 0.95], start=0, end=180, fill=(226, 98, 108))
    else:
        if expr in ("happy", "smile", "laugh"):
            draw.arc([hx - 16 * scale, my - 8 * scale, hx + 16 * scale, my + 12 * scale], start=10, end=170, fill=outline, width=max(3, int(4 * scale)))
        elif expr in ("shocked", "surprised"):
            draw.ellipse([hx - 11 * scale, my - 4 * scale, hx + 11 * scale, my + 18 * scale], fill=(148, 36, 44), outline=outline, width=max(2, int(3 * scale)))
        elif expr in ("angry", "worried", "sad"):
            draw.arc([hx - 14 * scale, my, hx + 14 * scale, my + 16 * scale], start=195, end=345, fill=outline, width=max(3, int(4 * scale)))
        elif expr == "smug":
            draw.arc([hx - 10 * scale, my - 6 * scale, hx + 18 * scale, my + 10 * scale], start=15, end=145, fill=outline, width=max(3, int(4 * scale)))
        else:
            draw.line([(hx - 12 * scale, my + 4 * scale), (hx + 12 * scale, my + 4 * scale)], fill=outline, width=max(3, int(4 * scale)))

    # Comic sweat drop when worried/angry/panic
    if expr in ("worried", "angry", "shocked") or pose == "panic":
        sy = hy - 26 * scale + ((t * 36) % 24) * scale
        sx = hx + 46 * scale
        draw.polygon([(sx, sy - 10 * scale), (sx - 7 * scale, sy + 4 * scale), (sx + 7 * scale, sy + 4 * scale)], fill=(125, 211, 252), outline=outline)
        draw.ellipse([sx - 7 * scale, sy, sx + 7 * scale, sy + 12 * scale], fill=(125, 211, 252), outline=outline)


def render_khmer_png_coretext(text: str, max_w: int, font_size: int, fill_hex: str, stroke_hex: str = "#000000", stroke_w: int = 3) -> Image.Image:
    swift_script = Path(__file__).resolve().parent / "render_text_macos.swift"
    with tempfile.NamedTemporaryFile(suffix=".png", delete=False) as tmp:
        out_png = tmp.name
    try:
        subprocess.run(
            ["swift", str(swift_script), out_png, str(max_w), str(font_size), str(stroke_w), fill_hex, stroke_hex, text],
            check=True,
            stdout=subprocess.DEVNULL,
            stderr=subprocess.DEVNULL,
        )
        return Image.open(out_png).convert("RGBA")
    finally:
        try:
            os.unlink(out_png)
        except OSError:
            pass


def render_chrome_and_captions(w: int, h: int, storyboard: dict, timings: dict | None, kh_path: str | None, en_path: str | None, show_captions: bool):
    from PIL import features as pil_features
    use_coretext = (sys.platform == "darwin") and (not pil_features.check("raqm"))

    chrome = Image.new("RGBA", (w, h), (0, 0, 0, 0))
    draw = ImageDraw.Draw(chrome, "RGBA")
    y0 = int(h * 0.65)
    for y in range(y0, h, 2):
        a = int(185 * (y - y0) / max(1, h - y0))
        draw.rectangle([0, y, w, y + 2], fill=(10, 13, 20, a))

    badge_txt = storyboard.get("badge") or "ភូមិសប្បាយ"
    badge_col = hex_to_rgb(storyboard.get("badgeColor", "#0F766E"), (15, 118, 110))
    bx, by = int(72 * w / 1080), int(232 * h / 1920)
    if use_coretext:
        b_img = render_khmer_png_coretext(badge_txt, int(520 * w / 1080), int(34 * w / 1080), "#FFFCF0", "#08332E", 2)
        bw, bh = b_img.width + int(28 * w / 1080), b_img.height + int(6 * h / 1920)
        draw.rounded_rectangle([bx + 3, by + 6, bx + bw + 3, by + bh + 6], radius=14, fill=(0, 0, 0, 110))
        draw.rounded_rectangle([bx, by, bx + bw, by + bh], radius=14, fill=(*badge_col, 240), outline=(245, 158, 11, 255), width=4)
        chrome.alpha_composite(b_img, (bx + int(14 * w / 1080), by + int(3 * h / 1920)))
    else:
        f_badge = load_font(kh_path, int(34 * w / 1080))
        bb = draw.textbbox((0, 0), badge_txt, font=f_badge)
        tw, th = bb[2] - bb[0], bb[3] - bb[1]
        bw, bh = tw + int(52 * w / 1080), th + int(28 * h / 1920)
        draw.rounded_rectangle([bx + 3, by + 6, bx + bw + 3, by + bh + 6], radius=14, fill=(0, 0, 0, 110))
        draw.rounded_rectangle([bx, by, bx + bw, by + bh], radius=14, fill=(*badge_col, 240), outline=(245, 158, 11, 255), width=4)
        draw.text((bx + int(26 * w / 1080) - bb[0], by + int(14 * h / 1920) - bb[1]), badge_txt, font=f_badge, fill=(255, 252, 240, 255))

    cx = int(501 * w / 1080)
    brand_txt = (storyboard.get("signature") or "").strip()
    if brand_txt:
        f_brand = load_font(en_path, int(24 * w / 1080))
        bbb = draw.textbbox((0, 0), brand_txt, font=f_brand)
        btw, bth = bbb[2] - bbb[0], bbb[3] - bbb[1]
        px = int(cx - (btw + 36) / 2)
        py = int(1498 * h / 1920)
        draw.rounded_rectangle([px, py, px + btw + 36, py + bth + 18], radius=8, fill=(15, 17, 21, 145))
        draw.text((px + 18 - bbb[0], py + 9 - bbb[1]), brand_txt, font=f_brand, fill=(245, 247, 250, 235))

    cap_cache = {}
    if show_captions and timings:
        max_w = int(780 * w / 1080)
        if use_coretext:
            for ci, cue in enumerate(timings.get("captions", [])):
                t_img = render_khmer_png_coretext(cue["text"], max_w, int(42 * w / 1080), "#FACC15", "#0B0D12", 3)
                ov = Image.new("RGBA", (w, h), (0, 0, 0, 0))
                cd = ImageDraw.Draw(ov, "RGBA")
                pw = min(int(850 * w / 1080), t_img.width + int(30 * w / 1080))
                ph = t_img.height + int(10 * h / 1920)
                cpx = int(cx - pw / 2)
                cpy = int(1402 * h / 1920 - ph / 2)
                cd.rounded_rectangle([cpx + 3, cpy + 6, cpx + pw + 3, cpy + ph + 6], radius=12, fill=(0, 0, 0, 120))
                cd.rounded_rectangle([cpx, cpy, cpx + pw, cpy + ph], radius=12, fill=(15, 17, 21, 205), outline=(250, 204, 21, 95), width=2)
                ov.alpha_composite(t_img, (int(cx - t_img.width / 2), int(cpy + (ph - t_img.height) / 2)))
                for wi in range(max(1, len(cue.get("words", [])))):
                    cap_cache[(ci, wi)] = ov
        else:
            f_cap = load_font(kh_path, int(44 * w / 1080))
            for ci, cue in enumerate(timings.get("captions", [])):
                words = cue.get("words", [])
                for wi in range(max(1, len(words))):
                    ov = Image.new("RGBA", (w, h), (0, 0, 0, 0))
                    cd = ImageDraw.Draw(ov, "RGBA")
                    lines = []
                    cur = ""
                    for tok in cue["text"].split(" "):
                        cand = f"{cur} {tok}".strip() if cur else tok
                        tb = cd.textbbox((0, 0), cand, font=f_cap)
                        if tb[2] - tb[0] <= max_w or not cur:
                            cur = cand
                        else:
                            lines.append(cur)
                            cur = tok
                    if cur:
                        lines.append(cur)

                    boxes = [cd.textbbox((0, 0), ln, font=f_cap) for ln in lines]
                    lws = [b[2] - b[0] for b in boxes]
                    lhs = [b[3] - b[1] for b in boxes]
                    gap = int(14 * h / 1920)
                    total_h = sum(lhs) + gap * max(0, len(lines) - 1)
                    pw = min(int(840 * w / 1080), max(lws) + int(60 * w / 1080))
                    ph = total_h + int(36 * h / 1920)
                    cpx = int(cx - pw / 2)
                    cpy = int(1402 * h / 1920 - ph / 2)
                    cd.rounded_rectangle([cpx + 3, cpy + 6, cpx + pw + 3, cpy + ph + 6], radius=12, fill=(0, 0, 0, 120))
                    cd.rounded_rectangle([cpx, cpy, cpx + pw, cpy + ph], radius=12, fill=(15, 17, 21, 205), outline=(250, 204, 21, 95), width=2)

                    y_cur = cpy + int(18 * h / 1920)
                    if len(words) <= 1 or len(lines) > 1:
                        for ln, bb_l, lw_l, lh_l in zip(lines, boxes, lws, lhs):
                            tx = int(cx - lw_l / 2) - bb_l[0]
                            ty = y_cur - bb_l[1]
                            cd.text((tx, ty + 2), ln, font=f_cap, fill=(0, 0, 0, 140))
                            cd.text((tx, ty), ln, font=f_cap, fill=(250, 204, 21, 255))
                            y_cur += lh_l + gap
                    else:
                        w_boxes = [cd.textbbox((0, 0), wd["text"], font=f_cap) for wd in words]
                        sp_w = cd.textbbox((0, 0), " ", font=f_cap)[2]
                        tot_w = sum(b[2] - b[0] for b in w_boxes) + sp_w * (len(words) - 1)
                        xc = int(cx - tot_w / 2)
                        ty = y_cur - boxes[0][1]
                        for idx_w, (wd, wb) in enumerate(zip(words, w_boxes)):
                            col = (250, 204, 21, 255) if idx_w == wi else (255, 255, 255, 255)
                            cd.text((xc - wb[0], ty + 2), wd["text"], font=f_cap, fill=(0, 0, 0, 140))
                            cd.text((xc - wb[0], ty), wd["text"], font=f_cap, fill=col)
                            xc += (wb[2] - wb[0]) + sp_w
                    cap_cache[(ci, wi)] = ov
    return chrome, cap_cache

def render_frame(
    f: int,
    fps: int,
    w: int,
    h: int,
    storyboard: dict,
    timings: dict | None,
    rms_arr: np.ndarray,
    chrome: Image.Image,
    cap_cache: dict,
) -> Image.Image:
    t = f / fps
    scenes = storyboard.get("scenes", [])
    sc = scenes[-1]
    for s in scenes:
        if s["startSec"] <= t < s["endSec"]:
            sc = s
            break
    s0, s1 = float(sc["startSec"]), float(sc["endSec"])
    p = smoothstep((t - s0) / max(0.01, s1 - s0))

    cam = sc.get("camera", {})
    preset = cam.get("preset", "medium")
    focus = cam.get("focus", [0.0, 0.0])
    if preset == "push_in":
        cam_zoom = lerp(1.0, 1.15, p)
    elif preset == "closeup":
        cam_zoom = lerp(1.22, 1.30, p)
    elif preset == "wide":
        cam_zoom = lerp(0.88, 0.96, p)
    else:
        cam_zoom = lerp(1.02, 1.08, p)
    cam_pan_x = float(focus[0]) + (p - 0.5) * 0.25

    time_of_day = sc.get("timeOfDay") or storyboard.get("timeOfDay", "afternoon")
    is_night = time_of_day == "night"

    img = Image.new("RGBA", (w, h), (15, 17, 21, 255))
    draw_world(img, time_of_day, cam_zoom, cam_pan_x, t, storyboard.get("props", []), sc.get("id", ""))
    draw = ImageDraw.Draw(img, "RGBA")

    # Determine if narration is actively speaking right now
    active_cap_key = None
    is_voice_active = False
    if timings:
        for ci, cue in enumerate(timings.get("captions", [])):
            if cue["startSec"] <= t <= cue["endSec"]:
                wi_act = 0
                for wi, wd in enumerate(cue.get("words", [])):
                    if wd["startSec"] <= t <= wd["endSec"]:
                        wi_act = wi
                        is_voice_active = True
                        break
                    elif t > wd["endSec"]:
                        wi_act = wi
                active_cap_key = (ci, wi_act)
                break

    voice_level = float(rms_arr[f]) if f < len(rms_arr) else (0.7 if is_voice_active else 0.0)
    cast_map = {c["id"]: c for c in storyboard.get("cast", [])}

    # Sort characters back-to-front by Z depth
    chars = sc.get("characters", [])
    rendered_chars = []
    for idx, ch in enumerate(chars):
        p0 = ch.get("pos", [0.0, 0.2])
        p1 = ch.get("endPos", p0)
        cx_m = lerp(float(p0[0]), float(p1[0]), p)
        cz_m = lerp(float(p0[1]), float(p1[1]), p)
        dist = math.hypot(float(p1[0]) - float(p0[0]), float(p1[1]) - float(p0[1]))
        is_walking = dist > 0.12 and p < 0.96
        rendered_chars.append((cz_m, idx, ch, cx_m, is_walking))
    rendered_chars.sort(key=lambda item: item[0])

    for cz_m, idx, ch, cx_m, is_walking in rendered_chars:
        spec = cast_map.get(ch["id"], {"id": ch["id"]})
        # Map meters -> screen coordinates with 2.5D depth scaling
        depth_scale = (0.95 + cz_m * 0.28) * cam_zoom * (w / 1080.0)
        sx = w * 0.5 + (cx_m - cam_pan_x * 0.55) * 320 * cam_zoom * (w / 1080.0)
        foot_y = h * (0.69 + cz_m * 0.08)
        mouth_open = voice_level if (ch.get("talking") and is_voice_active) else 0.0
        walk_phase = (t - s0) * 8.5 + idx * 1.4
        draw_character(draw, spec, ch, sx, foot_y, depth_scale, t, f, is_walking, walk_phase, mouth_open, idx, is_night)

    img = Image.alpha_composite(img, chrome)
    if active_cap_key and active_cap_key in cap_cache:
        img = Image.alpha_composite(img, cap_cache[active_cap_key])
    return img.convert("RGB")


def main() -> None:
    ap = argparse.ArgumentParser(description="Zero-Chromium 2.5D Articulated Folktale Animator.")
    ap.add_argument("--storyboard", required=True)
    ap.add_argument("--timings")
    ap.add_argument("--audio")
    ap.add_argument("--out", required=True)
    ap.add_argument("--still", type=int, default=None)
    ap.add_argument("--draft", action="store_true")
    ap.add_argument("--no-captions", action="store_true")
    ap.add_argument("--crf", type=int, default=20)
    args = ap.parse_args()

    sb = json.loads(Path(args.storyboard).read_text(encoding="utf-8"))
    timings = json.loads(Path(args.timings).read_text(encoding="utf-8")) if args.timings else None
    fps = int(sb.get("fps") or (timings or {}).get("fps") or 30)
    aspect = sb.get("aspect", "9:16")
    base_w, base_h = (1920, 1080) if aspect == "16:9" else (1080, 1920)
    w, h = (base_w // 2, base_h // 2) if args.draft else (base_w, base_h)

    if timings and timings.get("totalFrames"):
        total_frames = int(timings["totalFrames"])
    else:
        dur = (timings or {}).get("durationSec") or max((s.get("endSec", 4) for s in sb.get("scenes", [])), default=4)
        total_frames = max(1, math.ceil(float(dur) * fps))
    exact_dur = total_frames / fps

    kh_path, en_path = find_fonts()
    rms_arr = compute_audio_rms_per_frame(args.audio, fps, total_frames)
    chrome, cap_cache = render_chrome_and_captions(w, h, sb, timings, kh_path, en_path, not args.no_captions)

    out_path = Path(args.out).resolve()
    out_path.parent.mkdir(parents=True, exist_ok=True)

    if args.still is not None:
        frame_img = render_frame(args.still, fps, w, h, sb, timings, rms_arr, chrome, cap_cache)
        frame_img.save(out_path, "PNG")
        print(f"Rendered 2.5D animated still: {out_path}")
        return

    ffmpeg = shutil.which("ffmpeg")
    if not ffmpeg:
        raise RuntimeError("ffmpeg not found on PATH")

    cmd = [
        ffmpeg, "-y", "-v", "error",
        "-f", "rawvideo", "-vcodec", "rawvideo",
        "-s", f"{w}x{h}", "-pix_fmt", "rgb24", "-r", str(fps),
        "-i", "-",
    ]
    if args.audio:
        cmd.extend(["-i", str(Path(args.audio).resolve())])
    cmd.extend([
        "-c:v", "libx264", "-preset", "fast", "-crf", str(args.crf),
        "-pix_fmt", "yuv420p", "-r", str(fps),
    ])
    if args.audio:
        cmd.extend([
            "-map", "0:v:0", "-map", "1:a:0",
            "-af", f"apad=whole_dur={exact_dur:.6f},atrim=0:{exact_dur:.6f}",
            "-c:a", "aac", "-ar", "48000", "-b:a", "192k",
        ])
    cmd.extend(["-movflags", "+faststart", "-t", f"{exact_dur:.6f}", str(out_path)])

    proc = subprocess.Popen(cmd, stdin=subprocess.PIPE)
    assert proc.stdin is not None
    for f in range(total_frames):
        im = render_frame(f, fps, w, h, sb, timings, rms_arr, chrome, cap_cache)
        proc.stdin.write(im.tobytes())
    proc.stdin.close()
    ret = proc.wait()
    if ret != 0:
        raise SystemExit(f"ffmpeg failed with exit code {ret}")
    print(f"Rendered 2.5D animated video: {out_path} ({total_frames} frames, {exact_dur:.3f}s)")


if __name__ == "__main__":
    main()
