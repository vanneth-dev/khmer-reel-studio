---
name: khmer-3d-explainer-shorts
description: Make 100% free ($0) viral vertical 9:16 3D engineering, geography, and disaster-fix explainer Shorts ("Why This Bridge Has No Pillars in the River" one-shot drone Three.js style, zero Blender) in natural Phnom Penh Khmer (or English) using Gemini Text-to-Speech (Charon km-KH default), Khmer writing-guide compliance, audio-verified pause sync, procedural SFX (zero outro SFX), and full khmer-reel-studio export (video.mp4, thumbnail.png, captions.srt, post.txt).
---

# Khmer 3D Explainer Shorts (One-Shot Drone Three.js — `$0` Default)

Create viral vertical **`9:16` (`1080×1920`, `30 fps`)** 3D engineering, geography, and disaster-fix explainer Shorts in one signature style: a bright, toy-realistic 3D diorama world filmed as **one continuous virtual drone shot with zero cuts and zero fades to black**. Objects grow, sink, snap, flash solid colour cues (**RED** = problem, **ORANGE** = fix), and rebuild while the camera glides smoothly, driven by a Khmer (or English) voiceover.

The video is rendered `$0` locally by the offline Three.js engine in `template/` (zero Blender). You only write a fresh `story.js` per video — everything else stays locked so every Short keeps the exact same recognizable visual DNA.

> **Global Studio Rules (Inherited):** All global production rules — **Manual Gate 1 Review**, **Gemini Text-to-Speech (`Charon`, `km-KH`)** default voiceover, `$STUDIO/studio/khmer-kb/00-khmer-writing-style-guide.md` Khmer writing rules, **100% audio-verified alignment**, **Zero Outro SFX**, **No Default Subscribe/Like/Comment CTA**, **No Default Signature/Banner**, **2-level `studio/projects/<parent>/<topic-slug>/output/` export**, and **QA/Viewer-Role review** — are governed by [../khmer-video/SKILL.md](../khmer-video/SKILL.md). This folder is the single source of truth for `R12` 3D Explainer **references/** and offline Three.js **template/** engine code.

---

## Modular Files in This Skill

- [references/style-guide.md](references/style-guide.md) — Frame-by-frame visual DNA, 5-beat arc, continuous drone camera rules, animation language, lighting, and colour-flash system.
- [references/script-guide.md](references/script-guide.md) — Khmer & English pacing (`~2.5 words/sec`), hook formulas, length beat templates, `00-khmer-writing-style-guide.md` rules, and TTS normalization.
- [references/build-guide.md](references/build-guide.md) — `story.js` skeleton, `engine.js` API cheat-sheet, camera recipe, procedural SFX cues, and pre-render QA checklist.
- [references/story-bank.md](references/story-bank.md) — 37+ proven global engineering/geography ideas + Cambodia/ASEAN engineering concepts.
- `template/` — Complete offline Three.js + headless Puppeteer/Playwright + FFmpeg render engine (`engine.js`, `render.js`, `pauses.js`, `index.html`, `story.js`, `examples/pisa_story.js`, `vendor/three.module.js`, `vendor/jsm/objects/Reflector.js`).

---

## Step-by-Step Workflow (Manual Review-First Default)

Follow these steps in order. Unless the user already supplied topic + length + script or explicitly requested `"auto all"`, pause cleanly at each choice / review gate.

### Step 1 — Topic Selection (Top 10 Titles)

If the user has not chosen a topic yet, suggest **10 fresh, fact-based titles** (checking `$STUDIO/studio/projects/` for repeats). Draw from [references/story-bank.md](references/story-bank.md) and mix categories: bridges, dams, canals, towers, tunnels, cities, islands, ships, disasters, and clever fixes (including Cambodia/ASEAN engineering topics when relevant).

Each topic MUST have a physical **`Normal → Problem → Destroy → Fix/Rebuild → Reveal`** arc buildable from clean 3D geometry. Present a numbered table: **# | Title (Khmer + English keyword) | One-Line Hook | Est. Length | Difficulty**. Ask the user to reply with `1–10` or their own topic, then wait.

### Step 2 — Video Length (Story-Driven, Never Padded)

Confirm the chosen topic in one line and offer story-driven length options (see [references/script-guide.md](references/script-guide.md)):

| Option | Length    | Approx. Length   | Beats                                                  |
| :----- | :-------- | :--------------- | :----------------------------------------------------- |
| **1**  | `20–25 s` | `50–65` words    | Hook, normal, problem/failure, fix, reveal             |
| **2**  | `30–40 s` | `75–100` words   | + one extra "why" physics beat and longer reveal orbit |
| **3**  | `45–60 s` | `110–150` words  | + backstory beat and before/after comparison           |
| **4**  | Custom    | `~2.5` words/sec | User specifies seconds (max `90 s`)                    |

Add one line explaining what each length covers for this specific topic, plus the studio defaults (`100% Free $0 Three.js engine`, `9:16`, **Gemini Text-to-Speech `Charon` `km-KH`** default or own audio upload, no watermark/signature). Wait for reply.

### Step 3 — Research, Script, Packaging & Gate 1 Review (STOP Before Voice/Render)

1. **Live Fact Check:** Verify every date, dimension, place, and engineering cause against primary sources and save citations in `assets/research.md`.
2. **Packaging First:** Lock a curiosity-first **Title** (`< 85` chars), **Thumbnail Concept** (`2–4` word complementary Khmer hook, max 3 focal elements), and **Sound-Off Frame-0 Visual Hook** (something impossible/dramatic ALREADY happening at `0:00`).
3. **Khmer Writing & Voiceover Script (`assets/script.txt`):**
   - Follow [references/script-guide.md](references/script-guide.md) and `$STUDIO/studio/khmer-kb/00-khmer-writing-style-guide.md` 100%: crisp, dignified documentary-explainer Khmer (`ដូច្នេះ`, `ប៉ុន្តែ`, `ដោយសារ` — zero comedy slang like `ហ្មង`/`Bro`, zero dummy `វា`, zero `ត្រូវបាន...ដោយ`, zero AI boilerplate `នេះគឺជា...`/`សរុបមក...`, zero generic Subscribe/Like/Comment outro CTA).
   - Short visual sentences (`6–14` words) with natural pause points (`…` or sentence break `។`) at every beat change so the 3D animation snaps cleanly to spoken pauses.
   - Normalize spoken numbers/acronyms cleanly for TTS in `assets/script.txt` while keeping clean display text for captions.
4. **Present Gate 1 Review Pack:**
   - **Title** + **Engine Remark** (`Engine Remark: Style R12 | Best-Fit: Offline Three.js 3D Explainer Engine ($0) | Blender App: No | Cloud AI: No | Why: One-shot continuous drone 3D engineering animation`)
   - **Script Table:** `Time | Spoken Khmer Line | What's On Screen (Camera / Flash / Motion)`
   - **Clean Script Block** (ready for Gemini TTS or user recording)
   - **3D Visual Plan:** World type (`riverValley` / `meadow` / `seaIslands`), main objects, exact **RED** problem flash word, destruction motion, **ORANGE** fix rebuild motion, and final red arrow target.
   - **STOP and wait for user approval** (or user-uploaded `.mp3`/`.wav` if they prefer to record/supply their own voice).

### Step 4 — Continuous Khmer Voiceover & 100% Audio-Verified Timing (`$0`)

- **Default VoiceOver — Gemini Text-to-Speech (`Charon`, `km-KH`):** Generate a clean continuous take at `1.0×` natural Phnom Penh documentary pace (built-in Gemini TTS / `gemini-3.8-flash-tts`, voice `Charon`, `language_code: "km-KH"`). NEVER use `gemini-2.5-flash-preview-tts` and NEVER silently fall back to `edge-tts`. (If the user supplies their own `.mp3`/`.wav`, use it directly.)
- Level voice to `-16 LUFS` (`<= -1.5 dBTP`, `48 kHz` mono WAV at `assets/audio/voice.wav`), never run `silenceremove`.
- **Zero-Guessing Timing:** Run both:
  1. `python3 "$STUDIO/skills/khmer-video/scripts/align_captions.py" --audio assets/audio/voice.wav --script assets/script.txt --engine auto --out-timings timings.json --write-srt assets/subtitles/captions.srt`
  2. `node template/pauses.js assets/audio/voice.wav` (or `audio/voiceover.mp3`) to inspect speech chunks and lock every beat timestamp in `T = {...}` + `DURATION = voiceLength + 0.5`.

### Step 5 — Write `story.js`, Preview Stills, Render Full `1080×1920` MP4 & QA

Full technical guide: [references/build-guide.md](references/build-guide.md).

1. **Workspace Setup:** Resolve the 2-level project folder via:
   ```sh
   python3 "$STUDIO/skills/khmer-video/scripts/organize_project.py" --resolve-path --slug "<topic-slug>" --topic "<topic>" --style "R12"
   ```
   Copy `skills/khmer-3d-explainer-shorts/template/` to a temporary build dir (e.g. `cache/3d_build/`), install `node_modules` once if missing (`npm install`), and link/copy the voiceover to `audio/voiceover.mp3` (or pass `--audio <voice.wav>`).
2. **Write `story.js` from Scratch:** Use `template/story.js` (water/river world) and `template/examples/pisa_story.js` (land world) as patterns. Lock every `T = {...}` beat to real audio pauses, obey [references/style-guide.md](references/style-guide.md), and add mid-story procedural `sfx` cues (`wind`, `groan`, `rumble`, `crack`, `thump`, `splash`, `whoosh`, `ding`, `clank`) — **STRICT ZERO OUTRO SFX** after the final spoken word.
3. **Pre-Render Stills Check (Mandatory):** Render a fast draft slice or capture 6–10 keyframe stills (`node render.js --w 540 --h 960 --from 0 --to 6` or `window.renderAt(t)`). Visually inspect framing, object scale, water reflections, and flash timing; fix anything clipped or floating before full render.
4. **Full Render (`1080×1920`, `30 fps`, H.264 `+faststart`):**
   ```sh
   node render.js --audio "$PROJECT_DIR/assets/audio/voice.wav" --out "$PROJECT_DIR/output/video.mp4"
   ```
   _(If Khmer burned-in subtitles are requested, composite `Kantumruy Pro Bold` inside `y: 1320–1480`; otherwise keep the 3D frame completely clean and ship `output/captions.srt`.)_
5. **Thumbnail, `post.txt` & Automated QA (Same Global Rules as `../khmer-video/SKILL.md`):**
   - Generate a dedicated high-CTR `output/thumbnail.png` (1-Second Mobile Squint Test, max 3 focal elements, bold `2–4` word Khmer hook, zero watermark/signature).
   - Write strict 1-option human `output/post.txt` (no Option A/B, no `===` dividers, `TITLE:` strictly `< 100` chars / target `<= 85`, `TAGS:`, `FIRST_COMMENT:`, `CAPTION:` with 2–3 clean lines + 3–5 hashtags — exact same schema as `../khmer-video/SKILL.md` Step 5.4).
   - Run `verify_sync.py` + `qa_video.py` on `output/video.mp4` and inspect a 4×4 contact sheet + `output/thumbnail.png`. Auto-fix if Viewer-Role score `< 8/10`.
   - Ensure `output/` contains ONLY `video.mp4`, `thumbnail.png`, `captions.srt`, and `post.txt`.

---

## Non-Negotiable Rules

- **One continuous drone camera move from first frame to last.** Zero cuts, zero fades to black.
- **Zero Blender by default.** Everything renders `$0` via offline Three.js (`template/engine.js` + `render.js`).
- **Explain by colour flashes & motion** (`RED` = problem, `ORANGE` = fix, `YELLOW/PINK` = secondary, red sliding arrow at payoff). No text walls on screen.
- **Keep every key structure fully in frame.** Never clip the subject or fly the camera through objects/ground.
- **Zero outro SFX & zero creator banners/watermarks** inside the video or thumbnail unless explicitly requested.
- **Facts must be verified live.** Never fabricate dates, dimensions, or engineering claims.
