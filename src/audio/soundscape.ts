import type { AudioEventCounters } from '../wasmBridge';
import { AmbientMusic, type AmbientMood } from './ambientMusic';

const SOLAR_SCALE_SEMITONES = [0, 2, 4, 7, 9, 12, 14, 16, 19, 21, 24, 26];
const SILENT_WAV_DATA_URI =
  'data:audio/wav;base64,UklGRigAAABXQVZFZm10IBIAAAABAAEARKwAAIhYAQACABAAAABkYXRhAgAAAAEA';
const MASTER_GAIN = 0.35;
const MAX_ORB_TICKS_PER_SEC = 7;

interface NavigatorWithAudioSession extends Navigator {
  audioSession?: {
    type: 'auto' | 'playback' | 'transient' | 'transient-solo' | 'ambient' | 'play-and-record';
  };
}

type IosSessionType = 'playback' | 'ambient';

/**
 * iOS Safari 17+ `navigator.audioSession`:
 * - `'playback'` while sound is on, so SFX & music play even with the silent switch.
 * - `'ambient'` while muted, so we never interrupt Spotify, podcasts or other apps.
 */
function setIosAudioSession(type: IosSessionType): void {
  try {
    const nav = navigator as NavigatorWithAudioSession;
    if (nav.audioSession && nav.audioSession.type !== type) {
      nav.audioSession.type = type;
    }
  } catch {
    // Unsupported browser
  }
}

function midiToHz(midi: number): number {
  return 440 * Math.pow(2, (midi - 69) / 12);
}

export interface AudioDiagnostics {
  initialized: boolean;
  muted: boolean;
  musicEnabled: boolean;
  musicPlaying: boolean;
  notesScheduled: number;
  state: string;
  sessionType: string;
}

export function vibratePattern(enabled: boolean, pattern: number | number[]): void {
  if (!enabled) return;
  try {
    if (typeof navigator !== 'undefined' && typeof navigator.vibrate === 'function') {
      navigator.vibrate(pattern);
    }
  } catch {
    // Unsupported browser
  }
}

/**
 * Zero-asset procedural Web Audio soundscape, ambient score & haptics controller.
 * Self-heals iOS WebKit `'interrupted'` AudioContexts and frozen `currentTime`.
 * Muting fully releases audio (context closed + `'ambient'` session), so other
 * apps' audio keeps playing untouched.
 */
export class Soundscape {
  private ctx: AudioContext | null = null;
  private masterGain: GainNode | null = null;
  private sfxBus: GainNode | null = null;
  private music: AmbientMusic | null = null;
  private muted = false;
  private musicEnabled = true;
  private hidden = false;
  private initialized = false;
  private notesScheduled = 0;
  private lastCounters: AudioEventCounters | null = null;
  private lastCheckedTime = -1;
  private frozenTicks = 0;
  private routeAudioEl: HTMLAudioElement | null = null;
  private mood: AmbientMood = { gameId: 'bridges', progress: 0, twilight: 0, solved: false };
  private orbWindowStart = 0;
  private orbWindowCount = 0;

  constructor(muted: boolean, musicEnabled = true) {
    this.muted = muted;
    this.musicEnabled = musicEnabled;
    if (muted) setIosAudioSession('ambient');
  }

  setMuted(muted: boolean): void {
    this.muted = muted;
    if (muted) {
      this.releaseAudio();
    } else {
      this.unlock();
    }
  }

  setMusicEnabled(enabled: boolean): void {
    this.musicEnabled = enabled;
    this.syncMusic();
  }

  setMood(mood: AmbientMood): void {
    this.mood = mood;
    this.music?.setMood(mood);
  }

  /** Fade out, close the context and hand the iOS audio session back to other apps. */
  private releaseAudio(): void {
    setIosAudioSession('ambient');
    this.music?.stop();
    if (this.routeAudioEl) {
      try {
        this.routeAudioEl.pause();
      } catch {
        // ignore
      }
    }
    const ctx = this.ctx;
    const gain = this.masterGain;
    this.ctx = null;
    this.masterGain = null;
    this.sfxBus = null;
    this.music = null;
    if (ctx && gain) {
      try {
        gain.gain.setTargetAtTime(0, ctx.currentTime, 0.03);
      } catch {
        // ignore
      }
      window.setTimeout(() => {
        void ctx.close().catch(() => undefined);
      }, 160);
    }
  }

  private syncMusic(): void {
    if (!this.music || !this.ctx) return;
    const shouldPlay = this.musicEnabled && !this.muted && !this.hidden && this.ctx.state === 'running';
    if (shouldPlay && !this.music.isRunning()) this.music.start();
    else if (!shouldPlay && this.music.isRunning()) this.music.stop();
  }

  setVisibilityHidden(hidden: boolean): void {
    this.hidden = hidden;
    if (!this.ctx) return;
    if (hidden) {
      this.music?.stop();
      if (this.ctx.state === 'running') {
        void this.ctx.suspend().catch(() => undefined);
      }
    } else if (!this.muted) {
      void this.ctx
        .resume()
        .then(() => this.syncMusic())
        .catch(() => undefined);
    }
  }

  unlock(): void {
    if (this.muted) {
      // Never grab the audio session while muted: Spotify & co. keep playing.
      setIosAudioSession('ambient');
      return;
    }
    setIosAudioSession('playback');
    if (!this.ctx) {
      const AudioCtx =
        window.AudioContext || (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext;
      if (!AudioCtx) return;
      this.ctx = new AudioCtx();
      this.masterGain = this.ctx.createGain();
      this.masterGain.gain.value = MASTER_GAIN;
      this.masterGain.connect(this.ctx.destination);
      this.sfxBus = this.ctx.createGain();
      this.sfxBus.connect(this.masterGain);
      this.music = new AmbientMusic(this.ctx, this.masterGain);
      this.music.setMood(this.mood);
      this.initialized = true;
    }

    if (this.ctx.state === 'suspended' || (this.ctx.state as string) === 'interrupted') {
      void this.ctx
        .resume()
        .then(() => this.syncMusic())
        .catch(() => undefined);
    } else {
      this.syncMusic();
    }

    if (!this.routeAudioEl && typeof Audio !== 'undefined') {
      try {
        this.routeAudioEl = new Audio(SILENT_WAV_DATA_URI);
        this.routeAudioEl.setAttribute('playsinline', 'true');
      } catch {
        this.routeAudioEl = null;
      }
    }
    if (this.routeAudioEl) {
      void this.routeAudioEl.play().catch(() => undefined);
    }
  }

  /**
   * Soft marimba "plink" when a Bridges courier orb reaches a station.
   * Rate-limited so busy networks hum instead of clatter.
   */
  playOrbTick(degree: number, pan: number, intensity = 1): void {
    if (this.muted || !this.ctx || !this.sfxBus || this.ctx.state !== 'running') return;
    const nowMs = performance.now();
    if (nowMs - this.orbWindowStart > 1000) {
      this.orbWindowStart = nowMs;
      this.orbWindowCount = 0;
    }
    if (this.orbWindowCount >= MAX_ORB_TICKS_PER_SEC) return;
    this.orbWindowCount++;

    const n = SOLAR_SCALE_SEMITONES.length;
    const semis = SOLAR_SCALE_SEMITONES[((degree % n) + n) % n];
    const t0 = this.ctx.currentTime + 0.005;
    const osc = this.ctx.createOscillator();
    const env = this.ctx.createGain();
    osc.type = 'sine';
    osc.frequency.setValueAtTime(midiToHz(74 + semis), t0);
    env.gain.setValueAtTime(0.0001, t0);
    env.gain.exponentialRampToValueAtTime(0.05 * Math.max(0.2, Math.min(1, intensity)), t0 + 0.006);
    env.gain.exponentialRampToValueAtTime(0.0001, t0 + 0.32);
    osc.connect(env);
    let tail: AudioNode = env;
    if (typeof this.ctx.createStereoPanner === 'function') {
      const panner = this.ctx.createStereoPanner();
      panner.pan.setValueAtTime(Math.max(-0.8, Math.min(0.8, pan)), t0);
      env.connect(panner);
      tail = panner;
    }
    tail.connect(this.sfxBus);
    osc.start(t0);
    osc.stop(t0 + 0.36);
    this.notesScheduled++;
  }

  private playTone(freqHz: number, durSec: number, type: OscillatorType, gainAmt: number, delaySec = 0): void {
    if (this.muted || !this.ctx || !this.sfxBus) return;
    const now = this.ctx.currentTime;
    if (this.lastCheckedTime === now) {
      this.frozenTicks++;
      if (this.frozenTicks > 4) {
        this.frozenTicks = 0;
        this.unlock();
      }
    } else {
      this.lastCheckedTime = now;
      this.frozenTicks = 0;
    }

    const t0 = now + delaySec;
    const osc = this.ctx.createOscillator();
    const env = this.ctx.createGain();
    osc.type = type;
    osc.frequency.setValueAtTime(freqHz, t0);

    env.gain.setValueAtTime(0.0001, t0);
    env.gain.exponentialRampToValueAtTime(Math.max(0.001, gainAmt), t0 + 0.012);
    env.gain.exponentialRampToValueAtTime(0.0001, t0 + durSec);

    osc.connect(env);
    env.connect(this.sfxBus);
    osc.start(t0);
    osc.stop(t0 + durSec + 0.02);
    this.notesScheduled++;
  }

  resetSyncBaseline(counters: AudioEventCounters): void {
    this.lastCounters = { ...counters };
  }

  syncEvents(counters: AudioEventCounters, progressDone: number, hapticsEnabled: boolean, stepCue = 0): void {
    if (!this.lastCounters) {
      this.lastCounters = { ...counters };
      return;
    }

    // Fixed, invariant pitch per remaining tiles left on the current node (Steps):
    // rem=6->D4(62), 5->E4(64), 4->G4(67), 3->A4(69), 2->B4(71), 1->D5(74), 0->G5(79)+fifth shimmer.
    // Every "N tiles left" ALWAYS plays the exact same note regardless of starting number or progress!
    const REM_LEFT_MIDI = [79, 74, 71, 69, 67, 64, 62];
    const EXIT_BACK_MIDI = [64, 67, 69, 71, 74, 76, 79];

    const deg = SOLAR_SCALE_SEMITONES[progressDone % SOLAR_SCALE_SEMITONES.length];
    if (counters.primarySeq > this.lastCounters.primarySeq) {
      if (stepCue >= 1 && stepCue <= 7) {
        const rem = stepCue - 1; // 0..6 tiles left
        const midi = REM_LEFT_MIDI[rem];
        const hz = midiToHz(midi);
        this.playTone(hz, 0.17, 'triangle', 0.25);
        this.playTone(hz * 2, 0.09, 'sine', 0.08, 0.008);
        if (rem === 0) {
          // 0 tiles left! Unmistakable resolving G5 + sparkling upper fifth shimmer (D6)
          this.playTone(midiToHz(midi + 7), 0.24, 'sine', 0.16, 0.028);
          vibratePattern(hapticsEnabled, [10, 18, 12]);
        } else {
          vibratePattern(hapticsEnabled, 9);
        }
      } else if (stepCue >= 11 && stepCue <= 17) {
        // Working backwards from Exit (1..7 empty steps back)
        const idx = Math.min(stepCue - 11, EXIT_BACK_MIDI.length - 1);
        const hz = midiToHz(EXIT_BACK_MIDI[idx]);
        this.playTone(hz, 0.16, 'sine', 0.22);
        this.playTone(hz * 2, 0.08, 'sine', 0.06, 0.01);
        vibratePattern(hapticsEnabled, 9);
      } else {
        const rootHz = midiToHz(60 + deg);
        this.playTone(rootHz, 0.15, 'triangle', 0.22);
        this.playTone(rootHz * 2, 0.09, 'sine', 0.06, 0.008);
        vibratePattern(hapticsEnabled, 10);
      }
    }
    if (counters.secondarySeq > this.lastCounters.secondarySeq) {
      const baseHz = midiToHz(67 + deg);
      this.playTone(baseHz, 0.17, 'triangle', 0.21);
      this.playTone(midiToHz(74 + deg), 0.14, 'sine', 0.09, 0.018);
      vibratePattern(hapticsEnabled, [8, 22, 8]);
    }
    if (counters.removeSeq > this.lastCounters.removeSeq) {
      if (stepCue >= 1 && stepCue <= 7) {
        // Retracting plays the exact note of the new remaining count (softer sine timbre)
        const rem = stepCue - 1;
        this.playTone(midiToHz(REM_LEFT_MIDI[rem]), 0.11, 'sine', 0.16);
      } else if (stepCue >= 11 && stepCue <= 17) {
        const idx = Math.min(stepCue - 11, EXIT_BACK_MIDI.length - 1);
        this.playTone(midiToHz(EXIT_BACK_MIDI[idx]), 0.11, 'sine', 0.15);
      } else {
        this.playTone(midiToHz(55), 0.10, 'sine', 0.16);
      }
      vibratePattern(hapticsEnabled, 6);
    }
    if (counters.satisfySeq > this.lastCounters.satisfySeq) {
      // Rich 4-note ascending kalimba/glass-harp bloom when completing a trail leg!
      const rootMidi = 67 + SOLAR_SCALE_SEMITONES[progressDone % 5];
      this.playTone(midiToHz(rootMidi), 0.26, 'triangle', 0.20, 0.008);
      this.playTone(midiToHz(rootMidi + 4), 0.28, 'sine', 0.16, 0.048);
      this.playTone(midiToHz(rootMidi + 7), 0.30, 'sine', 0.15, 0.092);
      this.playTone(midiToHz(rootMidi + 12), 0.38, 'sine', 0.13, 0.138);
      vibratePattern(hapticsEnabled, [12, 28, 18]);
    }
    if (counters.blockedSeq > this.lastCounters.blockedSeq) {
      // Phone-speaker-audible descending two-note muffled woodblock knock (clear without harshness)
      this.playTone(midiToHz(55), 0.11, 'triangle', 0.26, 0);
      this.playTone(midiToHz(61), 0.06, 'sine', 0.09, 0);
      this.playTone(midiToHz(49), 0.18, 'triangle', 0.28, 0.075);
      this.playTone(midiToHz(54), 0.09, 'sine', 0.08, 0.075);
      vibratePattern(hapticsEnabled, [18, 28, 22]);
    }
    if (counters.undoSeq > this.lastCounters.undoSeq) {
      this.playTone(midiToHz(53), 0.10, 'sine', 0.16);
      vibratePattern(hapticsEnabled, 6);
    }
    if (counters.hintSeq > this.lastCounters.hintSeq) {
      this.playTone(midiToHz(74), 0.22, 'sine', 0.19);
      this.playTone(midiToHz(79), 0.28, 'sine', 0.16, 0.07);
    }
    if (counters.victorySeq > this.lastCounters.victorySeq) {
      const chord = [60, 64, 67, 72, 76, 79];
      chord.forEach((m, idx) => {
        this.playTone(midiToHz(m), 0.56 + idx * 0.06, 'triangle', 0.20 * (1 - idx * 0.09), idx * 0.055);
        this.playTone(midiToHz(m + 12), 0.42, 'sine', 0.05, idx * 0.055 + 0.02);
      });
      vibratePattern(hapticsEnabled, [18, 40, 28]);
    }

    this.lastCounters = { ...counters };
  }

  getDiagnostics(): AudioDiagnostics {
    let sessionType = 'unsupported';
    try {
      sessionType = (navigator as NavigatorWithAudioSession).audioSession?.type ?? 'unsupported';
    } catch {
      // ignore
    }
    return {
      initialized: this.initialized,
      muted: this.muted,
      musicEnabled: this.musicEnabled,
      musicPlaying: this.music?.isRunning() ?? false,
      notesScheduled: this.notesScheduled + (this.music?.notesScheduled ?? 0),
      state: this.ctx?.state ?? (this.initialized ? 'released' : 'uninitialized'),
      sessionType,
    };
  }
}
