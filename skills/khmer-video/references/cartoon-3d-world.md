# 2D Card-in-3D World Cartoon (`scripts/render_cartoon3d.py` + `storyboard.json`)

Build vertical `9:16` (`1080×1920`) or horizontal `16:9` (`1920×1080`) `30 fps` story videos with **flat 2D card characters** (3D IK skeleton, planted feet, cylinder-wrapped clothes, light-following face shade, Khmer vowel lip-sync) inside a **painted 3D world** (Three.js + Remotion), controlled from a single clean **`storyboard.json`** inside `$STUDIO/studio/projects/<topic-slug>/`.

Supports both **tech/office skits** and the original **Khmer 2.5D Tales (`ភូមិសប្បាយ`)** style: red laterite dirt road, golden-hour rice fields, sugar palms (`ដើមត្នោត`), wooden stilt houses (`ផ្ទះខ្មែរ`), lotus pond, ox-cart, Siem Reap riverside night market (`ផ្សាររាត្រី`), original character outfits (royal-blue jacket, polka-dot shirts, teal/gold krama), and the signature deep-teal & gold top-left series badge.

> **Engine:** `skills/khmer-video/scripts/render_cartoon3d.py` → `$STUDIO/studio/cartoon-shorts-kit/engine/` (built on MIT-licensed `WinkLore/cartoon-shorts-kit`).

---

## 1. Project Folder Layout (Matches Your Studio)
```text
studio/projects/<parent>/<topic-slug>/
├── assets/
│   ├── script.txt            ← Clean copy-paste TTS script (zero stage directions)
│   ├── script_table.md       ← Scene-by-scene table (Scene #, Action, Spoken Khmer)
│   ├── preview_3panel.png    ← 3-panel style preview (Close-Up | Hero Prop | Wide Set)
│   ├── audio/voice.wav
│   └── subtitles/captions.srt
├── timings.json
├── storyboard.json           ← Easy JSON control (world, cast, props, scenes, camera, poses)
└── output/
    ├── video.mp4
    ├── captions.srt
    ├── thumbnail.png
    └── post.txt
```

---

## 1.5 Animated Shorts Kit Workflow (Preview-First & 100% Free)

Follow this exact 4-stage loop for viral 2D-character-in-3D-world Khmer story shorts (modeled after `animated-shorts-kit` / `3d-stickman-animation-engine`):

1. **2-Question Quick Start (when topic/audio not given):**
   - **Q1 (Story):** Offer 3–4 punchy Khmer comedy/folktale/everyday story ideas (or custom idea).
   - **Q2 (Audio — 100% Free):**
     - **Auto Built-in Khmer TTS (Recommended):** `Charon` `km-KH` automatically.
     - **Google AI Studio Free TTS (Manual Upload):** Deliver `script_table.md` + clean copy-paste TTS block so the user pastes into Google AI Studio (`Gemini Flash TTS`), downloads `.wav`, and drops it in before full render.
     - **Silent / Own Mic Recording.**
2. **Style Preview + Script Gate (Before Full Render):**
   - Build `storyboard.json` and render a **3-panel side-by-side preview** (`assets/preview_3panel.png`: Character Close-Up | Hero 3D Prop/Animal | Wide 3D Set) via `render_cartoon3d.py --preview-3panel`.
   - Write `assets/script_table.md` (Scene #, Visual Action, Spoken Khmer) + `assets/script.txt` (clean copy-paste TTS text with zero stage-direction prefixes).
   - Show the 3-panel preview + script to the user. If using Google AI Studio Free TTS, wait for the user's `.wav` upload; once audio is locked, align `timings.json` and render full video.
3. **Visual Style Blueprint (Viral 2D-in-3D Khmer Comedy Look):**
   - **3D Low-Poly / Stylized Set:** Deep indigo twilight-to-dawn sky + glowing full moon transitioning to warm sunrise, warm terracotta dirt ground, wooden Khmer stilt houses with **warm glowing yellow square windows (`#FFD166`)**, wooden plank fences, wooden stump pedestals, and tall sugar palms.
   - **2D-Card Characters:** Crisp dark-outlined 2D cartoon characters (round bright head, expressive brows/eyes/mouth, distinct hair/glasses for young vs. elder cast, simple colored tunics + dark pants + articulated walking legs & gesturing arms) that pop cleanly against the 3D set.
   - **3D Hero Props & Comic Popups:** Chunky colorful stylized 3D focal props (e.g., rooster on wooden stump) + animated comic overlays (`Zzz` sleep particles, red alarm clock popup `3:00 AM`, sweat drops, exclamation/sound-burst rings).
   - **Clean Outlined Khmer Captions:** Bold white `Kantumruy Pro` text with crisp black outline/stroke centered in the lower third (`y: 1320–1480`, inside `9:16` safe zone) — readable on mobile without heavy boxy backgrounds.
4. **Full Filmstrip Contact-Sheet Visual QA Gate:**
   - Render with `--contact-sheet tmp_contact_sheet.jpg` (generates a 4×4 16-frame grid across the entire short).
   - Visually inspect `tmp_contact_sheet.jpg` via `read_file` to catch lighting flaws, character clipping, framing issues, or broken Khmer captions; fix and re-render before deleting `tmp_contact_sheet.jpg` and delivering `output/video.mp4`.

---

## 2. `storyboard.json` Schema (Easy Control)

### A. Tech / Office Skit Example
```json
{
  "title": "Fix 1 Line",
  "aspect": "9:16",
  "fps": 30,
  "world": "office",
  "timeOfDay": "afternoon",
  "cast": [
    { "id": "dev", "shirt": "#2F62C9", "shirtStyle": "jacket", "accent": "#F2B92E", "hat": "none", "hairColor": "#241E1C" },
    { "id": "friend", "shirt": "#E54826", "shirtStyle": "striped", "hat": "bandana", "hatColor": "#F5B72A" }
  ],
  "props": [
    { "type": "desk", "pos": [0, -1.1] },
    { "type": "laptop", "pos": [0, -1.05], "y": 0.78 },
    { "type": "coffee", "pos": [0.55, -0.95], "y": 0.78 },
    { "type": "server", "pos": [-1.8, -1.6] }
  ],
  "scenes": [
    {
      "id": "hook",
      "startSec": 0.0,
      "endSec": 3.5,
      "camera": { "preset": "push_in", "focus": [0, 0] },
      "characters": [
        { "id": "dev", "pos": [-0.65, 0.2], "pose": "point", "expression": "smug", "talking": true },
        { "id": "friend", "pos": [0.75, 0.3], "pose": "think", "expression": "worried" }
      ]
    }
  ]
}
```

### B. Khmer 2.5D Tales (`ភូមិសប្បាយ`) Preset — Original Signature Recipe
```json
{
  "title": "អាម៉ៅជិះរ៉ឺម៉ក់ទៅផ្សាររាត្រី ភ្លេចកាបូបលុយនៅផ្ទះ",
  "badge": "ភូមិសប្បាយ",
  "badgeColor": "#0F766E",
  "aspect": "9:16",
  "fps": 30,
  "world": "cambodia_village",
  "timeOfDay": "golden_hour",
  "cast": [
    {
      "id": "po_sok",
      "shirt": "#1D4ED8",
      "shirtStyle": "jacket",
      "accent": "#F59E0B",
      "hat": "krama",
      "hatColor": "#0F766E",
      "mustache": true
    },
    {
      "id": "a_mao",
      "shirt": "#D97706",
      "shirtStyle": "polka",
      "accent": "#FEF3C7",
      "hat": "straw",
      "hatColor": "#E8C674",
      "hairColor": "#241E1C"
    }
  ],
  "props": [
    { "type": "ox_cart", "pos": [3.2, -3.8], "rotY": -0.55, "scale": 0.9 },
    { "type": "remork", "pos": [-3.1, -6.4], "rotY": 0.45, "color": "#0F766E" }
  ],
  "scenes": [
    {
      "id": "village_chat",
      "startSec": 0.0,
      "endSec": 4.2,
      "camera": { "preset": "push_in", "focus": [0, 0] },
      "characters": [
        { "id": "po_sok", "pos": [-0.7, 0.4], "endPos": [-0.25, 0.2], "pose": "talk", "expression": "smug", "talking": true },
        { "id": "a_mao", "pos": [0.75, 0.2], "pose": "point", "expression": "smile" }
      ]
    },
    {
      "id": "night_market_twist",
      "startSec": 4.2,
      "endSec": 8.0,
      "timeOfDay": "night",
      "camera": { "preset": "wide", "focus": [0, -1] },
      "characters": [
        { "id": "a_mao", "pos": [0, 0.3], "pose": "panic", "expression": "shocked", "talking": true }
      ]
    }
  ]
}
```
> **Note:** Both `cambodia_village` and `cambodia_night_market` automatically include framing backdrop props (sugar palms, stilt houses, lotus pond / riverside stalls, glowing overhead lantern strings). Use `props` only for extra foreground storytelling props like `ox_cart` or `remork`. Keep your channel identity original with your own recurring cast (`po_sok`, `a_mao`) and deep-teal/gold `"ភូមិសប្បាយ"` badge.

### Supported Controls
| Field | Options |
| --- | --- |
| `badge` / `badgeColor` | Optional top-left rounded-card badge rendered in `Kantumruy Pro` with a gold border (e.g., `"ភូមិសប្បាយ"`, default `"#0F766E"`) |
| `world` | `"office"`, `"cafe"`, `"park"`, `"deck"`, `"stage"`, `"cambodia_village"`, `"cambodia_night_market"` |
| `timeOfDay` | `"afternoon"`, `"dawn"`, `"golden_hour"`, `"night"` (can also override per scene) |
| `cast[].shirtStyle` | `"plain"`, `"striped"`, `"polka"`, `"jacket"` (`accent` sets polka dot color) |
| `cast[].hat` | `"none"`, `"bandana"`, `"krama"`, `"straw"`, `"tricorn"` |
| `props[].type` | `"desk"`, `"laptop"`, `"coffee"`, `"server"`, `"barrel"`, `"crate"`, `"table"`, `"chair"`, `"tree"`, `"lamp"`, `"stilt_house"`, `"sugar_palm"`, `"ox_cart"`, `"lotus_pond"`, `"market_stall"`, `"lantern_string"`, `"remork"` |
| `camera.preset` | `"wide"`, `"medium"`, `"closeup"`, `"low"`, `"high"`, `"push_in"` (or custom `pos`, `endPos`, `target`, `endTarget`, `fov`, `roll`) |
| `characters[].pose` | `"idle"`, `"talk"`, `"point"`, `"wave"`, `"panic"`, `"shrug"`, `"think"`, `"celebrate"`, `"salute"`, `"sit"` |
| `characters[].expression` | `"neutral"`, `"happy"`, `"smile"`, `"laugh"`, `"surprised"`, `"shocked"`, `"angry"`, `"sad"`, `"smug"`, `"worried"` |
| `characters[].endPos` | Set `[x, z]` different from `pos` for automatic planted-feet `stepWalk()` |
| `characters[].talking` | `true` drives Khmer vowel lip-sync (`talkKhmer`) from `timings.json`; mouth closes during pauses |

---

## 3. Multi-Voice Khmer Comedy Dialogue & SFX Workflow
To give your village shorts crisp comedic pacing:
1. **Dialogue split:** Write short, punchy back-and-forth lines (`1–2` sentences per beat) with distinct speaker roles (e.g., narrator, Po Som, Bong Dara, Ming Nary). Keep comedic pauses (`0.25–0.45 s`) between setup and punchline.
2. **TTS synthesis:** Generate each role separately with distinct pitch/voice settings via the studio TTS pipeline (`voice.wav`), concatenate with subtle room-tone gaps, and align to `timings.json` so `talking: true` snaps accurately to each speaker's active lines.
3. **SFX & Ambience layering:** Mix light rural ambience (crickets/birds at dusk for `cambodia_village`, soft crowd hum for `cambodia_night_market`) at `-26 dB` to `-22 dB`, and punctuate reactions (`panic`, `shocked`, `smug`) with crisp pop/whoosh/boing cues aligned to scene cuts.

---

## 4. Commands (AUTO-RUN: Fast Preview → Full Render → QA)

> **MANDATORY REAL-ANIMATION & AUTO-RUN GATE:**
> - **NEVER** fall back to static Ken Burns pan/zoom on still images for `Style R9` / `2D Card-in-3D World`! Characters MUST visibly animate at 30 fps (walking stride legs, articulated gesturing arms, eye blinking, expression swaps, audio-driven Khmer lip-sync, swaying sugar palms, moving remork, fireflies).
> - `render_cartoon3d.py --engine auto` runs **Remotion + Three.js** first and automatically falls back to **`render_folktale_25d.py` (`--engine native25d`)** — a zero-Chromium articulated 2.5D puppet animator using the exact same `storyboard.json` + `timings.json` + `voice.wav` — whenever Chromium is blocked by a macOS/Linux sandbox.
> - When local shell tools are available, **run these commands yourself end-to-end** (`render_cartoon3d.py` → `qa_video.py` → inspect frames). NEVER stop after writing `storyboard.json` and ask the user to run the render command in their terminal.

1. **Pre-render Khmer voice + alignment** (Steps 1–3 in `SKILL.md` → `assets/audio/voice.wav` + `timings.json`).
2. **Fast 3-panel style preview (`--preview-3panel` + `--draft`):**
   ```sh
   python3 "$SKILL/scripts/render_cartoon3d.py" \
     --storyboard storyboard.json \
     --timings timings.json \
     --preview-3panel --draft \
     --out assets/preview_3panel.png
   ```
   *(Or `--still 45 --draft --out assets/preview_f45.png` for a single frame.)*
3. **Full `1080×1920` render + audio mux + 4×4 QA contact sheet:**
   ```sh
   python3 "$SKILL/scripts/render_cartoon3d.py" \
     --storyboard storyboard.json \
     --timings timings.json \
     --audio assets/audio/voice.wav \
     --contact-sheet tmp_contact_sheet.jpg \
     --out output/video.mp4
   ```
   *(Inspect `tmp_contact_sheet.jpg` visually, then delete it before final handoff. Add `--draft` for fast `540×960` test MP4; use `--gl swangle --concurrency 1` if GPU WebGL fails; add `--no-captions` for clean render.)*
4. **Mandatory QA gate:**
   ```sh
   python3 "$SKILL/scripts/qa_video.py" \
     --video output/video.mp4 \
     --audio assets/audio/voice.wav \
     --timings timings.json \
     --srt output/captions.srt
   ```

---

## 5. Advanced Custom 3D Sets (Optional)
If a story needs a custom Three.js set beyond the 7 built-in worlds, add a new branch in `$STUDIO/studio/cartoon-shorts-kit/engine/worlds.ts` or copy `$STUDIO/studio/cartoon-shorts-kit/examples/pirate_ship/` and consult `$STUDIO/studio/cartoon-shorts-kit/references/` (read only the reference for the step you are in).
