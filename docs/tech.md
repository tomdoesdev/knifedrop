# Run and test Knifedrop

These commands and file contracts describe the original game unless marked **Core**. [Design decisions](../DESIGN.md) cover what changes. Scenarios covering [equipment cards and manual loadouts](items.md#in-the-current-build) and [chains](combat.md#older-rules-in-scenarios) document rules this build supports. Passing them doesn’t make those rules part of a redesign.

Review [mise.toml](../mise.toml), then run `mise trust` and `mise install` from the project root. Use `mise tasks` to list commands.

## Try Core separately

Use `mise run rebuild -- -seed 7` for the graphical game or `mise run terminal -- -seed 7` for numbered choices. Both read [Core](../assets/core/core.lua) and share `runs/core-v5`. Pass `-dir` with a **new** folder for a disposable profile. Keep the original game and earlier Core versions in their own folders. The new default profile inherits unlocked chapters from the previous default profile. Older runs and recordings stay in their original folder. [Save and replay details](rebuild-progress.md#saving-continuing-and-replaying) cover interrupted moves and incompatible saves.

Run `mise run core-playthrough` with a display to exercise both clients and a switch back. [Verification](rebuild-progress.md#verification-record) lists the headless and performance checks. `mise run game`, `mise run play` and release builds still use the original rules.

## Play a run

| Task | Command |
|---|---|
| Play with graphics | `mise run game` |
| Limit rendering to 1280 pixels wide on slower computers | `mise run game -- -max-width 1280` |
| Play in the terminal | `mise run play` |
| Try a specific adventurer and seed | `mise run play -- -seed 7 -as pip` |
| Resume the last terminal run | `mise run play -- -continue` |
| Try the [wounded start](board.md#keep-the-shop-or-pass) with graphics | `mise run game -- -replay scenarios/stacks-start.jsonl` |

The terminal’s [`-delve` option](../cmd/play/main.go) sets the dungeon for a run. In this build each dungeon has a fixed Keeper. This is a way to reproduce today’s game. In the [chapter design](dungeon.md#climbing-into-a-new-chapter) the game determines the boss. A deal can leave the outcome of [a later choice](dungeon.md#who-did-you-wake) open.

Type `help` in the terminal to see the commands. During a fight, try `inspect r2` or `log`.

To try a Lantern peek, a Hook swap and a rest, pipe commands into the terminal.

```sh
printf 'tool lantern 1\ntool hook 1\nuse 1\n' | mise run play -- -from scenarios/stacks-start.jsonl
```

To capture the start of a fight, give the game a [script](../cmd/game/script.go).

```sh
echo 'wait 800; key 2; wait 2800; shot fight.png' | mise run game -- -replay scenarios/stacks-start.jsonl -script -
```

See also [profiling](../cmd/game/probe.go) and [sound settings](sound.md#playing-it).

## Test anything without playing up to it

Press the key under Escape in the game, which is `~` or `§` on most keyboards. That opens the test menu. It exposes this build’s [stars and fragments](classes.md), including options missing from ordinary play. You can do the following.

- add any card or piece of equipment, with any number of stars
- put any memory fragment in a card, or carry it
- put any enchantment on any side of your dice, or get another die of any kind
- give yourself any effect
- change your health, memories, threat and slots
- swap your adventurer, class or whole deck
- try a stop, fight or elite from the table

During a fight, a card you add goes into your hand. You can also win the fight, or get back your ability and charges. Your adventurer, class and stars only change between fights.

If you open the menu from the title screen, it starts a new run that’s never saved. Your real run is still there afterwards. If you open it during your real run, that run changes.

In the terminal, type `help cheat` to see the same changes as commands. In a scenario, use a `cheat` line, such as `{"cheat":{"do":"card","id":"debug_hit"}}`. [CheatKind](../sim/run_cheat.go) lists them all, and [this scenario](../scenarios/cheat-building-a-character.jsonl) uses most of them.

Cheats are recorded like any other move, so you can replay a run that used them. `mise run build` leaves the menu out of the game you ship.

## Check a change

Run `mise run check` for vet, lint and tests, including [scenario replay](../headless/headless_test.go). Run `mise run fix` for formatting. To run checks before each commit and push, install the optional hooks with `mise run hooks`. They check unstaged changes too.

Use `mise run headless` to replay all scenarios or `mise run headless -- scenarios/stacks-merchant.jsonl` to trace a failure to its file and line. Run `go test ./headless -run "^TestScenarios$" -count=1` to check the suite’s conventions too.

## Runs as files

A recording can double as a test. Start with a [fight](../scenarios/fumble.jsonl), a [specific deal](../scenarios/stacks-start.jsonl) or a [whole run](../scenarios/whole-run-three-stacks.jsonl). Write one JSON object per line. Each line can contain one setup or one action, plus any checks.

For an exact opening, list up to three piles in `run.delve.stacks`, top first. Piles you leave out are only fights, and each pile gets enough fights below it to reach Camp. Without `stacks`, the dungeon deals [its own](../assets/content/README.md#three-stacks-and-exploration-items). To say who a fight is against, add them, such as `debug_pack[debug_rat+debug_ogre]`. Use `{"stack":1}`, `{"pass":1}`, `{"stack":1,"tool":"lantern"}`, `{"leave":true}` or `{"keeper":true}`. A recording also includes the expected top copy in `source`. See [merchant and combat](../scenarios/stacks-merchant.jsonl) and [opening a vault](../scenarios/vault-loud.jsonl).

A combat command names each physical card by its number. In a scenario, use an ID such as `debug_star_hit` or a numbered reference such as `debug_star_hit#4` to select a specific copy. The same notation works in `play`, `clear`, `discard`, `activate` and `find`. A repeated Find only takes copies still in the draw pile.

Use `expect` to check the result. A checked-in scenario ends with a check on or after the last action. Add a short `note` explaining why the case matters. A playable starting position can check the setup itself. Ordinary recordings can stop at any command.

- Omit fields you do not need. Empty groups such as `"log":{}` make no comparison and are rejected. An empty list of cards checks that the pile is empty. An empty aura map checks that there are no auras.
- Use `enemies` for every living enemy. Include each rank once. A rank alone checks occupancy. Add an ID, health, plan or auras for the behavior you are testing.
- Use `fails` with part of the error message. Include an `expect` on the same line to show what stayed unchanged. See [using Set Off before and after sending a Wolf](../scenarios/haunting-setting-off-a-new-hex.jsonl).
- `said` checks the last command’s messages in order. `"quiet":true` or `"said":[]` checks silence. In the [combat log](../scenarios/log-says-where-it-came-from.jsonl), `"by_you":[]` checks that your half is empty even when the other half has entries.
- `ability_left` checks how many more times you can use your ability this fight. [A single charge](../scenarios/abilities-come-back.jsonl) spent this fight comes back next fight. A [dice ability](../scenarios/dice-ability-match.jsonl) can spend several charges in one turn.

Whoever rolls dice pays for cards with them. To give someone dice, name an adventurer such as `debug_roller`, or use `your_dice`. **In a fight without dice, every card is free,** so most scenarios can leave them out.

For example, this checks that a refused play leaves the card in hand and says nothing.

```jsonl
{"setup":{"seed":1,"hand":["debug_locked"],"enemies":[{"id":"debug_ogre","at":"r1"}]}}
{"play":"debug_locked","fails":"can't be played","expect":{"hand":["debug_locked"],"quiet":true}}
```

Before moving or combining a scenario, check its name and IDs in docs, Go tests and tools. [Unknown memory](../scenarios/unknown-memory-choosing.jsonl) stops at a choice for a Go test to continue. The [full run](../scenarios/whole-run-three-stacks.jsonl) also drives graphics and performance checks. For a manual artwork check use `mise run game -- -replay scenarios/try-crowded-fight.jsonl`. Its [opening position](../scenarios/try-crowded-fight.jsonl) uses the game’s actual cards and enemies to fill the screen.

For tests of the rules, use debug content so that tuning [the game’s own content](../assets/content/) won’t break them.

- [Debug cards](../scenarios/content/debug.lua) are named after what they do, such as `debug_hit` or `debug_block`.
- [Debug classes](../scenarios/content/classes.lua) come with fragments and an adventurer for each. Start with `"adventurer":"debug_marta"` or `"adventurer":"debug_pip"` to use them.
- [The debug dungeon](../scenarios/content/dungeon.lua) has its own stops, elites and prices.
- [Debug monsters](../scenarios/content/monsters.lua) are named after the real ones, such as `debug_ogre`. Their health and damage stay the same when you tune the real ones.

Add a fixture when you need a new behavior. Keep existing fixture semantics stable. Debug Lua loads alongside the game for scenarios and stays outside the shipped revision. Some older files and the whole run also use real board cards, conditions and negative cards. Review those dependencies when tuning content. Follow [recorded runs](#recorded-runs) if a change breaks a full run.

Use real content to check the content itself, such as whether a card’s text fits. Play the card to check that the result matches what you meant.

| What you need | Where to look |
|---|---|
| Commands and which arguments go together | [Line](../headless/line.go) and [rejected examples](../headless/headless_test.go) |
| Starting cards, effects and enemies | [Setup and RunSetup](../headless/setup.go), [aura durations](../headless/auras.go) |
| Piles, tools and checks | [DelveSetup](../headless/delve.go) and [stack commands](../headless/stacks.go) |
| Results and previews | [Expect](../headless/expect.go), [forecast](../headless/delve.go), [visible and hidden information](../headless/shown.go) |

Set the results available this turn with `"dice":[1,5,3,2]` in the setup. Choose them by what they show, such as `{"play":"debug_odd_even","dice":[1,2]}`. If you leave `dice` out, it uses the lowest ones that work. See [filling sockets](../scenarios/dice-sockets.jsonl).

Use `"your_dice"` to set the [dice pool](dice.md#your-dice-and-this-turns-roll) for a run, such as `["debug_spirit_die","plain_die:debug_jagged:debug_wolf@6"]`. Start with the kind, and add its enchantments. A number after `@` is the side it goes on. The first number in `dice` is what your first die shows, and so on.

If 2 dice show the same number, add an enchantment to say which you mean, such as `"dice":["3:debug_jagged"]`. See [choosing one](../scenarios/dice-enchanted-choose.jsonl). If the dice still look alike, a recording can include the [die’s number](../sim/dice_names.go). For example, `"5#12"` selects die 12 showing a 5. [Replaying that choice](../headless/command_identity_test.go) uses the same die.

If something lets you choose a die to enchant, add `"die":5`, and `"side":2` if it goes on one side. In the terminal, add `on 5 side 2`. See [a card](../scenarios/dice-enchant-from-a-card.jsonl) and [an ability](../scenarios/dice-enchant-from-an-ability.jsonl).

At a stop, say which of your dice with its place in the list, such as `{"take":"sharpen","own_die":2,"side":5}`. In the terminal, type `take sharpen on die 2 side 5`. Check them with `"your_dice"` under `run`. See [building a die](../scenarios/dice-build-a-side.jsonl).

Run `go doc ./headless Line` or `go doc ./headless Expect` to see the JSON keys.

## Recorded runs

To play a complete seeded dungeon automatically, create the output folder with `mkdir -p runs`. Run `go run ./tools/stacks -seed 2 -delve crown > runs/example.jsonl`, then `mise run headless -- runs/example.jsonl`. Choose `crown`, `chapel` or `forge`. The [automated player](../tools/stacks/main.go) uses public actions and combat forecasts.

A recorded run with rules and content stamps is checked before the first deal. To investigate an incompatible recording, start with its original content and rules. Handwritten scenarios may omit both stamps.

Find the first move where the result changed. If the rule changed on purpose, play a fresh run to the same outcome. Copy the new recording from `runs/terminal` or `runs/game`. Add a note and keep the final checks. Editing individual moves can hide a change in the random sequence.

## Where the code is

| Folder | What it’s for |
|---|---|
| [sim](../sim/doc.go) | The rules. The first word of a file’s name says what it’s about, such as `card_` or `dungeon_` |
| [session](../session/session.go) | Starting, saving and recording a run |
| [player](../player/view.go) | What you can see, for the graphics and the terminal |
| [headless](../headless/line.go) | Reading and checking scenarios |
| [look](../look/movements.go) | How everyone moves, and which effects they use |
| [cmd](../cmd) | The programs you use: `game`, `play` for the terminal, and `studio` |
| [tools](../tools) | The programs that build or check something, such as sounds, budgets and scenarios |
| [internal](../internal) | Code that several programs share, such as [prices](../internal/budget/prices.go) and [test fights](../internal/trial/trial.go) |

## Who owns the rules

**[Design requirement](../DESIGN.md#go-and-lua-decided).** Go decides when a Lua hook runs and what it can read or request. The engine validates requests, applies changes and controls randomness so the same content, seed and commands reproduce a run. The built-in pack, Core, has no special privileges. See the [Lua chapter example](content.md#authoring-with-existing-mechanics).

Support for loading or distributing third-party mods is a future possibility. The [current script runner](../sim/lua_scripts.go) restricts access to game objects and counts instructions. These checks do not establish that untrusted code is safe to run.

**In this build**, the simulation advances on commands. Seeded play makes it possible to repeat a decision without matching the original input timing, animation speed or display. The [command registry](../sim/run_command.go) checks the recording fields and passes a typed selection to each handler. A fight keeps its board and history between commands. Each resolution gets its own temporary attack and reaction state. Events carry the action, parent and hit that caused them, including the source of a triggered Aura. Author effects and modifiers in [Lua](../assets/content/README.md).

[`sim.Compile`](../sim/lua.go) returns a catalog with its own Lua definitions and interpreter pool. A run uses the same catalog for its board, fights, predictions and UI. Pass it to the session when starting, replaying or resuming a run. Independent runs can share read-only definitions. Public lookups return detached descriptions, signs, gear and encounter lists. The resolver borrows the catalog’s internal definitions.

CodeMirror 6 and its Lua mode ship as a local module with [license notices](../cmd/studio/web/codemirror-LICENSE.txt). To update it, edit the [CodeMirror integration](../tools/lua-editor/editor.js) or the pinned dependencies in `tools/lua-editor`. For dependency changes, regenerate `bun.lock` there with `bun install --ignore-scripts`. Run `mise run cards-editor` from the project root with Bun 1.4.2. Keep the generated module and license file together. Run `mise run cards-ui` to verify editing, recovery and saving in a temporary project.

The [builder](../cmd/studio/builder.go) stages Lua changes in a [shared transaction](../cmd/studio/transaction.go). It validates the draft, rechecks the original files just before writing and restores earlier files if a later write fails. It compiles each draft separately and uses that catalog for previews, pricing and trials. Two drafts can give the same card or Aura different effects without changing a game in progress.

## What the player knows

[Session](../session/session.go) handles recording and saving. The terminal and graphics share the same [view](../player/view.go) and [table](../player/stacks.go). [Stack tests](../player/stacks_test.go) compare frames across different concealed cards. [Combat privacy tests](../player/knowledge_test.go) check that draw order stays hidden. Reviewing a known card leaves play unchanged. Using the Lantern is a recorded choice that spends a charge. Today’s [peek](board.md#look-or-swap) fixes a team. The [design promise](../DESIGN.md#three-stacks-decided) protects every card that has been face up on top from later threat changes, even after a reload.

[Predictions](../sim/fight_forecast.go) resolve the same command as live combat. They use public pile contents without consulting draw order. If the outcome depends on a draw or a roll you can’t see, the attack forecast shows a question mark. The selected forecast covers the entire turn, including any forced enemy response. The [design](../DESIGN.md#combat-forecasts-decided) calls for a clear warning whenever a play or ending the turn could be lethal.

The [client](../cmd/game/events.go) schedules animation and sound from combat events. One incoming strike reports what you blocked and the health you lost together. A play records the original target, direct effects and kills per swing. Health and block events carry the totals at impact. Playing normally and skipping drain the same [timeline](../cmd/game/timeline.go).

The graphical client uses `Session.Frame()` to defer extra target forecasts. Call `Card.Inspect()` on the hand entry before reading all its targets. It finishes the forecasts once against the public fight frozen for that frame. `Session.View()` returns the complete projection for scripts and the terminal.

If a rule breaks during a preview, a [guard](../player/guard.go) shows that result as unknown and keeps the rest of the view. The session prints each problem once. If you then play the card and it breaks for real, the session stops and keeps the save from before that move. `player.Look` and `player.Frame` have no guard, so tests and scenarios still fail on a broken rule.

[Scenes](../cmd/game/scenes.go) own selections and animation updates. The top [panel](../cmd/game/panels.go) gets input first. Switching scenes retires the previous frame’s pointer callbacks.

## Saves and recordings

**In the design**, [chapter access](../DESIGN.md#chapters-and-bosses-decided) belongs to the player across runs. Starting a fresh run in an unlocked chapter uses the chosen class’s starting build. Continuing a saved run restores that run’s decisions. A player keeps the unlock even when there’s no run left to resume.

**In this build**, the [title screen](../cmd/game/start.go) offers **Wake up** and, when a save is available, **Continue**. There’s no chapter selection yet.

Each client keeps a separate save. Replaying a file leaves that save alone. The [session](../session/session.go) preserves incompatible saves before starting fresh and stops if it can’t keep a copy. Play older recordings with the original build.

If saving a move fails, **Save and leave** retries the latest position. A session that has fallen behind another writer cannot replace that writer's save. Keep playing, or save a separate copy in the `recovered-…` folder shown by the game. To continue that copy in the terminal with the same game version and content, use `mise run play -- -continue -dir "/path/to/recovered-…"`. Leaving without saving discards progress since the last successful checkpoint.

The [save reader](../sim/run_save.go) checks file layout, simulation rules and compiled gameplay separately. It resolves saved IDs against the supplied catalog before replaying commands.

| File | What must match |
|---|---|
| Stamped recording | Rules and compiled gameplay, even before the first move |
| [Save during a fight](../sim/run_save_test.go) | Layout, rules and compiled gameplay. Loading replays the accepted moves from the opening. |
| Save between fights | Layout and rules. The saved state and its references must still be valid. A new recording uses the gameplay revision you resumed with. |

The [catalog](../sim/lua.go) computes the gameplay revision from the compiled Lua program. Debug fixtures stay outside the shipped revision. `CompilePrototype` includes the prototype’s own Lua in the revision. Changes to comments or formatting that leave the program unchanged don’t change its revision. [Artwork](../assets/look/) has its own revision.

## Measure the graphical client

Run `mise run perf` on a machine with a display. The [benchmark](../tools/perf.js) plays a crowded fight with 120 cards in the draw pile, speeds through a full dungeon and opens a deck of 32 distinct faces twice. The last case also records the frame interval after the first deck draw, since a single stall can fall outside the 99th percentile. Each run creates a new `dist/perf-*` directory with frame samples, CPU and heap profiles, scripts and a report. Keep the same hardware and display settings when comparing runs.

Pass an earlier report with `mise run perf -- dist/perf-ABC/report.json`. The task fails if a metric rises by more than 25% and clears its noise allowance. The allowances are 5 ms for the 99th percentile frame interval and the first deck draw, 1 ms for the 95th percentile of update plus draw, and 8 MiB for memory. The accelerated dungeon stresses transitions much more often than normal play.

The [gallery](../cmd/game/pictures.go) releases outgoing scene art after transitions and trims idle textures against a soft 128 MiB budget. This counts uploaded pictures and their smaller copies. The GPU figure also includes shared atlases, composed surfaces and engine buffers.

## Shipping the game

Run `mise run build` on a Mac with the Xcode Command Line Tools installed. It creates two ZIP files in `dist/`. Extract the whole archive before playing.

- **Windows x64** — Open `Knifedrop.exe` from `Knifedrop-windows-amd64.zip`.
- **macOS 13 or later** — Open `Knifedrop.app` from `Knifedrop-macos-universal.zip` on Apple silicon or Intel. The app saves to `~/Library/Application Support/Knifedrop/`. The build uses an ad hoc signature. It does not notarize the app.

The [artwork build](../tools/prepare/main.go) converts source PNGs to compressed, premultiplied textures with smaller sizes and a flag for opaque backdrops in a fresh staging directory. Animation files are copied unchanged. The builder and development client still read the original PNGs.

Ship the program with `assets/` beside it. The [loader](../session/assets.go) also supports running from the project root. [Ebitengine](https://ebitengine.org) draws the game. [Lint rules](../.golangci.yml) keep the simulation independent of graphics, input and the clock.
