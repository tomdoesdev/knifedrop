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

These are the keys the game ships with. You can [change them](#change-the-keys).

| Where | What to do |
|---|---|
| Stacks | Click a card or press **1** to **3**. **L** looks under a card and **H** swaps. **E** shows your equipment and **D** your deck. |
| Equipment | Drag an item, or click it and then click a place. While you hold it, the arrows turn it left or right. With the keyboard, **Enter** picks up or puts down, the arrows move it, and **Q** and **R** turn it. **Esc** or right-click puts it back. |
| Playing a card | Click it to pay with the lowest dice that fit, then click a target if it needs one. |
| Paying by hand | Drag a die onto a card, or click the die first. Click a die in a socket to take it back. Right-click cancels. |
| Dice | Drag one onto your class ability to change it. **Borrow** and **Redraw** open a choice. |
| Anywhere in a fight | Point at something to see what it does. **E** ends your turn. **Space** skips the animation. |
| Menus | **Esc** cancels, closes a panel or opens the menu. Use **Tab** or the arrows to move and **Enter** to choose. |

### Change the keys

Each action has a name and a list of keys in [controls.lua](../assets/look/ui/controls.lua). To change one, edit its list and start the game again.

```lua
turn_right = { "ArrowRight", "ArrowDown", "R" },
```

- **Names.** Use a letter or number, or a name such as `Space`, `Escape`, `ArrowLeft`, `F1`, `MouseRight` or `MouseMiddle`. A key means its place on a US keyboard. The left mouse button always points, clicks and drags.
- **Words on the screen.** They name the first key in the list that works where the player is.
- **Sharing a key.** Two actions can share a key if they’re never used in the same place. **E** opens the inventory between fights and ends your turn in a fight. Keys for moving around a window come first. If a shortcut shares one of those, it needs another key too.
- **Mistakes.** The game won’t start if an action has no key, or if two shortcuts use the same key in one place. The message says which action to fix.

The arrows both move and turn an item. The mouse already moves the item it’s holding, so there the arrows turn it. When the keyboard is holding it, the arrows move it, so turning needs another key too.

In the code, ask for an action and never for a key. [The binding package](../cmd/game/internal/binding/binding.go) lists the actions, and the places each one works. To add one, add its name there and its keys to the file. Players can’t change keys in the game yet. When they can, their choices should go through the same check.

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
- [Auras](../engine/internal/run/aura_test.go) check who has one, when it acts and when it ends, through forecasts and saves.
- [Invariants](../engine/internal/run/invariants_test.go) hold whatever the content is, such as every redraw keeping the right cards.
- [Seeded journeys](../engine/internal/run/journeys_test.go) play every class in every chapter. They reload before each move and check that nothing differs.

**Never test with the game’s own content.** Tests play a [pack of their own](../testdata/core/core.lua) that never ships, so you can change anything in `assets/core` without breaking them. Many tests rely on its names, numbers and order. To try something else, [change a copy in the test](../engine/internal/run/record_test.go) instead of editing the file.

Three tests do read the game’s own content, and none names anything in it. [One](../content/read_test.go) checks that it loads. [The second](../engine/internal/run/journeys_test.go) plays random choices in every chapter with every class, and checks that saving, replaying and forecasts still work. [The third](../cmd/game/bag_test.go) checks that starting equipment has its pictures and a window that fits. If one fails after you edit Core, it has found a real problem.

The graphics have [tests without a display](../cmd/game/render_test.go) for layout, clicks and timing.

### Scripted play

Give the game a [script](../cmd/game/script.go) of clicks, keys and screenshots. Use `do end_turn` for an action or `key E` for an exact key. The ones in [testdata](../cmd/game/testdata/) drive the playthrough, which uses the tests’ pack. Your own scripts play the real content.

```sh
echo 'wait 800; do confirm; wait 2800; shot table.png' > dist/table.input
mise run game -- -seed 7 -dir dist/table -script dist/table.input
```

## Saves and recordings

A run saves after every choice, in `runs/core-v12`. The packaged Mac app saves in `~/Library/Application Support/Knifedrop/core-v12`. Use `-dir` for somewhere else.

| File | What’s in it |
|---|---|
| `current.json` | The run you can continue |
| `pending.json` | A move that’s been recorded but not saved yet. It’s only there if something went wrong. |
| `chapters.json` | The [chapters you’ve unlocked](../DESIGN.md#chapters-and-bosses-decided). Losing a run never changes it. |
| `last-run.json` | Every choice in the last run you finished |
| `previous-*.json` | Runs you left behind by starting a new one, and damaged files |

The [session](../session/slot.go) records a move before you see its result. If that fails, the move doesn’t happen. If only the save fails, the move is kept and you can try again. Two windows on the same save can’t overwrite each other.

If the recorded move is damaged, the game goes on from your last good save and tells you. If the save is damaged but the recorded move is fine, the game goes on from that move. If the move is from older rules, it’s put away with that run when you start a new one. Each time, there’s a copy next to your save.

When the rules change what a save holds, the folder gets a new number. That number is `Format` in the [recording](../engine/internal/run/record.go). The first time you play after that, the game copies your unlocked chapters from the newest older folder. It never changes the old one.

**A save needs the same rules and the same Core files.** Any edit to Core changes its fingerprint, even to a comment or to the order of its files. The game then offers a new run and keeps the old save as a backup. Work on content in a separate `-dir` to keep a run you care about.

To check a save, replay it from the start and compare every detail. This doesn’t change anything.

```sh
go run ./cmd/game -verify runs/core-v12/current.json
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

1. The client asks for the [legal choices](../engine/internal/run/choices.go). Each names an exact card, die and target. Two dice showing 3 are different choices. Moves for equipment come [one item at a time](../engine/internal/run/bag.go), because a grid has so many.
2. [Run](../engine/internal/run/run.go) checks the choice is still one of those, then works out what happens on a copy. In a fight, it notes a step each time something happens, with what the player can see at that point. Other choices, such as resting, have no steps.
3. If anything fails, the copy is thrown away and nothing has happened.
4. The [session](../session/slot.go) saves the copy, and it becomes the real run. Only then does the client get the steps to show.
5. The [game](../cmd/game/playback.go) plays the steps in order, with what each one looked like at the time.

A [forecast](../engine/internal/run/forecast.go) does the same on a copy it never keeps, with hidden cards and rolls taken out.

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
