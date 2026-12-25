# Logic Hub

[![CI](https://github.com/patrickdomnick/logic-hub/actions/workflows/ci.yml/badge.svg)](https://github.com/patrickdomnick/logic-hub/actions/workflows/ci.yml)
[![Deploy to GitHub Pages](https://github.com/patrickdomnick/logic-hub/actions/workflows/deploy-pages.yml/badge.svg)](https://github.com/patrickdomnick/logic-hub/actions/workflows/deploy-pages.yml)
[![CodeQL](https://github.com/patrickdomnick/logic-hub/actions/workflows/codeql.yml/badge.svg)](https://github.com/patrickdomnick/logic-hub/actions/workflows/codeql.yml)
[![Release](https://img.shields.io/github/v/release/patrickdomnick/logic-hub?label=release)](https://github.com/patrickdomnick/logic-hub/releases)

**[Play Live on GitHub Pages](https://patrickdomnick.github.io/logic-hub/)**

A **100% chill, zero-pressure** collection of tactile **WebGPU raytraced** logic puzzles powered by **TinyGo WebAssembly**, built for iPhone/iPad/macOS Safari PWAs, Android, and Desktop browsers.

## Current Project State

- **Live Now — Logic Hub (`bridges` + `chambers` + `trails` + `steps`)**:
  - **Game #1 — Bridges (`bridges`)**: Distilled from `conveyer-sushi` into Classic Hashiwokakero (`0`/`1`/`2` orthogonal bridges, exact capacities `1..8`, single connected network, crossing guard) plus solver-verified **Roadblocks** (sever sightlines) and **Overpasses** (elevated orthogonal crossing arches).
  - **Game #2 — Chambers (`chambers`)**: Tactile 2-Star Battle logic puzzle (`8×8 → 10×10`) with 6-color rooms and obsidian walls, bolted Diamond Lock starter anchors vs luminous 8-ray crystalline **Star Prisms** (2 per row/column/chamber, zero touching corners, recessed 2-pip border lights, `0.65s` line sweeps, and `0.75s` completed-room highlight sweeps), guided Tier 1 **Blocked Pillars**, **Special `1`/`3` Chambers**, **Linked Pads**, 1-tap Prism placement, long-press/drag `×` marking, toggleable **Auto-Crossout**, and Rules **Deduction Guidelines**.
  - **Game #3 — Trails (`trails`)**: *Wanderwege*-inspired single-loop Slitherlink (`3×3 → 6×6`) on a **sawtooth (zig-zag) difficulty curve**, starting each grid size with space-reducing **Blocked Squares** & **Blocked Borders**, introducing vertex **Corner Beacons** (`4×4+`), and culminating in **Pure Classic** (`1–3` clues only) with 1-tap edges, fluid border drag-tracing, long-press/right-click `×`, and toggleable **Auto-Crossout**.
  - **Game #4 — Steps (`steps`)**: *Schritt für Schritt*-inspired Hamiltonian relay-path deduction (`2×6` narrow strips → `6×6` squares & sculpted `7×7` hollow courtyards) where every Number (`1–7`) must travel through exact empty tiles to the next Number or the glowing outer-rim **Exit doorway** — ramping on a sawtooth curve with guided **Start badges**, sculpted **Cutout Rooms & Basalt Roadblocks**, **Partition Walls**, **One-Way Chevrons**, free bidirectional dragging + live step counter, long-press/right-click `×`, toggleable **Auto-Crossout**, and visual-only solver Hints.
  - **Lively First-Load Hub & Clear Onboarding**: New visitors spawn in the interactive **Logic Hub** with inline Solver Name + 6-color Avatar Swatch selection, promise badges, inline SVG mini-board previews, `Goal`/`Controls`/`Progression` specs, mechanic chips, progress meters, and direct zero-tap resume on subsequent visits.
  - **100 Curated Seeds + 101+ Endless + Daily (Per Game)**: Levels **1–100** generate from handpicked, solver-verified unique-solution seeds ramping across 4 tiers per game, followed by deterministic endless generation (**101+**) and shared UTC **Daily Puzzles**.
  - **Zero-Spoiler Solver Hints**: Opt-in solver-backed hints (`SolveFromPartial` / `ComputeNextHint`) highlight forced moves or conflicting placements cleanly without leaking solution bits onto resting tiles (visual-only gold targets & crimson conflict highlights in Chambers, Trails, and Steps; deductive reasons in Bridges).
  - **Unified Tactile Craft**: Architectural mitered puzzle-box borders (brass inner fillet, pinstripe groove, 45° bronze corner clasps + rivets) resting on a calm studio drafting backdrop across 4 linear-space raytraced palettes (`Jewel Atelier`, `Cyber Arcade`, `Sunlit Studio`, `Cathedral Glass`), 24-hour real-world solar lighting drift, harmonic procedural Web Audio + a generative ambient score + iOS Taptic haptics, living ambient motion (bouncing Bridges couriers, spinning Chambers prisms, flowing Trails & Steps pulses, a backdrop that mirrors progress and time of day), and a true **0-FPS idle loop** in Battery Saver. Sound Off never interrupts Spotify or other apps.
  - **English & German Localization (`en` / `de`)**: Automatic browser language detection (`navigator.languages`) with a live in-app **Language** switcher in Settings covering all games, rules, deduction tips, and UI sheets.
- **Hint-Free Leaderboards & Backend**:
  - Two separate per-game leaderboards track **Levels Progress** and **Daily Completed**. Hint-assisted solves still unlock the next level cleanly, while only hint-free (`0 hints`) clears count toward leaderboard ranks.
  - Works out of the box in **local/offline mode** (`localStorage`); the Cloudflare Workers + D1 backend (`LH-XXXX-XX` cross-device sync, UTC clock, global ranks, feedback sync, error telemetry) is ready in [`workers/api/`](workers/api/) — see [`SETUP.md`](SETUP.md) to attach a Cloudflare D1 database.
- **Automation & CI/CD**:
  - **Release Please** maintains automated semantic release PRs & GitHub Releases from Conventional Commits on `main`.
  - **Dependabot** groups root, Worker, and GitHub Actions updates (plus automated security alerts) with CI-gated auto-merge for verified minor/patch/security PRs.
  - **CI & Deployments** run ABI/WGSL/spoiler contracts, Go + `govulncheck`, Node/SQLite Worker tests, `pnpm audit`, WASM/Vite builds, CodeQL, headless SwiftShader WebGPU E2E tests, and automated **GitHub Pages** deploys on push to `main`.

## Architecture & Adding Future Games

- `sim/core/` — Shared Go simulation core (solar lighting, 4 palettes, deterministic RNG, universal 32-float `State` ABI header).
- `sim/games/<id>/` — Self-contained game simulations compiled via TinyGo into isolated `public/games/<id>.wasm` modules (`<= 250 KB` budget each).
- `src/renderer/common.wgsl` + `src/games/<id>/shader.wgsl` — Shared WGSL camera/lighting prelude + self-contained per-game raytracers.
- `src/games/registry.ts` — Plugin registry wiring metadata, tiers, rules, shaders, and WASM loaders.
- `workers/api/` — Cloudflare Workers + D1 multi-game API (`LH-XXXX-XX` sync, hint-free leaderboards, UTC clock, telemetry).

See [`SETUP.md`](SETUP.md) for adding future games or provisioning Cloudflare D1, and [`docs/REPO_MAP.md`](docs/REPO_MAP.md) for module ownership.

## Quickstart

```bash
# 1. Install dependencies (and pinned Go/TinyGo via `bash scripts/setup-env.sh` if needed)
pnpm install
pnpm --dir workers/api install

# 2. Run full verification (contracts + Go + Worker SQLite + WASM + Vite + Playwright WebGPU E2E)
pnpm verify

# 3. Start hot-reloading dev server (auto-rebuilds Go WASM + Vite HMR on :5173)
pnpm dev
```
