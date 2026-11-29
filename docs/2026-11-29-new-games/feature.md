# Ten new games

Objective: build the ten games chosen in `docs/2026-11-28-next-plans/plan.md` item 6, each one playable in the terminal, the browser and on a phone.
Branch: `feat/tui-v2` · Delivery: `ask-on-risk`, one commit per game, nothing pushed until the user asks · Test runner: `go test ./internal/games/<game>/...`, then `go test ./...`, `node --test web/*.test.js`, `sh scripts/build-web.sh`

## Specs

- **S0 — Source.** Plan item 6. User (2026-11-28): "vale entonces mete el tron tambien y los 3 propuestos tambien"; (2026-11-29) "dale a los demas juegos". Each game is inspired by its genre only: own name, theme and art in the collection's network/computing theme; no names, characters, levels, sprites or sounds from the originals.
- **S1 — Collection conventions (every game).** *(assumption)* Package `internal/games/<name>` shaped like the others: `game.go` rules, `render.go`, `module.go` adapting to `internal/engine/session` (`Round`, plus `Helper`, `Ranked`, `OverTitler`), tests next to each. Real-time games tick at 60 per second (`TickPeriod = time.Second / 60`) with speeds pinned by tests; turn-based ones may have no clock, like Sokoban. Drawn in the common frame (`render.CenterFrame` + `Frame.Draw` HUD), fits 80×24. Colours: the player cyan, hazards red, pickups yellow. Pause, help, Game Over (Restart/Menu) and high scores come from the session. Injectable RNG, scripted input, headless tests, no sleeps.
- **S2 — Phone (every game).** *(assumption)* The game declares its width (`catalog.Game.Width`); a game up to 50 columns plays upright, a wider one sideways (touch S5). Narrow games (width ≤ 42) keep help lines ≤ 38 characters. Where the board is a grid of cells, a tap on a cell acts on it (`frame.Taps` through `render.Frame.At`, as Patch and Threads do). Swipes already arrive as arrows. Extra actions get touch buttons in the catalog.
- **S3 — Help (every game).** `Help()` explains the goal and the pieces as drawn on screen, and lists the keys, like the other games (user, 2026-11-28: "añade tambien a todos los juegos para que quede claro en todos").
- **S4 — Viability.** *(assumption)* Where a game can be lost by playing badly in real time, an autopilot or scripted test shows a sensible player can progress, like the other games' `viability_test.go`.
- **S5 — Launcher.** Each game appears in the TUI menu and the web launcher with its Like, description, controls, buttons and width; `play <name>` starts it; README roadmap lists it.

### The games *(names, themes and rules are assumptions until the user says otherwise)*

- **S6 — Scan (Minesweeper).** Scan a disk for corrupted sectors. Cursor over a grid; space (or a tap) scans a cell; a clean cell shows how many of its eight neighbours are corrupted, and a zero opens its neighbours in a cascade; the first scan is never corrupted. F flags a cell. A Flag button on touch switches taps between scanning and flagging, and the HUD shows which. Clearing every clean cell wins the disk; the next disk is larger or denser. Scanning a corrupted sector ends the run, showing all of them. Score from disks cleared and time.
- **S7 — Merge (2048).** Merge memory blocks. A 4×4 grid; an arrow or swipe slides every block that way, two equal blocks that meet merge into their sum, and a new block (2, sometimes 4) appears after every move that changed the grid. Score adds each merge's value; reaching 2048 is announced and play may go on; no move left ends it. U undoes the last move once.
- **S8 — Swap (Match-3).** Swap tokens in a grid of symbols. Select a token (cursor + space, or a tap) and swap it with a neighbour (an arrow, or a tap on the neighbour); a swap stands only if it lines up three or more of a kind, which clear, the tokens above fall and new ones drop in, and new lines clear again as a combo with a bonus. Runs against a timer that matches extend; ends when time runs out. Shuffle when no swap is left.
- **S9 — Route (Pipe Mania).** Route a data stream. A grid with a source; the next pieces are queued; space (or a tap) lays the next piece on the cursor cell, replacing an unflowed one at a cost. After a countdown the stream starts flowing through the pieces; the level passes once it has crossed the required number of pieces, and ends when the stream leaks out of an open end.
- **S10 — Ping (Pong / air hockey).** Paddles and a ball, against an AI that predicts where the ball goes, with two players on one keyboard as an option.
- **S11 — Trace (Tron).** Light-cycle style: you and rivals leave walls behind; an AI that hunts; two players on one keyboard as an option.
- **S12 — Partition (Qix).** Claim area by drawing lines; fill and measure the enclosed regions; enemies roam the open area.
- **S13 — Burst (Puzzle Bobble).** Aim and shoot that bounces off the walls; a hex grid; clusters of three or more of a colour pop, and what hangs from them falls.
- **S14 — Firewall (tower defense).** Place defences beside the path traffic takes to a server; waves, an economy.
- **S15 — Root (roguelike).** Procedural directory dungeons, turn-based moves and a field of view.

## Tasks

| ID | Specs | Route | Status | Evidence |
|---|---|---|---|---|
| T1 | S1–S4, S6 | delegated (parallel units: four new packages with disjoint edit surfaces) | done | `internal/games/scan`: rules, render, module, help and viability tests (a solver that sees only the screen clears 31/40 first disks, threshold 60%); RED seen against skeletons, viability and help width written after. Width 47 (plays upright). M switches taps and space between scanning and flagging (Flag button). Catalog entry, README; pty 80×24: HUD shows SCAN, "[?] help", "[m] mode". |
| T2 | S1–S4, S7 | delegated (parallel units) | done | `internal/games/merge`, 20 tests (rules, render, module, help, viability: a corner player reaches a 128 block and 1000 points over 5 seeds); RED seen against stubs, viability written after the rules. Width 39. Catalog entry, README; pty 80×24 `play merge`: board, "[?] help", "[u] undo". |
| T3 | S1–S4, S8 | delegated (parallel units) | done | `internal/games/swap`: 8×8 board, 60 s timer extended by matches, cascades over ticks, combos, shuffle; tap selects and a tap on a neighbour swaps. RED seen for the rules against a stub, render/module RED as a compile failure. Viability: one swap per second lasts 508–660 s over 5 seeds (threshold 90 s). Board 34 columns, declared Width 42 for the help box. Catalog entry, README; pty 80×24: "[?] help", "[space] select", Score. |
| T4 | S1–S4, S9 | delegated (parallel units) | done | `internal/games/route`: 10×8 grid, queue of 5, countdown, stream filling in thirds, crosses crossed twice for a bonus, replace at a cost, F starts the flow now and fast. RED as a compile failure only; three rules broken on purpose to check the tests (one dead check found and removed). Viability: a scripted player passes 3 levels in 30/30 seeds (threshold 27). Width 38. Catalog entry, README; pty 80×24: "[?] help", "[f] flow now", the queue. |
| T5 | S5 for T1–T4 | inline (parent: catalog, README, shared tests) | done | Each game wired in its own commit (c209b1b Merge, 64806a8 Scan, 9f24e41 Swap, Route). Menu descriptions kept under the menu width. `go test ./...`, 14 node tests and the wasm build pass. Not tried in the browser or on a phone. |
| T6–T11 | S1–S5, S10–S15 | next batches | pending | |

Risk: none of items 1–5 for new packages; item 3 only if the catalog entries change existing ones. Routing: one package per game, so the writers share no file; the parent owns the catalog, README and git.

## Log

- **L1** (2026-11-29, user): "dale a los demas juegos"
- **L2** (2026-11-29): first batch of four puzzle games that fit a phone upright: Scan, Merge, Swap, Route. Next: Ping, Trace, Partition, Burst; then Firewall and Root.
