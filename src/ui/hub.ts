import type { BackendClient } from '../backend';
import { GAME_REGISTRY } from '../games/registry';
import type { GamePlugin } from '../games/types';
import { t } from '../i18n';
import { AVATAR_COLORS, countCleanLevels, getGameProgress, saveStore, type AppStore } from '../store';

const NAME_ADJECTIVES = ['Brass', 'Amber', 'Cedar', 'Quiet', 'Prism', 'Solar', 'Jade', 'Cobalt', 'Onyx', 'Swift'];
const NAME_NOUNS = ['Compass', 'Starling', 'Weaver', 'Falcon', 'Draft', 'Quartz', 'Harbor', 'Lens', 'Vesper', 'Beacon'];

function pickShuffleName(current: string): string {
  for (let i = 0; i < 8; i++) {
    const a = NAME_ADJECTIVES[Math.floor(Math.random() * NAME_ADJECTIVES.length)];
    const b = NAME_NOUNS[Math.floor(Math.random() * NAME_NOUNS.length)];
    const candidate = `${a} ${b}`;
    if (candidate !== current) return candidate;
  }
  return 'Amber Compass';
}

function getTierForLevel(plugin: GamePlugin, idx: number): string {
  for (const tier of plugin.tiers) {
    if (idx >= tier.startIndex && idx <= tier.endIndex) return t(tier.labelKey);
  }
  return t(plugin.tiers[0].labelKey);
}

function buildGamePreviewSvg(gameId: string): string {
  if (gameId === 'bridges') {
    return `<svg viewBox="0 0 168 96" class="hub-preview-svg" aria-hidden="true">
      <rect x="3" y="3" width="162" height="90" rx="10" fill="#131926" stroke="#c89d54" stroke-opacity="0.48" stroke-width="1.5"/>
      <rect x="9" y="9" width="150" height="78" rx="7" fill="#1a2233" stroke="#2c3852" stroke-width="1"/>
      <line x1="42" y1="27" x2="102" y2="27" stroke="#4fd1c5" stroke-width="2.5" stroke-linecap="round"/>
      <line x1="42" y1="33" x2="102" y2="33" stroke="#4fd1c5" stroke-width="2.5" stroke-linecap="round"/>
      <line x1="42" y1="30" x2="42" y2="68" stroke="#63b3ed" stroke-width="3" stroke-linecap="round"/>
      <line x1="102" y1="30" x2="102" y2="68" stroke="#c89d54" stroke-width="3" stroke-linecap="round"/>
      <line x1="42" y1="68" x2="132" y2="68" stroke="#4fd1c5" stroke-width="2.5" stroke-linecap="round"/>
      <circle cx="42" cy="30" r="13" fill="#f3efe6" stroke="#c89d54" stroke-width="2"/>
      <text x="42" y="34" text-anchor="middle" font-size="11" font-weight="800" fill="#121824">3</text>
      <circle cx="102" cy="30" r="13" fill="#e2e8f0" stroke="#4fd1c5" stroke-width="2"/>
      <text x="102" y="34" text-anchor="middle" font-size="11" font-weight="800" fill="#121824">3</text>
      <circle cx="42" cy="68" r="11" fill="#f3efe6" stroke="#c89d54" stroke-width="2"/>
      <text x="42" y="72" text-anchor="middle" font-size="10" font-weight="800" fill="#121824">2</text>
      <circle cx="102" cy="68" r="11" fill="#e2e8f0" stroke="#4fd1c5" stroke-width="2"/>
      <text x="102" y="72" text-anchor="middle" font-size="10" font-weight="800" fill="#121824">1</text>
      <circle cx="136" cy="68" r="10" fill="#f3efe6" stroke="#64748b" stroke-width="1.5"/>
      <text x="136" y="72" text-anchor="middle" font-size="10" font-weight="800" fill="#121824">1</text>
    </svg>`;
  }

  if (gameId === 'trails') {
    return `<svg viewBox="0 0 168 96" class="hub-preview-svg" aria-hidden="true">
      <rect x="3" y="3" width="162" height="90" rx="10" fill="#131926" stroke="#c89d54" stroke-opacity="0.48" stroke-width="1.5"/>
      <rect x="9" y="9" width="150" height="78" rx="7" fill="#1a2233" stroke="#2c3852" stroke-width="1"/>
      <rect x="86" y="41" width="30" height="26" fill="#0d121c"/>
      <polyline points="56,24 116,24 116,41 86,41 86,67 56,67 56,24" fill="none" stroke="#4fd1c5" stroke-width="4" stroke-linecap="round" stroke-linejoin="round"/>
      <text x="71" y="50" text-anchor="middle" font-size="13" font-weight="800" fill="#f3efe6">3</text>
      <text x="101" y="37" text-anchor="middle" font-size="13" font-weight="800" fill="#f3efe6">2</text>
      <text x="130" y="60" text-anchor="middle" font-size="13" font-weight="800" fill="#64748b">×</text>
      <circle cx="56" cy="24" r="4" fill="#f6c15c"/>
    </svg>`;
  }

  return `<svg viewBox="0 0 168 96" class="hub-preview-svg" aria-hidden="true">
    <rect x="3" y="3" width="162" height="90" rx="10" fill="#151b28" stroke="#c89d54" stroke-opacity="0.48" stroke-width="1.5"/>
    <circle cx="46" cy="11" r="2.2" fill="#4fd1c5"/>
    <circle cx="53" cy="11" r="2.2" fill="#4fd1c5"/>
    <circle cx="80" cy="11" r="2.2" fill="#f6c15c"/>
    <circle cx="87" cy="11" r="2.2" fill="#2d3748"/>
    <circle cx="114" cy="11" r="2.2" fill="#4fd1c5"/>
    <circle cx="121" cy="11" r="2.2" fill="#4fd1c5"/>
    <rect x="28" y="18" width="112" height="68" rx="4" fill="#1d273b" stroke="#0d121c" stroke-width="2"/>
    <rect x="29" y="19" width="56" height="33" fill="#253653"/>
    <rect x="85" y="19" width="54" height="33" fill="#322c4a"/>
    <rect x="29" y="52" width="37" height="33" fill="#223b3b"/>
    <rect x="66" y="52" width="73" height="33" fill="#3a2f2e"/>
    <line x1="85" y1="18" x2="85" y2="52" stroke="#0b0f17" stroke-width="3"/>
    <line x1="28" y1="52" x2="140" y2="52" stroke="#0b0f17" stroke-width="3"/>
    <line x1="66" y1="52" x2="66" y2="86" stroke="#0b0f17" stroke-width="3"/>
    <polygon points="48,27 52,33 58,35 52,38 48,44 44,38 38,35 44,33" fill="#f6c15c" stroke="#fff7d6" stroke-width="0.9"/>
    <polygon points="118,27 122,33 128,35 122,38 118,44 114,38 108,35 114,33" fill="#f6c15c" stroke="#fff7d6" stroke-width="0.9"/>
    <rect x="92" y="59" width="16" height="16" rx="3" fill="#0d111a" stroke="#52607a" stroke-width="1.4"/>
    <text x="48" y="72" text-anchor="middle" font-size="11" font-weight="700" fill="#718096">×</text>
    <polygon points="75,60 79,66 85,68 79,71 75,77 71,71 65,68 71,66" fill="#4fd1c5" stroke="#e6fffa" stroke-width="0.9"/>
  </svg>`;
}

export interface HubRenderDeps {
  store: AppStore;
  backend: BackendClient;
  activeGameId: string;
  dateKey: string;
  onContinue: (gameId: string, levelIdx: number) => void;
  onStartDaily: (gameId: string) => void;
  onOpenLevels: (gameId: string) => void;
  onOpenRules: (gameId: string) => void;
}

let isEditingIdentity = false;

export function renderHubSheet(deps: HubRenderDeps): void {
  const { store, backend, activeGameId, dateKey } = deps;

  const pillarsEl = document.getElementById('hub-hero-pillars');
  if (pillarsEl) {
    pillarsEl.replaceChildren();
    for (const key of ['menu.promise1', 'menu.promise2', 'menu.promise3'] as const) {
      const chip = document.createElement('span');
      chip.className = 'hub-promise-chip';
      chip.textContent = t(key);
      pillarsEl.appendChild(chip);
    }
  }

  const profilePanel = document.getElementById('hub-profile-panel');
  if (profilePanel) {
    profilePanel.replaceChildren();
    const showExpanded = !store.auth.onboarded || isEditingIdentity;

    if (showExpanded) {
      profilePanel.className = 'hub-profile-panel is-expanded';

      const topRow = document.createElement('div');
      topRow.className = 'hub-profile-head';

      const avatar = document.createElement('span');
      avatar.className = 'hub-avatar-badge';
      avatar.style.background = store.auth.avatarColor || AVATAR_COLORS[0];
      avatar.textContent = (store.auth.displayName.trim()[0] || 'P').toUpperCase();

      const promptWrap = document.createElement('div');
      promptWrap.className = 'hub-profile-copy';
      const label = document.createElement('strong');
      label.textContent = t('menu.nameLabel');
      const desc = document.createElement('p');
      desc.textContent = store.auth.onboarded
        ? t('menu.welcomeBack', { name: store.auth.displayName })
        : t('menu.welcomeNew');
      promptWrap.append(label, desc);
      topRow.append(avatar, promptWrap);

      const inputRow = document.createElement('div');
      inputRow.className = 'hub-name-row';

      const nameInput = document.createElement('input');
      nameInput.id = 'input-hub-name';
      nameInput.className = 'text-input hub-name-input';
      nameInput.type = 'text';
      nameInput.maxLength = 24;
      nameInput.setAttribute('autocomplete', 'nickname');
      nameInput.placeholder = t('menu.namePlaceholder');
      nameInput.value = store.auth.onboarded || store.auth.displayName !== 'Player' ? store.auth.displayName : '';
      nameInput.addEventListener('input', () => {
        avatar.textContent = (nameInput.value.trim()[0] || 'P').toUpperCase();
      });

      const shuffleBtn = document.createElement('button');
      shuffleBtn.id = 'btn-hub-shuffle-name';
      shuffleBtn.type = 'button';
      shuffleBtn.className = 'pill-btn compact-btn';
      shuffleBtn.textContent = t('menu.shuffleName');
      shuffleBtn.addEventListener('click', () => {
        const next = pickShuffleName(nameInput.value.trim());
        nameInput.value = next;
        avatar.textContent = next[0].toUpperCase();
        nameInput.focus();
      });

      const saveBtn = document.createElement('button');
      saveBtn.id = 'btn-hub-save-name';
      saveBtn.type = 'button';
      saveBtn.className = 'btn-accent compact-btn';
      saveBtn.textContent = t('menu.saveIdentity');
      const saveHandler = async (): Promise<void> => {
        const chosen = nameInput.value.trim() || 'Player';
        store.auth.onboarded = true;
        isEditingIdentity = false;
        await backend.updateProfile(store, chosen, store.auth.avatarColor);
        saveStore(store);
        renderHubSheet(deps);
      };
      saveBtn.addEventListener('click', () => {
        void saveHandler();
      });
      nameInput.addEventListener('keydown', (ev) => {
        if (ev.key === 'Enter') {
          ev.preventDefault();
          void saveHandler();
        }
      });

      inputRow.append(nameInput, shuffleBtn, saveBtn);

      const swatches = document.createElement('div');
      swatches.id = 'hub-avatar-swatches';
      swatches.className = 'swatch-row hub-swatches';
      for (const color of AVATAR_COLORS) {
        const sw = document.createElement('button');
        sw.type = 'button';
        sw.className = `swatch-btn${store.auth.avatarColor === color ? ' is-active' : ''}`;
        sw.style.background = color;
        sw.setAttribute('aria-label', color);
        sw.addEventListener('click', () => {
          store.auth.avatarColor = color;
          avatar.style.background = color;
          saveStore(store);
          swatches.querySelectorAll('.swatch-btn').forEach((n) => n.classList.remove('is-active'));
          sw.classList.add('is-active');
        });
        swatches.appendChild(sw);
      }

      profilePanel.append(topRow, inputRow, swatches);
    } else {
      profilePanel.className = 'hub-profile-panel is-compact';
      const avatar = document.createElement('span');
      avatar.className = 'hub-avatar-badge is-sm';
      avatar.style.background = store.auth.avatarColor || AVATAR_COLORS[0];
      avatar.textContent = (store.auth.displayName.trim()[0] || 'P').toUpperCase();

      const greeting = document.createElement('span');
      greeting.className = 'hub-greeting-text';
      greeting.textContent = t('menu.welcomeBack', { name: store.auth.displayName });

      const editBtn = document.createElement('button');
      editBtn.id = 'btn-hub-edit-name';
      editBtn.type = 'button';
      editBtn.className = 'pill-btn compact-btn';
      editBtn.textContent = t('menu.editIdentity');
      editBtn.addEventListener('click', () => {
        isEditingIdentity = true;
        renderHubSheet(deps);
      });

      profilePanel.append(avatar, greeting, editBtn);
    }
  }

  const closeMenuBtn = document.getElementById('btn-close-menu') as HTMLButtonElement | null;
  if (closeMenuBtn) {
    closeMenuBtn.hidden = !store.auth.onboarded;
  }

  const list = document.getElementById('hub-games-list');
  if (!list) return;
  list.replaceChildren();

  for (const plugin of GAME_REGISTRY) {
    const prog = getGameProgress(store, plugin.id);
    const cleanCount = countCleanLevels(prog);
    const nextIdx = prog.activeRun?.mode === 'sequence' ? prog.activeRun.levelIndex : prog.highestUnlocked;
    const dailyRec = prog.dailies[dateKey];
    const tierName = getTierForLevel(plugin, nextIdx);
    const pct = Math.min(100, Math.round((cleanCount / plugin.curatedCount) * 100));

    const card = document.createElement('div');
    card.className = `hub-game-card${plugin.id === activeGameId ? ' is-active' : ''}`;
    card.dataset.gameId = plugin.id;

    const topSection = document.createElement('div');
    topSection.className = 'hub-card-top';

    const previewWrap = document.createElement('div');
    previewWrap.className = 'hub-preview-wrap';
    previewWrap.innerHTML = buildGamePreviewSvg(plugin.id);

    const headText = document.createElement('div');
    headText.className = 'hub-card-intro';

    const genreRow = document.createElement('div');
    genreRow.className = 'hub-genre-row';

    const genrePill = document.createElement('span');
    genrePill.className = 'hub-genre-pill';
    genrePill.textContent = t(plugin.genreKey);

    const stat = document.createElement('span');
    stat.className = 'hub-game-stat';
    stat.textContent = `${cleanCount}/${plugin.curatedCount} ✓`;

    genreRow.append(genrePill, stat);

    const title = document.createElement('h3');
    title.textContent = t(plugin.nameKey);

    const desc = document.createElement('p');
    desc.className = 'sheet-muted hub-tagline';
    desc.textContent = t(plugin.taglineKey);

    headText.append(genreRow, title, desc);
    topSection.append(previewWrap, headText);

    const specsList = document.createElement('dl');
    specsList.className = 'hub-specs-list';
    const labels = [t('menu.goalLabel'), t('menu.controlsLabel'), t('menu.progressLabel')] as const;
    plugin.summaryPointsKeys.forEach((summaryKey, idx) => {
      const row = document.createElement('div');
      row.className = 'hub-spec-row';
      const dt = document.createElement('dt');
      dt.textContent = labels[idx] ?? '';
      const dd = document.createElement('dd');
      dd.textContent = t(summaryKey);
      row.append(dt, dd);
      specsList.appendChild(row);
    });

    const chipsRow = document.createElement('div');
    chipsRow.className = 'hub-chips-row';
    for (const chipKey of plugin.mechanicChipKeys) {
      const chip = document.createElement('span');
      chip.className = 'hub-mech-chip';
      chip.textContent = t(chipKey);
      chipsRow.appendChild(chip);
    }

    const meterWrap = document.createElement('div');
    meterWrap.className = 'hub-meter-wrap';
    const meterHead = document.createElement('div');
    meterHead.className = 'hub-meter-head';
    meterHead.textContent = t('menu.progressCount', {
      solved: cleanCount,
      total: plugin.curatedCount,
      tier: tierName,
    });
    const meterTrack = document.createElement('div');
    meterTrack.className = 'hub-meter-track';
    const meterFill = document.createElement('div');
    meterFill.className = 'hub-meter-fill';
    meterFill.style.width = `${Math.max(4, pct)}%`;
    meterTrack.appendChild(meterFill);
    meterWrap.append(meterHead, meterTrack);

    const actions = document.createElement('div');
    actions.className = 'hub-game-actions';

    const contBtn = document.createElement('button');
    contBtn.type = 'button';
    contBtn.className = 'btn-accent';
    contBtn.id = `btn-hub-continue-${plugin.id}`;
    contBtn.textContent = `${t('common.continue')} · ${t('hud.level', { n: nextIdx + 1 })}`;
    contBtn.addEventListener('click', () => {
      isEditingIdentity = false;
      deps.onContinue(plugin.id, nextIdx);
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
      isEditingIdentity = false;
      deps.onStartDaily(plugin.id);
    });

    const levelsBtn = document.createElement('button');
    levelsBtn.type = 'button';
    levelsBtn.className = 'pill-btn';
    levelsBtn.id = `btn-hub-levels-${plugin.id}`;
    levelsBtn.textContent = t('common.levels');
    levelsBtn.addEventListener('click', () => deps.onOpenLevels(plugin.id));

    const rulesBtn = document.createElement('button');
    rulesBtn.type = 'button';
    rulesBtn.className = 'pill-btn';
    rulesBtn.id = `btn-hub-rules-${plugin.id}`;
    rulesBtn.textContent = t('common.rules');
    rulesBtn.addEventListener('click', () => deps.onOpenRules(plugin.id));

    const subRow = document.createElement('div');
    subRow.className = 'hub-game-sub-actions';
    subRow.append(levelsBtn, rulesBtn);

    actions.append(contBtn, dailyBtn, subRow);
    card.append(topSection, specsList, chipsRow, meterWrap, actions);
    list.appendChild(card);
  }
}
