// The touch d-pad: which arrow keys a finger at (dx, dy) from the pad's
// centre holds. Within the dead zone in the middle it holds none. Games
// that glide take diagonals as two keys (thrust while turning); the others
// take the main direction only, as a keyboard's arrows would.
"use strict";

const Pad = (() => {
  const DEAD = 0.25; // of the radius

  function keys(dx, dy, radius, diagonals) {
    if (Math.hypot(dx, dy) < radius * DEAD) return [];
    if (!diagonals) {
      if (Math.abs(dx) >= Math.abs(dy)) return [dx < 0 ? "ArrowLeft" : "ArrowRight"];
      return [dy < 0 ? "ArrowUp" : "ArrowDown"];
    }
    // Eight sectors of 45°, the first centred on the right.
    const sector = Math.round(Math.atan2(dy, dx) / (Math.PI / 4));
    return [
      ["ArrowRight"], ["ArrowRight", "ArrowDown"], ["ArrowDown"], ["ArrowDown", "ArrowLeft"],
      ["ArrowLeft"], ["ArrowLeft", "ArrowUp"], ["ArrowUp"], ["ArrowUp", "ArrowRight"],
    ][(sector + 8) % 8];
  }

  // change is what to press and release to go from the keys held to next.
  function change(held, next) {
    return {
      press: next.filter((k) => !held.includes(k)),
      release: held.filter((k) => !next.includes(k)),
    };
  }

  // swipe is the arrow key of a finger's travel on the board, or null when it
  // travelled less than min pixels: a tap.
  function swipe(dx, dy, min) {
    if (Math.hypot(dx, dy) < min) return null;
    if (Math.abs(dx) > Math.abs(dy)) return dx < 0 ? "ArrowLeft" : "ArrowRight";
    return dy < 0 ? "ArrowUp" : "ArrowDown";
  }

  return { keys, change, swipe, DEAD };
})();

if (typeof module !== "undefined") module.exports = Pad;
