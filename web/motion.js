// Motion between two game frames. The games advance a whole cell per tick;
// the browser has the frames in between to fill, so it works out what each
// piece did and app.js draws it on the way.
//
// First, whole objects: a run of touching cells of one kind and colour (a
// mast, a firewall, a sprite, a ball), measured in half cells, is found
// again in the next frame up to REACH cells away and glides there whole, so
// its lines and shades move together. Identical objects (the dashes of a
// lane) take the shift most objects took. An object coming in or going out
// at the edge of the playfield shows more or less of itself: it glides with
// the rest and is drawn only within its own cells, as if behind the edge.
//
// What is left changed shape (a snake, a rotating piece), cell by cell:
//
//   moves   a piece left one cell and reached another within REACH: it glides;
//   grows   a piece appeared next to an unchanged piece like it (a snake's
//           head, the front of a block), or past one like it that appeared
//           too (a head two characters wide): it slides out of that piece;
//   shrinks a piece left from next to one (a snake's tail), or past one
//           like it that left too: it slides into that piece;
//   enters  any other new piece scales up from its centre;
//   leaves  any other vanished piece scales down.
//
// Letters and digits are text (scores, messages) and the small dot is a
// board's background: they simply change, so text stays readable and the
// background stays put. When too many pieces appear or vanish with nowhere
// to come from (a new level, a menu) the frame cuts instead.
"use strict";

const Motion = (() => {
  const REACH = 2; // cells a piece may travel in one tick and still glide
  const CUT = 0.35; // share of pieces entering or leaving above which the frame cuts
  const TEXT = /[\p{L}\p{N}·]/u;

  const isText = (char) => TEXT.test(char);
  // textAt: the cell holds text, or a sign within it (the colon of a
  // score), next to a letter or digit; the background dot does not count.
  const WORD = /[\p{L}\p{N}]/u;
  const textAt = (f, i, cols) => {
    const x = i % cols;
    return isText(f.chars[i]) || (x > 0 && WORD.test(f.chars[i - 1])) || (x < cols - 1 && WORD.test(f.chars[i + 1]));
  };

  // Half-cell glyphs: games draw a piece between two rows with the glyph of
  // its lower or upper half. Each is one piece shape, offset down by its
  // value in cells, so ▄ becoming ▀ one row lower glides half a cell.
  const HALVES = {
    "▀": ["half-block", 0], "▄": ["half-block", 0.5],
    "╹": ["half-bar", 0], "╻": ["half-bar", 0.5],
  };
  const shape = (char) => (HALVES[char] ? HALVES[char][0] : char);
  const offset = (char) => (HALVES[char] ? HALVES[char][1] : 0);

  // Block elements as the quarters of the cell they fill (1 top left, 2 top
  // right, 4 bottom left, 8 bottom right), and the half bars a shot is drawn
  // with. Any other glyph fills its whole cell.
  const QUARTERS = {
    "█": 15, "▀": 3, "▄": 12, "▌": 5, "▐": 10, "▘": 1, "▝": 2, "▖": 4, "▗": 8,
    "▙": 13, "▛": 7, "▜": 11, "▟": 14, "▚": 9, "▞": 6,
  };
  const BARS = { "╹": ["╹", 3], "╻": ["╹", 12], "╵": ["╵", 3], "╷": ["╵", 12] };
  // kind groups the glyphs one object is drawn with: block elements make up
  // sprites, a half bar is a shot, any other glyph is its own kind.
  const kind = (char) => (QUARTERS[char] ? "█" : BARS[char] ? BARS[char][0] : char);
  const quarters = (char) => QUARTERS[char] || (BARS[char] ? BARS[char][1] : 15);
  // family is what a sprite's pose may change a glyph to: block elements
  // for one another, box drawing for one another, anything else for itself.
  const family = (char) => (QUARTERS[char] ? "█" : /[\u2500-\u257f]/u.test(char) ? "─" : char);

  // objects finds the runs of touching half cells in a frame, once per
  // frame and way of grouping them (by):
  //   sprite  of one colour, whatever their glyphs: a sprite in either of
  //           its poses has one shape and the same kinds of glyph;
  //   kind    of one kind of glyph and colour;
  //   glyph   of one glyph and colour.
  // Each has a signature, its look and shape wherever it is, its top left
  // half cell, its half cells and the cells it covers.
  function objects(f, cols, by) {
    f.objects = f.objects || {};
    if (f.objects[by]) return f.objects[by];
    const W = cols * 2;
    const H = (f.chars.length / cols) * 2;
    const look = new Int32Array(W * H); // 0 empty, else a look's number
    const names = [null];
    const numbers = new Map();
    for (let i = 0; i < f.chars.length; i++) {
      const char = f.chars[i];
      if (char === " " || textAt(f, i, cols)) continue;
      const q = quarters(char);
      const k = (by === "sprite" ? "" : by === "kind" ? kind(char) : char) + "\u0000" + f.colors[i];
      if (!numbers.has(k)) numbers.set(k, names.push(k) - 1);
      const n = numbers.get(k);
      const x = (i % cols) * 2;
      const y = Math.floor(i / cols) * 2;
      for (let b = 0; b < 4; b++) if (q & (1 << b)) look[(y + (b >> 1)) * W + x + (b & 1)] = n;
    }
    const seen = new Uint8Array(W * H);
    const found = [];
    for (let s = 0; s < look.length; s++) {
      if (!look[s] || seen[s]) continue;
      const k = names[look[s]];
      const n0 = look[s];
      const halves = [];
      const queue = [s];
      seen[s] = 1;
      while (queue.length) {
        const h = queue.pop();
        halves.push(h);
        const x = h % W;
        for (const n of [x > 0 ? h - 1 : -1, x < W - 1 ? h + 1 : -1, h - W, h + W]) {
          if (n >= 0 && n < look.length && !seen[n] && look[n] === n0) {
            seen[n] = 1;
            queue.push(n);
          }
        }
      }
      let x0 = Infinity;
      let y0 = Infinity;
      let x1 = -Infinity;
      let y1 = -Infinity;
      for (const h of halves) {
        x0 = Math.min(x0, h % W);
        y0 = Math.min(y0, Math.floor(h / W));
        x1 = Math.max(x1, h % W);
        y1 = Math.max(y1, Math.floor(h / W));
      }
      const shape = halves.map((h) => (Math.floor(h / W) - y0) * 4096 + (h % W) - x0).sort((a, b) => a - b);
      const cells = [...new Set(halves.map((h) => Math.floor(h / W / 2) * cols + Math.floor((h % W) / 2)))];
      // A sprite also keeps the kinds of glyph it is drawn with.
      const kinds = by === "sprite" ? "|" + cells.map((i) => family(f.chars[i])).sort().join("") : "";
      found.push({ look: k, sig: k + "|" + shape.join(",") + kinds, x: x0, y: y0, x1, y1, halves: new Set(halves), cells });
    }
    f.objects[by] = found;
    return found;
  }

  // without is a frame with the cells of some objects emptied.
  function without(f, done) {
    const chars = f.chars.slice();
    for (const o of done) for (const i of o.cells) chars[i] = " ";
    return { chars, colors: f.colors };
  }

  // cover is the box holding two boxes, either of which may be missing.
  function cover(a, b) {
    if (!a || !b) return a || b;
    return { x0: Math.min(a.x0, b.x0), y0: Math.min(a.y0, b.y0), x1: Math.max(a.x1, b.x1), y1: Math.max(a.y1, b.y1) };
  }

  // box is the box of some cells, to draw within; none for no cells.
  function box(cells, cols) {
    return cells.length ? bounds(cells, cols) : null;
  }

  // bounds is the box of some cells, to draw within.
  function bounds(cells, cols) {
    const xs = cells.map((i) => i % cols);
    const ys = cells.map((i) => Math.floor(i / cols));
    return { x0: Math.min(...xs), y0: Math.min(...ys), x1: Math.max(...xs) + 1, y1: Math.max(...ys) + 1 };
  }

  // match pairs the objects of two frames that kept their shape, each with
  // the one like it nearest the shift most objects took (or drift, the
  // shift of earlier frames). It reports the glides, the objects placed,
  // that shift and how many objects took it.
  function match(before, after, drift) {
    const reach = REACH * 2;
    const bySig = new Map();
    for (const o of before) {
      if (!bySig.has(o.sig)) bySig.set(o.sig, []);
      bySig.get(o.sig).push(o);
    }
    const near = (a, b) => Math.abs(a.x - b.x) <= reach && Math.abs(a.y - b.y) <= reach;
    const options = after.map((o) => (bySig.get(o.sig) || []).filter((p) => near(o, p)));

    // The shift objects with only one way to have come took most often.
    // Touching objects (a runner's head on its body) are one vote.
    const votes = new Map();
    after.forEach((o, k) => {
      const [p] = options[k];
      if (options[k].length !== 1 || (p.x === o.x && p.y === o.y)) return;
      const v = (o.x - p.x) + "," + (o.y - p.y);
      if (!votes.has(v)) votes.set(v, []);
      votes.get(v).push(o);
    });
    const touch = (a, b) => a.x <= b.x1 + 2 && b.x <= a.x1 + 2 && a.y <= b.y1 + 2 && b.y <= a.y1 + 2;
    let shift = null;
    let most = 0;
    for (const [v, voters] of votes) {
      const apart = [];
      for (const o of voters) if (!apart.some((a) => touch(a, o))) apart.push(o);
      const n = apart.length;
      if (n > most) {
        most = n;
        const [x, y] = v.split(",").map(Number);
        shift = { x, y };
      }
    }
    const lean = shift || drift;
    // Staying put first, then the shift most took, then the shortest.
    const cost = (o, p) => {
      const dx = o.x - p.x;
      const dy = o.y - p.y;
      if (!dx && !dy) return 0;
      const off = lean ? Math.abs(dx - lean.x) + Math.abs(dy - lean.y) : 0;
      return 1 + off * 16 + Math.abs(dx) + Math.abs(dy);
    };

    const taken = new Set();
    const matched = new Set();
    const glides = [];
    const order = after.map((o, k) => k).filter((k) => options[k].length).sort((a, b) => options[a].length - options[b].length);
    for (const k of order) {
      const o = after[k];
      let best = null;
      for (const p of options[k]) if (!taken.has(p) && (!best || cost(o, p) < cost(o, best))) best = p;
      if (!best) continue;
      taken.add(best);
      matched.add(o);
      if (best.x !== o.x || best.y !== o.y) {
        glides.push({ cells: o.cells, from: best.cells, dx: (o.x - best.x) / 2, dy: (o.y - best.y) / 2, clip: null, out: [] });
      }
    }
    return { glides, taken, matched, shift, most };
  }

  const BORDER = /[─-╿]/u; // box drawing

  // edges glides what comes in or goes out at the edge of the playfield
  // with the world's shift: an object showing more or less of itself, or
  // a whole one coming out from behind (or going behind) a border that
  // stayed put or the edge of the grid. It is drawn only within its cells.
  // Before the world has moved (the first mast of a game) an object coming
  // in takes the one unit shift that explains it, and nothing goes out.
  function edges(prev, next, before, after, m, shift, cols, movers) {
    const known = shift && (shift.x || shift.y);
    const shifts = known ? [shift] : [{ x: -2, y: 0 }, { x: 2, y: 0 }, { x: 0, y: -2 }, { x: 0, y: 2 }];
    const W = cols * 2;
    const rows = next.chars.length / cols;
    const { taken, matched, glides } = m;
    // p moved by s and o: one holds the other, the smaller at least half.
    const fits = (o, p, s) => {
      const kept = [...p.halves].filter((h) => o.halves.has(h + s.y * W + s.x)).length;
      const small = Math.min(p.halves.size, o.halves.size);
      return kept === small && small * 2 >= Math.max(p.halves.size, o.halves.size);
    };
    for (const o of after) {
      if (matched.has(o)) continue;
      // What never moves (a ladder) shows more or less of itself where it
      // is: something passed in front of it.
      const still = !movers.has(o.look) && before.find((p) => !taken.has(p) && p.look === o.look && fits(o, p, { x: 0, y: 0 }));
      if (still) {
        taken.add(still);
        matched.add(o);
        continue;
      }
      const ways = [];
      for (const p of before) {
        if (taken.has(p) || p.look !== o.look) continue;
        for (const s of shifts) if (fits(o, p, s)) ways.push([p, s]);
      }
      if (!ways.length || (!known && ways.length > 1)) continue;
      const [p, s] = ways[0];
      taken.add(p);
      matched.add(o);
      const shown = new Set(o.cells);
      const out = p.cells.filter((i) => {
        const x = Math.floor((i % cols) + s.x / 2);
        const y = Math.floor(Math.floor(i / cols) + s.y / 2);
        return !shown.has(y * cols + x);
      });
      glides.push({ cells: o.cells, from: p.cells, dx: s.x / 2, dy: s.y / 2, clip: bounds([...o.cells, ...p.cells], cols), out });
    }
    const behind = (x, y) => {
      if (x < 0 || y < 0 || x >= cols || y >= rows) return true;
      const i = y * cols + x;
      return BORDER.test(next.chars[i]) && next.chars[i] === prev.chars[i] && next.colors[i] === prev.colors[i];
    };
    // Every cell moved by (dx, dy) lands on the object or behind an edge.
    const hidden = (cells, dx, dy) => {
      const own = new Set(cells);
      return cells.every((i) => {
        const x = (i % cols) + dx;
        const y = Math.floor(i / cols) + dy;
        return own.has(y * cols + x) || behind(x, y);
      });
    };
    const whole = shifts.filter((s) => !(s.x % 2) && !(s.y % 2));
    // Only what has nothing like it nearby comes in or goes out: a snake by
    // a wall turning is the same snake.
    const reach = REACH * 2;
    const alone = (o, others, placed) =>
      !others.some((q) => !placed.has(q) && q.look === o.look && Math.abs(q.x - o.x) <= reach + 4 && Math.abs(q.y - o.y) <= reach + 4);
    for (const o of after) {
      if (matched.has(o) || !alone(o, before, taken)) continue;
      let ways = whole.filter((s) => hidden(o.cells, -s.x / 2, -s.y / 2));
      // A mast against both the side and the ceiling came in from the side.
      if (ways.length > 1) ways = ways.filter((s) => !s.y);
      if (ways.length !== 1) continue;
      matched.add(o);
      glides.push({ cells: o.cells, from: [], dx: ways[0].x / 2, dy: ways[0].y / 2, clip: bounds(o.cells, cols), out: [] });
    }
    if (!known || shift.x % 2 || shift.y % 2) return;
    for (const p of before) {
      if (taken.has(p) || !alone(p, after, matched) || !hidden(p.cells, shift.x / 2, shift.y / 2)) continue;
      taken.add(p);
      glides.push({ cells: [], from: p.cells, dx: shift.x / 2, dy: shift.y / 2, clip: bounds(p.cells, cols), out: p.cells });
    }
  }

  // poses glides a cell that changed glyph as it moved with the world (a
  // sprite flipping between two poses on every step) from the cell of its
  // colour exactly one world's shift behind, and empties both cells.
  function poses(prev, next, shift, cols) {
    if (!shift || (!shift.x && !shift.y) || shift.x % 2 || shift.y % 2) return [];
    const dx = shift.x / 2;
    const dy = shift.y / 2;
    const rows = next.chars.length / cols;
    const glides = [];
    for (let i = 0; i < next.chars.length; i++) {
      const char = next.chars[i];
      if (char === " " || textAt(next, i, cols)) continue;
      const x = (i % cols) - dx;
      const y = Math.floor(i / cols) - dy;
      if (x < 0 || y < 0 || x >= cols || y >= rows) continue;
      const j = y * cols + x;
      const was = prev.chars[j];
      if (was === " " || textAt(prev, j, cols) || was === char || prev.colors[j] !== next.colors[i]) continue;
      glides.push({ cells: [i], from: [j], dx, dy, clip: null, out: [] });
    }
    for (const g of glides) {
      next.chars[g.cells[0]] = " ";
      prev.chars[g.from[0]] = " ";
    }
    return glides;
  }

  // plan compares two frames of the same grid. A frame is
  // { chars: string[], colors: Uint8Array }, one entry per cell, row by row,
  // " " for an empty cell. drift is the shift, in half cells, the world
  // took last time several objects moved together; movers holds the looks
  // (glyph and colour) of what has moved before.
  function plan(prev, next, cols, drift = null, movers = new Set()) {
    const none = { still: [], moves: [], grows: [], shrinks: [], enters: [], leaves: [], glides: [], cut: false, drift: null };
    if (prev.chars.every((c, i) => c === next.chars[i] && prev.colors[i] === next.colors[i])) return none;
    // Whole sprites first; then, of what is left (a ball touching a paddle
    // of its colour makes one shape with it), runs of one kind of glyph,
    // then of one glyph, then what moved with the world in a new pose.
    const glides = [];
    let world = null; // the shift several objects took in this frame
    let p = prev;
    let n = next;
    for (const by of ["sprite", "kind", "glyph"]) {
      const before = objects(p, cols, by);
      const after = objects(n, cols, by);
      const m = match(before, after, world || drift);
      if (!world && m.most >= 2) world = m.shift;
      if (by === "glyph") edges(prev, next, before, after, m, world || drift, cols, movers);
      glides.push(...m.glides);
      if (m.taken.size === before.length && m.matched.size === after.length) return { ...none, glides, drift: world };
      p = without(p, m.taken);
      n = without(n, m.matched);
    }
    glides.push(...poses(p, n, world || drift, cols));

    let total = 0;
    for (const c of next.chars) if (c !== " ") total++;
    const result = planCells(p, n, cols, total);
    if (result.cut) return result;
    result.glides = glides;
    result.drift = world;
    return result;
  }

  // planCells works out what each changed cell did. total is how many
  // pieces the whole frame has, for the cut.
  function planCells(prev, next, cols, total) {
    const result = { still: [], moves: [], grows: [], shrinks: [], enters: [], leaves: [], glides: [], cut: false };
    const same = (i) => prev.chars[i] === next.chars[i] && prev.colors[i] === next.colors[i];
    const key = (f, i) => f.chars[i] + "\u0000" + f.colors[i];
    const appeared = [];
    const vanished = [];

    for (let i = 0; i < next.chars.length; i++) {
      const was = prev.chars[i] !== " ";
      const is = next.chars[i] !== " ";
      if (same(i)) {
        if (is) result.still.push(i);
        continue;
      }
      if (is) (textAt(next, i, cols) ? result.still : appeared).push(i);
      if (was && !textAt(prev, i, cols)) vanished.push(i);
    }

    // The nearest cell in a straight line, within REACH, that holds the same
    // piece in both frames, past only pieces like it that also changed: a
    // snake cell drawn two characters wide slides out or in whole.
    const unchangedNeighbour = (f, i, changed) => {
      const x = i % cols;
      const open = [[-1, 0], [1, 0], [0, -1], [0, 1]]; // a way is closed once blocked
      for (let n = 1; n <= REACH; n++) {
        for (let k = 0; k < open.length; k++) {
          if (!open[k]) continue;
          const [dx, dy] = open[k];
          const j = i + n * (dx + dy * cols);
          const like = x + n * dx >= 0 && x + n * dx < cols && j >= 0 && j < f.chars.length && key(f, j) === key(f, i);
          if (like && same(j)) return j;
          if (!like || !changed.has(j)) open[k] = null;
        }
      }
      return -1;
    };

    const appearedSet = new Set(appeared);
    const vanishedSet = new Set(vanished);
    const looseIn = [];
    for (const i of appeared) {
      const from = unchangedNeighbour(next, i, appearedSet);
      if (from >= 0) result.grows.push({ at: i, from });
      else looseIn.push(i);
    }
    const looseOut = [];
    for (const i of vanished) {
      const to = unchangedNeighbour(prev, i, vanishedSet);
      if (to >= 0) result.shrinks.push({ at: i, to });
      else looseOut.push(i);
    }

    // Pair the remaining pieces of one shape and colour, nearest first and
    // straight before diagonal. dy is how far, in cells, the piece starts
    // below the cell it is drawn from, for half-cell glyphs.
    const pairs = [];
    for (const to of looseIn) {
      for (const from of looseOut) {
        if (shape(next.chars[to]) !== shape(prev.chars[from]) || next.colors[to] !== prev.colors[from]) continue;
        const dx = Math.abs((to % cols) - (from % cols));
        const dy = Math.abs(Math.floor(to / cols) + offset(next.chars[to]) - Math.floor(from / cols) - offset(prev.chars[from]));
        if (Math.max(dx, dy) <= REACH) pairs.push({ from, to, d: Math.max(dx, dy), straight: dx + dy });
      }
    }
    pairs.sort((a, b) => a.d - b.d || a.straight - b.straight);
    const taken = new Set();
    for (const { from, to } of pairs) {
      if (taken.has("f" + from) || taken.has("t" + to)) continue;
      taken.add("f" + from);
      taken.add("t" + to);
      result.moves.push({ from, to, dy: offset(prev.chars[from]) - offset(next.chars[to]) });
    }
    // What is left changed in place (a piece locking, a colour change) or
    // came and went on its own.
    const changed = new Set(looseOut.filter((i) => !taken.has("f" + i)));
    for (const i of looseIn) {
      if (taken.has("t" + i)) continue;
      if (changed.delete(i)) result.still.push(i);
      else result.enters.push(i);
    }
    result.leaves.push(...changed);
    if (result.enters.length + result.leaves.length > Math.max(4, total * CUT)) {
      return { still: indices(next), moves: [], grows: [], shrinks: [], enters: [], leaves: [], glides: [], cut: true };
    }
    // Only a lone piece scales in or out. One beside others is a change of
    // shape (a runner ducking, a column coming in by a wall): it just changes.
    const lone = (f, i) => {
      const x = i % cols;
      for (let dy = -1; dy <= 1; dy++) {
        for (let dx = -1; dx <= 1; dx++) {
          const j = i + dy * cols + dx;
          if ((dx || dy) && x + dx >= 0 && x + dx < cols && j >= 0 && j < f.chars.length && f.chars[j] !== " ") return false;
        }
      }
      return true;
    };
    const enters = result.enters;
    result.enters = enters.filter((i) => lone(next, i));
    result.still.push(...enters.filter((i) => !lone(next, i)));
    result.leaves = result.leaves.filter((i) => lone(prev, i));
    return result;
  }

  function indices(frame) {
    const out = [];
    for (let i = 0; i < frame.chars.length; i++) if (frame.chars[i] !== " ") out.push(i);
    return out;
  }

  // frame turns the text a game presents into one entry per cell.
  function frame(text, colors, cols, rows) {
    const chars = new Array(cols * rows).fill(" ");
    const lines = text.split("\n");
    for (let y = 0; y < Math.min(rows, lines.length); y++) {
      const line = Array.from(lines[y]);
      for (let x = 0; x < Math.min(cols, line.length); x++) chars[y * cols + x] = line[x];
    }
    return { chars, colors: new Uint8Array(colors) };
  }

  // A track follows the pieces of a game across its frames. Each piece
  // travels at its own pace, the average of the gaps between its last steps,
  // so a piece stepping every 100 ms glides without stops while another
  // steps every 30 ms, and one piece moving never cuts short the glide of
  // another. Games step on whole ticks, so a steady piece steps at uneven
  // gaps (150, 200, 150 ms): a glide lasts a little longer than the pace
  // (LEAD), and a piece that moves again before it arrives sets off from
  // where it is drawn, so it neither stops between steps nor lurches. A
  // piece that was resting glides at the usual pace. The tail of a sliding
  // piece follows its last slide the same way, so it never trails behind.
  //
  // Places are in cells: x, y of the cell's top left corner, and a scale.
  const STEP_MIN = 30; // ms: a faster piece still glides at this pace
  const STEP_MAX = 200; // ms: a piece that waited longer than this, and two paces, was resting
  const LEAD = 1.25; // a glide lasts this many paces

  function track() {
    const t = {
      frame: null, // the latest frame
      pieces: new Map(), // cell -> piece on its way there, drawn instead of the frame's cell
      ghosts: [], // pieces gone from the frame, sliding or shrinking out
      arrived: new Map(), // cell -> { at, pace, sure }: when the piece there arrived, its pace, measured or not
      tick: 120, // ms, the usual step, for a piece with no previous one
      drift: null, // the shift most objects took last time, in half cells
      movers: new Set(), // the looks of what has moved
    };

    t.reset = () => {
      t.frame = null;
      t.pieces = new Map();
      t.ghosts = [];
      t.arrived = new Map();
      t.tick = 120;
      t.drift = null;
      t.movers = new Set();
    };

    // update takes the next frame at time now (ms). It reports whether the
    // frame cut instead of moving.
    t.update = (next, cols, now) => {
      const prev = t.frame;
      t.frame = next;
      if (!prev) return false;
      const p = plan(prev, next, cols, t.drift, t.movers);
      if (p.cut) {
        t.pieces = new Map();
        t.ghosts = [];
        t.arrived = new Map();
        return true;
      }
      if (p.drift) t.drift = p.drift;
      for (const g of p.glides) for (const i of g.cells) t.movers.add(next.chars[i] + "\u0000" + next.colors[i]);
      const cell = (i) => [i % cols, Math.floor(i / cols)];
      const same = (i) => prev.chars[i] === next.chars[i] && prev.colors[i] === next.colors[i];
      const pieces = new Map();
      const arrived = new Map();
      // An unchanged cell keeps the piece on its way there.
      for (let i = 0; i < next.chars.length; i++) {
        if (next.chars[i] === " " || !same(i)) continue;
        if (t.pieces.has(i)) pieces.set(i, t.pieces.get(i));
        if (t.arrived.has(i)) arrived.set(i, t.arrived.get(i));
      }
      // pace is the pace of the piece now leaving cell i.
      // It says whether the pace was measured: a first one only guesses.
      const pace = (i) => {
        const a = t.arrived.get(i);
        if (a === undefined || now - a.at > Math.max(STEP_MAX, 2 * a.pace)) return [t.tick, false];
        const d = Math.max(STEP_MIN, now - a.at);
        t.tick = 0.7 * t.tick + 0.3 * d;
        return [a.sure ? 0.75 * a.pace + 0.25 * d : d, true];
      };
      // start is where the piece leaving cell i is drawn now.
      const start = (i, dy = 0) => {
        const a = t.pieces.get(i);
        if (a) return place(a, now);
        const [x, y] = cell(i);
        return { x, y: y + dy, scale: 1 };
      };
      const piece = (f, i, from, to, duration, s0 = 1, s1 = 1) => ({
        char: f.chars[i], color: f.colors[i],
        x0: from.x, y0: from.y, x1: to[0], y1: to[1], s0, s1, start: now, duration,
      });
      let usual = 0;
      const paces = new Map(); // a piece's look -> how long it glides this frame
      const look = (f, i) => f.chars[i] + "\u0000" + f.colors[i];
      // A whole object glides together, setting off from where it is drawn.
      const outs = [];
      for (const g of p.glides) {
        const [v, sure] = pace(g.from.find((i) => t.arrived.has(i)));
        usual = usual || v;
        let lag = [0, 0];
        let was = null; // the clip of an object still coming in
        for (const i of g.from) {
          const a = t.pieces.get(i);
          if (!a) continue;
          const q = place(a, now);
          lag = [q.x - a.x1, q.y - a.y1];
          was = a.clip || null;
          break;
        }
        // An object that was coming in stays within its cells and the ones
        // it was drawn in until it is clear of the edge.
        const clip = was ? cover(cover(was, g.clip), box([...g.cells, ...g.from], cols)) : g.clip;
        for (const i of g.cells) {
          const [x, y] = cell(i);
          pieces.set(i, { ...piece(next, i, { x: x - g.dx + lag[0], y: y - g.dy + lag[1] }, [x, y], v * LEAD), clip });
          arrived.set(i, { at: now, pace: v, sure });
        }
        for (const i of g.out) {
          const [x, y] = cell(i);
          outs.push({ ...piece(prev, i, { x: x + lag[0], y: y + lag[1] }, [x + g.dx, y + g.dy], v * LEAD), clip });
        }
      }
      for (const { from, to, dy } of p.moves) {
        const [v, sure] = pace(from);
        usual = usual || v;
        pieces.set(to, piece(next, to, start(from, dy), cell(to), v * LEAD));
        arrived.set(to, { at: now, pace: v, sure });
      }
      for (const { from, at } of p.grows) {
        const [v, sure] = pace(from);
        usual = usual || v;
        paces.set(look(next, at), v);
        pieces.set(at, piece(next, at, start(from), cell(at), v * LEAD));
        arrived.set(at, { at: now, pace: v, sure });
      }
      usual = usual || t.tick;
      for (const i of p.enters) {
        const [x, y] = cell(i);
        pieces.set(i, piece(next, i, { x, y }, [x, y], usual, 0, 1));
        arrived.set(i, { at: now, pace: usual });
      }
      const ghosts = t.ghosts.filter((g) => now < g.start + g.duration);
      ghosts.push(...outs);
      // The back of a sliding piece keeps pace with its front, and sets off
      // from where its last slide has got to.
      for (const { at, to } of p.shrinks) {
        const k = ghosts.findIndex((g) => g.into === at);
        const from = k >= 0 ? place(ghosts.splice(k, 1)[0], now) : start(at);
        const v = paces.get(look(prev, at)) || usual;
        ghosts.push({ ...piece(prev, at, from, cell(to), v * LEAD), into: to });
      }
      for (const i of p.leaves) {
        const from = start(i);
        ghosts.push(piece(prev, i, from, [from.x, from.y], usual, from.scale, 0));
      }
      t.pieces = pieces;
      t.arrived = arrived;
      t.ghosts = ghosts;
      return false;
    };

    // settle drops the pieces that have arrived by now and reports whether
    // any is still on its way.
    t.settle = (now) => {
      for (const [i, a] of t.pieces) if (now >= a.start + a.duration) t.pieces.delete(i);
      t.ghosts = t.ghosts.filter((g) => now < g.start + g.duration);
      return t.pieces.size > 0 || t.ghosts.length > 0;
    };

    return t;
  }

  // place is where a travelling piece is drawn at time now.
  function place(a, now) {
    const p = a.duration > 0 ? Math.min(1, Math.max(0, (now - a.start) / a.duration)) : 1;
    return { x: a.x0 + (a.x1 - a.x0) * p, y: a.y0 + (a.y1 - a.y0) * p, scale: a.s0 + (a.s1 - a.s0) * p };
  }

  return { plan, frame, track, place, REACH, CUT };
})();

if (typeof module !== "undefined") module.exports = Motion;
