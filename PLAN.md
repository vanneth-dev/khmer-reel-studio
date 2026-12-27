> **Status:** In Progress — Group 2 (`features/hub/` split into dedicated feature folders) completed and verified on branch `refactor/project-structure`.

# Khmer Reel Studio — Folder Restructuring Plan

## 1. Codebase Audit Summary

- **Tech Stack:**
  - **Backend:** Go 1.27 pure stdlib (`go.mod` module `gemini-tts-studio/go`, zero CGO) — already follows Standard Go Project Layout (`cmd/`, `internal/`, `pkg/`, `web/`).
  - **Frontend:** React 18 + TypeScript 5.7 + Vite 6 + Tailwind CSS 4 (`frontend/`).
  - **Desktop Wrapper:** Wails v2 (`desktop/`, module `khmer-reel-studio-desktop` with `replace gemini-tts-studio/go => ..`).
  - **CI/CD & Packaging:** GitHub Actions (`.github/workflows/desktop-release.yml`, `deploy-docs.yml`), `Dockerfile`, `docker-compose.yml`, `scripts/build-all-platforms.sh`, `scripts/reinstall-mac-app.sh`, root launchers (`Start Khmer Reel Studio.*`), `install.sh`, `install-skill.sh`.
- **Entry Points:**
  - Server CLI/HTTP: `cmd/server/main.go`
  - Desktop App: `desktop/main.go` (bridges backend via `pkg/studioapp/studioapp.go`)
  - Web Dashboard SPA: `frontend/src/main.tsx` → `frontend/src/App.tsx`
  - Fallback Embedded Web UI: `web/embed.go`
- **User Data Paths (Preserved 100% Untouched):**
  - `studio/studio.db`, `studio/gemini-auth/`, `studio/projects/`, `studio/audio/`, `studio/backups/`, `studio/bin/`
  - `memory.json`, `.env`, and `~/KhmerReelStudio` fallback when running installed `.app`
  - `studio/projects/go.mod` (keeps generated project files out of Go builds/tests)

### What We Are Fixing (Structure Only — Zero Feature/UI/Logic Changes)

1. **Unify `frontend/src/features/` to one consistent feature-based layout:** Currently 5 features use nested `components/` + `services/` (`*Service.ts`), 5 features use flat `api.ts` + `*Page.tsx` (some missing `index.ts`), and `features/hub/` is a catch-all folder holding 6 unrelated pages (`Accounts`, `Analytics`, `AuditLogs`, `Automation`, `Calendar`, `AIResearch`) plus 2 publishing components.
2. **Fix inverted `shared/` → `features/` dependency:** `shared/components/DashboardShell.tsx` and `PlatformIcon.tsx` currently import from `features/hub/api.ts`. Consolidating `shared/lib/api/clients.ts` and `features/hub/api.ts` into `shared/api/` keeps shared code in one clear place.
3. **Consolidate standalone docs:** Move root `USER_GUIDE.md` into `docs/user-guide.md` so all non-root documentation lives cleanly under `docs/` (keeping `README.md`, `AGENTS.md`, `CLAUDE.md`, `PLAN.md`, and root install/launcher scripts intact so existing download URLs and double-click launchers keep working).
4. **Keep Go (`cmd/`, `internal/`, `pkg/`, `web/`) and Wails (`desktop/`) layouts intact:** Both already follow official Go and Wails v2 conventions; moving them would add risk to `go.mod`, Wails build configs, Dockerfiles, and GitHub release `-ldflags` with no benefit.

---

## 2. Current Folder Tree vs. Proposed Folder Tree

### Current Tree (Focused on Areas Changing)

```text
gemini-tts-studio/
├── cmd/server/
├── desktop/
├── docs/
│   ├── ai-research/
│   ├── architecture/
│   ├── implementation/
│   └── index.html
├── frontend/
│   └── src/
│       ├── features/
│       │   ├── facebook/           (flat: FacebookPage.tsx, api.ts, index.ts)
│       │   ├── geminiauth/         (flat, no hyphen, no index.ts)
│       │   ├── hub/                (6 unrelated pages + 2 publish panels + api.ts)
│       │   ├── memory/             (nested: components/, services/memoryService.ts)
│       │   ├── overview/           (nested: components/)
│       │   ├── projects/           (nested: components/, services/projectsService.ts)
│       │   ├── publish/            (flat: PublishPage.tsx, panels, parsePostTxt.ts)
│       │   ├── settings/           (flat, no index.ts)
│       │   ├── video/              (nested: components/, services/videoService.ts)
│       │   ├── voice/              (nested: components/, services/voiceService.ts)
│       │   └── youtube/            (flat: panels, api.ts, index.ts)
│       └── shared/
│           ├── components/         (imports upward from features/hub/api.ts)
│           ├── config/
│           ├── i18n/
│           ├── lib/api/clients.ts  (extra nesting layer)
│           └── types/
├── internal/
├── pkg/studioapp/
├── scripts/
├── skills/
├── studio/
├── web/
└── USER_GUIDE.md
```

### Proposed Tree

```text
gemini-tts-studio/
├── cmd/server/                     (unchanged — standard Go entry point)
├── desktop/                        (unchanged — standard Wails v2 wrapper)
├── docs/
│   ├── ai-research/
│   ├── architecture/
│   ├── implementation/
│   ├── index.html
│   └── user-guide.md               (moved from root USER_GUIDE.md)
├── frontend/
│   └── src/
│       ├── features/               (consistent flat feature folders: *Page.tsx, api.ts, index.ts)
│       │   ├── accounts/           (AccountsPage.tsx, index.ts)
│       │   ├── analytics/          (AnalyticsPage.tsx, index.ts)
│       │   ├── automation/         (AutomationPage.tsx, index.ts)
│       │   ├── calendar/           (CalendarPage.tsx, CalendarQuickAddModal.tsx, index.ts)
│       │   ├── facebook/           (FacebookPage.tsx, api.ts, index.ts)
│       │   ├── gemini-auth/        (GeminiAuthPage.tsx, api.ts, index.ts)
│       │   ├── logs/               (AuditLogsPage.tsx, index.ts)
│       │   ├── memory/             (MemoryPage.tsx, api.ts, index.ts)
│       │   ├── overview/           (OverviewPage.tsx, index.ts)
│       │   ├── projects/           (ProjectsPage.tsx, api.ts, index.ts)
│       │   ├── publish/            (PublishPage.tsx, BatchSchedulePanel.tsx, MultiPublishPanel.tsx,
│       │   │                        PlaylistPicker.tsx, ProjectVideoPicker.tsx, PublishQueuePanel.tsx,
│       │   │                        parsePostTxt.ts, index.ts)
│       │   ├── research/           (AIResearchPage.tsx, index.ts)
│       │   ├── settings/           (SettingsPage.tsx, api.ts, index.ts)
│       │   ├── video/              (VideoStudioPage.tsx, StyleVisualBadge.tsx, api.ts, index.ts)
│       │   ├── voice/              (VoiceStudioPage.tsx, api.ts, index.ts)
│       │   └── youtube/            (YouTubePanel.tsx, YouTubePlaylistsModal.tsx, api.ts, index.ts)
│       └── shared/
│           ├── api/                (clients.ts, hub.ts — single shared API layer)
│           ├── components/
│           ├── config/
│           ├── i18n/
│           └── types/
├── internal/                       (unchanged — standard Go domain packages)
├── pkg/studioapp/                  (unchanged — standard Go shared package)
├── scripts/                        (unchanged — build & reinstall scripts)
├── skills/                         (unchanged — AI agent skills)
├── studio/                         (unchanged — user data & engines)
└── web/                            (unchanged — embedded fallback web UI)
```

---

## 3. File Move Mapping (Old Path → New Path)

| Group                     | Old Path                                                      | New Path                                                   |
| ------------------------- | ------------------------------------------------------------- | ---------------------------------------------------------- |
| **1. Shared API**         | `frontend/src/shared/lib/api/clients.ts`                      | `frontend/src/shared/api/clients.ts`                       |
| **1. Shared API**         | `frontend/src/features/hub/api.ts`                            | `frontend/src/shared/api/hub.ts`                           |
| **2. Split `hub/`**       | `frontend/src/features/hub/AccountsPage.tsx`                  | `frontend/src/features/accounts/AccountsPage.tsx`          |
| **2. Split `hub/`**       | `frontend/src/features/hub/AnalyticsPage.tsx`                 | `frontend/src/features/analytics/AnalyticsPage.tsx`        |
| **2. Split `hub/`**       | `frontend/src/features/hub/AutomationPage.tsx`                | `frontend/src/features/automation/AutomationPage.tsx`      |
| **2. Split `hub/`**       | `frontend/src/features/hub/CalendarPage.tsx`                  | `frontend/src/features/calendar/CalendarPage.tsx`          |
| **2. Split `hub/`**       | `frontend/src/features/hub/CalendarQuickAddModal.tsx`         | `frontend/src/features/calendar/CalendarQuickAddModal.tsx` |
| **2. Split `hub/`**       | `frontend/src/features/hub/AuditLogsPage.tsx`                 | `frontend/src/features/logs/AuditLogsPage.tsx`             |
| **2. Split `hub/`**       | `frontend/src/features/hub/AIResearchPage.tsx`                | `frontend/src/features/research/AIResearchPage.tsx`        |
| **2. Split `hub/`**       | `frontend/src/features/hub/MultiPublishPanel.tsx`             | `frontend/src/features/publish/MultiPublishPanel.tsx`      |
| **2. Split `hub/`**       | `frontend/src/features/hub/PlaylistPicker.tsx`                | `frontend/src/features/publish/PlaylistPicker.tsx`         |
| **3. Normalize Features** | `frontend/src/features/geminiauth/GeminiAuthPage.tsx`         | `frontend/src/features/gemini-auth/GeminiAuthPage.tsx`     |
| **3. Normalize Features** | `frontend/src/features/geminiauth/api.ts`                     | `frontend/src/features/gemini-auth/api.ts`                 |
| **3. Normalize Features** | `frontend/src/features/memory/components/MemoryPage.tsx`      | `frontend/src/features/memory/MemoryPage.tsx`              |
| **3. Normalize Features** | `frontend/src/features/memory/services/memoryService.ts`      | `frontend/src/features/memory/api.ts`                      |
| **3. Normalize Features** | `frontend/src/features/overview/components/OverviewPage.tsx`  | `frontend/src/features/overview/OverviewPage.tsx`          |
| **3. Normalize Features** | `frontend/src/features/projects/components/ProjectsPage.tsx`  | `frontend/src/features/projects/ProjectsPage.tsx`          |
| **3. Normalize Features** | `frontend/src/features/projects/services/projectsService.ts`  | `frontend/src/features/projects/api.ts`                    |
| **3. Normalize Features** | `frontend/src/features/video/components/VideoStudioPage.tsx`  | `frontend/src/features/video/VideoStudioPage.tsx`          |
| **3. Normalize Features** | `frontend/src/features/video/components/StyleVisualBadge.tsx` | `frontend/src/features/video/StyleVisualBadge.tsx`         |
| **3. Normalize Features** | `frontend/src/features/video/services/videoService.ts`        | `frontend/src/features/video/api.ts`                       |
| **3. Normalize Features** | `frontend/src/features/voice/components/VoiceStudioPage.tsx`  | `frontend/src/features/voice/VoiceStudioPage.tsx`          |
| **3. Normalize Features** | `frontend/src/features/voice/services/voiceService.ts`        | `frontend/src/features/voice/api.ts`                       |
| **4. Docs**               | `USER_GUIDE.md`                                               | `docs/user-guide.md`                                       |

_(Barrel `index.ts` files will be added/updated for each new or normalized feature folder; empty `components/`, `services/`, `hub/`, `geminiauth/`, and `shared/lib/` folders will be removed automatically by `git mv`.)_

---

## 4. Risks & Mitigations

1. **Relative import breaks during frontend moves:** Every move updates all relative imports across `frontend/src/` and is verified immediately with `vite build` + `tsc --noEmit` check before committing.
2. **Existing uncommitted changes on `main`:** Several recent fixes (`AutomationPage.tsx`, `DashboardShell.tsx`, `translations.ts`, `desktop/*`, `internal/geminiauth/manager.go`) are currently uncommitted in the working tree. We will create a dedicated branch (`refactor/project-structure`) cleanly before starting moves so nothing is lost.
3. **Public install URLs & user data paths:** Root `install.sh`, `install-skill.sh`, `Start Khmer Reel Studio.*`, Go module paths (`gemini-tts-studio/go`), `studio/*`, `memory.json`, `.env`, and Wails release paths are **not moved**, preventing any breakage to existing installations, curl installers, CI releases, or auto-updater.
4. **Potentially Unused Files (NOT deleted — please confirm if you want any removed later):**
   - `style-sheet.md` (root duplicate of `.agents/rules/style-sheet.md`)
   - `spannercg.json` and `.spannercg/.gitignore` (unrelated tool config)
   - `frontend/tsconfig.tsbuildinfo` (TypeScript incremental build cache tracked in git)
   - `desktop/frontend/src/main.js`, `desktop/frontend/src/main.css`, `desktop/frontend/src/assets/images/logo-universal.png`, `desktop/frontend/src/assets/fonts/nunito-v16-latin-regular.woff2`, `desktop/frontend/src/assets/fonts/OFL.txt` (default Wails template files unused by the custom splash `index.html`)

---

## 5. Tasks

- [x] **Prep:** Create and switch to branch `refactor/project-structure` (preserving current working state cleanly).
- [x] **Group 1 — Consolidate Shared API (`shared/api/`):** `git mv` `shared/lib/api/clients.ts` → `shared/api/clients.ts` and `features/hub/api.ts` → `shared/api/hub.ts`, update imports, verify `vite build`, and commit.
- [x] **Group 2 — Split `features/hub/` by feature:** `git mv` pages into `accounts/`, `analytics/`, `automation/`, `calendar/`, `logs/`, `research/`, and move `MultiPublishPanel.tsx` + `PlaylistPicker.tsx` into `publish/`; add barrel `index.ts` files; update `App.tsx` and imports; verify `vite build`, and commit.
- [ ] **Group 3 — Normalize remaining frontend feature folders:** `git mv` `geminiauth/` → `gemini-auth/`, flatten nested `components/` + `services/` in `memory/`, `overview/`, `projects/`, `video/`, `voice/` to consistent `*Page.tsx` + `api.ts` + `index.ts`, add `settings/index.ts`, update imports, verify `vite build`, and commit.
- [ ] **Group 4 — Consolidate docs & update `README.md`:** `git mv` `USER_GUIDE.md` → `docs/user-guide.md`, update references in `README.md` and `docs/`, document the new folder structure in `README.md`, rebuild `frontend/dist`, `gemini-tts-studio`, and `Khmer Reel Studio.app`, run `go test ./internal/... ./pkg/...`, and commit.
