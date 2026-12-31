# Voiceover Script Guide (Natural Spoken Khmer `ភាសានិយាយ` & English)

Inherits global VoiceOver & spoken-Khmer rules from [../../khmer-video/references/khmer-voice-and-script.md](../../khmer-video/references/khmer-voice-and-script.md).

## 1. Spoken-Language First (`ភាសានិយាយ` — NOT Stiff Book Grammar `ភាសាសរសេរ`)

Write `assets/script.txt` the way a real Cambodian person actually **speaks** when explaining something cool — never stiff textbook grammar or heavy Pali/Sanskrit words that sound robotic or hard to pronounce in TTS:

- **Swap Stiff Grammar → Natural Spoken Khmer:**
  - `ដូច្នេះ` → `អ៊ីចឹង` · `ប៉ុន្តែ` → `តែ` · `ពីព្រោះ` → `ព្រោះ`
  - `ហេតុអ្វីបានជា` → `ម៉េចបាន` / `ហេតុអីបាន` · `នៅពេលដែល` → `ពេល`
  - `មិនមាន` / `មិនមែន` → `អត់មាន` / `អត់មែនទេ` · `ដែរឬទេ?` → `អត់?`
  - `ធ្វើការសាងសង់` → `សង់` · `ត្រូវបាន...ដោយ` → active voice (`គេ...`)
  - `ចំនួន ២៤ ម៉ែត្រ` → `២៤ ម៉ែត្រ` · `យ៉ាងខ្លាំង` → `ខ្លាំងណាស់`
- **Self-Research Unfamiliar / Hard-to-Speak Words:** No static swap list can cover every Khmer word. Whenever any engineering, geography, or formal Khmer word feels stiff or hard to pronounce aloud (e.g. `ប្រព័ន្ធតុល្យភាពឌីណាមិក`), **research it yourself** to verify how native Cambodians naturally explain it in spoken Khmer (`ភាសានិយាយ`) before locking `assets/script.txt`.
- **No Goofy Comedy Slang Either:** Keep it smart, curious, and warm — skip street slang like `ហ្មង`, `Bro`, `ចប់ហ្មង` on engineering/geography topics.
- **Natural Breath Pauses:** Use short **6–12 word** spoken lines, commas between linked thoughts, and `<short pause>` (sparingly at big twists) instead of choppy fragments.

## 2. Pace & Word Budget

- **Target Pace:** `~2.5` spoken words/sec (`1.0×` natural Phnom Penh spoken rhythm via Gemini TTS `Charon` `km-KH`).
  - `20–25 s` ≈ `50–65` words (5 beats)
  - `30–40 s` ≈ `75–100` words (7 beats)
  - `45–60 s` ≈ `110–150` words (9–10 beats)

## 3. Hook Formulas (First 3 Seconds — Must Match Frame 0)

- **Natural Spoken Khmer hooks (human speech, zero book stiffness):**
  - `ឆ្នាំ ១៩៤០ ស្ពាននេះរង្គើរហូតបាក់ខ្ទេច, ទាំងដែលខ្យល់អត់សូវខ្លាំងផង។`
  - `ស្ពានមួយនេះអត់មានសសរក្នុងទឹកទន្លេទេ, តែវិស្វករធ្វើចឹងមានហេតុផល។`
  - `ម៉េចបានស្កុតឡែនសង់កង់យក្សមួយ ដើម្បីលើកទូកឆ្លងភ្នំ?`
- **English patterns:**
  - *"In [year], this [thing] [did something impossible]… and [twist]."*
  - *"This [thing] has no [expected part]… and that's on purpose."*

## 4. Beat Templates by Length (Story-Driven — Never Pad)

- **20–25 s (5 beats):** Hook (1 line) → Normal (1 line, cause flashes RED) → Problem + Failure (2 short lines) → The Fix (1 line, grows + ORANGE flash) → Payoff (1 line, red arrow).
- **30–40 s (7 beats):** Add one plain-language physics "why" line + slower reveal orbit before payoff.
- **45–60 s (9–10 beats):** Add a concise backstory line + before/after comparison + closing real-world fact.

## 5. Clean Payoff & TTS Normalization

- **Every line must be visible in 3D.** If you can't animate it, cut it.
- **End cleanly on the payoff** (better loopability; zero generic Subscribe/Like/Comment outro CTA).
- **TTS Normalization:** Use round spoken numbers (`២៤ ម៉ែត្រ`, `៥ នាទី`), insert a brief comma before English names (`Falkirk Wheel`, `Tacoma Narrows`), and keep zero stage directions inside `assets/script.txt`.

## 6. Gate 1 Script Table Format

| Time | Spoken Line (`assets/script.txt` — `ភាសានិយាយ`) | What's On Screen (3D Action / Flash / Camera) |
| :--- | :--- | :--- |
| `0–3 s` | `ឆ្នាំ ១៩៤០ ស្ពាននេះរង្គើរហូតបាក់ខ្ទេច, ទាំងដែលខ្យល់អត់សូវខ្លាំងផង។` | Camera tilts down from towers onto twisting bridge deck |

Follow the table with the clean copy-paste `assets/script.txt` block ready for Gemini TTS (`Charon`, `km-KH`).
