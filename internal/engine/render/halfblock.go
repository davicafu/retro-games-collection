package render

// A HalfBlockCell is one cell of an object placed by HalfBlock.
type HalfBlockCell struct {
	Col, Row int
	Rune     rune
}

// HalfBlock places a one-cell object, such as a ball, at sub-cell position
// (x, y), sub units to a cell, in half-cell steps, so it glides instead of
// jumping a whole cell: a half block (▀ or ▄) in its own cell or, within a
// quarter cell of a column edge, two quarter blocks across that edge,
// unless free reports the neighbouring cell taken.
func HalfBlock(x, y, sub int, free func(col, row int) bool) []HalfBlockCell {
	col, row := x/sub, y/sub
	whole, left, right := '▀', '▘', '▝'
	if y%sub >= sub/2 {
		whole, left, right = '▄', '▖', '▗'
	}
	switch frac := x % sub; {
	case frac < sub/4 && free(col-1, row):
		return []HalfBlockCell{{col - 1, row, right}, {col, row, left}}
	case frac >= 3*sub/4 && free(col+1, row):
		return []HalfBlockCell{{col, row, right}, {col + 1, row, left}}
	}
	return []HalfBlockCell{{col, row, whole}}
}
