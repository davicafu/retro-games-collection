# Feedback after playing the new games

Objective: the user's notes after trying the ten new games: a smoother Ping ball in the terminal, help in English and Spanish, a wider web launcher and a favicon.
Branch: `feat/tui-v2` · Delivery: `ask-on-risk` · Test runner: `go test ./...`, `node --test web/*.test.js`

## Specs

- **S0 — Source.** User (2026-12-02), L1.
- **S1 — Ping ball.** "en la tui la bola teien que ser mas fluida, le pasa lo mismo que en le breachm revisa como se sluciono alli y aprovecha lo que puedas." Breach draws its virus at half rows (▀/▄) and, near a column edge, as two quarter blocks across the edge (4313e95). Ping's ball already moves in sub-cells at 60 fps but is drawn as a whole-cell `●`; it gets the same drawing, which moves from Breach into the engine since two games now use it.
- **S2 — Help in two languages.** "en el swap no entiendo muy bien lo que hay que hacer, pon las ayudas en ingles y español, y que se pueda cambiar presionando un boton tambien". *(assumption)* Every game's help, not only Swap's, gets a Spanish version. With the help open, the help key (`?`/`H`, and the `?` touch button) switches between English and Spanish; any other key or a tap closes it, as before. The help opens in the last language chosen, in any game, until the program or page ends. Hack keeps its own `help` command, in English. Swap's help is rewritten so the goal and the swap are clear.
- **S3 — Launcher grid.** "en la distribucion del menu de juegos no hace falta que sean 3 filas, pueden ser mas". *(assumption)* The web launcher's three columns of game cards become as many as the screen fits.
- **S4 — Favicon.** "añade un favico a la web por cierto, de una consola retro de un mando o asi". An SVG favicon of a retro gamepad.

## Tasks

| ID | Specs | Route | Status | Evidence |
|---|---|---|---|---|
| T1 | S2 | inline | done | `session.SpanishHelper`, `HelpLanguage`/`SetHelpLanguage` (shared by every game), `HelpOverlay`; with the help open a lone help key switches language, anything else closes. RED → GREEN: `TestTheHelpKeySwitchesTheHelpBetweenEnglishAndSpanish`, `TestTheHelpKeyClosesAHelpWithoutSpanish`; catalog `TestEveryGameButHackShowsItsHelpInEnglishAndSpanish` (RED for all 24 games) presses `?` twice and also measures the Spanish help's width. Swap's help rewritten step by step (goal; 1. move the [ ], 2. Space turns it ► ◄, 3. arrow towards the other; a swap that makes no line leaves the tokens put) in both languages. Sokoban's own help loop gets the same switch and closes on a tap. |
| T2 | S2 | delegated (3 parallel writers, disjoint packages) | done | 22 games get `SpanishHelp()` next to `Help()`, built from the same glyphs; help tests cover both languages (new `help_test.go` where a package had none). Words drawn on screen stay as shown (Route's Flow/Next, Trace's P1/P2, Threads' "Saved"). One extra line in Leak, Route and Burst to fit their width. Catalog `TestEveryGameButHackShowsItsHelpInEnglishAndSpanish` and `TestEachGameDrawsWithinTheWidthItDeclares` pass for all games. Commits 59a3cc0 (engine), bede5a2 (helps). |
| T3 | S1 | inline | done | bca4a5a. `render.HalfBlock` (engine test `TestHalfBlockPlacesAnObjectInHalfCellSteps`, RED → GREEN) holds what Breach's `drawVirus` did; Breach now uses it, its tests unchanged and green; `BallInLowerHalf` removed. Ping draws its ball with it, off the court edges and paddles: `TestTheBallIsDrawnInTheHalfCellItIsIn` RED (`●` whole cells) → GREEN. |
| T4 | S3, S4 | inline | done | 5a65ce9. `.games` up to 1200 px wide; headless Brave: 5 columns at 1440×900, 4 at 1024×768, 1 on a 390×844 phone (unchanged). `web/favicon.svg` (green gamepad, d-pad, two buttons), linked in `index.html`, copied by `build-web.sh`, served as `image/svg+xml`. Also seen there: on a phone, Swap's `?` button opened HELP and a second tap AYUDA. Pty at 80×24: Ping's ball shows as ▘▝▖▗ quarter blocks, `??` shows AYUDA. Full `go test ./...`, `go vet`, 14 node tests and the wasm build pass. |

T1: the engine's language switch, Sokoban's help, Swap's clearer help in both languages, catalog test. T2: Spanish help for the other games, split across parallel writers by package. Risk: none of items 1–5; the help switch is shared engine code, covered by session and catalog tests. Not checked: a real phone, and the favicon in Safari.

## Log

- **L1** (2026-12-02, user): "en la tui la bola teien que ser mas fluida, le pasa lo mismo que en le breachm revisa como se sluciono alli y aprovecha lo que puedas. / en el swap no entiendo muy bien lo que hay que hacer, pon las ayudas en ingles y español, y que se pueda cambiar presionando un boton tambien / los juegos estan muy bien, creo que no he notado ningun error / en la distribucion del menu de juegos no hace falta que sean 3 filas, pueden ser mas / en la ui de web se le pdoria meter a algunos alguna interfaz un poco mejor o eso iria en contra de lo que llevamos haciendo? / añade un favico a la web por cierto, de una consola retro de un mando o asi"
