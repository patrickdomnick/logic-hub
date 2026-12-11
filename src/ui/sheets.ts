import type { Soundscape } from '../audio/soundscape';
import type { BackendClient, LeaderboardEntry, LeaderboardKind } from '../backend';
import { GAME_REGISTRY, getGamePlugin } from '../games/registry';
import { getLocale, hydrateI18n, setLanguagePref, t } from '../i18n';
import { isIosDevice, isMacSafari, isStandalonePwa, type InstallPromptController } from '../pwa';
import type { WebGPURaytracer } from '../renderer/webgpu';
import {
  AVATAR_COLORS,
  countCleanLevels,
  getGameProgress,
  saveStore,
  type AppStore,
} from '../store';
import type { SheetName } from '../testBridge';
import type { SimSnapshot } from '../wasmBridge';

export type ActiveSheet = SheetName;

export function byId<T extends HTMLElement>(id: string): T {
  const node = document.getElementById(id);
  if (!node) throw new Error(`Missing DOM element #${id}`);
  return node as T;
}

export function renderLeaderboardRows(
  container: HTMLElement,
  entries: LeaderboardEntry[],
  outboxCount: number,
  isCloud: boolean,
  kind: LeaderboardKind,
): void {
  container.innerHTML = '';

  if (!isCloud) {
    const note = document.createElement('p');
    note.className = 'sheet-muted';
    note.textContent = t('leaderboard.mockNote');
    container.appendChild(note);
  }

  if (outboxCount > 0) {
    const ob = document.createElement('p');
    ob.className = 'sheet-pill-note';
    ob.textContent = t('leaderboard.outbox', { count: outboxCount });
    container.appendChild(ob);
  }

  if (entries.length === 0) {
    const empty = document.createElement('p');
    empty.className = 'sheet-muted';
    empty.textContent = t('leaderboard.empty');
    container.appendChild(empty);
    return;
  }

  for (const row of entries) {
    const item = document.createElement('div');
    item.className = `lb-row${row.isYou ? ' lb-you' : ''}`;

    const rank = document.createElement('span');
    rank.className = 'lb-rank';
    rank.textContent = `#${row.rank}`;

    const dot = document.createElement('span');
    dot.className = 'lb-dot';
    dot.style.background = row.avatarColor;

    const name = document.createElement('span');
    name.className = 'lb-name';
    name.textContent = row.isYou ? `${row.displayName} (${t('common.you')})` : row.displayName;

    const stat = document.createElement('span');
    stat.className = 'lb-score';
    stat.textContent =
      kind === 'progress'
        ? t('leaderboard.statProgress', { count: row.count, max: row.maxLevel })
        : t('leaderboard.statDaily', { count: row.count });

    item.append(rank, dot, name, stat);
    container.appendChild(item);
  }
}

export function renderAvatarSwatches(container: HTMLElement, store: AppStore, onPick: (color: string) => void): void {
  container.innerHTML = '';
  for (const color of AVATAR_COLORS) {
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.className = `swatch-btn${store.auth.avatarColor === color ? ' is-active' : ''}`;
    btn.style.background = color;
    btn.setAttribute('aria-label', color);
    btn.addEventListener('click', () => onPick(color));
    container.appendChild(btn);
  }
}

export interface SheetsDeps {
  appVersion: string;
  store: AppStore;
  appShell: HTMLElement;
  sound: Soundscape;
  backend: BackendClient;
  gpu: WebGPURaytracer;
  installCtrl: InstallPromptController;
  getActiveGameId: () => string;
  getDateKey: () => string;
  getSnapshot: () => SimSnapshot;
  getLocalSolarHours: () => number;
  applySolarAndTheme: () => void;
  startGameLevel: (gameId: string, idx?: number) => Promise<void>;
  startGameDaily: (gameId: string, dateKeyNum?: number) => Promise<void>;
  restartCurrent: () => void;
}

export function createSheetsController(deps: SheetsDeps) {
  let activeSheet: ActiveSheet = 'none';
  let returnSheet: 'menu' | 'none' = 'none';
  let activeLbKind: LeaderboardKind = 'progress';
  let levelsGameId = deps.getActiveGameId();
  let completeGuardUntil = 0;

  const setSheet = (next: ActiveSheet): void => {
    activeSheet = next;
    const sheets: Record<Exclude<ActiveSheet, 'none'>, HTMLElement> = {
      menu: byId('sheet-menu'),
      levels: byId('sheet-levels'),
      rules: byId('sheet-rules'),
      settings: byId('sheet-settings'),
      profile: byId('sheet-profile'),
      leaderboard: byId('sheet-leaderboard'),
      feedback: byId('sheet-feedback'),
      complete: byId('sheet-complete'),
    };
    for (const [key, node] of Object.entries(sheets)) {
      node.hidden = key !== next;
    }
    byId('hud-bar').hidden = next !== 'none';
    byId('hud-actions').hidden = next !== 'none';
    if (next === 'menu') renderMenuSheet();
  };

  const renderMenuSheet = (): void => {
    const list = byId('hub-games-list');
    list.innerHTML = '';
    const dateKey = deps.getDateKey();
    const activeGameId = deps.getActiveGameId();

    for (const plugin of GAME_REGISTRY) {
      const prog = getGameProgress(deps.store, plugin.id);
      const cleanCount = countCleanLevels(prog);
      const nextIdx = prog.activeRun?.mode === 'sequence' ? prog.activeRun.levelIndex : prog.highestUnlocked;
      const dailyRec = prog.dailies[dateKey];

      const card = document.createElement('div');
      card.className = `hub-game-card${plugin.id === activeGameId ? ' is-active' : ''}`;
      card.dataset.gameId = plugin.id;

      const head = document.createElement('div');
      head.className = 'hub-game-head';
      const title = document.createElement('h3');
      title.textContent = t(plugin.nameKey);
      const stat = document.createElement('span');
      stat.className = 'hub-game-stat';
      stat.textContent = `${cleanCount}/${plugin.curatedCount} ✓`;
      head.append(title, stat);

      const desc = document.createElement('p');
      desc.className = 'sheet-muted';
      desc.textContent = t(plugin.taglineKey);

      const actions = document.createElement('div');
      actions.className = 'hub-game-actions';

      const contBtn = document.createElement('button');
      contBtn.type = 'button';
      contBtn.className = 'btn-accent';
      contBtn.id = `btn-hub-continue-${plugin.id}`;
      contBtn.textContent = `${t('common.continue')} · ${t('hud.level', { n: nextIdx + 1 })}`;
      contBtn.addEventListener('click', () => {
        deps.sound.unlock();
        void deps.startGameLevel(plugin.id, nextIdx);
      });

      const dailyBtn = document.createElement('button');
      dailyBtn.type = 'button';
      dailyBtn.className = 'pill-btn';
      dailyBtn.id = `btn-hub-daily-${plugin.id}`;
      dailyBtn.textContent = dailyRec
        ? dailyRec.noHints
          ? t('menu.dailyDoneClean')
          : t('menu.dailyDoneHinted')
        : t('menu.dailyOpen', { date: dateKey });
      dailyBtn.addEventListener('click', () => {
        deps.sound.unlock();
        void deps.startGameDaily(plugin.id);
      });

      const levelsBtn = document.createElement('button');
      levelsBtn.type = 'button';
      levelsBtn.className = 'pill-btn';
      levelsBtn.id = `btn-hub-levels-${plugin.id}`;
      levelsBtn.textContent = t('common.levels');
      levelsBtn.addEventListener('click', () => {
        returnSheet = 'menu';
        openLevelsSheet(plugin.id);
      });

      const rulesBtn = document.createElement('button');
      rulesBtn.type = 'button';
      rulesBtn.className = 'pill-btn';
      rulesBtn.id = `btn-hub-rules-${plugin.id}`;
      rulesBtn.textContent = t('common.rules');
      rulesBtn.addEventListener('click', () => {
        returnSheet = 'menu';
        openRulesSheet(plugin.id);
      });

      const subRow = document.createElement('div');
      subRow.className = 'hub-game-sub-actions';
      subRow.append(levelsBtn, rulesBtn);

      actions.append(contBtn, dailyBtn, subRow);
      card.append(head, desc, actions);
      list.appendChild(card);
    }

    const installCard = byId('menu-install-card');
    const installHint = byId('menu-install-hint');
    const installBtn = byId<HTMLButtonElement>('btn-install-pwa');
    if (isStandalonePwa()) {
      installCard.hidden = true;
    } else if (deps.installCtrl.canTriggerNativeInstall()) {
      installCard.hidden = false;
      installHint.textContent = '';
      installBtn.hidden = false;
    } else if (isIosDevice()) {
      installCard.hidden = false;
      installHint.textContent = t('menu.installIos');
      installBtn.hidden = true;
    } else if (isMacSafari()) {
      installCard.hidden = false;
      installHint.textContent = t('menu.installMac');
      installBtn.hidden = true;
    } else {
      installCard.hidden = true;
    }
  };

  const openLevelsSheet = (gameId = deps.getActiveGameId()): void => {
    levelsGameId = gameId;
    const plugin = getGamePlugin(gameId);
    const prog = getGameProgress(deps.store, gameId);
    const snap = deps.getSnapshot();
    byId('levels-sheet-title').textContent = `${t(plugin.nameKey)} · ${t('levels.title')}`;

    const container = byId('levels-grid-container');
    container.innerHTML = '';

    const addTierBlock = (label: string, range: string, start: number, end: number) => {
      const block = document.createElement('div');
      block.className = 'tier-block';
      const head = document.createElement('div');
      head.className = 'tier-head';
      const lEl = document.createElement('span');
      lEl.textContent = label;
      const rEl = document.createElement('span');
      rEl.textContent = range;
      head.append(lEl, rEl);

      const grid = document.createElement('div');
      grid.className = 'levels-grid';
      for (let i = start; i <= end; i++) {
        const rec = prog.levels[i];
        const unlocked = i <= prog.highestUnlocked;
        const btn = document.createElement('button');
        btn.type = 'button';
        btn.className = 'lvl-btn';
        if (rec) btn.classList.add(rec.noHints ? 'is-clean' : 'is-hinted');
        if (snap.mode === 'sequence' && snap.levelIndex === i && gameId === deps.getActiveGameId()) {
          btn.classList.add('is-current');
        }
        btn.disabled = !unlocked;
        btn.dataset.levelIdx = String(i);

        const num = document.createElement('span');
        num.textContent = String(i + 1);
        const mark = document.createElement('span');
        mark.className = 'lvl-mark';
        mark.textContent = rec ? (rec.noHints ? '✓' : '•') : unlocked ? '›' : '·';

        btn.append(num, mark);
        btn.addEventListener('click', () => {
          deps.sound.unlock();
          void deps.startGameLevel(levelsGameId, i);
        });
        grid.appendChild(btn);
      }
      block.append(head, grid);
      container.appendChild(block);
    };

    for (const tier of plugin.tiers) {
      addTierBlock(t(tier.labelKey), tier.rangeLabel, tier.startIndex, tier.endIndex);
    }

    if (prog.highestUnlocked >= plugin.curatedCount) {
      addTierBlock(
        t('levels.endlessTitle'),
        `101–${prog.highestUnlocked + 1}`,
        plugin.curatedCount,
        prog.highestUnlocked,
      );
    }

    setSheet('levels');
    requestAnimationFrame(() => {
      const target =
        container.querySelector<HTMLElement>('.lvl-btn.is-current') ??
        Array.from(container.querySelectorAll<HTMLElement>('.lvl-btn:not(:disabled)')).at(-1);
      target?.scrollIntoView({ block: 'center', behavior: 'instant' });
    });
  };

  const openRulesSheet = (gameId = deps.getActiveGameId()): void => {
    const plugin = getGamePlugin(gameId);
    byId('rules-sheet-title').textContent = `${t(plugin.nameKey)} · ${t('rules.title')}`;
    const list = byId('rules-list');
    list.innerHTML = '';
    for (const key of plugin.rulesKeys) {
      const li = document.createElement('li');
      li.textContent = t(key);
      list.appendChild(li);
    }
    setSheet('rules');
  };

  const renderSettingsSheet = (): void => {
    byId('val-theme').textContent = t(`theme.${deps.store.settings.themeIdx}` as 'theme.0');
    byId('val-audio').textContent = deps.store.settings.muted ? t('common.off') : t('common.on');
    byId('val-haptics').textContent = deps.store.settings.hapticsEnabled ? t('common.on') : t('common.off');
    byId('val-battery').textContent = deps.store.settings.batterySaver ? t('common.on') : t('common.off');
    byId('val-auto-crossout').textContent = deps.store.settings.autoCrossout ? t('common.on') : t('common.off');
    byId('val-solar-auto').textContent = deps.store.settings.solarAuto ? t('common.on') : t('common.off');
    const slider = byId<HTMLInputElement>('input-solar-hour');
    const hour = deps.store.settings.solarAuto ? deps.getLocalSolarHours() : deps.store.settings.solarHour;
    slider.value = String(Math.round(deps.store.settings.solarHour));
    slider.disabled = deps.store.settings.solarAuto;
    byId('label-solar-hour').textContent = t('settings.solarHour', { hour: Math.round(hour) });
    byId<HTMLSelectElement>('select-language').value = deps.store.settings.language;
  };

  const openProfileSheet = (): void => {
    byId<HTMLInputElement>('input-display-name').value = deps.store.auth.displayName;
    byId('sync-code-display').textContent = '';
    renderAvatarSwatches(byId('avatar-swatches'), deps.store, (color) => {
      deps.store.auth.avatarColor = color;
      saveStore(deps.store);
      openProfileSheet();
    });
    setSheet('profile');
  };

  const refreshLeaderboard = async (): Promise<void> => {
    const progBtn = byId('btn-lb-tab-progress');
    const dailyBtn = byId('btn-lb-tab-daily');
    progBtn.classList.toggle('is-active', activeLbKind === 'progress');
    dailyBtn.classList.toggle('is-active', activeLbKind === 'daily');

    const gameId = deps.getActiveGameId();
    const plugin = getGamePlugin(gameId);
    byId('leaderboard-title').textContent = `${t(plugin.nameKey)} · ${t('leaderboard.title')}`;
    const rows = await deps.backend.fetchLeaderboard(deps.store, gameId, activeLbKind);
    renderLeaderboardRows(byId('leaderboard-rows'), rows, deps.store.outbox.length, deps.backend.isCloudflare(), activeLbKind);
  };

  const openLeaderboardSheet = async (kind: LeaderboardKind = activeLbKind): Promise<void> => {
    activeLbKind = kind;
    setSheet('leaderboard');
    await refreshLeaderboard();
  };

  const showCompleteSheet = (snap: SimSnapshot): void => {
    completeGuardUntil = performance.now() + 400;
    const clean = snap.hintCount === 0;
    const badge = byId('complete-badge');
    badge.textContent = clean ? t('complete.badgeClean') : t('complete.badgeHinted');
    badge.classList.toggle('is-hinted', !clean);

    byId('complete-note').textContent = clean ? t('complete.cleanNote') : t('complete.hintedNote');
    byId<HTMLButtonElement>('btn-next-level').hidden = snap.mode !== 'sequence';
    byId<HTMLButtonElement>('btn-replay-level').textContent = clean ? t('common.replay') : t('common.replayClean');
    setSheet('complete');
  };

  // Menu & footer navigation
  byId('btn-close-menu').addEventListener('click', () => setSheet('none'));
  byId('btn-open-ranks').addEventListener('click', () => {
    returnSheet = 'menu';
    void openLeaderboardSheet(activeLbKind);
  });
  byId('btn-open-settings').addEventListener('click', () => {
    returnSheet = 'menu';
    renderSettingsSheet();
    setSheet('settings');
  });
  byId('btn-open-profile').addEventListener('click', () => {
    returnSheet = 'menu';
    openProfileSheet();
  });
  byId('btn-open-feedback').addEventListener('click', () => {
    returnSheet = 'menu';
    setSheet('feedback');
  });
  byId('btn-install-pwa').addEventListener('click', () => void deps.installCtrl.triggerNativeInstall());

  // Levels & Rules close
  byId('btn-close-levels').addEventListener('click', () => setSheet(returnSheet));
  byId('btn-close-rules').addEventListener('click', () => setSheet(returnSheet));

  // Complete sheet (400 ms touch ghost-click guard)
  byId('btn-next-level').addEventListener('click', () => {
    if (performance.now() < completeGuardUntil) return;
    const snap = deps.getSnapshot();
    void deps.startGameLevel(deps.getActiveGameId(), snap.levelIndex + 1);
  });
  byId('btn-replay-level').addEventListener('click', () => {
    if (performance.now() < completeGuardUntil) return;
    deps.restartCurrent();
    setSheet('none');
  });
  byId('btn-complete-ranks').addEventListener('click', () => {
    if (performance.now() < completeGuardUntil) return;
    const snap = deps.getSnapshot();
    returnSheet = 'none';
    void openLeaderboardSheet(snap.mode === 'daily' ? 'daily' : 'progress');
  });
  byId('btn-complete-menu').addEventListener('click', () => {
    if (performance.now() < completeGuardUntil) return;
    setSheet('menu');
  });

  // Leaderboard tabs
  byId('btn-lb-tab-progress').addEventListener('click', () => {
    activeLbKind = 'progress';
    void refreshLeaderboard();
  });
  byId('btn-lb-tab-daily').addEventListener('click', () => {
    activeLbKind = 'daily';
    void refreshLeaderboard();
  });
  byId('btn-close-leaderboard').addEventListener('click', () => setSheet(returnSheet));

  // Settings sheet
  byId('btn-close-settings').addEventListener('click', () => setSheet(returnSheet));
  byId('btn-toggle-theme').addEventListener('click', () => {
    deps.store.settings.themeIdx = (deps.store.settings.themeIdx + 1) % 4;
    saveStore(deps.store);
    deps.applySolarAndTheme();
    renderSettingsSheet();
  });
  byId('btn-toggle-audio').addEventListener('click', () => {
    deps.store.settings.muted = !deps.store.settings.muted;
    deps.sound.setMuted(deps.store.settings.muted);
    saveStore(deps.store);
    renderSettingsSheet();
  });
  byId('btn-toggle-haptics').addEventListener('click', () => {
    deps.store.settings.hapticsEnabled = !deps.store.settings.hapticsEnabled;
    deps.appShell.dataset.haptics = deps.store.settings.hapticsEnabled ? 'on' : 'off';
    saveStore(deps.store);
    renderSettingsSheet();
  });
  byId('btn-toggle-battery').addEventListener('click', () => {
    deps.store.settings.batterySaver = !deps.store.settings.batterySaver;
    saveStore(deps.store);
    deps.applySolarAndTheme();
    renderSettingsSheet();
  });
  byId('btn-toggle-auto-crossout').addEventListener('click', () => {
    deps.store.settings.autoCrossout = !deps.store.settings.autoCrossout;
    saveStore(deps.store);
    deps.applySolarAndTheme();
    renderSettingsSheet();
  });
  byId('btn-toggle-solar-auto').addEventListener('click', () => {
    deps.store.settings.solarAuto = !deps.store.settings.solarAuto;
    saveStore(deps.store);
    deps.applySolarAndTheme();
    renderSettingsSheet();
  });
  byId<HTMLInputElement>('input-solar-hour').addEventListener('input', (e) => {
    deps.store.settings.solarHour = Number((e.target as HTMLInputElement).value);
    saveStore(deps.store);
    deps.applySolarAndTheme();
    renderSettingsSheet();
  });
  byId<HTMLSelectElement>('select-language').addEventListener('change', (e) => {
    deps.store.settings.language = (e.target as HTMLSelectElement).value as AppStore['settings']['language'];
    setLanguagePref(deps.store.settings.language);
    document.documentElement.lang = getLocale();
    hydrateI18n();
    saveStore(deps.store);
    renderSettingsSheet();
  });

  // Profile / Sync sheet
  byId('btn-close-profile').addEventListener('click', () => setSheet(returnSheet));
  byId('btn-save-profile').addEventListener('click', async () => {
    const name = byId<HTMLInputElement>('input-display-name').value;
    await deps.backend.updateProfile(deps.store, name, deps.store.auth.avatarColor);
    setSheet(returnSheet);
  });
  byId('btn-gen-sync').addEventListener('click', async () => {
    const res = await deps.backend.createSyncCode(deps.store);
    byId('sync-code-display').textContent = res ? res.code : 'Offline / Mock mode';
  });
  byId('btn-redeem-sync').addEventListener('click', async () => {
    const code = byId<HTMLInputElement>('input-sync-code').value;
    if (await deps.backend.redeemSyncCode(deps.store, code)) openProfileSheet();
  });

  // Feedback sheet
  byId('btn-close-feedback').addEventListener('click', () => setSheet(returnSheet));
  byId('btn-send-feedback').addEventListener('click', async () => {
    const cat = byId<HTMLSelectElement>('select-feedback-cat').value as 'bug' | 'idea' | 'feedback';
    const msgEl = byId<HTMLTextAreaElement>('input-feedback-msg');
    const msg = msgEl.value.trim();
    if (!msg) return;
    await deps.backend.submitFeedback(deps.store, cat, msg, {
      appVersion: deps.appVersion,
      activeGameId: deps.getActiveGameId(),
      renderer: deps.gpu.getDiagnostics(),
      audio: deps.sound.getDiagnostics(),
    });
    msgEl.value = '';
    byId('feedback-status').textContent = t('feedback.sent');
  });

  const backdropTargets: Array<[Exclude<ActiveSheet, 'none' | 'complete'>, () => void]> = [
    ['menu', () => setSheet('none')],
    ['levels', () => setSheet(returnSheet)],
    ['rules', () => setSheet(returnSheet)],
    ['settings', () => setSheet(returnSheet)],
    ['profile', () => setSheet(returnSheet)],
    ['leaderboard', () => setSheet(returnSheet)],
    ['feedback', () => setSheet(returnSheet)],
  ];
  for (const [key, onDismiss] of backdropTargets) {
    byId(`sheet-${key}`).addEventListener('click', (e) => {
      if (e.target === e.currentTarget) onDismiss();
    });
  }

  return {
    getActiveSheet: () => activeSheet,
    getLeaderboardTab: () => activeLbKind,
    setReturnSheet: (s: 'menu' | 'none') => {
      returnSheet = s;
    },
    setSheet,
    renderMenuSheet,
    openLevelsSheet,
    openRulesSheet,
    renderSettingsSheet,
    openProfileSheet,
    openLeaderboardSheet,
    showCompleteSheet,
  };
}
