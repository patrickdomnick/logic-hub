import type { BackendClient } from '../backend';
import { GAME_REGISTRY } from '../games/registry';
import type { GamePlugin } from '../games/types';
import { getLocale, t } from '../i18n';
import { AVATAR_COLORS, countCleanLevels, getGameProgress, saveStore, type AppStore } from '../store';
import { buildGameGlyphSvg, buildGamePreviewSvg } from './hubPreviews';

const NAME_ADJECTIVES = ['Brass', 'Amber', 'Cedar', 'Quiet', 'Prism', 'Solar', 'Jade', 'Cobalt', 'Onyx', 'Swift'];
const NAME_NOUNS = ['Compass', 'Starling', 'Weaver', 'Falcon', 'Draft', 'Quartz', 'Harbor', 'Lens', 'Vesper', 'Beacon'];
const NAME_PREFIXES_DE = ['Messing', 'Bernstein', 'Zeder', 'Prisma', 'Solar', 'Jade', 'Kobalt', 'Onyx', 'Silber', 'Nord'];
const NAME_NOUNS_DE = ['Kompass', 'Falke', 'Quarz', 'Hafen', 'Linse', 'Stern', 'Anker', 'Turm', 'Bogen', 'Leuchte'];

function pickShuffleName(current: string): string {
  const isDe = getLocale() === 'de';
  const prefixes = isDe ? NAME_PREFIXES_DE : NAME_ADJECTIVES;
  const nouns = isDe ? NAME_NOUNS_DE : NAME_NOUNS;
  const sep = isDe ? '-' : ' ';
  for (let i = 0; i < 8; i++) {
    const a = prefixes[Math.floor(Math.random() * prefixes.length)];
    const b = nouns[Math.floor(Math.random() * nouns.length)];
    const candidate = `${a}${sep}${b}`;
    if (candidate !== current) return candidate;
  }
  return isDe ? 'Bernstein-Kompass' : 'Amber Compass';
}

function getTierForLevel(plugin: GamePlugin, idx: number): string {
  for (const tier of plugin.tiers) {
    if (idx >= tier.startIndex && idx <= tier.endIndex) return t(tier.labelKey);
  }
  return t(plugin.tiers[0].labelKey);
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
/** Carousel position survives in-hub re-renders (saving a name, editing identity). */
let currentSlideId = '';
let preserveSlide = false;
let carouselWired = false;
let lastDeps: HubRenderDeps | null = null;

function rerenderHub(deps: HubRenderDeps): void {
  preserveSlide = true;
  renderHubSheet(deps);
}

export function renderHubSheet(deps: HubRenderDeps): void {
  const { store, backend } = deps;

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
        rerenderHub(deps);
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
        rerenderHub(deps);
      });

      profilePanel.append(avatar, greeting, editBtn);
    }
  }

  document.querySelector('#sheet-menu .hub-card')?.classList.toggle('is-returning', store.auth.onboarded && !isEditingIdentity);

  const closeMenuBtn = document.getElementById('btn-close-menu') as HTMLButtonElement | null;
  if (closeMenuBtn) {
    closeMenuBtn.hidden = !store.auth.onboarded;
  }

  renderGameCarousel(deps);
}

function slideIndexOf(gameId: string): number {
  return Math.max(0, GAME_REGISTRY.findIndex((p) => p.id === gameId));
}

function scrollToSlide(track: HTMLElement, idx: number, smooth: boolean): void {
  const clamped = Math.max(0, Math.min(GAME_REGISTRY.length - 1, idx));
  currentSlideId = GAME_REGISTRY[clamped].id;
  const left = clamped * track.clientWidth;
  if (smooth) track.scrollTo({ left, behavior: 'smooth' });
  else track.scrollLeft = left;
  syncCarouselIndicators(clamped);
}

function syncCarouselIndicators(idx: number): void {
  document.querySelectorAll<HTMLElement>('#hub-game-tabs .hub-game-tab').forEach((tab, i) => {
    tab.classList.toggle('is-current', i === idx);
    tab.setAttribute('aria-selected', i === idx ? 'true' : 'false');
  });
  document.querySelectorAll<HTMLElement>('#hub-dots .hub-dot').forEach((dot, i) => {
    dot.classList.toggle('is-current', i === idx);
  });
  const prev = document.getElementById('btn-hub-prev') as HTMLButtonElement | null;
  const next = document.getElementById('btn-hub-next') as HTMLButtonElement | null;
  if (prev) prev.disabled = idx <= 0;
  if (next) next.disabled = idx >= GAME_REGISTRY.length - 1;
}

function wireCarousel(track: HTMLElement): void {
  if (carouselWired) return;
  carouselWired = true;
  let raf = 0;
  track.addEventListener(
    'scroll',
    () => {
      if (raf) return;
      raf = requestAnimationFrame(() => {
        raf = 0;
        const w = Math.max(1, track.clientWidth);
        const idx = Math.max(0, Math.min(GAME_REGISTRY.length - 1, Math.round(track.scrollLeft / w)));
        currentSlideId = GAME_REGISTRY[idx].id;
        syncCarouselIndicators(idx);
      });
    },
    { passive: true },
  );
  if (typeof ResizeObserver !== 'undefined') {
    new ResizeObserver(() => scrollToSlide(track, slideIndexOf(currentSlideId), false)).observe(track);
  }
  document.getElementById('btn-hub-prev')?.addEventListener('click', () => {
    scrollToSlide(track, slideIndexOf(currentSlideId) - 1, true);
  });
  document.getElementById('btn-hub-next')?.addEventListener('click', () => {
    scrollToSlide(track, slideIndexOf(currentSlideId) + 1, true);
  });
  window.addEventListener('keydown', (ev) => {
    const menu = document.getElementById('sheet-menu');
    if (!menu || menu.hidden) return;
    if (ev.target instanceof HTMLInputElement || ev.target instanceof HTMLTextAreaElement) return;
    if (ev.key === 'ArrowLeft') scrollToSlide(track, slideIndexOf(currentSlideId) - 1, true);
    else if (ev.key === 'ArrowRight') scrollToSlide(track, slideIndexOf(currentSlideId) + 1, true);
    else if (ev.key === 'Enter' && lastDeps && document.activeElement === document.body) {
      const plugin = GAME_REGISTRY[slideIndexOf(currentSlideId)];
      document.getElementById(`btn-hub-continue-${plugin.id}`)?.click();
    }
  });
}

function makeButton(id: string, className: string, text: string, onClick: () => void): HTMLButtonElement {
  const btn = document.createElement('button');
  btn.type = 'button';
  btn.id = id;
  btn.className = className;
  btn.textContent = text;
  btn.addEventListener('click', onClick);
  return btn;
}

function renderGameCarousel(deps: HubRenderDeps): void {
  const { store, activeGameId, dateKey } = deps;
  lastDeps = deps;
  const track = document.getElementById('hub-games-list');
  const tabs = document.getElementById('hub-game-tabs');
  const dots = document.getElementById('hub-dots');
  if (!track || !tabs || !dots) return;
  if (!preserveSlide || !currentSlideId) currentSlideId = activeGameId;
  preserveSlide = false;

  const countEl = document.getElementById('hub-collection-count');
  if (countEl) countEl.textContent = t('menu.collection', { count: GAME_REGISTRY.length });

  track.replaceChildren();
  tabs.replaceChildren();
  dots.replaceChildren();

  GAME_REGISTRY.forEach((plugin, slideIdx) => {
    const prog = getGameProgress(store, plugin.id);
    const cleanCount = countCleanLevels(prog);
    const nextIdx = prog.activeRun?.mode === 'sequence' ? prog.activeRun.levelIndex : prog.highestUnlocked;
    const dailyRec = prog.dailies[dateKey];
    const tierName = getTierForLevel(plugin, nextIdx);
    const pct = Math.min(100, Math.round((cleanCount / plugin.curatedCount) * 100));
    const isActive = plugin.id === activeGameId;

    // --- Top view: tab strip entry ---
    const tab = document.createElement('button');
    tab.type = 'button';
    tab.id = `hub-tab-${plugin.id}`;
    tab.className = `hub-game-tab${isActive ? ' is-active' : ''}`;
    tab.setAttribute('role', 'tab');
    tab.style.setProperty('--pct', `${pct}`);
    tab.innerHTML = buildGameGlyphSvg(plugin.id);
    const tabText = document.createElement('span');
    tabText.className = 'hub-tab-text';
    const tabName = document.createElement('strong');
    tabName.textContent = t(plugin.nameKey);
    const tabSub = document.createElement('small');
    tabSub.textContent = t('hud.level', { n: nextIdx + 1 });
    tabText.append(tabName, tabSub);
    const tabRing = document.createElement('span');
    tabRing.className = 'hub-tab-ring';
    tabRing.setAttribute('aria-hidden', 'true');
    tab.append(tabText, tabRing);
    tab.addEventListener('click', () => scrollToSlide(track, slideIdx, true));
    tabs.appendChild(tab);

    const dot = document.createElement('span');
    dot.className = 'hub-dot';
    dots.appendChild(dot);

    // --- Carousel slide ---
    const card = document.createElement('article');
    card.className = `hub-game-card hub-slide${isActive ? ' is-active' : ''}`;
    card.dataset.gameId = plugin.id;
    card.setAttribute('role', 'tabpanel');
    card.setAttribute('aria-label', t(plugin.nameKey));

    const art = document.createElement('div');
    art.className = 'hub-slide-art';
    art.innerHTML = buildGamePreviewSvg(plugin.id);
    if (isActive) {
      const badge = document.createElement('span');
      badge.className = 'hub-now-badge';
      badge.textContent = t('menu.nowPlaying');
      art.appendChild(badge);
    }

    const body = document.createElement('div');
    body.className = 'hub-slide-body';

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
    title.className = 'hub-slide-title';
    title.textContent = t(plugin.nameKey);

    const desc = document.createElement('p');
    desc.className = 'sheet-muted hub-tagline';
    desc.textContent = t(plugin.taglineKey);

    const meterWrap = document.createElement('div');
    meterWrap.className = 'hub-meter-wrap';
    const meterHead = document.createElement('div');
    meterHead.className = 'hub-meter-head';
    meterHead.textContent = t('menu.progressCount', { solved: cleanCount, total: plugin.curatedCount, tier: tierName });
    const meterTrack = document.createElement('div');
    meterTrack.className = 'hub-meter-track';
    const meterFill = document.createElement('div');
    meterFill.className = 'hub-meter-fill';
    meterFill.style.width = `${Math.max(4, pct)}%`;
    meterTrack.appendChild(meterFill);
    meterWrap.append(meterHead, meterTrack);

    const actions = document.createElement('div');
    actions.className = 'hub-game-actions';
    const contBtn = makeButton(
      `btn-hub-continue-${plugin.id}`,
      'btn-accent hub-play-btn',
      `${isActive ? t('common.continue') : t('common.play')} · ${t('hud.level', { n: nextIdx + 1 })}`,
      () => {
        isEditingIdentity = false;
        deps.onContinue(plugin.id, nextIdx);
      },
    );
    const dailyBtn = makeButton(
      `btn-hub-daily-${plugin.id}`,
      `pill-btn${dailyRec ? ' is-done' : ''}`,
      dailyRec ? (dailyRec.noHints ? t('menu.dailyDoneClean') : t('menu.dailyDoneHinted')) : t('menu.dailyOpen', { date: dateKey }),
      () => {
        isEditingIdentity = false;
        deps.onStartDaily(plugin.id);
      },
    );
    const levelsBtn = makeButton(`btn-hub-levels-${plugin.id}`, 'pill-btn', t('common.levels'), () => deps.onOpenLevels(plugin.id));
    const rulesBtn = makeButton(`btn-hub-rules-${plugin.id}`, 'pill-btn', t('common.rules'), () => deps.onOpenRules(plugin.id));
    const subRow = document.createElement('div');
    subRow.className = 'hub-game-sub-actions';
    subRow.append(levelsBtn, rulesBtn);
    actions.append(contBtn, dailyBtn, subRow);

    const details = document.createElement('details');
    details.className = 'hub-details';
    const summary = document.createElement('summary');
    summary.textContent = t('menu.howItPlays');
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
    details.append(summary, chipsRow, specsList);

    body.append(genreRow, title, desc, meterWrap, actions, details);
    card.append(art, body);
    track.appendChild(card);
  });

  wireCarousel(track);
  const startIdx = slideIndexOf(currentSlideId);
  scrollToSlide(track, startIdx, false);
  requestAnimationFrame(() => scrollToSlide(track, slideIndexOf(currentSlideId), false));
}
