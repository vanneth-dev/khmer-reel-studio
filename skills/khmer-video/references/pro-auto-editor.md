# Pro Multi-Cam Auto-Editor (`T8` — Screen + Face-Cam + Auto Cut, Motion, SFX & CC)

Use this style when the user supplies **raw creator recordings** — e.g., **1 screen recording + 1 face-cam video** (plus optional B-roll clips and BGM) — and wants the AI to **auto-edit like a pro creator editor** from start to finish.

---

## 1. What `T8` Automates End-to-End

1. **Auto Audio-Sync (`--sync-offset auto`):** Aligns `screen.mp4` to `face.mp4` automatically via FFT audio cross-correlation (or accepts an explicit offset in seconds).
2. **Auto Silence & Dead-Air Cut:** Strips awkward pauses (`> 0.35s` in `retention`, `> 0.50s` in `tech`) with `80–120ms` natural breath padding and **`30ms` cosine anti-pop crossfades** on every cut.
3. **Pro Multi-Cam Layout Choreography (`--layout auto`):**
   - **Beat 0 (`0–3s` Hook):** Full-frame Face-Cam with subtle punch-in (`1.00 → 1.08×`) + crisp `pop` SFX to lock viewer attention immediately.
   - **Demo Beats (`2.5–5.0s` rhythm):** Alternates **Split-Screen** (`9:16`: top face-cam + bottom crisp screen), **Picture-in-Picture (PiP)** (screen + framed face-cam bubble inside safe zones), **Face-Cam Punch-Ins** for reactions/key points, and **B-Roll Cutaways** if `--broll` clips are provided.
   - **Closing CTA Beat:** Full-frame Face-Cam pull-back for a warm personal sign-off.
4. **Auto Motion & Animations:** Smooth punch-in / push-out zoom per beat (`--auto-zoom`), plus optional **HyperFrames** / **CoreText** callout cards (`Say A → Animate A`) overlaid on key phrases from `timings.json`.
5. **Auto Studio SFX & Pro Audio Mix:**
   - Synthesizes & locks crisp studio SFX directly to edit beat frames (`whoosh` on layout switches, `click` on screen focus beats, `pop` on hook/punch-ins) at `-16 dB` to `-14 dB`.
   - Levels dry voice to `-16 LUFS`, auto-ducks optional `--bgm` at `-23 dB`, and true-peak limits final master `<= -1.0 dBTP`.
6. **Auto Khmer Karaoke CC (`align_captions.py` + `verify_sync.py`):**
   - Saves clean edited dry voice to `assets/audio/voice.wav` and runs `align_captions.py` automatically to generate `timings.json` + `output/captions.srt`.
   - For `9:16` Reels/Shorts, burn `Kantumruy Pro Bold` karaoke captions inside `y: 1320–1480` (via CoreText / HarfBuzz / HyperFrames — never raw Pillow).

---

## 2. Standard Commands

### A. One-Command Pro Auto-Edit (`9:16` Reel — Screen + Face-Cam)
```sh
python3 "$SKILL/scripts/pro_auto_edit.py" \
  --face assets/raw/face.mp4 \
  --screen assets/raw/screen.mp4 \
  --bgm assets/audio/bgm.mp3 \
  --aspect 9:16 --preset retention --layout auto \
  --save-edl assets/pro_edl.json \
  --output output/reel.mp4
```

### B. YouTube Tech Tutorial (`16:9` — Screen + PiP Face-Cam + B-Roll)
```sh
python3 "$SKILL/scripts/pro_auto_edit.py" \
  --face assets/raw/face.mp4 \
  --screen assets/raw/screen.mp4 \
  --broll assets/raw/broll_1.mp4 assets/raw/broll_2.mp4 \
  --bgm assets/audio/bgm.mp3 \
  --aspect 16:9 --preset tech --layout auto \
  --save-edl assets/pro_edl.json \
  --output output/video.mp4
```

### C. Combine with AI Character Auto-Reframe (`16:9` Face-Cam → `9:16`)
If `face.mp4` is wide `16:9` and the speaker moves around, run `auto_reframe.py` on `face.mp4` first, then feed the tracked vertical face-cam into `pro_auto_edit.py`:
```sh
python3 "$SKILL/scripts/auto_reframe.py" --input assets/raw/face_16x9.mp4 --output assets/raw/face_tracked.mp4 --aspect 9:16 --mode auto
python3 "$SKILL/scripts/pro_auto_edit.py" --face assets/raw/face_tracked.mp4 --screen assets/raw/screen.mp4 --aspect 9:16 --output output/reel.mp4
```

### D. Plan-First Review & Manual Tweak
Run with `--plan-only --save-edl assets/pro_edl.json` to inspect every beat's layout (`face`, `screen`, `split`, `pip`, `broll`), zoom range, and SFX (`whoosh`, `pop`, `click`). Edit `assets/pro_edl.json` if needed, then render with `--load-edl assets/pro_edl.json`.

---

## 3. Mandatory Post-Edit Overlay, QA & Deliverables Gate

1. **Verify Sync:** Run `verify_sync.py` against `assets/audio/voice.wav`, `timings.json`, `output/reel.mp4`, and `output/captions.srt`.
2. **Optional Motion Overlays:** Add animated Khmer key-point badges, arrows, or code highlights synced to `timings.json` via `references/hyperframes-and-maps.md` (keep inside safe zone `x: 72..930`, `y: 220..1560`).
3. **Cut-Boundary & QA Check:** Run `timeline_view.py` + `qa_video.py`, generate high-CTR `output/thumbnail.png` and 1-option `output/post.txt`, and verify `output/` has zero `tmp*` files.
