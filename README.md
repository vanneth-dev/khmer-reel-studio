# Khmer Reel Studio (`khmer-reel-studio`)

All-in-one local **Khmer AI Video, Voiceover (TTS), Topic Research & Multi-Platform Publishing Studio** — runs **100% natively on your Mac, Windows PC, or Linux** with **no Docker, no `.env` files, no API keys, and no Chrome extension required**.

[Easy 3-Step Start](#-easy-3-step-start-no-coding-needed) · [Auto-Start on Login](#-auto-start-on-login-all-platforms) · [Inside the Studio](#-inside-the-studio) · [Video Styles](#-khmer-video-styles-khmer-video) · [Optional Publishing Setup](#-optional-connect-facebook--youtube) · [For Developers](#-for-developers)

---

## ✨ Easy 3-Step Start (No Coding Needed)

You do **not** need Docker, a terminal, `.env` editing, a `GEMINI_API_KEY`, or any Chrome extension.

### Step 1 · Easy Install (All Platforms)

Run the installer script for your platform from `scripts/` (automatically downloads the latest GitHub Release — no manual build needed):

| Platform | Installer Script | What It Does |
| :-- | :-- | :-- |
| **macOS** (Apple Silicon & Intel) | `./scripts/install-mac.sh` | Downloads `darwin-arm64`/`amd64`, installs to `/Applications`, clears quarantine (no Gatekeeper popup), and launches. |
| **Windows** (PowerShell, 10 / 11) | `.\scripts\install-windows.ps1` | Downloads `windows-amd64.zip`, installs to `%LOCALAPPDATA%\Programs\Khmer Reel Studio`, creates Start Menu & Desktop shortcuts. |
| **Linux** (Ubuntu / Debian / etc.) | `./scripts/install-linux.sh` | Downloads `linux-amd64.tar.gz`, installs to `~/.local/bin/khmer-reel-studio` with icon and `.desktop` menu entry. |

**Or run from a local checkout:**

| Platform                           | What to Double-Click                               |
| :--------------------------------- | :------------------------------------------------- |
| **macOS** (Apple Silicon & Intel)  | Double-click **`Start Khmer Reel Studio.command`** |
| **Windows** (10 / 11)              | Double-click **`Start Khmer Reel Studio.bat`**     |
| **Linux** (Ubuntu / Fedora / etc.) | Run **`./Start Khmer Reel Studio.sh`**             |

The studio starts a fast native Go app locally on your computer and opens right in a clean desktop window at **`http://localhost:8787`**.

### Step 2 · 1-Click Sign In with Your Gemini Account

1. Open **Gemini Auth** (`/gemini-auth`) in the left sidebar.
2. Click **`1-Click Sign In (Desktop Window)`**.
3. Sign in to your normal Google / Gemini account in the popup window.
4. Once Gemini loads, the studio saves your session privately on your own computer and closes the login window automatically — **no copy-pasting cookies and no Chrome extension needed**.

### Step 3 · Create, Speak & Publish

- **AI Topic Research (`/research`)**: Discovers fresh Cambodia Reel & YouTube ideas + 3-second Khmer hooks using your Gemini session (zero API key).
- **Voice Studio (`/voice`)**: Default **Gemini Desktop App Text-to-Speech** (zero API key), with **Native Khmer Neural TTS** (`Piseth` / `Sreymom`) and **Gemini API Key TTS** available as optional backups.
- **Create Video (`/video`)**: Pick a Khmer style (`R1`–`R8` for Reels/Shorts, `Y1`–`Y14` for YouTube), render locally, and preview right in the studio.
- **Settings (`/settings`)**: Configure your studio name, timezone (`Asia/Phnom_Penh`), default voice, and optional social tokens visually — all secrets are encrypted locally with **AES-256-GCM** inside `studio/studio.db`.

---

## 🚀 Auto-Start on Login (All Platforms)

Turn on automatic startup in **1 click** — no scripts or system configuration required:

1. Open **Settings** (`/settings`) in the sidebar.
2. Click **Enable Auto-Start** on the **Auto-Start on Login** card.

Powered by a single zero-dependency native **Go** binary, this automatically configures your operating system's native startup mechanism:

- **macOS**: Installs a user LaunchAgent (`~/Library/LaunchAgents/com.khmerreelstudio.app.plist`).
- **Windows**: Installs a Startup launcher in your user Startup folder (`%APPDATA%\Microsoft\Windows\Start Menu\Programs\Startup\KhmerReelStudio.bat`) — no administrator prompt required.
- **Linux**: Installs an XDG autostart desktop entry (`~/.config/autostart/khmer-reel-studio.desktop`).

You can turn it off anytime with 1 click in **Settings**.

---

## 🖥️ Inside the Studio

| Page                   | Route                   | What It Does                                                                                  |
| :--------------------- | :---------------------- | :-------------------------------------------------------------------------------------------- |
| **Overview / MMO Hub** | `/`                     | Quick Create Video, 1-Click Bulk Schedule (Cambodia ICT), live queue & KPIs                   |
| **Gemini Auth**        | `/gemini-auth`          | 1-Click Gemini Desktop Sign-In, Open Gemini Desktop App (with Task menu), Auto Keep-Alive     |
| **AI Research**        | `/research`             | Cambodia topic discovery & 3-second Khmer hooks powered by Gemini Auth (no API key)           |
| **Voice Studio**       | `/voice`                | Gemini Desktop App TTS (default) + Native Khmer Neural & Gemini API backups + `.srt` captions |
| **Create Video**       | `/video`                | Choose Reels (`9:16`) or YouTube (`16:9`) styles and generate videos locally                  |
| **Publish & Calendar** | `/publish`, `/calendar` | Multi-platform scheduling across Facebook, YouTube, Telegram, TikTok & Instagram              |
| **Autopilot**          | `/automation`           | Scheduled daily topic research, rendering, publishing & Emergency Stop                        |
| **Settings**           | `/settings`             | Visual setup, 1-click Auto-Start on Login, and local AES-256-GCM encrypted storage            |

---

## 🎬 Khmer Video Styles (`khmer-video`)

### Reels & Shorts (`9:16` — `R1`–`R8`)

| Code     | Style                                 | ពន្យល់ខ្លីៗ (Khmer)                                          |
| :------- | :------------------------------------ | :----------------------------------------------------------- |
| **`R1`** | **2D Sitcom + Vector UI** _(San Tin)_ | តុក្កតា 2D បន្ទប់ដេក/ធ្វើការ លាយ Popup Error និង Bot AI      |
| **`R2`** | **Ghibli / Anime Contrast**           | រូប Anime ស្អាតៗ បែប Studio Ghibli បង្ហាញជីវិតប្រចាំថ្ងៃ     |
| **`R3`** | **Claymation / Stop-Motion**          | តុក្កតាដីឥដ្ឋធ្វើដោយដៃ មើលទៅគួរឱ្យស្រឡាញ់ និងកំប្លែង         |
| **`R4`** | **Pixar 3D Twist Mini-Movie**         | តុក្កតា 3D បែប Pixar សាច់រឿងខ្លី មានចំណុចភ្ញាក់ផ្អើលចុងក្រោយ |
| **`R5`** | **Mind-Bending Facts / What-If**      | ចំណេះដឹងប្លែកៗ ឬសាកល្បង «ចុះបើ...» រហ័ស ទាក់ទាញភ្នែក         |
| **`R6`** | **Stoic & Dark Psychology**           | រូបគំនូរបែប Noir ងងឹតៗ ពន្យល់ចិត្តវិទ្យា និងគំនិតរឹងមាំ      |
| **`R7`** | **30s AI Tool / Tech Bite**           | បង្ហាញ UI ពិត Zoom ចំៗ ណែនាំ AI Tool ឬគន្លឹះកូដ              |
| **`R8`** | **Absurdist Meme Loop**               | កំប្លែងប្លែកៗ ខ្លីៗ អាចលេងវិលជុំ (Loop) ឱ្យគេមើលម្ដងទៀត      |

### YouTube Long-Form (`16:9` — `Y1`–`Y14`)

| Code      | Style                                    | ពន្យល់ខ្លីៗ (Khmer)                                               |
| :-------- | :--------------------------------------- | :---------------------------------------------------------------- |
| **`Y1`**  | **Cinematic Anime Documentary**          | វីដេអូឯកសារ Anime ស្អាតៗ សម្រាប់ចិត្តវិទ្យា និងអភិវឌ្ឍខ្លួន       |
| **`Y2`**  | **Flat Vector Explainer** _(Kurzgesagt)_ | គំនូរ Vector ពណ៌ស្រស់ ពន្យល់វិទ្យាសាស្ត្រ សុខភាព និងសេដ្ឋកិច្ច    |
| **`Y3`**  | **Whiteboard / Paper Sketch**            | គំនូរគូសលើក្រដាសស-លឿង ងាយយល់ សម្រាប់ហិរញ្ញវត្ថុ និងការសិក្សា      |
| **`Y4`**  | **Dark Editorial / Vox Case Study**      | ផ្ទៃងងឹត លាយក្រាហ្វិកទិន្នន័យ សម្រាប់វិភាគអាជីវកម្ម និងក្រុមហ៊ុន  |
| **`Y5`**  | **Cozy Lo-Fi Night Talk**                | បន្ទប់ភ្លើងលឿងកក់ក្ដៅ ភ្លៀងធ្លាក់ និយាយរឿងផ្លូវចិត្ត និងការសម្រាក |
| **`Y6`**  | **Neo-Tech / AI Workflow Teardown**      | បច្ចេកវិទ្យាអនាគត ដ្យាក្រាមប្រព័ន្ធ AI និងបង្រៀនសរសេរកូដស៊ីជម្រៅ  |
| **`Y7`**  | **3D Isometric Diorama / Clay**          | បន្ទប់ 3D ខ្នាតតូចស្អាតៗ សម្រាប់រឿងការងារ និងជីវិតប្រចាំថ្ងៃ      |
| **`Y8`**  | **Noir Mystery & Dark Psychology**       | ពន្យល់ចិត្តវិទ្យាងងឹត រឿងបោកប្រាស់ ឬស៊ើបអង្កេត                    |
| **`Y9`**  | **2D Sitcom + Vector UI** _(San Tin)_    | សាច់រឿងកំប្លែង Developer វែង (5–10 នាទី) មានតួអង្គ 2D             |
| **`Y10`** | **Historical & Map Documentary**         | ផែនទីមានចលនា និងរូបប្រវត្តិសាស្ត្រ                                |
| **`Y11`** | **Dark Fantasy / Graphic Novel**         | គំនូរសៀវភៅកំប្លែងងងឹតៗ សម្រាប់ទស្សនវិជ្ជា និងរឿងនិទាន             |
| **`Y12`** | **"What If" Science Simulation**         | រូបភាពសាកល្បងវិទ្យាសាស្ត្រ និងប្រៀបធៀប                            |
| **`Y13`** | **Full Book Reading / Audiobook**        | អានសៀវភៅពេញគ្រប់ជំពូក សំឡេងស្ងប់ស្ងាត់ (`20–120m+`)               |
| **`Y14`** | **Summary Video (Book / Web / PDF)**     | សង្ខេបសៀវភៅ, NotebookLM / Web ឬ PDF ចែកជំពូកច្បាស់ (`8–15m`)      |

---

## 🔗 Optional: Connect Facebook & YouTube

All tokens are entered visually in **Settings (`/settings`)** or **Channels (`/accounts`)** and stored encrypted locally on your PC only — no `.env` file needed.

<details>
<summary><strong>Facebook Page Setup (Reels & Videos)</strong></summary>

1. Open [Meta for Developers](https://developers.facebook.com/apps/) → create an app → **Manage everything on your Page**.
2. Generate a never-expiring Page Access Token with `pages_show_list`, `pages_read_engagement`, and `pages_manage_posts`.
3. Paste your **Facebook Page ID** and **Page Access Token** in **Channels (`/accounts`)** or **Settings (`/settings`)** → click **Verify**.
4. Short vertical videos (`9:16`, `≤ 90s`) publish automatically as **Facebook Reels**; longer/widescreen videos publish as **Facebook Page Videos**.

</details>

<details>
<summary><strong>YouTube Channel Setup (Shorts & Long-Form)</strong></summary>

1. Enable **YouTube Data API v3** in [Google Cloud Console](https://console.cloud.google.com/).
2. Create an OAuth Web Client with redirect URI `https://developers.google.com/oauthplayground` and obtain a `refresh_token` for `youtube.upload` and `youtube`.
3. Paste your **Client ID**, **Client Secret**, and **Refresh Token** in **Channels (`/accounts`)** or **Settings (`/settings`)** → click **Verify**.

</details>

---

## 🛠️ For Developers

<details>
<summary><strong>Build Native Binaries for macOS, Windows & Linux (Zero-Dependency Go)</strong></summary>

```bash
# Build & run locally on your machine
cd frontend && npm run build && cd ..
go build -o khmer-reel-studio ./cmd/server
./khmer-reel-studio

# 3. Run all Go unit tests
go test ./internal/...
```

### Project Structure

```text
khmer-reel-studio/
├── cmd/server/                      # Native Go HTTP server entry point (:8787)
├── desktop/                         # Wails v2 native desktop wrapper (macOS, Windows, Linux)
├── docs/                            # User guide (docs/user-guide.md), architecture & roadmap
├── frontend/                        # React + TypeScript + Tailwind CSS dashboard
│   └── src/
│       ├── features/                # Feature modules (accounts, analytics, automation, calendar,
│       │                            # facebook, gemini-auth, logs, memory, overview, projects,
│       │                            # publish, research, settings, video, voice, youtube)
│       └── shared/                  # Shared API clients (shared/api/), components, i18n & types
├── internal/                        # Go backend domain packages (autostart, db, geminiauth, hub,
│                                    # migration, projects, server, settings, tts, updater, video)
├── pkg/studioapp/                   # Public Go bridge consumed by desktop/
├── scripts/                         # Platform installers (macOS, Linux, Windows) & release.sh
├── skills/                          # AI creator & slide skills
├── studio/                          # Local user data: SQLite DB, audio, projects & backups
├── web/                             # Embedded fallback web UI
└── Start Khmer Reel Studio.*        # 1-click launchers (macOS .command, Windows .bat, Linux .sh)
```

### Release a New Version

`VERSION` is the single source of truth. Run `./scripts/release.sh` to automatically update `VERSION`, `internal/updater/updater.go`, `desktop/wails.json`, and `frontend/package.json`, commit, tag, and push to trigger the GitHub Actions release build (macOS arm64/amd64, Windows amd64, Linux amd64 + `checksums.txt`):

```bash
./scripts/release.sh patch      # 1.0.0 -> 1.0.1
./scripts/release.sh minor      # 1.0.0 -> 1.1.0
./scripts/release.sh major      # 1.0.0 -> 2.0.0
./scripts/release.sh 1.2.3      # exact version

# Optional flags
./scripts/release.sh patch --dry-run   # preview changes only
./scripts/release.sh patch --no-push   # commit & tag locally without pushing
```

For a step-by-step bilingual walkthrough (Khmer & English), see [docs/user-guide.md](docs/user-guide.md).

</details>
