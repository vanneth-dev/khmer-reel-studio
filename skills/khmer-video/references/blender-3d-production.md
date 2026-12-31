# Blender MCP Universal Visual Production (`blender-3d-production.md`)

**UNIVERSAL PRIMARY VISUAL ENGINE (Antigravity & macOS):** The user has Blender + the **Blender MCP plugin installed and connected in Antigravity**. Whenever Blender MCP is connected, **use Blender MCP as the primary visual renderer across ALL visual video styles** (`1–8`, `R1–R9`, `Y1–Y14`, `T1–T2`) — from 3D/2.5D worlds and Pixar/Claymation to stylized 2D/Grease Pencil sitcoms, anime cel-shaded scenes, dark editorial data stages, whiteboard sketches, tech hardware visuals, and ambient audiobook backdrops.

Only skip Blender for pure camera/raw-footage/multi-cam editing (`T3`, `T7`, `T8`) and audio-only (`T6`). For coding tutorials (`5`, `R7`, `Y6`), use Blender for 3D hooks, hardware/system metaphors, and 3D stage backdrops while compositing pixel-sharp code/UI overlays (`HyperFrames` / `scene.m` / Chromium) cleanly on top.

---

## 1. All-Style Blender MCP Preset Matrix

| Styles | Blender MCP Visual Approach | Secondary Fallback (Only If Blender Offline) |
| --- | --- | --- |
| **`R9` Khmer 2.5D Tales (`ភូមិសប្បាយ`)** | True 3D Cambodian village or Siem Reap night market (red laterite road, golden rice fields, sugar palms, stilt houses, lotus pond, ox-cart, glowing lanterns) + 2D alpha-clipped character cards (`ពូសុខ`, `អាម៉ៅ`) casting real EEVEE Next shadows + golden-hour mist | `cartoon-3d-world.md` (Three.js/Remotion) |
| **`3`, `8`, `R3` Claymation, `R4` Pixar 3D, `Y7` 3D Isometric, `Y12` What-If 3D Sim, `T2` 3D** | Full 3D characters, miniature rooms, tactile clay/PBR shaders, procedural physics/sims, neon Neo-Phnom Penh, smooth camera orbits | `pixar-keyframes-motion.md` / `moderngl-3d-cartoon.md` |
| **`1`, `7`, `R1` 2D Sitcom, `R8` Fast Loop, `Y2` Flat Vector, `Y9` 2D Sitcom, `T1` Stickman** | Blender **Grease Pencil** or flat toon-shaded 2D/2.5D character rigs on stylized 3D sets with crisp outlines, bouncy keyframes, and real depth/parallax | `2d-story-video.md` / `stickman-animation.md` |
| **`2`, `6`, `R2` Anime, `R5` Science/What-If, `R6` Dark Psych, `Y1` Anime Doc, `Y5` Lo-Fi, `Y8` Noir, `Y11` Dark Comic** | EEVEE Next cel/toon shaders (`ShaderToRGB` + `ColorRamp`), moody rim lighting, volumetric rain/fog/neon, 2.5D parallax layers, cinematic camera push-ins | `creative-style-guide.md` / `khmer-omni-video.md` |
| **`5`, `R7` Tech/AI, `Y3` Whiteboard, `Y4` Dark Editorial, `Y6` Tech Teardown, `Y10` Map Doc** | 3D isometric tech/hardware/data charts, Grease Pencil whiteboard drawings, 3D relief maps & glowing routes — composite crisp code/UI cards (`HyperFrames` / Chromium) over Blender renders where pixel-sharp monospace code is needed | `hyperframes-and-maps.md` / `visual-production.md` |
| **`Y13` Full Audiobook, `Y14` Source Summary** | Calm looping 3D study desk, Khmer wooden veranda, or twilight library rendered in EEVEE Next with subtle camera drift & warm lamp glow behind synced chapters | `youtube-daily-documentary.md` |
| **`T3`, `T6`, `T7`, `T8` (Utility / Live Footage)** | **Skip Blender** (use FFmpeg / `pro_auto_edit.py` / `auto_reframe.py` / TTS-only). Optional: use Blender only for a 3D intro card or thumbnail backdrop (`T5`) | Native utility scripts |

> **Automatic Fallback Rule:** Always check the live Blender MCP connection first (`get_scene_info` / `blender_get_scene_info`). If Blender MCP is not connected, try headless `blender -b --python render_blender.py` (`/Applications/Blender.app/Contents/MacOS/Blender`). Only if Blender is unavailable or fails/exceeds budget, automatically fall back to the style's secondary engine in the table above without blocking delivery.

---

## 2. Antigravity Blender MCP Execution Protocol (4-Step Loop)

When running inside **Antigravity** (or Gemini macOS client) with Blender MCP connected:

1. **Inspect & Prepare Scene First:**
   - Call `get_scene_info` / `blender_get_scene_info` to check active objects, camera, lights, and render engine.
   - Clean up the default startup Cube/Camera/Light if starting a fresh scene (never leave stray test cubes or scratch probes).
   - Configure render settings immediately:
     - Engine: **`BLENDER_EEVEE_NEXT`** (Blender 4.2+; fallback `BLENDER_EEVEE` on 3.x–4.1), Metal GPU, `16–32` render samples, Bloom/Glare + Ambient Occlusion + Soft Shadows enabled.
     - Resolution: `1080×1920` (`9:16` Reels), `1920×1080` (`16:9` YouTube), or `1080×1080` (`1:1`) at **`30 fps`** (matching `timings.json`).
2. **Build, Shade & Light via MCP:**
   - Use structured MCP tools (`create_mesh`, `apply_material`, `setup_lighting`, `frame_camera`) when available, and `execute_blender_code` / `blender_execute_python` for procedural sets, Grease Pencil strokes, Principled/Toon BSDF materials, volumetric/horizon fog, and `timings.json`-locked keyframes.
   - **Golden-Hour Cambodian Village Preset (`R9` `ភូមិសប្បាយ`):**
     - Warm low-angle Sun light (`#FFB36B`, elevation ~14°, soft shadow angle) + cool sky fill (`#6E8EC4`) + subtle warm amber world fog/mist (`#F6A45B`) for atmospheric depth.
     - Ground: red laterite dirt road (`#BA6440`) cutting through golden rice paddies (`#B8A944`) with procedural sugar palms (`ដើមត្នោត`), wooden Khmer stilt houses (`ផ្ទះខ្មែរ`), lotus pond with glossy water (`Roughness 0.08`), and foreground props (`ox_cart`, `remork`).
     - **2.5D Characters:** Place flat transparent-PNG 2D character cards (`ពូសុខ` in royal-blue jacket + teal krama, `អាម៉ៅ` in ochre polka shirt + straw hat) as alpha-clipped planes facing the camera with subtle bob/tilt/walk keyframes + real cast shadows onto the 3D laterite road.
   - **Night Market Preset (`cambodia_night_market`):**
     - Deep indigo night sky (`#11182E`), reflective riverside water, wooden market stalls with warm emissive bulbs, and overhead catenary glowing lantern strings (`Emission` strength `4–8`).
   - **Toon / Anime / Sitcom Preset (`R1`, `R2`, `R6`, `R8`, `Y1`, `Y2`, `Y8`, `Y9`, `Y11`):**
     - Use `ShaderNodeShaderToRGB` → `ShaderNodeValToRGB` (`CONSTANT` interpolation) for crisp 2-tone/3-tone cel shading, Freestyle or Grease Pencil Line Art modifier for ink outlines, and high-contrast rim lights.
3. **Mandatory 3-Panel Style Preview & Filmstrip Contact Sheet QA:**
   - **Before Full Render:** Call `get_viewport_screenshot` / `blender_viewport_snapshot` on 3 key beats (Character Close-Up, Hero 3D Prop, Wide Set) and present alongside `assets/script_table.md` + clean copy-paste TTS script (`assets/script.txt`, ready for built-in Gemini Speech or free Google AI Studio TTS upload) so the user can approve the look and voice before full rendering.
   - Check framing inside safe zones (`9:16` `y: 1320–1480` reserved for bold white black-outlined Khmer captions; top-left reserved for the deep-teal & gold `ភូមិសប្បាយ` badge on `R9`) so no character faces or key props are covered.
   - **After Render:** Generate a 4×4 (16-frame) filmstrip contact sheet (`tmp_contact_sheet.jpg`) via FFmpeg `tile=4x4` and inspect every beat visually before final delivery (delete `tmp_contact_sheet.jpg` after QA).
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
   - Use Blender **only** for 3D/2.5D worlds, Grease Pencil/toon art, character cards, props, lighting, and short ASCII/code labels (`C++`, `RAM`, `0x1A`).
   - Composite **all Khmer titles, the top-left `ភូមិសប្បាយ` teal/gold badge, code/UI overlays, and Live Active Captions (`Kantumruy Pro`)** in the final pass via CoreText / HarfBuzz / Chromium / FFmpeg overlay over `cache/blender_raw.mp4`.
3. **Final Audio Mix + Mandatory QA:**
   - Mix `assets/audio/voice.wav` (`-16 LUFS`) + `mix.go` SFX/ambience/BGM (`-22` to `-26 dB`) + Khmer overlays into `output/video.mp4` (or `output/reel.mp4`).
   - Run mandatory post-render `verify_sync.py` and `qa_video.py` — **0 errors, 0 warnings** before delivery.
