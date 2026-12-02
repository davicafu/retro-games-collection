package render

import (
	"reflect"
	"testing"
)

func TestHalfBlockPlacesAnObjectInHalfCellSteps(t *testing.T) {
	const sub = 100
	all := func(int, int) bool { return true }
	cases := []struct {
		name string
		x, y int
		free func(col, row int) bool
		want []HalfBlockCell
	}{
		{"upper half", 350, 501, all, []HalfBlockCell{{3, 5, '▀'}}},
		{"lower half", 350, 550, all, []HalfBlockCell{{3, 5, '▄'}}},
		{"left edge", 324, 501, all, []HalfBlockCell{{2, 5, '▝'}, {3, 5, '▘'}}},
		{"right edge", 375, 599, all, []HalfBlockCell{{3, 5, '▗'}, {4, 5, '▖'}}},
		{"left neighbour taken", 300, 501, func(col, _ int) bool { return col != 2 }, []HalfBlockCell{{3, 5, '▀'}}},
		{"right neighbour taken", 399, 501, func(col, _ int) bool { return col != 4 }, []HalfBlockCell{{3, 5, '▀'}}},
	}
	for _, c := range cases {
		if got := HalfBlock(c.x, c.y, sub, c.free); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: HalfBlock(%d, %d) = %v, want %v", c.name, c.x, c.y, got, c.want)
		}
	}
}
