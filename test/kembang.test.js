import assert from 'node:assert/strict';
import { once } from 'node:events';
import { after, before, test } from 'node:test';
import { GET, HEAD } from '../api/kembang.js';
import { server } from '../dev.js';

const get = (query = '', init) => GET(new Request('http://localhost/api/kembang' + query, init));
const count = (text, part) => text.split(part).length - 1;

let base;
before(async () => {
  server.listen(0, '127.0.0.1');
  await once(server, 'listening');
  base = `http://127.0.0.1:${server.address().port}/api/kembang`;
});
after(() => {
  server.close();
  server.closeAllConnections();
});

test('a single frame is plain text without cursor codes', async () => {
  const res = get('?frames=1');
  assert.equal(res.status, 200);
  assert.equal(res.headers.get('content-type'), 'text/plain; charset=utf-8');
  assert.equal(res.headers.get('cache-control'), 'no-store');
  const body = await res.text();
  assert.equal(count(body, '\x1b[H'), 0);
  assert.equal(count(body, '\x1b[2J'), 0);
});

test('a stream ends after the requested frames', async () => {
  const body = await get('?frames=3&fps=24').text();
  assert.equal(count(body, '\x1b[H'), 3);
  assert.equal(count(body, '\x1b[2J'), 1);
});

test('frames are spaced over time', async () => {
  const start = performance.now();
  await get('?frames=11&fps=10').text();
  const seconds = (performance.now() - start) / 1000;
  assert.ok(seconds > 0.95 && seconds < 2.5, `took ${seconds}s`);
});

test('bad params get a 400 that never repeats the input', async () => {
  for (const q of [
    'w=39', 'w=121', 'h=19', 'h=51', 'fps=0', 'fps=25', 'frames=-1', 'frames=721', 'w=abc', 'w=',
    'w=1e2', 'w=0x50', 'w=80.5', 'w=99999999999999999999', 'color=green', 'color=', 'color=toString',
    'color=%1b[2J',
  ]) {
    const res = get('?' + q);
    assert.equal(res.status, 400, q);
    assert.ok(!(await res.text()).includes('\x1b'), q);
  }
});

test('HEAD answers without a body', () => assert.equal(HEAD().body, null));

test('an aborted request ends the stream', { timeout: 5000 }, async () => {
  const viewer = new AbortController();
  const reader = get('?fps=1', { signal: viewer.signal }).body.getReader();
  await reader.read();
  viewer.abort();
  while (!(await reader.read()).done);
});

test('works over HTTP, and a disconnect does no harm', { timeout: 10000 }, async () => {
  const viewer = new AbortController();
  const res = await fetch(base + '?fps=24', { signal: viewer.signal });
  await res.body.getReader().read();
  viewer.abort();
  assert.equal((await fetch(base + '?frames=2')).status, 200);
  assert.equal((await fetch(base, { method: 'POST' })).status, 405);
});

test('the default size fits a new 80x24 terminal window', async () => {
  const lines = (await get('?frames=2').text()).replace(/\x1b\[[0-9;]*m/g, '').split('\x1b[H')[1].split('\n');
  assert.ok(lines.length <= 24, `${lines.length} rows`);
  assert.ok(lines.every((l) => l.length <= 80));
});
