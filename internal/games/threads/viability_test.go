package threads

import (
	"fmt"
	"strings"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
)

// order is one step of a level's solution: when a walker stands At, facing
// Dir, give it Job.
type order struct {
	At  grid.Point
	Dir int
	Job Job
}

// solutions has one scripted solution per level, in order.
var solutions = [][]order{
	{{At: pt(10, 7), Dir: 1, Job: JobDig}},
	{{At: pt(15, 10), Dir: 1, Job: JobBlock}},
	{{At: pt(12, 11), Dir: 1, Job: JobBuild}},
	{{At: pt(17, 6), Dir: 1, Job: JobBlock}, {At: pt(5, 6), Dir: -1, Job: JobDig}},
	{{At: pt(8, 11), Dir: 1, Job: JobBuild}, {At: pt(20, 11), Dir: 1, Job: JobDig}},
}

// Viability (S8): every level is cleared by its scripted solution, played
// through the player's input: the cursor is moved with arrow presses and
// a job is typed once the walker it is for is the selected one.
func TestEveryLevelIsClearedByItsScriptedSolution(t *testing.T) {
	if len(solutions) != len(Levels) {
		t.Fatalf("%d solutions for %d levels", len(solutions), len(Levels))
	}
	for i, orders := range solutions {
		t.Run(fmt.Sprintf("level %d", i+1), func(t *testing.T) {
			l := Levels[i]
			g := NewGame(Config{Levels: []Level{l}})
			next := 0
			for !g.Over() && g.Lives() == StartLives {
				var in Input
				if next < len(orders) {
					o := orders[next]
					in.Move = grid.Point{X: sign(o.At.X - g.Cursor().X), Y: sign(o.At.Y - g.Cursor().Y)}
					if s, ok := g.Selected(); ok && s.Pos == o.At && s.Dir == o.Dir {
						in.Job = o.Job
					}
				}
				left := g.Allowance(in.Job)
				g.Step(in)
				if in.Job != JobNone && g.Allowance(in.Job) == left-1 {
					next++
				}
			}
			if !g.Won() {
				t.Fatalf("lives %d, saved %d of %d, %d of %d orders given\n%s", g.Lives(), g.Saved(), l.Required, next, len(orders), picture(g))
			}
			if next != len(orders) {
				t.Fatalf("cleared after %d of %d orders: the solution is longer than needed", next, len(orders))
			}
			t.Logf("score %d", g.Score())
		})
	}
}

func sign(n int) int { return min(max(n, -1), 1) }

// picture is the level and its threads as text, for a failure report.
func picture(g *Game) string {
	var b strings.Builder
	for y := 0; y < g.Height(); y++ {
		for x := 0; x < g.Width(); x++ {
			p := pt(x, y)
			c := map[Tile]rune{Empty: ' ', Soft: '#', Metal: '=', Fork: 'F', Join: 'J', Fault: '^'}[g.Tile(p)]
			for _, t := range g.Threads() {
				if t.Pos == p {
					c = 'o'
				}
			}
			b.WriteRune(c)
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func TestNoLevelClearsItselfWithoutJobs(t *testing.T) {
	for i, l := range Levels {
		g := NewGame(Config{Levels: []Level{l}})
		for !g.Over() && g.Lives() == StartLives {
			g.Step(Input{})
		}
		if g.Won() {
			t.Fatalf("level %d clears with no jobs given", i+1)
		}
	}
}
