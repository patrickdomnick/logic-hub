import type { AudioEventCounters } from '../wasmBridge';

const SOLAR_SCALE_SEMITONES = [0, 2, 4, 7, 9, 12, 14, 16, 19, 21, 24, 26];
const SILENT_WAV_DATA_URI =
  'data:audio/wav;base64,UklGRigAAABXQVZFZm10IBIAAAABAAEARKwAAIhYAQACABAAAABkYXRhAgAAAAEA';

interface NavigatorWithAudioSession extends Navigator {
  audioSession?: {
    type: 'auto' | 'playback' | 'transient' | 'transient-solo' | 'ambient' | 'play-and-record';
  };
}

function configureIosAudioSession(): void {
  try {
    const nav = navigator as NavigatorWithAudioSession;
    if (nav.audioSession && nav.audioSession.type !== 'playback') {
      nav.audioSession.type = 'playback';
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
  notesScheduled: number;
  state: string;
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
 * Zero-asset procedural Web Audio soundscape & haptics controller.
 * Self-heals iOS WebKit `'interrupted'` AudioContexts and frozen `currentTime`.
 */
export class Soundscape {
  private ctx: AudioContext | null = null;
  private masterGain: GainNode | null = null;
  private muted = false;
  private initialized = false;
  private notesScheduled = 0;
  private lastCounters: AudioEventCounters | null = null;
  private lastCheckedTime = -1;
  private frozenTicks = 0;
  private routeAudioEl: HTMLAudioElement | null = null;

  constructor(muted: boolean) {
    this.muted = muted;
  }

  setMuted(muted: boolean): void {
    this.muted = muted;
    if (this.masterGain && this.ctx) {
      this.masterGain.gain.setTargetAtTime(muted ? 0 : 0.35, this.ctx.currentTime, 0.03);
    }
  }

  setVisibilityHidden(hidden: boolean): void {
    if (!this.ctx) return;
    if (hidden) {
      if (this.ctx.state === 'running') {
        void this.ctx.suspend().catch(() => undefined);
      }
    } else if (!this.muted) {
      void this.ctx.resume().catch(() => undefined);
    }
  }

  unlock(): void {
    configureIosAudioSession();
    if (!this.ctx) {
      const AudioCtx = window.AudioContext || (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext;
      if (!AudioCtx) return;
      this.ctx = new AudioCtx();
      this.masterGain = this.ctx.createGain();
      this.masterGain.gain.value = this.muted ? 0 : 0.35;
      this.masterGain.connect(this.ctx.destination);
      this.initialized = true;
    }

    if (this.ctx.state === 'suspended' || (this.ctx.state as string) === 'interrupted') {
      void this.ctx.resume().catch(() => undefined);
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

  private playTone(freqHz: number, durSec: number, type: OscillatorType, gainAmt: number, delaySec = 0): void {
    if (this.muted || !this.ctx || !this.masterGain) return;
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
    env.connect(this.masterGain);
    osc.start(t0);
    osc.stop(t0 + durSec + 0.02);
    this.notesScheduled++;
  }

  resetSyncBaseline(counters: AudioEventCounters): void {
    this.lastCounters = { ...counters };
  }

  syncEvents(counters: AudioEventCounters, progressDone: number, hapticsEnabled: boolean): void {
    if (!this.lastCounters) {
      this.lastCounters = { ...counters };
      return;
    }

    const deg = SOLAR_SCALE_SEMITONES[progressDone % SOLAR_SCALE_SEMITONES.length];
    if (counters.primarySeq > this.lastCounters.primarySeq) {
      const rootHz = midiToHz(60 + deg);
      this.playTone(rootHz, 0.15, 'triangle', 0.22);
      this.playTone(rootHz * 2, 0.09, 'sine', 0.06, 0.008);
      vibratePattern(hapticsEnabled, 10);
    }
    if (counters.secondarySeq > this.lastCounters.secondarySeq) {
      const baseHz = midiToHz(67 + deg);
      this.playTone(baseHz, 0.17, 'triangle', 0.21);
      this.playTone(midiToHz(74 + deg), 0.14, 'sine', 0.09, 0.018);
      vibratePattern(hapticsEnabled, [8, 22, 8]);
    }
    if (counters.removeSeq > this.lastCounters.removeSeq) {
      this.playTone(midiToHz(55), 0.10, 'sine', 0.16);
      vibratePattern(hapticsEnabled, 6);
    }
    if (counters.satisfySeq > this.lastCounters.satisfySeq) {
      const rootMidi = 72 + (progressDone % 5);
      this.playTone(midiToHz(rootMidi), 0.24, 'sine', 0.18, 0.015);
      this.playTone(midiToHz(rootMidi + 7), 0.26, 'sine', 0.11, 0.055);
      this.playTone(midiToHz(rootMidi + 12), 0.28, 'sine', 0.08, 0.095);
    }
    if (counters.blockedSeq > this.lastCounters.blockedSeq) {
      this.playTone(midiToHz(43), 0.14, 'triangle', 0.22);
      vibratePattern(hapticsEnabled, [14, 24, 14]);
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
    return {
      initialized: this.initialized,
      muted: this.muted,
      notesScheduled: this.notesScheduled,
      state: this.ctx?.state ?? 'uninitialized',
    };
  }
}
