# Blender MCP 3D & 2.5D Production (`blender-3d-production.md`)

**PRIMARY 3D / 2.5D ENGINE (Antigravity & macOS):** The user has Blender + the **Blender MCP plugin installed and connected in Antigravity**. Whenever Blender MCP is connected, **prefer Blender MCP first** for true 3D and 2.5D scenes (`R9` Khmer 2.5D Tales `ភូមិសប្បាយ`, `R4` Pixar 3D Twist, `R3` Claymation 3D, `Y7` 3D Isometric Diorama, `Y12` What-If 3D Sim, `T2` Local 3D, 3D hardware metaphors, and cinematic 3D hero hooks).

Keep existing 2D/UI engines for crisp code tutorials (`scene.m` / HyperFrames), 2D Stickman/Sitcom (`render_stickman.py` / 2D rigs), and live camera edits (`camera-production.md`).

---

## 1. Decision Rule: When to Use Blender MCP vs. Other Engines

| Use **Blender MCP** (Primary Default When Connected) | **Keep Existing 2D / UI Engines** (Faster / Sharper) |
| --- | --- |
| **Style `R9` (`ភូមិសប្បាយ` Khmer 2.5D Tales):** True 3D Cambodian village / Siem Reap night market sets (red laterite road, golden rice fields, sugar palms, stilt houses, lotus pond, ox-cart, glowing lanterns) with 2D character cutout planes, real EEVEE Next shadows, golden-hour fog, and shallow depth-of-field | **Coding Tutorials & Terminal Spotlights:** Keep Cocoa (`scene.m`) / HyperFrames for pixel-sharp monospace code and syntax highlighting |
| **Styles `R3` Claymation, `R4` Pixar 3D, `Y7` 3D Isometric Diorama, `Y12` What-If 3D Sim, `T2` Local 3D:** Full 3D characters, miniature rooms, tactile clay/PBR shaders, smooth camera orbits | **2D Sitcom (`R1`/`Y9`), Stickman (`T1`), Whiteboard (`Y3`):** Keep 2D rigs and SVG/HyperFrames engines |
| **3D Hardware / System Metaphors & Hero Hooks (0–5s):** RAM sticks, CPU die, server racks, database cylinders, glowing network nodes spliced before 2D code scenes | **Live Camera & Raw Footage (`T4`/`T7`/`T8`):** Keep FFmpeg / `pro_auto_edit.py` |

> **Automatic Fallback Rule:** Check the live Blender MCP connection first (`get_scene_info` / `blender_get_scene_info`). If Blender MCP is not connected, try headless `blender -b --python render_blender.py` (`/Applications/Blender.app/Contents/MacOS/Blender`). Only if Blender is unavailable or fails/exceeds budget, automatically fall back to `cartoon-3d-world.md` (Three.js/Remotion), `pixar-keyframes-motion.md`, or `moderngl-3d-cartoon.md` without blocking delivery.

---

## 2. Antigravity Blender MCP Execution Protocol (4-Step Loop)

When running inside **Antigravity** (or Gemini macOS client) with Blender MCP connected:

1. **Inspect & Prepare Scene First:**
   - Call `get_scene_info` / `blender_get_scene_info` to check active objects, camera, lights, and render engine.
   - Clean up the default startup Cube/Camera/Light if starting a fresh scene (never leave stray test cubes or scratch probes).
   - Configure render settings immediately:
     - Engine: **`BLENDER_EEVEE_NEXT`** (Blender 4.2+; fallback `BLENDER_EEVEE` on 3.x–4.1), Metal GPU, `16–32` render samples, Bloom/Glare + Ambient Occlusion + Soft Shadows enabled.
     - Resolution: `1080×1920` (`9:16` Reels) or `1920×1080` (`16:9` YouTube) at **`30 fps`** (matching `timings.json`).
2. **Build, Shade & Light via MCP:**
   - Use structured MCP tools (`create_mesh`, `apply_material`, `setup_lighting`, `frame_camera`) when available, and `execute_blender_code` / `blender_execute_python` for procedural 3D sets, Principled BSDF materials, volumetric/horizon fog, and `timings.json`-locked keyframes.
   - **Golden-Hour Cambodian Village Preset (`R9` `ភូមិសប្បាយ`):**
     - Warm low-angle Sun light (`#FFB36B`, elevation ~14°, soft shadow angle) + cool sky fill (`#6E8EC4`) + subtle warm amber world fog/mist (`#F6A45B`) for atmospheric depth.
     - Ground: red laterite dirt road (`#BA6440`) cutting through golden rice paddies (`#B8A944`) with procedural sugar palms (`ដើមត្នោត`), wooden Khmer stilt houses (`ផ្ទះខ្មែរ`), lotus pond with glossy water (`Roughness 0.08`), and foreground props (`ox_cart`, `remork`).
     - **2.5D Characters:** Place flat transparent-PNG 2D character cards (e.g., `ពូសុខ` in royal-blue jacket + teal krama, `អាម៉ៅ` in ochre polka shirt + straw hat) as alpha-clipped planes facing the camera with subtle bob/tilt/walk keyframes + real cast shadows onto the 3D laterite road!
   - **Night Market Preset (`cambodia_night_market`):**
     - Deep indigo night sky (`#11182E`), reflective riverside water, wooden market stalls with warm emissive bulbs, and overhead catenary glowing lantern strings (`Emission` strength `4–8`).
3. **Mandatory Viewport Snapshot QA Before Rendering:**
   - Call `get_viewport_screenshot` / `blender_viewport_snapshot` on key beats (e.g., Hero Hook frame, Mid-scene frame, Twist frame) and inspect visually before committing to a full animation render.
   - Check framing inside `9:16` (`y: 1320–1480` reserved for Khmer captions; top-left reserved for the deep-teal & gold `ភូមិសប្បាយ` badge) so no character faces or key props are covered.
4. **Lock to `timings.json` & Batch Render:**
   - Set `scene.frame_start = 0` and `scene.frame_end = timings["totalFrames"] - 1`.
   - Drive camera push-ins, character hops/gestures, and focus highlights directly from `timings.json` clause/animation timestamps ("Say A → Animate A").
   - Render silent H.264 (`MPEG4` / `H264`, `yuv420p`) or PNG sequence into `cache/blender_raw.mp4` (never overwrite `output/` until audio + Khmer captions are composited).

---

## 3. Headless Fallback (`blender -b --python render_blender.py`)

If running outside an active MCP session (e.g., automated CLI batch job):
- Run `/Applications/Blender.app/Contents/MacOS/Blender -b --python render_blender.py` to execute the exact same `bpy` scene script headlessly and export `cache/blender_raw.mp4`.

---

## 4. Mandatory Sync, Khmer Typography & Final Composite Rules

1. **Same Locked Clock (`timings.json`):**
   - Lock `assets/audio/voice.wav` → run `align_captions.py` → verify with `verify_sync.py` **before** keyframing or rendering Blender frames.
2. **CRITICAL — NEVER Render Khmer Text Inside Blender 3D Text Objects:**
   - Blender's built-in 3D font engine does **not** perform HarfBuzz/CoreText Khmer shaping and breaks `្` subscripts and vowels.
   - Use Blender **only** for 3D worlds, 2.5D character cards, props, lighting, and short ASCII/code labels (`C++`, `RAM`, `0x1A`).
   - Composite **all Khmer titles, the top-left `ភូមិសប្បាយ` teal/gold badge, and Live Active Captions (`Kantumruy Pro`)** in the final pass via CoreText / HarfBuzz / FFmpeg overlay over `cache/blender_raw.mp4`.
3. **Final Audio Mix + Mandatory QA:**
   - Mix `assets/audio/voice.wav` (`-16 LUFS`) + `mix.go` SFX/ambience/BGM (`-22` to `-26 dB`) + Khmer overlays into `output/video.mp4` (or `output/reel.mp4`).
   - Run mandatory post-render `verify_sync.py` and `qa_video.py` — **0 errors, 0 warnings** before delivery.
