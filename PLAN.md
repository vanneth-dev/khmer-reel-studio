Status: Complete — all 4 phases implemented and verified (Go tests, macOS build check, Vite build, desktop .exe rebuild, and mock/E2E channel connect flows passed).

# Multi-Platform 1-Click Channel Auth Plan

- [x] 1. Audit of existing channel auth endpoints, token storage, and UI in `internal/facebook/`, `internal/youtube/`, `internal/hub/`, `internal/settings/`, and `frontend/`
  - Audited `internal/hub/handlers.go`, `internal/hub/platform_adapters.go`, `internal/facebook/pages_sync.go`, `internal/youtube/handler.go`, `internal/crypto/token_crypto.go`, `frontend/src/features/accounts/AccountsPage.tsx`, `frontend/src/features/settings/SettingsPage.tsx`, and `frontend/src/shared/components/SetupWizardModal.tsx`.
  - Also fixed a latent bug where `telegramBase()` and `tiktokBase()` returned 500 errors if `.env` did not explicitly set `TELEGRAM_API_BASE_URL` / `TIKTOK_API_BASE_URL` (now safely default to `https://api.telegram.org` and `https://open.tiktokapis.com`).
- [x] 2. Backend 1-click connect, auto-discovery (pages/channels/accounts), encrypted persistence, and auto-refresh/health-check endpoints for Facebook, YouTube, Instagram, TikTok, and Telegram
  - Implemented unified channel auth endpoints in `internal/hub/channel_auth.go` and registered them in `internal/hub/hub.go`.
  - YouTube: 1-click OAuth 2.0 loopback callback + auto-discovery of managed YouTube channels (avatar, name, handle, subscribers) + encrypted refresh-token persistence.
  - Facebook & Instagram: 1-click Meta OAuth / token exchange + auto-discovery of managed Facebook Pages and linked Instagram Professional accounts with profile photos + encrypted long-lived token persistence.
  - TikTok: 1-click OAuth 2.0 or guided foreground browser session capture (zero API keys needed) + automatic refresh-token renewal in `checkTikTokDest`.
  - Telegram: simplified 2-step `POST /api/channels/connect/telegram/verify-save` (auto-normalizes `@channel` or `t.me/channel`, verifies bot via `getMe`, auto-detects channel via `getChat`, checks Admin permission via `getChatMember`, and saves encrypted).
  - Unified `GET /api/channels/overview` and `POST /api/channels/refresh-all` health/refresh endpoints.
- [x] 3. Unified, non-tech frontend channel connection cards in both `SetupWizardModal.tsx` and the Settings / Channels page (Khmer & English, with manual token inputs collapsed under Advanced)
  - Created `frontend/src/shared/api/channels.ts` and reusable bilingual `frontend/src/shared/components/ChannelConnectGrid.tsx` (status badges, avatars, 1-click Connect/Reconnect/Disconnect, live discovery picker, 2-step Telegram card, collapsed Advanced/Manual Setup).
  - Integrated into `SetupWizardModal.tsx` (Step 4) and `AccountsPage.tsx` (Channels page) with Khmer (`Kantumruy Pro`) & English translations in `translations.ts`.
- [x] 4. Verification (Go tests, frontend Vite build, desktop executable rebuild, and end-to-end check of each channel connect/verify flow)
  - `go test -v ./internal/geminiauth/...` — 14/14 passed.
  - `go test -v ./internal/hub/...` (YouTube OAuth callback + save, Meta FB+IG discovery + save, Telegram 2-step verify + admin check + save, TikTok browser session + overview) — 4/4 passed.
  - `GOOS=darwin GOARCH=arm64 go build ./internal/hub/... ./internal/geminiauth/...` — passed.
  - `npx vite build` (`frontend/`) — passed cleanly.
  - `desktop/build/bin/Khmer Reel Studio.exe` — rebuilt cleanly (`BUILD_EXIT=0`, untracked by git).
