# Run and test Knifedrop

Review [mise.toml](../mise.toml), then run `mise trust` and `mise install` from the project root. Use `mise tasks` to list commands.

## Play a run

| Task | Command |
|---|---|
| Play with graphics | `mise run game` |
| Play a specific seed | `mise run game -- -seed 7` |
| Use a separate save | `mise run game -- -dir runs/test` |
| Start with a smaller window | `mise run game -- -width 960` |
| Play in the terminal | `mise run terminal` |

The terminal numbers every choice. Type **?** and a number to see what it would do, or **q** to stop. Both programs share one save, so use one at a time or give each its own `-dir`.

On the title screen, click **New run** to change your class and chapter, then **Wake up** to start. **Continue** takes you back to the exact decision you left.

### Controls

| Where | What to do |
|---|---|
| Stacks | Click a card or press **1** to **3**. **L** looks under a card and **H** swaps. **E** shows your equipment and **D** your deck. |
| Playing a card | Click it to pay with the lowest dice that fit, then click a target if it needs one. |
| Paying by hand | Drag a die onto a card, or click the die first. Click a die in a socket to take it back. Right-click cancels. |
| Dice | Drag one onto your class ability to change it. **Borrow** and **Redraw** open a choice. |
| Anywhere in a fight | Point at something to see what it does. **E** ends your turn. **Space** skips the animation. |
| Menus | **Esc** cancels, closes a panel or opens the menu. Use **Tab** or the arrows to move and **Enter** to choose. |

## Check a change

Run `mise run check` for vet, lint and tests. Run `mise run fix` for formatting. To run checks before each commit and push, install the optional hooks with `mise run hooks`. They check unstaged changes too.

| To check | Run |
|---|---|
| The rules | `go test ./content ./engine/...` |
| Saving, and what happens when it fails | `go test ./session` |
| Real clicks and keys, in both programs | `mise run playthrough` |
| Studio | `mise run cards-ui` |
| Dialogue layouts, by eye | `mise run ui-preview` |
| Races between threads | `go test -race ./content ./engine/... ./session ./cmd/game ./cmd/terminal` |

The playthrough and the Studio check need Bun. The playthrough also needs a display, and Studio’s needs Chrome. Both use new folders and never open your save.

### Testing a rule

Write the test before the rule. Start a run from Lua, make choices through `Choices` and `Play`, and check what the player would see. These tests are good ones to copy.

- [Payments](../engine/internal/run/payment_test.go) follow one marked die through a forecast, a play and a reload.
- [Enemy teams](../engine/internal/run/formation_test.go) stop, delay and break moves, then compare the danger with the forecast.
- [Hooks](../engine/internal/run/hook_test.go) check the order that effects happen in.
- [Invariants](../engine/internal/run/invariants_test.go) hold whatever the content is, such as every redraw keeping the right cards.
- [Seeded journeys](../engine/internal/run/journeys_test.go) play every class in every chapter. They reload before each move and check that nothing differs.

**Never test with the game’s own content.** Tests play a [pack of their own](../testdata/core/core.lua) that never ships, so you can change anything in `assets/core` without breaking them. Many tests rely on its names, numbers and order. To try something else, [change a copy in the test](../engine/internal/run/record_test.go) instead of editing the file.

Two tests do read the game’s own content, and neither names anything in it. [One](../content/read_test.go) checks that it loads. [The other](../engine/internal/run/journeys_test.go) plays random choices in every chapter with every class, and checks that saving, replaying and forecasts still work. If one fails after you edit Core, it has found a real problem.

The graphics have [tests without a display](../cmd/game/render_test.go) for layout, clicks and timing.

### Scripted play

Give the game a [script](../cmd/game/script.go) of clicks, keys and screenshots. The ones in [testdata](../cmd/game/testdata/) drive the playthrough, which uses the tests’ pack. Your own scripts play the real content.

```sh
echo 'wait 800; key Enter; wait 2800; shot table.png' > dist/table.input
mise run game -- -seed 7 -dir dist/table -script dist/table.input
```

## Saves and recordings

A run saves after every choice, in `runs/core-v6`. The packaged Mac app saves in `~/Library/Application Support/Knifedrop/core-v6`. Use `-dir` for somewhere else.

| File | What’s in it |
|---|---|
| `current.json` | The run you can continue |
| `pending.json` | A move that’s been recorded but not saved yet. It’s only there if something went wrong. |
| `chapters.json` | The [chapters you’ve unlocked](../DESIGN.md#chapters-and-bosses-decided). Losing a run never changes it. |
| `last-run.json` | Every choice in the last run you finished |
| `previous-*.json` | Runs you left behind by starting a new one |

The [session](../session/slot.go) records a move before you see its result. If that fails, the move doesn’t happen. If only the save fails, the move is kept and you can try again. Two windows on the same save can’t overwrite each other.

**A save needs the same rules and the same Core file.** Any edit to `core.lua` changes its fingerprint, even to a comment. The game then offers a new run and keeps the old save as a backup. Work on content in a separate `-dir` to keep a run you care about.

To check a save, replay it from the start and compare every detail. This doesn’t change anything.

```sh
go run ./cmd/game -verify runs/core-v6/current.json
```

A save holds hidden information, such as the order of your draw pile.

## Where the code is

| Folder | What it’s for |
|---|---|
| [content](../content/pack.go) | Reading and checking Core |
| [engine](../engine/engine.go) | The rules. Everything else goes through this package. |
| [engine/player](../engine/player/view.go) | What you’re allowed to see |
| [engine/design](../engine/design/study.go) | Trials and deal comparisons for authors |
| [session](../session/slot.go) | Saving, continuing and unlocking chapters |
| [cmd](../cmd) | The programs you use: `game`, `terminal` and `studio` |
| [look](../look/look.go) | Reading the art, and how everyone moves |
| [testdata](../testdata/core/core.lua) | The content that tests play |
| [tools](../tools) | Programs that build or check something, such as sounds and the playthrough |
| [internal](../internal) | Small pieces that several programs share |

Inside the engine, [run](../engine/internal/run/run.go) handles a whole run, [fight](../engine/internal/fight/combat.go) one fight, [dungeon](../engine/internal/dungeon/table.go) the stacks and [luck](../engine/internal/luck/stream.go) the randomness. [words](../engine/internal/words/card.go) writes the text that both programs show.

### Follow one decision

1. The client asks for the [legal choices](../engine/internal/run/choices.go). Each names an exact card, die and target. Two dice showing 3 are different choices.
2. [Run](../engine/internal/run/run.go) checks the choice is still one of those, then works out what happens on a copy.
3. It lists what changed as [facts](../engine/internal/run/facts.go), applies those to the real run and checks that both agree. If anything fails, the copy is thrown away and nothing has happened.
4. The [session](../session/slot.go) saves it. Only then does the client get the steps to show.
5. The [game](../cmd/game/playback.go) plays the steps in order, with what each one looked like at the time.

A [forecast](../engine/internal/run/view.go) does the same on a copy it never keeps, with hidden cards and rolls taken out.

## Who owns the rules

**[Design requirement](../DESIGN.md#go-and-lua-decided).** Go decides when a Lua hook runs and what it can ask for. It checks each request, makes the change and controls the randomness. The same content, seed and choices always give the same run. Core has no special privileges.

[Lint rules](../.golangci.yml) keep the engine and content away from graphics, files, the network, the clock and ordinary randomness. The fight can’t reach the stacks, shops or saves.

Dealing, drawing, rolling and card offers each have their own source of luck. Rolling another die never changes the card you’ll draw.

## What the player knows

The game and the terminal get the same [view](../engine/player/view.go). It has the number of cards in your draw pile but not their order, and nothing about a covered card you haven’t seen. [Tests](../engine/internal/run/invariants_test.go) check that hidden information doesn’t change it.

A [forecast](combat.md#reading-the-forecast) stops at anything you can’t know and says that it’s uncertain. Making one never uses up luck or changes the run.

Neither program works out a rule for itself. If one needs to show something new, add it to the view.

## Measure the graphics

Run `mise run perf` on a machine with a display. The [benchmark](../tools/perf.js) plays the scripted runs with the tests’ pack and writes frame times, memory and profiles to a new `dist/perf-*` folder. To compare with an earlier run on the same machine, pass its report.

```sh
mise run perf -- dist/perf-ABC/report.json
```

The [gallery](../cmd/game/pictures.go) loads pictures in the background before you need them, and lets go of old ones when it’s using too much memory.

## Update Studio’s editor

CodeMirror and its Lua mode ship as a local module with [licence notices](../cmd/studio/web/codemirror-LICENSE.txt). To update it, edit [the integration](../tools/lua-editor/editor.js) or the pinned versions in `tools/lua-editor`, then run `mise run cards-editor`. If you change the versions, first run `bun install --ignore-scripts` there. Run `mise run cards-ui` afterwards.

## Shipping the game

Run `mise run build` on a Mac with the Xcode Command Line Tools installed. It creates two ZIP files in `dist/`. Extract the whole archive before playing.

- **Windows x64** — Open `Knifedrop.exe` from `Knifedrop-windows-amd64.zip`.
- **macOS 13 or later** — Open `Knifedrop.app` from `Knifedrop-macos-universal.zip` on Apple silicon or Intel. The build uses an ad hoc signature. It does not notarize the app.

The [artwork build](../tools/prepare/main.go) converts the PNGs to compressed textures. The development game still reads the originals.

Ship the program with `assets/` beside it. The [loader](../session/places.go) also finds it when you run from the project root. [Ebitengine](https://ebitengine.org) draws the game.
