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

### Quick HyperFrames Workflow (Free 4-Step Motion Graphics Pipeline)

1. **Lock Audio & Captions (`FFmpeg` + `align_captions.py` / Whisper):** Generate native Phnom Penh `Charon` `km-KH` voiceover (`assets/audio/voice.wav`, `-16 LUFS`) and lock exact timestamps in `timings.json` via `align_captions.py` + `verify_sync.py` (never use HyperFrames' generic free voices for Khmer narration).
2. **Optional Reference-Reel Style Cloning (`assets/style_dna.json`):** Drop 1–3 viral reference reels into `assets/refs/`, inspect their frames, and extract a `style_dna.json` locking:
   - **Pacing:** average beat/cut interval (`1.5–2.0s` for `9:16` Shorts).
   - **Captions:** style (`highlight-box`, `karaoke-pill`, or `kinetic-pop`), box/accent color, and vertical safe zone (`y: 1320–1480`).
   - **Palette & Motion Vocabulary:** dark radial stage, glow ring colors, 3D-tilt UI cards, icon pop/burst transitions, and SFX cues.
3. **Scaffold & Customize (`scripts/render_hyperframes.py`):**
   ```sh
   python3 "$SKILL/scripts/render_hyperframes.py" --project . --aspect 9:16 --scaffold
   ```
   Reuse `npx hyperframes` registry blocks (kinetic titles, stat counters, code diffs, glossy UI cards, glowing rings, step stairs) inside `hyperframes/index.html` and lock every beat to `timings.json` (`Say A → Animate A`).
4. **Render, Mux & QA:**
   ```sh
   python3 "$SKILL/scripts/render_hyperframes.py" --project . --aspect 9:16 --audio assets/audio/voice.wav --out output/video.mp4
   python3 "$SKILL/scripts/qa_video.py" --video output/video.mp4 --audio assets/audio/voice.wav --timings timings.json --srt output/captions.srt
   ```
   > **macOS Sandbox Note:** Because headless Chromium is blocked by macOS Seatbelt inside agent sandboxes (`MachPortRendezvousServer`), run `render_hyperframes.py` in the **Cloud VM** or directly in your local Mac terminal.

---

## 3. Viral 3D Map & Documentary Pipeline (`Y10`, `N5`, `Y4` — Johnny Harris / Vox / Fern Video-as-Code Stack)

**HARD QUALITY GATE — NO FAKE PIL MAPS, NO CLUNKY BLENDER:** Never draw crude PIL rectangles/ellipses pretending to be maps, and do NOT default to Blender for map documentaries. Use the real **Video-as-Code Documentary Stack** (**Remotion + MapLibre GL JS / CesiumJS / Three.js + HyperFrames**):

1. **Real 3D Satellite / Vector Globe (`MapLibre GL JS` / `CesiumJS` inside Remotion):**
   - Connect to real map styles & satellite/terrain imagery (Esri World Imagery, MapTiler/OSM vector tiles, Shaded Relief, Carto Dark Matter) with real latitude/longitude coordinates.
   - Drive smooth 3D camera moves (`center`, `zoom`, `pitch: 45–65°`, `bearing`) mathematically via Remotion `useCurrentFrame()` + `interpolate()` / `spring()` (GEOlayers 3 feel with zero manual After Effects keyframing).
   - Extrude real country/region GeoJSON borders, animate glowing dashed trade/water/military routes along real coordinates, and drop crisp HTML/SVG waypoint pins.
2. **Real Archival / Editorial Images & 3D Layered Overlays (No Flat Placeholders):**
   - Layer real high-resolution historical/editorial photos, Vox-style newspaper highlights, 3D CSS-perspective evidence cards, and real verified data charts directly over the live 3D map.
   - Use smooth Ken Burns + subtle depth-of-field/drop-shadow transitions (`spring()` / cubic easing) synced to `timings.json`.
3. **Khmer Typography (`Kantumruy Pro Bold` via Chromium HarfBuzz):**
   - Render all place names, dates, route callouts, and lower-thirds as crisp HTML/CSS overlays (`#D97706` amber / `#F5EFE6` cream on dark translucent glass) — never rely on raw map tile fonts for Khmer labels.
4. **Deterministic Tile Pre-Load & Zero Outro SFX:**
   - Wait for MapLibre `idle` / tile load (`delayRender` / `continueRender`) before capturing each frame so zero blank tiles appear.
   - End cleanly with voice + smooth BGM fade-out only (**ZERO outro sound effects**).
