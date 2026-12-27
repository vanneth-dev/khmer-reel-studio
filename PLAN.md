> **Status:** Complete — Redesigned `/docs` (`docs/index.html`, `docs/styles.css`, `docs/app.js`), added `.prettierrc`, verified Prettier, links, Go build, and Go tests.

# Khmer Reel Studio — `/docs` User Documentation Redesign Plan

## 1. Current Docs Audit

- **How `/docs` is built & served:**
  - Static HTML site at `docs/index.html` (NOT auto-generated API docs — no separate API reference route needed).
  - Served locally by Go (`internal/server/routes.go`) at `http://127.0.0.1:8787/docs` and `/docs/`, and deployed to GitHub Pages via `.github/workflows/deploy-docs.yml` (`path: docs`).
  - Keeping it as clean static HTML/CSS/JS inside `docs/` (`docs/index.html`, `docs/styles.css`, `docs/app.js`) preserves both local `/docs` serving and GitHub Pages deployment with zero extra build tooling.
- **Prettier:** No `.prettierrc` exists yet; we will add a simple root `.prettierrc` and format only our changed docs files.

### Problems in the Current `docs/index.html`

1. **Missing standard documentation layout:**
   - No left sidebar navigation (only 4 top-bar anchor links).
   - No right-hand **"On this page"** table of contents with scroll tracking.
   - No **search** box or keyboard shortcut (`/` or `⌘K`) to find topics/fixes.
   - No **Previous / Next** section buttons at the bottom of each page/section.
   - No mobile navigation drawer (top-bar links wrap awkwardly on small screens).
   - Monolithic single-scroll layout with wide 1040px cards instead of focused, readable `~720px` reading width.
2. **UI/UX, Bilingual & Accessibility gaps:**
   - **English-only** — no Khmer (`ខ្មែរ`) translation or `ខ្មែរ | EN` language switcher for Cambodian creators.
   - **Light-mode only** — no Dark Mode toggle or `prefers-color-scheme` support.
   - **Khmer clipping risk** — fixed `32px/34px` button heights and tight `1.6` line-height can clip Khmer subscripts (`ជើង`) and upper vowels (`ស្រៈ`).
   - **Keyboard access gaps** — no skip-to-content link, missing `:focus-visible` outlines, no `Escape` to close drawer/search, no `aria-current`.
3. **Outdated & missing content (does not match the real app flow):**
   - **Outdated Install section:** Leads with `Start Khmer Reel Studio.command` and Terminal `chmod +x` instead of the native desktop app (`Khmer Reel Studio.app` on macOS, `.exe` on Windows, Linux bundle), single-instance launch, and auto-open startup.
   - **Missing First-Run Setup Wizard:** Doesn't cover the 4-step **Quick Setup** wizard (Language KM/EN → System & FFmpeg Auto-Install → 1-Click Gemini Sign-In → Optional Channels with **Test Connection**) or **Settings & Setup** (`/settings`).
   - **Missing new Usage flows:** Uses outdated sidebar labels (`Create Video` instead of `Video`, `Settings` instead of `Settings & Setup`), omits the **4-Step Guided Create Reel flow** (`/video`), omits the redesigned **3-Step Autopilot** (`/automation` — Hero Switch → What to Create → When & Where to Post → Summary & Save + Collapsible Advanced/Logs), and omits **Friendly Error Cards** with "Show details".
   - **Missing Update flow:** Zero explanation of the top **Update Available** banner, 1-click **Backup & Update Now** (automatic backup zip in `studio/backups/`, SHA-256 check, and automatic rollback on failure).
   - **Missing visuals & Release Notes:** No UI preview/screenshot placeholders and no **Release Notes** (`v1.0.1`, `v1.0.0`).
   - **Outdated Troubleshooting:** Mixes developer build commands (`./scripts/build-all-platforms.sh`) and old Docker `:8788` steps ahead of real creator issues (FFmpeg auto-install, Gemini reconnect, channel token test, macOS Dock icon refresh).
   - **Hardcoded `http://localhost:8787` links:** Links should resolve dynamically to the current studio origin (falling back to `http://127.0.0.1:8787` on GitHub Pages).

---

## 2. New Sidebar Structure & Wireframe

### Sidebar Structure (Bilingual `EN` / `ខ្មែរ`)

1. **Getting Started**
   - **Overview** — What Khmer Reel Studio does & how the 4-stage flow works (`Install → Setup → Use → Update`)
   - **1. Install & Open** — macOS (`Khmer Reel Studio.app`), Windows, Linux, single-instance launch, data safety
   - **2. Quick Setup (4 Steps)** — Language (`ខ្មែរ | EN`), FFmpeg 1-click auto-install, 1-Click Gemini Sign-In, Optional Channels + Test Connection
2. **Daily Workflow (Usage)**
   - **3. Create a Video (4 Steps)** — Home → Guided 4-step flow (`Idea → Voice → Style → Render & Export`) & Voice TTS Studio
   - **4. Publish & Calendar** — Multi-platform publishing (Facebook Reels, YouTube Shorts, Telegram, TikTok) & ICT Calendar
   - **5. Autopilot (3 Steps)** — Hero ON/OFF switch, Step 1 What to Create, Step 2 When & Where to Post, Step 3 Summary & Save, Advanced & Emergency Stop
   - **6. Settings & Auto-Start** — Settings & Setup (`/settings`), 1-Click Auto-Start on Login, encrypted local storage
3. **Maintenance & Help**
   - **7. Safe Updates & Backups** — Update banner, 1-click Backup & Update, SHA-256 verification, automatic rollback
   - **Troubleshooting** — Plain-language fixes (FFmpeg, Gemini sign-in, Channel tokens, macOS icon reload, already-running window)
   - **Release Notes** — `v1.0.1` and `v1.0.0` highlights

### Simple Wireframe (Desktop & Mobile)

```text
Desktop (>= 1024px)
+------------------------------------------------------------------------------+
| [KR] Khmer Reel Studio Docs   [ Search docs... (/) ]   [ខ្មែរ|EN] [☀/☾] [Open] |
+--------------------+---------------------------------------+-----------------+
| SIDEBAR (250px)    | MAIN CONTENT (max 720px readable)     | ON THIS PAGE    |
|                    |                                       |                 |
| GETTING STARTED    | Getting Started / 1. Install & Open   | • macOS         |
|  • Overview        |                                       | • Windows       |
|  > 1. Install      | # Install & Open Khmer Reel Studio    | • Linux         |
|  • 2. Quick Setup  | Short plain-language intro...         | • Your Data     |
|                    |                                       |                 |
| DAILY WORKFLOW     | [ macOS ] [ Windows ] [ Linux ]       |                 |
|  • 3. Create Video | 1. Open Khmer Reel Studio.app...      |                 |
|  • 4. Publish      | 2. Drag to Applications...            |                 |
|  • 5. Autopilot    |                                       |                 |
|  • 6. Settings     | +-----------------------------------+ |                 |
|                    | | [Labeled UI Visual Placeholder]   | |                 |
| MAINTENANCE & HELP | +-----------------------------------+ |                 |
|  • 7. Safe Updates |                                       |                 |
|  • Troubleshooting | [ ← Previous: Overview ]              |                 |
|  • Release Notes   |             [ Next: Quick Setup → ]   |                 |
+--------------------+---------------------------------------+-----------------+

Mobile (< 1024px)
+----------------------------------------+
| [☰] [KR] Docs  [🔍]  [ខ្មែរ|EN] [☀/☾]  |
+----------------------------------------+
| [ ▸ On this page (collapsible) ]       |
|                                        |
| # Install & Open Khmer Reel Studio     |
| Clean single-column readable content   |
| with full-width OS tabs & steps...     |
|                                        |
| [ ← Previous ]        [ Next → ]       |
+----------------------------------------+
(Tapping [☰] opens accessible slide-over sidebar drawer; Esc or backdrop closes)
```

---

## 3. Tasks

- [x] **Phase 1 — Prettier Config & Docs Architecture:** Add a simple root `.prettierrc` and scaffold `docs/styles.css` + `docs/app.js` + `docs/index.html` with semantic light/dark design tokens, Khmer-safe `Kantumruy Pro` typography (`line-height: 1.75` for Khmer, non-clipping `min-height` controls), accessible keyboard focus states, skip-to-content link, and responsive 3-column layout (sidebar + readable main column + "On this page" TOC + mobile drawer).
- [x] **Phase 2 — Core Flow Content (Bilingual EN & KM):** Write clear, short-sentence, numbered documentation for the real flow (**Overview → 1. Install → 2. Quick Setup → 3. Create Video → 4. Publish & Calendar → 5. Autopilot → 6. Settings & Auto-Start → 7. Safe Updates & Backups**), including OS switcher tabs, crisp labeled UI preview cards/placeholders, Troubleshooting accordion, and Release Notes (`v1.0.1`, `v1.0.0`).
- [x] **Phase 3 — Interactive Docs Features:** Implement instant client-side **Search** (with `/` & `⌘K` keyboard shortcuts and result highlighting), dynamic **"On this page"** scrollspy links, **Previous / Next** section navigation buttons, **Khmer (`ខ្មែរ`) / English (`EN`)** toggle (persisted in `localStorage`), **Light / Dark mode** toggle (persisted + respects system preference), copy-command buttons, and origin-aware "Open Studio" links.
- [x] **Phase 4 — Format, Build & Verification:** Run Prettier check on changed docs files (`docs/index.html`, `docs/styles.css`, `docs/app.js`), verify Go server & tests (`go test ./internal/... ./pkg/...`), test all internal/anchor/section links and search/theme/language/drawer behavior on desktop and mobile widths, update `PLAN.md` status, and summarize changes.
