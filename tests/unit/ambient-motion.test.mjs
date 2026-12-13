import assert from 'node:assert/strict';
import test from 'node:test';
import { AmbientMotion } from '../../src/motion.ts';

test('tempo clock stays continuous when board progress jumps (no background reset on interaction)', () => {
  const m = new AmbientMotion();
  const now = performance.now();
  m.noteInput(now);
  for (let i = 0; i < 120; i++) m.advance(1 / 30, now);
  const before = m.tempoClock;
  const stepBefore = (() => {
    const t0 = m.tempoClock;
    m.advance(1 / 30, now);
    return m.tempoClock - t0;
  })();

  // Player solves most of the board in one tap, then the board is solved
  m.setBoardMood(0.9, true);
  const t0 = m.tempoClock;
  m.advance(1 / 30, now);
  const stepAfter = m.tempoClock - t0;

  assert.ok(m.tempoClock > before, 'tempo clock keeps advancing');
  // Speed may change, but only gradually: one frame later it is nowhere near the 4.6x target rate.
  assert.ok(stepAfter < stepBefore * 1.3, `tempo rate eased (before ${stepBefore}, after ${stepAfter})`);
  assert.ok(m.energy > 0 && m.energy < 0.1, 'energy eases instead of snapping');
});

test('battery saver stops motion and freezes both clocks', () => {
  const m = new AmbientMotion();
  const now = performance.now();
  m.noteInput(now);
  m.advance(0.5, now);
  m.setEnabled(false);
  const c = m.clock;
  const tc = m.tempoClock;
  assert.equal(m.advance(0.5, now), 0);
  assert.equal(m.level, 0);
  assert.equal(m.clock, c);
  assert.equal(m.tempoClock, tc);
  assert.equal(m.isActive(now), false);
});

test('ambient motion falls asleep after a long time without input', () => {
  const m = new AmbientMotion();
  const now = performance.now();
  m.noteInput(now);
  assert.equal(m.wantsMotion(now), true);
  assert.equal(m.wantsMotion(now + 5 * 60_000), false);
});
