import { isLanguagePref, type LanguagePref } from './i18n.ts';

export const STORE_VERSION = 1;
const STORAGE_KEY = 'logic-hub-store-v1';

export interface CompletionRecord {
  solvedAt: number;
  noHints: boolean;
}

export interface ActiveRunState {
  mode: 'sequence' | 'daily';
  levelIndex: number;
  dateKey: string;
  edgeCounts: number[];
  hintCount: number;
}

export interface GameProgress {
  highestUnlocked: number; // 0-based level index unlocked in sequence mode
  levels: Record<number, CompletionRecord>;
  dailies: Record<string, CompletionRecord>;
  activeRun: ActiveRunState | null;
}

export interface QueuedCompletion {
  gameId: string;
  boardKey: string;
  noHints: boolean;
  completedAt: number;
  queuedAt: number;
}

export interface AuthState {
  userId: string;
  token: string;
  displayName: string;
  avatarColor: string;
  onboarded: boolean;
}

export interface SettingsState {
  muted: boolean;
  /** Generative ambient score (only audible while sound is on). */
  musicEnabled: boolean;
  hapticsEnabled: boolean;
  batterySaver: boolean;
  solarAuto: boolean;
  solarHour: number;
  themeIdx: number;
  language: LanguagePref;
  autoCrossout: boolean;
}

export interface AppStore {
  version: number;
  activeGameId: string;
  games: Record<string, GameProgress>;
  settings: SettingsState;
  auth: AuthState;
  outbox: QueuedCompletion[];
}

export const AVATAR_COLORS = ['#38bdf8', '#f59e0b', '#ec4899', '#10b981', '#a855f7', '#fb7185'] as const;

export function createDefaultGameProgress(): GameProgress {
  return {
    highestUnlocked: 0,
    levels: {},
    dailies: {},
    activeRun: null,
  };
}

export function createDefaultStore(): AppStore {
  return {
    version: STORE_VERSION,
    activeGameId: 'bridges',
    games: {
      bridges: createDefaultGameProgress(),
      chambers: createDefaultGameProgress(),
      trails: createDefaultGameProgress(),
      steps: createDefaultGameProgress(),
    },
    settings: {
      muted: false,
      musicEnabled: true,
      hapticsEnabled: true,
      batterySaver: false,
      solarAuto: true,
      solarHour: 14.5,
      themeIdx: 0,
      language: 'auto',
      autoCrossout: true,
    },
    auth: {
      userId: '',
      token: '',
      displayName: 'Player',
      avatarColor: AVATAR_COLORS[0],
      onboarded: false,
    },
    outbox: [],
  };
}

function normalizeGameProgress(raw: unknown): GameProgress {
  const base = createDefaultGameProgress();
  if (!raw || typeof raw !== 'object') return base;
  const obj = raw as Partial<GameProgress>;
  if (typeof obj.highestUnlocked === 'number' && Number.isFinite(obj.highestUnlocked) && obj.highestUnlocked >= 0) {
    base.highestUnlocked = Math.floor(obj.highestUnlocked);
  }
  if (obj.levels && typeof obj.levels === 'object') {
    for (const [k, v] of Object.entries(obj.levels)) {
      const idx = Number.parseInt(k, 10);
      if (Number.isFinite(idx) && idx >= 0 && v && typeof v === 'object') {
        base.levels[idx] = {
          solvedAt: typeof v.solvedAt === 'number' ? v.solvedAt : Date.now(),
          noHints: Boolean(v.noHints),
        };
        if (idx + 1 > base.highestUnlocked) {
          base.highestUnlocked = idx + 1;
        }
      }
    }
  }
  if (obj.dailies && typeof obj.dailies === 'object') {
    for (const [k, v] of Object.entries(obj.dailies)) {
      if (k && v && typeof v === 'object') {
        base.dailies[k] = {
          solvedAt: typeof v.solvedAt === 'number' ? v.solvedAt : Date.now(),
          noHints: Boolean(v.noHints),
        };
      }
    }
  }
  if (obj.activeRun && typeof obj.activeRun === 'object') {
    const ar = obj.activeRun;
    base.activeRun = {
      mode: ar.mode === 'daily' ? 'daily' : 'sequence',
      levelIndex: typeof ar.levelIndex === 'number' && ar.levelIndex >= 0 ? Math.floor(ar.levelIndex) : 0,
      dateKey: typeof ar.dateKey === 'string' ? ar.dateKey : '',
      edgeCounts: Array.isArray(ar.edgeCounts) ? ar.edgeCounts.map((n) => Math.max(0, Math.min(2, Math.trunc(Number(n) || 0)))) : [],
      hintCount: typeof ar.hintCount === 'number' && ar.hintCount >= 0 ? Math.floor(ar.hintCount) : 0,
    };
  }
  return base;
}

export function migrateStore(raw: unknown): AppStore {
  const base = createDefaultStore();
  if (!raw || typeof raw !== 'object') return base;
  const obj = raw as Partial<AppStore>;

  if (typeof obj.activeGameId === 'string' && obj.activeGameId.trim()) {
    base.activeGameId = obj.activeGameId.trim();
  }
  if (obj.games && typeof obj.games === 'object') {
    for (const [gameId, prog] of Object.entries(obj.games)) {
      base.games[gameId] = normalizeGameProgress(prog);
    }
  }
  if (!base.games[base.activeGameId]) {
    base.games[base.activeGameId] = createDefaultGameProgress();
  }
  if (obj.settings && typeof obj.settings === 'object') {
    base.settings = {
      ...base.settings,
      ...obj.settings,
      language: isLanguagePref(obj.settings.language) ? obj.settings.language : 'auto',
      autoCrossout: typeof obj.settings.autoCrossout === 'boolean' ? obj.settings.autoCrossout : true,
      musicEnabled: typeof obj.settings.musicEnabled === 'boolean' ? obj.settings.musicEnabled : true,
    };
  }
  const rawAuth = obj.auth && typeof obj.auth === 'object' ? (obj.auth as Partial<AuthState>) : null;
  if (rawAuth) {
    base.auth = { ...base.auth, ...rawAuth };
  }
  if (!rawAuth || typeof rawAuth.onboarded !== 'boolean') {
    const hasIdentity = Boolean(base.auth.userId)
      || (base.auth.displayName.trim() !== '' && base.auth.displayName !== 'Player');
    const hasGameProgress = Object.values(base.games).some((g) => (
      g.highestUnlocked > 0
      || g.activeRun !== null
      || Object.keys(g.levels).length > 0
      || Object.keys(g.dailies).length > 0
    ));
    base.auth.onboarded = hasIdentity || hasGameProgress;
  }
  if (Array.isArray(obj.outbox)) {
    base.outbox = obj.outbox.slice(-64);
  }
  base.version = STORE_VERSION;
  return base;
}

export function loadStore(storage?: Pick<Storage, 'getItem'>): AppStore {
  try {
    const s = storage ?? (typeof localStorage !== 'undefined' ? localStorage : undefined);
    if (!s) return createDefaultStore();
    const raw = s.getItem(STORAGE_KEY);
    if (!raw) return createDefaultStore();
    return migrateStore(JSON.parse(raw));
  } catch {
    return createDefaultStore();
  }
}

export function saveStore(store: AppStore, storage?: Pick<Storage, 'setItem'>): void {
  try {
    const s = storage ?? (typeof localStorage !== 'undefined' ? localStorage : undefined);
    if (!s) return;
    s.setItem(STORAGE_KEY, JSON.stringify(store));
  } catch {
    // Ignore storage quota errors in restricted browsing modes
  }
}

export function getGameProgress(store: AppStore, gameId: string): GameProgress {
  if (!store.games[gameId]) {
    store.games[gameId] = createDefaultGameProgress();
  }
  return store.games[gameId];
}

export function recordLevelCompletion(
  store: AppStore,
  gameId: string,
  levelIdx: number,
  noHints: boolean,
  solvedAt = Date.now(),
): void {
  if (levelIdx < 0) return;
  const prog = getGameProgress(store, gameId);
  const prev = prog.levels[levelIdx];
  prog.levels[levelIdx] = {
    solvedAt: prev ? Math.min(prev.solvedAt, solvedAt) : solvedAt,
    noHints: Boolean(prev?.noHints || noHints),
  };
  if (levelIdx + 1 > prog.highestUnlocked) {
    prog.highestUnlocked = levelIdx + 1;
  }
}

export function recordDailyCompletion(
  store: AppStore,
  gameId: string,
  dateKey: string,
  noHints: boolean,
  solvedAt = Date.now(),
): void {
  if (!dateKey) return;
  const prog = getGameProgress(store, gameId);
  const prev = prog.dailies[dateKey];
  prog.dailies[dateKey] = {
    solvedAt: prev ? Math.min(prev.solvedAt, solvedAt) : solvedAt,
    noHints: Boolean(prev?.noHints || noHints),
  };
}

export function setActiveRun(store: AppStore, gameId: string, run: ActiveRunState | null): void {
  const prog = getGameProgress(store, gameId);
  prog.activeRun = run;
}

export function enqueueOutboxCompletion(store: AppStore, item: QueuedCompletion): void {
  const idx = store.outbox.findIndex((q) => q.gameId === item.gameId && q.boardKey === item.boardKey);
  if (idx >= 0) {
    const prev = store.outbox[idx];
    store.outbox[idx] = {
      ...prev,
      noHints: Boolean(prev.noHints || item.noHints),
      completedAt: Math.min(prev.completedAt, item.completedAt),
      queuedAt: item.queuedAt,
    };
    return;
  }
  store.outbox.push(item);
  if (store.outbox.length > 64) {
    store.outbox = store.outbox.slice(-64);
  }
}

export function countCleanLevels(prog: GameProgress): number {
  let cnt = 0;
  for (const rec of Object.values(prog.levels)) {
    if (rec.noHints) cnt++;
  }
  return cnt;
}

export function highestCleanLevel(prog: GameProgress): number {
  let maxLv = 0;
  for (const [k, rec] of Object.entries(prog.levels)) {
    if (!rec.noHints) continue;
    const lv = Number.parseInt(k, 10) + 1;
    if (lv > maxLv) maxLv = lv;
  }
  return maxLv;
}

export function countCleanDailies(prog: GameProgress): number {
  let cnt = 0;
  for (const rec of Object.values(prog.dailies)) {
    if (rec.noHints) cnt++;
  }
  return cnt;
}
