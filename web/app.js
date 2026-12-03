"use strict";

// The page: style chooser, launcher and the canvas that draws the frames the
// Go games present. Styles live in style.css; this file only reads them.

const STYLE_KEY = "retro-games.style";
const STYLE_NAMES = { retro: "Retro", futuristic: "Cyberpunk", modern: "Modern" };
const LINE = 1.2; // cell height relative to the font size

const $ = (sel) => document.querySelector(sel);
const screens = { styles: $("#styles"), launcher: $("#launcher"), play: $("#play") };
const board = $("#board");
const glow = $("#glow");
const ctx = board.getContext("2d");
const glowCtx = glow.getContext("2d");
const status = $("#status");

let look = null; // what the current style draws with, read from CSS
let grid = null; // cols, rows and cell metrics of the running game
let running = null; // the catalog entry of the running game
const track = Motion.track(); // the frame on screen and its pieces on their way
let rafId = 0;
const calm = window.matchMedia("(prefers-reduced-motion: reduce)");
let playing = false;

// ─── Storage: best effort, the page works without it ───────────────────────

function loadStyle() {
  try { return localStorage.getItem(STYLE_KEY); } catch { return null; }
}

function saveStyle(style) {
  try { localStorage.setItem(STYLE_KEY, style); } catch { /* private mode */ }
}

// ─── Screens and styles ────────────────────────────────────────────────────

function show(name) {
  for (const [key, el] of Object.entries(screens)) el.hidden = key !== name;
  const first = screens[name].querySelector("button.last, button:not(:disabled)");
  if (first) first.focus();
}

function applyStyle(style) {
  document.documentElement.dataset.theme = style;
  $("#style-name").textContent = STYLE_NAMES[style];
  const css = getComputedStyle(document.documentElement);
  const v = (name) => css.getPropertyValue(name).trim();
  look = {
    palette: [0, 1, 2, 3, 4, 5, 6, 7].map((i) => v(`--c${i}`)),
    font: v("--font"),
    weight: v("--weight") || "normal",
    glow: parseFloat(v("--glow")) || 0,
    tile: v("--tile") || "solid",
    inset: parseFloat(v("--inset")) || 0,
    radius: parseFloat(v("--radius")) || 0,
    widths: new Map(), // glyph widths for this style's font, filled by fit()
  };
  document.querySelector('meta[name="theme-color"]').content = v("--bg");
  glow.hidden = look.glow === 0;
}

function chooseStyle() {
  const last = loadStyle();
  for (const button of document.querySelectorAll(".choice")) {
    button.classList.toggle("last", button.dataset.style === last);
  }
  show("styles");
}

for (const button of document.querySelectorAll(".choice")) {
  button.addEventListener("click", () => {
    saveStyle(button.dataset.style);
    applyStyle(button.dataset.style);
    show("launcher");
  });
}

$("#change-style").addEventListener("click", chooseStyle);

// ─── Grid layout ───────────────────────────────────────────────────────────

// The grid is fixed when a game starts (the game lays itself out once);
// the font scales to fit the stage whenever the window changes. A narrow
// screen gets just the columns the game draws on, so its cells are as big
// as they can be; a game wider than UPRIGHT_COLS is played sideways.
const UPRIGHT_COLS = 52;

const wide = (game) => game.width + 2 > UPRIGHT_COLS;

function gridFor(stage, game) {
  const narrow = stage.clientWidth < 640 || coarse.matches;
  if (!narrow || wide(game)) return { cols: 80, rows: 26 };
  // 26 rows, as on a desktop: upright the width limits the size anyway, and
  // sideways no empty rows shrink the board after the phone is turned.
  return { cols: Math.max(44, game.width + 2), rows: 26 };
}

// fit sizes the font so the cells on view fill the stage.
function fit() {
  const stage = $(".stage");
  const { view } = grid;
  ctx.font = `${look.weight} 100px ${look.font}`;
  const ratio = ctx.measureText("M").width / 100;
  const size = Math.max(6, Math.floor(Math.min(
    stage.clientWidth / (view.cols * ratio),
    stage.clientHeight / (view.rows * LINE),
  )));
  grid.size = size;
  look.widths.clear();
  grid.cw = size * ratio;
  grid.ch = Math.round(size * LINE);
  const w = Math.ceil(view.cols * grid.cw);
  const h = view.rows * grid.ch;
  const dpr = window.devicePixelRatio || 1;
  for (const canvas of [board, glow]) {
    canvas.width = Math.round(w * dpr);
    canvas.height = Math.round(h * dpr);
    canvas.style.width = `${w}px`;
    canvas.style.height = `${h}px`;
  }
  grid.w = w;
  grid.h = h;
  grid.dpr = dpr;
}

window.addEventListener("resize", () => {
  if (!playing) return;
  checkSideways();
  fit();
  if (track.frame) render();
});

// ─── Drawing ───────────────────────────────────────────────────────────────

// Box-drawing arms as [up, right, down, left]: 1 light, 2 heavy, 3 double.
const BOX = {
  "─": [0, 1, 0, 1], "│": [1, 0, 1, 0], "┌": [0, 1, 1, 0], "┐": [0, 0, 1, 1],
  "└": [1, 1, 0, 0], "┘": [1, 0, 0, 1], "├": [1, 1, 1, 0], "┤": [1, 0, 1, 1],
  "┬": [0, 1, 1, 1], "┴": [1, 1, 0, 1], "┼": [1, 1, 1, 1], "━": [0, 2, 0, 2],
  "╵": [1, 0, 0, 0], "╶": [0, 1, 0, 0], "╷": [0, 0, 1, 0], "╴": [0, 0, 0, 1],
  "╹": [2, 0, 0, 0], "╻": [0, 0, 2, 0],
  "═": [0, 3, 0, 3], "║": [3, 0, 3, 0], "╔": [0, 3, 3, 0], "╗": [0, 0, 3, 3],
  "╚": [3, 3, 0, 0], "╝": [3, 0, 0, 3], "╠": [3, 3, 3, 0], "╣": [3, 0, 3, 3],
  "╦": [0, 3, 3, 3], "╩": [3, 3, 0, 3], "╬": [3, 3, 3, 3],
  "╨": [3, 1, 0, 1], "╥": [0, 1, 3, 1],
};

// Block elements as the quadrants they fill: top-left, top-right,
// bottom-left, bottom-right.
const BLOCKS = {
  "▀": [1, 1, 0, 0], "▄": [0, 0, 1, 1], "▌": [1, 0, 1, 0], "▐": [0, 1, 0, 1],
  "▘": [1, 0, 0, 0], "▝": [0, 1, 0, 0], "▖": [0, 0, 1, 0], "▗": [0, 0, 0, 1],
  "▙": [1, 0, 1, 1], "▛": [1, 1, 1, 0], "▜": [1, 1, 0, 1], "▟": [0, 1, 1, 1],
};

const SHADES = { "░": 0.25, "▒": 0.5, "▓": 0.75 };

// Dots as their radius relative to the cell width.
const DOTS = { "•": 0.32, "●": 0.46 };

// snap rounds a position to a whole device pixel: a gliding line moves a
// pixel at a time on any screen, not two at once on a sharp one.
const snap = (v) => Math.round(v * grid.dpr) / grid.dpr;

function drawBox(arms, x, y) {
  const { cw, ch, size } = grid;
  const t = Math.max(1, Math.round(size / 12));
  const cx = snap(x + cw / 2);
  const cy = snap(y + ch / 2);
  const [up, right, down, left] = arms;
  const arm = (kind, fn) => {
    if (kind === 3) { fn(-t, t); fn(t, t); } else if (kind) { fn(0, kind * t); }
  };
  // Each arm runs from the centre to the cell edge; double arms are two lines.
  arm(up, (o, w) => ctx.fillRect(cx + o - w / 2, y, w, cy - y + w / 2));
  arm(down, (o, w) => ctx.fillRect(cx + o - w / 2, cy - w / 2, w, y + ch - cy + w / 2));
  arm(left, (o, w) => ctx.fillRect(x, cy + o - w / 2, cx - x + w / 2, w));
  arm(right, (o, w) => ctx.fillRect(cx - w / 2, cy + o - w / 2, x + cw - cx + w / 2, w));
}

function rounded(x, y, w, h, r) {
  ctx.beginPath();
  if (r && ctx.roundRect) ctx.roundRect(x, y, w, h, r);
  else ctx.rect(x, y, w, h);
  ctx.fill();
}

// A full block, drawn the way the style wants its tiles.
function drawTile(x, y) {
  // Whole pixels keep the edges sharp.
  const i = look.inset;
  const w = Math.round(grid.cw - 2 * i);
  const h = Math.round(grid.ch - 2 * i);
  x = snap(x + i);
  y = snap(y + i);
  if (look.tile === "toy") {
    // A toy block: a darker lip at the bottom and a highlight on top.
    const lip = Math.max(2, Math.round(h / 6));
    const r = Math.min(look.radius, w / 3);
    rounded(x, y, w, h, r);
    ctx.globalAlpha = 0.25;
    ctx.fillStyle = "#000";
    rounded(x, y + lip, w, h - lip, r);
    ctx.globalAlpha = 1;
    ctx.fillStyle = look.current;
    rounded(x, y, w, h - lip, r);
    ctx.globalAlpha = 0.35;
    ctx.fillStyle = "#fff";
    rounded(x + w * 0.18, y + lip * 0.6, w * 0.4, Math.max(1, lip * 0.7), lip);
    ctx.globalAlpha = 1;
    ctx.fillStyle = look.current;
    return;
  }
  if (look.tile === "holo") {
    // A neon tube: a crisp bright outline around a faint fill of its colour.
    const line = Math.max(1, Math.round(grid.size / 9));
    ctx.globalAlpha = 0.25;
    ctx.fillRect(x, y, w, h);
    ctx.globalAlpha = 1;
    ctx.lineWidth = line;
    ctx.strokeStyle = look.current;
    ctx.strokeRect(x + line / 2, y + line / 2, w - line, h - line);
    return;
  }
  ctx.fillRect(x, y, w, h);
}

// A dot in the style's own shape: a neon ring with a bright core, a candy
// ball with a highlight, or a plain phosphor dot.
function drawDot(x, y, scale) {
  const r = grid.cw * scale;
  const cx = x + grid.cw / 2;
  const cy = y + grid.ch / 2;
  const circle = (dx, dy, radius) => {
    ctx.beginPath();
    ctx.arc(cx + dx, cy + dy, radius, 0, Math.PI * 2);
  };
  if (look.tile === "holo") {
    circle(0, 0, r);
    ctx.lineWidth = Math.max(1, r / 3);
    ctx.strokeStyle = look.current;
    ctx.stroke();
    circle(0, 0, r / 3);
    ctx.fill();
    return;
  }
  circle(0, 0, r);
  ctx.fill();
  if (look.tile === "toy") {
    ctx.globalAlpha = 0.45;
    ctx.fillStyle = "#fff";
    circle(-r * 0.35, -r * 0.35, r * 0.3);
    ctx.fill();
    ctx.globalAlpha = 1;
    ctx.fillStyle = look.current;
  }
}

function glyphWidth(char) {
  let width = look.widths.get(char);
  if (width === undefined) {
    width = ctx.measureText(char).width;
    look.widths.set(char, width);
  }
  return width;
}

function drawCell(char, x, y) {
  const { cw, ch } = grid;
  if (char === "█") return drawTile(x, y);
  if (BOX[char]) return drawBox(BOX[char], x, y);
  if (DOTS[char]) return drawDot(x, y, DOTS[char]);
  if (BLOCKS[char]) {
    // Whole device pixels: a gliding block keeps crisp edges.
    const [tl, tr, bl, br] = BLOCKS[char];
    const [x0, xm, x1] = [snap(x), snap(x + cw / 2), snap(x + cw)];
    const [y0, ym, y1] = [snap(y), snap(y + ch / 2), snap(y + ch)];
    if (tl) ctx.fillRect(x0, y0, xm - x0, ym - y0);
    if (tr) ctx.fillRect(xm, y0, x1 - xm, ym - y0);
    if (bl) ctx.fillRect(x0, ym, xm - x0, y1 - ym);
    if (br) ctx.fillRect(xm, ym, x1 - xm, y1 - ym);
    return;
  }
  if (SHADES[char]) {
    ctx.globalAlpha = SHADES[char];
    ctx.fillRect(x, y, cw, ch);
    ctx.globalAlpha = 1;
    return;
  }
  // Centred in its cell, so proportional fonts keep the grid.
  ctx.fillText(char, x + (cw - glyphWidth(char)) / 2, y + (ch - grid.size) / 2);
}

// Shaded cells (░▒▓) of one look are filled as one shape at the end of a
// render: a gliding cell does not double the shade where it overlaps its
// neighbour, and touching cells show no seam.
const shades = new Map(); // char + colour -> Path2D for this render

function fillShades() {
  for (const [key, path] of shades) {
    ctx.fillStyle = look.palette[key.slice(1)] || look.palette[0];
    ctx.globalAlpha = SHADES[key[0]];
    ctx.fill(path);
  }
  ctx.globalAlpha = 1;
  shades.clear();
}

// drawAt draws cell i of frame f with its top-left corner at (x, y),
// scaled about its centre, and only within clip ({ x0, y0, x1, y1 } in
// pixels) when given.
function drawAt(char, color, x, y, scale = 1, clip = null) {
  if (scale >= 1 && SHADES[char]) {
    let [x0, y0, x1, y1] = [x, y, x + grid.cw, y + grid.ch];
    if (clip) [x0, y0, x1, y1] = [Math.max(x0, clip.x0), Math.max(y0, clip.y0), Math.min(x1, clip.x1), Math.min(y1, clip.y1)];
    if (x1 <= x0 || y1 <= y0) return;
    const key = char + color;
    if (!shades.has(key)) shades.set(key, new Path2D());
    shades.get(key).rect(x0, y0, x1 - x0, y1 - y0);
    return;
  }
  if (clip) {
    ctx.save();
    ctx.beginPath();
    ctx.rect(clip.x0, clip.y0, clip.x1 - clip.x0, clip.y1 - clip.y0);
    ctx.clip();
    drawAt(char, color, x, y, scale);
    ctx.restore();
    drawAt.color = -1; // restore() put back the fill colour from before
    return;
  }
  if (color !== drawAt.color) {
    look.current = look.palette[color] || look.palette[0];
    ctx.fillStyle = look.current;
    drawAt.color = color;
  }
  if (scale >= 1) return drawCell(char, x, y);
  if (scale <= 0) return;
  const cx = x + grid.cw / 2;
  const cy = y + grid.ch / 2;
  ctx.save();
  ctx.translate(cx, cy);
  ctx.scale(scale, scale);
  ctx.translate(-cx, -cy);
  drawCell(char, x, y);
  ctx.restore();
}

// render draws the frame on screen, each travelling piece at its place for
// now, and keeps drawing while any is on its way.
function render(now = performance.now()) {
  const { cols, cw, ch, dpr, view } = grid;
  // Shifted by whole device pixels to the view, so snapped edges stay crisp.
  const ox = Math.round(view.x * cw * dpr);
  const oy = Math.round(view.y * ch * dpr);
  ctx.setTransform(dpr, 0, 0, dpr, -ox, -oy);
  ctx.clearRect(ox / dpr, oy / dpr, grid.w, grid.h);
  ctx.font = `${look.weight} ${grid.size}px ${look.font}`;
  ctx.textBaseline = "top";
  drawAt.color = -1;

  const f = track.frame;
  for (let i = 0; i < f.chars.length; i++) {
    if (f.chars[i] !== " " && !track.pieces.has(i)) {
      drawAt(f.chars[i], f.colors[i], (i % cols) * cw, Math.floor(i / cols) * ch);
    }
  }
  for (const a of [...track.ghosts, ...track.pieces.values()]) {
    const { x, y, scale } = Motion.place(a, now);
    const c = a.clip;
    drawAt(a.char, a.color, x * cw, y * ch, scale, c && { x0: c.x0 * cw, y0: c.y0 * ch, x1: c.x1 * cw, y1: c.y1 * ch });
  }
  fillShades();

  if (look.glow) {
    glowCtx.setTransform(1, 0, 0, 1, 0, 0);
    glowCtx.clearRect(0, 0, glow.width, glow.height);
    glowCtx.drawImage(board, 0, 0);
  }
  if (track.settle(now) && !rafId) {
    // performance.now(), not the frame's timestamp: that is when the frame
    // began, earlier than a present() drawn since, and pieces would step back.
    rafId = requestAnimationFrame(() => {
      rafId = 0;
      if (track.frame) render();
    });
  }
}

// ─── Games ─────────────────────────────────────────────────────────────────

// present takes each frame a game draws. The track works out what moved;
// render draws it on the way.
function present(text, colors) {
  const next = Motion.frame(text, colors, grid.cols, grid.rows);
  const view = coarse.matches ? View.around(grid.view, next.chars, grid.cols, grid.rows) : grid.view;
  if (view !== grid.view) {
    grid.view = view;
    fit();
  }
  if (calm.matches) track.reset();
  track.update(next, grid.cols, performance.now());
  render();
}

function setPlaying(on) {
  playing = on;
  document.body.classList.toggle("playing", on);
}

function ended(error) {
  typeBox.blur();
  releaseKeys();
  releaseTouch();
  document.body.classList.remove("sideways");
  setPlaying(false);
  track.reset();
  status.textContent = error ? `The game stopped: ${error}` : "";
  show("launcher");
}

function play(game) {
  running = game;
  $("#hint").textContent = game.typing
    ? `[Esc] pause · [ctrl+c] quit · ${game.controls}`
    : `[Esc] pause · [?] help · [q] quit · ${game.controls}`;
  buildButtons(game);
  show("play");
  status.textContent = "";
  grid = gridFor($(".stage"), game);
  // The whole grid; on a phone each frame then narrows it to its cells.
  grid.view = { x: 0, y: 0, cols: grid.cols, rows: grid.rows };
  fit();
  setPlaying(true);
  const error = window.retroStart(game.key, grid.cols, grid.rows, present, ended);
  if (error) return ended(error);
  checkSideways();
}

// The launcher lists the catalog the Go side reports, in its order.
function listGames() {
  const list = $("#games");
  list.replaceChildren();
  for (const game of window.retroGames()) {
    const button = document.createElement("button");
    button.className = "game";
    const name = document.createElement("strong");
    name.textContent = game.name;
    const about = document.createElement("small");
    about.textContent = game.description;
    button.append(name, about);
    if (game.like) {
      const like = document.createElement("small");
      like.className = "like";
      like.textContent = `${game.like}-like`;
      button.append(like);
    }
    if (wide(game)) {
      const sideways = document.createElement("small");
      sideways.className = "sideways-tag";
      sideways.textContent = "Play sideways";
      button.append(sideways);
    }
    button.addEventListener("click", () => play(game));
    const item = document.createElement("li");
    item.append(button);
    list.append(item);
  }
}

// ─── Keys ──────────────────────────────────────────────────────────────────

const ARROWS = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] };

// moveFocus takes the focus to the nearest button in the arrow's direction,
// by where the buttons sit on screen, so it follows the grid at any width.
function moveFocus(key) {
  const screen = Object.values(screens).find((s) => !s.hidden);
  const buttons = [...screen.querySelectorAll("button")];
  const from = buttons.includes(document.activeElement) ? document.activeElement : null;
  if (!from) return buttons[0]?.focus();
  const [dx, dy] = ARROWS[key];
  const centre = (el) => {
    const r = el.getBoundingClientRect();
    return [r.left + r.width / 2, r.top + r.height / 2];
  };
  const [fx, fy] = centre(from);
  let best = null;
  let bestScore = Infinity;
  for (const b of buttons) {
    if (b === from) continue;
    const [bx, by] = centre(b);
    const along = (bx - fx) * dx + (by - fy) * dy;
    if (along <= 1) continue;
    const score = along + 2 * Math.abs((bx - fx) * dy + (by - fy) * dx);
    if (score < bestScore) [best, bestScore] = [b, score];
  }
  if (best) {
    best.focus();
    best.scrollIntoView({ block: "nearest" });
  }
}

// Held keys: in games whose moves glide (a ship turning, a paddle sliding)
// every held key is sent at a steady pace once it has been down a moment, so
// keys combine (turn while thrusting). A tap is one press, for fine aim; the
// browser's own repeat sends only the last key, after a longer delay.
const REPEAT = 33; // ms, faster than the shortest glide (3 ticks of 1/60 s)
const REPEAT_DELAY = 150; // ms, longer than a tap
const held = new Map(); // key -> when it went down
let repeatId = 0;

function holdKey(key) {
  held.set(key, performance.now());
  window.retroKey(key);
  if (!repeatId) {
    repeatId = setInterval(() => {
      const now = performance.now();
      held.forEach((down, k) => now - down >= REPEAT_DELAY && window.retroKey(k));
    }, REPEAT);
  }
}

function releaseKeys(key) {
  if (key === undefined) held.clear();
  else for (const k of [key, key.toLowerCase(), key.toUpperCase()]) held.delete(k);
  if (!held.size && repeatId) {
    clearInterval(repeatId);
    repeatId = 0;
  }
}

document.addEventListener("keydown", (event) => {
  if (event.target === typeBox) return; // the phone's keyboard, below
  if (event.ctrlKey || event.metaKey || event.altKey) {
    // In a game that takes typed text q is a letter, so ctrl+c leaves it,
    // as in the terminal.
    if (playing && running?.typing && event.ctrlKey && event.key === "c") {
      event.preventDefault();
      window.retroStop();
    }
    return;
  }
  if (!playing) {
    if (ARROWS[event.key]) {
      event.preventDefault();
      moveFocus(event.key);
    }
    return;
  }
  if (running?.held?.includes(event.key)) {
    event.preventDefault();
    if (!event.repeat) holdKey(event.key);
    return;
  }
  if (window.retroKey(event.key)) event.preventDefault();
});

document.addEventListener("keyup", (event) => releaseKeys(event.key));
window.addEventListener("blur", () => {
  releaseKeys();
  releaseTouch();
});

// ─── Touch ─────────────────────────────────────────────────────────────────

// On touch screens a d-pad and the game's buttons sit under the board. They
// send the keys the keyboard sends: glide keys repeat as held keys do, the
// rest like a keyboard's own auto-repeat, so every game plays unchanged.
const coarse = window.matchMedia("(pointer: coarse)");
const upright = window.matchMedia("(orientation: portrait)");
const AUTO_DELAY = 400; // ms before a held button repeats, as a keyboard
const AUTO_EVERY = 50; // ms between its repeats
const autos = new Map(); // key -> timer of a non-glide key held on screen
const dpadKeys = []; // the arrow keys the d-pad holds now
let dpadPointer = null;

function showTouch() {
  document.body.classList.toggle("touch", coarse.matches);
}
coarse.addEventListener("change", () => {
  showTouch();
  if (playing) fit();
});
showTouch();

// checkSideways covers a wide game with a request to turn the phone while it
// is held upright, and pauses it as the request appears.
// shortcut: escape toggles pause, so a game the player had already paused
// resumes under the request; a pause that only opens would need a new key.
function checkSideways() {
  const need = playing && coarse.matches && wide(running) && upright.matches;
  if (need && !document.body.classList.contains("sideways")) {
    releaseTouch();
    window.retroKey("Escape");
  }
  document.body.classList.toggle("sideways", need);
}

function touchDown(key) {
  if (running?.held?.includes(key)) return holdKey(key);
  window.retroKey(key);
  // Moves and the main action repeat; OK, pause, help and the rest do not.
  if (!key.startsWith("Arrow") && key !== " ") return;
  autos.set(key, setTimeout(() => {
    autos.set(key, setInterval(() => window.retroKey(key), AUTO_EVERY));
  }, AUTO_DELAY));
}

function touchUp(key) {
  if (autos.has(key)) {
    clearTimeout(autos.get(key));
    clearInterval(autos.get(key));
    autos.delete(key);
  }
  releaseKeys(key);
}

function releaseTouch() {
  for (const key of [...autos.keys()]) touchUp(key);
  setDpad([]);
  dpadPointer = null;
  for (const b of $("#buttons").children) b.classList.remove("on");
}

function setDpad(next) {
  const { press, release } = Pad.change(dpadKeys, next);
  release.forEach(touchUp);
  press.forEach(touchDown);
  dpadKeys.splice(0, dpadKeys.length, ...next);
  for (const arm of $("#dpad").children) {
    const key = { up: "ArrowUp", right: "ArrowRight", down: "ArrowDown", left: "ArrowLeft" }[arm.classList[1]];
    arm.classList.toggle("on", next.includes(key));
  }
}

function aimDpad(event) {
  const r = $("#dpad").getBoundingClientRect();
  const glides = (running?.held?.length ?? 0) > 0;
  setDpad(Pad.keys(event.clientX - (r.left + r.width / 2), event.clientY - (r.top + r.height / 2), r.width / 2, glides));
}

const dpad = $("#dpad");
dpad.addEventListener("pointerdown", (event) => {
  event.preventDefault();
  dpad.setPointerCapture(event.pointerId);
  dpadPointer = event.pointerId;
  aimDpad(event);
});
dpad.addEventListener("pointermove", (event) => {
  if (event.pointerId === dpadPointer) aimDpad(event);
});
for (const type of ["pointerup", "pointercancel"]) {
  dpad.addEventListener(type, (event) => {
    if (event.pointerId !== dpadPointer) return;
    dpadPointer = null;
    setDpad([]);
  });
}

// Taps and swipes on the board: a swipe is the arrow of its direction
// (Snake, Leak, Sokoban), sent as soon as the finger has travelled far
// enough, and the finger can go on to swipe again without lifting; a tap or
// a click is sent as the cell it touched (Patch aims and fires there,
// Threads moves its cursor; others ignore it).
const SWIPE = 24; // px a finger travels for a swipe
const stage = $(".stage");
let boardPointer = null;

stage.addEventListener("pointerdown", (event) => {
  if (!playing) return;
  // A second finger is a pinch: the board then sends nothing for either.
  boardPointer = boardPointer ? null : { id: event.pointerId, x: event.clientX, y: event.clientY, swiped: false };
});
stage.addEventListener("pointermove", (event) => {
  if (!playing || event.pointerId !== boardPointer?.id) return;
  const key = Pad.swipe(event.clientX - boardPointer.x, event.clientY - boardPointer.y, SWIPE);
  if (!key) return;
  window.retroKey(key);
  boardPointer = { ...boardPointer, x: event.clientX, y: event.clientY, swiped: true };
});
stage.addEventListener("pointercancel", () => {
  boardPointer = null;
});
stage.addEventListener("pointerup", (event) => {
  if (event.pointerId !== boardPointer?.id) return;
  const { swiped } = boardPointer;
  boardPointer = null;
  if (!playing || swiped) return;
  const r = board.getBoundingClientRect();
  const col = grid.view.x + Math.floor((event.clientX - r.left) / grid.cw);
  const row = grid.view.y + Math.floor((event.clientY - r.top) / grid.ch);
  if (col >= 0 && row >= 0 && col < grid.cols && row < grid.rows) window.retroTap(col, row);
});

// buildButtons lays out the game's buttons, then OK, the keyboard and
// pause, which every game takes: enter confirms menus, the keyboard types a
// name for the high scores (and Hack's commands), escape pauses.
function buildButtons(game) {
  const box = $("#buttons");
  box.replaceChildren();
  const keyboard = document.createElement("button");
  keyboard.textContent = "ABC";
  keyboard.className = game.typing ? "" : "small";
  keyboard.tabIndex = -1;
  keyboard.setAttribute("aria-label", "Keyboard");
  keyboard.dataset.tap = "click";
  // The phone opens its keyboard only for a focus inside a tap.
  keyboard.addEventListener("click", () => {
    if (document.activeElement === typeBox) typeBox.blur();
    else typeBox.focus();
  });
  for (const { label, key } of [...game.buttons, { label: "OK", key: "Enter" }, { label: "❚❚", key: "Escape" }]) {
    if (key === "Escape") box.append(keyboard);
    const b = document.createElement("button");
    b.textContent = label;
    b.tabIndex = -1;
    if (key === "Escape") b.className = "small";
    b.addEventListener("pointerdown", (event) => {
      event.preventDefault();
      b.setPointerCapture(event.pointerId);
      b.classList.add("on");
      touchDown(key);
    });
    for (const type of ["pointerup", "pointercancel"]) {
      b.addEventListener(type, () => {
        if (!b.classList.contains("on")) return;
        b.classList.remove("on");
        touchUp(key);
      });
    }
    box.append(b);
  }
}

// iPhones (Safari and Chrome, both WebKit) zoom on a quick double tap even
// where touch-action is none, and a cancelled pointerdown does not stop it;
// a cancelled touchstart does. The pad and the board work on pointer events,
// which still arrive. The pad cancels every touch: two thumbs on it would
// otherwise pinch-zoom mid-game. The keyboard button keeps its touches: its
// click is the tap the phone needs to open its keyboard. The board cancels
// only a one-finger touch that follows another quickly, the double tap, so
// two fingers still pinch-zoom it.
const DOUBLE_TAP = 350; // ms within which a second tap zooms
$("#pad").addEventListener("touchstart", (event) => {
  if (!event.target.closest("[data-tap=click]")) event.preventDefault();
}, { passive: false });
let boardTouchEnd = -Infinity;
stage.addEventListener("touchstart", (event) => {
  if (event.touches.length === 1 && event.timeStamp - boardTouchEnd < DOUBLE_TAP) event.preventDefault();
}, { passive: false });
stage.addEventListener("touchend", (event) => {
  boardTouchEnd = event.timeStamp;
});

// The phone's keyboard types into typeBox, which is kept holding one space:
// whatever comes after it is sent letter by letter, and losing it is a
// backspace (a phone's keyboard does not send keys for those).
// shortcut: a keyboard that composes words (autocorrect) may send a word at
// once or retype it; fine for names and commands, a custom keypad otherwise.
const typeBox = $("#type-box");
const KEEP = " ";

function resetTypeBox() {
  typeBox.value = KEEP;
  typeBox.setSelectionRange(KEEP.length, KEEP.length);
}

typeBox.addEventListener("focus", resetTypeBox);
typeBox.addEventListener("input", () => {
  const text = typeBox.value;
  if (!text.startsWith(KEEP)) window.retroKey("Backspace");
  else for (const ch of text.slice(KEEP.length)) window.retroKey(ch);
  resetTypeBox();
});
typeBox.addEventListener("keydown", (event) => {
  if (event.key === "Enter") {
    event.preventDefault();
    window.retroKey("Enter");
    typeBox.blur(); // Enter ends the typing: the phone's keyboard closes
  }
});

// ─── Start ─────────────────────────────────────────────────────────────────

async function loadGames() {
  status.textContent = "Loading games…";
  const go = new Go();
  let result;
  try {
    result = await WebAssembly.instantiateStreaming(fetch("retro.wasm"), go.importObject);
  } catch {
    // Servers that do not send application/wasm.
    const bytes = await (await fetch("retro.wasm")).arrayBuffer();
    result = await WebAssembly.instantiate(bytes, go.importObject);
  }
  go.run(result.instance);
  listGames();
  status.textContent = "";
}

applyStyle(loadStyle() in STYLE_NAMES ? loadStyle() : "retro");
chooseStyle();
loadGames().catch((err) => {
  status.textContent = `Could not load the games: ${err.message}`;
});
