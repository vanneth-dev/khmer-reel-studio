# Khmer Reel Studio — សៀវភៅណែនាំអ្នកប្រើប្រាស់ / User Guide

---

## ភាសាខ្មែរ (Khmer Guide)

### ១. ការដំឡើង និងបើកកម្មវិធី
- **macOS:** `./scripts/install-mac.sh` (ដំឡើងចូល `/Applications` គ្មានផ្ទាំងព្រមាន Gatekeeper)
- **Windows (PowerShell):** `.\scripts\install-windows.ps1`
- **Linux:** `./scripts/install-linux.sh`

1. ឬទាញយក និងបើក **`Khmer Reel Studio.app`** (នៅលើ Mac ទាញចូល **Applications** រួចចុចពីរដង) ឬចុចពីរដងលើកម្មវិធីលើ Windows/Linux។
2. ប្រសិនបើកម្មវិធីកំពុងដំណើរការរួចហើយ ការចុចម្ដងទៀតនឹងបើកផ្ទាំងដែលមានស្រាប់ឡើងវិញដោយស្វ័យប្រវត្តិ (មិនមានកំហុស Port 8787 ទៀតទេ)។
3. ទិន្នន័យចាស់ៗរបស់អ្នក (`studio.db`, `projects/`, `audio/`, `memory.json`, `.env`) ត្រូវបានរក្សាទុក និងផ្ទេរដោយស្វ័យប្រវត្តិដោយសុវត្ថិភាព។

### ២. ការរៀបចំដំបូង (Setup Wizard ៤ ជំហាន)
ពេលបើកដំបូង ផ្ទាំង **ការរៀបចំដំបូង (Quick Setup)** នឹងបង្ហាញឡើង៖
1. **ជ្រើសរើសភាសា**៖ ប្ដូររវាង **ខ្មែរ** និង **EN** បានគ្រប់ពេលនៅផ្នែកខាងលើ។
2. **ពិនិត្យប្រព័ន្ធ**៖ ប្រសិនបើម៉ាស៊ីនមិនទាន់មាន **FFmpeg** គ្រាន់តែចុច **«ដំឡើង FFmpeg ស្វ័យប្រវត្តិ»** មួយចុចប៉ុណ្ណោះ។
3. **ភ្ជាប់ Gemini ដោយ ១ ចុច**៖ ចុច **«ចូល Gemini ដោយ ១ ចុច»** ដើម្បីចូលគណនី Google ផ្ទាល់ (មិនបាច់ប្រើ API Key ឬ Docker) រួចចុច **«សាកល្បងការតភ្ជាប់»**។
4. **Facebook / YouTube (ជម្រើសបន្ថែម)**៖ អ្នកអាចរំលងជំហាននេះ ហើយភ្ជាប់ពេលក្រោយក្នុងទំព័រ **ការកំណត់ (Settings)**។

### ៣. ការបង្កើតវីដេអូ Reel ក្នុង ៤ ជំហានងាយៗ
1. នៅទំព័រ **ទំព័រដើម (Home)** ចុច **«បង្កើតវីដេអូថ្មី»**។
2. ជ្រើសរើស Style ពីជម្រើសទាំង ២៩ និងមើលវីដេអូគំរូ។
3. បញ្ចូលប្រធានបទ ជ្រើសសំឡេងខ្មែរ និងទំហំវីដេអូ (`9:16` ឬ `16:9`) រួចចុច **Run**។
4. តាមដានរបារដំណើរការ (`1/4` ដល់ `4/4`)។ ពេលរួចរាល់ ចុច **«មើលវីដេអូក្នុងបណ្ណាល័យ»** ឬ **«បង្ហោះទៅ Facebook / YouTube»**។

### ៤. ការអាប់ដេតដោយសុវត្ថិភាព (1-Click Safe Update)
- ពេលមានកំណែថ្មី របារជូនដំណឹងនឹងបង្ហាញនៅផ្នែកខាងលើ។
- ចុច **«មើលព័ត៌មានថ្មី និងអាប់ដេត»** → កម្មវិធីនឹង **បម្រុងទុកទិន្នន័យ (Backup ZIP)** ផ្ទៀងផ្ទាត់ **SHA-256** រួចអាប់ដេតដោយស្វ័យប្រវត្តិ។ ប្រសិនបើមានបញ្ហា កម្មវិធីនឹងត្រឡប់ទៅកំណែមុនដោយស្វ័យប្រវត្តិ។

---

## English User Guide

### 1. Install & Launch (All Platforms)
- **macOS:** `./scripts/install-mac.sh` (installs to `/Applications`, clears Gatekeeper quarantine)
- **Windows (PowerShell):** `.\scripts\install-windows.ps1`
- **Linux:** `./scripts/install-linux.sh`

1. Or open **`Khmer Reel Studio.app`** (on macOS, drag to **Applications** and double-click), or launch the desktop app on Windows/Linux.
2. If the studio is already running, launching it again opens the existing session cleanly — no port `8787` errors.
3. Existing users' projects, voiceovers, `studio/studio.db`, `memory.json`, and `.env` are automatically preserved and migrated safely.

### 2. First-Run Setup Wizard (4 Steps)
On first launch, the **Quick Setup** wizard guides you through:
1. **Language (`ខ្មែរ | EN`)**: Switch between Khmer and English anytime from the top header.
2. **System Check**: If **FFmpeg** is missing, click **Install FFmpeg** once to download it automatically into `studio/bin/`.
3. **Connect Gemini**: Click **1-Click Sign In** with your Google account (no API key or Docker required) and verify with **Test Connection**.
4. **Optional Publishing**: Skip or connect your Facebook Page / YouTube channel and verify credentials live with **Test Connection**.

### 3. Create a Reel in 4 Guided Steps
1. From **Home**, click **Create New Reel** (or **Voiceover Only** / **Find Viral Ideas**).
2. Pick a visual style and watch the built-in example preview.
3. Enter your Khmer/English topic, choose format (`9:16` Shorts/Reels or `16:9` YouTube) and voice, then start rendering.
4. Watch the live 4-stage progress bar (`Script → Voice → Visuals → MP4`), expand **Show details** only if you want raw logs, and jump straight to **Library** or **Publish**.

### 4. Safe 1-Click Updates & Friendly Errors
- When a new GitHub Release is available, click the top **Update Available** banner to read release notes and update in 1 click.
- Before replacing the app, Khmer Reel Studio automatically zips a backup of `studio.db`, `memory.json`, and auth state into `studio/backups/`, verifies the SHA-256 checksum, and rolls back automatically if startup fails.
- Every error displays a plain-language explanation and fix action, with technical logs tucked neatly behind **Show details**.
