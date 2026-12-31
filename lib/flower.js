const GROW_TIME = 1.2; // seconds for the stem to rise
export const BLOOM_TIME = 2.6; // seconds until the flower is fully open

const RAMP = ' .:-=+*#%@';

// 256-color codes from dark to light.
const YELLOW_CENTER = [130, 172, 214, 220, 227];
export const PALETTES = {
  pink: { petal: [89, 125, 162, 198, 205, 212, 218], center: YELLOW_CENTER },
  red: { petal: [52, 88, 124, 160, 196, 203, 210], center: YELLOW_CENTER },
  yellow: { petal: [136, 172, 178, 214, 220, 226, 228], center: [52, 88, 94, 130, 136] },
  blue: { petal: [25, 26, 27, 33, 39, 75, 117], center: YELLOW_CENTER },
};
const GREENS = [22, 28, 34, 40, 76];

export const LABEL = 'HAPPY NEW YEAR 2027!1!1!!!!!1!1!!';
const LABEL_ROWS = 2; // a blank row, then the text
const GOLDS = [172, 214, 220, 227, 230];
const FLYING = 231; // white, to stand out against the petals

const POP_START = 1.1; // seconds: the petals are just starting to open
const POP_SPREAD = 0.3; // how much later the outer letters leave than the middle ones

/**
 * Draws the flower at t seconds: `height` lines of `width` characters, joined
 * by newlines. While it opens, the label pops up out of its center and lands
 * above it. It is deterministic.
 */
export function render({ width, height, color }, t) {
  const { cells, headX, headY } = flower(width, height - LABEL_ROWS, color, t);
  for (let i = 0; i < LABEL_ROWS; i++) cells.unshift(new Array(width).fill(null));
  addLabel(cells, headX, LABEL_ROWS + headY / 2, t);
  return cells.map(encode).join('\n');
}

function addLabel(cells, fromCol, fromRow, t) {
  const width = cells[0].length;
  const left = Math.floor((width - LABEL.length) / 2);
  const middle = (LABEL.length - 1) / 2;
  const flight = BLOOM_TIME - POP_START - POP_SPREAD;
  for (let i = 0; i < LABEL.length; i++) {
    const delay = POP_SPREAD * Math.abs(i - middle) / middle;
    const p = t >= BLOOM_TIME ? 1 : clamp((t - POP_START - delay) / flight);
    if (p === 0 || LABEL[i] === ' ') continue;
    const k = spring(p);
    const col = Math.max(0, Math.min(width - 1, Math.round(mix(fromCol, left + i, k))));
    const row = Math.max(0, Math.round(mix(fromRow, LABEL_ROWS - 1, k)));
    const shimmer = 0.5 + 0.5 * Math.sin(i * 0.5 - t * 4);
    cells[row][col] = [LABEL[i], p < 1 ? FLYING : pick(GOLDS, shimmer)];
  }
}

/** Turns a row of [character, color code] cells, null for blank, into text. */
function encode(row) {
  let line = '';
  let last = -1;
  for (const cell of row) {
    if (!cell) {
      line += ' ';
      continue;
    }
    if (cell[1] !== last) {
      last = cell[1];
      line += `\x1b[38;5;${last}m`;
    }
    line += cell[0];
  }
  return last === -1 ? line : line + '\x1b[0m';
}

/**
 * Draws the flower as rows of cells, and says where its center is.
 *
 * A terminal cell is about twice as tall as it is wide, so one unit here is one
 * column wide and each row is two units tall.
 */
function flower(width, height, color, t) {
  const palette = PALETTES[color];
  const w = width, h = height * 2;

  const grow = ease(t / GROW_TIME);
  const bloom = ease((t - GROW_TIME * 0.6) / (BLOOM_TIME - GROW_TIME * 0.6));
  // Sway starts at zero when the bloom ends, so the motion has no jump.
  const st = Math.max(0, t - BLOOM_TIME);
  const sway = Math.sin(st * 1.5);

  const full = Math.min(w * 0.42, h * 0.33);
  const R = full * bloom;
  const restY = full + 2;
  const headY = h - (h - restY) * grow;
  const bend = w * 0.06 * sway;
  const headX = w / 2 + bend;
  const rot = 0.15 * sway + 0.04 * Math.sin(st * 2.3);

  // The bend eases to zero at the ground, where the stem is upright.
  const stemX = (y) => {
    const k = (h - y) / (h - restY);
    return w / 2 + bend * k * k;
  };
  const stemHalf = Math.max(1, full * 0.05);

  const leafSize = full * 0.75 * ease((h - headY) / (h - restY) * 2 - 1);
  const leaves = [-1, 1].map((side, i) => {
    const y = h - (h - restY) * (0.22 + 0.13 * i);
    return { side, y, x: stemX(y), angle: 0.5 + 0.08 * Math.sin(st * 2 + i) };
  }).filter((l) => l.y >= headY);

  // Each shape returns [light, colors], or null where it doesn't cover the point.
  const shade = (x, y) => {
    const hit = head(x - headX, y - headY, R, rot, palette)
      ?? (y >= headY ? stem(x - stemX(y), stemHalf) : null);
    if (hit) return hit;
    for (const l of leaves) {
      const found = leaf((x - l.x) * l.side, l.y - y, leafSize, l.angle);
      if (found) return found;
    }
    return null;
  };

  const cells = [];
  for (let row = 0; row < height; row++) {
    const line = [];
    for (let col = 0; col < width; col++) {
      const hit = shade(col + 0.5, row * 2 + 1);
      if (!hit) {
        line.push(null);
        continue;
      }
      const light = clamp(hit[0]), colors = hit[1];
      // Skip the blank end of the ramp so shapes have no holes.
      line.push([RAMP[1 + Math.floor(light * (RAMP.length - 2) + 0.5)], pick(colors, light)]);
    }
    cells.push(line);
  }
  return { cells, headX, headY };
}

/** Shades a point relative to the flower's center. */
function head(dx, dy, R, rot, palette) {
  const r = Math.hypot(dx, dy);
  if (R < 1 || r > R) return null;
  const theta = Math.atan2(dy, dx) - rot;
  const disc = R * 0.24;
  if (r < disc) {
    const seeds = 0.5 + 0.5 * Math.sin(r * 2.4 + theta * 5);
    return [(1 - 0.5 * r / disc) * 0.6 + 0.4 * seeds, palette.center];
  }
  const front = petals(r, theta, R * 0.86);
  if (front !== null) return [front, palette.petal];
  const back = petals(r, theta + Math.PI / 8, R);
  if (back !== null) return [back * 0.5, palette.petal];
  return null;
}

/** Shades one ring of eight petals bounded by a polar rose. */
function petals(r, theta, R) {
  const across = Math.abs(Math.cos(4 * theta)); // 1 on a petal's midline, 0 between petals
  const edge = R * (0.42 + 0.58 * across ** 0.55);
  if (r > edge) return null;
  return (0.3 + 0.7 * r / R) * (0.35 + 0.65 * across) * (1 - 0.45 * (r / edge) ** 8);
}

function stem(dx, half) {
  return Math.abs(dx) > half ? null : [0.6 - 0.3 * dx / half, GREENS];
}

/** Shades a leaf that starts at the origin and points right and up. */
function leaf(dx, up, size, angle) {
  if (size < 1) return null;
  const sin = Math.sin(angle), cos = Math.cos(angle);
  const u = (dx * cos + up * sin) / size;
  const v = (up * cos - dx * sin) / size;
  if (u < 0 || u > 1) return null;
  if (Math.abs(v) > 0.2 * Math.sin(Math.PI * u ** 0.8)) return null;
  if (Math.abs(v) < 0.025) return [0.95, GREENS]; // midrib
  return [0.3 + 0.35 * u, GREENS];
}

function pick(colors, light) {
  return colors[Math.floor(light * (colors.length - 1) + 0.5)];
}

/** Goes from 0 to 1, shooting about 10% past the end before settling. */
function spring(p) {
  const q = p - 1;
  return 1 + 2.7 * q ** 3 + 1.7 * q ** 2;
}

function mix(from, to, p) {
  return from + (to - from) * p;
}

function clamp(v) {
  return Math.max(0, Math.min(1, v));
}

function ease(v) {
  v = clamp(v);
  return v * v * (3 - 2 * v);
}
