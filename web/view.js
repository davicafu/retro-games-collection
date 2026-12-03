// The part of a game's grid a phone shows: the cells the frame draws on,
// with a cell to spare around them, so they are as large as the screen
// allows. While playing that is the board; a menu or the help over it
// widens the view while open.
"use strict";

const View = (() => {
  // around returns the view it is given when the frame draws on the same
  // cells, or on none.
  function around(view, chars, gridCols, gridRows) {
    let [x0, y0, x1, y1] = [gridCols, gridRows, 0, 0];
    for (let i = 0; i < chars.length; i++) {
      if (chars[i] === " ") continue;
      const x = i % gridCols;
      const y = Math.floor(i / gridCols);
      [x0, y0, x1, y1] = [Math.min(x0, x), Math.min(y0, y), Math.max(x1, x + 1), Math.max(y1, y + 1)];
    }
    if (x1 === 0) return view;
    [x0, y0, x1, y1] = [Math.max(0, x0 - 1), Math.max(0, y0 - 1), Math.min(gridCols, x1 + 1), Math.min(gridRows, y1 + 1)];
    if (x0 === view.x && y0 === view.y && x1 - x0 === view.cols && y1 - y0 === view.rows) return view;
    return { x: x0, y: y0, cols: x1 - x0, rows: y1 - y0 };
  }

  return { around };
})();

if (typeof module !== "undefined") module.exports = View;
