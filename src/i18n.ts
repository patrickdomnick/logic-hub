export type AppLocale = 'en';
export type LanguagePref = 'auto' | AppLocale;

export const SUPPORTED_LOCALES: readonly AppLocale[] = ['en'];

const EN_TRANSLATIONS = {
  'app.eyebrow': 'CHILL RAYTRACED PUZZLES',
  'app.title': 'Logic Hub',
  'app.subtitle': 'Calm, zero-pressure deduction. Same seeded sequence for every player.',

  'common.on': 'On',
  'common.off': 'Off',
  'common.auto': 'Auto',
  'common.close': 'Close',
  'common.resume': 'Resume',
  'common.save': 'Save',
  'common.cancel': 'Cancel',
  'common.retry': 'Retry',
  'common.play': 'Play',
  'common.continue': 'Continue',
  'common.replay': 'Replay',
  'common.replayClean': 'Replay Cleanly',
  'common.next': 'Next Level',
  'common.undo': 'Undo',
  'common.reset': 'Reset',
  'common.hint': 'Hint',
  'common.hub': 'Hub',
  'common.levels': 'Levels',
  'common.rules': 'Rules',
  'common.settings': 'Settings',
  'common.profile': 'Sync',
  'common.ranks': 'Ranks',
  'common.feedback': 'Feedback',
  'common.send': 'Send',
  'common.you': 'YOU',

  'game.bridges.name': 'Bridges',
  'game.bridges.tagline': 'Link every island into one connected network using exact bridge counts.',
  'game.bridges.tier1': 'Tier 1 · Classic',
  'game.bridges.tier2': 'Tier 2 · Roadblocks',
  'game.bridges.tier3': 'Tier 3 · Overpasses',
  'game.bridges.tier4': 'Tier 4 · Combined',
  'game.bridges.rule1': 'Connect stations orthogonally with 1 or 2 parallel bridges. Intermediate stations block direct lines.',
  'game.bridges.rule2': 'Match every station’s target number exactly, and connect all stations into one single network.',
  'game.bridges.rule3': 'Roadblocks sever orthogonal sightlines — bridges cannot cross through them.',
  'game.bridges.rule4': 'Overpasses let one horizontal bridge and one vertical bridge cross over/under without joining components.',
  'game.bridges.rule5': 'Controls: Drag or tap stations/corridors to cycle bridges. Right-click (desktop) removes. Z Undo · R Reset · H Hint.',

  'game.chambers.name': 'Chambers',
  'game.chambers.tagline': 'Place 2 Star Prisms per row, column, and chamber with zero touching corners.',
  'game.chambers.tier1': 'Tier 1 · Guided',
  'game.chambers.tier2': 'Tier 2 · Pillars',
  'game.chambers.tier3': 'Tier 3 · Special Chambers',
  'game.chambers.tier4': 'Tier 4 · Linked Pads',
  'game.chambers.rule1': 'Place 2 Star Prisms in every row and column. Standard sculpted chambers also hold 2 Prisms.',
  'game.chambers.rule2': 'No two Star Prisms may touch, not even diagonally — all 8 neighboring tiles stay empty.',
  'game.chambers.rule3': 'Basalt Pillars cannot hold Prisms. Special chambers marked 1 or 3 require that exact Prism count.',
  'game.chambers.rule4': 'Linked Pads glow in matching pairs: either both pads hold a Prism or neither does.',
  'game.chambers.rule5': 'Controls: Tap tile to place or remove a Star Prism. Hold or drag across tiles to paint × marks; right-click (desktop) toggles ×. Z Undo · R Reset · H Hint.',

  'game.trails.name': 'Trails',
  'game.trails.tagline': 'Draw one continuous closed loop matching every numbered tile across sawtooth barriers.',
  'game.trails.tier1': 'Tier 1 · 3×3 Sawtooth',
  'game.trails.tier2': 'Tier 2 · 4×4 Sawtooth',
  'game.trails.tier3': 'Tier 3 · 5×5 Sawtooth',
  'game.trails.tier4': 'Tier 4 · 6×6 Sawtooth',
  'game.trails.rule1': 'Draw a single closed loop along grid borders without crossings or branches.',
  'game.trails.rule2': 'Each numbered cell (1–3) must be touched by the loop on that exact number of its four sides.',
  'game.trails.rule3': 'Basalt Blocked Squares seal all four sides; Obsidian Blocked Borders seal a single side.',
  'game.trails.rule4': 'Corner Beacons (debuting at 4×4) are glowing posts on intersections that your loop must pass through.',
  'game.trails.rule5': 'Controls: Tap edge to toggle trail, drag along borders to trace, hold or right-click to mark ×. Z Undo · R Reset · H Hint.',
  'game.trails.genre': 'Loop Deduction · Slitherlink',
  'game.trails.summaryGoal': 'Draw one single closed loop so every number counts the loop edges around its square.',
  'game.trails.summaryControls': 'Tap an edge to lay trail · Drag along borders to trace · Hold or drag-mark × on edges.',
  'game.trails.summaryProgression': '100 seeded boards zig-zagging 3×3 → 6×6, easing in with Blocked Squares and Borders before going classic.',
  'game.trails.chip1': 'Zig-Zag Difficulty',
  'game.trails.chip2': 'Basalt Blocked Squares',
  'game.trails.chip3': 'Obsidian Barriers',
  'game.trails.chip4': 'Corner Beacons',
  'game.trails.tip1': 'Zero Edges — a 0 clue (or a blocked square) rules out all four of its edges, so cross them out.',
  'game.trails.tip2': 'Dead Ends — every junction needs exactly 0 or 2 trails, so a corner with one open exit must continue.',
  'game.trails.tip3': 'Corner 3s — a 3 beside a 1 or in a grid corner forces its two outer edges onto the loop.',

  'game.steps.name': 'Steps',
  'game.steps.tagline': 'Weave one continuous path visiting every tile, matching each number’s exact empty steps to the Exit.',
  'game.steps.tier1': 'Tier 1 · Narrow Strips',
  'game.steps.tier2': 'Tier 2 · Rooms & Walls',
  'game.steps.tier3': 'Tier 3 · Directed Halls',
  'game.steps.tier4': 'Tier 4 · Master Courtyards',
  'game.steps.rule1': 'Draw one continuous non-overlapping path visiting every walkable tile and ending out through the glowing Exit doorway.',
  'game.steps.rule2': 'From each Number tile (1–7), walk through that exact number of empty tiles before landing on the next Number or the Exit.',
  'game.steps.rule3': 'Early boards mark the starting Number with a golden Start collar; later boards remove it so you deduce where the path begins.',
  'game.steps.rule4': 'Sculpted room cutouts & basalt Roadblocks narrow corridors; obsidian Partition Walls block seams; brass One-Way Chevrons force the outgoing step direction.',
  'game.steps.rule5': 'Controls: Drag from or to any Number, the Exit, or an active path tip to draw or retract. Tap a link to toggle; right-click (desktop) toggles seam notes. Z Undo · R Reset · H Hint.',
  'game.steps.genre': 'Path Deduction · Step by Step',
  'game.steps.summaryGoal': 'Visit every tile in one path, crossing each number’s exact count of empty tiles to the next number or Exit.',
  'game.steps.summaryControls': 'Drag from/to any Number, Exit, or active tip · Tap a link to toggle · Watch live countdown & remaining-turns diamonds.',
  'game.steps.summaryProgression': '100 seeded boards ramping 2×6 strips → sculpted 7×7 courtyards with guided Start badges, Walls, and One-Way Chevrons.',
  'game.steps.chip1': 'Sculpted Courtyards',
  'game.steps.chip2': 'Basalt Roadblocks',
  'game.steps.chip3': 'Partition Walls',
  'game.steps.chip4': 'One-Way Chevrons',
  'game.steps.tip1': 'Work Backwards from Exit — the Exit doorway uses one side, so trace backwards to see which Number can reach it in exact steps.',
  'game.steps.tip2': 'Forced Corners — every empty tile needs both an entry and an exit, so any corner with only two open sides is automatically forced.',
  'game.steps.tip3': 'One-Way Flow & Pockets — brass chevrons lock their outgoing step immediately and reveal global travel direction across the room.',

  'menu.continueSub': 'Level {n} · {grid}',
  'menu.dailyTitle': 'Daily Puzzle',
  'menu.dailyOpen': 'Daily · {date}',
  'menu.dailyDoneClean': 'Daily ✓ Clean',
  'menu.dailyDoneHinted': 'Daily • Hint Used',
  'menu.installIos': 'In Safari tap Share -> Add to Home Screen for full-screen offline play.',
  'menu.installMac': 'In Safari choose File -> Add to Dock for desktop app mode.',
  'menu.installCta': 'Install PWA',

  'hud.level': 'Level {n}',
  'hud.daily': 'Daily',
  'hud.progress': '{done}/{total} Done',
  'hud.hintedPill': 'Hinted',

  'alert.crossing': 'Bridges cannot cross here',
  'alert.capacity': 'Station is already full',
  'alert.disconnected': 'Stations must form one network',
  'hint.added': 'Hint: build highlighted bridge',
  'hint.removed': 'Hint: remove red bridge',
  'hint.none': 'No hint available yet',

  'chambers.alert.touching': 'Prisms cannot touch, even diagonally',
  'chambers.alert.rowFull': 'Row already has 2 Prisms',
  'chambers.alert.colFull': 'Column already has 2 Prisms',
  'chambers.alert.roomFull': 'Chamber quota is already full',
  'chambers.alert.locked': 'Tile is locked',
  'chambers.alert.linked': 'Linked partner pad is blocked or touching',
  'chambers.hint.room': 'Hint: chamber quota forces this Star Prism',
  'chambers.hint.remove': 'Hint: remove highlighted conflicting Prism',
  'chambers.hint.line': 'Hint: row or column quota forces this Star Prism',
  'chambers.hint.squeeze': 'Hint: remaining cells squeeze this Star Prism',
  'chambers.hint.linked': 'Hint: Linked Pads force this Star Prism pair',
  'chambers.hint.deduction': 'Hint: deduction eliminates every other option',

  'trails.alert.blocked': 'Border is blocked by a barrier',
  'trails.alert.branch': 'Loop corners cannot branch three ways',
  'trails.alert.clueFull': 'Cell clue count is already full',
  'trails.alert.splitLoop': 'Loop closed too early or split — must form one loop matching all clues',
  'trails.alert.beaconMissed': 'Loop must pass through every Corner Beacon',

  'steps.alert.blocked': 'Path is blocked by a wall or monolith',
  'steps.alert.branch': 'Path cannot branch — Exit and marked Start take one link',
  'steps.alert.wrongSteps': 'Empty step count does not match this Number',
  'steps.alert.chevron': 'Path must leave One-Way Chevrons in the arrow’s direction',
  'steps.alert.closedLoop': 'Path cannot form a closed loop',
  'steps.alert.deadEnd': 'Out of steps — no Number or Exit adjacent',
  'steps.alert.needAnchor': 'Start paths from or to a Number, Exit, or active tip',

  'levels.title': 'Levels',
  'levels.legend': '✓ Clean (Leaderboard) · • Hint Used (Unlocked Next)',
  'levels.endlessTitle': 'Endless Sequence (101+)',

  'rules.title': 'How to Play',

  'complete.badgeClean': '✓ CLEAN SOLVE',
  'complete.badgeHinted': '• SOLVED WITH HINT',
  'complete.title': 'Board Complete',
  'complete.cleanNote': 'Counted toward the hint-free leaderboard.',
  'complete.hintedNote': 'Next level unlocked! Hints were used, so this solve does not count on the leaderboard — replay without hints anytime.',

  'update.title': 'Update Ready',
  'update.sub': 'Tap to activate new build',
  'update.cta': 'Update',

  'settings.title': 'Settings',
  'settings.theme': 'Material Palette',
  'settings.audio': 'Sound',
  'settings.music': 'Ambient Music',
  'settings.haptics': 'Haptics',
  'settings.battery': 'Battery Saver (still scenes)',
  'settings.audioNote': 'Sound off never interrupts Spotify, podcasts or other apps.',
  'settings.batteryNote': 'Battery Saver pauses ambient motion and caps resolution for a true 0-FPS idle board.',
  'settings.autoCrossout': 'Auto-Crossout Invalid Tiles',
  'settings.solarAuto': '24h Solar Clock Sync',
  'settings.solarHour': 'Solar Hour ({hour}:00)',
  'settings.language': 'Language',

  'profile.title': 'Cross-Device Sync',
  'profile.name': 'Display Name',
  'profile.syncDesc': 'Generate a single-use code to link another device, or enter a code from your other device.',
  'profile.genCode': 'Generate Sync Code',
  'profile.redeemPlaceholder': 'LH-XXXX-XX',
  'profile.redeemCta': 'Link Device',

  'menu.kicker': 'Architectural Logic Collection',
  'menu.promise1': 'Unique Logical Path',
  'menu.promise2': '100 Curated Seeds + Daily',
  'menu.promise3': 'Hint-Free Leaderboard',
  'menu.welcomeNew': 'Pick your solver name to begin — saved locally and ready for global rankings.',
  'menu.welcomeBack': 'Welcome back, {name}. Resume where you left off or switch puzzles.',
  'menu.nameLabel': 'Solver Identity',
  'menu.namePlaceholder': 'Enter display name…',
  'menu.shuffleName': 'Shuffle Name',
  'menu.editIdentity': 'Edit',
  'menu.saveIdentity': 'Save Name',
  'menu.goalLabel': 'Goal',
  'menu.controlsLabel': 'Controls',
  'menu.progressLabel': 'Progress',
  'menu.progressCount': '{solved} / {total} solved · {tier}',
  'menu.collection': '{count} Puzzles',
  'menu.swipeHint': 'Swipe to explore',
  'menu.nowPlaying': 'Now Playing',
  'menu.howItPlays': 'How it plays',
  'menu.prevGame': 'Previous puzzle',
  'menu.nextGame': 'Next puzzle',

  'game.bridges.genre': 'Network Deduction · Hashi',
  'game.bridges.summaryGoal': 'Connect every island into one single graph matching each island peg count.',
  'game.bridges.summaryControls': 'Tap a corridor or drag between islands to place, double, or clear rails.',
  'game.bridges.summaryProgression': '100 seeded boards scaling from 5×5 islands to 3D overpass bridges.',
  'game.bridges.chip1': 'Single & Twin Rails',
  'game.bridges.chip2': '3D Overpasses',
  'game.bridges.chip3': 'Edge Glow Parity',
  'game.bridges.chip4': 'Zero Crossings',
  'game.bridges.tip1': 'Corner & Edge Saturation — a corner 4 or edge 6 locks twin bridges on every open neighbor immediately.',
  'game.bridges.tip2': 'Protect Connectivity — two neighbor 1s or twin 2s cannot seal off an isolated loop from the rest of the graph.',
  'game.bridges.tip3': 'Quota Elimination — once an island reaches its exact peg target, close off remaining corridors to force neighbors.',

  'game.chambers.genre': 'Partition Logic · Star Chamber',
  'game.chambers.summaryGoal': 'Place Star Prisms by quota in every row, column, and chamber without touching.',
  'game.chambers.summaryControls': 'Tap a tile to place or remove a Prism · Hold or drag across tiles to paint × marks.',
  'game.chambers.summaryProgression': '100 seeded vaults adding Basalt Pillars, 1/3 Chambers, and Linked Pads.',
  'game.chambers.chip1': 'No Touching Prisms',
  'game.chambers.chip2': 'Basalt Pillars',
  'game.chambers.chip3': '1 & 3 Chambers',
  'game.chambers.chip4': 'Linked Pair Pads',
  'game.chambers.tip1': 'Line Saturation — finishing a chamber or row crosses out remaining open cells and flashes the border pips.',
  'game.chambers.tip2': 'Strip-of-4 Squeeze — a 2-Prism chamber along a straight strip of 4 forces Prisms toward non-adjacent separated slots.',
  'game.chambers.tip3': '1×2 Pair Shadow — when two side-by-side candidates are forced inside a room or line, every neighbor touching both squares is ruled out.',
  'game.chambers.tip4': '2×2 Block Cap — any 2×2 window holds at most 1 Prism, so three crossed corners or adjacent locks deduce the last.',

  'rules.tipsTitle': 'Deduction Guidelines',

  'leaderboard.title': 'Leaderboards',
  'leaderboard.tabProgress': 'Levels Progress',
  'leaderboard.tabDaily': 'Daily Completed',
  'leaderboard.noteHintFree': 'Only levels completed with zero hints count toward leaderboard ranks.',
  'leaderboard.mockNote': 'Offline / Mock mode active. Connect Cloudflare D1 for global ranks.',
  'leaderboard.outbox': '{count} completion(s) queued to sync when online.',
  'leaderboard.empty': 'No hint-free completions recorded yet.',
  'leaderboard.statProgress': '{count} clean · Lv {max}',
  'leaderboard.statDaily': '{count} daily clean',

  'feedback.title': 'Send Feedback or Bug',
  'feedback.catBug': 'Bug',
  'feedback.catIdea': 'Idea',
  'feedback.catFeedback': 'Feedback',
  'feedback.placeholder': 'Tell us what worked or what broke…',
  'feedback.sent': 'Thanks! Queued for GitHub Issues sync.',

  'unsupported.title': 'WebGPU Required',
  'unsupported.body': 'This raytraced app requires a WebGPU-capable browser (iOS/macOS Safari 26+, Chrome, or Edge).',

  'theme.0': 'Jewel Atelier',
  'theme.1': 'Cyber Arcade',
  'theme.2': 'Sunlit Studio',
  'theme.3': 'Cathedral Glass',
} as const;

export type TranslationKey = keyof typeof EN_TRANSLATIONS;

export const TRANSLATIONS: Record<AppLocale, Record<TranslationKey, string>> = {
  en: EN_TRANSLATIONS,
};

let currentPref: LanguagePref = 'auto';

export function resolveLocale(pref: LanguagePref): AppLocale {
  if (pref !== 'auto' && pref in TRANSLATIONS) return pref;
  if (typeof navigator !== 'undefined') {
    const lang = (navigator.language || 'en').toLowerCase().slice(0, 2);
    if (lang in TRANSLATIONS) return lang as AppLocale;
  }
  return 'en';
}

export function setLanguagePref(pref: LanguagePref): AppLocale {
  currentPref = pref;
  return resolveLocale(pref);
}

export function getLanguagePref(): LanguagePref {
  return currentPref;
}

export function getLocale(): AppLocale {
  return resolveLocale(currentPref);
}

export function t(key: TranslationKey, params?: Record<string, string | number>): string {
  const locale = getLocale();
  let text = TRANSLATIONS[locale][key] ?? EN_TRANSLATIONS[key] ?? key;
  if (params) {
    for (const [k, v] of Object.entries(params)) {
      text = text.replaceAll(`{${k}}`, String(v));
    }
  }
  return text;
}

/** Hydrates all `[data-i18n]` text nodes and `[data-i18n-placeholder]` attributes in the DOM. */
export function hydrateI18n(root: ParentNode = document): void {
  root.querySelectorAll<HTMLElement>('[data-i18n]').forEach((node) => {
    const key = node.dataset.i18n as TranslationKey | undefined;
    if (key) node.textContent = t(key);
  });
  root.querySelectorAll<HTMLElement>('[data-i18n-aria]').forEach((node) => {
    const key = node.dataset.i18nAria as TranslationKey | undefined;
    if (key) node.setAttribute('aria-label', t(key));
  });
  root.querySelectorAll<HTMLInputElement | HTMLTextAreaElement>('[data-i18n-placeholder]').forEach((node) => {
    const key = node.dataset.i18nPlaceholder as TranslationKey | undefined;
    if (key) node.placeholder = t(key);
  });
}
