package scan

import (
	"math/rand"
	"testing"
)

// solve plays the disk as a careful player would, from what the screen
// shows: a number whose unscanned neighbours are all corrupted marks them,
// a number whose corrupted neighbours are all marked clears the rest, and
// with no such deduction it guesses a random unscanned sector. It returns
// whether the disk was cleared.
func solve(g *Game, rng *rand.Rand) bool {
	marked := map[Cell]bool{}
	tap(g, Cell{g.Cols() / 2, g.Rows() / 2})
	for !g.Lost() && !g.Clearing() {
		progress := false
		for row := range g.Rows() {
			for col := range g.Cols() {
				c := Cell{col, row}
				s := g.Sector(c)
				if !s.Scanned || s.Count == 0 {
					continue
				}
				var hidden []Cell
				marks := 0
				for _, n := range g.neighbours(c) {
					switch {
					case marked[n]:
						marks++
					case !g.Sector(n).Scanned:
						hidden = append(hidden, n)
					}
				}
				switch {
				case len(hidden) > 0 && marks+len(hidden) == s.Count:
					for _, n := range hidden {
						marked[n] = true
					}
					progress = true
				case len(hidden) > 0 && marks == s.Count:
					for _, n := range hidden {
						tap(g, n)
					}
					progress = true
				}
			}
		}
		if !progress {
			var hidden []Cell
			for row := range g.Rows() {
				for col := range g.Cols() {
					if c := (Cell{col, row}); !g.Sector(c).Scanned && !marked[c] {
						hidden = append(hidden, c)
					}
				}
			}
			tap(g, hidden[rng.Intn(len(hidden))])
		}
	}
	return g.Clearing()
}

// A careful player clears most first disks, and the cleared disks lead on
// to the next one.
func TestACarefulPlayerClearsMostFirstDisks(t *testing.T) {
	const runs = 40
	cleared := 0
	for seed := int64(1); seed <= runs; seed++ {
		g := NewGame(Config{Rand: rand.New(rand.NewSource(seed))})
		if solve(g, rand.New(rand.NewSource(seed+1000))) {
			cleared++
			for range ClearDelay {
				g.Step(Input{})
			}
			if g.Disk() != 2 {
				t.Fatalf("seed %d: disk %d after clearing the first", seed, g.Disk())
			}
		}
	}
	if cleared < runs*6/10 {
		t.Fatalf("a careful player cleared %d of %d first disks, want at least 60%%", cleared, runs)
	}
}
