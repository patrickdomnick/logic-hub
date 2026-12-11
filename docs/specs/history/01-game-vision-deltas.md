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

| Version | Summary | Verification |
| :--- | :--- | :--- |
| `0.1.0` | Initial standalone template release | `pnpm verify` |
| `0.1.0` | Logic Hub platform + Game #1 Bridges + 100 curated seeds + hint-free progress/daily leaderboards | `pnpm verify` |
| `0.1.0` | Bridges raytracer seam fix + shadows/props + audio/haptics UX polish + deploy readiness | `pnpm verify` |
