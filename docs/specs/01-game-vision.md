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
- **Unified Tactile Visuals & Feel**: Every game shares 4 linear-space raytraced material palettes (`Jewel Atelier`, `Cyber Arcade`, `Sunlit Studio`, `Cathedral Glass`), 24-hour real-world solar lighting (with manual override), layered pentatonic Web Audio + haptics, and a true **0-FPS idle loop** when animations settle.
- **Direct Resume**: Booting Logic Hub resumes directly into the player's active board (or next unlocked level) with zero taps; the **Hub** button opens the game library, level picker, rules, leaderboards, settings, sync, and feedback.
- **Hint-Free Progress & Daily Leaderboards**: Cloudflare D1 tracks two separate leaderboards per game:
  1. **Levels Progress**: Ranks players by hint-free sequential levels completed (`noHints = true`), tie-broken by highest hint-free level reached and earliest achievement.
  2. **Daily Completed**: Ranks players by hint-free Daily puzzles completed (`noHints = true`).
  - Completions where the player used a hint still unlock the next level locally/synced across devices, but **do not count** toward either leaderboard until replayed and solved cleanly without hints.

## 2. Pluggable Multi-Game Architecture
- Shared simulation core in `sim/core/` (solar curve, theme palettes, deterministic RNG, shared `StateFloats = 32` ABI header).
- Shared WebGPU WGSL camera, lighting, SDF helpers, and tone-mapping prelude in `src/renderer/common.wgsl`.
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
- **Dual Mobile + PC Controls**: Station tap→tap, drag→neighbor, tap active bridge to cycle `1→2→0`, direct empty-corridor click, right-click decrement on desktop, hover highlights, and `Z`/`U` (Undo), `R` (Reset), `H` (Hint), `M` (Mute), `Esc` (Hub).

## 4. Game #2 — Chambers (`chambers`)
2-Star Battle puzzle with sculptural rooms, spatial obstacles, and zero-guess human-logic verification:
- **Core Rules**:
  1. Place **2 faceted 3D Star Prisms** in every row and every column (shown by **2 glowing rim pips** on the outer board frame).
  2. Each sculpted polygonal **Chamber** requires its target count (`2` by default, or `1` / `3` on Special Chambers; quotas always sum to `2N`).
  3. **Zero Touching**: No two Star Prisms may touch orthogonally or diagonally (all 8 neighbors stay empty).
- **3 Progressive Spatial Mechanics**:
  1. **Blocked Pillars**: Impassable dark basalt monoliths that sever rooms visually and cannot hold Star Prisms.
  2. **Special `1` & `3` Chambers**: Asymmetric rooms marked with carved floor badges (`1` or `3`) requiring exact non-standard Prism counts while keeping `sum(quotas) = 2N`.
  3. **Linked Pads**: Matched metallic rune pairs where either **both pads** hold a Star Prism simultaneously or **neither** does.
- **100-Level Difficulty Ramp (`8×8 → 10×10`) & 101+ Endless / Daily**:
  - **Tier 1 (Levels 1–25 · Classic)**: `8×8 → 9×9`, 2 per row/col/room (Lv 1–5 start with 2 locked Givens, Lv 6–10 with 1 Given, Lv 11–25 with 0 Givens).
  - **Tier 2 (Levels 26–50 · + Pillars)**: `9×9 → 10×10`, solver-verified load-bearing Blocked Pillars.
  - **Tier 3 (Levels 51–75 · + Special 1/3 Chambers)**: `9×9 → 10×10`, Pillars plus Special `1` & `3` Chambers.
  - **Tier 4 (Levels 76–100 · + Linked Pads)**: `10×10`, combining Pillars, Special Chambers, and solver-verified load-bearing Linked Pads.
  - **Levels 101+ & Daily**: Deterministic rotation across `8×8–10×10` and all 4 mechanic tiers.
- **Controls, Deductive Solver Hints & Auto-Crossout**:
  - Tap cycles `Empty -> Manual × -> Star Prism -> Empty` with live conflict guardrails; drag paints/erases `×` grouped as one Undo step; desktop hover + right-click `×` toggle + `Z`/`U`/`R`/`H`/`M`/`Esc`.
  - **Auto-Crossout** (default **On**, toggleable in Settings) subtly dots tiles ruled out by current Prisms/links without overwriting manual `×` marks.
  - Zero-guessing deductive solver (`DeduceSolve` + `CountSolutions == 1`) backs every curated board and explanatory **Hint** (forced move reason or highlighted conflicting Prism to remove).
