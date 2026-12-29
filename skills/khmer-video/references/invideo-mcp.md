# InVideo MCP — Optional Cloud NLE, Stock B-Roll & Commercial Tier (`invideo-mcp.md`)

**OPT-IN CLOUD NLE TIER (Do NOT replace Tier 0 Local / Blender MCP):** Use **InVideo MCP** (`https://mcp.invideo.io/mcp` or `invideo` CLI) only when the user explicitly requests InVideo, wants a **live visual NLE timeline** they can tweak by hand or export to **Premiere Pro / Final Cut Pro / DaVinci Resolve**, or needs **licensed stock B-roll, UGC product ads, or multi-model cloud shots** (Veo 3.1, Kling 3.0, Seedance 2.0, Nano Banana Pro, Runway Aleph 2).

For daily Khmer tech tutorials, `R9` `ភូមិសប្បាយ` 2.5D stories, Blender 3D, and zero-cost Reels, keep **Tier 0 Local + Blender MCP** as the default.

---

## 1. When to Use InVideo MCP vs. Local `khmer-video` Engines

| Use **InVideo MCP** (Opt-In Cloud Tier) | Keep **Local + Blender MCP** (Free Default) |
| --- | --- |
| **Client Promos, UGC & Product Ads:** Fast launch videos from product URLs/photos with licensed stock B-roll & AI actors | **Daily Khmer Tech & Coding Reels:** Pixel-sharp code/UI (`HyperFrames`), `$0` cost, instant local renders |
| **Live Collaborative Timeline & NLE Export:** Watch cuts land live in InVideo Editor, tweak any frame, and export to Premiere Pro, Final Cut Pro, or DaVinci Resolve | **Style `R9` (`ភូមិសប្បាយ`), 3D/2.5D & Sitcoms:** Blender MCP / `render_folktale_25d.py` with full character & scene control |
| **Raw Footage Rough Cuts & Color Grading:** Match skin tones, add film grain, duck music to `-14 LUFS`, and drop AI B-roll between interview clips | **Strict Khmer Typography & Phnom Penh Voice:** Native `Charon` `km-KH` voice + HarfBuzz/CoreText `Kantumruy Pro` captions |

---

## 2. Connecting InVideo MCP (Antigravity, Claude Code, Codex, ChatGPT)

InVideo uses signed-in workspace auth (no static API keys to manage):
- **MCP Server URL:** `https://mcp.invideo.io/mcp`
- **CLI Install & Login:**
  ```bash
  curl -fsSL https://agents.invideo.io | sh
  invideo auth login
  invideo project list --json
  ```
- **Headless / Server Device Sign-In:** `INVIDEO_NO_BROWSER=1 invideo auth login`

---

## 3. Mandatory Guardrails When Using InVideo MCP for Khmer Videos

1. **Confirm Paid Credit Spend First:** Every InVideo cloud generation/export consumes workspace credits — always confirm with the user before triggering paid cloud renders or exports.
2. **Keep Native Phnom Penh Khmer Voice (`Charon`):** Generate and lock `assets/audio/voice.wav` first using our studio's native `km-KH` `Charon` TTS pipeline, then upload/import `voice.wav` onto the InVideo timeline rather than relying on InVideo's generic auto-translation voice.
3. **Khmer Caption Safety Gate:** Inspect InVideo's rendered Khmer captions visually for broken subscripts (`្`) or vowel splits. If InVideo's cloud font engine breaks any Khmer cluster, export the clean text-free video (`no captions`) from InVideo and composite `Kantumruy Pro` captions locally via CoreText/HarfBuzz (`FFmpeg` / `libass`).
4. **No Default Signature:** Keep InVideo exports completely clean with zero creator watermark/signature unless explicitly requested.
5. **Local Archival & QA:** Download the final exported `.mp4` into `$STUDIO/studio/projects/<parent>/<topic-slug>/output/video.mp4`, pair it with our dedicated high-CTR `output/thumbnail.png`, `output/captions.srt`, and 1-option `output/post.txt`, and run `verify_sync.py` + `qa_video.py`.
