# Run and test Knifedrop

Review [mise.toml](../mise.toml), then run `mise trust` and `mise install` from the project root. Use `mise tasks` to list commands.

## Play a run

| Task | Command |
|---|---|
| Play with graphics | `mise run game` |
| Limit rendering to 1280 pixels wide on slower computers | `mise run game -- -max-width 1280` |
| Play in the terminal | `mise run play` |
| Try a specific adventurer and seed | `mise run play -- -seed 7 -as pip` |
| Resume the last terminal run | `mise run play -- -continue` |
| Try the [wounded start](board.md#try-the-fork-example) with graphics | `mise run game -- -replay scenarios/stacks-start.jsonl` |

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

Press the key under Escape in the game, which is `~` or `§` on most keyboards. That opens the test menu. From there you can:

- add any card or piece of equipment, with any number of stars
- put any memory fragment in a card, or carry it
- put any enchantment on any side of your dice, or get another die of any kind
- give yourself any effect
- change your health, memories, threat and slots
- swap your adventurer, class or whole deck
- try a stop, fight or elite from the table

During a fight, a card you add goes into your hand. You can also win the fight, or get back your exertion, ability and charges. Your adventurer, class and stars only change between fights.

If you open the menu from the title screen, it starts a new run that’s never saved. Your real run is still there afterwards. If you open it during your real run, that run changes.

In the terminal, type `help cheat` to see the same changes as commands. In a scenario, use a `cheat` line, such as `{"cheat":{"do":"card","id":"debug_hit"}}`. [CheatKind](../sim/cheat.go) lists them all, and [this scenario](../scenarios/cheat-building-a-character.jsonl) uses most of them.

Cheats are recorded like any other move, so you can replay a run that used them. `mise run build` leaves the menu out of the game you ship.

## Check a change

Run `mise run check` for vet, lint and tests, including [scenario replay](../headless/headless_test.go). Run `mise run fix` for formatting. To run checks before each commit and push, install the optional hooks with `mise run hooks`. They check unstaged changes too.

Use `mise run headless` to replay all scenarios or `mise run headless -- scenarios/stacks-merchant.jsonl` to trace a failure to its file and line. Run `go test ./headless -run "^TestScenarios$" -count=1` to check the suite’s conventions too. A dungeon ID uses its configured [stacks](../assets/content/README.md#three-stacks-and-exploration-items). Only legacy fixtures provide an explicit stair shape or links. Older content packs without stacks still use the stair.

## Runs as files

A recording can double as a test. Start with a [fight](../scenarios/fumble.jsonl), a [specific deal](../scenarios/stacks-start.jsonl) or a [whole run](../scenarios/whole-run-three-stacks.jsonl). Write one JSON object per line. Each line can contain one setup or one action, plus any checks.

For an exact opening, supply three nonempty arrays in `run.delve.stacks`, top first. Each tail gets enough fights to reach Camp. Use `{"stack":1}`, `{"pass":1}`, `{"stack":1,"tool":"lantern"}`, `{"leave":true}` or `{"keeper":true}`. A recording also includes the expected top copy in `source`. See [merchant and combat](../scenarios/stacks-merchant.jsonl) and [reloading a vault reward](../scenarios/stacks-vault.jsonl).

A combat command names each physical card by its number. In a scenario, use an ID such as `debug_star_hit` or a numbered reference such as `debug_star_hit#4` to select a specific copy. The same notation works in `play`, `clear`, `discard`, `activate` and `find`. A repeated Find only takes copies still in the draw pile.

Use `expect` to check the result. A checked-in scenario ends with a check on or after the last action. Add a short `note` explaining why the case matters. A playable starting position can check the setup itself. Ordinary recordings can stop at any command.

- Omit fields you do not need. Empty groups such as `"log":{}` make no comparison and are rejected. An empty list of cards checks that the pile is empty. An empty aura map checks that there are no auras.
- Use `enemies` for every living enemy. Include each rank once. A rank alone checks occupancy. Add an ID, health, plan or auras for the behavior you are testing.
- Use `fails` with part of the error message. Include an `expect` on the same line to show what stayed unchanged. See [using Set Off before and after sending a Wolf](../scenarios/haunting-setting-off-a-new-hex.jsonl).
- `said` checks the last command’s messages in order. `"quiet":true` or `"said":[]` checks silence. In the [combat log](../scenarios/log-says-where-it-came-from.jsonl), `"by_you":[]` checks that your half is empty even when the other half has entries.
- `ability` checks whether the turn’s ability action is unused. `ability_left` checks remaining charges in the fight. [Marta](../scenarios/abilities-come-back.jsonl) spends her only charge, waits a turn, then gets it back in the next fight.

For example, this checks that a refused play leaves the card in hand and spends no exertion.

```jsonl
{"setup":{"seed":1,"hand":["debug_locked"],"enemies":[{"id":"debug_ogre","at":"r1"}]}}
{"play":"debug_locked","fails":"can't be played","expect":{"hand":["debug_locked"],"exertion":0,"quiet":true}}
```

Before moving or combining a scenario, check its name and IDs in docs, Go tests and tools. [Stair start](../scenarios/stair-start.jsonl) supplies the scouting test. [Unknown memory](../scenarios/unknown-memory-choosing.jsonl) stops at a choice for a Go test to continue. The full run also drives graphics and performance checks. For a manual artwork check use `mise run game -- -replay scenarios/try-crowded-fight.jsonl`. Its [opening position](../scenarios/try-crowded-fight.jsonl) uses the game’s actual cards and enemies to fill the screen.

Scenarios and tests must not rely on anything in [the game's own content](../assets/content/), because it changes all the time. Use debug content instead:

- [Debug cards](../scenarios/content/debug.lua) are named after what they do, such as `debug_hit` or `debug_block`.
- [Debug classes](../scenarios/content/classes.lua) come with fragments and an adventurer for each. Start with `"adventurer":"debug_marta"` or `"adventurer":"debug_pip"` to use them.
- [The debug dungeon](../scenarios/content/dungeon.lua) has its own stops, elites and prices.
- [Debug monsters](../scenarios/content/monsters.lua) are named after the real ones, such as `debug_ogre`. Their health and damage stay the same when you tune the real ones.

Add a fixture when you need a new behavior. Keep existing fixture semantics stable. Debug Lua loads alongside the game for scenarios and stays outside the shipped revision. Some older files and the whole run also use real board cards, conditions and negative cards. Review those dependencies when tuning content. Follow [recorded runs](#recorded-runs) if a change breaks a full run.

Use the real content only to check the content itself, such as whether a card's text fits. No test checks that a real card or fragment does what you meant, so play it.

| What you need | Where to look |
|---|---|
| Commands and which arguments go together | [Line](../headless/line.go) and [rejected examples](../headless/headless_test.go) |
| Starting cards, effects and enemies | [Setup and RunSetup](../headless/setup.go), [aura durations](../headless/auras.go) |
| Piles, tools and checks | [DelveSetup](../headless/delve.go) and [stack commands](../headless/stacks.go) |
| Results and previews | [Expect](../headless/expect.go), [forecast](../headless/delve.go), [visible and hidden information](../headless/shown.go) |

For someone who rolls dice, set them with `"dice":[1,5,3,2]` in the setup. Choose them by what they show, such as `{"play":"debug_odd_even","dice":[1,2]}`. If you leave `dice` out, it uses the lowest ones that work. See [filling sockets](../scenarios/dice-sockets.jsonl).

Use `"your_dice"` to change which dice someone has for the whole run, such as `["debug_spirit_die","plain_die:debug_jagged:debug_wolf@6"]`. Start with the kind, and add its enchantments. A number after `@` is the side it goes on. The first number in `dice` is what your first die shows, and so on.

If 2 dice show the same number, add an enchantment to say which you mean, such as `"dice":["3:debug_jagged"]`. See [choosing one](../scenarios/dice-enchanted-choose.jsonl).

If something lets you choose a die to enchant, add `"die":5`, and `"side":2` if it goes on one side. In the terminal, add `on 5 side 2`. See [a card](../scenarios/dice-enchant-from-a-card.jsonl) and [an ability](../scenarios/dice-enchant-from-an-ability.jsonl).

At a stop, say which of your dice with its place in the list, such as `{"take":"sharpen","own_die":2,"side":5}`. In the terminal, type `take sharpen on die 2 side 5`. Check them with `"your_dice"` under `run`. See [building a die](../scenarios/dice-build-a-side.jsonl).

Run `go doc ./headless Line` or `go doc ./headless Expect` to see the JSON keys.

## Recorded runs

To play a complete seeded dungeon automatically, run `go run ./tools/stacks -seed 2 -delve crown > runs/example.jsonl`, then `mise run headless -- runs/example.jsonl`. Choose `crown`, `chapel` or `forge`. The [automated player](../tools/stacks/main.go) uses public actions and combat forecasts. Its recording checks for stalls and deterministic outcomes. Measure pacing with [human playtests](plan.md).

A recorded run with rules and content stamps is checked before the first deal. To investigate an incompatible recording, start with its original content and rules. Handwritten scenarios may omit both stamps.

Find the first move where the result changed. If the rule changed on purpose, play a fresh run to the same outcome. Copy the new recording from `runs/terminal` or `runs/game`. Add a note and keep the final checks. Editing individual moves can hide a change in the random sequence.

## Who owns the rules

The [original engine proposal](engine-proposal.md) records the design review as it was written. Its code links point to the revision under review. The [implementation audit](engine-audit.md) maps the proposal to current code and checks.

The [command registry](../sim/command.go) checks the recording fields and passes a typed selection to each handler. A fight keeps its board and history between commands. Each resolution gets its own temporary attack and reaction state. Events carry the action, parent and hit that caused them, including the source of a triggered Aura. Author effects and modifiers in [Lua](../assets/content/README.md).

[`sim.Compile`](../sim/content.go) returns a catalog with its own Lua definitions and interpreter pool. A run uses the same catalog for its board, fights, predictions and UI. Pass it to the session when starting, replaying or resuming a run. Independent runs can share read-only definitions. Public lookups return detached descriptions, signs, gear and encounter lists. The resolver borrows the catalog’s internal definitions.

Studio’s [Lua editor](../cmd/cards/web/lua.js) opens an existing file from a [server snapshot](../cmd/cards/lua_source.go). The server checks both content directories and uses the game's sandbox. Only a save request enters the write transaction. The visual forms keep their own restricted serializers and draft revisions.

CodeMirror 6 and its Lua mode ship as a local module with [license notices](../cmd/cards/web/codemirror-LICENSE.txt). Go embeds both alongside the page for the browser and Wails. A normal build needs no JavaScript tools or downloads for the editor. To update it, edit the [CodeMirror integration](../tools/lua-editor/editor.js) or the pinned dependencies in `tools/lua-editor`. For dependency changes, regenerate `bun.lock` there with `bun install --ignore-scripts`. Run `mise run cards-editor` from the project root with Bun 1.4.2. Keep the generated module and license file together. Run `mise run cards-ui` to verify editing, recovery and saving in a temporary project.

The [builder](../cmd/cards/builder.go) stages Lua changes in a [shared transaction](../cmd/cards/transaction.go). It validates the draft, rechecks the original files just before writing and restores earlier files if a later write fails. It compiles each draft separately and uses that catalog for previews, pricing and trials. Two drafts can give the same card or Aura different effects without changing a game in progress. Saves keep IDs and the program revision. [Resuming](../sim/save.go) resolves those IDs against the supplied catalog before replaying any commands.

## What the player knows

[Session](../session/session.go) handles recording and saving. The terminal and graphics share the same [view](../player/view.go) and [table](../player/stacks.go). [Stack tests](../player/stacks_test.go) compare frames across different concealed cards. [Combat privacy tests](../player/knowledge_test.go) check that the draw order stays hidden and scouting leaves play unchanged.

[Predictions](../sim/forecast.go) resolve the same command as live combat. They use public pile contents without consulting draw order. A draw with an uncertain outcome shows a question mark in the attack forecast and leaves the next exertion marker blank. The selected forecast covers the entire turn, including any forced enemy response.

The [client](../cmd/game/events.go) schedules animation and sound from combat events. One incoming strike reports damage dodged, exertion spent, block and health loss together. A partial dodge shows both reactions after a single swing. A play records the original target, direct effects and kills per swing. Health and block events carry the totals at impact. Playing normally and skipping drain the same [timeline](../cmd/game/timeline.go).

The graphical client uses `Session.Frame()` to defer extra target forecasts. Call `Card.Inspect()` on the hand entry before reading all its targets. It finishes the forecasts once against the public fight frozen for that frame. `Session.View()` returns the complete projection for scripts and the terminal.

If a rule breaks during a preview, a [guard](../player/guard.go) shows that result as unknown and keeps the rest of the view. The session prints each problem once. If you then play the card and it breaks for real, the session stops and keeps the save from before that move. `player.Look` and `player.Frame` have no guard, so tests and scenarios still fail on a broken rule.

[Scenes](../cmd/game/scenes.go) own selections and animation updates. The top [panel](../cmd/game/panels.go) gets input first. Switching scenes retires the previous frame’s pointer callbacks.

If saving a move fails, **Save and leave** retries the latest position. A session that has fallen behind another writer cannot replace that writer's save. Keep playing, or save a separate copy in the `recovered-…` folder shown by the game. To continue that copy in the terminal with the same game version and content, use `mise run play -- -continue -dir "/path/to/recovered-…"`. Leaving without saving discards progress since the last successful checkpoint.

Three Stacks uses save layout 31 and rules 30. The [session](../session/session.go) preserves incompatible saves before starting fresh and stops if it can’t keep a copy. Play older recordings with the original build. Explicit grid scenarios have a separate entry path. Existing grid journeys have no automatic conversion.

Each client keeps a separate save. Replaying a file leaves that save alone. A [saved fight](../sim/save_test.go) replays accepted commands against the compiled Lua program. Changing that program stops you from resuming that fight. Between fights there are no moves to replay, so you can carry on as long as everything in the save still exists. Formatting or commenting the same program leaves the revision intact. Keep visual changes in [assets/look](../assets/look/).

Save layout, simulation rules, compiled gameplay and prepared artwork have separate revisions. [Recordings, and saves made during a fight](../sim/save.go), require the current rules and compiled gameplay revisions, even before the first move. A save made between fights requires the current rules, but not the same gameplay. Its new recording uses the gameplay it was resumed with. Every save requires the current layout. Editing artwork leaves all three revisions intact.

## Measure the graphical client

Run `mise run perf` on a machine with a display. The [benchmark](../tools/perf.js) plays a crowded fight with 120 cards in the draw pile, speeds through a full dungeon and opens a deck of 32 distinct faces twice. The last case also records the frame interval after the first deck draw, since a single stall can fall outside the 99th percentile. Each run creates a new `dist/perf-*` directory with frame samples, CPU and heap profiles, scripts and a report. Keep the same hardware and display settings when comparing runs.

Pass an earlier report with `mise run perf -- dist/perf-ABC/report.json`. The task fails if a metric rises by more than 25% and clears its noise allowance. The allowances are 5 ms for the 99th percentile frame interval and the first deck draw, 1 ms for the 95th percentile of update plus draw, and 8 MiB for memory. The accelerated dungeon stresses transitions much more often than normal play.

The [gallery](../cmd/game/pictures.go) releases outgoing scene art after transitions and trims idle textures against a soft 128 MiB budget. This counts uploaded pictures and their smaller copies. The GPU figure also includes shared atlases, composed surfaces and engine buffers.

## Shipping the game [Decided]

Run `mise run build` on a Mac with the Xcode Command Line Tools installed. It creates two ZIP files in `dist/`. Extract the whole archive before playing.

- **Windows x64** — Open `Knifedrop.exe` from `Knifedrop-windows-amd64.zip`.
- **macOS 13 or later** — Open `Knifedrop.app` from `Knifedrop-macos-universal.zip` on Apple silicon or Intel. The app saves to `~/Library/Application Support/Knifedrop/`. The build uses an ad hoc signature. It does not notarize the app.

The [artwork build](../cmd/prepare/main.go) converts source PNGs to compressed, premultiplied textures with smaller sizes and a flag for opaque backdrops in a fresh staging directory. Animation files are copied unchanged. The builder and development client still read the original PNGs.

Ship the program with `assets/` beside it. The [loader](../session/assets.go) also supports running from the project root. [Ebitengine](https://ebitengine.org) draws the game. [Lint rules](../.golangci.yml) keep the simulation independent of graphics, input and the clock.
