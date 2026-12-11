# Logic Hub

[![CI](https://github.com/patrickdomnick/logic-hub/actions/workflows/ci.yml/badge.svg)](https://github.com/patrickdomnick/logic-hub/actions/workflows/ci.yml)
[![Deploy to GitHub Pages](https://github.com/patrickdomnick/logic-hub/actions/workflows/deploy-pages.yml/badge.svg)](https://github.com/patrickdomnick/logic-hub/actions/workflows/deploy-pages.yml)
[![CodeQL](https://github.com/patrickdomnick/logic-hub/actions/workflows/codeql.yml/badge.svg)](https://github.com/patrickdomnick/logic-hub/actions/workflows/codeql.yml)
[![Release](https://img.shields.io/github/v/release/patrickdomnick/logic-hub?label=release)](https://github.com/patrickdomnick/logic-hub/releases)

**[Play Live on GitHub Pages](https://patrickdomnick.github.io/logic-hub/)**

A **100% chill, zero-pressure** collection of tactile **WebGPU raytraced** logic puzzles powered by **TinyGo WebAssembly**, built for iPhone/iPad/macOS Safari PWAs, Android, and Desktop browsers.

## Current Project State

- **Live Now — Logic Hub (`bridges` + `chambers`)**:
  - **Game #1 — Bridges (`bridges`)**: Distilled from `conveyer-sushi` into Classic Hashiwokakero (`0`/`1`/`2` orthogonal bridges, exact capacities `1..8`, single connected network, crossing guard) plus solver-verified **Roadblocks** (sever sightlines) and **Overpasses** (elevated orthogonal crossing arches).
  - **Game #2 — Chambers (`chambers`)**: Tactile 2-Star Battle logic puzzle (`8×8 → 10×10`) with 2 faceted 3D **Star Prisms** per row/column/chamber (zero diagonal or orthogonal touching, live 2-pip frame rim indicators), escalating through solver-verified **Blocked Pillars**, **Special `1`/`3` Chambers**, and **Linked Pads**, plus toggleable **Auto-Crossout** and drag-painted `×` marks.
  - **100 Curated Seeds + 101+ Endless + Daily (Per Game)**: Levels **1–100** generate from handpicked, solver-verified unique-solution seeds ramping across 4 tiers per game, followed by deterministic endless generation (**101+**) and shared UTC **Daily Puzzles**.
  - **Zero-Spoiler Explanatory Hints**: Opt-in solver-backed hints (`SolveFromPartial` / `ComputeNextHint`) highlight forced moves or conflicting placements with deductive reasoning — never leaking solution bits onto resting tiles.
  - **Unified Tactile Feel**: 4 linear-space raytraced palettes (`Jewel Atelier`, `Cyber Arcade`, `Sunlit Studio`, `Cathedral Glass`), 24-hour real-world solar lighting drift, harmonic procedural Web Audio + iOS Taptic haptics, direct zero-tap resume, and a true **0-FPS idle loop** when animations settle.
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
