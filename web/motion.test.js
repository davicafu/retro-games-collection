// Checks of the browser's motion between game frames. Run: node --test web/motion.test.js
"use strict";

const test = require("node:test");
const assert = require("node:assert/strict");
const Motion = require("./motion.js");

// grid turns lines of text into a frame; colours maps a glyph to its colour.
function grid(lines, colours = {}) {
  const cols = Math.max(...lines.map((l) => Array.from(l).length));
  const text = lines.map((l) => Array.from(l).concat(Array(cols - Array.from(l).length).fill(" ")).join("")).join("\n");
  const colors = Array.from(text.replace(/\n/g, "")).map((c) => colours[c] || 0);
  return { frame: Motion.frame(text, colors, cols, lines.length), cols };
}

// drawn lists, at time now, every glyph a render would draw: [char, x, y].
function drawn(t, now) {
  const out = [];
  const f = t.frame;
  const cols = t.cols;
  for (let i = 0; i < f.chars.length; i++) {
    if (f.chars[i] !== " " && !t.pieces.has(i)) out.push([f.chars[i], i % cols, Math.floor(i / cols)]);
  }
  for (const a of [...t.ghosts, ...t.pieces.values()]) {
    const q = Motion.place(a, now);
    if (q.scale > 0) out.push([a.char, q.x, q.y, a.clip]);
  }
  return out;
}

function play(frames, at) {
  const t = Motion.track();
  frames.forEach(({ frame, cols }, k) => {
    t.cols = cols;
    t.update(frame, cols, at(k));
  });
  return t;
}

test("a mast two cells wide glides whole, both lines together", () => {
  const a = grid(["     ║║ ", "     ║║ "]);
  const b = grid(["    ║║  ", "    ║║  "]);
  const t = play([a, b], (k) => k * 100);
  const lines = drawn(t, 150).filter(([c]) => c === "║").map(([, x]) => x);
  assert.equal(lines.length, 4);
  // Half way there every line has moved the same distance: none stood still.
  for (const x of lines) assert.ok(x % 1 > 0.2 && x % 1 < 0.8, `line at ${x} did not move with the mast`);
});

test("identical dashes take the shift the others took, not the next dash", () => {
  const a = grid(["──  ──  ──  ──  "]);
  const b = grid([" ──  ──  ──  ──  ".slice(0, 16)]);
  const p = Motion.plan(a.frame, b.frame, a.cols);
  assert.ok(p.glides.length >= 3);
  for (const g of p.glides) assert.deepEqual([g.dx, g.dy], [1, 0]);
});

test("an object coming in behind a still border slides out from under it", () => {
  const border = (s) => s + "│";
  const frames = [
    grid([border("  ║║    "), border("  ║║    ")]),
    grid([border(" ║║     "), border(" ║║    ║")]),
  ];
  const p = Motion.plan(frames[0].frame, frames[1].frame, frames[0].cols, { x: -2, y: 0 });
  const coming = p.glides.find((g) => g.cells.includes(1 * 9 + 7));
  assert.ok(coming, "the new mast cell does not glide in");
  assert.deepEqual([coming.dx, coming.clip.x1], [-1, 8]);
});

test("a sprite changing pose as it steps glides whole", () => {
  const a = grid(["  [◉]    ", "  [◉]    "]);
  const b = grid(["   ]◉[   ", "   ]◉[   "]);
  const p = Motion.plan(a.frame, b.frame, a.cols);
  const cells = p.glides.flatMap((g) => g.cells.map((i) => [i, g.dx]));
  assert.equal(cells.length, 6);
  for (const [, dx] of cells) assert.equal(dx, 1);
});

test("a ball resting on a paddle of its colour moves with it", () => {
  const a = grid(["   ▄    ", "  ▀▀▀   "]);
  const b = grid(["    ▄   ", "   ▀▀▀  "]);
  const p = Motion.plan(a.frame, b.frame, a.cols);
  const moved = new Set(p.glides.flatMap((g) => g.cells));
  for (const i of [4, 8 + 3, 8 + 4, 8 + 5]) assert.ok(moved.has(i), `cell ${i} does not glide`);
});

test("a paddle tapped then held never leaves its tail behind", () => {
  const t = Motion.track();
  const row = (x) => grid([" ".repeat(x) + "▀▀▀▀▀" + " ".repeat(30 - x)]);
  let x = 10;
  t.update(row(x).frame, 35, 0);
  const steps = [500, ...Array.from({ length: 10 }, (_, k) => 650 + 33 * k)];
  let worst = 0;
  for (let now = 0; now < 1100; now += 1000 / 60) {
    while (steps.length && steps[0] <= now) {
      steps.shift();
      t.update(row(++x).frame, 35, now);
    }
    t.cols = 35;
    const xs = drawn(t, now).map(([, gx]) => gx).sort((a, b) => a - b);
    for (let k = 1; k < xs.length; k++) worst = Math.max(worst, xs[k] - xs[k - 1] - 1);
    t.settle(now);
  }
  assert.ok(worst < 0.01, `a gap of ${worst.toFixed(2)} cells opened in the paddle`);
});

test("a piece stepping at uneven gaps, once its pace is known, never stops between steps", () => {
  const t = Motion.track();
  const at = (x) => grid([" ".repeat(x) + "▓" + " ".repeat(40 - x)]);
  let x = 38;
  const steps = [];
  for (let k = 1; k < 20; k++) steps.push(Math.ceil((k * 165) / 50) * 50);
  t.update(at(x).frame, 41, 0);
  let last = null;
  let stalls = 0;
  for (let now = 0; now < steps[steps.length - 1]; now += 1000 / 60) {
    while (steps.length && steps[0] <= now) {
      steps.shift();
      t.update(at(--x).frame, 41, now);
    }
    t.cols = 41;
    const [[, gx]] = drawn(t, now);
    // The first four steps measure its pace.
    if (now > 900 && last !== null && gx === last) stalls++;
    last = gx;
    t.settle(now);
  }
  assert.equal(stalls, 0);
});

test("a snake turning grows at its head and shrinks at its tail", () => {
  const a = grid(["  ███   ", "        "]);
  const b = grid(["   ██   ", "    █   "]);
  const p = Motion.plan(a.frame, b.frame, a.cols);
  assert.equal(p.grows.length, 1);
  assert.equal(p.shrinks.length, 1);
});

test("a two-character cell grows out of the body whole", () => {
  // The head moves right a cell: both its characters slide out of the body.
  const a = grid(["██      ", "██████  "]);
  const b = grid(["        ", "████████"]);
  const p = Motion.plan(a.frame, b.frame, a.cols);
  const body = 8 + 5;
  assert.deepEqual(p.grows.filter((g) => g.at >= 8).map(({ at, from }) => [at, from]), [[14, body], [15, body]]);
  assert.equal(p.enters.length, 0);
});

test("a two-character cell shrinks into the body whole", () => {
  // The tail leaves a cell to the left: both its characters slide into the body.
  const a = grid(["████████", "        "]);
  const b = grid(["  ██████", "      ██"]);
  const p = Motion.plan(a.frame, b.frame, a.cols);
  assert.deepEqual(p.shrinks.map(({ at, to }) => [at, to]).sort((x, y) => x[0] - y[0]), [[0, 2], [1, 2]]);
  assert.equal(p.leaves.length, 0);
});

test("text changes in place", () => {
  const a = grid(["Score: 1  "]);
  const b = grid([" Score: 2 "]);
  const p = Motion.plan(a.frame, b.frame, a.cols);
  assert.equal(p.glides.length + p.moves.length + p.grows.length, 0);
});
