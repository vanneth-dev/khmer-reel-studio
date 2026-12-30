# Khmer News Video Styles (`N1–N6`) — 100% Free Local-First Pack

Dedicated broadcast, breaking, tech, editorial, map, and market news styles for both **`9:16` (`1080×1920`, Reels/Shorts/TikTok/Telegram)** and **`16:9` (`1920×1080`, YouTube News)** — rendered **100% free (`$0`)** using **Blender MCP**, **HyperFrames** (headless Chromium HTML/SVG/GSAP), **MapLibre/Remotion**, and native Phnom Penh **`Charon` (`km-KH`)** voiceover.

## 1. Non-Negotiable News Guardrails

1. **Live Fact Verification Mandatory:** Verify every date, number, quote, location, and official source live before scripting. Log every claim with date + URL in `assets/research.md`. Mark anything unverified `[UNVERIFIED — NEED SOURCE]` and never fabricate breaking news details.
2. **Clean Dry News Voiceover (Zero Outro SFX):**
   - Use **`Charon` (`km-KH`)** in crisp, calm, authoritative-yet-natural Phnom Penh broadcast delivery (`1.0×`).
   - **STRICT:** Never add trailing outro sound effects, broadcast chimes, whooshes, or stingers at the end of a news voiceover. End cleanly on the final spoken word with a brief natural fade (`<= 0.35s` tail).
   - For Telegram / Breaking Flash (`N2`), prefer clean dry speech or ultra-subtle mid-story UI ticks (`-18 dB`) only; for YouTube Desk/Digest (`N1`/`N3`/`N6`), optional low-level newsroom pulse bed (`-26` to `-28 dB` ducked under speech).
3. **Zero AI-Rendered Khmer Text:** Composite all headlines, chyrons, tickers, date stamps, and charts via **HyperFrames** (Chromium), **CoreText**, or **HarfBuzz** using **`Kantumruy Pro Bold`** paired with **`Inter`** for Latin/digits (zero `□□□` tofu boxes).
4. **No Default Signature / Watermark:** Keep corner bugs and footers clean unless the user explicitly asks for a channel name or signature.
5. **Safe Zones & Pacing:**
   - **`9:16` (`30–75s`):** Visual beat every `2.0–3.5s`; top breaking/topic tag at `y: 140–210`; captions at `y: 1320–1480` (`x: 72..930`).
   - **`16:9` (`2–10m`):** Visual beat every `4.5–7.0s`; lower-third chyron at `y: 860–1010`; export `captions.srt` + `00:00` YouTube chapters instead of burning full subtitles.

## 2. Style Catalog (`N1–N6`)

| Code | Style Name | Best Aspect & Length | Primary `$0` Engine | Visual Signature |
| :---: | :--- | :--- | :--- | :--- |
| **`N1`** | **Broadcast News Desk** | `16:9` (`2–8m`) · `9:16` (`45–75s`) | **Blender MCP** (3D studio desk + monitor wall) + **HyperFrames** (lower-third chyron & ticker) | Deep navy `#0B1220` studio, crisp indigo/blue accent `#2563EB`, live date/topic lower-third, calm TV anchor rhythm. |
| **`N2`** | **Breaking News Flash** | `9:16` (`30–60s`) · `16:9` (`45–90s`) | **HyperFrames** (kinetic cards + Ken Burns) + **Blender MCP** (optional 3D alert backdrop) | High-contrast crimson `#DC2626` + navy `#0F172A` `ព័ត៌មានបន្ទាន់` banner, bold 2-line Khmer headline pop, fast 3-beat alert pacing. |
| **`N3`** | **Tech & AI Daily Digest** | `16:9` (`3–10m`) · `9:16` (`45–60s`) | **HyperFrames** (dark editorial UI + spec cards + benchmark bars) + **Blender MCP** (3D stage) | Slate `#0B0F19`, indigo `#4F46E5` & cyan `#06B6D4` highlights, numbered 3-story roundup (`01 / 02 / 03`), clean product/model badges. |
| **`N4`** | **Newspaper & Article Highlighter** | `9:16` (`35–65s`) · `16:9` (`3–8m`) | **HyperFrames** (Vox / Johnny Harris editorial motion) | Warm newsprint `#F7F4EC` (or dark editorial `#111827`), animated article cutout zoom, yellow `#FDE047` / red `#EF4444` marker highlight sweep, source stamp & quote box. |
| **`N5`** | **Geo-Map / World & ASEAN News** | `16:9` (`2–8m`) · `9:16` (`35–65s`) | **Blender MCP** (3D globe/terrain) + **MapLibre / Remotion** (camera zoom, pins, borders) | Smooth map fly-to Cambodia, ASEAN, or global hotspot; animated location pins, route/impact arrows, border glow, bottom timeline bar. |
| **`N6`** | **Economy, Gold & Market Data News** | `9:16` (`35–60s`) · `16:9` (`2–6m`) | **HyperFrames** (animated SVG/GSAP charts & ticker cards) + **Blender MCP** (optional 3D data backdrop) | Crisp white or dark finance grid, KHR/USD/Gold/Fuel/Crypto metric cards, emerald `#059669` / crimson `#DC2626` delta pills, before/after comparison bars. |

## 3. News Script Structures

### A. Short News (`9:16`, `30–60s` — Ideal for `N2`, `N4`, `N5`, `N6`)
1. **`0:00–0:03` — Headline Hook:** State the exact breaking fact or surprising number immediately (no greeting, no `"សួស្តីអ្នកទាំងអស់គ្នា"`).
2. **`0:03–0:18` — Core Fact (`Who / What / Where / When`):** 2–3 crisp, verified Phnom Penh spoken Khmer sentences synced to the main visual/map/article highlight.
3. **`0:18–0:42` — Why It Matters (Cambodia / Viewer Impact):** Concrete takeaway, comparison, or data chart showing how it affects viewers.
4. **`0:42–0:55` — What to Watch Next (Clean Close):** One crisp closing line + clean natural voice drop (zero outro SFX).

### B. Daily Roundup / Broadcast (`16:9`, `3–8m` — Ideal for `N1`, `N3`, `N5`, `N6`)
1. **`0:00–0:12` — Top Headlines Tease:** Fast 3-headline visual preview with numbered cards (`01`, `02`, `03`).
2. **Story 1 → Story 2 → Story 3 (`60–90s` each):** Consistent visual grammar — Story Title Card → Key Visual/Chart/Map → 1-Sentence Takeaway.
3. **Clean Sign-Off:** Brief natural wrap-up + `00:00` YouTube chapter timestamps in `output/post.txt`.

## 4. Hybrid Rendering Recipe (`$0`)

- **With Blender MCP Connected:** Render the 3D news desk (`N1`), 3D globe/terrain (`N5`), or subtle 3D studio lighting stage (`N2`/`N3`/`N6`) in EEVEE Next (`1920×1080` or `1080×1920`, `30 fps`, silent `-an`). Then render transparent-background **HyperFrames** chyrons, tickers, article highlights, and charts on top and composite via FFmpeg locked to `timings.json`.
- **Without Blender MCP (Offline Fallback):** Render the entire news video deterministically in **HyperFrames** (`scripts/render_hyperframes.py`) + **MapLibre** (`references/hyperframes-and-maps.md`) at `30 fps` — 100% crisp Khmer typography, zero cost, zero API limits.
