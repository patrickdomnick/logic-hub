# Spec 01 History — Design Deltas & Iteration Log

Search this file with `grep -n` rather than loading it whole. Add a dated delta section before major mechanic or visual changes.

## 1. v0.1.0 Initial Template Baseline (`Status: Locked`)
- Established `Prism Pulse` minimal raytraced starter game exercising TinyGo WASM, WebGPU WGSL raytracing, GF(2) optimal solver, 24h solar lighting, procedural audio, haptics, and Cloudflare D1 anti-cheat bounds.

## 2. Logic Hub Multi-Game Architecture & Bridges v1 (`2026-12-10`)
- Transformed the starter template into **Logic Hub** (`logic-hub`, sync prefix `LH-`), a 100% chill pluggable collection of self-contained logic games sharing unified raytraced palettes, 24h solar lighting, 0-FPS idle loop, audio/haptics, direct resume, deterministic seeded 1–100 + 101+ endless + UTC Daily modes, cross-device sync, and hint-free **Levels Progress** & **Daily Completed** leaderboards.
- Split simulation into shared `sim/core/` and per-game WASM/WGSL modules (`sim/games/<id>/` → `public/games/<id>.wasm`, `src/games/<id>/shader.wgsl`).
- Replaced `Prism Pulse` with **Bridges** (`bridges`), simplifying `patrickdomnick/conveyer-sushi` to Classic Hashiwokakero + solver-proven **Roadblocks** and **Overpasses** (dropping `∞` Limitless, Directional Ports, 4 theme worlds, and continuous animated travelers for true 0-FPS idle).
- Curated 100 solver-verified unique-solution seeds (`sim/cmd/curate-seeds` → `sim/games/bridges/seeds.go`) across 4 escalating tiers (`1–25` Classic, `26–50` Roadblocks, `51–75` Overpasses, `76–100` Both).

## 3. Visual, Audio/Haptics UX & Deployment Polish (`2026-12-11`)
- Fixed thin-box `boxNormal` world-space face selection (`src/renderer/common.wgsl`) and seated board-resting AABBs (`fmins`, non-overpass bridges, Roadblocks) at `y = -0.015` to eliminate vertical frame seam artifacts.
- Added active-bridge ground contact shadows, anti-aliased Roadblock bevels, and golden Overpass end-abutment brackets (`src/games/bridges/shader.wgsl`).
- Added layered Web Audio harmonic overtones (`src/audio/soundscape.ts`), expanded iOS Taptic overlays + projected DOM station-satisfaction `✓` callouts + smart Undo/Reset disabled states (`src/main.ts`, `src/style.css`), plus backdrop-click dismissal & auto-scroll in Levels (`src/ui/sheets.ts`).
- Added GitHub Pages origin to Worker CORS (`workers/api/wrangler.toml`) and live deployment checklist in `SETUP.md`.

## 4. Game #2 — Chambers (`chambers`) (`2026-12-11`)
- Added self-contained **Chambers** WASM simulation (`sim/games/chambers/` → `public/games/chambers.wasm`, `SceneFloats = 944`), WebGPU `O(1)` 3×3-LUT raytracer (`src/games/chambers/shader.wgsl`), and client plugin (`src/games/chambers/index.ts`).
- Implemented 2-Star Battle core rules (`8×8 → 10×10`, 2 faceted 3D Star Prisms per row/col/room, zero 8-neighbor touching, 2-pip row/col frame rim indicators) plus 3 escalating spatial mechanics: **Blocked Pillars**, **Special `1`/`3` Chambers** (carved floor badges, quotas summing to `2N`), and **Linked Pads** (paired atomic rune pads).
- Built zero-allocation 100-bit bitmask unit-packing & pigeonhole deductive solver (`DeduceSolve` + `CountSolutions` + `FindAlternateSolution`) and bimodal wall-carving generator; curated 100 load-bearing human-solvable seeds (`sim/cmd/curate-chambers` → `sim/games/chambers/seeds.go`), 101+ Endless, and UTC Daily support.
- Added per-cell tap cycling (`Empty -> Manual × -> Star Prism -> Empty`), drag painting (`×` in 1 Undo step), Auto-Crossout setting (default On, preserves Manual `×`), explanatory HUD Hint reasons (`alertKeys` / `hintKeys`), isolated Worker `KNOWN_GAMES` leaderboards (`bridges` & `chambers`), and multi-game PWA caching + contract parity checks.

## 5. Chambers UX, Onboarding, Distinct Piece Visuals & Control Refinements (`2026-12-11`)
- **Visual-Only Unmistakable Hints**: Removed Chambers text hint banners (`hintKeys: {}`) in favor of direct spatial cues that stay lit at 0-FPS idle after their `3.5s` pulse settles — golden glow + crisp 8-point golden star silhouette for forced placements (`CellFlagHintPlace`), and crimson aura + ruby-red Star Prism mesh for contradicting placements to remove (`CellFlagHintRemove`).
- **Easier Guided Tier 1 (`Lv 1–25`)**: Updated curated seed ladder (`sim/cmd/curate-chambers` → `sim/games/chambers/seeds.go`) so Tier 1 introduces space-reducing Blocked Pillars (`3–7+`) and tapering bolted Givens (`6 → 4 → 3 → 2 → 1`) solvable with pure Rules 1–3 (`Difficulty <= 1`, no lookahead), followed by Tier 2 (`8×8 → 9×9` load-bearing Pillars, 0 Givens).
- **1-Tap Placement + Hold/Drag `×` Markers Only**: Switched `TapNode` to 1-tap `Empty ↔ Star Prism` (and single tap clears `ManualCross -> Empty`), added `sim_hold_drag` (`260ms` long-press timer in `src/input.ts`) and drag painting exclusively for `×` marks (never placing or removing Star Prisms).
- **Distinct Room Colors & Piece Silhouettes**: Added zero-alloc 5-degenerate planar 6-coloring (`applyGenerated`) with theme-aware linear colors + dark obsidian-slate interior walls (`src/games/chambers/shader.wgsl`) and dark-slate `1`/`3` corner medallions; differentiated starting bolted 4-rivet bronze-steel Diamond Lock anchors (`CellGiven`) from player-placed 8-ray crystalline Star Prisms.
- **2nd-Prism Row/Column Sweep**: Packed `0.65s` `RowFlash`/`ColFlash` timers into fractional offsets of `SceneLinesOffset` (keeping `SceneFloats = 944` unchanged) to sweep-highlight rows and columns upon placing a 2nd Prism while leaving room highlights and permanent 2-pip border lights intact.

## 6. Chambers Room Highlights, Architectural Borders & Backdrop, First-Load Hub Onboarding (`2026-12-12`)
- **Chambers Completed-Room Highlight**: Added `RoomFlash [MaxRooms]float32` (`0.75s` celebratory flash packed into `SceneRoomsOffset + rm*4 + 1`, zero `SceneFloats` increase and zero heap allocations in `Step`) plus a refined satisfied-room inner-wall rim sheen (`flags & 2`), settling cleanly to 0-FPS idle.
- **Shared Architectural Frame & Studio Backdrop (`src/renderer/common.wgsl`)**: Introduced `evalOuterBorderShade` (mitered rails, inner brass fillet & recessed shadow channel, outer chamfered pinstripe, 45° corner clasps + domed brass rivets, plus recessed 2-pip sockets in Chambers) and `evalStudioBackdrop` (atelier drafting grid, concentric compass halo, grounded board drop shadow) shared across Bridges and Chambers.
- **First-Load Hub Onboarding & Deduction Guidelines (`src/ui/hub.ts`, `src/store.ts`, `src/ui/sheets.ts`)**: Added `AuthState.onboarded` (inferring `true` cleanly for migrating returning players); fresh loads spawn onto the interactive Hub with inline Solver Name + 6-color Avatar Swatch + Shuffle Name selector, promise pills, custom inline SVG mini-board previews, `Goal`/`Controls`/`Progression` specs, mechanic chips, progress meters, and per-game **Deduction Guidelines** in `#sheet-rules`.

## 7. Game #3 — Trails (`trails`) (`2026-12-12`)
- Added self-contained **Trails** WASM simulation (`sim/games/trails/` → `public/games/trails.wasm`, `SceneFloats = 1068`), WebGPU `O(1)` neighborhood raytracer (`src/games/trails/shader.wgsl`), and client plugin (`src/games/trails/index.ts`).
- Implemented *Wanderwege*/Slitherlink single-closed-loop rules with crisp `1–3` SDF numerals (zero `0` digits) plus 3 spatial mechanics: **Blocked Squares** (basalt `0`-edge monoliths), **Blocked Borders** (obsidian wall beams), and **Corner Beacons** (vertex lantern posts debuting at `4×4`).
- Curated 100 solver-verified unique-solution zero-guess seeds (`sim/cmd/curate-trails` → `sim/games/trails/seeds.go`) following a **4-tier sawtooth (zig-zag) difficulty curve** across `3×3 → 6×6`, where each size jump introduces space-reducing barriers first, then transitions to Borders + Corner Beacons, and culminates in Pure Classic deduction before stepping up in size.
- Added 1-tap `Empty ↔ Trail`, fluid border drag-tracing in 1 Undo step, `260ms` long-press/drag & desktop right-click `×` marking, zero-spoiler Auto-Crossout, live hard/soft guardrails, visual-only Hints, and isolated Worker leaderboards + PWA precaching + ABI contracts.

## 8. Trails Mobile Drag Precision, Sealed Blocked Tiles & Tactile Trail Visuals (`2026-12-13`)
- **Precision Mobile Line Dragging (`sim/games/trails/interactions.go`, `src/input.ts`)**: Added coalesced pointer sampling (`getCoalescedEvents`), tighter `7px` hold-cancel threshold, vertex-anchored directional edge snapping (preventing stray perpendicular misfires when starting from corners), segment interpolation across fast finger strokes, and direction/adjacency-weighted edge scoring.
- **Unmistakable Off-Limits Blocked Tiles (`src/games/trails/shader.wgsl`)**: Upgraded Blocked Squares into full-bleed stepped basalt monoliths (`cs * 0.492` plinth sealing all 4 border channels + forged-copper perimeter flanges & corner bolts + high-contrast carved `×` capstone), rendered explicit dark-copper sealed seams along `EdgeBlockedBySquare` and `EdgeBlockedBorder` edges, and strengthened Blocked Border wall beams.
- **Rewarding Luminous Trails & Clue Ripples (`sim/games/trails/engine.go`, `render_sync.go`, `shader.wgsl`)**: Sculpted rounded luminous trail rails with snap-in height pop & shimmer, soft floor bounce-underglow, distinct gold-ivory open endpoint caps (`vDeg == 1`), crisp vertex sockets, and a `0.55s` celebratory clue-satisfaction ripple (`CellFlagSatFlash`, zero ABI size change, settles cleanly to 0-FPS idle).

| Version | Summary | Verification |
| :--- | :--- | :--- |
| `0.1.0` | Initial standalone template release | `pnpm verify` |
| `0.1.0` | Logic Hub platform + Game #1 Bridges + 100 curated seeds + hint-free progress/daily leaderboards | `pnpm verify` |
| `0.2.0` | Bridges raytracer seam fix + shadows/props + audio/haptics UX polish + deploy readiness | `pnpm verify` |
| `0.3.0` | Game #2 Chambers (Pillars, Special 1/3 Rooms, Linked Pads), 100 curated seeds, Auto-Crossout & deductive hints | `pnpm verify` + `pnpm playtest:ai` |
| `0.4.0` | Chambers guided Pillars onboarding, 6-color obsidian rooms, bolted starters vs crystalline Prisms, 1-tap + hold/drag `×`, row/col sweeps & visual-only hints | `pnpm verify` + `pnpm playtest:ai` |
| `0.5.0` | Chambers room-completion highlight sweep, shared architectural mitered frame & studio backdrop, lively first-load Hub onboarding & Deduction Guidelines | `pnpm verify` + AI playtest (Bridges & Chambers) |
| `0.6.0` | Game #3 Trails (`3×3 → 6×6` sawtooth progression, Blocked Squares/Borders, Corner Beacons, fluid drag/hold controls, 100 zero-guess curated seeds) | `pnpm verify` |
| `main` | Trails mobile drag precision (coalesced events, vertex snapping, segment interpolation), full-bleed sealed Blocked Squares/Borders, luminous sculpted trails & clue-satisfaction ripples | `pnpm verify` |

## 9. Living Motion, Ambient Score, Spotify-Safe Audio & Swipe Hub (`2026-12-13`)
- **Spotify-safe Sound Off**: Muting now closes the `AudioContext`, pauses the silent routing element and sets the iOS `navigator.audioSession` to `'ambient'`; `unlock()` no longer grabs the `'playback'` session while muted, so other apps' audio keeps playing.
- **Ambient score** (`src/audio/ambientMusic.ts`): per-game pentatonic pad + drone + sparse chimes; filter brightness, chime density and register follow board progress, solar twilight and victory. New **Ambient Music** setting (`settings.musicEnabled`, default On).
- **Ambient motion** (`src/motion.ts`, `RenderUniforms.timeSec`/`motion`): shared `evalAmbientBackdrop` (motes/fireflies, ring glints, grid pulses, cloud light; theme-flavored), Bridges courier orbs + station plinks (`src/games/bridges/orbAudio.ts`), Chambers rotating/twinkling prisms with floor light fans, Trails flowing light pulses (`tracePathOrder` in `sim/games/trails/graph.go`). 30 FPS cap (15 under sheets), 4-min drowsy sleep; Battery Saver / reduced motion keep the 0-FPS idle contract (E2E idle checks now enable Battery Saver; new `setBatterySaver` / `getMotionDiagnostics` test-bridge hooks).
- **Hub**: single scrolling list replaced by a swipe carousel with a top-view tab strip, dots, desktop arrows/keys, animated SVG previews and collapsible *How it plays*.
- Fixed a game-switch race where a frame could write the new game's scene into the previous game's smaller GPU buffer.

## 10. Ambient Motion Fixes (`2026-12-13`)
- Bridges courier orbs now turn back at each station's rim (`STATION_RADIUS_CELLS = 0.415`, lane-offset aware) instead of travelling into the station centre; timing and plinks unchanged.
- Backdrop no longer jumps when the board changes: speeds were `time × f(progress)`, so every solved step teleported motes, ring glints and grid pulses. JS now integrates a tempo clock and eases board energy/celebration (`RenderUniforms.tempoSec/energy/celebrate`, uniform buffer 16 → 32 bytes); mote density fades instead of popping. Covered by `tests/unit/ambient-motion.test.mjs`.

## 11. Game #4 — Steps (`steps`) (`2026-12-15`)
- Added self-contained **Steps** WASM simulation (`sim/games/steps/` → `public/games/steps.wasm`, `SceneFloats = 1120`), WebGPU `O(1)` raytracer (`src/games/steps/shader.wgsl`), and client plugin (`src/games/steps/index.ts`).
- Implemented *Schritt für Schritt* Hamiltonian relay-path rules (`1–7` numbers, outer-rim Exit doorway on an empty cell, optional Start badge on guided levels) plus 3 spatial mechanics: **Cutout Rooms & Basalt Roadblocks** (real sculpted silhouettes & hollow courtyards with brass trim + raised interior monoliths), **Partition Walls** (obsidian barrier beams), and **One-Way Chevrons** (mandatory outgoing tile arrows).
- Curated 100 solver-verified unique-solution seeds (`sim/cmd/curate-steps` → `sim/games/steps/seeds.go`) following a **4-tier sawtooth difficulty curve** from narrow strips (`2×6 → 3×6`) up to `6×6` squares and sculpted `7×7` hollow courtyards, plus deterministic `101+` Endless and UTC Daily rotation.
- Added free bidirectional cell-to-cell drag + backtrack-erase + tap-link toggle + `260ms` hold / right-click `×` seam marking, zero-spoiler live step counting & golden leg satisfaction ripples, crimson soft warnings on wrong-length legs / reversed chevrons / closed loops, toggleable Auto-Crossout, visual-only Hints, travelling step-pulse ambient motion, custom Hub SVG preview, ambient music key, Worker allowlist, PWA precache, and contract/unit/E2E coverage.

## 12. Steps Feedback, Moves-Left Design & Sound Polish (`2026-12-15`)
- **Zero Stray Touch `×` Crosses (`src/input.ts`, `sim/games/steps/interactions.go`, `engine.go`, `shader.wgsl`)**: Disabled touch-hold `×` creation for Steps so thumb pauses while thinking never spawn white crosses; any optional desktop right-click seam note renders as a subtle recessed bronze tick and auto-clears as soon as an adjacent cell fills or a path crosses it.
- **Unmistakable Moves-Left Visuals (`sim/games/steps/graph.go`, `render_sync.go`, `shader.wgsl`)**: Added segmented step-progress arc rings (`1..7` segments) around every Number medallion plus always-visible open strand tip badges (`1..7` moves left in sky-cyan, pulsing emerald `0` when ready to land on an adjacent Number, vivid crimson `!` on dead ends/overshoots, and emerald step count when tracing backwards from Exit).
- **Rich Sound & Completion Juice (`src/audio/soundscape.ts`, `src/main.ts`, `sim/games/steps/engine.go`)**: Added ascending per-step marimba pitch (`Scene[31]` step cue) with an expectant upper-5th ping on the final empty step, phone-speaker-audible descending two-note woodblock knocks on every mistake/dead-end/overshoot/blocked action, forged molten-gold completed legs with cascading flash waves, and a 4-note kalimba chord bloom + haptic pulse on leg completion.
- **Live Origin-Node Countdown & Stale-WASM-Safe Diamond Tip Beacons (`sim/games/steps/interactions.go`, `render_sync.go`, `shader.wgsl`)**: While actively dragging out from a Number tile, that origin Number medallion counts down turns left in real time (`hdr4.y`/`hdr4.z`) and immediately resets to its clue on pointer release. Replaced circular tip badges with compact diamond turns-left beacons rendered strictly on unsatisfied open path tips (`deg == 1`, `!satisfied`, `!exit`) using safe `100+`/`200+` tagged codes so cached legacy `PathOrder` (`0..1`) floats can never spawn stray `"1"`s on completed legs.
- **Invariant Moves-Left Musical Pitch (`sim/games/steps/engine.go`, `interactions.go`, `render_sync.go`, `src/audio/soundscape.ts`)**: Replaced step-number pitch with a fixed remaining-tile scale (`rem = 6..0` → `D4, E4, G4, A4, B4, D5, G5 + D6 shimmer` via `Scene[31] = rem + 1`) so every `"N tiles left"` always produces the exact same recognizable pitch regardless of starting number or board progress (and plays the matching pitch in reverse when backtracking).
- **Anchored Trails From/To Nodes (`sim/games/steps/interactions.go`, `solver.go`, `types.go`)**: Trails can now only be created from or to a Number node, the Exit doorway, or an already-connected strand tip (`AlertNeedAnchor` blocks unanchored empty-to-empty stubs); removing an edge automatically prunes any detached empty-only fragment, and `ComputeNextHint` only recommends immediately playable anchored links — guaranteeing every path on the board always carries a live moves-left count, diamond beacon, and invariant pitch.






