# Fork (new game)

Objective: Bomberman-inspired maze game: timed bombs that explode in a cross, break walls and set each other off. Adds timed events, chain reactions and a map that breaks apart.
Branch: `feat/web-app` · Delivery: `ask-on-risk`, uncommitted until the user asks · Test runner: `go test ./internal/games/fork/...`, then `go test ./...`

## Specs

- **S0 — Source.** Plan `docs/2026-11-28-next-plans/plan.md` item 5. User: "vale, me parecen bien los 3 juegos, bomberman me encantaba de pequeño" and (2026-11-28) "de paso mete ya los nuevos juegos". Inspired by the genre only: own name, theme and art, network/computing theme like the rest of the collection; no names, characters, levels, sprites or sounds from Bomberman.
- **S1 — Theme.** *(assumption)* You are a rogue process loose in a server's memory grid. You drop fork bombs that blow up in a cross; they break cache blocks and wipe out the watchdog daemons hunting you.
- **S2 — Grid.** *(assumption)* A fixed arena of odd width and height with solid pillars on every other cell (even column and row), a solid border, and breakable cache blocks placed at random on the rest, keeping the player's start corner and its two neighbours clear. Each cell is drawn two columns wide.
- **S3 — Player.** *(assumption)* Moves cell to cell in four directions at a fixed speed while a direction is held (a tap moves one cell); cannot walk through pillars, blocks or bombs (except the bomb it is standing on).
- **S4 — Bombs.** *(assumption)* Space drops a bomb on the player's cell if it has one left (1 at the start). It explodes after about 2.5 s in a cross of `range` cells (2 at the start) for about 0.5 s. A blast stops at a pillar, destroys the first block it reaches and stops there, sets off any bomb it reaches at once (chain reaction), and kills the player and any daemon it touches.
- **S5 — Daemons.** *(assumption)* Enemies wander the open cells, changing direction at junctions and when blocked; touching one costs a life. Later levels add more and faster daemons, and a kind that chases the player when it can see it in a straight line.
- **S6 — Power-ups.** *(assumption)* Some blocks hide a power-up shown once the block breaks: +1 bomb or +1 range. Walking over it collects it; a blast destroys it.
- **S7 — Levels, lives and score.** *(assumption)* 3 lives; losing one restarts the level's positions with destroyed blocks kept. Clearing every daemon opens the exit port hidden under a block (or in the far corner); reaching it starts the next level. Score: block 10, daemon 100 (doubling for each one in the same chain), level bonus.
- **S8 — Controls.** Arrows/WASD move, space drops a bomb. Two players on one keyboard is out of scope for now.
- **S9 — Collection conventions.** *(assumption)* Package `internal/games/fork` with the same shape as the other games (`game.go` rules, `render.go`, `module.go` adapting to `internal/engine/session`, tests). 60 ticks per second (`TickPeriod = time.Second / 60`), real-time speeds pinned by tests. Drawn in the common frame (`render.CenterFrame` + `Frame.Draw` HUD) and fits 80×24. Colours: the player cyan, hazards red, pickups and the player's shots yellow. Pause, Game Over (Restart/Menu) and high scores come from `internal/engine/session`. Injectable RNG, scripted input, headless tests, no sleeps.
- **S10 — Viability.** User on Botnet: "tienen que ser viables". *(assumption)* An autopilot test shows the first levels can be cleared, like the other games' `viability_test.go`.
- **S11 — Launcher.** *(assumption)* "Fork" appears in the TUI menu and the web launcher with Like "Bomberman", its description and controls; `play fork` starts it.

## Tasks

| ID | Specs | Route | Status | Evidence |
| --- | --- | --- | --- | --- |
| T1 | S1–S10 | delegated (parallel units: three new games with disjoint edit surfaces) | done (uncommitted) | `internal/games/fork`: RED observed before each slice (S2, S3, S4, S5, S6, S7, S9 render, S8/S9 module), then GREEN; 33 tests pass; viability autopilot clears 3 levels in 28/30 seeds (threshold 26), see L3 |
| T2 | S11 | inline (parent) | done (uncommitted) | `internal/catalog/catalog.go`: entry between Defrag and Patch, Like "Bomberman", glides on the four arrows; `runForkGame`; README roadmap and `play fork`. `go test ./...`, wasm build and motion tests pass. |

## Log

- **L1** (2026-11-28, user): "1. ha mejorado con respecto a antes pero creo que es mejorable asi que actualizalo si va a mejroar, y de paso mete ya los neuvos juegos / debris hacemos la primera opcion que me das"
- **L2** Earlier approval (2026-11-28, user): "vale, me parecen bien los 3 juegos, bomberman me encantaba de pequeño, redacta todo en lproximos planes, porque voy a limpiar contexto". Name and theme chosen by the agent, to be confirmed by the user.
- **L3** (2026-11-28, T1 writer) Built `internal/games/fork` (`game.go`, `render.go`, `module.go`, tests). Test-first per slice: each slice's tests were run and seen failing on assertions (arena generation, walking, bombs/blasts/chains, daemons, power-ups, lives/exit/score, drawing, round/module) before the code that made them pass. Choices made where the specs say *(assumption)*:
  - Arena 31×13 with border (29×11 inside, drawn 58×11 in a 60×15 frame, fits 80×24); 30% of free cells start as blocks (40% made the autopilot need ~3.5 min a level); daemons start at least 8 steps from the start corner; 3 blocks hide a power-up, 1 hides the exit (far corner when there are no blocks).
  - Walking reuses `engine/glide` like Rack: 6 cells/s (`WalkSpeed` 10, `WalkGlide` 4, so a tap is one cell). Fuse 150 ticks (2.5 s), blast 30 ticks (0.5 s). A blast stops at a bomb it sets off; it destroys power-ups on the floor but never the exit; blocks break after the whole chain, so items they hide survive it.
  - Daemons step a cell every `30-3(level-1)` ticks (min 15); level n has `min(2+n,6)` wanderers and `min(n-1,4)` chasers. Chasers see along open floor; bombs and blocks block sight and movement. Daemons walk into blasts.
  - Losing a life keeps broken blocks, power-ups collected and daemons killed; survivors go back to their start cells. Nothing moves until the player's first input of a life (READY banner), like Leak. Power-ups carry over to the next level. Level bonus is 500 × the level cleared. "Same chain" means the explosions resolved on one tick.
  - End title "PROCESS KILLED". Sprites: player `▐▌` cyan, daemons `▚▞`/`▛▜` red, blast `▓▓` red, bomb `◖◗` yellow, power-ups `B+`/`R+` yellow, exit `[]` (green once open), pillars `██`, blocks `░░`.
  - Viability: autopilot (in `viability_test.go`) flees predicted blasts and daemons, takes the open exit, then power-ups, then the nearest cell worth bombing it can escape from. Measured over seeds 1–30, 10 min cap: 28/30 clear 3 levels (~2.5 min a level); threshold set to 26. Deaths seen are daemons catching it, mostly chasers.
  - Verification: `go test ./internal/games/fork/...` → `ok ... 8.5s`; `go vet ./internal/games/fork/...` clean; `gofmt -l internal/games/fork` empty. Not run: `go test ./...` (other writers mid-edit). Catalog registration is T2.
