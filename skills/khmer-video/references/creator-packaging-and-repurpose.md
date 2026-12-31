# Creator Packaging, Retention Pacing & Multi-Platform Repurposing

Load this module during **Step 1 (Packaging & Script)**, **Step 4 (Thumbnail & Pacing)**, and **Step 5 (Publish & Repurpose)** to maximize click-through rate (CTR), average view duration (AVD), and cross-platform reach across **Facebook Reels**, **TikTok**, **YouTube Shorts**, and **YouTube Long**.

---

## 1. Packaging First (Lock Before Writing the Full Script)

70%+ of a video's reach is decided before second 3. Lock all three packaging layers **before** drafting the body of the script:

1. **Title (`< 85` chars, Khmer + English search keywords):** State one clear curiosity gap, transformation, or verdict (for YouTube Shorts, adding 1–2 concise `#hashtags` in the title gives a small ~5% lift).
2. **Thumbnail Concept (`output/thumbnail.png`):** Complementary visual promise — **never** repeat the exact Title text verbatim on the thumbnail.
3. **Sound-Off Frame-0 & 0:00–0:03 Hook Match:** Inspect Frame 0 **with sound OFF** — a viewer must instantly see what's happening and why it's strange/interesting before a single word is spoken (put the craziest/most intriguing moment in second 1 and explain it after; zero throat-clearing intro, zero black frames).

---

## 2. High-CTR Thumbnail Blueprint (1-Second Mobile Squint Test)

Most Cambodian viewers browse on phones where thumbnails render at `~160–220 px` wide. Every `output/thumbnail.png` must pass the **1-Second Squint Test**:

- **Max 3 Focal Elements:**
  1. **1 Hero Visual** (expressive 3D character, clean tool/icon cluster, or sharp before/after visual).
  2. **1 Short Hook Text** (`2–4` words max, ultra-bold `Kantumruy Pro` + `Inter`, high contrast with clean drop shadow or pill).
  3. **1 Optional Proof Badge** (e.g. `2027`, `$0`, `VS`, `NEW`, or a clean arrow/highlight).
- **Zero Clutter:** Never cram paragraphs, tiny UI screenshots, >4 icons without clear grid grouping, or unrequested creator watermarks/signatures.
- **High-Contrast Separation:** Foreground bright/saturated against a darker or cleanly defocused background (`>= 4.5:1` contrast ratio).
- **Aspect Ratios:** `1280×720` or `1920×1080` for `16:9` YouTube; `1080×1920` (centered safe cover in middle `1080×1080` square so profile grid crops cleanly) for `9:16` Reels/TikTok.

---

## 3. Retention Pacing & Pattern-Interrupt Cadence

Static frames kill mobile retention. Keep visual energy moving without chaotic clutter:

| Format | Visual Beat Interval | Motion & Audio Rules |
| :--- | :---: | :--- |
| **TikTok / Reels / Shorts (`9:16`)** | Every **`2.0–3.5s`** | Punch-in zoom (`1.04–1.08×`), card swap, highlight pill, camera angle shift, or Blender camera dolly + subtle whoosh/pop SFX (`-16 dB`). |
| **YouTube Long (`16:9`)** | Every **`5.0–8.0s`** | Scene/diagram reveal, B-roll cut, callout highlight, or chapter card + smooth music swell on chapter transitions. |

- **Story-Driven Length (Never Pad Shorts):** Never stretch a Short just to hit a "magic" 35–60s target — make it **only as long as the story needs and not 1 second longer**.
- **Seamless Loop Ending (Optional for `<= 45s` Reels/TikTok):** Write the final spoken clause so it flows grammatically back into Beat 1 (`Hook`) for natural replays, or end on a crisp punchline/single CTA with zero dead tail (`<= 0.35s` after last word).
- **Single-CTA Rule:** Ask for **one** action only (`Save ទុកប្រើ`, `Comment "..."`, or `Follow មើលវគ្គក្រោយ`). Never stack `"Like, Share, Comment, Follow, Subscribe"`.

---

## 4. Platform-Native Optimization (Cambodia Audience)

| Platform | What Wins | Key Formatting Rule |
| :--- | :--- | :--- |
| **Facebook Reels** | Relatable Khmer dev/AI tips, folktales (`ភូមិសប្បាយ`), clear utility that earns **Shares & Saves** | Strong 0–2s Khmer on-screen headline; clean `CAPTION:` + `FIRST_COMMENT:` link/resource in `post.txt`. |
| **TikTok** | Fastest hook (`0–1s`), punchy pacing (`2s` visual beats), loopable endings, curiosity debates | Zero platform watermarks; captions strictly inside `y: 1320–1480` safe zone (above bottom UI). |
| **YouTube Shorts** | 1-second recognizable repeatable format, Sound-Off Frame-0 hook, story-driven length (no padding), original characters/voice | Clean English + Khmer `TITLE:` (`< 85` chars + optional `#hashtags`); no clutter in right-side button column (`x > 930`). Note: Feb 1, 2027 YPP requires 20M/90d (new) or 10M/90d (ongoing) for Shorts ad share. |
| **YouTube Long (`16:9`)** | Deep tutorials, documentaries, full audiobooks, structured breakdowns (**safer primary YPP ad-revenue engine** — no 10M/90-day cliff) | Export `.srt` (no burned-in subtitles over code) + include `00:00` **Chapters** in `output/post.txt` for videos `>= 90s`. |

---

## 5. 1-to-Many Content Multiplication (Repurpose Ladder)

Never let a high-effort video live only once:

1. **YouTube Long (`16:9`) → 2–3 Viral Shorts (`9:16`):**
   - Pick the top 2–3 self-contained `30–55s` insights or cliffhangers from `timings.json`.
   - Use **`T7` (`scripts/auto_reframe.py`)** or re-render vertical scenes locked to the clipped audio segment + burned-in `Kantumruy Pro` captions.
2. **Series & Binge Architecture:**
   - Group recurring hits into numbered series (`Ep. 1`, `Ep. 2`...) with consistent visual DNA (same Blender lighting/palette/cast) so viewers binge past episodes.
   - Add a 1-line bridge at the end when a follow-up is planned (`វគ្គក្រោយ ខ្ញុំនឹងបង្ហាញ...`).
3. **Weekly Self-Learning Loop:**
   - Log published results in `$STUDIO/studio/analytics/my-reels.csv` and run `scripts/analyze_hooks.py` weekly to double down on winning topics, hooks, and styles.
