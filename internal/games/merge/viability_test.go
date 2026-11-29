package merge

import (
	"math/rand"
	"testing"
)

// Merge is turn-based, so no reflexes are needed; this shows that even a
// mindless player who keeps the big blocks in a corner (down, then left,
// then right, and up only when nothing else moves) gets well past the first
// blocks before the grid fills.
func TestACornerPlayerGetsPastTheFirstBlocks(t *testing.T) {
	for seed := int64(1); seed <= 5; seed++ {
		g := NewGame(Config{Rand: rand.New(rand.NewSource(seed))})
		for moves := 0; !g.Over() && moves < 100000; moves++ {
			for _, d := range []Dir{Down, Left, Right, Up} {
				if g.Slide(d) {
					break
				}
			}
		}
		if !g.Over() || g.Largest() < 128 || g.Score() < 1000 {
			t.Errorf("seed %d: over %v, top block %d, score %d", seed, g.Over(), g.Largest(), g.Score())
		}
	}
}
