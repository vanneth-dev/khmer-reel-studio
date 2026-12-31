# Style Guide — One-Shot Drone 3D Explainer Look

Reference look: "Three D Series" / "The Building Box" vertical `9:16` (`1080×1920`, `30 fps`) 3D engineering & geography explainer Shorts with **zero cuts**.

## 1. Story Structure (5 Physical Beats)

| Beat | Share of Video | What Happens Visually |
| :--- | :--- | :--- |
| **1. Hook** | First `2–4 s` | Something impossible or dramatic is ALREADY happening on Frame 0 (pillars hanging in mid-air, bridge twisting, giant wheel rotating). Passes the Sound-Off Frame-0 Gate. Camera tilts or pushes in. |
| **2. Normal** | `~15%` | The ordinary version works: a bridge with cars crossing, a tower standing, ships sailing. |
| **3. Problem** | `~20%` | The physical cause appears (a boat, wind streaks, soft soil, storm flood). The guilty part **flashes RED** on the exact spoken word. |
| **4. Destroy** | `~15%` | The weak version fails: shrinks, sinks into foam, snaps on a hinge, or falls with a splash burst. Follow with a **`0.5–1.0 s` calm pause** on the empty scene. |
| **5. Fix + Reveal** | `~35%` | The better design **grows in piece by piece** (`popIn` with `~10%` overshoot / `beams` / `growClipX`), the key fix part **flashes ORANGE**, then a slow `40–90°` reveal orbit and a final low side angle with the **red arrow (`drawArrow`)** sliding along the key detail. |

## 2. Camera (The Most Important Part)

- One virtual drone that **never stops and never cuts**. Motion is smooth and continuous, easing between keyframes via Hermite spline (`engine.js` `cameraPath`).
- Combines three moves:
  - **Tilt** (sky → subject at the start)
  - **Truck / Pan** (follow the moving boat, wind, or falling piece)
  - **Orbit** (circle the finished structure during the reveal)
- **Height:** Slightly above the structure (`deck height × 1.5` to `× 4`), looking slightly down at a `3/4` angle. Final shot drops **low and to the side**, close to the key mechanism.
- **Vertical `9:16` Composition:** Subject sits in the middle band; water/ground fills the bottom `40–55%`; sky and hills fill the top.
- Use `pol(distance, angle°, height)` keyframes around the subject: distance `110–170` for big structures (span `~100` units), `50–90` for single buildings. `0°` = front (`+Z`); shift `10–40°` per keyframe (`2–3 s` apart) for a smooth orbit.
- **Hard Rule:** Every important object stays **fully in frame** at its key moment — never sliced in half by the frame edge.

## 3. Animation Language

| Effect | Visual Motion | Engine Tool (`engine.js`) |
| :--- | :--- | :--- |
| **Grow in** | Scale `0 → 1` with `~10%` overshoot over `0.3–0.5 s`, piece by piece outward from a source (tower, ground, one end) | `popIn(t, t0, dur)`, `beams().update(growFn)`, `growClipX()` |
| **Shrink / sink** | Scale `→ 0` or slide down into water/ground over `0.3–0.7 s`, with white foam | `popOut()`, move `position.y`, `setFoam()` |
| **Colour flash** | Entire object turns ONE solid colour for `0.25–0.3 s`, then returns to base. No text needed. | `flash(mat, t, [[t0, RED]], baseHex)` |
| **Snap / fall** | Hinge rotation + gravity drop, then splash burst and foam patch | piece matrix, `splashes()` |
| **Living props** | Cars glide along lanes, steamboat rocks with wake, waves keep rippling | `cars()`, `makeBoat()`, water shader |
| **Flow** | White streaks show wind or water current bending around obstacles | `windStreaks().update(t, level, bendFn)` |
| **Pointer** | Red 2D arrow slides along a 3D path and fades out cleanly at the end | `drawArrow()` |
| **Rewind** | After hook: quick white flash, motion runs backwards fast, then calm | `whiteFlash()`, time-reversed phase |

## 4. World Design & Colour Meaning

- **Lighting:** Clear midday sun from upper-left, soft shadows, deep-blue-to-pale-blue sky gradient, neutral saturated tone mapping (daylight default; use sunset/night only if the story strictly needs it, keeping everything clearly readable).
- **Water:** Bright cyan-blue to deep blue, soft reflections (`Reflector.js`), white wispy current streaks, sun glint, and foam patches where objects hit.
- **Land:** Grassy green with lighter dry patches, one hero hill behind the subject, distant hills with an open sea gap on the horizon.
- **Structures:** Clean white or light-grey concrete, simple geometric forms (boxes, cylinders, tubes, flared pillar caps, thin railings). Zero grime, zero logos, zero baked-in watermarks.
- **Props:** Tiny, simplified scale — low-detail cars (red/blue/white/black/yellow), steamboat (brown hull, white cabin, yellow funnel), cone trees, red-roof box houses.
- **Semantic Colours:** **RED** = problem or guilty cause · **ORANGE** = engineering fix or key mechanism · **YELLOW / PINK** = secondary detail to notice. Time each flash to the exact spoken word.
- **Audio:** Voiceover drives everything. Soft mid-story procedural SFX sit clearly underneath the voice. **STRICT ZERO OUTRO SFX** after the final spoken word.

## 5. What Stories Fit Best

- **Great Fit:** Physical causes you can show with 3D shapes + clever engineering fixes — bridges, dams, canals, locks, tunnels, towers, skyscrapers, lighthouses, harbours, railways, islands, rivers, historic collapses, and Cambodian/ASEAN engineering landmarks.
- **Poor Fit:** Stories requiring expressive talking human faces, text-heavy data tables, or purely abstract philosophy (reframe those into a physical "why" mechanism or use another `khmer-video` style).

## 6. Do / Don't

- **DO** keep one continuous world for the entire video and transform objects inside it.
- **DO** lock every colour flash and collapse to the exact spoken word from `timings.json` / `pauses.js`.
- **DO** leave a `0.5–1.0 s` calm moment after destruction before the rebuild grows in.
- **DON'T** cut, fade to black, add text walls, burn third-party banners, or let music/SFX fight the voice.
- **DON'T** fly the camera through objects or under the ground, or expose the edge of the world.
