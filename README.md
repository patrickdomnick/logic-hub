# Logic Hub

A **100% chill, zero-pressure** collection of tactile **WebGPU raytraced** logic puzzles powered by **TinyGo WebAssembly**, shared across iPhone/iPad/macOS Safari PWAs, Android, and Desktop browsers.

## Design Principles

- **Zero Pressure**: No countdown timers, move limits, or star ratings — just pure logical deduction with unlimited Undo, Reset, and an opt-in solver-backed **Hint** so you never get stuck.
- **Same Seeds for Everyone**: Every game generates boards from a shared deterministic seed stream. Levels **1–100** use handpicked, solver-verified seeds sorted in ascending difficulty, followed by an endless deterministic sequence (**101+**) and a shared UTC **Daily Puzzle**.
- **Hint-Free Leaderboards**: Two separate per-game leaderboards track **Levels Progress** and **Daily Completed**. Completions assisted by Hints still unlock the next level cleanly, while clean (zero-hint) clears count toward leaderboard rankings.
- **Unified Tactile Feel**: Shared 4 raytraced material palettes, 24-hour real-world solar lighting drift, procedural Web Audio + haptics, direct zero-tap resume, and a true **0-FPS idle loop** when animations settle.

## Included Games

1. **Bridges (`bridges`)**: Connect island stations (`1..8`) with single or twin orthogonal bridges into one connected network, spiced with **Roadblocks** (severing sightlines) and **Overpasses** (elevated crossing arches).

## Architecture

- `sim/core/` — Shared Go simulation core (solar lighting, 4 palettes, deterministic RNG, shared `State` ABI).
- `sim/games/<id>/` — Self-contained game simulations compiled via TinyGo into isolated `public/games/<id>.wasm` modules (`<= 250 KB` budget each).
- `src/renderer/common.wgsl` + `src/games/<id>/shader.wgsl` — Shared WGSL camera/lighting prelude + self-contained per-game raytracers.
- `workers/api/` — Cloudflare Workers + D1 backend for cross-device progress sync (`LH-XXXX-XX`), hint-free leaderboards, UTC daily clock, feedback, and error telemetry.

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

See [`SETUP.md`](SETUP.md) for configuring Cloudflare Workers + D1 and adding future games.
