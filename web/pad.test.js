// Checks of the touch d-pad. Run: node --test web/pad.test.js
"use strict";

const test = require("node:test");
const assert = require("node:assert/strict");
const Pad = require("./pad.js");

test("the middle of the pad holds no key", () => {
  assert.deepEqual(Pad.keys(5, -5, 100, true), []);
  assert.deepEqual(Pad.keys(0, 0, 100, false), []);
});

test("without diagonals the main direction wins", () => {
  assert.deepEqual(Pad.keys(-80, 30, 100, false), ["ArrowLeft"]);
  assert.deepEqual(Pad.keys(80, -30, 100, false), ["ArrowRight"]);
  assert.deepEqual(Pad.keys(20, -70, 100, false), ["ArrowUp"]);
  assert.deepEqual(Pad.keys(-20, 70, 100, false), ["ArrowDown"]);
  assert.deepEqual(Pad.keys(-60, -60, 100, false), ["ArrowLeft"]);
});

test("gliding games take diagonals as two keys", () => {
  assert.deepEqual(Pad.keys(60, -60, 100, true), ["ArrowUp", "ArrowRight"]);
  assert.deepEqual(Pad.keys(-60, -60, 100, true), ["ArrowLeft", "ArrowUp"]);
  assert.deepEqual(Pad.keys(-60, 60, 100, true), ["ArrowDown", "ArrowLeft"]);
  assert.deepEqual(Pad.keys(80, 10, 100, true), ["ArrowRight"]);
  assert.deepEqual(Pad.keys(-80, 10, 100, true), ["ArrowLeft"]);
});

test("sliding the finger presses the new keys and lets go of the old", () => {
  assert.deepEqual(Pad.change(["ArrowUp"], ["ArrowUp", "ArrowRight"]), { press: ["ArrowRight"], release: [] });
  assert.deepEqual(Pad.change(["ArrowUp", "ArrowRight"], ["ArrowDown"]), { press: ["ArrowDown"], release: ["ArrowUp", "ArrowRight"] });
  assert.deepEqual(Pad.change(["ArrowLeft"], []), { press: [], release: ["ArrowLeft"] });
});

test("a swipe on the board is the arrow of its main direction; a short one is a tap", () => {
  assert.equal(Pad.swipe(-60, 10, 24), "ArrowLeft");
  assert.equal(Pad.swipe(5, 40, 24), "ArrowDown");
  assert.equal(Pad.swipe(30, -31, 24), "ArrowUp");
  assert.equal(Pad.swipe(10, 10, 24), null);
});
