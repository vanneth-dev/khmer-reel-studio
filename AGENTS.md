# AI Agent Pre-Task Rules — Khmer Reel Studio (`vanneth-dev/khmer-reel-studio`)

Read and enforce these rules **before** starting any task, editing code, or running git commands in this repository.

## 1. Public Repository & Per-User Data Privacy (Critical)

- This is a **public GitHub repository**. Every user's private data must stay 100% local and untracked.
- **Never commit, hardcode, or track**:
  - Secrets, API keys, OAuth tokens, or cookies (`.env`, `.env.*`, `*.key`, `*.pem`, `*.secret`, `*cookies*.json`, `credentials.json`, `token.json`) — keep `!.env.example` tracked.
  - Databases or local runtime state (`*.db*`, `*.sqlite*`, `/studio/studio.db*`, `/memory.json`, `/studio/.migration-v1.json`, `/studio/.pending-update.json`, `/studio/config.json`, `/studio/settings.json`).
  - User media, sessions, analytics, backups, or caches (`/studio/gemini-auth/`, `/studio/analytics/`, `/studio/backups/`, `/studio/audio/`, `/studio/projects/*`, `/studio/sessions/`, `/studio/cache/`, `/studio/bin/`, `/audio/`, `/data/`, `/output/`).
  - Personal machine paths (e.g., `/Users/<name>/...`, `C:\Users\<name>\...`) in any tracked file.
  - Compiled binaries or desktop bundles (`/Khmer Reel Studio.app/`, `/desktop/build/bin/`, `khmer-reel-studio`, `/server`, `*.dmg`, `*.exe`, `*.msi`, `*.AppImage`, `*.old`, `.update-new-*`) — distribute binaries via GitHub Releases.
- **When introducing any new runtime file or folder**: add it to `.gitignore` in the same change.
- **Before finishing any task**: run `git status -s` and verify no private data, local paths, or compiled bundles are tracked or staged.

## 2. Protect Existing Users & Local Data

- **Never delete user data on disk** (`studio/`, `audio/`, `memory.json`, `.env`, `studio/analytics/`). If a private or build file was accidentally tracked, untrack it with `git rm --cached` only.
- **Never remove or break existing features**, settings, or user projects. Any schema, path, or config change must migrate existing users safely and automatically.

## 3. Non-Technical Creator UX Standards

- Target users are non-technical creators who do not use a terminal or edit config files.
- Keep install, setup, daily usage, and updates one-click with safe defaults, live connection tests, progress bars, and helpful empty states.
- Show plain-language errors explaining **what happened** and **how to fix it**, hiding technical logs behind **"Show details"**.
- For any new select box / option picker in the UI, use SweetAlert2 via `openSelectPickerSwal` (`frontend/src/shared/utils/swal.ts`, see `.agents/rules/ui-select-sw2.md`) instead of native `<select>` elements.
- Updates must back up user data first, verify downloads, and roll back automatically on failure.

## 4. Bilingual Khmer & English UI

- Every new UI label, button, status, or message must have both `km` and `en` entries in `frontend/src/shared/i18n/translations.ts` — never leave raw locale keys visible.
- Keep Khmer-safe fonts and line-height so vowels and subscripts never clip.
- Keep the language switcher inside Quick Setup (not the top header).

## 5. Code Quality, Cross-Platform Builds & Verification

- Keep desktop app icons and metadata synced across macOS (`.icns`), Windows (`.ico`), and Linux (`.png` + `.desktop`).
- Remove unused files, dead components, and stale build artifacts.
- Before wrapping up, verify builds and tests pass (`npx vite build` and `go test ./internal/... ./pkg/...`).
