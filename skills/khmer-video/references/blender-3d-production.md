# Blender App + Sculta 3D Production (`blender-3d-production.md`)

**OPT-IN 3D VIDEO ANIMATION ENGINE (Antigravity & macOS):** Use **Blender** (`/Applications/Blender.app` + official `blender_blender` MCP) **ONLY when the user explicitly requests Blender (`T2`) for real 3D video animation** (keyframed 3D camera moves, rigged character animation, physics/fluid/object motion rendered as 30fps video frames) — **NEVER** use Blender just to render static 3D still images, and do **not** use Blender by default for documentaries, maps (`Y10`/`N5` → use **Remotion + MapLibre GL / CesiumJS**), news, or 2D/UI videos.

Hybrid mixes are encouraged: e.g., **Sculta** builds solid hardware `.glb` props → **Blender App** lights and animates the 3D scene → **HyperFrames/CoreText** composites pixel-sharp Khmer `Kantumruy Pro` captions, code, and chyrons on top (or splice approved **Cloud AI** shots for photoreal B-roll).

---

## 1. All-Style Blender App + Sculta Preset Matrix

> **Mandatory Agent Remark:** At the start and end of every video run, print:
> `Engine Remark: Style <CODE> | Best-Fit: <Engine> | Blender App: <Yes/No> | Sculta: <Yes/No> | Cloud AI: <Yes (model) / No> | Why: <short reason>`

| Styles | Blender App (`blender_blender` MCP) | Sculta (`sculta` CLI/MCP) | Secondary Fallback (Only If Blender Offline) |
| --- | --- | --- | --- |
| **`R9` Khmer 2.5D Tales (`ភូមិសប្បាយ`)** | **Yes** — True 3D Cambodian village or Siem Reap night market (red laterite road, golden rice fields, sugar palms, stilt houses, lotus pond, ox-cart, glowing lanterns) + 2D alpha-clipped character cards (`ពូសុខ`, `អាម៉ៅ`) casting real EEVEE Next shadows + golden-hour mist | **Optional** (solid props like carts/lantern bases) | `cartoon-3d-world.md` (Three.js/Remotion) |
| **`3`, `8`, `R3` Claymation, `R4` Pixar 3D, `R10` 3D Shorts Kit, `Y7` 3D Isometric, `Y12` What-If 3D Sim, `T2` 3D** | **Yes** — Full 3D characters (2D ref → 3D mesh import + **Rigify** skeleton & finger bones), miniature rooms, tactile clay/PBR shaders, procedural physics/fluid sims, neon Neo-Phnom Penh, smooth camera orbits | **Yes** — Fast solid/hard-surface props (`.glb` imported into Blender) | `pixar-keyframes-motion.md` / `moderngl-3d-cartoon.md` |
| **`4` Product Commercial / Hero 3D Ad (`4`, `R4`, `T2`)** | **Yes** — Minimalist studio pedestal + cyclorama backdrop, dramatic 3-point specular/rim lighting, macro product close-ups, optional fluid/splash simulation, smooth 120-frame camera orbit + floating reveal | **Yes** — Solid product shells, pedestals, enclosures, mugs, hardware (`.glb`) | `camera-production.md` / `pro-editing-presets.md` |
| **`1`, `7`, `R1` 2D Sitcom, `R8` Fast Loop, `Y2` Flat Vector, `Y9` 2D Sitcom, `T1` Stickman** | **Yes** — Blender **Grease Pencil** or flat toon-shaded 2D/2.5D character rigs on stylized 3D sets with crisp outlines, bouncy keyframes, and real depth/parallax | **Optional** (hard-surface background props only) | `2d-story-video.md` / `stickman-animation.md` |
| **`2`, `6`, `R2` Anime, `R5` Science/What-If, `R6` Dark Psych, `Y1` Anime Doc, `Y5` Lo-Fi, `Y8` Noir, `Y11` Dark Comic** | **Yes** — EEVEE Next cel/toon shaders (`ShaderToRGB` + `ColorRamp`), Netflix-style 3D documentary B-roll (evidence desks, museum exhibits, volumetric light shafts), moody rim lighting, volumetric rain/fog/neon, cinematic camera push-ins | **Optional** (solid exhibit/desk props) | `creative-style-guide.md` / `khmer-omni-video.md` |
| **`5`, `R7` Tech/AI, `R11` Game/eFootball Tactics, `Y3` Whiteboard, `Y4` Dark Editorial, `Y6` Tech Teardown, `Y10` Map Doc, `N1–N6` News** | **Yes** — 3D isometric tech/hardware/data charts, **3D emerald stadium tactical pitch / game board (`R11`)**, Grease Pencil whiteboard drawings, **3D real-map terrain (real satellite/topographic map textures draped on real DEM elevation meshes + real GeoJSON glowing routes + real images & real data for `Y10`/`N5`)**, 3D news desk/globe — composite crisp Khmer `Kantumruy Pro` cards (`HyperFrames` / CoreText) over Blender renders | **Yes** (`5`, `R7`, `R11`, `Y6`, `N3` — servers, chips, routers, 3D tactical discs/podiums `.glb`) · **No** (others) | `game-tactics-explainer.md` / `hyperframes-and-maps.md` / `visual-production.md` |
| **`Y13` Full Audiobook, `Y14` Source Summary** | **Yes** — Calm looping 3D study desk, Khmer wooden veranda, or twilight library rendered in EEVEE Next with subtle camera drift & warm lamp glow behind synced chapters | **Optional** (desk lamp/book stand props) | `youtube-daily-documentary.md` |
| **`T3`, `T6`, `T7`, `T8` (Utility / Live Footage)** | **No (Skip)** — Use FFmpeg / `pro_auto_edit.py` / `auto_reframe.py` / TTS-only (optional 3D intro/thumbnail `T5` only) | **No (Skip)** | Native utility scripts |

---

## 2. Official Blender Lab MCP (`blender_blender`) Tool Map & Connection Gate

### Connection & Fallback Gate

1. **Check Live Connection First:** Call `get_blendfile_summary_datablocks` or `get_objects_summary` on `blender_blender`.
2. **If Offline / Unreachable:**
   - **Never** run `pip`/`uv` against unrelated PyPI `blender-mcp` or probe ports.
   - Ask the user to open **Blender** (`blender.org/download/`), confirm **Preferences → System → Network → Allow Online Access** is checked, enable the official **Blender Lab MCP** add-on (`blender.org/lab/mcp-server/`), and press **`N`** in the 3D Viewport to start the MCP server.
   - For automated/unattended runs when MCP is offline, try headless `blender -b --python render_blender.py` (`/Applications/Blender.app/Contents/MacOS/Blender`), or automatically fall back to the style's secondary engine above without blocking delivery.

### Exact `blender_blender` Tool Map (Use Purpose-Built Tools Before Raw `bpy`)

| Category | Official MCP Tools | When to Use |
| --- | --- | --- |
| **Scene Inspection** | `get_blendfile_summary_datablocks`, `get_objects_summary`, `get_object_detail_summary`, `get_blendfile_summary_path_info`, `get_blendfile_summary_missing_files` | Always run first to check active objects, collections, materials, visibility, and render engine — never assume scene state |
| **Viewport Focus & Visual QA** | `jump_to_view3d_object_by_name`, `jump_to_tab_by_space_type`, `get_screenshot_of_area_as_image` (`area_ui_type="VIEW_3D"`), `get_screenshot_of_window_as_image`, `render_thumbnail_to_path`, `render_viewport_to_path` | Inspect layout, lighting, framing, and test frames BEFORE committing to full batch rendering |
| **Live API & Manual Docs** | `search_api_docs`, `get_python_api_docs`, `search_manual_docs` | Verify exact Blender 4.x/5.x `bpy` signatures, enums, and shader/EEVEE Next properties before running code |
| **Python Execution (`bpy`)** | `execute_blender_code` (live session — assign JSON-serializable dict to `result`), `execute_blender_code_for_cli` (headless) | Build geometry, shaders, lighting, Rigify rigs, `timings.json` keyframes, and batch renders when no dedicated tool covers the action |

### Non-Negotiable `bpy` Safety Rules

- **NEVER call `bpy.ops.wm.read_factory_settings()`** — it unloads the MCP add-on and drops the live connection. Clear default startup objects cleanly via `bpy.data.objects.remove(obj, do_unlink=True)` instead.
- **Capture object references immediately** on creation (`obj = bpy.context.active_object`) — Blender auto-appends `.001`/`.002` on name collisions, so never look up new objects by assumed name.
- **Explicit mode, active object & selection:** Verify/set `mode` (`OBJECT`/`EDIT`/`POSE`), `view_layer.objects.active`, and `select_set(True)` before every `bpy.ops` call.
- **Depsgraph, scale & rotation hygiene:** Call `bpy.context.view_layer.update()` before reading `matrix_world`; apply scale (`transform_apply(scale=True)`) before booleans, physics, or rigging; check `obj.rotation_mode` before writing rotations; flush `bmesh` edits back to the mesh.

---

## 3. Phased Cinematic Workflow (4-Phase Iterative Loop — Never One-Shot)

Never try to model, shade, rig, animate, and render an entire cinematic scene in one giant script. Split work into **4 clean, verifiable phases** (keeping `execute_blender_code` scripts modular so geometry stays clean and Antigravity usage stays lean):

### Phase 1 — Inspect & Base Layout Blockout (Geometry First)

1. Call `get_blendfile_summary_datablocks` and `get_objects_summary` to inspect the active `.blend` scene.
2. Remove default startup Cube/Camera/Light safely with `bpy.data.objects.remove(..., do_unlink=True)` if starting fresh (never `read_factory_settings()`).
3. Configure target format and frame rate (`1080×1920` `9:16`, `1920×1080` `16:9`, or `1080×1080` `1:1` at **`30 fps`** matching `timings.json`), using real-world meter scale and non-destructive modifiers (`Bevel`, `Subsurf`, `Array`, `Solidify`).
4. Block out the core set, hero props, and camera framing first, then visually verify with `get_screenshot_of_area_as_image(area_ui_type="VIEW_3D")` before adding materials.

### Phase 2 — Materials, PBR Textures, Real Map Imagery & Cinematic Lighting

1. Apply **Principled BSDF** (realistic/product/Pixar) or **Cel/Toon shaders** (`ShaderNodeShaderToRGB` → `ShaderNodeValToRGB` with `CONSTANT` interpolation + Freestyle/Grease Pencil Line Art for anime/sitcom).
2. **Real Images & Real Maps for 3D Documentaries (`Y10`, `N5`, `Y4`, `Y12`):** Never use flat untextured primitive boxes/ellipses as fake maps or 3D props. Drape **real georeferenced satellite/topographic map textures** (Esri World Imagery, OSM, Shaded Relief) onto subdivided **3D elevation/DEM terrain meshes**, extrude **real GeoJSON routes/boundaries**, and mount **real high-resolution historical/editorial images & real verified data** on 3D museum/documentary planes with real depth-of-field and shadows.
3. Add deliberate lighting: 3-point studio setup (warm key + cool rim + soft fill), golden-hour sun + sky fill + subtle atmospheric fog/mist, or Poly Haven / procedural HDRI + PBR surface maps.
4. Inspect the shaded look via `render_thumbnail_to_path` or `get_screenshot_of_area_as_image(area_ui_type="VIEW_3D")` before rigging or animating.

### Phase 3 — Reference-to-3D, Sculta Solid Props & Rigify Character Pipeline

For complex organic characters or custom hero objects that raw Blender primitives cannot sculpt cleanly:

1. **2D Reference First:** Start from a locked 2D character/product reference image (`image-generator` / Nano Banana — clean neutral background, zero text) to anchor proportions and silhouette.
2. **Image-to-3D Mesh (Optional):** Convert the reference into a `.glb`/`.fbx` mesh using free/local **Hunyuan3D-2**, **TRELLIS**, or **TripoSR** (or opt-in paid **Meshy** / **Rodin** only if the user explicitly chooses them), then import cleanly into Blender via `execute_blender_code`.
3. **Hard-Surface / Solid 3D Props via Sculta (`wrong-nebula/sculta` — Agent Usage Rules):**
   - **Division of Labor:** Use **Sculta** for precision hard-surface/solid 3D props (servers, microchips, enclosures, pedestals, brackets, mugs, hardware objects for styles `4`, `5`, `8`, `R4`, `R7`, `Y6`, `Y7`, `N3`) where raw `bpy` face-index scripting breaks after cuts. Use **Blender App (`blender_blender` MCP)** for everything else: scene assembly, PBR/toon materials, lighting, organic/Rigify characters, Grease Pencil, camera motion, and final renders.
   - **Run Command (Auto-Detect):** Use native `sculta` if installed (`which sculta`), else run zero-install via `npx -y sculta-3d` (or use `sculta` MCP tools `eval` / `inspect` / `tx` / `export` if connected).
   - **Step-by-Step Agent Flow:**
     1. Read syntax once via `sculta spec` (or `npx -y sculta-3d spec`).
     2. Write declarative Sculta-Pipe using semantic edge/face selectors (`vertical`, `top_rim`) — Sculta auto-checks manifold geometry and rolls back broken steps.
     3. Build `.glb` + zero-GPU preview image in one command:
        ```sh
        npx -y sculta-3d eval --out assets/models/prop.glb --render tmp_prop.png assets/models/prop.sculta
        ```
        *(Replace `npx -y sculta-3d` with `sculta` if the native binary is installed.)*
     4. Inspect `tmp_prop.png` visually, delete `tmp_prop.png`, then import into the live Blender App via `execute_blender_code`:
        ```python
        bpy.ops.import_scene.gltf(filepath="/abs/path/to/assets/models/prop.glb")
        ```
     5. Apply scale (`transform_apply(scale=True)`) and continue with Phase 2/4 materials, lighting, and `timings.json` animation in Blender.
4. **Auto-Rig with Blender Rigify (Never Guess Raw Joint Weights):** Enable Blender's built-in `rigify` add-on, add and align a human metarig (`bpy.ops.object.armature_human_metarig_add()`), generate the full control rig with finger bones (`bpy.ops.pose.rigify_generate()`), and bind the character mesh with automatic weights (`ARMATURE_AUTO`) so characters can grip props and gesture cleanly.

### Phase 4 — Camera, Animation & "Don't Render Right Away" Pre-Flight Gate

1. **Lock to `timings.json`:** Set `scene.frame_start = 0` and `scene.frame_end = timings["totalFrames"] - 1`. Drive camera moves (smooth orbits, slow push-ins, dolly tracks), character poses/hops, focus highlights (`Say A → Animate A`), and optional fluid/particle simulations directly from `timings.json` beat timestamps.
2. **MANDATORY "Don't Render Right Away" Pre-Flight Check (Before Full Batch Render):**
   - **GPU vs. CPU Hardware Verification:** Always verify GPU acceleration is active before rendering — **never** leave Cycles/EEVEE silently rendering on slow CPU!
     - **EEVEE Next (Fast Default):** `BLENDER_EEVEE_NEXT` (Blender 4.2+; fallback `BLENDER_EEVEE`), Metal GPU on macOS, `16–32` render samples, Ambient Occlusion + Soft Shadows + Glare/Bloom.
     - **Cycles (High-End Product/Cinema):** Explicitly set `cycles.preferences.compute_device_type` (`'METAL'` on macOS, `'OPTIX'`/`'CUDA'` on NVIDIA), enable GPU devices, set `scene.cycles.device = 'GPU'`, enable denoising (`use_denoising = True`), and cap samples (`64–128` for animation).
   - **Inspect 3 Key Beats First:** Scrub `scene.frame_set(...)` to 3 representative beats (Hook / Close-Up, Hero Prop / Action, Wide Set / Climax), inspect via `get_screenshot_of_area_as_image(area_ui_type="VIEW_3D")` and `render_thumbnail_to_path` / `render_viewport_to_path` (checking for clipping, floating geometry, lighting blowout, and safe-zone clearance: `9:16` `y: 1320–1480` clear for captions; top-left clear for `ភូមិសប្បាយ` badge on `R9`). Present the 3-panel style preview alongside `assets/script_table.md` + `assets/script.txt` before committing to full multi-second rendering.
3. **Batch Render & Filmstrip QA:**
   - Render silent H.264 (`MPEG4` / `H264`, `yuv420p`) or PNG sequence into `cache/blender_raw.mp4` (never overwrite `output/` until audio + Khmer captions are composited).
   - Optional 3D web repurpose: export clean `.glb` (`bpy.ops.export_scene.gltf(...)`) when reusing a hero 3D asset in a Three.js / HyperFrames interactive showcase.
   - After render, generate and visually inspect a 4×4 (16-frame) filmstrip contact sheet (`tmp_contact_sheet.jpg` via FFmpeg `tile=4x4`), then delete `tmp_contact_sheet.jpg` after QA.

---

## 4. Reusable Scene & Lighting Presets

- **Golden-Hour Cambodian Village (`R9` `ភូមិសប្បាយ`):** Warm low-angle Sun light (`#FFB36B`, elevation ~14°, soft shadow angle) + cool sky fill (`#6E8EC4`) + subtle warm amber world fog/mist (`#F6A45B`). Red laterite dirt road (`#BA6440`), golden rice paddies (`#B8A944`), procedural sugar palms (`ដើមត្នោត`), wooden Khmer stilt houses (`ផ្ទះខ្មែរ`), lotus pond (`Roughness 0.08`), foreground props (`ox_cart`, `remork`). Place 2D alpha-clipped character cards (`ពូសុខ` in royal-blue jacket + teal krama, `អាម៉ៅ` in ochre polka shirt + straw hat) facing the camera with bob/tilt/walk keyframes + real cast shadows.
- **Cambodian Night Market (`cambodia_night_market`):** Deep indigo night sky (`#11182E`), reflective riverside water, wooden market stalls with warm emissive bulbs, overhead catenary glowing lantern strings (`Emission` strength `4–8`).
- **Cinematic Product Commercial (`4`, `R4`, `T2`):** Seamless cyclorama studio backdrop, sleek matte-dark or brushed-metal pedestal, 3-point specular + rim lighting, macro hero close-ups, optional fluid splash/pour simulation, smooth 120-frame camera orbit + gentle product float.
- **Netflix-Style Documentary B-Roll & 3D Overlays (`Y1`, `Y4`, `Y7`, `Y10`, `N1–N6`):** Moody spotlighted museum exhibit, dramatic evidence/case-file desk, 3D relief map with glowing animated routes, or volumetric light shafts — keeping lower thirds uncluttered for crisp Khmer `Kantumruy Pro` chyron/title overlays composited outside Blender.
- **3D Tactical Stadium Pitch / Game Board (`R11` eFootball & Games):** Night stadium atmosphere (`#09111A`), mowed emerald grass pitch with crisp white lines, corner floodlight glow, 3D tactical disc tokens, smooth camera zooms across Defense → Midfield → Attack — composite position tags (`CB`, `DMF`, `AMF`, `CF`), playstyle badges, animated run/cover arrows, and Khmer `Kantumruy Pro` captions cleanly outside Blender (see [game-tactics-explainer.md](game-tactics-explainer.md)).
- **Toon / Anime / Sitcom (`R1`, `R2`, `R6`, `R8`, `Y1`, `Y2`, `Y8`, `Y9`, `Y11`):** `ShaderNodeShaderToRGB` → `ShaderNodeValToRGB` (`CONSTANT`) for crisp 2-tone/3-tone cel shading, Freestyle or Grease Pencil Line Art modifier for ink outlines, and high-contrast rim lights.

---

## 5. Headless Fallback (`blender -b --python render_blender.py`)

If running outside an active MCP session (e.g., automated CLI batch job or when `execute_blender_code_for_cli` is preferred):

- Run `/Applications/Blender.app/Contents/MacOS/Blender -b --python render_blender.py` to execute the exact same `bpy` scene script headlessly (still enabling GPU and saving a 3-frame preview check first) and export `cache/blender_raw.mp4`.

---

## 6. Mandatory Sync, Khmer Typography & Final Composite Rules

1. **Same Locked Clock (`timings.json`):**
   - Lock `assets/audio/voice.wav` → run `align_captions.py` → verify with `verify_sync.py` **before** keyframing or rendering Blender frames.
2. **CRITICAL — NEVER Render Khmer Text Inside Blender 3D Text Objects:**
   - Blender's built-in 3D font engine does **not** perform HarfBuzz/CoreText Khmer shaping and breaks `្` subscripts and vowels.
   - Use Blender **only** for 3D/2.5D worlds, Grease Pencil/toon art, character rigs/cards, props, lighting, and short ASCII/code labels (`C++`, `RAM`, `0x1A`).
   - Composite **all Khmer titles, lower-thirds, the top-left `ភូមិសប្បាយ` teal/gold badge, code/UI overlays, and Live Active Captions (`Kantumruy Pro`)** in the final pass via CoreText / HarfBuzz / Chromium / FFmpeg overlay over `cache/blender_raw.mp4`.
3. **Final Audio Mix + Mandatory QA:**
   - Mix `assets/audio/voice.wav` (`-16 LUFS`) + `mix.go` SFX/ambience/BGM (`-22` to `-26 dB`) + Khmer overlays into `output/video.mp4` (or `output/reel.mp4`).
   - Run mandatory post-render `verify_sync.py` and `qa_video.py` — **0 errors, 0 warnings** before delivery.
