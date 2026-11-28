# Next plans

What comes after the game-polish round, agreed with the user on 2026-11-28, written so a fresh session can pick it up without the conversation.
Branch: `feat/web-app` · Nothing is committed: every change since `9b30ca2` (web app, motion rework, game polish) waits for the user's explicit yes to commit.

## Where things stand

- **Game polish** ([feature doc](../2026-11-28-game-polish/feature.md)): T1, T3, T4 and T5 are done; T2 is done for Leak and waits for a decision for Debris (item 1 below). All of it is uncommitted.
- **Checks:** `go test ./...` passes and `GOOS=js GOARCH=wasm go build ./cmd/web` builds. Motion tests: `node --test web/motion.test.js`.
- **Try it in the browser:** `./scripts/build-web.sh && go run ./cmd/webserve`, then open http://127.0.0.1:8080.
- **Open in the web:** Leak is drawn up to about a cell behind the game, so a very late turn press can still miss.
- **Do not stage `.atl/skill-registry.md`.** It is not part of this work.

## 1. Debris: one tap turns one drawn direction (done 2026-11-28, see game-polish T2)

The user prefers this option: "creo que es meojr la primera opcoin proque va con los controles y recrea mejor ese tipo de juego no?"

**What it does.** The drone has 32 headings but is drawn in only 8 directions. With this option, a tap from rest turns it to the next drawn direction, so every tap shows. Holding the key still turns smoothly through all 32 headings.

**What it costs.** Taps can only aim the 8 drawn directions; aiming between them needs a held key. An autopilot that holds the turn key (repeating every 2 ticks, like the web) and fires when within one heading clears 3 waves in:

| Controls | Games cleared |
|---|---|
| Current | 21 of 30 |
| Tap to next direction | 14 of 30 |

The viability test (`TestAutopilotClearsTheFirstWaves`) asks for 27 of 30.

**Question to the user (unanswered):** keep the tap option and accept harder aiming, lowering the test threshold to what was measured (about 12 of 30)? Or make the first waves slightly slower to make up for it?

**The code.** It is parked in [`debris-tap.patch`](debris-tap.patch); apply it with `git apply`. The patch has three known failures to fix before it can land:
- `TestATurnTapTurnsToTheNextDrawnDirectionThenStops`: after the jump, the glide that `Press` starts turns one more heading (4 → 5). The jump must not be followed by that extra glide step, but a held key's repeats must still find the glide moving.
- `TestRoundMapsKeysToTurnThrustAndFire` (`module_test.go`): it expects heading 1 after a right tap. With the tap option it should expect 4.
- `TestAutopilotClearsTheFirstWaves`: 14 of 30 against 27. It depends on the decision above.

## 2. Visual effects

The user's limit: "nada que sobre cargue". Effects are short and few: one or two frames on a hit, for example:
- a Breach block breaking;
- an antivirus going down in Botnet;
- a Debris piece splitting;
- sectors clearing in Defrag.

Each game's `render.go` draws them, so they show in both the TUI and the web. Which effects, and in which games, is to be agreed in that feature's doc.

## 3. Sound with a mute key

The user wants sound with the `m` key to mute and unmute it.

**Proposal, still to confirm with the user:**
- **Web only.** Short sounds made with Web Audio, with no audio files.
- **The `m` key** mutes and unmutes, and the browser remembers the choice in `localStorage`.
- **The TUI stays silent.** A terminal can only ring its bell, and many terminals silence it. Real sound would need a new audio dependency, with differences between operating systems.
- **The `m` key is free** in every game except Hack, where the player types text. In Hack, `m` keeps typing.

## 4. Touch controls

There are none yet, and the web was meant to be played on the phone too. The user will take this up when the mobile work starts: "los controles tactiles si, son una de las cosas para la implementación en mobile, asi que tengo en cuenta". It is not scheduled yet.

## 5. Three new games (built 2026-11-28: Fork, Patch, Threads; see their feature docs)

The user approved all three: "vale, me parecen bien los 3 juegos, bomberman me encantaba de pequeño".

Each one is inspired by the genre only, with its own name, theme and art, like the rest of the collection (network and computing themes: Breach, Botnet, Leak, Packet…). Each gets its own feature doc in `docs/<date>-<game>/` when it starts.

| Inspired by | How it plays | What it adds to the engine |
|---|---|---|
| Bomberman (1983) | Maze; bombs on a timer explode in a cross, break walls and set each other off; enemies move around | Timed events, chain reactions, a map that breaks apart, and maybe two players on one keyboard |
| Missile Command (1980) | Defend the bases by picking the point on screen where your shot explodes; explosions grow and chain | Aiming at a point with a pointer or a finger (input the engine does not have; it is the base for touch controls) and growing blast areas |
| Lemmings (1991) | A crowd walks on its own; the player gives individuals jobs (dig, block, build steps) to bring enough of them to the exit | Many autonomous characters, terrain that can be dug and built, and selecting one character |

Suggested order, for the user to confirm:
1. **Bomberman.** It runs on the current grid and input, and it is the user's favourite.
2. **Missile Command.** It comes with pointer input, which item 4 needs too.
3. **Lemmings.** It is the largest of the three.

Frogger was dropped. It shares its lanes with Packet. What it has on top (moving freely in four directions, lanes moving sideways, being carried on the river) adds little to the engine.

## 6. More games (chosen 2026-11-28)

The user picked ten more, all strong on a phone. Each is inspired by the genre only, with its own name and theme, like the rest.

| Inspired by | What it adds to the engine |
|---|---|
| Minesweeper | Deduction and cascading reveal; a pointer-first game |
| 2048 | Slide and merge on swipes |
| Match-3 (Bejeweled) | Swapping pieces, cascades and combos |
| Tower defense | Placing defences, paths, an economy; fits the network theme |
| Pipe Mania | Connecting a route before the flow reaches it |
| Pong / air hockey | An opponent that predicts trajectories; two players on one screen |
| Tron (light cycles) | Rivals that leave walls behind; an AI that hunts, two players on one screen |
| Qix | Claiming areas by drawing lines; filling and measuring regions |
| Puzzle Bobble | Aimed shots that bounce off walls; a hex grid and matching clusters |
| Roguelike | Procedural dungeons, turns and a field of view |

Dropped: Boulder Dash, Pinball, Centipede, chess or draughts.

Order: after touch controls (item 4), which come first.

## Log

- **L1** (2026-11-28, user): "de los debris: creo que es meojr la primera opcoin proque va con los controles y recrea mejor ese tipo de juego no? / propuestas: 1. los controles tactiles si, son una de las cosas para la implementación en mobile, asi que tengo en cuenta 2. los efectos visaules tambien me parecen bien, nada que sobre cargue, sonidos tambien bien pero con la opcion en la m de mute y unmute (entiendo que para la tui tambien los tendria) 3. esos juegos no se a que haria referencia, dimelo que los busco y despues decidimos (lo ideal sería que aportasen algo nuevo, lo del frogger con trafico no seria como el packets ya? qu elo diferencia?"
- **L2** (2026-11-28, user): "vale, me parecen bien los 3 juegos, bomberman me encantaba de pequeño, redacta todo en lproximos planes, porque voy a limpiar contexto"
- **L3** (2026-11-28, user): "me encantan esas ayudas, metelas en el juego para que salgan con el comando de ayuda; / en el botnet todos tienen las mismas vidas, un poco raro no? / primero control tactil, dame mas opciones de juegos ademas de esos para priorizarlos"
- **L4** (2026-11-28, user): "me parecia bien la implementacion del botnet. / los 3 perfectos pvan para adentro y los de muy bien tambien. / los demas nada. que es el tron? / centretate en lo tactil ahora para el movil, lo ideal seria que todos lo juegos se pudieran jugar bien en el movil. que se podria hacer con los juegos mas anchos que no se puedan adaptar?" Botnet keeps one hit per scanner.
- **L5** (2026-11-28, user): "vale entonces mete el tron tambien y los 3 propuestos tambien; / me quedo con la opcion 1. / continua con lo que falta de tactil"
