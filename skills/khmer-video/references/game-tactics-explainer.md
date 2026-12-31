# Game Gameplay & Tactics Explainer (`R11` — eFootball Flagship + Multi-Game)

Repeatable **`9:16` (`1080×1920`, `35–60s` Reels/Shorts)** and **`16:9` (`1920×1080`, `5–10 min` YouTube Deep Guide)** tactical breakdown engine for explaining **game mechanics, formations, player playstyle combos, and in-match decisions** in natural Phnom Penh Khmer — built with **eFootball** as the flagship default and designed to plug cleanly into any other game (`MLBB`, `FC Mobile`, `PUBG`, `Valorant`, `Chess`).

---

## 1. Visual Production Modes (`$0` Free Local — Choose Best Fit)

| Mode | When to Use | Engine Stack |
| --- | --- | --- |
| **Mode A — Blender 3D Tactical Pitch + Sharp UI Overlays *(Primary Default — `Blender + UI`)*** | Formations, playstyle synergy combos, zone spacing, off-ball runs, team tactics | Official `blender_blender` MCP (4-phase GPU-checked 3D emerald stadium pitch, crisp white markings, floodlight glow, smooth overhead/isometric camera zoom per zone) + crisp HyperFrames / CoreText / SVG player tokens, animated arrows, synergy links, and `Kantumruy Pro` captions composited outside Blender |
| **Mode B — Pure HyperFrames / SVG 2D Tactical Board *(Fast `$0` Fallback)*** | Quick turnaround or when Blender MCP is offline | Deterministic `9:16` / `16:9` dark-emerald stadium board in HyperFrames with animated formation transitions, pulsing zone rings, playstyle badges, and `"Say A → Animate A"` beat triggers locked to `timings.json` |
| **Mode C — Real Gameplay Clip + Freeze-Frame Breakdown *(When User Supplies Screen Recording)*** | Explaining real match mistakes, skill moves (`Double Touch`, `Match-Up`), goal replays, or live gameplay tips | User screen recording (`assets/raw/`) + `T7` (`auto_reframe.py` / crop) + `0.8–1.5s` freeze-frame on the key decision moment + spotlight ring, tactical arrow, and bold Khmer callout pill (`កុំចុច Press ឆៅៗ!`), then resume play |

> **CRITICAL KHMER RULE:** Never place Khmer text inside Blender 3D text objects. Keep Blender focused on the 3D stadium pitch, lighting, 3D ball/pucks, and camera dolly — composite all player position tags (`CB`, `DMF`, `AMF`, `CF`), playstyle badges, arrows, and `Kantumruy Pro` captions cleanly in the final overlay pass.

---

## 2. eFootball Flagship Knowledge Base (Verified Core Tactics)

Use accurate in-game **eFootball** terms so players immediately trust the breakdown. Keep English position/playstyle terms crisp on screen (`CB`, `DMF`, `Hole Player`), while expanding short acronyms in Spoken TTS (`assets/script.txt`) so `Charon` pronounces them cleanly (`C B`, `D M F`, `A M F`, `C F`).

### A. Best Player Playstyle Synergy Combos by Position (Inspired by Viral Shorts Format)

| Zone / Position | Recommended Combo | Why It Works (Core Tactical Payoff) | Common Mistake to Warn Against |
| --- | --- | --- | --- |
| **Center Backs (`CB` + `CB`)** | **`Destroyer` + `Build Up`** | `Destroyer` steps up aggressively to press and win tackles; `Build Up` holds a deep line and covers the gap left behind | Pairing two `Destroyer` CBs leaves huge space behind for through-balls |
| **Fullbacks (`LB` / `RB`)** | **`Attacking Fullback` + `Defensive Fullback`** *(or `Full-Back Finisher` + covering CB)* | One side overlaps to create width & crosses while the opposite side stays back to form a safe 3-back shape against counter-attacks | Pushing both fullbacks high at once leaves both wings open on transitions |
| **Midfield (`DMF` + `CMF`)** | **`Anchor Man` + `Box-to-Box`** *(or `Anchor Man` + `Orchestrator`)* | `Anchor Man` shields the space in front of CBs and never drifts out of position; `Box-to-Box` links defense and attack tirelessly for 90 minutes | Using no `Anchor Man` (or only attacking CMFs) lets opponents run straight through the center |
| **Attacking Mid & Wingers (`AMF` / `LWF` / `RWF`)** | **`Hole Player` + `Creative Playmaker`** *(or `Prolific Winger` / `Roaming Flank`)* | `Creative Playmaker` drops to receive and thread passes; `Hole Player` bursts late into the penalty box as an unmarked second striker | Stacking only `Creative Playmaker` players makes everyone drop deep with nobody attacking the box |
| **Strikers (`CF` / `CF + SS`)** | **`Goal Poacher` + `Deep-Lying Forward`** *(or `Goal Poacher` + `Target Man` / `Fox in the Box`)* | `Goal Poacher` attacks the shoulder of the last defender for through-balls; `Deep-Lying Forward` / `Target Man` pulls a CB out and opens the lane | Playing two static strikers with zero off-ball runs makes attacks predictable |
| **Goalkeeper (`GK`)** | **`Offensive Goalkeeper`** *(Quick Counter / High Line)* vs **`Defensive Goalkeeper`** *(Long Ball Counter / Deep Line)* | Matches keeper sweep range to your defensive line height | Using a `Defensive GK` behind a very high line gets caught by chipped through-balls |

### B. Team Playstyles & Popular Meta Formations

- **Team Playstyles:** `Quick Counter` (high press + fast vertical runs), `Long Ball Counter` (compact deep block + fast counter transitions), `Possession Game` (short passing triangles + patient buildup), `Out Wide` (wing overloads + crosses), `Long Ball` (direct target-man play).
- **Popular Formations:** `4-2-1-3` (balanced meta), `4-2-2-2` (2 AMFs + 2 CFs central overload), `4-1-2-3` (double AMF/CMF attack), `4-3-1-2` (diamond quick counter), `3-2-3-2` (3-back high pressure).
- **Key Mechanics for Micro-Tutorials:** `Match-Up` defending (cut passing lanes instead of spamming Dash/Press), `Double Touch` skill move timing, `Stunning Shot` / `Stunning Pass` power gauge, `Super Cancel` movement correction, and manual GK rush timing.

### C. Spoken TTS vs. Clean Display CC Table (eFootball Khmer Hygiene)

| Display Caption / On-Screen Card | Spoken TTS (`assets/script.txt`) | Natural Khmer Meaning |
| --- | --- | --- |
| `CB` / `DMF` / `CMF` / `AMF` / `CF` / `GK` | `C B`, `D M F`, `C M F`, `A M F`, `C F`, `G K` | ខ្សែការពារកណ្ដាល / បម្រើការពារ / បម្រើកណ្ដាល / បម្រើប្រយុទ្ធ / ខ្សែប្រយុទ្ធ / អ្នកចាំទី |
| `4-2-1-3` / `4-2-2-2` | `បួន ពីរ មួយ បី` / `បួន ពីរ ពីរ ពីរ` | ទម្រង់លេង |
| `Destroyer + Build Up` | `Destroyer បូក Build Up` | អ្នកកាត់បាល់រឹង + អ្នកចាំបិទចន្លោះ |
| `Anchor Man + Box-to-Box` | `Anchor Man បូក Box to Box` | អ្នកការពារមុខតំបន់ + អ្នករត់ជួយទាំងលើទាំងក្រោម |
| `Hole Player + Goal Poacher` | `Hole Player បូក Goal Poacher` | អ្នករត់ចូលប្រអប់ + ខ្សែប្រយុទ្ធចាំបំបែកអន្ទាក់ Offside |

---

## 3. Viral Short Script Blueprint (`35–60s` Reels/Shorts — `9:16`)

Follow the **Zone-by-Zone Tactical Reveal** formula (matching high-retention eFootball Shorts pacing — visual beat every `2.0–3.0s`, zero black Frame 0):

1. **`0:00–0:03` Mistake / Curiosity Hook (Full Pitch + Red Alert Flash):**
   - Call out a painful ranked-match mistake immediately.
   - Example: *"លេង eFootball ដាក់ C B ពីរនាក់ Destroyer ទាំងពីរ? អ៊ីចឹងហើយបានចាញ់បាល់វាយបករាល់ដង!"*
   - Visual: 3D pitch zooms fast onto backline; two red `Destroyer` tokens sprint forward leaving a giant pulsing red gap behind them. SFX: `pop` + `whoosh`.
2. **`0:03–0:14` Defense Zone (`CB` + Fullbacks):**
   - Camera slides smoothly to the defensive third.
   - Show **`Destroyer` + `Build Up`** with a green synergy connector line; animate `Destroyer` pressing forward while `Build Up` holds a shield arc behind, plus `Attacking` + `Defensive Fullback` balance. SFX: `ding` + `click`.
3. **`0:14–0:26` Midfield Engine (`DMF` + `CMF`):**
   - Camera dollies up to center circle.
   - Lock **`Anchor Man`** inside a glowing defensive shield zone while **`Box-to-Box`** animates a smooth up-and-down vertical arrow connecting both boxes. SFX: `whoosh` + `ding`.
4. **`0:26–0:42` Attacking Combo (`AMF` + `CF`):**
   - Camera pushes into the final third / penalty box.
   - Animate **`Creative Playmaker`** passing diagonally into space as **`Hole Player`** bursts late into the box alongside **`Goal Poacher`** breaking the offside line. SFX: `pop` + `chime`.
5. **`0:42–0:55` Full 11-Player Recap + Single CTA:**
   - Pull camera out to full formation view (`4-2-1-3` or `4-2-2-2`) with all green synergy links glowing cleanly.
   - Single human CTA: *"សាកដូរតាមនេះមើលបង! បងកំពុងលេងទម្រង់អ្វី Comment ខាងក្រោម!"* (Optional loop phrase back to `0:00`).

> **For `16:9` YouTube Deep Guides (`5–10 min`):** Expand each zone into a dedicated chapter (`00:00` Intro → Formation Setup → Defense → Midfield → Attack → Individual Instructions & Manager Choice → Live Match Examples), keeping burned-in captions off and exporting `output/captions.srt`.

---

## 4. Blender 3D Tactical Pitch + UI Arrow Visual Spec (Mode A)

When `blender_blender` MCP is connected, follow the **4-Phase Iterative Workflow** in [blender-3d-production.md](blender-3d-production.md):

1. **Phase 1 (3D Pitch Blockout):** Build a clean emerald grass pitch plane with mowed stripe bands, crisp white touchlines/penalty boxes/center circle, low-poly 3D goal frames + subtle dark stadium perimeter, and an elevated isometric/overhead camera (`35–50mm`) keyed to move cleanly between Defense, Midfield, Attack, and Full Pitch.
2. **Phase 2 (Stadium Lighting & Materials):** Deep night stadium atmosphere (`#09111A` world), soft overhead corner floodlights, subtle turf roughness variation, glowing neon zone rings (green `#22C55E` = safe cover/synergy, amber `#FACC15` = active focus, red `#EF4444` = gap/danger, cyan `#38BDF8` = run/pass vector).
3. **Phase 3 (3D Tokens / Optional 3D Ball & Arrows):** Place clean circular 3D tactical discs/pucks at formation coordinates (leaving player names/Khmer labels for the sharp 2D overlay pass so zero text blurs or breaks!).
4. **Phase 4 (Pre-Flight GPU + 3-Beat Inspection → Render):** Check GPU acceleration, inspect 3 key beats via `get_screenshot_of_area_as_image(area_ui_type="VIEW_3D")` and `render_thumbnail_to_path` (Defense Zoom, Midfield Engine, Attack Box — verifying `9:16` safe zone `y: 220..1560` and caption band `y: 1320..1480` stay unobstructed), render silent `cache/blender_raw.mp4`, then composite crisp player role labels, playstyle badges, animated SVG arrows, and `Kantumruy Pro Bold` karaoke captions on top!

### Tactical Overlay Legend (Consistent Across Every Video)

- **Solid Cyan/Yellow Arrow (`→`):** Player off-ball run or aggressive press.
- **Dashed White/Green Arrow (`⇢`):** Pass lane or defensive cover shift.
- **Glowing Green Line (`━━`):** Positive playstyle synergy link (`Destroyer ↔ Build Up`, `Anchor Man ↔ Box-to-Box`).
- **Red Pulsing Zone (`✕`):** Exposed defensive gap or common ranked mistake.
- **Minimal `"Say A → Animate A"` Focus:** Whenever voiceover names a position or playstyle (`Anchor Man`, `Hole Player`), scale its token `1.0 → 1.06×`, brighten its border (`#FACC15`), and dim unrelated players to `0.55` opacity.

---

## 5. Multi-Game Extension Pattern (Beyond eFootball)

Default to **eFootball** unless the user names another game. When the user asks for another game, keep the exact same pipeline (3-mode visuals, 8-beat retention hook, `"Say A → Animate A"`, locked `timings.json`, Khmer captions, QA) and swap only the **Game Pack**:

| Game | Board / Visual Stage | Key Units & Arrows | Popular Khmer Topic Hooks |
| --- | --- | --- | --- |
| **eFootball *(Default)*** | 3D Emerald Football Pitch | `GK/CB/LB/RB/DMF/CMF/AMF/CF` tokens, playstyle combos, run/cover arrows | Best playstyle combos, `4-2-1-3` vs `4-2-2-2`, Match-Up defending, Double Touch |
| **Mobile Legends (`MLBB`)** | 3D / 2D Land of Dawn Minimap | Gold/Exp/Mid/Roam/Jungle icons, rotation paths, Turtle/Lord timers, counter-pick cards | Roam rotation first 2 min, counter-pick meta heroes, wave freeze |
| **FC Mobile** | 3D Football Pitch | Work-rate (`H/H`, `M/H`) + skill moves + H2H formation spacing | Best H2H formation, skill stun timing, defending pace abusers |
| **PUBG Mobile / Valorant** | 3D / Top-Down Tactical Map | Smoke/flash arcs, crossfire angles, safe-zone rotation lines, loadout cards | Final circle positioning, site execute smokes, peek advantage |
| **Chess / Strategy Games** | 3D Wooden/Dark Chessboard | Piece highlight squares, attack vectors, fork/pin arrows | 3 opening traps, endgame king activity, blunder breakdown |

---

## 6. Audio, Sync & Mandatory QA Gate

- **Voiceover:** Built-in Gemini Speech `Charon` (`km-KH`, `1.0×` energetic yet clear older-brother coaching tone, `-16 LUFS`, `<= -1.5 dBTP`). Insert brief commas before English game terms (`eFootball`, `Anchor Man`, `Hole Player`).
- **BGM & SFX:** Upbeat Reels Tech/Sports Beat ducked `-22` to `-24 dB` under speech + crisp frame-locked SFX (`whoosh` on camera zone slides, `pop`/`ding` on synergy links, `click` on stat pills, `thud`/`boom` on mistake warnings).
- **Mandatory Gates:** `align_captions.py` → `verify_sync.py` (pre- and post-render) → `qa_video.py` + `timeline_view.py` + 4×4 contact sheet check → clean `output/` (`reel.mp4`/`video.mp4`, `thumbnail.png`, `captions.srt`, 1-option `post.txt` with `< 100`-char `TITLE:`).
