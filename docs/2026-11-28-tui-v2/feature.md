# TUI on Bubble Tea v2: held keys from key releases

Objective: move the terminal shell to Bubble Tea v2 so that, in terminals that report key releases, held move keys behave as they do in the browser.
Branch: `feat/tui-v2` (from `feat/web-app`) · Delivery: `ask-on-risk` · Test runner: `go test ./...`

## Specs

- **S1 — Upgrade only if it improves.** User: "ha mejorado con respecto a antes pero creo que es mejorable asi que actualizalo si va a mejroar". The probe in the user's terminal printed `event types (press/repeat/release): true` and `RELEASE right` (L2), so v2 can see when a key is let go.
- **S2 — Same shell on v2.** `charm.land/bubbletea/v2` and `charm.land/lipgloss/v2` replace v1. Menus, scores, resume, playing, the controls hint, centring and the 120 fps redraw behave as before. v2's renderer sends synchronized updates itself once the terminal says it supports them, so `app.syncedOutput` is removed.
- **S3 — Held keys from releases.** When the terminal reports key releases, the keys a game lists in `catalog.Game.Glides` (arrows and their WASD letters) are sent as the browser sends them (`web/app.js`): once on press, then every 33 ms once held 150 ms, until released; the terminal's own repeats of those keys are ignored. Other keys and terminals without release events behave as before. *(assumption)* Pausing or leaving a game lets go of every held key.

## Tasks

| ID | Specs | Route | Status | Evidence |
|---|---|---|---|---|
| T1 | S2 | inline | done | Imports moved to `charm.land/bubbletea/v2` v2.2.0 and `charm.land/lipgloss/v2` v2.1.1; `go mod tidy` dropped v1. Keys read `KeyPressMsg` (`Code`, `Text`, `Mod`); `View` returns `tea.View`. `app.syncedOutput` removed: v2 asks the terminal for mode 2026 and wraps frames itself (seen in a pty: the `?2026$p` query). Lip Gloss v2 always styles, so `TestMenuViewNamesTheGameEachOneIsLike` compares plain text. `go test ./...` and the wasm build pass. Pty smoke test: menu, Snake HUD, `q` back to the menu, `q` exits. |
| T2 | S3 | inline | done | `shell.Model`: `KeyboardEnhancementsMsg` sets `releases`; the view asks for event types. A glide key's first press is sent as before and starts `holdTick` (33 ms); after `holdDelayTicks` (5, about 150 ms) every held glide key is sent each tick; the terminal's repeats of held keys are ignored; `KeyReleaseMsg` lets go; esc and game over let go of all. RED: `holdDelayTicks`/`holdTickMsg` undefined → GREEN: `TestAHeldGlideKeyRepeatsSteadilyUntilItIsReleased`, `TestTwoGlideKeysAreHeldTogether`, `TestOtherKeysAndTerminalsWithoutReleasesRepeatAsBefore`, `TestPausingLetsGoOfHeldKeys`, `TestViewAsksTheTerminalForKeyReleases`. Pty run of `play breach` answering the kitty query, one left press with no repeats held 0.8 s then released: T1 build wrote 186 bytes while held (a short glide), T2 735 (the paddle keeps going), both 0 after release. README updated. Not tried by eye. |

Risk: item 5 (dependency upgrade) for T1; T2 is shell input only. Routing: one shell module, T2 builds on T1, so no parallel writers.

## Log

- **L1** (2026-11-28, user): "1. ha mejorado con respecto a antes pero creo que es mejorable asi que actualizalo si va a mejroar, y de paso mete ya los neuvos juegos"
- **L2** (2026-11-28, user): probe output in the user's terminal (Orca): `event types (press/repeat/release): true`, then `press right`, seven `repeat right`, `RELEASE right`.
