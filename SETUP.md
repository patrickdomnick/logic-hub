# Logic Hub Setup & Extending With New Games

## 1. Current Project Identifiers

| What | Value | Where |
| :--- | :--- | :--- |
| App Name | `Logic Hub` | `index.html`, `public/manifest.webmanifest`, `src/i18n.ts`, `README.md` |
| Package / Repo Slug | `logic-hub` | `package.json`, `public/sw.js` (`logic-hub-v0.1.0`), `src/store.ts` (`logic-hub-store-v1`) |
| Go Module Path | `logic-hub/sim` | `sim/go.mod`, `sim/games/*/cmd/wasm/main.go`, `sim/cmd/curate-seeds/main.go` |
| Sync Code Prefix | `LH-` (`LH-XXXX-XX`) | `workers/api/src/index.ts`, `src/i18n.ts`, `index.html`, `tests/unit/worker-api.test.mjs` |
| Worker & D1 Names | `logic-hub-api`, `logic-hub-db` | `workers/api/wrangler.toml`, `workers/api/package.json`, `.env.example` |

---

## 2. Adding a New Game Plugin

Every game in Logic Hub is self-contained while sharing `sim/core/`, `src/renderer/common.wgsl`, palettes, solar lighting, audio, haptics, sequential `1–100` + `101+` + Daily seeding, and hint-free leaderboards:

1. Add `sim/games/<id>/` importing `logic-hub/sim/core`, exporting the universal `StateFloats = 32` header + `//go:wasmexport` entrypoints in `sim/games/<id>/cmd/wasm/main.go`.
2. Add `<id>` to `GAMES` in `scripts/build-wasm.sh` so `pnpm build:wasm` outputs `public/games/<id>.wasm` (`<= 250 KB`), and add `./games/<id>.wasm` to `CORE_PRECACHE_URLS` in `public/sw.js`.
3. Create `src/games/<id>/shader.wgsl` (appended to `src/renderer/common.wgsl`) and `src/games/<id>/index.ts`, then register the plugin in `src/games/registry.ts`.
4. Add `<id>` to `KNOWN_GAMES` in `workers/api/src/index.ts` and add i18n keys in `src/i18n.ts`.
5. Run `pnpm verify` to confirm all contracts, tests, WASM budgets, and WebGPU E2E checks pass.

---

## 3. Provision Cloudflare Workers + D1 Backend

Until configured, the app runs seamlessly in **offline/mock mode** using `localStorage`.

1. Create your D1 database:
   ```bash
   cd workers/api
   npx wrangler login
   npx wrangler d1 create logic-hub-db
   ```
2. Copy the returned `database_id` into `workers/api/wrangler.toml`.
3. Add GitHub Actions **Repository Secrets**: `CLOUDFLARE_API_TOKEN` (`Account → D1: Edit` + `Account → Workers Scripts: Edit`) and `CLOUDFLARE_ACCOUNT_ID`.
4. Deploy: `pnpm api:deploy`.
5. Set the Worker URL in `public/config.json` (`"mode": "cloudflare"`, `"apiBaseUrl": "https://logic-hub-api.<your-subdomain>.workers.dev"`) and set GitHub Actions variable `API_BASE_URL`.

---

## 4. Live Deployment Checklist

1. **GitHub Pages** (`https://patrickdomnick.github.io/logic-hub/`):
   - Open **Settings → Pages → Build and deployment** and set **Source** to **GitHub Actions**.
   - Re-run `Deploy to GitHub Pages` (or push to `main`).
2. **Release Please Automated Version PRs**:
   - Open **Settings → Actions → General → Workflow permissions** and enable **Allow GitHub Actions to create and approve pull requests**.
3. **Cloudflare Worker & D1 Backend**:
   - Provision D1 (`logic-hub-db`), set `database_id` in `workers/api/wrangler.toml`, add `CLOUDFLARE_API_TOKEN` & `CLOUDFLARE_ACCOUNT_ID` secrets, set `API_BASE_URL`, and update `public/config.json` to `"mode": "cloudflare"`.
   - `workers/api/wrangler.toml` already allows `https://patrickdomnick.github.io` in `ALLOWED_ORIGINS`.
