# Spec 01 — Logic Hub (Current Truth)

- **Status**: `Active`
- **App Name**: **Logic Hub** (`logic-hub`)
- **Sync Prefix**: `LH-` (`LH-XXXX-XX`)

## 1. Collection Philosophy (All Games)
- **100% Chill & Zero-Pressure**: No points, countdown timers, move limits, or star ratings. Players focus purely on logical deduction with unlimited Undo and Reset.
- **Seeded Universal Progression**: Every game generates boards strictly from deterministic seeds so every player encounters the exact same levels:
  - **Levels 1–100**: Handpicked & solver-verified seeds sorted in ascending difficulty across progressive tiers.
  - **Levels 101+**: Deterministic endless seed sequence cycling varied sizes and mechanics.
  - **Daily Puzzle**: One UTC `YYYYMMDD`-seeded puzzle per game per day.
- **Strict Sequential Unlocking + Hint Safety Net**: Solve Level `N` (with or without hints) to unlock Level `N+1`. Any completed level can be replayed anytime. Every game exposes an opt-in solver-backed **Hint** so no player gets stuck.
- **Zero Spoilers**: Resting boards never leak solver or solution bits into GPU buffers or visuals; causal feedback occurs only on player interaction or explicit Hint request.
- **Unified Tactile Visuals & Feel**: Every game shares 4 linear-space raytraced material palettes (`Jewel Atelier`, `Cyber Arcade`, `Sunlit Studio`, `Cathedral Glass`), architectural mitered outer borders (inner brass fillet, outer pinstripe groove, 45° bronze corner clasps + rivets) over an atelier studio drafting backdrop, 24-hour real-world solar lighting (with manual override), layered pentatonic Web Audio + haptics, a generative **ambient score** (per-game pentatonic pad + chimes shaped by progress, solar twilight and victory; **Ambient Music** toggle), and **living ambient motion** (drifting light motes, orbiting compass glints, grid energy pulses and cloud light that mirror board progress, theme and time of day via an integrated **tempo clock** and eased board energy, so interacting never makes the backdrop jump — capped at 30 FPS, 15 FPS under sheets, eased out after 4 min without input). **Battery Saver** (or OS reduced-motion) pauses all ambient motion and keeps the true **0-FPS idle loop**. **Sound Off** fully releases audio (closed context + iOS `'ambient'` session) so Spotify, podcasts and other apps are never interrupted.
- **English & German Localization (`en` / `de`)**: Automatically selects English or German from `navigator.languages` in `auto` mode, with a live in-app **Language** selector in **Settings** that immediately rehydrates the DOM, HUD, Hub, sheets, and page `<title>`.
- **First-Load Hub Onboarding & Direct Resume**: Fresh visitors (`!store.auth.onboarded`) land in the interactive **Logic Hub** overlay with inline **Solver Name + 6-color Avatar Swatch + Shuffle Name** selection and collection promises. Games are browsed in a **swipeable carousel** (scroll-snap, arrows + `←`/`→` on desktop) under a **top-view tab strip** (`N Puzzles`, glyph, name, next level, clean-progress bar, now-playing dot) with animated SVG previews, progress meters, Play/Daily/Levels/Rules, and a collapsible *How it plays* (`Goal`/`Controls`/`Progression`, mechanic chips); returning players get a compact no-scroll phone layout; returning players resume directly into their active board with zero taps. **Rules** sheets include game-specific **Deduction Guidelines**.
- **Hint-Free Progress & Daily Leaderboards**: Cloudflare D1 tracks two separate leaderboards per game:
  1. **Levels Progress**: Ranks players by hint-free sequential levels completed (`noHints = true`), tie-broken by highest hint-free level reached and earliest achievement.
  2. **Daily Completed**: Ranks players by hint-free Daily puzzles completed (`noHints = true`).
  - Completions where the player used a hint still unlock the next level locally/synced across devices, but **do not count** toward either leaderboard until replayed and solved cleanly without hints.

## 2. Pluggable Multi-Game Architecture
- Shared simulation core in `sim/core/` (solar curve, theme palettes, deterministic RNG, shared `StateFloats = 32` ABI header).
- Shared WebGPU WGSL camera, lighting, SDF helpers, studio backdrop (`evalStudioBackdrop`), architectural frame (`evalOuterBorderShade`), and tone-mapping prelude in `src/renderer/common.wgsl`.
- Each game lives self-contained under `sim/games/<id>/` → `public/games/<id>.wasm` (`<= 250 KB` budget) and `src/games/<id>/shader.wgsl` + `index.ts`, registered in `src/games/registry.ts`.

## 3. Game #1 — Bridges (`bridges`)
Simplified Hashiwokakero (*Bridges*) distilled from `conveyer-sushi`:
- **Core Rules**:
  1. Connect island stations orthogonally (`0`, `1`, or `2` parallel bridges) with no intermediate station blocking line-of-sight.
  2. Each station must match its exact target bridge count (`1..8`).
  3. Bridges cannot cross each other — except across an **Overpass** cell.
  4. All stations must join into a **single connected network**.
- **2 Spatial Mechanics** (kept lightweight; `∞` Limitless, Directional Ports, 4 bespoke worlds, and animated travelers removed):
  1. **Roadblocks**: Impassable monoliths on empty grid cells that sever orthogonal sightlines.
  2. **Overpasses**: Elevated arch bridges on empty grid cells allowing one horizontal and one vertical bridge to cross over/under without merging components.
- **100-Level Difficulty Ramp & 101+ Endless**:
  - **Tier 1 (Levels 1–25)**: Classic Bridges (`4×4 → 6×6`), no special obstacles.
  - **Tier 2 (Levels 26–50)**: `+ Roadblocks` (`6×6 → 8×8`), every roadblock solver-verified load-bearing.
  - **Tier 3 (Levels 51–75)**: `+ Overpasses` (`7×7 → 9×9`), every overpass solver-verified load-bearing.
  - **Tier 4 (Levels 76–100)**: `Roadblocks + Overpasses` (`8×8 → 10×10`), all 100 curated seeds proven uniquely solvable.
  - **Levels 101+**: Deterministic varied `7×7–10×10` rotation across Classic, Roadblocks, Overpasses, and Both.
- **Courier Orbs (ambient motion)**: Every built bridge lane carries a glowing orb that hops along the deck and turns back at each station's rim (never crossing the station face) (`1.15` cells/s, phase per edge/lane); each arrival plays a soft pitched plink tuned to that station's number (rate-limited to 7/s), so denser networks feel busier.
- **Dual Mobile + PC Controls**: Station tap→tap, drag→neighbor, tap active bridge to cycle `1→2→0`, direct empty-corridor click, right-click decrement on desktop, hover highlights, and `Z`/`U` (Undo), `R` (Reset), `H` (Hint), `M` (Mute), `Esc` (Hub).

## 4. Game #2 — Chambers (`chambers`)
2-Star Battle puzzle with 6-color sculptural rooms, spatial obstacles, and zero-guess human-logic verification:
- **Core Rules & Visual Clarity**:
  1. Place **2 faceted 8-ray crystalline Star Prisms** in every row and every column. Dropping the 2nd Prism in any row or column triggers a short `0.65s` light sweep along that line, and completing any chamber's quota triggers a celebratory `0.75s` highlight sweep (`RoomFlash`) plus a refined resting inner-wall rim sheen on satisfied rooms (`flags & 2`), alongside recessed **2-pip frame rim sockets**.
  2. Each **Chamber** uses planar 6-coloring (`0` orthogonal adjacent color collisions) framed by dark obsidian-slate interior walls and requires its target count (`2` by default, or `1` / `3` on Special Chambers with dark slate corner medallions; quotas sum to `2N`).
  3. **Zero Touching**: No two Star Prisms may touch orthogonally or diagonally (all 8 neighbors stay empty).
  4. **Clear Piece Distinction**: Starting locked pieces render as bolted 4-rivet bronze-steel **Diamond Lock Anchors**, visibly distinct from player-placed 8-ray crystalline **Star Prisms** and dark inlaid `×` **Blocked Pillars**.
- **3 Progressive Spatial Mechanics**:
  1. **Blocked Pillars**: Impassable dark basalt monoliths that reduce search space in early guided levels and create load-bearing deductions later.
  2. **Special `1` & `3` Chambers**: Asymmetric rooms marked with dark-slate floor medallions (`1` or `3`) requiring exact non-standard Prism counts while keeping `sum(quotas) = 2N`.
  3. **Linked Pads**: Matched metallic rune pairs where either **both pads** hold a Star Prism simultaneously or **neither** does.
- **100-Level Difficulty Ramp (`8×8 → 10×10`) & 101+ Endless / Daily**:
  - **Tier 1 (Levels 1–25 · Guided)**: `8×8`, space-reducing **Blocked Pillars** (`3–7+`) and tapering bolted **Givens** (`6 → 4 → 3 → 2 → 1`), 100% solvable via Rules 1–3 (`Difficulty <= 1`, no lookahead).
  - **Tier 2 (Levels 26–50 · + Pillars)**: `8×8 → 9×9`, 0 Givens, pure deduction with solver-verified load-bearing Blocked Pillars (`minPillars >= 2`).
  - **Tier 3 (Levels 51–75 · + Special 1/3 Chambers)**: `9×9 → 10×10`, Pillars plus Special `1` & `3` Chambers.
  - **Tier 4 (Levels 76–100 · + Linked Pads)**: `10×10`, combining Pillars, Special Chambers, and solver-verified load-bearing Linked Pads.
  - **Levels 101+ & Daily**: Deterministic rotation across `8×8–10×10` and all 4 mechanic tiers.
- **Ambient Prism Light**: Placed Star Prisms slowly rotate (alternating direction), twinkle, and cast a turning 8-ray light fan on their floor tile (frozen at rest orientation under Battery Saver).
- **Controls, Visual-Only Solver Hints, Auto-Crossout & Deduction Guidelines**:
  - **1-Tap Placement**: Single tap toggles `Empty ↔ Star Prism` (or clears `Manual × -> Empty`) with live conflict guardrails.
  - **Hold / Drag Marking**: Holding (`260ms`) or dragging across tiles paints/erases `×` markers only (never placing or removing Star Prisms), grouped as 1 Undo step; desktop supports hover highlights, right-click `×` toggle, and `Z`/`U`/`R`/`H`/`M`/`Esc`.
  - **Auto-Crossout** (default **On**, toggleable in Settings) subtly dots tiles ruled out by current Prisms/links without overwriting manual `×` marks.
  - Zero-guessing deductive solver (`DeduceSolve` + `CountSolutions == 1`) backs every board, **visual-only Hints** (gold star targets / ruby conflict halos), and `#sheet-rules` **Deduction Guidelines** (Line Saturation, Strip-of-4 Squeeze, `1×2` Pair Shadow, and `2×2` Block Cap).

## 5. Game #3 — Trails (`trails`)
Inspired by *Wanderwege* (Slitherlink) with a **sawtooth (zig-zag) difficulty curve** across `3×3 → 6×6` boards:
- **Core Rules**:
  1. Draw a single closed loop along grid borders without crossings or 3-way branches.
  2. Every numbered cell (`1`, `2`, `3` — zero numeric `0` clues) must be touched by the loop on that exact number of sides.
  3. **3 Spatial Mechanics**:
     - **Blocked Squares**: Full-bleed stepped basalt monoliths with forged-copper perimeter flanges, corner bolts, high-contrast carved `×` capstones, and dark sealed border seams visually locking off all 4 surrounding edges (`0`-edge cutouts without `0` digits).
     - **Blocked Borders**: Raised dark obsidian wall beams with diagonal forged-copper barrier bands and end-caps sealing individual grid borders.
     - **Corner Beacons** (debuting at Tier 2 `4×4`): Faceted glowing vertex lantern posts that the loop must pass through.
- **Sawtooth 4-Tier Progression (`3×3 → 6×6`) & 101+ Endless / Daily**:
  - **Tier 1 (Levels 1–25 · `3×3`)**: Lv 1–9 Guided (`Blocked Squares + Blocked Borders`) → Lv 10–17 Light Barriers (`Blocked Borders`) → Lv 18–25 **Pure `3×3` Classic**.
  - **Tier 2 (Levels 26–50 · `4×4`)**: Lv 26–34 Guided (`Blocked Squares + Blocked Borders`) → Lv 35–42 `Blocked Borders + Corner Beacons` → Lv 43–50 **Pure `4×4` Classic**.
  - **Tier 3 (Levels 51–75 · `5×5`)**: Lv 51–59 Guided (`Blocked Squares + Blocked Borders`) → Lv 60–67 `Blocked Borders + Corner Beacons` → Lv 68–75 **Pure `5×5` Classic**.
  - **Tier 4 (Levels 76–100 · `6×6`)**: Lv 76–84 Guided (`Blocked Squares + Blocked Borders`) → Lv 85–92 `Blocked Borders + Corner Beacons` → Lv 93–100 **Pure `6×6` Classic**.
  - **Levels 101+ & Daily**: Deterministic rotation across `5×5–6×6` Pure Classic and Barriers/Beacons.
- **Controls, Tactile Feedback, Guardrails & Visual-Only Solver Hints**:
  - **1-Tap & Precision Mobile Drag**: Single tap toggles `Empty ↔ Trail` (or clears `Manual × → Empty`); dragging along borders uses coalesced pointer samples, vertex-anchored directional snapping, and segment interpolation to trace or erase continuous lines around corners accurately in 1 Undo step; `260ms` long-press/drag or right-click toggles manual `×` marks.
  - **Rewarding Visual Clarity**: Sculpted luminous trail rails with snap-in pop/shimmer, soft floor bounce-underglow, bright gold-ivory open endpoint caps, crisp vertex sockets, and celebratory clue-satisfaction ripples (`0.55s`) that settle cleanly to 0-FPS idle.
  - **Trail Light Pulse (ambient motion)**: Soft light pulses flow along every drawn trail (`1.6` edges/s, ~5-edge spacing, seamless on closed loops) using sim-packed per-edge path codes (`dir * ((len*2 + closed)*128 + step + 1)`, `tracePathOrder`).
  - **Auto-Crossout** (default **On**, toggleable in Settings) subtly dots unblocked edges ruled out by satisfied clues or degree-2 corners without overwriting manual `×`.
  - **Live Guardrails**: Hard-block physical barriers, 3-way vertex branches, and over-filled clues; soft-warn on split/premature closed loops or missed Corner Beacons.
  - Zero-guessing deductive solver (`DeduceSolve` + `CountSolutions == 1`) backs all 100 curated boards and **visual-only Hints** (`hintKeys: {}`): golden glowing edge rail for forced trail additions or crimson highlight on wrong trails to remove, decaying smoothly back to 0-FPS idle.

## 6. Game #4 — Steps (`steps`)
Inspired by *Schritt für Schritt* (Step by Step) with sculpted architectural rooms, sawtooth difficulty progression (`2×6 → 6×6` & sculpted `7×7` courtyards), and zero-spoiler live step counting:
- **Core Rules**:
  1. Draw **one continuous, non-overlapping orthogonal path** visiting **every walkable empty tile** and **every numbered tile**, ending out through the **Exit doorway**.
  2. Each **Number tile (`1–7`, no `0`s)** must travel through **exactly that many empty tiles** before landing on the next Number tile — or exiting through the **Exit doorway** (so the sum of all numbers always equals total walkable empty tiles).
  3. **Exit Doorway**: Sits on an outer perimeter wall of a walkable empty tile (facing outward); stepping onto that Exit tile completes the final number's step count and exits.
  4. **Guided Start Badge**: Early/intro levels mark the starting number directly with an inlaid Start emblem (degree capped at `1`); later levels remove the Start badge so the player deduces which number starts with zero rule changes.
- **3 Spatial Mechanics**:
  1. **Cutout Rooms & Basalt Roadblocks**: Outer notches (L/U/T floor plans) and hollow center courtyards (`CellVoid`) carve actual sculpted room silhouettes revealing the studio backdrop with mitered brass trim; isolated single-tile roadblocks (`CellBlock`) render as raised basalt monolith pillars inside the floor.
  2. **Partition Walls**: Raised dark obsidian barrier beams between two adjacent walkable cells that the path cannot cross, carving crisp hallways and forced turns without losing walkable cells.
  3. **One-Way Chevrons**: Mandatory outgoing directional brass arrows inlaid on empty tiles (pointing cleanly toward the outgoing rim); the path may enter from any other open side and must leave through the pointed edge.
- **Sawtooth 4-Tier Progression (`2×6 → 6×6` & sculpted `7×7` courtyards) & 101+ Endless / Daily**:
  - **Tier 1 (Levels 1–25 · Narrow Strips `2×6 → 3×6`, numbers `1–5`)**: Lv 1–9 Guided (`Start badge + guiding roadblocks`) → Lv 10–17 Start-free narrow + roadblocks → Lv 18–25 Pure `3×6` & first notched silhouettes.
  - **Tier 2 (Levels 26–50 · Rooms & Courtyards `4×5 → 5×5`, numbers `1–6`)**: Debuts **Cutout Rooms / Hollow Courtyards** & **Partition Walls**; Lv 26–33 Guided (`Start badge` ease-in) → Lv 34–42 Start-free Courtyards + Walls → Lv 43–50 Pure/sculpted `5×5`.
  - **Tier 3 (Levels 51–75 · Directed Halls `5×5 → 5×6`, numbers `1–7`)**: Debuts **One-Way Chevrons**; Lv 51–58 Guided (`Start badge + Chevrons`) → Lv 59–67 Start-free Chevrons + Walls + Courtyards → Lv 68–75 Pure/sculpted `5×6`.
  - **Tier 4 (Levels 76–100 · Master Blueprints `5×6 → 6×6` & sculpted `7×7` courtyards, numbers `1–7`)**: Lv 76–82 Guided size ease-in → Lv 83–92 Start-free full mechanic mix → Lv 93–100 Start-free Master `6×6` & sculpted `7×7` finales.
  - **Levels 101+ & Daily**: Deterministic Start-free rotation across `5×5–6×6` and sculpted `7×7` courtyards across all mechanic combinations.
- **Controls, Live Causal Feedback, Guardrails & Visual-Only Solver Hints**:
  - **Anchored Bidirectional Drag (Zero Stray Touch Crosses)**: Trails must grow **from or to a Number node, the Exit doorway, or an active path tip** (unanchored isolated empty-to-empty links are blocked, and breaking a strand automatically prunes any detached empty-only fragment so every drawn path always has a live moves-left count and invariant pitch). Backtrack-erase in 1 Undo step; tap a drawn link to remove; desktop right-click toggles subtle recessed seam notes that auto-clear when adjacent tiles fill; touch pauses never create stray `×` marks; `Z`/`U` Undo, `R` Reset, `H` Hint, `M` Mute, `Esc` Hub.
  - **Moves-Left Clarity, Mistake Audio & Completion Polish (Zero Spoilers)**: Hard-blocks walls, monoliths/voids, 3-way branches, and `>1` interior link on the Exit cell or marked Start tile. While actively dragging out from a Number, that **origin Number medallion counts down turns left in real time** (`k → … → 1 → 0`, or crimson `!` on dead end/overshoot) and **resets cleanly back to its clue once released**. At rest and during drags, every Number displays a **segmented remaining-moves progress ring** (`1..7` arcs) and every unsatisfied open path tip displays a **sleek diamond turns-left beacon** (`100+` safe tagged encoding, distinct from circular Number medallions, never shown on completed legs). Every remaining-tile count maps to a **fixed, invariant musical note** (`6→D4, 5→E4, 4→G4, 3→A4, 2→B4, 1→D5, 0→G5 + fifth shimmer` in `Scene[31]`), so `"N tiles left"` always plays the exact same note across every number and board (and reverses cleanly on backtrack); every mistake/dead-end/overshoot plays a phone-audible descending two-note woodblock knock; and every completed leg snaps into forged molten gold with a cascading flash wave and 4-note kalimba chord bloom. Toggleable **Auto-Crossout** dots unused seams on degree-2 cells (and degree-1 Exit / marked Start).
  - **Visuals & Travelling Step Pulse (Ambient Motion)**: Inlaid floor channels with luminous stepping pips on visited empty tiles, glowing Exit doorway spilling soft light onto its tile, calm travelling step-pulses gliding along drawn paths (paused under Battery Saver for true 0-FPS idle), rising pentatonic step chimes during drags, and a bespoke **Steps** ambient score profile.
  - Every curated, endless, and daily board is solver-verified uniquely solvable (`CountSolutions == 1`) with load-bearing mechanics and backed by **visual-only Hints** (`hintKeys: {}`): crimson pulse on wrong links to remove, or golden pulse on one forced connection to draw.


