export type AppLocale = 'en' | 'de';
export type LanguagePref = 'auto' | AppLocale;

export const SUPPORTED_LOCALES: readonly AppLocale[] = ['en', 'de'];

const EN_TRANSLATIONS = {
  'app.eyebrow': 'CHILL RAYTRACED PUZZLES',
  'app.title': 'Logic Hub',
  'app.subtitle': 'Calm, zero-pressure deduction. Same seeded sequence for every player.',
  'app.pageTitle': 'Logic Hub — Calm Raytraced Puzzles',
  'app.canvasAria': 'Logic Hub raytraced game board',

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
  'profile.syncOffline': 'Offline / Mock mode',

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
  'menu.collectionAria': 'Puzzle collection',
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

const DE_TRANSLATIONS: Record<TranslationKey, string> = {
  'app.eyebrow': 'ENTSPANNTE RAYTRACING-RÄTSEL',
  'app.title': 'Logic Hub',
  'app.subtitle': 'Ruhige Logik ohne Zeitdruck. Dieselbe Seed-Folge für alle.',
  'app.pageTitle': 'Logic Hub — Entspannte Raytracing-Rätsel',
  'app.canvasAria': 'Logic Hub Raytracing-Spielfeld',

  'common.on': 'Ein',
  'common.off': 'Aus',
  'common.auto': 'Auto',
  'common.close': 'Schließen',
  'common.resume': 'Weiter',
  'common.save': 'Speichern',
  'common.cancel': 'Abbrechen',
  'common.retry': 'Erneut',
  'common.play': 'Spielen',
  'common.continue': 'Weiterspielen',
  'common.replay': 'Nochmal',
  'common.replayClean': 'Ohne Tipp wiederholen',
  'common.next': 'Nächstes Level',
  'common.undo': 'Zurück',
  'common.reset': 'Neustart',
  'common.hint': 'Tipp',
  'common.hub': 'Hub',
  'common.levels': 'Level',
  'common.rules': 'Regeln',
  'common.settings': 'Einstellungen',
  'common.profile': 'Sync',
  'common.ranks': 'Rangliste',
  'common.feedback': 'Feedback',
  'common.send': 'Senden',
  'common.you': 'DU',

  'game.bridges.name': 'Brücken',
  'game.bridges.tagline': 'Verbinde alle Inseln mit der genauen Brückenzahl zu einem einzigen Netzwerk.',
  'game.bridges.tier1': 'Stufe 1 · Klassisch',
  'game.bridges.tier2': 'Stufe 2 · Sperrblöcke',
  'game.bridges.tier3': 'Stufe 3 · Überführungen',
  'game.bridges.tier4': 'Stufe 4 · Kombiniert',
  'game.bridges.rule1': 'Verbinde Stationen waagerecht oder senkrecht mit 1 oder 2 parallelen Brücken. Dazwischenliegende Stationen blockieren direkte Verbindungen.',
  'game.bridges.rule2': 'Erfülle bei jeder Station exakt die Zielzahl und verbinde alle Stationen zu einem einzigen Netzwerk.',
  'game.bridges.rule3': 'Sperrblöcke unterbrechen Sichtlinien — Brücken können nicht durch sie hindurchführen.',
  'game.bridges.rule4': 'Überführungen lassen eine waagerechte und eine senkrechte Brücke übereinander kreuzen, ohne sie zu verbinden.',
  'game.bridges.rule5': 'Steuerung: Ziehe oder tippe Stationen/Korridore zum Wechseln der Brücken. Rechtsklick (Desktop) entfernt. Z Zurück · R Neustart · H Tipp.',

  'game.chambers.name': 'Kammern',
  'game.chambers.tagline': 'Platziere 2 Sternprismen pro Zeile, Spalte und Kammer — ohne dass sie sich berühren.',
  'game.chambers.tier1': 'Stufe 1 · Geführt',
  'game.chambers.tier2': 'Stufe 2 · Säulen',
  'game.chambers.tier3': 'Stufe 3 · Sonderkammern',
  'game.chambers.tier4': 'Stufe 4 · Verbundfelder',
  'game.chambers.rule1': 'Platziere 2 Sternprismen in jeder Zeile und Spalte. Standardkammern enthalten ebenfalls 2 Prismen.',
  'game.chambers.rule2': 'Keine zwei Sternprismen dürfen sich berühren, auch nicht diagonal — alle 8 Nachbarfelder bleiben frei.',
  'game.chambers.rule3': 'Basaltsäulen können keine Prismen tragen. Mit 1 oder 3 markierte Sonderkammern verlangen genau diese Anzahl.',
  'game.chambers.rule4': 'Verbundfelder leuchten paarweise: Entweder tragen beide Felder ein Prisma oder keines von beiden.',
  'game.chambers.rule5': 'Steuerung: Tippe ein Feld zum Platzieren oder Entfernen eines Sternprismas. Halten oder Ziehen setzt ×-Markierungen; Rechtsklick (Desktop) schaltet × um. Z Zurück · R Neustart · H Tipp.',

  'game.trails.name': 'Pfade',
  'game.trails.tagline': 'Zeichne eine geschlossene Schleife, die jede Zahl zwischen Zickzack-Barrieren erfüllt.',
  'game.trails.tier1': 'Stufe 1 · 3×3 Zickzack',
  'game.trails.tier2': 'Stufe 2 · 4×4 Zickzack',
  'game.trails.tier3': 'Stufe 3 · 5×5 Zickzack',
  'game.trails.tier4': 'Stufe 4 · 6×6 Zickzack',
  'game.trails.rule1': 'Zeichne eine einzige geschlossene Schleife entlang der Rasterkanten ohne Kreuzungen oder Abzweigungen.',
  'game.trails.rule2': 'Jedes Zahlenfeld (1–3) muss auf genau so vielen seiner vier Seiten von der Schleife berührt werden.',
  'game.trails.rule3': 'Basalt-Sperrfelder versiegeln alle vier Seiten; Obsidian-Sperrkanten versiegeln eine einzelne Seite.',
  'game.trails.rule4': 'Eckleuchten (ab 4×4) sind leuchtende Pfosten an Kreuzungspunkten, durch die deine Schleife verlaufen muss.',
  'game.trails.rule5': 'Steuerung: Tippe eine Kante für einen Pfad, ziehe entlang der Kanten zum Zeichnen, halte oder klicke rechts für ×. Z Zurück · R Neustart · H Tipp.',
  'game.trails.genre': 'Rundweg-Logik · Slitherlink',
  'game.trails.summaryGoal': 'Zeichne eine einzige geschlossene Schleife, sodass jede Zahl die Pfadkanten um ihr Feld zählt.',
  'game.trails.summaryControls': 'Kante antippen für Pfad · Entlang der Kanten ziehen · Halten oder ziehen für ×-Markierungen.',
  'game.trails.summaryProgression': '100 Seed-Bretter im Zickzack von 3×3 bis 6×6 — erst mit Sperrfeldern und Barrieren, dann rein klassisch.',
  'game.trails.chip1': 'Zickzack-Kurve',
  'game.trails.chip2': 'Basalt-Sperrfelder',
  'game.trails.chip3': 'Obsidian-Barrieren',
  'game.trails.chip4': 'Eckleuchten',
  'game.trails.tip1': 'Null Kanten — ein 0-Hinweis (oder ein Sperrfeld) schließt alle vier Kanten aus, streiche sie ab.',
  'game.trails.tip2': 'Sackgassen — jeder Knoten braucht genau 0 oder 2 Pfade; eine Ecke mit nur einem freien Ausgang muss weiterführen.',
  'game.trails.tip3': 'Eck-Dreier — eine 3 neben einer 1 oder in einer Rasterecke erzwingt ihre beiden Außenkanten für die Schleife.',

  'game.steps.name': 'Schritte',
  'game.steps.tagline': 'Webe einen durchgehenden Pfad über jedes Feld mit exakt so vielen freien Schritten pro Zahl bis zum Ausgang.',
  'game.steps.tier1': 'Stufe 1 · Schmale Streifen',
  'game.steps.tier2': 'Stufe 2 · Räume & Wände',
  'game.steps.tier3': 'Stufe 3 · Richtungshallen',
  'game.steps.tier4': 'Stufe 4 · Meisterhöfe',
  'game.steps.rule1': 'Zeichne einen durchgehenden, kreuzungsfreien Pfad über alle begehbaren Felder bis durch das leuchtende Ausgangstor.',
  'game.steps.rule2': 'Gehe von jedem Zahlenfeld (1–7) über genau so viele leere Felder, bevor du die nächste Zahl oder den Ausgang erreichst.',
  'game.steps.rule3': 'Frühe Bretter markieren die Startzahl mit einem goldenen Start-Ring; später musst du den Anfang selbst herleiten.',
  'game.steps.rule4': 'Raumausschnitte & Basalt-Sperrblöcke verengen Gänge; Obsidian-Trennwände sperren Kanten; Messing-Richtungspfeile erzwingen die Austrittsrichtung.',
  'game.steps.rule5': 'Steuerung: Ziehe von oder zu einer Zahl, dem Ausgang oder einer offenen Pfadspitze zum Zeichnen oder Zurückziehen. Tippe eine Verbindung zum Umschalten; Rechtsklick (Desktop) setzt Kanten-Notizen. Z Zurück · R Neustart · H Tipp.',
  'game.steps.genre': 'Pfad-Logik · Schritt für Schritt',
  'game.steps.summaryGoal': 'Besuche jedes Feld in einem Pfad und lege je Zahl genau so viele leere Schritte bis zur nächsten Zahl oder zum Ausgang zurück.',
  'game.steps.summaryControls': 'Von/zu Zahl, Ausgang oder Spitze ziehen · Verbindung antippen · Live-Countdown & Restschritt-Rauten beachten.',
  'game.steps.summaryProgression': '100 Seed-Bretter von 2×6-Streifen bis zu 7×7-Innenhöfen mit Start-Markierung, Trennwänden und Richtungspfeilen.',
  'game.steps.chip1': 'Geformte Innenhöfe',
  'game.steps.chip2': 'Basalt-Sperrblöcke',
  'game.steps.chip3': 'Trennwände',
  'game.steps.chip4': 'Richtungspfeile',
  'game.steps.tip1': 'Vom Ausgang rückwärts denken — das Ausgangstor nutzt eine Seite; verfolge rückwärts, welche Zahl es exakt erreicht.',
  'game.steps.tip2': 'Erzwungene Ecken — jedes leere Feld braucht Eingang und Ausgang; eine Ecke mit nur zwei offenen Seiten ist sofort festgelegt.',
  'game.steps.tip3': 'Einbahn-Fluss & Taschen — Messing-Pfeile legen ihren Ausgangsschritt sofort fest und zeigen die Laufrichtung im Raum.',

  'menu.continueSub': 'Level {n} · {grid}',
  'menu.dailyTitle': 'Tagesrätsel',
  'menu.dailyOpen': 'Täglich · {date}',
  'menu.dailyDoneClean': 'Täglich ✓',
  'menu.dailyDoneHinted': 'Täglich • Tipp',
  'menu.installIos': 'Tippe in Safari auf Teilen → Zum Home-Bildschirm für Vollbild-Offline-Spiel.',
  'menu.installMac': 'Wähle in Safari Ablage → Zum Dock hinzufügen für den Desktop-App-Modus.',
  'menu.installCta': 'PWA installieren',

  'hud.level': 'Level {n}',
  'hud.daily': 'Täglich',
  'hud.progress': '{done}/{total} fertig',
  'hud.hintedPill': 'Mit Tipp',

  'alert.crossing': 'Brücken können sich hier nicht kreuzen',
  'alert.capacity': 'Station ist bereits voll',
  'alert.disconnected': 'Alle Stationen müssen ein Netzwerk bilden',
  'hint.added': 'Tipp: Markierte Brücke bauen',
  'hint.removed': 'Tipp: Rote Brücke entfernen',
  'hint.none': 'Noch kein Tipp verfügbar',

  'chambers.alert.touching': 'Prismen dürfen sich nicht berühren, auch nicht diagonal',
  'chambers.alert.rowFull': 'Zeile hat bereits 2 Prismen',
  'chambers.alert.colFull': 'Spalte hat bereits 2 Prismen',
  'chambers.alert.roomFull': 'Kammer-Anzahl ist bereits erreicht',
  'chambers.alert.locked': 'Feld ist gesperrt',
  'chambers.alert.linked': 'Verbund-Partnerfeld ist blockiert oder berührt ein Prisma',
  'chambers.hint.room': 'Tipp: Die Kammer-Vorgabe erzwingt dieses Sternprisma',
  'chambers.hint.remove': 'Tipp: Markiertes Konflikt-Prisma entfernen',
  'chambers.hint.line': 'Tipp: Zeilen- oder Spalten-Vorgabe erzwingt dieses Sternprisma',
  'chambers.hint.squeeze': 'Tipp: Übrige Felder erzwingen dieses Sternprisma',
  'chambers.hint.linked': 'Tipp: Verbundfelder erzwingen dieses Sternprismen-Paar',
  'chambers.hint.deduction': 'Tipp: Logik schließt jede andere Option aus',

  'trails.alert.blocked': 'Kante ist durch eine Barriere blockiert',
  'trails.alert.branch': 'Schleifenecken dürfen sich nicht dreifach verzweigen',
  'trails.alert.clueFull': 'Zielzahl dieses Feldes ist bereits erreicht',
  'trails.alert.splitLoop': 'Schleife zu früh geschlossen oder geteilt — es muss ein einziger Rundweg mit allen Hinweisen entstehen',
  'trails.alert.beaconMissed': 'Die Schleife muss durch jede Eckleuchte verlaufen',

  'steps.alert.blocked': 'Pfad ist durch eine Wand oder einen Monolithen blockiert',
  'steps.alert.branch': 'Der Pfad darf nicht verzweigen — Ausgang und markierter Start haben nur eine Verbindung',
  'steps.alert.wrongSteps': 'Anzahl leerer Schritte passt nicht zu dieser Zahl',
  'steps.alert.chevron': 'Der Pfad muss Richtungspfeile in Pfeilrichtung verlassen',
  'steps.alert.closedLoop': 'Der Pfad darf keine geschlossene Schleife bilden',
  'steps.alert.deadEnd': 'Keine Schritte mehr — keine Zahl und kein Ausgang angrenzend',
  'steps.alert.needAnchor': 'Starte Pfade von oder zu einer Zahl, dem Ausgang oder einer aktiven Spitze',

  'levels.title': 'Level',
  'levels.legend': '✓ Ohne Tipp (Rangliste) · • Mit Tipp (Nächstes frei)',
  'levels.endlessTitle': 'Endlosfolge (101+)',

  'rules.title': 'Spielregeln',

  'complete.badgeClean': '✓ OHNE TIPP GELÖST',
  'complete.badgeHinted': '• MIT TIPP GELÖST',
  'complete.title': 'Rätsel gelöst',
  'complete.cleanNote': 'Zählt für die Rangliste ohne Tipps.',
  'complete.hintedNote': 'Nächstes Level freigeschaltet! Da Tipps genutzt wurden, zählt dieser Lauf nicht für die Rangliste — jederzeit ohne Tipps wiederholbar.',

  'update.title': 'Update bereit',
  'update.sub': 'Tippen für neue Version',
  'update.cta': 'Aktualisieren',

  'settings.title': 'Einstellungen',
  'settings.theme': 'Materialpalette',
  'settings.audio': 'Ton',
  'settings.music': 'Ambient-Musik',
  'settings.haptics': 'Haptik',
  'settings.battery': 'Stromsparmodus (ruhige Szenen)',
  'settings.audioNote': 'Ausgeschalteter Ton unterbricht Spotify, Podcasts oder andere Apps nie.',
  'settings.batteryNote': 'Der Stromsparmodus pausiert Umgebungsbewegungen und begrenzt die Auflösung für echte 0-FPS im Leerlauf.',
  'settings.autoCrossout': 'Ungültige Felder automatisch markieren',
  'settings.solarAuto': '24h-Sonnenzeit synchronisieren',
  'settings.solarHour': 'Sonnenzeit ({hour}:00)',
  'settings.language': 'Sprache',

  'profile.title': 'Geräte-Sync',
  'profile.name': 'Anzeigename',
  'profile.syncDesc': 'Erzeuge einen Einmalcode für ein anderes Gerät oder gib den Code deines anderen Geräts ein.',
  'profile.genCode': 'Sync-Code erzeugen',
  'profile.redeemPlaceholder': 'LH-XXXX-XX',
  'profile.redeemCta': 'Gerät verbinden',
  'profile.syncOffline': 'Offline- / Demo-Modus',

  'menu.kicker': 'Architektonische Logiksammlung',
  'menu.promise1': 'Eindeutiger Lösungsweg',
  'menu.promise2': '100 kuratierte Seeds + Täglich',
  'menu.promise3': 'Rangliste ohne Tipps',
  'menu.welcomeNew': 'Wähle deinen Rätselnamen — lokal gespeichert und bereit für globale Ranglisten.',
  'menu.welcomeBack': 'Willkommen zurück, {name}. Mach weiter oder wechsle das Rätsel.',
  'menu.nameLabel': 'Rätsel-Identität',
  'menu.namePlaceholder': 'Anzeigename eingeben…',
  'menu.shuffleName': 'Zufallsname',
  'menu.editIdentity': 'Ändern',
  'menu.saveIdentity': 'Speichern',
  'menu.goalLabel': 'Ziel',
  'menu.controlsLabel': 'Steuerung',
  'menu.progressLabel': 'Fortschritt',
  'menu.progressCount': '{solved} / {total} gelöst · {tier}',
  'menu.collection': '{count} Rätsel',
  'menu.collectionAria': 'Rätselsammlung',
  'menu.swipeHint': 'Wischen zum Entdecken',
  'menu.nowPlaying': 'Aktiv',
  'menu.howItPlays': 'So funktioniert es',
  'menu.prevGame': 'Vorheriges Rätsel',
  'menu.nextGame': 'Nächstes Rätsel',

  'game.bridges.genre': 'Netzwerk-Logik · Hashi',
  'game.bridges.summaryGoal': 'Verbinde jede Insel zu einem einzigen Graphen passend zur Zielzahl jeder Insel.',
  'game.bridges.summaryControls': 'Korridor antippen oder zwischen Inseln ziehen zum Bauen, Verdoppeln oder Löschen.',
  'game.bridges.summaryProgression': '100 Seed-Bretter von 4×4-Inseln bis zu 3D-Überführungen.',
  'game.bridges.chip1': 'Einzel- & Doppelbrücken',
  'game.bridges.chip2': '3D-Überführungen',
  'game.bridges.chip3': 'Leuchtende Kanten',
  'game.bridges.chip4': 'Keine Kreuzungen',
  'game.bridges.tip1': 'Ecken- & Randsättigung — eine 4 in der Ecke oder 6 am Rand legt sofort Doppelbrücken zu allen offenen Nachbarn fest.',
  'game.bridges.tip2': 'Zusammenhalt wahren — zwei benachbarte 1er oder doppelte 2er dürfen keine isolierte Inselgruppe abspalten.',
  'game.bridges.tip3': 'Zielzahl-Ausschluss — sobald eine Insel ihre volle Zahl erreicht, schließen sich übrige Korridore und engen Nachbarn ein.',

  'game.chambers.genre': 'Gebiets-Logik · Sternkammer',
  'game.chambers.summaryGoal': 'Platziere Sternprismen nach Vorgabe in jeder Zeile, Spalte und Kammer ohne Berührung.',
  'game.chambers.summaryControls': 'Feld antippen für Prisma · Halten oder über Felder ziehen für ×-Markierungen.',
  'game.chambers.summaryProgression': '100 Seed-Kammern mit Basaltsäulen, 1/3-Kammern und Verbundfeldern.',
  'game.chambers.chip1': 'Keine Berührung',
  'game.chambers.chip2': 'Basaltsäulen',
  'game.chambers.chip3': '1- & 3-Kammern',
  'game.chambers.chip4': 'Verbundfelder',
  'game.chambers.tip1': 'Liniensättigung — eine fertige Kammer oder Zeile streicht übrige offene Felder aus und lässt die Randpunkte aufleuchten.',
  'game.chambers.tip2': '4er-Streifen-Zwang — eine 2-Prismen-Kammer auf einer geraden 4er-Reihe drängt Prismen in getrennte Felder.',
  'game.chambers.tip3': '1×2-Paarschatten — sind zwei Nachbarfelder in einer Kammer oder Linie erzwungen, scheiden alle gemeinsamen Nachbarn aus.',
  'game.chambers.tip4': '2×2-Blocklimit — jedes 2×2-Quadrat fasst höchstens 1 Prisma; drei ausgeschlossene Ecken legen das vierte Feld fest.',

  'rules.tipsTitle': 'Deduktions-Leitfaden',

  'leaderboard.title': 'Ranglisten',
  'leaderboard.tabProgress': 'Level-Fortschritt',
  'leaderboard.tabDaily': 'Tagesrätsel',
  'leaderboard.noteHintFree': 'Nur Level ohne Tipps zählen für die Rangliste.',
  'leaderboard.mockNote': 'Offline- / Demo-Modus aktiv. Verbinde Cloudflare D1 für globale Ranglisten.',
  'leaderboard.outbox': '{count} Abschluss/Abschlüsse warten auf Online-Synchronisierung.',
  'leaderboard.empty': 'Noch keine Abschlüsse ohne Tipps gespeichert.',
  'leaderboard.statProgress': '{count} ohne Tipp · Lv {max}',
  'leaderboard.statDaily': '{count} täglich ohne Tipp',

  'feedback.title': 'Feedback & Fehler',
  'feedback.catBug': 'Fehler',
  'feedback.catIdea': 'Idee',
  'feedback.catFeedback': 'Feedback',
  'feedback.placeholder': 'Sag uns, was gut lief oder was kaputt ist…',
  'feedback.sent': 'Danke! Für den GitHub-Issues-Sync vorgemerkt.',

  'unsupported.title': 'WebGPU erforderlich',
  'unsupported.body': 'Diese Raytracing-App benötigt einen WebGPU-fähigen Browser (iOS/macOS Safari 26+, Chrome oder Edge).',

  'theme.0': 'Juwelen-Atelier',
  'theme.1': 'Cyber-Arcade',
  'theme.2': 'Sonnenatelier',
  'theme.3': 'Kathedralenglas',
};

export const TRANSLATIONS: Record<AppLocale, Record<TranslationKey, string>> = {
  en: EN_TRANSLATIONS,
  de: DE_TRANSLATIONS,
};

let currentPref: LanguagePref = 'auto';

export function isLanguagePref(value: unknown): value is LanguagePref {
  return value === 'auto' || (typeof value === 'string' && value in TRANSLATIONS);
}

export function resolveLocale(pref: LanguagePref): AppLocale {
  if (pref !== 'auto' && pref in TRANSLATIONS) return pref;
  if (typeof navigator !== 'undefined') {
    const candidates =
      Array.isArray(navigator.languages) && navigator.languages.length > 0
        ? navigator.languages
        : [navigator.language || 'en'];
    for (const raw of candidates) {
      const lang = raw.toLowerCase().split(/[-_]/)[0];
      if (lang in TRANSLATIONS) return lang as AppLocale;
    }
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

/** Hydrates all `[data-i18n]` text nodes, `[data-i18n-aria]`, and `[data-i18n-placeholder]` attributes in the DOM. */
export function hydrateI18n(root: ParentNode = document): void {
  if (typeof document !== 'undefined' && root === document) {
    document.title = t('app.pageTitle');
  }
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
