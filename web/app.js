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
let lastFrame = null; // redrawn when the window changes size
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
// the font scales to fit the stage whenever the window changes.
function gridFor(stage) {
  const narrow = stage.clientWidth < 640;
  return { cols: narrow ? 44 : 80, rows: narrow ? 30 : 26 };
}

function fit() {
  const stage = $(".stage");
  ctx.font = `${look.weight} 100px ${look.font}`;
  const ratio = ctx.measureText("M").width / 100;
  const size = Math.max(6, Math.floor(Math.min(
    stage.clientWidth / (grid.cols * ratio),
    stage.clientHeight / (grid.rows * LINE),
  )));
  grid.size = size;
  look.widths.clear();
  grid.cw = size * ratio;
  grid.ch = Math.round(size * LINE);
  const w = Math.ceil(grid.cols * grid.cw);
  const h = grid.rows * grid.ch;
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
  fit();
  if (lastFrame) draw(lastFrame.text, lastFrame.colors);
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

function drawBox(arms, x, y) {
  const { cw, ch, size } = grid;
  const t = Math.max(1, Math.round(size / 12));
  const cx = Math.round(x + cw / 2);
  const cy = Math.round(y + ch / 2);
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
  const i = look.inset;
  const w = grid.cw - 2 * i;
  const h = grid.ch - 2 * i;
  x += i;
  y += i;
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
  ctx.fillRect(x, y, w, h);
  if (look.tile === "holo") {
    // Neon hologram: dark scan stripes across the block, aligned to the
    // screen so neighbouring blocks share them.
    ctx.globalAlpha = 0.45;
    ctx.fillStyle = "#000";
    const step = Math.max(3, Math.round(grid.size / 5));
    for (let sy = y - (y % step); sy < y + h; sy += step) {
      const top = Math.max(sy, y);
      ctx.fillRect(x, top, w, Math.min(sy + 1, y + h) - top);
    }
    ctx.globalAlpha = 1;
    ctx.fillStyle = look.current;
  }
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
    const [tl, tr, bl, br] = BLOCKS[char];
    const hw = cw / 2;
    const hh = ch / 2;
    if (tl) ctx.fillRect(x, y, hw, hh);
    if (tr) ctx.fillRect(x + hw, y, cw - hw, hh);
    if (bl) ctx.fillRect(x, y + hh, hw, ch - hh);
    if (br) ctx.fillRect(x + hw, y + hh, cw - hw, ch - hh);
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

function draw(text, colors) {
  const { cols, cw, ch, dpr } = grid;
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
  ctx.clearRect(0, 0, grid.w, grid.h);
  ctx.font = `${look.weight} ${grid.size}px ${look.font}`;
  ctx.textBaseline = "top";
  const rows = text.split("\n");
  let current = -1;
  for (let y = 0; y < rows.length; y++) {
    const chars = Array.from(rows[y]);
    for (let x = 0; x < chars.length; x++) {
      if (chars[x] === " ") continue;
      const c = colors[y * cols + x];
      if (c !== current) {
        look.current = look.palette[c] || look.palette[0];
        ctx.fillStyle = look.current;
        current = c;
      }
      drawCell(chars[x], x * cw, y * ch);
    }
  }
  if (look.glow) {
    glowCtx.setTransform(1, 0, 0, 1, 0, 0);
    glowCtx.clearRect(0, 0, glow.width, glow.height);
    glowCtx.drawImage(board, 0, 0);
  }
}

// ─── Games ─────────────────────────────────────────────────────────────────

function present(text, colors) {
  lastFrame = { text, colors: new Uint8Array(colors) };
  draw(text, colors);
}

function setPlaying(on) {
  playing = on;
  document.body.classList.toggle("playing", on);
}

function ended(error) {
  setPlaying(false);
  lastFrame = null;
  status.textContent = error ? `The game stopped: ${error}` : "";
  show("launcher");
}

function play(game) {
  running = game;
  $("#hint").textContent = `[Esc] pause · ${game.typing ? "[ctrl+c]" : "[q]"} quit · ${game.controls}`;
  show("play");
  status.textContent = "";
  grid = gridFor($(".stage"));
  fit();
  setPlaying(true);
  const error = window.retroStart(game.key, grid.cols, grid.rows, present, ended);
  if (error) ended(error);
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
    about.textContent = game.like ? `${game.description} · ${game.like}-like` : game.description;
    button.append(name, about);
    button.addEventListener("click", () => play(game));
    const item = document.createElement("li");
    item.append(button);
    list.append(item);
  }
}

document.addEventListener("keydown", (event) => {
  if (!playing) return;
  // In a game that takes typed text q is a letter, so ctrl+c leaves it,
  // as in the terminal.
  if (running?.typing && event.ctrlKey && event.key === "c") {
    event.preventDefault();
    window.retroStop();
    return;
  }
  if (event.ctrlKey || event.metaKey || event.altKey) return;
  if (window.retroKey(event.key)) event.preventDefault();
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
