import assert from 'node:assert/strict';
import { test } from 'node:test';
import { BLOOM_TIME, LABEL, PALETTES, render } from '../lib/flower.js';

const plain = (s) => s.replace(/\x1b\[[0-9;]*m/g, '');
const SIZES = [[40, 20], [80, 40], [200, 80], [40, 80], [200, 20]];

test('every frame has the exact size', () => {
  for (const [width, height] of SIZES) {
    for (const t of [0, 0.5, 1.2, 1.4, 1.6, 1.8, 2, 2.2, 2.4, BLOOM_TIME, 7.3]) {
      for (const color of Object.keys(PALETTES)) {
        const lines = plain(render({ width, height, color }, t)).split('\n');
        assert.equal(lines.length, height);
        assert.ok(lines.every((l) => l.length === width), `${width}x${height} t=${t}`);
      }
    }
  }
});

test('the flower moves, is repeatable and is not blank', () => {
  const o = { width: 80, height: 40, color: 'pink' };
  assert.equal(render(o, 4), render(o, 4));
  assert.notEqual(render(o, 4), render(o, 4.5));
  assert.ok(plain(render(o, 4)).replace(/\s/g, '').length > 80 * 40 / 5);
});

test('the flower stays inside the frame while it sways', () => {
  for (const [width, height] of [[40, 20], [40, 80], [80, 40], [200, 80]]) {
    for (let t = BLOOM_TIME; t < BLOOM_TIME + 9; t += 0.1) {
      const lines = plain(render({ width, height, color: 'red' }, t)).split('\n');
      assert.equal(lines[0].trim(), '');
      assert.equal(lines[1].trim(), LABEL);
      assert.equal(lines[2].trim(), '', 'the flower must not touch the label');
      assert.ok(lines.every((l) => l[0] === ' ' && l.at(-1) === ' '), `${width}x${height} t=${t}`);
    }
  }
});

test('the label pops up while the flower is opening', () => {
  const o = { width: 80, height: 40, color: 'pink' };
  const letters = (t) => (plain(render(o, t)).match(/[A-Z0-9!]/g) ?? []).length;
  const top = (t) => plain(render(o, t)).split('\n')[1].trim();
  assert.equal(letters(1), 0);
  assert.ok(letters(1.5) > 3);
  assert.notEqual(top(1.5), LABEL);
  assert.equal(top(BLOOM_TIME), LABEL);
});
