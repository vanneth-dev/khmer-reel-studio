# HyperFrames HTML Motion Engine & Animated Maps (`R7`, `Y3`, `Y4`, `Y6`, `Y10`)

Use this module when a video needs crisp, deterministic **HTML/CSS/SVG/GSAP motion graphics**, **animated code/UI/data explainers**, **transparent Khmer lower-third overlays**, or **animated 2D/3D map flyovers** (`Y10`).

---

## 1. Engine Router: HyperFrames vs. Remotion vs. Cocoa

| Use Case | Best Engine | Why |
| :--- | :--- | :--- |
| Fast motion graphics, kinetic typography, code diffs, data charts, Vox-style editorial cards (`R7`, `Y3`, `Y4`, `Y6`) | **HyperFrames** (`heygen-com/hyperframes`, Apache-2.0) | Plain HTML/CSS/SVG/GSAP rendered via headless Chromium. Zero React build overhead, ~450+ reusable registry blocks, and native Chromium HarfBuzz shaping for `Kantumruy Pro`. |
| Complex React state/component rigs, 2D character sitcoms (`R1`/`Y9`), or 3D map flyovers (`Y10`) | **Remotion** (`studio/cartoon-shorts-kit` + Remotion Maps) | Full React component tree, MapLibre/Mapbox/CesiumJS integration, and reusable character rig compositions. |
| Lightweight diagram Reels with custom macOS CoreText text overlays or Pixar keyframe zooms | **Cocoa / Swift** (`scripts/render.py`, `render_pixar.m`) | Ultra-fast local macOS rendering with native CoreText Khmer shaping and zero Node dependencies. |

---

## 2. HyperFrames Production Contract (Non-Negotiable Rules)

HyperFrames captures a **paused, seekable timeline frame by frame** in headless Chromium so every render is 100% deterministic. Violating these rules causes silent visual glitches or frozen frames:

1. **Paused & Seekable Timelines Only:** Drive all animations from a deterministic seek function (e.g., GSAP timeline paused at `t = frame / fps` or CSS animation-delay negative-offset seeking). Never use `Date.now()`, `performance.now()`, `setTimeout`, or `requestAnimationFrame` for motion state.
2. **Zero Unseeded Randomness:** Never call `Math.random()` during render; use a seeded PRNG or precomputed keyframes so frame N is identical on every run.
3. **Zero Live Network Calls During Capture:** Bundle `Kantumruy Pro`, `Inter`, and `JetBrains Mono` locally via `@font-face` (`$STUDIO/.video-template/fonts/`), inline SVGs/icons, and stage all images locally before rendering.
4. **Khmer Typography & Safe Zones:**
   - Render all Khmer text via Chromium's native HarfBuzz shaping with `font-family: 'Kantumruy Pro', sans-serif`.
   - Never split Khmer strings mid-grapheme cluster for per-character animations — animate by whole **word** or **clause** locked to `timings.json`.
   - Respect reconciled safe zones: `9:16` (`x: 72..930`, `y: 220..1560`), `16:9` (`60px` outer margin, bottom overlays clear of `y = H - 72`), `1:1` (`72px` margin).
5. **Output Formats:** Render `1920×1080` (`16:9`) or `1080×1920` (`9:16`) at `30 fps` H.264 MP4 (`+faststart`), or export **transparent alpha WebM/MOV** overlays to composite over AI/camera footage in FFmpeg.

### Quick HyperFrames Workflow

1. Lock narration (`assets/audio/voice.wav`) and `timings.json` via `align_captions.py` + `verify_sync.py`.
2. Reuse an existing registry block (`npx hyperframes` catalog: kinetic titles, stat counters, code diffs, charts, callout cards) before hand-coding from scratch.
3. Wire scene/callout triggers directly to `timings.json` timestamps (`Say A → Animate A`).
4. Preview locally, render MP4/overlay, mux mastered audio (`-16 LUFS`, `<= -1.0 dBTP`), and run `qa_video.py`.

---

## 3. Animated Map Documentaries (`Y10` — Remotion Maps / MapLibre / GeoJSON)

Upgrade `Y10` (History, Geopolitics & Forgotten Systems Documentary) from static Ken Burns map images to real animated maps:

- **2D Historical / Route Maps (Tier 0 Local):** Use **MapLibre GL** or **SVG + GeoJSON** inside Remotion or HyperFrames to animate camera pans/zooms, trade routes, border shifts, and pulsing location pins across Cambodia, Southeast Asia, or the world.
- **3D Terrain & Globe Flyovers:** Use **MapLibre 3D terrain** or **CesiumJS** via Remotion Maps (`remotion-maps`) for cinematic elevation flyovers and multi-city journeys.
- **Khmer Map Labels:** Always render place names, dates, and route callouts as clean `Kantumruy Pro Bold` HTML/CoreText overlays (parchment gold `#D97706` / warm cream `#F5EFE6` on dark slate glass) — never rely on raw map tile fonts for Khmer labels.
- **Deterministic Rendering:** Pre-load or locally cache map tiles/GeoJSON styles and wait for `idle`/tile-load before capturing each frame so no blank tiles appear in the final MP4.
