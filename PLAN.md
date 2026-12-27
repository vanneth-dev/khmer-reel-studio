> **Status:** Complete — All 6 phases implemented, verified (fresh install, legacy migration, and updater backup/rollback tests passing), rebuilt (`frontend/dist`, `gemini-tts-studio`, `Khmer Reel Studio.app`), and bilingual `USER_GUIDE.md` published.

# Khmer Reel Studio — Non-Technical UX/UI, Flow & Packaging Upgrade Plan

## 1. Codebase Audit Summary

- **What the tool does:** All-in-one local Khmer creator studio for AI trend research, Khmer voiceover TTS, 9:16 Reels & 16:9 YouTube video generation, and multi-platform scheduling/publishing (Facebook, YouTube, Telegram, TikTok) — running locally with zero Docker, zero `.env` editing, and zero Chrome extension.
- **Tech Stack (Kept Unchanged):**
  - **Backend:** Go `1.27` pure stdlib (`cmd/server`, `internal/*`, `pkg/studioapp`) + zero-CGO SQLite (`studio/studio.db`)
  - **Frontend:** React `18.3` + TypeScript `5.7` + Vite `6.0` + Tailwind CSS `4.0` + React Router `7` + Lucide icons (`frontend/`)
  - **Desktop Wrapper:** Wails v2 (`desktop/`, native WKWebView / WebView2 / WebKitGTK) + native macOS Cocoa menu bar (`tray_darwin.m`) / Windows & Linux system tray (`tray_other.go`)
  - **CI/CD:** GitHub Actions (`.github/workflows/desktop-release.yml`, `.github/workflows/deploy-docs.yml`)
- **Supported Platforms:** macOS (Apple Silicon `arm64` & Intel `amd64`), Windows (`amd64`), Linux (`amd64`).
- **Required Runtime Dependencies:**
  - `ffmpeg` (video/audio encoding & thumbnails)
  - Google Chrome / Chromium / Edge or bundled Obscura (for 1-Click Gemini Sign-In & Gemini Desktop TTS)
  - Optional: `edge-tts` (free native Khmer neural backup voice)
- **Where User Data Is Saved:**
  - `studio/studio.db` — encrypted settings (AES-256-GCM), schedules, channels, research, activity logs, Gemini account metadata
  - `studio/gemini-auth/<account-id>/` — isolated browser session profile & `cookies.json`
  - `studio/projects/` — generated video projects (`assets/`, `public/audio/`, `output/*.mp4`, `captions.srt`, `post.txt`, `thumbnail.png`)
  - `studio/audio/` and legacy `audio/` — generated voiceover `.mp3` and `.srt` files
  - `memory.json` — learned pronunciation, voice, and content rules
  - `.env` — optional legacy env fallback (auto-imported into encrypted SQLite)

### Pain Points Found (New-User Walkthrough)

1. **Install & Launch:** Double-clicking a second time crashes with `bind: address already in use` instead of focusing the running window; macOS Gatekeeper quarantine blocks unsigned scripts; missing `ffmpeg` only fails mid-render instead of being bundled or auto-installed on first launch.
2. **Setup:** New users land directly on a dense 14-page dashboard with no step-by-step wizard; there is no "Test Connection" button for Facebook/YouTube/Gemini API keys before saving; setup readiness is buried inside Settings.
3. **Usage:**
   - **English-only UI** — no Khmer (`ខ្មែរ`) / English language switch.
   - **Khmer typography clipping risk** — fixed `h-8`/`h-7` buttons, `truncate`, and `line-height: 1.5` can clip stacked Khmer subscripts (`ជើង`) and upper diacritics (`ស្រៈ`).
   - **Fragmented creation flow** — users jump manually across `AI Research` → `Voice Studio` → `Video Studio` → `Publish` without a unified guided flow or preview-before-export step.
   - **Raw technical errors & logs** — users see Go/FFmpeg errors (`AVFilterGraph`, `listen tcp`, HTTP 500) instead of plain-language messages with a fix button and collapsible "Show details".
4. **Update:** Auto-updater verifies SHA-256 and swaps the binary, but does **not** back up `studio.db` / `memory.json` / `gemini-auth` before updating, does **not** auto-rollback if the new binary fails startup health check, and does **not** show an in-app notification banner with short release notes.

---

## 2. Complete Current Feature Checklist (Zero Feature Loss Guarantee)

Every existing feature below will remain 100% intact and accessible:

1. **Overview Dashboard (`/`)** — studio health, counts, quick launch, recent activity
2. **Video Studio (`/video`)** — 9:16 & 16:9 video generation, 10 visual styles, Gemini Task Web Session & local agents, captions, thumbnails
3. **Voice TTS Studio (`/voice`)** — Gemini Desktop App TTS (default, no API key), Native Khmer Neural TTS backup (`Piseth`/`Sreymom`), Gemini API TTS backup, 15+ Khmer speaking style presets, audio library & player
4. **Projects / Library (`/projects`)** — browse, inspect, preview, and manage generated video projects and outputs
5. **Multi-Platform Publish (`/publish`, `/facebook`, `/youtube`)** — publish & schedule to Facebook Reels, YouTube Shorts, Telegram, and TikTok
6. **Publishing Calendar (`/calendar`)** — Cambodia ICT (`Asia/Phnom_Penh`) schedule calendar
7. **Autopilot / Automation (`/automation`)** — automated recurring video & publishing campaigns
8. **AI Research (`/research`)** — zero-API-key Gemini trend, topic, and hook research
9. **Connected Channels (`/accounts`)** — manage Facebook Pages, YouTube Channels, Telegram, TikTok destinations
10. **Analytics (`/analytics`)** — post performance & hook audit metrics
11. **Gemini Auth (`/gemini-auth`)** — 1-Click Sign-In, multi-account support, Obscura/Chrome engine selection, keep-alive worker, Task tab + auto project path
12. **Memory Rules (`/memory`)** — manage learned Khmer voice, pronunciation, and content rules (`memory.json`)
13. **Activity & Audit Logs (`/logs`)** — local activity history
14. **Settings, Auto-Start, Auto-Update & Docs (`/settings`, `/docs`)** — AES-256-GCM encrypted SQLite settings, 1-Click Auto-Start on Login, Desktop Auto-Update, offline/online docs
15. **Native Desktop App (`desktop/`)** — Wails v2 window, startup splash, background running, macOS menu bar & Windows/Linux system tray

---

## 3. Current Flow vs. New Flow

| Stage       | Current Flow                                                                                                                      | New Non-Tech Flow                                                                                                                                                                                                                                                                                                                                                                                                 |
| ----------- | --------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Install** | Download repo/zip, deal with `.command`/`.bat` permissions, install `ffmpeg` manually, risk port `8787` collision on double-click | Download 1 native installer/bundle (`.dmg`/`.app` on macOS, `.exe` on Windows, `.AppImage` on Linux). Single-instance guard focuses the already-open window instead of crashing. Auto-detects or downloads `ffmpeg` automatically on first run.                                                                                                                                                                   |
| **Setup**   | Land on full 14-item dashboard; hunt for Gemini Auth & Settings; save keys blindly with no test                                   | Friendly 4-step **First-Run Setup Wizard** (Language KM/EN → System & FFmpeg Auto-Check → 1-Click Gemini Sign-In → Optional Channels with live **Test Connection** button). Existing users with data skip straight to Home automatically.                                                                                                                                                                         |
| **Usage**   | Jump between 4 separate pages; read raw FFmpeg logs; English-only UI; dense sidebar                                               | Clean **Home Screen** with 1 big **"Create New Reel"** action + recent projects + status bar. Guided **4-Step Create Flow** (1. Topic/Script → 2. Voice & Style with audio preview → 3. Video Preview & Captions → 4. Export / Publish) with visual progress bars, helpful empty states, KM/EN switch, and friendly error cards with **"Show details"**. Power tools stay cleanly organized under **More Tools**. |
| **Update**  | Manual check in Settings; swaps binary with no data backup or rollback                                                            | Automatic background check shows a top **Update Available** banner with short release notes. **Update Now (1 Click)** backs up `studio.db` + `memory.json` + auth, downloads & verifies SHA-256, restarts, verifies health, and **auto-rolls back** to the previous version + backup if anything fails.                                                                                                           |

---

## 4. Simple Wireframes of Main Screens

### A. Home Screen (Clear, Calm, Action-First)

```
+-----------------------------------------------------------------------+
| [KR] Khmer Reel Studio     [Home] [Create] [Library] [Schedule] [More]|
|                            [ខ្មែរ | EN]  [ICT 23:45]  [Update Badge]  |
+-----------------------------------------------------------------------+
|  [Banner when update available: v1.1.0 ready — View Notes | Update]   |
|                                                                       |
|  Welcome back! Ready to make your next Reel?                          |
|  +---------------------------------+  +-----------------------------+ |
|  |  + Create New Reel (Primary)    |  | Quick Status                | |
|  |  Guided 4-step Khmer video flow |  | ● Gemini Connected          | |
|  |                                 |  | ● Video Engine Ready        | |
|  |  [Voice Only]  [AI Ideas]       |  | ● Auto-Start: On            | |
|  +---------------------------------+  +-----------------------------+ |
|                                                                       |
|  Recent Projects (or friendly empty state with 1-click sample)        |
|  +------------------+  +------------------+  +------------------+     |
|  | [Thumb] Reel #1  |  | [Thumb] Reel #2  |  | [Thumb] Reel #3  |     |
|  | Ready · Publish  |  | Rendering 65%    |  | Draft · Edit     |     |
|  +------------------+  +------------------+  +------------------+     |
+-----------------------------------------------------------------------+
```

### B. First-Run Setup Wizard (4 Short Steps, Safe Defaults)

```
+-----------------------------------------------------------------------+
|  Khmer Reel Studio — Quick Setup        Step 2 of 4  [=====>      ]   |
+-----------------------------------------------------------------------+
|  1. Language (ខ្មែរ / English)   [✓]                                  |
|  2. System Check (Auto-fix FFmpeg & Chrome)   [● Active]              |
|  3. Connect Gemini (1-Click Sign In — No API Key)                     |
|  4. Optional Channels (Facebook / YouTube + [Test Connection])        |
+-----------------------------------------------------------------------+
|  Checking your computer...                                            |
|   ● Local Storage (Encrypted) .................... Ready              |
|   ● Video Engine (FFmpeg) ........................ [Auto-Install]     |
|   ● Browser for 1-Click Sign In .................. Ready              |
|                                                                       |
|  [Back]                                        [Skip]  [Continue →]   |
+-----------------------------------------------------------------------+
```

### C. Step-by-Step Create Reel Flow (With Preview & Progress)

```
+-----------------------------------------------------------------------+
|  Create New Reel     (1) Idea & Script → (2) Voice → (3) Preview → (4) Export
+-----------------------------------------------------------------------+
|  Step 3: Preview Before Export                                        |
|  +-----------------------+  +---------------------------------------+ |
|  |   9:16 Video / Audio  |  | Format: 9:16 Reel | Style: Stickman   | |
|  |   [ ▶ Play Preview ]  |  | Caption Preview (Khmer-safe font):    | |
|  |                       |  | "ខំសរសេរកូដទាំងយប់..."                | |
|  |   0:12 / 0:48         |  |                                       | |
|  +-----------------------+  | Render Progress:                      | |
|                             | [██████████████░░░░░░] 70%            | |
|                             | Step 3/4: Adding Khmer captions...    | |
|                             |                                       | |
|                             | [← Edit Voice]   [Export & Publish →] | |
|                             +---------------------------------------+ |
+-----------------------------------------------------------------------+
```

### D. Friendly Error Card (Plain Language + Collapsible Technical Details)

```
+-----------------------------------------------------------------------+
|  [!] Could not render video yet                                       |
|  The video engine (FFmpeg) was not found on your computer.            |
|                                                                       |
|  [Install FFmpeg Automatically]   [Retry]   [▸ Show details]          |
+-----------------------------------------------------------------------+
```

### E. 1-Click Update Modal (Notes + Backup + Safe Rollback)

```
+-----------------------------------------------------------------------+
|  New Version Available: v1.1.0 (Current: v1.0.0)                      |
|  What's new:                                                          |
|   • Faster Khmer caption rendering                                    |
|   • Khmer & English language switch                                   |
|                                                                       |
|  ✓ Your projects, settings, and Gemini session will be backed up      |
|    automatically before updating (auto-rollback if anything fails).   |
|                                                                       |
|  [Later]                              [Backup & Update Now (1 Click)] |
+-----------------------------------------------------------------------+
```

---

## 5. Phased Implementation Plan

### Phase 1 — Bilingual Khmer & English i18n + Khmer-Safe Typography

- [x] Build lightweight `i18n` context & dictionary (`frontend/src/shared/i18n/`) with full Khmer (`km`) and English (`en`) translations, persisted in `localStorage` and SQLite settings.
- [x] Add a clean `ខ្មែរ | EN` language switcher in the top header and Setup Wizard.
- [x] Audit and upgrade Khmer CSS typography (`index.css` & shared components): bundle/load `Kantumruy Pro` properly, increase Khmer line-height (`1.75` for body, `1.5` for headings), replace fixed clipping `h-8`/`h-7` + `truncate` on Khmer labels with `min-h-9` + safe wrapping so no Khmer subscripts (`ជើង`) or upper vowels (`ស្រៈ`) ever clip.

### Phase 2 — Friendly Error System + First-Run Setup Wizard + Connection Testing

- [x] Build a reusable `FriendlyErrorBanner` component that maps technical errors (port in use, missing FFmpeg, expired Gemini session, invalid Facebook/YouTube token, network offline) to plain Khmer/English explanations, a 1-click fix button, and a collapsed **"Show details"** toggle.
- [x] Add backend connection-test endpoints (`POST /api/settings/test-connection`) for Gemini API backup key, Facebook Page token, YouTube OAuth, and Gemini Web session, with input validation before saving.
- [x] Build the 4-step **First-Run Setup Wizard** modal/route (auto-shown only for brand-new installs when `setup_dismissed` is false and no existing projects/accounts exist; always re-openable from Settings).

### Phase 3 — Clear Home Screen + Guided Step-by-Step Creation Flow + Progress & Empty States

- [x] Redesign the **Home Screen** (`/`) around clear creator actions (**Create New Reel**, **Voice Only**, **AI Ideas**), compact readiness pills, recent projects grid, and welcoming empty states (zero dead ends).
- [x] Add a guided **4-Step Create Reel Wizard** inside `/video` (1. Topic & Script → 2. Voice & Audio Preview → 3. Visual Style & Live Preview → 4. Render Progress Bar & Publish/Export) while keeping an **Advanced Mode** toggle for power users.
- [x] Replace raw log-only waiting with structured step progress bars (`1/4 Script → 2/4 Voice → 3/4 Captions → 4/4 Video`) with optional **"Show technical log"** toggle.
- [x] Add helpful empty states across Library, Voice Studio, Calendar, Channels, and Research.

### Phase 4 — Safe 1-Click Auto-Update (Backup, SHA-256 Verify, Health Check & Rollback)

- [x] Upgrade `internal/updater/updater.go` to:
  - Create a timestamped backup zip of `studio/studio.db`, `memory.json`, and `studio/gemini-auth/` inside `studio/backups/` before applying any update.
  - Record an update state marker (`studio/.pending-update.json`) so on relaunch, if the new binary fails startup health check, it automatically restores the `.old` binary and backup data.
- [x] Add an in-app **Update Available** notification banner + Release Notes modal in `DashboardShell` so users never have to dig into Settings to see or install updates.

### Phase 5 — Single-Instance Launch, Auto Dependency Setup & Existing-User Migration

- [x] Add a single-instance check on startup (`desktop/main.go` & `cmd/server/main.go`): if `:8787` is already running, focus the existing app window / open the browser cleanly instead of crashing with `address already in use`.
- [x] Add automatic `ffmpeg` check + 1-click auto-download/installer helper (`internal/deps/ffmpeg.go`) into `studio/bin/ffmpeg` so non-tech users never touch Homebrew or terminal commands.
- [x] Add automatic existing-user data migration (`internal/migration/migrate.go`) that detects legacy `audio/`, `.env`, `memory.json`, and `studio/studio.db` from older versions, migrates them safely without overwriting user data, and logs a clean migration receipt.

### Phase 6 — End-to-End Verification & Bilingual User Guide

- [x] Test a simulated **fresh install** (empty `STUDIO_ROOT`) from launch → Setup Wizard → Create Reel → Preview → Export.
- [x] Test an **upgrade/migration** from an existing user folder (with existing `studio.db`, `memory.json`, `audio/`, and `.env`) and verify zero data loss + update backup/rollback behavior.
- [x] Rebuild `frontend/dist`, `./gemini-tts-studio`, and `Khmer Reel Studio.app`.
- [x] Write a short, friendly **Khmer + English User Guide** (`USER_GUIDE.md`).
