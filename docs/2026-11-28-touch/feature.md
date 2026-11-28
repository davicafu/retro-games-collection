# Touch controls for the web app

Objective: every game playable on a phone with the fingers, as web-app S6 planned: on-screen pad and buttons, text entry, pointer aim where it fits, and a layout that fits the screen.
Branch: `feat/tui-v2` · Delivery: `ask-on-risk` · Test runner: `go test ./...`, `node --test web/*.test.js`

## Specs

- **S0 — Source.** User (2026-11-28): "primero control tactil". Earlier, plan item 4: "los controles tactiles si, son una de las cosas para la implementación en mobile, asi que tengo en cuenta". Design from web-app S6: "On-screen d-pad and action buttons that emit `input.Action`, swipes where they fit (Snake), a hidden text field for Hack, scaling and orientation handling. Wide boards (Hack and Debris use 72 columns) need landscape or a \"best on desktop\" mark."
- **S1 — Pad and buttons.** *(assumption)* On touch screens (`pointer: coarse`) the game screen shows a d-pad on the left and the game's action buttons on the right, under the board. They send the same keys as the keyboard, so games do not change. The d-pad reads the finger's position, so sliding changes direction; glide games (`catalog.Game.Glides`) take diagonals (thrust while turning) and repeat as held keys do (web S14); other games take the main direction and repeat like a keyboard's auto-repeat. Several fingers work at once.
- **S2 — Buttons per game.** *(assumption)* Each catalog game lists its touch buttons (label and key): for example Fire for space, Undo, Help, Dig/Block/Build. Every game also gets OK (enter, which confirms menus) and a pause button.
- **S3 — Text entry.** *(assumption)* A keyboard button opens the phone's keyboard through a hidden text field, for Hack and for the name asked by a high score.
- **S4 — Pointer where it fits.** *(assumption)* Tapping the board aims in Patch and moves the cursor in Threads; Snake turns with swipes.
- **S5 — Layout.** User: "lo ideal seria que todos lo juegos se pudieran jugar bien en el movil. que se podria hacer con los juegos mas anchos que no se puedan adaptar?" The board and pad fit portrait and landscape. Each game declares the columns it draws on (`catalog.Game.Width`); upright, a game up to 50 columns gets a grid just that wide, so its cells are as big as they can be; a wider one (Debris, Rack, Fork, Patch, Threads, Hack) is played sideways, with the pad on both sides of the board. *(assumption, open in L2)* Held upright, a wide game is paused under "Turn your phone sideways to play", and the launcher marks it "Play sideways".

## Tasks

| ID | Specs | Route | Status | Evidence |
|---|---|---|---|---|
| T1 | S1, S2 | inline | done | `catalog.Button` and `Game.Buttons` (Go test: every button's key is one `web.Forward` takes); `retroGames()` passes them as `buttons`. `web/pad.js`: d-pad keys from the finger's position, 8 sectors with diagonals for glide games, the main direction otherwise (node tests, 4; written with the module, so no RED was seen). `app.js`: d-pad and buttons under the board when `pointer: coarse`, with pointer capture per finger; glide keys use the held-key repeat, arrows and space a keyboard-like repeat (400 ms, then every 50 ms), OK/pause/help none. Headless Brave as a 390×844 phone: Debris, a finger on up-left plus a second on Fire, then sliding right, sent ArrowLeft 10, ArrowUp 7, space 6, ArrowRight 7, and nothing stays held after lifting; Threads showed Dig, Block, Build, Retry, ?, OK and pause and sent `1` once. Seen there for T4: boards wider than the 44-column portrait grid (Debris, Threads) are cut on the right, and the board leaves empty space above the pad. |
| T2 | S3 | inline | pending | |
| T3 | S4 | inline | pending | |
| T4 | S5 | inline | done (sideways part open, L2) | `Game.Width` per game, pinned by `TestEachGameDrawsWithinTheWidthItDeclares` (plays each game, opens its help and pause, measures the columns drawn in `Present`; passes with `-race`). `retroGames()` passes `width`. `app.js` `gridFor`: touch or narrow screens get `max(44, width + 2)` columns when the game is at most 52 wide, else 80×26; `checkSideways` pauses a wide game held upright and shows the request; landscape CSS puts the d-pad left and the buttons right of the board; upright, the board sits on the pad. Headless Brave: Debris at 390×844 showed the request and sent one Escape; turned to 844×390 the whole 74-column board showed between the pad, paused; Runner at 390×844 got a 52×30 grid and showed whole (it was cut at 44). |

Risk: none of items 1–5; item 6 for the page's pointer handling, which only node tests of its pure logic and a browser run cover. Routing: one page (`web/app.js`) shared by every task, so no parallel writers.

## Log

- **L1** (2026-11-28, user): "me encantan esas ayudas, metelas en el juego para que salgan con el comando de ayuda; / en el botnet todos tienen las mismas vidas, un poco raro no? / primero control tactil, dame mas opciones de juegos ademas de esos para priorizarlos"
- **L2** (2026-11-28, user): "centretate en lo tactil ahora para el movil, lo ideal seria que todos lo juegos se pudieran jugar bien en el movil. que se podria hacer con los juegos mas anchos que no se puedan adaptar?" Answered with the options (sideways, a camera that follows the player, narrow versions of a game); sideways built as the default, the rest waits for the user.
