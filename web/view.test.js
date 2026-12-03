// Checks of the part of the grid shown on a phone. Run: node --test web/view.test.js
"use strict";

const test = require("node:test");
const assert = require("node:assert/strict");
const View = require("./view.js");

// chars is a cols×rows frame, blank but for the cells given as [x, y].
function chars(cols, rows, ...cells) {
  const out = new Array(cols * rows).fill(" ");
  for (const [x, y] of cells) out[y * cols + x] = "#";
  return out;
}

const whole = { x: 0, y: 0, cols: 44, rows: 26 };

test("the view is the cells drawn on, a cell to spare around them", () => {
  assert.deepEqual(View.around(whole, chars(44, 26, [15, 5], [28, 20]), 44, 26), { x: 14, y: 4, cols: 16, rows: 18 });
});

test("the cell to spare stops at the grid's edge", () => {
  assert.deepEqual(View.around(whole, chars(44, 26, [0, 0], [43, 25]), 44, 26), whole);
  assert.deepEqual(View.around(whole, chars(44, 26, [0, 3], [10, 3]), 44, 26), { x: 0, y: 2, cols: 12, rows: 3 });
});

test("a frame on the same cells keeps the view", () => {
  const view = { x: 14, y: 4, cols: 16, rows: 18 };
  assert.equal(View.around(view, chars(44, 26, [15, 5], [28, 20], [20, 10]), 44, 26), view);
});

test("a blank frame keeps the view", () => {
  const view = { x: 14, y: 4, cols: 16, rows: 18 };
  assert.equal(View.around(view, chars(44, 26), 44, 26), view);
});
