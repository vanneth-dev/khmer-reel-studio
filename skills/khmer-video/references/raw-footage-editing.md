# Raw Footage Editor & Quick Repurpose (`T7` — Transcript-First EDL + Cut-Boundary QA)

Use this module when editing **raw camera takes, talking-head videos, screen recordings, interviews**, or **quickly trimming/repurposing** an existing `16:9` YouTube video into `9:16` Reels/Shorts — keeping 100% local privacy (no ElevenLabs upload required) and Khmer-safe sync.

---

## 1. Two-Layer Context Architecture (Zero Frame-Dumping)

Never dump raw video frames into context. Edit through two lightweight layers:

1. **Layer 1 — Packed Audio Transcript (`takes_packed.md`):**
   - Extract audio from raw clips in `assets/raw/` via FFmpeg (`16 kHz` mono WAV/MP3) and transcribe with `align_captions.py` (or direct `view_file` audio listening on `~60s` chunks if rate-limited).
   - Pack all takes into a single compact `takes_packed.md` with `[start–end]` phrase timestamps and take IDs (`C001`, `C002`, ...) so the best take of every line can be compared in text.
2. **Layer 2 — On-Demand Visual Filmstrip + Waveform (`timeline_view`):**
   - Only render a compact composite PNG (sampled video frames + audio waveform + timestamp labels) around **ambiguous pauses, retake comparisons, or cut boundaries** (`±0.5s`).

---

## 2. Edit Workflow (`Plan → Confirm → Cut → Self-Eval → Persist`)

1. **Inventory & Propose EDL (Wait for Approval):**
   - Inspect all clips in `assets/raw/` with `ffprobe` (resolution, FPS, audio loudness, duration).
   - Propose a concise **Edit Decision List (EDL)** listing: selected takes, filler/dead-space removals (`អឺ...`, `អាំ...`, false starts, pauses `> 0.6s`), B-roll/overlay insertions, and color/crop plan. Wait for the user's OK before cutting.
2. **Audio-First Cutting & Anti-Pop Fades:**
   - Cut strictly on speech boundaries and natural breath pauses (never mid-syllable).
   - Apply **`30ms` audio crossfades / micro-fades** (`afade` / `acrossfade`) at every cut boundary so there are zero audible clicks or pops.
   - Normalize voice to `-16 LUFS` (`<= -1.5 dBTP`), mix optional BGM (`-22` to `-24 dB` ducked), and master limit `<= -1.0 dBTP`.
   - Keep originals in `assets/raw/` untouched; write all outputs to `output/`.
3. **Optional Overlays & Khmer Captions:**
   - Add animated callouts, lower-thirds, or charts as transparent overlays via **HyperFrames** (`references/hyperframes-and-maps.md`), **Remotion**, or **CoreText**.
   - Lock Khmer captions (`Kantumruy Pro Bold`) to the **post-edit** audio track via `align_captions.py` + `verify_sync.py`.
4. **Cut-Boundary Self-Eval Gate (Mandatory Before Handoff):**
   - Render a cut-boundary inspection strip (`±0.5s` filmstrip + audio waveform) at every splice point in `output/video.mp4`.
   - Check for: sudden visual jump cuts without scale/B-roll cover, audio clipping/pops at splice points, or subtitles overlapping UI/cut boundaries.
   - If any defect is found, fix the EDL and re-render (up to 2 repair passes) before presenting the final file.
5. **Persist Session Memory (`project.md`):**
   - Write/update `<project>/project.md` with the approved EDL, cut timestamps, color filter preset, overlay list, and QA verdict so follow-up edits in a later session pick up seamlessly.

---

## 3. AI Auto-Reframe & Character-Tracking Frame Cut (`16:9 → 9:16` / `1:1` / `4:5`)

Use `scripts/auto_reframe.py` whenever converting landscape `16:9` footage (talking heads, interviews, podcasts, anime, 3D Pixar, or sitcom clips) into `9:16` Reels/Shorts or `1:1` square clips so the camera **automatically follows the active character** instead of a static center crop.

### Hybrid Tracking Backends (`--tracker`)

| Backend | Best For | Requirements |
| :--- | :--- | :--- |
| `auto` *(default)* | General use — tries local AI (`mediapipe` → `ultralytics` YOLO → `opencv` Haar), auto-upgrades to **Gemini Vision** when `--character` is provided or local hit rate `< 30%` (anime/cartoon), and falls back to zero-dep motion/saliency | FFmpeg + NumPy (always works) |
| `local` | 100% free offline real-human tracking (podcasts, vlogs, interviews) | Optional `mediapipe`, `ultralytics`, or `opencv-python` |
| `gemini` | Anime, 3D Pixar, Chibi, Stickman, or picking 1 specific person via `--character "..."` | `GEMINI_API_KEY` in env or `.env` |
| `motion` | Fastest zero-dependency tracking via frame motion + upper-center edge saliency | FFmpeg + NumPy only |

### Camera Modes (`--mode`)

- **`auto` *(default)*:** Smooth gimbal pan with deadzone (`--deadzone 0.06`, no head micro-jitter) when the character walks/moves, plus **instant hard-cut** on scene changes or big speaker jumps (`--cut-jump 0.28`, e.g. left speaker → right speaker).
- **`track`:** Continuous smooth damped follow within each scene; hard-cut only at scene boundaries.
- **`cut`:** Locked jump-cuts between character positions (clean podcast/sitcom switching, zero panning).
- **`split`:** Automatic 2-character vertical split-screen (`1080×960` top + `1080×960` bottom) on scenes where two characters sit side-by-side, switching seamlessly back to full-frame `9:16` on solo shots.

### Standard Commands

1. **Full `16:9 → 9:16` Auto-Reframe (Hybrid Auto):**
   ```sh
   python3 "$SKILL/scripts/auto_reframe.py" \
     --input assets/raw/source_16x9.mp4 \
     --output output/reel.mp4 \
     --aspect 9:16 --mode auto --tracker auto \
     --save-plan assets/reframe_plan.json
   ```
2. **Track a Specific Anime / 3D / Named Character (Gemini Vision):**
   ```sh
   python3 "$SKILL/scripts/auto_reframe.py" \
     --input assets/raw/source_16x9.mp4 \
     --output output/reel.mp4 \
     --aspect 9:16 --mode auto --tracker gemini \
     --character "boy in orange hoodie" \
     --start 12.0 --end 57.0 \
     --save-plan assets/reframe_plan.json
   ```
3. **2-Speaker Podcast / Interview (`split` or `cut`):**
   ```sh
   python3 "$SKILL/scripts/auto_reframe.py" \
     --input assets/raw/podcast_16x9.mp4 \
     --output output/reel.mp4 \
     --aspect 9:16 --mode split --tracker local
   ```
4. **Plan-First Inspection & Manual Tweak Loop:**
   - Run with `--plan-only --save-plan assets/reframe_plan.json` to inspect scene cuts and `(x, y)` keyframes first, adjust any keyframe in JSON, then render with `--load-plan assets/reframe_plan.json`.

### Fast Trim & Highlight Repurpose Workflow (`30–60s` Reel)

- **Quick Trim:** Stream-copy (`-c copy`) for lossless keyframe trims, or re-encode H.264 (`CRF 19`, `+faststart`, `30ms` audio fades) when frame-accurate cuts are needed.
- **YouTube `16:9` → Reel `9:16` Highlight (`30–60s`):**
  1. Pick the highest-retention self-contained segment (`30–60s`) from `captions.srt` / `timings.json`.
  2. Run `scripts/auto_reframe.py` with `--start` / `--end` (`--mode auto` for active character tracking, or `--mode split` for 2 speakers; use crisp `16:9` slide/code inset inside `y: 220..1560` only for screen-share/slide videos).
  3. Re-sync `Kantumruy Pro Bold` karaoke captions inside `y: 1320–1480` via `align_captions.py` + `verify_sync.py`.
  4. Verify with `timeline_view.py` + `qa_video.py`, and export `output/reel.mp4`, `output/thumbnail.png`, `output/captions.srt`, and 1-option `output/post.txt`.
