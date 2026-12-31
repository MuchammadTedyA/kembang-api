import { setTimeout as sleep } from 'node:timers/promises';
import { BLOOM_TIME, PALETTES, render } from '../lib/flower.js';

// These limits, and the ones in NUMBERS, protect the free Vercel quota.
const MAX_SECONDS = 30;

const CLEAR_SCREEN = '\x1b[2J';
const CURSOR_HOME = '\x1b[H';

const HEADERS = {
  'Content-Type': 'text/plain; charset=utf-8',
  'X-Content-Type-Options': 'nosniff',
  'Cache-Control': 'no-store',
};

const NUMBERS = {
  w: { min: 40, max: 120, fallback: 80 },
  h: { min: 20, max: 50, fallback: 24 }, // 80x24 fits a new terminal window on any system
  fps: { min: 1, max: 24, fallback: 15 },
  frames: { min: 0, max: 720, fallback: 0 },
};

export function GET(request) {
  const { error, w, h, fps, frames, color } = parse(new URL(request.url).searchParams);
  if (error) return new Response(error + '\n', { status: 400, headers: HEADERS });

  const options = { width: w, height: h, color };
  if (frames === 1) {
    return new Response(render(options, BLOOM_TIME) + '\n', { headers: HEADERS });
  }
  const limit = MAX_SECONDS * fps;
  const total = frames === 0 ? limit : Math.min(frames, limit);
  return new Response(animate(options, fps, total, request.signal), { headers: HEADERS });
}

export function HEAD() {
  return new Response(null, { headers: HEADERS });
}

function animate(options, fps, total, signal) {
  const encoder = new TextEncoder();
  const stop = new AbortController();
  const stopped = AbortSignal.any([signal, stop.signal]);
  const start = performance.now();
  let i = 0;
  return new ReadableStream({
    // Called only when the viewer can take more, so slow ones don't pile up frames.
    async pull(controller) {
      const wait = start + i * 1000 / fps - performance.now();
      const late = performance.now() - start > MAX_SECONDS * 1000;
      if (i < total && wait > 0) {
        try {
          await sleep(wait, undefined, { signal: stopped });
        } catch {
          // The viewer left: handled below.
        }
      }
      if (stop.signal.aborted) return; // already cancelled, nothing to close
      if (i >= total || late || signal.aborted) {
        controller.enqueue(encoder.encode('\n'));
        controller.close();
        return;
      }
      // No newline after the last row: it would scroll a terminal that is
      // exactly as tall as the flower.
      const prefix = i === 0 ? CLEAR_SCREEN + CURSOR_HOME : CURSOR_HOME;
      controller.enqueue(encoder.encode(prefix + render(options, i / fps)));
      i++;
    },
    cancel() {
      stop.abort();
    },
  });
}

// Never puts the raw input in an error, since the response goes straight to a
// terminal that would obey escape codes.
function parse(query) {
  const values = { color: query.get('color') ?? 'pink' };
  for (const [name, { min, max, fallback }] of Object.entries(NUMBERS)) {
    const raw = query.get(name);
    const n = raw === null ? fallback : /^-?\d+$/.test(raw) ? Number(raw) : NaN;
    if (!(n >= min && n <= max)) {
      return { error: `${name} must be a whole number from ${min} to ${max}` };
    }
    values[name] = n;
  }
  if (!Object.hasOwn(PALETTES, values.color)) {
    return { error: 'color must be pink, red, yellow or blue' };
  }
  return values;
}
