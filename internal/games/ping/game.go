// Package ping is the Pong-inspired game: a packet bounces between two
// links, yours at the bottom of an upright court and the rival's at the top.
package ping

import (
	"time"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/glide"
)

// TickPeriod is the real time one Step stands for; every per-tick constant
// below is tuned to it.
const TickPeriod = time.Second / 60

// SubCells is the number of fixed-point units per cell; all motion is integer.
const SubCells = 200

// Velocity is a speed in sub-cells per tick. Positive Y is down.
type Velocity struct{ X, Y int }

func (v Velocity) scaled(percent int) Velocity {
	return Velocity{X: v.X * percent / 100, Y: v.Y * percent / 100}
}

// Exit angles off a paddle, as magnitudes at base speed. At MaxSpeed every
// component stays below SubCells, so the ball moves at most one cell per
// axis per tick and never skips a paddle row.
var (
	Steep    = Velocity{X: 17, Y: 37}
	Diagonal = Velocity{X: 30, Y: 30}
	Shallow  = Velocity{X: 40, Y: 20}
)

const (
	CourtWidth  = 32
	CourtHeight = 18
	PaddleWidth = 7
	// PaddleGlide is how many ticks a paddle keeps sliding after a move key,
	// so key repeats join into one glide while the key is held.
	PaddleGlide = 6
	// PaddleSpeed is the glide speed in cells per glide.Unit ticks.
	PaddleSpeed = 67

	// RallySpeedup is how much faster, in percent, each return makes the
	// ball, up to MaxSpeed.
	RallySpeedup = 6
	MaxSpeed     = 220
	// ServeDelay is how long the ball waits in the middle before a serve.
	ServeDelay = 45

	PointsToWin = 7
	PointScore  = 10
	// SetBonus is scored for each set won, times the set's number.
	SetBonus = 100
)

// The rival. It reacts ReactDelay ticks after the ball turns towards it,
// then heads for where it predicts the ball will cross its line, off by up
// to ErrorFactor percent of the ball's sideways speed in cells. Both shrink
// by a step for each point played and SetStep steps for each set won.
const (
	AISpeed      = 45 // cells per glide.Unit ticks
	ReactDelay   = 24
	MinReact     = 6
	ErrorFactor  = 14
	MinError     = 5 // at MaxSpeed still up to 4 cells off: a flat fast ball can beat it
	SetStep      = 4
	ErrorPerStep = 2 // steps per point off the error factor
)

// Rand is the source of randomness: serves and the rival's aim.
type Rand interface {
	Intn(n int) int
}

// Input is the players' intent for one tick: each paddle's move is -1, 0
// or 1. Top is only read in a two-player match.
type Input struct {
	Bottom, Top int
}

// Config builds a Game. TwoPlayer puts a second player on the top paddle
// instead of the rival.
type Config struct {
	Rand      Rand
	TwoPlayer bool
}

// Game is the headless Ping simulation, advanced one tick at a time.
type Game struct {
	rng Rand
	two bool

	bottomX, topX  int // left columns of the paddles
	bottomGlide    glide.Glide
	topGlide       glide.Glide
	bx, by, vx, vy int // ball position and velocity in sub-cells
	serve          int // ticks until the serve; 0 while in play
	serveDown      bool
	speed          int // percent of the base speed
	pts            [2]int
	set            int
	score          int
	over           bool

	aiWait  int  // ticks before the rival reacts
	aiAimed bool // the rival has picked where to go for this ball
	aiCol   int  // the column the rival centres on
	aiAcc   int  // progress towards its next cell, in glide.Unit points
}

func NewGame(cfg Config) *Game {
	g := &Game{
		rng:         cfg.Rand,
		two:         cfg.TwoPlayer,
		bottomX:     (CourtWidth - PaddleWidth) / 2,
		topX:        (CourtWidth - PaddleWidth) / 2,
		bottomGlide: glide.Glide{Speed: PaddleSpeed, Ticks: PaddleGlide},
		topGlide:    glide.Glide{Speed: PaddleSpeed, Ticks: PaddleGlide},
		set:         1,
		serveDown:   true,
	}
	g.resetBall()
	return g
}

// Step advances the simulation by one tick. A finished match does not advance.
func (g *Game) Step(in Input) {
	if g.over {
		return
	}
	g.bottomX = slide(&g.bottomGlide, g.bottomX, in.Bottom)
	if g.two {
		g.topX = slide(&g.topGlide, g.topX, in.Top)
	} else {
		g.moveRival()
	}
	if g.serve > 0 {
		g.serve--
		if g.serve == 0 {
			g.launch()
		}
		return
	}
	g.moveBall()
}

func slide(gl *glide.Glide, x, move int) int {
	if move != 0 {
		gl.Press(move)
	}
	return clampPaddle(x + gl.Step())
}

func clampPaddle(x int) int { return min(max(x, 0), CourtWidth-PaddleWidth) }

// resetBall parks the ball in the middle until the next serve.
func (g *Game) resetBall() {
	g.bx, g.by = CourtWidth*SubCells/2, CourtHeight*SubCells/2
	g.vx, g.vy = 0, 0
	g.speed = 100
	g.serve = ServeDelay
}

// launch serves diagonally towards serveDown's side, left or right at random.
func (g *Game) launch() {
	dir := 1
	if g.rng != nil && g.rng.Intn(2) == 0 {
		dir = -1
	}
	g.vx, g.vy = dir*Diagonal.X, Diagonal.Y
	if !g.serveDown {
		g.vy = -g.vy
	}
}

// wallStep moves a coordinate one tick along x, bouncing off the side walls.
func wallStep(x, vx int) (int, int) {
	if nx := x + vx; nx >= 0 && nx < CourtWidth*SubCells {
		return nx, vx
	}
	return x, -vx
}

func (g *Game) moveBall() {
	g.bx, g.vx = wallStep(g.bx, g.vx)
	col, row := g.bx/SubCells, g.by/SubCells
	ny := g.by + g.vy
	switch {
	case ny < 0:
		g.point(true)
	case ny/SubCells >= CourtHeight:
		g.point(false)
	case g.vy > 0 && ny/SubCells == CourtHeight-1 && row < CourtHeight-1 && on(g.bottomX, col):
		g.bounce(g.bottomX, -1)
	case g.vy < 0 && ny/SubCells == 0 && row > 0 && on(g.topX, col):
		g.bounce(g.topX, 1)
	default:
		g.by = ny
	}
}

func on(paddleX, col int) bool { return col >= paddleX && col < paddleX+PaddleWidth }

// bounce sends the ball back off the paddle at paddleX, going up (-1) or
// down (1), faster than it came: the further from the centre it lands, the
// shallower; the exact centre keeps its sideways direction.
func (g *Game) bounce(paddleX, up int) {
	g.speed = min(g.speed+RallySpeedup, MaxSpeed)
	rel := 2*(g.bx/SubCells-paddleX) - (PaddleWidth - 1) // 0 at the centre
	angle := Steep
	switch abs(rel) * 3 / (PaddleWidth - 1) {
	case 2:
		angle = Diagonal
	case 3:
		angle = Shallow
	}
	angle = angle.scaled(g.speed)
	dir := sign(rel)
	if dir == 0 {
		dir = sign(g.vx)
		if dir == 0 {
			dir = 1
		}
	}
	g.vx, g.vy = dir*angle.X, up*angle.Y
}

// point scores for the bottom or the top, ends the set at PointsToWin and
// serves the next ball towards the side that lost the point.
func (g *Game) point(bottom bool) {
	if bottom {
		g.pts[0]++
		if !g.two {
			g.score += PointScore
		}
	} else {
		g.pts[1]++
	}
	g.serveDown = !bottom
	g.resetBall()
	if g.pts[0] < PointsToWin && g.pts[1] < PointsToWin {
		return
	}
	if g.two || g.pts[1] >= PointsToWin {
		g.over = true
		return
	}
	g.score += SetBonus * g.set
	g.set++
	g.pts = [2]int{}
	g.serveDown = true
}

// moveRival steers the top paddle when no second player does: back to the
// middle while the ball goes away, then, after reacting, to where it
// predicts the ball will cross its line.
func (g *Game) moveRival() {
	target := CourtWidth / 2
	switch {
	case g.serve > 0 || g.vy > 0:
		g.aiAimed, g.aiWait = false, g.reactDelay()
	case g.aiWait > 0:
		g.aiWait--
	case !g.aiAimed:
		g.aiCol = g.crossing(0) + g.aimError()
		g.aiAimed = true
	}
	if g.aiAimed {
		target = g.aiCol
	}
	centre := g.topX + PaddleWidth/2
	if centre == target {
		g.aiAcc = 0
		return
	}
	g.aiAcc += AISpeed
	if g.aiAcc >= glide.Unit {
		g.aiAcc -= glide.Unit
		g.topX = clampPaddle(g.topX + sign(target-centre))
	}
}

// steps is how far the match has gone: points played this set, plus
// SetStep for each set won.
func (g *Game) steps() int { return (g.set-1)*SetStep + g.pts[0] + g.pts[1] }

// reactDelay is how many ticks the rival waits before it goes for the ball.
func (g *Game) reactDelay() int { return max(MinReact, ReactDelay-g.steps()) }

// errorFactor is the rival's aiming error, in percent of the ball's
// sideways speed.
func (g *Game) errorFactor() int { return max(MinError, ErrorFactor-g.steps()/ErrorPerStep) }

// aimError is how many cells off the rival aims at this ball: a fast,
// flat ball is harder to read.
func (g *Game) aimError() int {
	e := abs(g.vx) * g.errorFactor() / 100
	if e == 0 || g.rng == nil {
		return 0
	}
	return g.rng.Intn(2*e+1) - e
}

// crossing is the column where the ball, as it moves now, reaches row.
func (g *Game) crossing(row int) int {
	x, vx, y := g.bx, g.vx, g.by
	for i := 0; i < CourtHeight*SubCells && g.vy != 0; i++ {
		if y/SubCells == row {
			break
		}
		x, vx = wallStep(x, vx)
		y += g.vy
		if y < 0 || y >= CourtHeight*SubCells {
			break
		}
	}
	return x / SubCells
}

// Paddles returns the left columns of your paddle and the top one.
func (g *Game) Paddles() (bottom, top int) { return g.bottomX, g.topX }

// Ball returns the ball position in sub-cells.
func (g *Game) Ball() (int, int) { return g.bx, g.by }

// BallCell returns the ball's cell (column, row).
func (g *Game) BallCell() (int, int) { return g.bx / SubCells, g.by / SubCells }

func (g *Game) Velocity() (int, int) { return g.vx, g.vy }

// Speed is the ball's speed in percent of the base speed.
func (g *Game) Speed() int { return g.speed }

// Points returns this set's points of the bottom and the top.
func (g *Game) Points() (bottom, top int) { return g.pts[0], g.pts[1] }

// Serving reports that the ball waits in the middle for its serve.
func (g *Game) Serving() bool { return g.serve > 0 }

// Set is the 1-based number of the set being played.
func (g *Game) Set() int        { return g.set }
func (g *Game) Score() int      { return g.score }
func (g *Game) Over() bool      { return g.over }
func (g *Game) TwoPlayer() bool { return g.two }

// BottomWon reports that the match ended with the bottom player ahead.
func (g *Game) BottomWon() bool { return g.over && g.pts[0] > g.pts[1] }

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func sign(n int) int {
	switch {
	case n > 0:
		return 1
	case n < 0:
		return -1
	}
	return 0
}
