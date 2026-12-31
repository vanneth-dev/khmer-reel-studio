# Khmer Voiceover, Spoken Script & TTS Normalization

Load this reference during **Step 1 (Script)** and **Step 2 (Voiceover)**.

---

## 1. Strict 100% Native Phnom Penh Khmer Voice Rule (Applies to ALL Voices: `Charon`, `Kore`, `Puck`, `Orus`, `Zephyr`, `Aoede`, `Fenrir`, `Leda`)

- **PRIMARY DEFAULT — Gemini Text-to-Speech (Built-in Gemini App — No API Key Required):** Always use **Gemini Text-to-Speech** by default to generate the dry Khmer voiceover directly (`language_code: "km-KH"`, voice `Charon`, plain-text normalized Khmer script, one continuous single take, up to ~5 min / ~700 words per take). Do **not** require an external TTS API key or `localhost:8787` unless explicitly requested.
- **Native Khmer accent:** Never use a tonal TTS model for Khmer. Always pass the Phnom Penh style direction below in `style` for every voice. Listen from `00:00` before locking `timings.json`. Reject and regenerate any take with accent drift, imposed syllable tones, mispronounced names, or exaggerated endings.
- **Default Voice:** **`Charon`** (proven 100% non-tonal Phnom Penh voice in `.video-template/voice_learnings.json`). Let the user switch to `Kore`, `Puck`, `Orus`, `Zephyr`, `Aoede`, `Fenrir`, `Leda`, two-speaker dialogue mode, local Edge TTS (`Piseth` / `Sreymom`), or their own recording in Guided Mode.
- **Take Preservation:** Always preserve the first successful take before retrying. Store each take as a distinct file; never overwrite a chosen take silently.
- **Alternative Voices:** Never auto-substitute voices—let the user pick from the table below.

### Best Voice Options for Khmer (Built-in Gemini App Speech `km-KH` + Strict Phnom Penh Direction)

| Option | Voice / Source | Best For | Why |
| --- | --- | --- | --- |
| **1. Proven Default (Phnom Penh Bro)** | **`Charon`** (Built-in Gemini App, `km-KH`) | Most reels, coding tips, **2D fun dev skits**, everyday stories | Proven 100% non-tonal native Phnom Penh older-brother chest resonance (matches `.video-template/voice_learnings.json`) |
| **2. Warm / Clear Lead** | **`Kore`** or **`Aoede`** (Built-in Gemini App, `km-KH`) | **2D real-life stories**, lifestyle, folktales, gentle explainers | Friendly, clear, natural Phnom Penh conversational tone |
| **3. Punchy / Energetic** | **`Puck`** or **`Fenrir`** (Built-in Gemini App, `km-KH`) | Short comedy hooks, fast viral tips, myth-busting | Higher energy and snappy rhythm for punchlines (strict non-tonal Phnom Penh direction) |
| **4. Calm Authority** | **`Orus`** (Built-in Gemini App, `km-KH`) | Serious tech deep dives, security warnings, documentary | Steady, composed delivery without jokes |
| **5. 2-Speaker Dialogue** | **Two voices** (e.g. `Charon` + `Puck` or `Charon` + `Kore`) | Dev skits, Junior vs Senior, Q&A reels | Native single-take two-speaker dialogue using `Speaker:` lines |
| **6. Free Local Fallback (`edge-tts`)** | **`km-KH-PisethNeural`** / **`km-KH-SreymomNeural`** | Offline/CLI fallback when built-in Gemini App speech is unavailable | Free neural Khmer voices without API key |
| **7. Your Own Voice / Clone** | **User Recording** (`.wav` / `.mp3`) | Personal brand, authentic founder/creator stories | Uses your real voice untouched and auto-syncs scenes, captions, and SFX to it |

> **Guided Mode prompt:** `បងចង់ប្រើសំឡេង Khmer Native Phnom Penh មួយណា?` → show `Charon (Proven Phnom Penh Default)`, `Kore`, `Puck`, `Orus`, `2-Speaker Dialogue`, or `សំឡេងផ្ទាល់ខ្លួន / Recording`.

### Mandatory Genre-Matched Voice Style Directions (Pick the Exact Match)

> **Live UI Sync (`/video`):** Adding or deleting any `- **Name:**` + `> Prompt` entry below automatically adds or removes that Voice Style in the `/video` page (no code edit or restart needed).

- **A. History, Documentary, News & Serious Analysis (`Y1`, `Y4`, `Y8`, `Y10`, `Y11`, `Y13`, `Y14`, `N1–N6`):**
  > Read ONLY the exact Khmer script below word-for-word without adding or repeating lines. Warm, sincere native Phnom Penh Cambodian storyteller speaking natural spoken documentary Khmer into a close studio mic — curious, measured, present, and human, never robotic or stiff. Strictly 100% non-tonal Cambodian Khmer pronunciation, natural chest resonance, smooth breathing between clauses, and same-voice pronunciation of English names. Zero laughing or comedy inflection.

- **B. Spoken Explainer & 3D Shorts (`R12`, `P1`, `Y6`, `R5`, `R7`, `R11`):**
  > Read ONLY the exact Khmer script below word-for-word. Natural native Phnom Penh Cambodian speaker explaining something fascinating to a friend across a table — warm, clear, curious, relaxed everyday spoken rhythm, never like a stiff newsreader or textbook. Strictly 100% non-tonal Cambodian Khmer pronunciation, natural breaths, smooth English loanwords, zero comedy over-acting.

- **C. Casual Comedy, Dev Skits & Playful Reels ONLY (`1`, `6`, `R1`, `R8`, `R9`, `Y9`):**
  > Read ONLY the exact Khmer script below word-for-word. Native Phnom Penh Cambodian older brother chatting warmly and playfully into a close podcast mic — relaxed breathing, natural micro-pauses, strictly 100% non-tonal Cambodian Khmer pronunciation, smooth same-voice English tech terms. After the funniest line, give one soft natural chuckle (សើចតិចៗ) then continue cleanly.

### Gemini TTS Human-Speech Best Practices (Verified Dec 2026)

- **Keep `style` Concise (Prevents Voice Drift):** Extra-long persona paragraphs increase accent/voice drift in Gemini TTS. Use short, concrete mood/rhythm cues (`warm and sincere`, `measured but present`, `conversational and curious`).
- **Avoid Stiff Trigger Words in `style`:** NEVER write `careful`, `monotone`, `quiet`, or `no rush` in `style` — Gemini TTS reads those as over-precise or robotic.
- **Commas + Inline `<short pause>` / `<breath>` Tags:** Join related spoken clauses with commas (not choppy periods on every fragment), and use Gemini's official angle-bracket tags (`<short pause>`, `<breath>`) sparingly at real beat twists instead of artificial silence slicing.

### Ultra-Human Khmer Voice Rules

- **Close-Mic Coffee-Table Energy:** Intimate conversational delivery—never theatrical announcer projection or stacked conflicting emotion cues.
- **Natural Micro-Dynamics:** Soft breaths between clauses; slightly quicker on casual setup (`និយាយទៅ`, `អ៊ីចឹងណា`, `ដឹងអត់`), slightly slower on key takeaways and punchlines.
- **Same-Voice Code-Switching:** Keep English tech terms (`Docker`, `Git`, `A P I`, `Server`) in the exact same warm Cambodian chest resonance—no abrupt American announcer switch.
- **Relaxed Sentence-Final Particles:** Let Phnom Penh particles (`ហ្មង`, `តើ`, `ណា`, `ហ្នឹង`, `មែនអត់`, `អ៊ីចឹង`) flow naturally instead of stiff textbook syllable-by-syllable reading.
- **Chuckle Discipline:** Include the subtle chuckle (`សើចតិចៗ`) only for *Playful Comedy / Funny Bro* or witty *Myth-Buster* styles (or use inline `<laugh>` / `<short pause>` vocal cues sparingly in Gemini App speech). Switch to crisp, no-laugh delivery for *Calm Pro*, *Documentary*, or serious topics. Never write `"ហាហា"` in scripts/captions, and never layer fake laugh tracks.

---

## 2. Spoken-Voice First Rule (`ភាសានិយាយ` ≠ `ភាសាសរសេរ`) & Genre Register

**CRITICAL HUMAN-SPEECH RULE:** VoiceOver scripts (`assets/script.txt`) MUST be written in **natural spoken Khmer (`ភាសានិយាយ`)** that rolls off a real Cambodian tongue — **NEVER stiff written textbook grammar (`ភាសាសរសេរ`)** or tongue-twisting Pali/Sanskrit compounds. Use `$STUDIO/studio/khmer-kb/00-khmer-writing-style-guide.md` for accurate spelling (`អក្ខរាវិរុទ្ធ`) and zero translationese (`វា`, `ត្រូវបាន...ដោយ`, `ធ្វើការ...`), while choosing **spoken human wording** for VoiceOver:

- **Mouth-Friendly Read-Aloud & Live Self-Research Rule:** The table below is only a starting sample—it cannot list every stiff or tricky Khmer word. Before finalizing `assets/script.txt`, test every line as spoken speech. Whenever a word or phrase feels bookish, literary, technical, or hard to pronounce aloud (e.g. heavy Pali/Sanskrit compounds like `សំណង់វិស្វកម្មស្ថាបត្យកម្ម`, `ប្រព័ន្ធតុល្យភាពឌីណាមិក`, or unfamiliar domain terms), **research it yourself** (search how native Cambodians actually say that concept in everyday spoken Khmer `ភាសានិយាយ`, Khmer explainer videos, or pronunciation references) and replace it with the natural spoken wording people really use. Keep each spoken clause to **6–12 words**.
- **3-Tier Spoken Register:**
  1. **Formal Broadcast News ONLY (`N1`, `N2`, `N4–N6`):** Clean journalistic Khmer (no slang), still active voice and easy to breathe.
  2. **Human Spoken Explainer / Documentary / Tech / 3D Shorts (`R12`, `P1`, `Y1–Y14`, `R5`, `R7`, `R11`, `N3`):** Warm, intelligent, everyday spoken Khmer (`អ៊ីចឹង`, `តែ`, `ព្រោះ`, `ពេល`, `អត់មាន`, `ម៉េចបាន`) — sounds like a smart Cambodian person explaining clearly, **NOT** a stiff textbook AND **NOT** goofy street slang (`ហ្មង`/`Bro`/`ចប់ហ្មង`).
  3. **Comedy, Dev Skits & Playful Reels (`1`, `6`, `R1`, `R8`, `R9`, `Y9`):** Full casual Phnom Penh spoken Khmer + playful particles (`ហ្មង`, `តើ`, `ណា`, `Bro`).

### Book Grammar (`ភាសាសរសេរ` — Hard to Speak) → Human Spoken Khmer (`ភាសានិយាយ` — Natural VoiceOver)

| Avoid in VoiceOver (Stiff `ភាសាសរសេរ`) | Use in VoiceOver (Natural `ភាសានិយាយ`) |
| --- | --- |
| `ដូច្នេះ` / `ហេតុដូច្នេះហើយ` | `អ៊ីចឹង` / `ចឹងហើយ` |
| `ប៉ុន្តែ` / `ទោះជាយ៉ាងណាក៏ដោយ` | `តែ` / `តែទោះយ៉ាងណា` |
| `ពីព្រោះ` / `ដោយសារតែ` | `ព្រោះ` / `ដោយសារ` |
| `ហេតុអ្វីបានជា` | `ម៉េចបាន` / `ហេតុអីបាន` |
| `នៅពេលដែល` | `ពេល` |
| `មិនមាន` / `មិនមែន` / `មិនអាច...បានទេ` | `អត់មាន` / `អត់មែនទេ` / `អត់អាច...បានទេ` |
| `ដែរឬទេ?` / `ឬទេ?` | `អត់?` / `មែនទេ?` |
| `ធ្វើការសាងសង់` / `ធ្វើការរចនា` / `ធ្វើការពិនិត្យ` | `សង់` / `រចនា` / `ពិនិត្យ` |
| `ត្រូវបានរុះរើដោយ...` | `គេរុះរើ...ចោល` (active voice) |
| `ចំនួន ២៤ ម៉ែត្រ` / `យ៉ាងច្រើន` / `យ៉ាងខ្លាំង` | `២៤ ម៉ែត្រ` / `ច្រើនណាស់` / `ខ្លាំងណាស់` |
| `យ៉ាងម៉េច` / `ដូចម្តេច` | `ម៉េច` / `ធ្វើម៉េច` |

### Phnom Penh Slang Bank (`គ្រាមភាសាខ្មែរ` — sprinkle 1–2 every 2–3 sentences)

- **Particles & anchors:** `ហ្មង`, `តើ` (`"ដើរតើ!"`), `ហ្នឹង / អាហ្នឹងហើយ`, `ក៏...ដែរ`, `នែក / អេ៎ / ហ៎`, `ណា / ណាបង`, `មែនអត់? / ត្រូវអត់?`, `សិន`, `កុំទាន់`, `វិញ`, `ផង`.
- **Hooks & transitions:** `អេ៎ បងៗ!`, `ឈប់សិន Bro!`, `កុំប្រាប់ណាថា បងនៅធ្វើបែបនេះទៀត!`, `ឥឡូវមើលនេះសិន!`, `ចុះបើអ៊ីចឹងវិញ?`, `ម៉េចបានអ៊ីចឹង?`, `តែចាំច្បាប់ដែកមួយ!`
- **Bugs & pain comedy:** `ឈឺក្បាលវិលមុខ`, `ផ្ទុះលើ Server`, `យឺតដូចអណ្តើក`, `រញ៉េរញ៉ៃដូចសំបុកចាប`, `អង្គុយយំមុខអេក្រង់`, `ជាន់គ្នាបែកផ្សែង`, `ឡើងស្ទះ`, `ចប់ហ្មង!`, `បែកការណ៍អស់!`, `កុំលេងសើចណា!`, `លើម៉ាស៊ីនខ្ញុំដើរតើ!`
- **Speed & "aha!" wins:** `លឿនដូចរន្ទះ`, `លឿនហោះហ្មង`, `ស្រួលដូចបកចេក`, `ស្អាតញាក់សាច់`, `រលូនហ្មង!`, `បាត់ឈឹង!`, `យល់ភ្លែត!`, `ច្បាស់ក្រឡែត!`, `ជួយសង្គ្រោះជីវិតហ្មង!`

---

## 3. TTS Normalization (Spoken Script vs. On-Screen CC)

Apply these rules to the **spoken TTS text** (`assets/script.txt`) while keeping clean formatted symbols (`JWT`, `0.1`, `100x`, `50%`) in on-screen captions:

- **Breath-group spacing:** Insert spaces every 4–8 spoken words; keep sentences to 6–12 words with `។` and `,` only at natural breath pauses.
- **Spell out tricky numbers/decimals:** `0.1` → `សូន្យចុចមួយ`, `100x` → `មួយរយដង`, `50%` → `ហាសិបភាគរយ`.
- **Expand short tech acronyms (letter-by-letter):** `JWT` → `J W T`, `API` → `A P I`, `SQL` → `S Q L`, `SSH` → `S S H`, `CLI` → `C L I`, `URL` → `U R L`, `DNS` → `D N S`, `HTTP/HTTPS` → `H T T P / H T T P S`, `PR` → `P R`, `OTP` → `O T P`, `SSO` → `S S O`, `SDK` → `S D K`, `VPS` → `V P S`, `CI/CD` → `C I C D`, `UI/UX` → `U I U X`.
- **Clean code tokens:** `_` → space, `/` → space, `--force` → `force`, `->` → `, `, `dotenv` → `file env`, `gitignore` → `file gitignore`, `node_modules` → `node modules`, `&` → `និង`.
- **Colloquial spelling:** Use clean standard Khmer (`អ៊ីចឹង`, `ហ្មង`, `អត់`, `ម៉េច`, `មែនអត់`, `តើ`, `ណា`, `ហ្នឹង`) to preserve non-tonal Phnom Penh cadence (~135–150 wpm).

---

## 4. Generating the Dry Voiceover (One Continuous Single-Take Rule)

**CRITICAL:** Always generate the entire 45–90s script in **one single continuous take**. Never split and stitch short reels (splitting shifts pitch/tone and sounds like multiple speakers).

### Option A (Default — No API Key): Gemini Text-to-Speech (Built-in Gemini App)

1. Prepare the normalized plain-text Khmer script (no Markdown, headings, bullets, or untagged stage directions; optional `<short pause>` / `<laugh>` inline cues only).
2. Synthesize directly with **Gemini Text-to-Speech** (built-in Gemini App speech generator) using:
   - `language_code`: `"km-KH"`
   - `voice`: `"Charon"` (or user-selected prebuilt voice, or `speakers` for 2-speaker dialogue)
   - `style`: Mandatory Native Phnom Penh Khmer Style Direction above
   - `script`: exact normalized Khmer script
3. Listen to verify natural Phnom Penh Khmer pronunciation and zero cutoff.
4. For local rendering, convert/stage the 24 kHz WAV to 48 kHz mono PCM at `assets/audio/voice.wav` (`ffmpeg -y -i <generated.wav> -ar 48000 -ac 1 assets/audio/voice.wav`) and verify duration with `ffprobe`. For Voice-Only / standalone chat, deliver the `.wav` file directly in chat.

### Option B (For Non-Gemini AIs like ChatGPT / Claude / Codex / Local CLI): Local Studio (`gemini-3.8-flash-tts`)

1. Use automatically whenever built-in Gemini App speech generation is not available (e.g., ChatGPT, Claude, Codex, or CLI agents) or when the user explicitly requests `gemini-3.8-flash-tts`.
2. Against Local Studio on `127.0.0.1:8787`, check `GET /api/config` for available models, voices, and `keyCount` (never expose API keys).
3. Call `POST /api/generate` with a unique filename, `model: "gemini-3.8-flash-tts"` (ONLY — never `gemini-2.5-flash-preview-tts`), `voice: "Charon"` (or user-selected voice), the Mandatory Native Phnom Penh Khmer Style Direction above, normalized script, `speed: 1.0`, and `enableSfx: false`.
4. Verify the returned WAV exists on disk, check duration with `ffprobe`, and stage at `assets/audio/voice.wav`. If Local Studio is unreachable, print two copy-ready code blocks: **Voice Style Direction** + **TTS-Ready Spoken Script**.

### Option C (Free Offline Fallback / User Recording): `edge-tts` or Recording

1. When the user asks for `Piseth` / `Sreymom` Edge TTS or neither built-in Gemini App speech nor `gemini-3.8-flash-tts` is available, run `.venv/bin/edge-tts --voice km-KH-PisethNeural --file assets/script.txt --write-media assets/audio/voice.mp3 --write-subtitles assets/subtitles/edge.vtt && ffmpeg -y -i assets/audio/voice.mp3 -ar 48000 -ac 1 assets/audio/voice.wav`.
2. When the user supplies their own `.wav`/`.mp3` recording, preserve the original untouched and decode/stage PCM WAV at `assets/audio/voice.wav`.
