#!/usr/bin/env python3
"""AI Character-Tracking Auto-Reframe & Frame-Cut Editor (16:9 -> 9:16 / 1:1 / 4:5).

Tracks the active character/speaker/subject across shots and reframes landscape video
into vertical or square formats automatically:
  - Smooth damped pan within a shot (with deadzone to eliminate micro-jitter)
  - Instant hard-cut on scene changes or large speaker jumps (podcast / sitcom style)
  - Optional 2-character vertical split-screen when two subjects appear together
  - Hybrid tracking backends:
      1. local  : MediaPipe Face / Ultralytics YOLO / OpenCV Haar (offline, free)
      2. gemini : Gemini Vision keyframe tracking (works for anime, 3D Pixar, chibi, stickman)
      3. motion : Zero-dependency FFmpeg + NumPy motion/saliency fallback
      4. auto   : Best local detector -> Gemini Vision when --character is set -> motion fallback
"""
from __future__ import annotations

import argparse
import base64
from dataclasses import asdict, dataclass
import json
import math
import os
from pathlib import Path
import re
import ssl
import subprocess
import sys
import tempfile
import time
import urllib.error
import urllib.request
from typing import Optional

import numpy as np

try:
    import certifi as _certifi
    _SSL_CTX = ssl.create_default_context(cafile=_certifi.where())
except Exception:
    _SSL_CTX = ssl.create_default_context()

ASPECT_PRESETS: dict[str, tuple[int, int]] = {
    "9:16": (1080, 1920),
    "1:1": (1080, 1080),
    "4:5": (1080, 1350),
    "16:9": (1920, 1080),
}

GEMINI_MODELS = (
    "gemini-3-flash-preview",
    "gemini-2.5-flash",
    "gemini-flash-latest",
)


@dataclass
class VideoInfo:
    width: int
    height: int
    fps: float
    duration: float
    has_audio: bool


@dataclass
class SubjectBox:
    cx: float  # normalized [0..1]
    cy: float  # normalized [0..1]
    w: float
    h: float
    conf: float
    label: str = "character"


@dataclass
class TrackSample:
    t: float
    cx: float
    cy: float
    conf: float
    subjects: list[SubjectBox]


@dataclass
class Keyframe:
    t: float
    x: int
    y: int


@dataclass
class ScenePlan:
    index: int
    start: float
    end: float
    layout: str  # "single" or "split"
    keyframes: list[Keyframe]
    split_centers: Optional[list[float]] = None  # [left_cx, right_cx] when layout == "split"


def parse_fps(raw: str) -> float:
    if not raw:
        return 30.0
    if "/" in raw:
        num, den = raw.split("/", 1)
        d = float(den)
        return float(num) / d if d > 0 else 30.0
    return float(raw)


def probe_video(video_path: str) -> VideoInfo:
    cmd = [
        "ffprobe",
        "-v", "error",
        "-show_entries", "format=duration:stream=codec_type,width,height,r_frame_rate,avg_frame_rate",
        "-of", "json",
        video_path,
    ]
    raw = subprocess.check_output(cmd, text=True)
    data = json.loads(raw)
    streams = data.get("streams", [])
    vstream = next((s for s in streams if s.get("codec_type") == "video"), None)
    if not vstream:
        raise RuntimeError(f"No video stream found in {video_path}")
    has_audio = any(s.get("codec_type") == "audio" for s in streams)
    fps_str = vstream.get("avg_frame_rate") or vstream.get("r_frame_rate") or "30/1"
    fps = parse_fps(fps_str)
    if fps <= 0 or fps > 240:
        fps = 30.0
    duration = float(data.get("format", {}).get("duration", 0.0) or 0.0)
    return VideoInfo(
        width=int(vstream["width"]),
        height=int(vstream["height"]),
        fps=fps,
        duration=duration,
        has_audio=has_audio,
    )


def compute_crop_size(src_w: int, src_h: int, out_w: int, out_h: int) -> tuple[int, int]:
    target_ratio = out_w / out_h
    src_ratio = src_w / src_h
    if src_ratio >= target_ratio:
        crop_h = src_h
        crop_w = int(round(src_h * target_ratio))
    else:
        crop_w = src_w
        crop_h = int(round(src_w / target_ratio))
    # Even dimensions for H.264 yuv420p compatibility
    crop_w = max(2, min(src_w, crop_w - (crop_w % 2)))
    crop_h = max(2, min(src_h, crop_h - (crop_h % 2)))
    return crop_w, crop_h


def decode_sampled_frames(
    video_path: str,
    start: float,
    end: float,
    sample_fps: float,
    scale_w: int,
    scale_h: int,
) -> tuple[list[float], list[np.ndarray]]:
    """Decode RGB frames at sample_fps via FFmpeg pipe."""
    dur = max(0.05, end - start)
    cmd = [
        "ffmpeg", "-v", "error",
        "-ss", f"{start:.3f}",
        "-t", f"{dur:.3f}",
        "-i", video_path,
        "-vf", f"fps={sample_fps:.4f},scale={scale_w}:{scale_h}:flags=bilinear",
        "-f", "rawvideo",
        "-pix_fmt", "rgb24",
        "-",
    ]
    proc = subprocess.run(cmd, stdout=subprocess.PIPE, stderr=subprocess.PIPE, check=False)
    if proc.returncode != 0:
        raise RuntimeError(f"FFmpeg frame decode failed: {proc.stderr.decode('utf-8', 'ignore')}")

    frame_bytes = scale_w * scale_h * 3
    buf = proc.stdout
    count = len(buf) // frame_bytes
    times: list[float] = []
    frames: list[np.ndarray] = []
    for i in range(count):
        chunk = buf[i * frame_bytes : (i + 1) * frame_bytes]
        arr = np.frombuffer(chunk, dtype=np.uint8).reshape((scale_h, scale_w, 3))
        times.append(start + (i / sample_fps))
        frames.append(arr)
    return times, frames


def detect_scene_cuts(
    times: list[float],
    frames: list[np.ndarray],
    threshold: float,
    min_scene_sec: float = 0.8,
) -> list[float]:
    """Detect shot boundaries using color histogram + pixel delta."""
    if len(frames) < 2:
        return []
    cuts: list[float] = []
    prev_small = frames[0][::4, ::4].astype(np.float32)
    prev_hist = np.histogram(prev_small, bins=16, range=(0, 256))[0].astype(np.float32)
    prev_hist /= max(1.0, float(prev_hist.sum()))
    last_cut = times[0]

    for i in range(1, len(frames)):
        curr_small = frames[i][::4, ::4].astype(np.float32)
        curr_hist = np.histogram(curr_small, bins=16, range=(0, 256))[0].astype(np.float32)
        curr_hist /= max(1.0, float(curr_hist.sum()))

        mad = float(np.mean(np.abs(curr_small - prev_small))) / 255.0
        hist_diff = float(np.sum(np.abs(curr_hist - prev_hist))) * 0.5
        score = 0.6 * mad + 0.4 * hist_diff

        if score >= threshold and (times[i] - last_cut) >= min_scene_sec:
            cuts.append(times[i])
            last_cut = times[i]

        prev_small = curr_small
        prev_hist = curr_hist
    return cuts


def load_gemini_keys() -> list[str]:
    keys: list[str] = []
    for name in ("GEMINI_API_KEY", "GEMINI_API_KEY_2"):
        val = os.environ.get(name, "").strip()
        if val and not val.startswith("your_"):
            keys.append(val)
    if keys:
        return keys

    for env_path in (Path.cwd() / ".env", Path(__file__).resolve().parents[3] / ".env"):
        if not env_path.is_file():
            continue
        for line in env_path.read_text(encoding="utf-8", errors="ignore").splitlines():
            line = line.strip()
            if not line or line.startswith("#") or "=" not in line:
                continue
            k, v = line.split("=", 1)
            k = k.strip()
            v = v.strip().strip('"').strip("'")
            if k in ("GEMINI_API_KEY", "GEMINI_API_KEY_2") and v and not v.startswith("your_"):
                keys.append(v)
        if keys:
            return keys
    return keys


def detect_subjects_mediapipe(frame: np.ndarray) -> Optional[list[SubjectBox]]:
    try:
        import mediapipe as mp
    except Exception:
        return None
    if not hasattr(mp, "solutions") or not hasattr(mp.solutions, "face_detection"):
        return None

    detector = getattr(detect_subjects_mediapipe, "_detector", None)
    if detector is None:
        detector = mp.solutions.face_detection.FaceDetection(
            model_selection=1,
            min_detection_confidence=0.45,
        )
        setattr(detect_subjects_mediapipe, "_detector", detector)

    res = detector.process(frame)
    boxes: list[SubjectBox] = []
    if res and res.detections:
        for det in res.detections:
            bb = det.location_data.relative_bounding_box
            cx = float(np.clip(bb.xmin + bb.width * 0.5, 0.0, 1.0))
            cy = float(np.clip(bb.ymin + bb.height * 0.5, 0.0, 1.0))
            conf = float(det.score[0]) if det.score else 0.7
            boxes.append(SubjectBox(cx=cx, cy=cy, w=float(bb.width), h=float(bb.height), conf=conf, label="face"))
    return boxes


def detect_subjects_yolo(frame: np.ndarray) -> Optional[list[SubjectBox]]:
    try:
        from ultralytics import YOLO
    except Exception:
        return None

    model = getattr(detect_subjects_yolo, "_model", None)
    if model is None:
        try:
            model = YOLO("yolov8n.pt")
        except Exception:
            return None
        setattr(detect_subjects_yolo, "_model", model)

    h, w = frame.shape[:2]
    results = model.predict(frame, classes=[0], conf=0.35, verbose=False)
    boxes: list[SubjectBox] = []
    for r in results:
        if r.boxes is None:
            continue
        for b in r.boxes:
            x1, y1, x2, y2 = b.xyxy[0].tolist()
            conf = float(b.conf[0])
            cx = float(np.clip(((x1 + x2) * 0.5) / w, 0.0, 1.0))
            # Bias Y slightly toward upper body / head
            cy = float(np.clip((y1 + (y2 - y1) * 0.35) / h, 0.0, 1.0))
            boxes.append(SubjectBox(cx=cx, cy=cy, w=(x2 - x1) / w, h=(y2 - y1) / h, conf=conf, label="person"))
    return boxes


def detect_subjects_opencv(frame: np.ndarray) -> Optional[list[SubjectBox]]:
    try:
        import cv2
    except Exception:
        return None

    cascade = getattr(detect_subjects_opencv, "_cascade", None)
    if cascade is None:
        xml_path = os.path.join(cv2.data.haarcascades, "haarcascade_frontalface_default.xml")
        if not os.path.isfile(xml_path):
            return None
        cascade = cv2.CascadeClassifier(xml_path)
        setattr(detect_subjects_opencv, "_cascade", cascade)

    h, w = frame.shape[:2]
    gray = cv2.cvtColor(frame, cv2.COLOR_RGB2GRAY)
    faces = cascade.detectMultiScale(gray, scaleFactor=1.12, minNeighbors=4, minSize=(24, 24))
    boxes: list[SubjectBox] = []
    for (fx, fy, fw, fh) in faces:
        cx = float(np.clip((fx + fw * 0.5) / w, 0.0, 1.0))
        cy = float(np.clip((fy + fh * 0.5) / h, 0.0, 1.0))
        boxes.append(SubjectBox(cx=cx, cy=cy, w=fw / w, h=fh / h, conf=0.65, label="face"))
    return boxes


def detect_motion_saliency(frame: np.ndarray, prev_frame: Optional[np.ndarray]) -> SubjectBox:
    """Zero-dependency fallback: combines frame-to-frame motion + upper-center edge energy."""
    gray = (0.299 * frame[:, :, 0] + 0.587 * frame[:, :, 1] + 0.114 * frame[:, :, 2]).astype(np.float32)
    h, w = gray.shape

    gx = np.abs(np.diff(gray, axis=1, prepend=gray[:, :1]))
    gy = np.abs(np.diff(gray, axis=0, prepend=gray[:1, :]))
    edge_map = gx + gy

    if prev_frame is not None:
        prev_gray = (0.299 * prev_frame[:, :, 0] + 0.587 * prev_frame[:, :, 1] + 0.114 * prev_frame[:, :, 2]).astype(np.float32)
        motion_map = np.abs(gray - prev_gray)
        # Suppress sensor noise
        motion_map = np.where(motion_map > 12.0, motion_map, 0.0)
        energy = 0.72 * motion_map + 0.28 * edge_map
    else:
        energy = edge_map

    # Mild vertical weight favoring head/torso region (y in 15%..75%)
    ys = np.linspace(0.0, 1.0, h, dtype=np.float32)
    y_weight = np.exp(-0.5 * ((ys - 0.42) / 0.28) ** 2)[:, None]
    weighted = energy * y_weight

    col_profile = weighted.sum(axis=0)
    row_profile = weighted.sum(axis=1)
    total = float(col_profile.sum())
    if total < 1e-3:
        return SubjectBox(cx=0.5, cy=0.45, w=0.3, h=0.5, conf=0.2, label="center")

    # Find peak band horizontally (window of 25% width) to resist scattered background noise
    win = max(4, int(w * 0.25))
    kernel = np.ones(win, dtype=np.float32)
    conv = np.convolve(col_profile, kernel, mode="same")
    peak_x = int(np.argmax(conv))
    cx = float(np.clip(peak_x / max(1, w - 1), 0.1, 0.9))

    row_idx = np.arange(h, dtype=np.float32)
    cy = float(np.clip(float((row_profile * row_idx).sum() / total) / max(1, h - 1), 0.15, 0.85))
    return SubjectBox(cx=cx, cy=cy, w=0.3, h=0.5, conf=0.35, label="motion")


def encode_frame_jpeg(frame: np.ndarray) -> bytes:
    """Encode RGB numpy array to JPEG bytes using Pillow or FFmpeg."""
    try:
        from PIL import Image
        import io
        buf = io.BytesIO()
        Image.fromarray(frame, mode="RGB").save(buf, format="JPEG", quality=75)
        return buf.getvalue()
    except Exception:
        h, w = frame.shape[:2]
        cmd = [
            "ffmpeg", "-v", "error",
            "-f", "rawvideo", "-pix_fmt", "rgb24", "-s", f"{w}x{h}", "-i", "-",
            "-frames:v", "1", "-q:v", "6", "-f", "mjpeg", "-",
        ]
        proc = subprocess.run(cmd, input=frame.tobytes(), stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, check=True)
        return proc.stdout


def detect_subjects_gemini_batch(
    frames: list[np.ndarray],
    times: list[float],
    character_hint: str,
    keys: list[str],
    batch_size: int = 8,
) -> list[list[SubjectBox]]:
    """Use Gemini Vision on batches of sampled frames to track any character (human/anime/3D/chibi)."""
    all_results: list[list[SubjectBox]] = [[] for _ in frames]
    target_desc = character_hint.strip() if character_hint.strip() else "the main active speaker or focal character"

    for start_idx in range(0, len(frames), batch_size):
        batch_frames = frames[start_idx : start_idx + batch_size]
        parts: list[dict] = [
            {
                "text": (
                    f"Locate {target_desc} in each numbered video frame (0 to {len(batch_frames) - 1}). "
                    "Also include any secondary speaking character if two characters appear side-by-side. "
                    "Return STRICT JSON ONLY as an array of objects: "
                    '[{"frame": 0, "subjects": [{"cx": 0.50, "cy": 0.42, "w": 0.25, "h": 0.55, "conf": 0.95, "label": "main"}]}]. '
                    "All coordinates cx, cy, w, h must be normalized floats between 0.0 and 1.0 (0=left/top, 1=right/bottom)."
                )
            }
        ]
        for local_i, fr in enumerate(batch_frames):
            jpg_b64 = base64.b64encode(encode_frame_jpeg(fr)).decode("ascii")
            parts.append({"text": f"Frame {local_i} (t={times[start_idx + local_i]:.2f}s):"})
            parts.append({"inlineData": {"mimeType": "image/jpeg", "data": jpg_b64}})

        payload = {
            "contents": [{"parts": parts}],
            "generationConfig": {
                "temperature": 0.1,
                "responseMimeType": "application/json",
            },
        }
        body = json.dumps(payload).encode("utf-8")

        parsed = None
        for model in GEMINI_MODELS:
            for key in keys:
                url = f"https://generativelanguage.googleapis.com/v1beta/models/{model}:generateContent?key={key}"
                req = urllib.request.Request(url, data=body, headers={"Content-Type": "application/json"}, method="POST")
                try:
                    with urllib.request.urlopen(req, timeout=45, context=_SSL_CTX) as resp:
                        data = json.loads(resp.read().decode("utf-8"))
                    text = data["candidates"][0]["content"]["parts"][0]["text"]
                    text = re.sub(r"^```json\s*|\s*```$", "", text.strip())
                    parsed = json.loads(text)
                    break
                except (urllib.error.HTTPError, urllib.error.URLError, KeyError, json.JSONDecodeError, TimeoutError):
                    time.sleep(0.5)
                    continue
            if parsed is not None:
                break

        if isinstance(parsed, list):
            for entry in parsed:
                idx = int(entry.get("frame", -1))
                if 0 <= idx < len(batch_frames):
                    subs: list[SubjectBox] = []
                    for s in entry.get("subjects", []):
                        subs.append(
                            SubjectBox(
                                cx=float(np.clip(float(s.get("cx", 0.5)), 0.0, 1.0)),
                                cy=float(np.clip(float(s.get("cy", 0.45)), 0.0, 1.0)),
                                w=float(np.clip(float(s.get("w", 0.25)), 0.05, 1.0)),
                                h=float(np.clip(float(s.get("h", 0.5)), 0.05, 1.0)),
                                conf=float(np.clip(float(s.get("conf", 0.85)), 0.0, 1.0)),
                                label=str(s.get("label", "character")),
                            )
                        )
                    all_results[start_idx + idx] = subs

    return all_results


def pick_primary_subject(
    subjects: list[SubjectBox],
    prev_cx: float,
    motion_cx: float,
) -> SubjectBox:
    """Choose the best character to frame: favors active motion + size + continuity."""
    if len(subjects) == 1:
        return subjects[0]

    best = subjects[0]
    best_score = -1.0
    for s in subjects:
        area = max(0.01, s.w * s.h)
        motion_bonus = max(0.0, 1.0 - abs(s.cx - motion_cx) * 2.5)
        continuity = max(0.0, 1.0 - abs(s.cx - prev_cx) * 1.5)
        score = (s.conf * 0.45) + (min(area * 4.0, 1.0) * 0.25) + (motion_bonus * 0.20) + (continuity * 0.10)
        if score > best_score:
            best_score = score
            best = s
    return best


def run_tracking(
    times: list[float],
    frames: list[np.ndarray],
    tracker: str,
    character_hint: str,
) -> tuple[list[TrackSample], str]:
    """Run hybrid character tracking across sampled frames."""
    gemini_keys = load_gemini_keys()
    use_gemini = False
    if tracker == "gemini":
        if not gemini_keys:
            raise RuntimeError("Tracker 'gemini' requested but GEMINI_API_KEY is not set in environment or .env")
        use_gemini = True
    elif tracker == "auto" and character_hint.strip() and gemini_keys:
        use_gemini = True

    if use_gemini:
        batch_boxes = detect_subjects_gemini_batch(frames, times, character_hint, gemini_keys)
        samples: list[TrackSample] = []
        prev_cx = 0.5
        for i, fr in enumerate(frames):
            prev_fr = frames[i - 1] if i > 0 else None
            motion_box = detect_motion_saliency(fr, prev_fr)
            subs = batch_boxes[i]
            if subs:
                chosen = pick_primary_subject(subs, prev_cx, motion_box.cx)
            else:
                chosen = motion_box
                subs = [chosen]
            prev_cx = chosen.cx
            samples.append(TrackSample(t=times[i], cx=chosen.cx, cy=chosen.cy, conf=chosen.conf, subjects=subs))
        return samples, "gemini-vision"

    # Choose best local detector once
    local_engine = "motion"
    if tracker in ("auto", "local"):
        if detect_subjects_mediapipe(frames[0]) is not None:
            local_engine = "mediapipe"
        elif detect_subjects_yolo(frames[0]) is not None:
            local_engine = "yolo"
        elif detect_subjects_opencv(frames[0]) is not None:
            local_engine = "opencv-haar"

    samples = []
    prev_cx = 0.5
    miss_count = 0
    for i, fr in enumerate(frames):
        prev_fr = frames[i - 1] if i > 0 else None
        motion_box = detect_motion_saliency(fr, prev_fr)
        subs: Optional[list[SubjectBox]] = None

        if local_engine == "mediapipe":
            subs = detect_subjects_mediapipe(fr)
        elif local_engine == "yolo":
            subs = detect_subjects_yolo(fr)
        elif local_engine == "opencv-haar":
            subs = detect_subjects_opencv(fr)

        if subs:
            chosen = pick_primary_subject(subs, prev_cx, motion_box.cx)
            prev_cx = chosen.cx
            samples.append(TrackSample(t=times[i], cx=chosen.cx, cy=chosen.cy, conf=chosen.conf, subjects=subs))
        else:
            miss_count += 1
            # Keep previous lock if confidence is low, gently drift toward motion
            blended_cx = prev_cx * 0.7 + motion_box.cx * 0.3
            prev_cx = blended_cx
            samples.append(TrackSample(t=times[i], cx=blended_cx, cy=motion_box.cy, conf=motion_box.conf, subjects=[motion_box]))

    # In auto mode, if local detector missed >70% of frames (typical for anime/cartoon/stickman)
    # and GEMINI_API_KEY is available, automatically upgrade to Gemini Vision!
    if tracker == "auto" and local_engine != "motion" and gemini_keys and (miss_count / max(1, len(frames))) > 0.70:
        print("[auto_reframe] Local detector had low hit rate (cartoon/anime?); upgrading to Gemini Vision...", file=sys.stderr)
        return run_tracking(times, frames, "gemini", character_hint)

    return samples, local_engine


def rdp_simplify(points: list[tuple[float, float]], eps: float) -> list[tuple[float, float]]:
    """Ramer-Douglas-Peucker polyline simplification on (t, px) pairs."""
    if len(points) <= 2:
        return points

    t0, y0 = points[0]
    t1, y1 = points[-1]
    dt = max(1e-6, t1 - t0)

    max_dist = -1.0
    max_idx = 0
    for i in range(1, len(points) - 1):
        ti, yi = points[i]
        interp = y0 + (y1 - y0) * ((ti - t0) / dt)
        dist = abs(yi - interp)
        if dist > max_dist:
            max_dist = dist
            max_idx = i

    if max_dist > eps:
        left = rdp_simplify(points[: max_idx + 1], eps)
        right = rdp_simplify(points[max_idx:], eps)
        return left[:-1] + right
    return [points[0], points[-1]]


def detect_two_subject_split(scene_samples: list[TrackSample]) -> Optional[list[float]]:
    """If >= 45% of frames in this scene have 2 well-separated subjects, return [left_cx, right_cx]."""
    lefts: list[float] = []
    rights: list[float] = []
    for s in scene_samples:
        if len(s.subjects) < 2:
            continue
        sorted_subs = sorted(s.subjects, key=lambda b: b.cx)
        l_cx = sorted_subs[0].cx
        r_cx = sorted_subs[-1].cx
        if (r_cx - l_cx) >= 0.25:
            lefts.append(l_cx)
            rights.append(r_cx)
    if len(lefts) >= max(2, int(len(scene_samples) * 0.45)):
        return [float(np.median(lefts)), float(np.median(rights))]
    return None


def solve_camera_plan(
    samples: list[TrackSample],
    scene_cuts: list[float],
    start: float,
    end: float,
    src_w: int,
    src_h: int,
    crop_w: int,
    crop_h: int,
    mode: str,
    smooth: float,
    deadzone: float,
    cut_jump: float,
) -> list[ScenePlan]:
    """Convert raw character tracks into clean per-scene camera plans (smooth pans + smart hard cuts)."""
    boundaries = [start] + [c for c in scene_cuts if start < c < end] + [end]
    max_x = max(0, src_w - crop_w)
    max_y = max(0, src_h - crop_h)
    deadzone_px = deadzone * src_w
    cut_jump_px = cut_jump * src_w

    plans: list[ScenePlan] = []
    plan_idx = 0

    for seg_i in range(len(boundaries) - 1):
        seg_start = boundaries[seg_i]
        seg_end = boundaries[seg_i + 1]
        if seg_end - seg_start < 0.08:
            continue

        seg_samples = [s for s in samples if seg_start <= s.t <= seg_end]
        if not seg_samples:
            cx_px = max_x // 2
            cy_px = max_y // 2
            plans.append(
                ScenePlan(
                    index=plan_idx,
                    start=round(seg_start, 3),
                    end=round(seg_end, 3),
                    layout="single",
                    keyframes=[Keyframe(t=round(seg_start, 3), x=cx_px, y=cy_px), Keyframe(t=round(seg_end, 3), x=cx_px, y=cy_px)],
                )
            )
            plan_idx += 1
            continue

        # Optional 2-character vertical split-screen
        if mode == "split":
            split_centers = detect_two_subject_split(seg_samples)
            if split_centers is not None:
                plans.append(
                    ScenePlan(
                        index=plan_idx,
                        start=round(seg_start, 3),
                        end=round(seg_end, 3),
                        layout="split",
                        keyframes=[],
                        split_centers=[round(split_centers[0], 4), round(split_centers[1], 4)],
                    )
                )
                plan_idx += 1
                continue

        # Convert normalized character centers to clamped crop top-left pixels
        raw_pts: list[tuple[float, float, float]] = []
        for s in seg_samples:
            tx = float(np.clip(s.cx * src_w - crop_w * 0.5, 0.0, float(max_x)))
            ty = float(np.clip(s.cy * src_h - crop_h * 0.5, 0.0, float(max_y)))
            raw_pts.append((s.t, tx, ty))

        # Split into sub-shots on big speaker jumps (auto / cut modes)
        sub_shots: list[list[tuple[float, float, float]]] = [[raw_pts[0]]]
        for pt in raw_pts[1:]:
            prev_t, prev_x, _ = sub_shots[-1][-1]
            jump = abs(pt[1] - prev_x)
            if mode in ("auto", "cut") and jump >= cut_jump_px and (pt[0] - sub_shots[-1][0][0]) >= 0.45:
                sub_shots.append([pt])
            else:
                sub_shots[-1].append(pt)

        for sub_i, sub in enumerate(sub_shots):
            sub_start = seg_start if sub_i == 0 else sub[0][0]
            sub_end = seg_end if sub_i == len(sub_shots) - 1 else sub_shots[sub_i + 1][0][0]
            if sub_end - sub_start < 0.08:
                continue

            if mode == "cut":
                med_x = int(round(float(np.median([p[1] for p in sub]))))
                med_y = int(round(float(np.median([p[2] for p in sub]))))
                kfs = [
                    Keyframe(t=round(sub_start, 3), x=med_x, y=med_y),
                    Keyframe(t=round(sub_end, 3), x=med_x, y=med_y),
                ]
            else:
                # Smooth gimbal follow with deadzone hysteresis
                sm_x = sub[0][1]
                sm_y = sub[0][2]
                xs_pts: list[tuple[float, float]] = [(sub_start, sm_x)]
                ys_vals: list[float] = [sm_y]

                for t_val, tx, ty in sub[1:]:
                    if abs(tx - sm_x) > deadzone_px:
                        sm_x = sm_x + smooth * (tx - sm_x)
                    if abs(ty - sm_y) > deadzone_px:
                        sm_y = sm_y + smooth * (ty - sm_y)
                    xs_pts.append((t_val, sm_x))
                    ys_vals.append(sm_y)

                xs_pts.append((sub_end, sm_x))
                simplified_x = rdp_simplify(xs_pts, eps=4.0)
                med_y = int(round(float(np.median(ys_vals))))
                kfs = [
                    Keyframe(t=round(t_k, 3), x=int(round(np.clip(x_k, 0, max_x))), y=int(np.clip(med_y, 0, max_y)))
                    for t_k, x_k in simplified_x
                ]
                if len(kfs) == 1:
                    kfs.append(Keyframe(t=round(sub_end, 3), x=kfs[0].x, y=kfs[0].y))

            plans.append(
                ScenePlan(
                    index=plan_idx,
                    start=round(sub_start, 3),
                    end=round(sub_end, 3),
                    layout="single",
                    keyframes=kfs,
                )
            )
            plan_idx += 1

    return plans


def build_piecewise_expr(keyframes: list[Keyframe], attr: str, seg_start: float) -> str:
    """Build a compact FFmpeg piecewise-linear expression relative to segment start time (t)."""
    if not keyframes:
        return "0"
    vals = [getattr(k, attr) for k in keyframes]
    if len(set(vals)) == 1:
        return str(vals[0])

    # Build nested if(lt(t, t_next), lerp, ...)
    expr = str(vals[-1])
    for i in range(len(keyframes) - 2, -1, -1):
        t0 = max(0.0, keyframes[i].t - seg_start)
        t1 = max(t0 + 0.001, keyframes[i + 1].t - seg_start)
        v0 = vals[i]
        v1 = vals[i + 1]
        if v0 == v1:
            seg_expr = str(v0)
        else:
            slope = (v1 - v0) / (t1 - t0)
            seg_expr = f"({v0}+{slope:.4f}*(t-{t0:.3f}))"
        expr = f"if(lt(t,{t1:.3f}),{seg_expr},{expr})"
    return expr


def render_plan(
    video_path: str,
    output_path: str,
    info: VideoInfo,
    plans: list[ScenePlan],
    crop_w: int,
    crop_h: int,
    out_w: int,
    out_h: int,
    start: float,
    end: float,
    crf: int,
    target_fps: Optional[float],
    debug_overlay: bool,
) -> None:
    """Render each scene cleanly via FFmpeg, concatenate video, and mux continuous original audio."""
    out_file = Path(output_path)
    out_file.parent.mkdir(parents=True, exist_ok=True)
    fps_val = target_fps if target_fps else info.fps

    with tempfile.TemporaryDirectory(prefix="reframe_") as tmpdir:
        tmp = Path(tmpdir)
        seg_files: list[Path] = []

        for plan in plans:
            seg_dur = max(0.04, plan.end - plan.start)
            seg_out = tmp / f"seg_{plan.index:04d}.mp4"

            if plan.layout == "split" and plan.split_centers and len(plan.split_centers) == 2:
                half_h = out_h // 2
                split_crop_w, split_crop_h = compute_crop_size(info.width, info.height, out_w, half_h)
                max_sx = max(0, info.width - split_crop_w)
                max_sy = max(0, info.height - split_crop_h)
                x_top = int(np.clip(plan.split_centers[0] * info.width - split_crop_w * 0.5, 0, max_sx))
                x_bot = int(np.clip(plan.split_centers[1] * info.width - split_crop_w * 0.5, 0, max_sx))
                y_mid = max_sy // 2
                fc = (
                    f"[0:v]split=2[v1][v2];"
                    f"[v1]crop={split_crop_w}:{split_crop_h}:{x_top}:{y_mid},scale={out_w}:{half_h}:flags=lanczos[top];"
                    f"[v2]crop={split_crop_w}:{split_crop_h}:{x_bot}:{y_mid},scale={out_w}:{half_h}:flags=lanczos[bot];"
                    f"[top][bot]vstack=inputs=2,fps={fps_val:.4f},setsar=1[outv]"
                )
                cmd = [
                    "ffmpeg", "-y", "-v", "error",
                    "-ss", f"{plan.start:.3f}", "-t", f"{seg_dur:.3f}",
                    "-i", video_path,
                    "-filter_complex", fc,
                    "-map", "[outv]",
                    "-an",
                    "-c:v", "libx264", "-preset", "veryfast", "-crf", str(crf),
                    "-pix_fmt", "yuv420p",
                    str(seg_out),
                ]
            else:
                x_expr = build_piecewise_expr(plan.keyframes, "x", plan.start)
                y_expr = build_piecewise_expr(plan.keyframes, "y", plan.start)
                vf_parts = [
                    f"crop=w={crop_w}:h={crop_h}:x='{x_expr}':y='{y_expr}'",
                    f"scale={out_w}:{out_h}:flags=lanczos",
                    f"fps={fps_val:.4f}",
                    "setsar=1",
                ]
                if debug_overlay and out_w == 1080 and out_h == 1920:
                    # Draw 9:16 safe-zone box (x:72..930, y:220..1560)
                    vf_parts.append("drawbox=x=72:y=220:w=858:h=1340:color=yellow@0.5:t=2")
                vf = ",".join(vf_parts)
                cmd = [
                    "ffmpeg", "-y", "-v", "error",
                    "-ss", f"{plan.start:.3f}", "-t", f"{seg_dur:.3f}",
                    "-i", video_path,
                    "-vf", vf,
                    "-an",
                    "-c:v", "libx264", "-preset", "veryfast", "-crf", str(crf),
                    "-pix_fmt", "yuv420p",
                    str(seg_out),
                ]

            proc = subprocess.run(cmd, stdout=subprocess.PIPE, stderr=subprocess.PIPE, check=False)
            if proc.returncode != 0:
                raise RuntimeError(f"FFmpeg failed on scene {plan.index}: {proc.stderr.decode('utf-8', 'ignore')}")
            seg_files.append(seg_out)

        concat_list = tmp / "concat.txt"
        concat_lines = [f"file '{p.as_posix()}'" for p in seg_files]
        concat_list.write_text("\n".join(concat_lines) + "\n", encoding="utf-8")

        video_only = tmp / "video_only.mp4"
        subprocess.run(
            [
                "ffmpeg", "-y", "-v", "error",
                "-f", "concat", "-safe", "0", "-i", str(concat_list),
                "-c", "copy",
                str(video_only),
            ],
            check=True,
        )

        # Mux continuous original audio (zero clicks/pops at visual camera cuts)
        if info.has_audio:
            total_dur = max(0.05, end - start)
            fade_out_start = max(0.0, total_dur - 0.03)
            af = f"afade=t=in:st=0:d=0.03,afade=t=out:st={fade_out_start:.3f}:d=0.03"
            subprocess.run(
                [
                    "ffmpeg", "-y", "-v", "error",
                    "-i", str(video_only),
                    "-ss", f"{start:.3f}", "-t", f"{total_dur:.3f}", "-i", video_path,
                    "-map", "0:v:0", "-map", "1:a:0",
                    "-c:v", "copy",
                    "-af", af,
                    "-c:a", "aac", "-b:a", "192k", "-ar", "48000",
                    "-shortest", "-movflags", "+faststart",
                    str(out_file),
                ],
                check=True,
            )
        else:
            subprocess.run(
                [
                    "ffmpeg", "-y", "-v", "error",
                    "-i", str(video_only),
                    "-c", "copy", "-movflags", "+faststart",
                    str(out_file),
                ],
                check=True,
            )


def save_plan_json(path: str, meta: dict, plans: list[ScenePlan]) -> None:
    payload = {
        "meta": meta,
        "scenes": [asdict(p) for p in plans],
    }
    out = Path(path)
    out.parent.mkdir(parents=True, exist_ok=True)
    out.write_text(json.dumps(payload, indent=2), encoding="utf-8")


def load_plan_json(path: str) -> tuple[dict, list[ScenePlan]]:
    data = json.loads(Path(path).read_text(encoding="utf-8"))
    plans: list[ScenePlan] = []
    for item in data.get("scenes", []):
        kfs = [Keyframe(t=float(k["t"]), x=int(k["x"]), y=int(k["y"])) for k in item.get("keyframes", [])]
        plans.append(
            ScenePlan(
                index=int(item["index"]),
                start=float(item["start"]),
                end=float(item["end"]),
                layout=str(item.get("layout", "single")),
                keyframes=kfs,
                split_centers=item.get("split_centers"),
            )
        )
    return data.get("meta", {}), plans


def build_parser() -> argparse.ArgumentParser:
    p = argparse.ArgumentParser(
        description="AI Character-Tracking Auto-Reframe & Frame-Cut Editor (16:9 -> 9:16 / 1:1 / 4:5)"
    )
    p.add_argument("--input", required=True, help="Input video file (e.g. 16:9 YouTube or raw camera video)")
    p.add_argument("--output", help="Output reframed MP4 path (required unless --plan-only)")
    p.add_argument("--aspect", default="9:16", choices=list(ASPECT_PRESETS.keys()), help="Target aspect ratio (default: 9:16)")
    p.add_argument("--width", type=int, help="Override output width")
    p.add_argument("--height", type=int, help="Override output height")
    p.add_argument("--mode", default="auto", choices=["auto", "track", "cut", "split"], help="Reframe camera mode (default: auto)")
    p.add_argument("--tracker", default="auto", choices=["auto", "local", "gemini", "motion"], help="Character tracker backend (default: auto)")
    p.add_argument("--character", default="", help="Optional character description for Gemini Vision (e.g. 'orange hoodie boy')")
    p.add_argument("--sample-fps", type=float, default=0.0, help="Analysis sample FPS (default: 2.0 local, 1.0 gemini)")
    p.add_argument("--scene-threshold", type=float, default=0.32, help="Scene cut sensitivity 0.15-0.60 (default: 0.32)")
    p.add_argument("--smooth", type=float, default=0.22, help="Pan smoothing factor 0.05-0.60 (lower = smoother, default: 0.22)")
    p.add_argument("--deadzone", type=float, default=0.06, help="Center deadzone ratio 0.02-0.15 to stop jitter (default: 0.06)")
    p.add_argument("--cut-jump", type=float, default=0.28, help="Horizontal jump ratio to trigger hard speaker cut (default: 0.28)")
    p.add_argument("--start", type=float, default=0.0, help="Optional trim start in seconds")
    p.add_argument("--end", type=float, default=0.0, help="Optional trim end in seconds (0 = full duration)")
    p.add_argument("--fps", type=float, default=0.0, help="Override output FPS (0 = keep source FPS)")
    p.add_argument("--crf", type=int, default=19, help="H.264 CRF quality (default: 19)")
    p.add_argument("--save-plan", help="Write computed camera track plan to JSON")
    p.add_argument("--load-plan", help="Load edited camera track plan JSON instead of re-tracking")
    p.add_argument("--plan-only", action="store_true", help="Only analyze and save plan JSON (skip render)")
    p.add_argument("--debug-overlay", action="store_true", help="Draw 9:16 safe-zone guide on output")
    return p


def main() -> int:
    args = build_parser().parse_args()
    if not args.plan_only and not args.output:
        print("Error: --output is required unless --plan-only is set.", file=sys.stderr)
        return 2

    info = probe_video(args.input)
    out_w, out_h = ASPECT_PRESETS[args.aspect]
    if args.width:
        out_w = args.width
    if args.height:
        out_h = args.height

    start = max(0.0, args.start)
    end = info.duration if args.end <= 0 or args.end > info.duration else args.end
    if end <= start:
        print("Error: --end must be greater than --start.", file=sys.stderr)
        return 2

    crop_w, crop_h = compute_crop_size(info.width, info.height, out_w, out_h)

    if args.load_plan:
        _, plans = load_plan_json(args.load_plan)
        engine_used = "loaded-plan"
    else:
        sample_fps = args.sample_fps
        if sample_fps <= 0:
            sample_fps = 1.0 if (args.tracker == "gemini" or args.character.strip()) else 2.0

        # Decode downscaled frames for fast analysis
        analysis_w = 480
        analysis_h = max(2, int(round(analysis_w * info.height / info.width)))
        analysis_h -= analysis_h % 2

        times, frames = decode_sampled_frames(args.input, start, end, sample_fps, analysis_w, analysis_h)
        if not frames:
            print("Error: No frames decoded from input video.", file=sys.stderr)
            return 1

        cuts = detect_scene_cuts(times, frames, threshold=args.scene_threshold)
        samples, engine_used = run_tracking(times, frames, args.tracker, args.character)
        plans = solve_camera_plan(
            samples=samples,
            scene_cuts=cuts,
            start=start,
            end=end,
            src_w=info.width,
            src_h=info.height,
            crop_w=crop_w,
            crop_h=crop_h,
            mode=args.mode,
            smooth=args.smooth,
            deadzone=args.deadzone,
            cut_jump=args.cut_jump,
        )

    meta = {
        "input": args.input,
        "source": {"width": info.width, "height": info.height, "fps": round(info.fps, 3), "duration": round(info.duration, 3)},
        "target": {"aspect": args.aspect, "width": out_w, "height": out_h, "crop_w": crop_w, "crop_h": crop_h},
        "window": {"start": round(start, 3), "end": round(end, 3)},
        "mode": args.mode,
        "tracker": engine_used,
        "sceneCount": len(plans),
    }

    if args.save_plan:
        save_plan_json(args.save_plan, meta, plans)

    if args.plan_only:
        print(json.dumps(meta, indent=2))
        return 0

    render_plan(
        video_path=args.input,
        output_path=args.output,
        info=info,
        plans=plans,
        crop_w=crop_w,
        crop_h=crop_h,
        out_w=out_w,
        out_h=out_h,
        start=start,
        end=end,
        crf=args.crf,
        target_fps=args.fps if args.fps > 0 else None,
        debug_overlay=args.debug_overlay,
    )
    print(json.dumps({**meta, "output": args.output}, indent=2))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
