/**
 * Ambient motion controller.
 *
 * Owns the shader-facing motion clock (`RenderUniforms.timeSec`) and intensity
 * (`RenderUniforms.motion`). Motion runs at a capped frame rate while the player
 * is around, eases out smoothly, and fully stops (true 0-FPS idle) when:
 *   - Battery Saver is on,
 *   - the OS asks for reduced motion,
 *   - the page is hidden, or
 *   - nobody has touched the board for a few minutes (drowsy sleep).
 */

/** Ambient frame cap while playing. */
export const AMBIENT_FPS = 30;
/** Lower cap while a sheet (Hub, Settings, …) covers the board behind a blur. */
export const AMBIENT_FPS_UNDER_SHEET = 15;
/** Drift back to a still, 0-FPS board after this long without input. */
export const AMBIENT_SLEEP_AFTER_MS = 4 * 60_000;
const EASE_SEC = 1.1;
/** Wrap the clock to keep f32 precision in shaders (multiple of every ambient period used). */
const CLOCK_WRAP_SEC = 3600;

export class AmbientMotion {
  clock = 0;
  level = 0;
  private enabledPref = true;
  private reducedMotion = false;
  private hidden = false;
  private lastInputMs = performance.now();
  private lastAmbientFrameMs = 0;

  constructor() {
    try {
      const mq = window.matchMedia('(prefers-reduced-motion: reduce)');
      this.reducedMotion = mq.matches;
      mq.addEventListener('change', (e) => {
        this.reducedMotion = e.matches;
      });
    } catch {
      // matchMedia unsupported
    }
  }

  setEnabled(enabled: boolean): void {
    this.enabledPref = enabled;
    if (!enabled) this.level = 0;
  }

  setHidden(hidden: boolean): void {
    this.hidden = hidden;
  }

  noteInput(nowMs = performance.now()): void {
    this.lastInputMs = nowMs;
  }

  /** Whether ambient motion should currently be running (before easing). */
  wantsMotion(nowMs = performance.now()): boolean {
    return this.enabledPref && !this.reducedMotion && !this.hidden && nowMs - this.lastInputMs < AMBIENT_SLEEP_AFTER_MS;
  }

  /** True while motion is visible or about to become visible: keep the rAF loop alive. */
  isActive(nowMs = performance.now()): boolean {
    return this.level > 0 || this.wantsMotion(nowMs);
  }

  /** Frame-rate cap for ambient-only frames (the sim is settled, nothing else changed). */
  shouldDrawAmbientFrame(nowMs: number, underSheet: boolean): boolean {
    const fps = underSheet ? AMBIENT_FPS_UNDER_SHEET : AMBIENT_FPS;
    if (nowMs - this.lastAmbientFrameMs < 1000 / fps - 2) return false;
    this.lastAmbientFrameMs = nowMs;
    return true;
  }

  /** Advance clock & eased intensity; returns the clock delta actually applied. */
  advance(dtSec: number, nowMs = performance.now()): number {
    const target = this.wantsMotion(nowMs) ? 1 : 0;
    const step = dtSec / EASE_SEC;
    this.level = target > this.level ? Math.min(target, this.level + step) : Math.max(target, this.level - step);
    if (this.level <= 0) return 0;
    this.clock = (this.clock + dtSec) % CLOCK_WRAP_SEC;
    return dtSec;
  }
}
