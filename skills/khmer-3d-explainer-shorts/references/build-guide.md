# Build Guide — Writing `story.js` & Rendering (`$0` Local)

`template/` is a complete offline Three.js render project:

```text
template/
├── index.html                  loads story.js (do not change)
├── engine.js                   3D engine: world, water, camera, effects, capture (do not change)
├── story.js                    THE ONLY FILE YOU WRITE per story
├── examples/pisa_story.js      second reference example (dry land world)
├── render.js                   mixes procedural SFX under voiceover + captures MP4 via FFmpeg
├── pauses.js                   detects voiceover length and speech chunks
├── audio/voiceover.mp3         voiceover audio (or pass --audio <voice.wav> to render.js)
├── vendor/                     offline Three.js + Reflector.js (zero CDN needed)
└── START_RENDER.bat / PREVIEW.bat / FIND_PAUSES.bat   Windows helpers
```

## 1. Real Timing From Voiceover (Zero-Guessing Gate)

Run both studio alignment and pause detection on `assets/audio/voice.wav` (or `audio/voiceover.mp3`):

```sh
python3 "$STUDIO/skills/khmer-video/scripts/align_captions.py" \
  --audio assets/audio/voice.wav \
  --script assets/script.txt \
  --engine auto \
  --out-timings timings.json \
  --write-srt assets/subtitles/captions.srt

node template/pauses.js assets/audio/voice.wav
```

Map every spoken clause to `T = {...}` and set `DURATION = voiceLength + 0.5`:
- **Colour flash:** start of the exact word it refers to (`0.25–0.3 s` solid flash).
- **Destruction:** on the exact action verb (*snapped / sank / collapsed / បាក់ / លិច*).
- **Rebuild:** start right after the fix sentence begins and finish before it ends.
- **Red arrow:** during the final payoff sentence, fading out `0.5 s` before the end.

## 2. `story.js` Skeleton

```js
import { THREE, clamp, smooth, ease, lerp, popIn, popOut, scene, buildWorld, riverValley, meadow, seaIslands,
  setFoam, MAT, shadowed, box, cyl, add, beams, beam, HIDE, unitBox, makeStripGeo, deformStrip, growClipX,
  flash, RED, ORANGE, YELLOW, PINK, cars, makeBoat, makeTree, makeHouse, windStreaks, splashes,
  cameraPath, pol, drawArrow, whiteFlash, start, setMood, terrainHeight } from './engine.js';

const DURATION = 0;                 // voiceover length + 0.5s
const T = { HOOK_END: 0, ... };     // exact beat times from real audio

buildWorld({ terrain: riverValley({ shoreX: 86 }) }); // or meadow() / seaIslands({ islands: [...] }), water: false for dry land
// Build 3D objects here (1 unit ≈ 1m toy scale; water at y = 0; keep subject within ~120 × 60 units)
cameraPath([[0, pol(150, 40, 20), [0, 12, 0]], /* keyframes every 2-3s */ [DURATION, pol(60, -30, 6), [0, 8, 0]]]);
function update(t) { /* set every object's state as a pure function of t */ }
function overlay(t) { whiteFlash(t, T.HOOK_END); drawArrow(t, k => new THREE.Vector3(...), T.ARROW_IN, T.ARROW_OUT); }
start({ duration: DURATION, update, overlay, sfx: [ /* mid-story cues only; zero outro SFX */ ] });
```

## 3. Engine API Cheat-Sheet (`template/engine.js`)

| Need | API Call |
| :--- | :--- |
| River valley along Z | `riverValley({ shoreX, road, roadY, mountains })` (land at `|x| > shoreX`) |
| Dry land / meadow | `meadow({ flatRadius, baseY })` + `buildWorld({ water: false })` (ground at `y = 3`) |
| Sea with islands | `seaIslands({ islands: [[x, z, radius, height]] })` |
| Sunset / night mood | `buildWorld({ mood: 'sunset' })` (keep clearly readable) |
| Box / cylinder | `add(box(w, h, d, MAT.concrete), x, yCenter, z)` · `add(cyl(rTop, rBot, h, mat), x, y, z)` |
| Flashable material | `const m = MAT.color('#eef0f1')` → `flash(m, t, [[T.X, RED]], '#eef0f1')` |
| Bendable deck / wall | `makeStripGeo(x0, x1, segs, strips, baseY)` + `deformStrip(mesh, fn)` |
| Truss / cables / struts | `beams([[p0, p1, thick], ...]).update((b, i) => grow0to1)` |
| Outward surface grow | `const g = growClipX(mat, [x1, x2]); g.value = radius` |
| Grow / remove object | `obj.scale.setScalar(Math.max(0.001, popIn(t, t0) * popOut(t, t1)))` |
| Sink + water foam | `obj.position.y = baseY - 15 * ease((t - t0) / 0.7)` + `setFoam(x, z, amount)` |
| Hinge fall | `translate(hinge) · rotZ(a) · translate(-hinge) · drop` (see `story.js` `pieceMatrix`) |
| Splash / dust burst | `const s = splashes([{ t, x0, x1, n: 400, y: 0 }]); s.update(t)` |
| Traffic & boats | `cars({ y: (x, t) => deckY }).update(t, scale)` · `makeBoat()` |
| Wind / current streaks | `windStreaks({...}).update(t, level, (x, y, z, t) => bentY)` |
| Red pointer arrow | `drawArrow(t, k => pointOnPath, tIn, tOut, size)` inside `overlay(t)` |
| Ground height | `terrainHeight(x, z)` |

## 4. Camera Recipe

1. **Hook:** Close or low, looking at the dramatic motion, tilting/pushing in within `2 s`.
2. **Normal:** `3/4` view, distance `~1.3×` subject size.
3. **Problem:** Angle that spotlights the cause (end-on for wind, low over water for boat, high for flood).
4. **Destroy:** Follow the falling part, aim slightly below it, keep gliding.
5. **Rebuild:** Pull WIDE so every growing piece stays fully in frame.
6. **Reveal:** Orbit `40–90°` around the finished structure.
7. **Final:** Low side close-up on the key mechanism where the red arrow slides.

Place keyframes every `2–3 s`, shifting angle `10–40°` and distance `< 30%` per step. Last keyframe time = `DURATION`.

## 5. Procedural SFX Cues (Royalty-Free, Synthesized in `render.js`)

`wind {from, to, level}` · `groan {from, to}` · `rumble {at, dur}` · `crack {at}` · `thump {at}` · `splash {at}` · `whoosh {at}` · `ding {at}` (on flashes) · `clank {from, to}` (building).

> **Studio Rule:** Keep SFX clearly under the voiceover and **NEVER place any SFX cue after the final spoken word** (strict zero outro SFX).

## 6. Render & Pre-Render Quality Checklist

```sh
# 1. Draft preview check (fast 540x960 slice)
node render.js --audio "$PROJECT_DIR/assets/audio/voice.wav" --w 540 --h 960 --from 0 --to 6 --out preview.mp4

# 2. Full 1080x1920 30fps studio export
node render.js --audio "$PROJECT_DIR/assets/audio/voice.wav" --out "$PROJECT_DIR/output/video.mp4"
```

- [ ] Frame 0 is immediately engaging even with sound OFF (no empty sky/blank water).
- [ ] Subject stays fully in frame at every beat; camera never enters an object or goes underground.
- [ ] Every flash lands on its exact word; every destruction lands on its exact verb.
- [ ] Old broken parts hide after destruction; new parts stay hidden until their grow-in beat.
- [ ] Water reflections and white streaks are crisp; daylight colours stay bright and saturated.
- [ ] `DURATION >= voiceLength`; final `0.5 s` is calm with zero outro SFX.
- [ ] Passes `verify_sync.py` + `qa_video.py` + 4×4 contact-sheet visual review.
