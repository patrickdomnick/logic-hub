/**
 * Generative ambient score: a slow evolving pentatonic pad, a soft root drone,
 * and sparse glassy chimes. Zero assets, a handful of oscillators at a time.
 *
 * The mood (per-game key, board progress, solar twilight, victory) shapes
 * filter brightness, chime density and register so the music quietly mirrors
 * the board without ever demanding attention.
 */

export interface AmbientMood {
  gameId: string;
  /** 0..1 share of the board already satisfied. */
  progress: number;
  /** 0 = day, 1 = night. */
  twilight: number;
  /** true while the board is solved (victory glow). */
  solved: boolean;
}

interface GameKey {
  root: number; // MIDI root of the pad
  scale: readonly number[]; // semitone offsets
  chords: readonly (readonly number[])[]; // scale-degree triads
}

const MAJOR_PENTA = [0, 2, 4, 7, 9];
const MINOR_PENTA = [0, 3, 5, 7, 10];

const GAME_KEYS: Record<string, GameKey> = {
  // Bridges: open, airy D major pentatonic
  bridges: { root: 50, scale: MAJOR_PENTA, chords: [[0, 2, 4], [1, 3, 5], [3, 5, 7], [2, 4, 6]] },
  // Chambers: crystalline A minor pentatonic
  chambers: { root: 45, scale: MINOR_PENTA, chords: [[0, 2, 4], [1, 3, 5], [4, 6, 8], [2, 4, 7]] },
  // Trails: warm F major pentatonic
  trails: { root: 53, scale: MAJOR_PENTA, chords: [[0, 2, 4], [3, 5, 7], [1, 3, 6], [2, 4, 5]] },
  // Steps: calm, architectural G major pentatonic
  steps: { root: 55, scale: MAJOR_PENTA, chords: [[0, 2, 4], [2, 4, 6], [1, 3, 5], [3, 5, 7]] },
};

const LOOKAHEAD_SEC = 1.2;
const TICK_MS = 400;

function midiToHz(midi: number): number {
  return 440 * Math.pow(2, (midi - 69) / 12);
}

function degreeToMidi(key: GameKey, degree: number): number {
  const len = key.scale.length;
  const oct = Math.floor(degree / len);
  const idx = ((degree % len) + len) % len;
  return key.root + oct * 12 + key.scale[idx];
}

export class AmbientMusic {
  private readonly ctx: AudioContext;
  private readonly out: GainNode;
  private readonly filter: BiquadFilterNode;
  private readonly delay: DelayNode;
  private readonly feedback: GainNode;
  private timer: number | null = null;
  private nextChordAt = 0;
  private nextChimeAt = 0;
  private chordIdx = 0;
  private mood: AmbientMood = { gameId: 'bridges', progress: 0, twilight: 0, solved: false };
  private running = false;
  notesScheduled = 0;

  constructor(ctx: AudioContext, destination: AudioNode) {
    this.ctx = ctx;
    this.out = ctx.createGain();
    this.out.gain.value = 0;
    this.filter = ctx.createBiquadFilter();
    this.filter.type = 'lowpass';
    this.filter.frequency.value = 1400;
    this.filter.Q.value = 0.4;

    // Gentle feedback echo for space (dry + wet into out)
    this.delay = ctx.createDelay(2.0);
    this.delay.delayTime.value = 0.62;
    this.feedback = ctx.createGain();
    this.feedback.gain.value = 0.32;
    const wet = ctx.createGain();
    wet.gain.value = 0.34;

    this.filter.connect(this.out);
    this.filter.connect(this.delay);
    this.delay.connect(this.feedback);
    this.feedback.connect(this.delay);
    this.delay.connect(wet);
    wet.connect(this.out);
    this.out.connect(destination);
  }

  setMood(mood: AmbientMood): void {
    const keyChanged = mood.gameId !== this.mood.gameId;
    this.mood = mood;
    const now = this.ctx.currentTime;
    // Brighter by day and as the board comes together; darker and softer at night.
    const cutoff = 950 + (1 - mood.twilight) * 900 + mood.progress * 700 + (mood.solved ? 900 : 0);
    this.filter.frequency.setTargetAtTime(cutoff, now, 1.5);
    if (keyChanged && this.running) {
      // Glide into the new game's key on the next beat
      this.nextChordAt = Math.min(this.nextChordAt, now + 0.4);
      this.chordIdx = 0;
    }
  }

  start(): void {
    if (this.running) return;
    this.running = true;
    const now = this.ctx.currentTime;
    this.out.gain.cancelScheduledValues(now);
    this.out.gain.setValueAtTime(Math.max(0.0001, this.out.gain.value), now);
    this.out.gain.linearRampToValueAtTime(1, now + 3.5);
    this.nextChordAt = Math.max(this.nextChordAt, now + 0.1);
    this.nextChimeAt = Math.max(this.nextChimeAt, now + 2.5);
    this.tick();
    this.timer = window.setInterval(() => this.tick(), TICK_MS);
  }

  stop(): void {
    if (!this.running) return;
    this.running = false;
    if (this.timer !== null) {
      window.clearInterval(this.timer);
      this.timer = null;
    }
    const now = this.ctx.currentTime;
    this.out.gain.cancelScheduledValues(now);
    this.out.gain.setValueAtTime(this.out.gain.value, now);
    this.out.gain.linearRampToValueAtTime(0, now + 0.6);
  }

  isRunning(): boolean {
    return this.running;
  }

  private key(): GameKey {
    return GAME_KEYS[this.mood.gameId] ?? GAME_KEYS.bridges;
  }

  private tick(): void {
    if (!this.running || this.ctx.state !== 'running') return;
    const horizon = this.ctx.currentTime + LOOKAHEAD_SEC;
    while (this.nextChordAt < horizon) {
      const dur = 9 + Math.random() * 4;
      this.scheduleChord(this.nextChordAt, dur);
      this.nextChordAt += dur * 0.72; // overlapping crossfade
    }
    while (this.nextChimeAt < horizon) {
      this.scheduleChime(this.nextChimeAt);
      // Busier boards → a little more sparkle; solved → most lively
      const density = 0.35 + this.mood.progress * 0.65 + (this.mood.solved ? 0.8 : 0);
      this.nextChimeAt += (2.2 + Math.random() * 4.2) / density;
    }
  }

  private voice(freq: number, t0: number, dur: number, peak: number, type: OscillatorType, attack: number, detune = 0): void {
    const osc = this.ctx.createOscillator();
    const env = this.ctx.createGain();
    osc.type = type;
    osc.frequency.setValueAtTime(freq, t0);
    osc.detune.setValueAtTime(detune, t0);
    env.gain.setValueAtTime(0.0001, t0);
    env.gain.linearRampToValueAtTime(peak, t0 + attack);
    env.gain.setTargetAtTime(0.0001, t0 + Math.max(attack, dur - attack), attack * 0.45);
    osc.connect(env);
    env.connect(this.filter);
    osc.start(t0);
    osc.stop(t0 + dur + attack * 2);
    this.notesScheduled++;
  }

  private scheduleChord(t0: number, dur: number): void {
    const key = this.key();
    // Random walk through the progression, favoring the tonic
    this.chordIdx = Math.random() < 0.35 ? 0 : (this.chordIdx + 1 + Math.floor(Math.random() * 2)) % key.chords.length;
    const chord = key.chords[this.chordIdx];
    const nightDrop = this.mood.twilight > 0.6 ? -12 : 0;
    const attack = 3.2;
    chord.forEach((deg, i) => {
      const midi = degreeToMidi(key, deg) + 12 + nightDrop;
      const amp = 0.030 - i * 0.004;
      this.voice(midiToHz(midi), t0 + i * 0.35, dur, amp, 'sine', attack, -5);
      this.voice(midiToHz(midi), t0 + i * 0.35, dur, amp * 0.55, 'triangle', attack, 6);
    });
    // Soft root drone an octave below
    this.voice(midiToHz(degreeToMidi(key, chord[0]) - 12 + nightDrop), t0, dur, 0.026, 'sine', attack * 1.2);
  }

  private scheduleChime(t0: number): void {
    const key = this.key();
    const register = this.mood.progress > 0.66 || this.mood.solved ? 3 : 2;
    const deg = register * key.scale.length + Math.floor(Math.random() * (key.scale.length + 2));
    const hz = midiToHz(degreeToMidi(key, deg));
    const osc = this.ctx.createOscillator();
    const env = this.ctx.createGain();
    osc.type = 'sine';
    osc.frequency.setValueAtTime(hz, t0);
    env.gain.setValueAtTime(0.0001, t0);
    env.gain.exponentialRampToValueAtTime(0.022, t0 + 0.02);
    env.gain.exponentialRampToValueAtTime(0.0001, t0 + 2.6);
    osc.connect(env);
    env.connect(this.filter);
    osc.start(t0);
    osc.stop(t0 + 2.7);
    this.notesScheduled++;
  }
}
