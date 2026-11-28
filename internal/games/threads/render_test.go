package threads

import (
	"fmt"
	"strings"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

// drawn renders g on an 80x24 screen and returns the playfield rows, their
// colours and the HUD row.
func drawn(t *testing.T, g *Game) (rows []string, colors [][]render.Color, hud string) {
	t.Helper()
	s := render.NewBufferScreen(80, 24)
	Draw(s, g)
	all, cs := s.Rows(), s.Colors()
	f := render.CenterFrame(s, 2*g.Width(), g.Height())
	if f.X+2*g.Width()+2 > 80 || f.Y+g.Height()+4 > 24 {
		t.Fatalf("a %dx%d level does not fit 80x24", g.Width(), g.Height())
	}
	for row := 0; row < g.Height(); row++ {
		x, y := f.Cell(0, row)
		rows = append(rows, string(all[y][x:x+2*g.Width()]))
		colors = append(colors, cs[y][x:x+2*g.Width()])
	}
	return rows, colors, string(all[f.Y])
}

// sprite is the two characters drawn for cell (x, y) and their colour.
func sprite(rows []string, colors [][]render.Color, x, y int) (string, render.Color) {
	return string([]rune(rows[y])[2*x : 2*x+2]), colors[y][2*x]
}

func TestDrawTheLevelTwoCharactersPerCell(t *testing.T) {
	l := level(
		"F  J ^",
		"##====",
	)
	l.Threads = 0
	g := newTestGame(l)
	g.threads = []Thread{{Pos: pt(1, 0), Dir: 1}, {Pos: pt(2, 0), Dir: -1}, {Pos: pt(5, 0), Job: JobBlock}}
	g.cursor = pt(4, 0)
	rows, colors, _ := drawn(t, g)
	for _, c := range []struct {
		x, y  int
		want  string
		color render.Color
	}{
		{0, 0, spriteFork, colorFork},
		{3, 0, spriteJoin, colorJoin},
		{0, 1, spriteSoft, colorSoft},
		{2, 1, spriteMetal, colorMetal},
		{1, 0, spriteWalkerRight, colorThread},
		{2, 0, spriteWalkerLeft, colorSelected},
		{4, 0, spriteCursor, colorCursor},
		{5, 0, spriteBlocker, colorThread},
	} {
		if got, color := sprite(rows, colors, c.x, c.y); got != c.want || color != c.color {
			t.Fatalf("cell (%d,%d) = %q in %v, want %q in %v\n%s", c.x, c.y, got, color, c.want, c.color, strings.Join(rows, "\n"))
		}
	}
	g.threads = nil
	rows, colors, _ = drawn(t, g)
	if got, color := sprite(rows, colors, 5, 0); got != spriteFault || color != colorFault {
		t.Fatalf("fault drawn %q in %v, want %q in %v", got, color, spriteFault, colorFault)
	}
	if colorFault != render.ColorRed || colorJoin != render.ColorYellow || colorSelected != render.ColorCyan || colorCursor != render.ColorCyan {
		t.Fatalf("hazards must be red, the join yellow, the selection and the cursor cyan")
	}
}

func TestDrawEveryJobItsOwnSprite(t *testing.T) {
	l := level(
		"      ",
		"======",
	)
	l.Threads = 0
	g := newTestGame(l)
	g.threads = []Thread{{Pos: pt(0, 0), Job: JobDig}, {Pos: pt(2, 0), Dir: 1, Job: JobBuild}, {Pos: pt(4, 0), Dir: -1, Job: JobBuild}}
	g.cursor = pt(5, 0)
	rows, colors, _ := drawn(t, g)
	for x, want := range map[int]string{0: spriteDigger, 2: spriteBuilderRight, 4: spriteBuilderLeft} {
		if got, _ := sprite(rows, colors, x, 0); got != want {
			t.Fatalf("cell (%d,0) = %q, want %q", x, got, want)
		}
	}
}

func TestEveryLevelAndItsHUDFitEightyByTwentyFour(t *testing.T) {
	for i, l := range Levels {
		t.Run(fmt.Sprintf("level %d", i+1), func(t *testing.T) {
			g := NewGame(Config{Levels: Levels})
			g.level = i + 1
			g.load()
			g.score = 99999
			_, _, hud := drawn(t, g)
			for _, want := range []string{
				fmt.Sprintf("Level %d", i+1),
				fmt.Sprintf("Saved 0/%d", l.Required),
				fmt.Sprintf("Dig %d", l.Dig),
				fmt.Sprintf("Block %d", l.Block),
				fmt.Sprintf("Build %d", l.Build),
				fmt.Sprintf("%d:%02d", l.Seconds/60, l.Seconds%60),
				"Score 99999",
				"♥♥♥",
			} {
				if !strings.Contains(hud, want) {
					t.Fatalf("HUD %q missing %q", hud, want)
				}
			}
		})
	}
}
