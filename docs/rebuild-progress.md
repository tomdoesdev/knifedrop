# Playable engine rebuild

On `codex/core-rebuild`, run this from the repository root with the [project toolchain](../mise.toml).

```sh
go run ./cmd/rebuild
```

**Wake up** starts a fresh run. **Continue** restores the exact decision you left, including a fight or an outstanding choice. The default game remains `go run ./cmd/game`. See [design intent](../DESIGN.md) and the [broader roadmap](rebuild-merged.md) for the longer-term direction.

## Play a short run

- Pick a stack with a click or **1–3**. Passing a service discards it. To hold it, advance another pile. **L** then a stack looks one card down. **H** then a stack swaps the top two. Finding the portal or boss leaves the decision to enter with you.
- Hover an enemy for its move, timing and remaining break requirement. The red line is this turn. Hover a card or die for help. Drag a die onto a card, or click the two in either order. An attack waits for a target. Point to preview and click to commit. Block resolves when paid. **Right click** cancels a selection.
- Drag a die to **Turn over** to flip it. **Borrow** rolls an extra die now and costs one roll next turn. **Redraw** can replace specific cards or your whole hand once a fight. **E** ends a turn. **Space** skips playback.
- Collect the prize after a fight. Press **D** or click **Upgrade** to spend one unit on one of two changes to one deck copy. You may save it for later. Equipment takes effect on acquisition. Inspect it with **E** at the table.
- The portal brings your build to the next phase. Camp lets you rest or forget a card. You can also return to the table and leave Camp available. Beat the boss to escape. Both endings offer another run. **Esc** cancels, closes a panel or opens the menu, including **Save & title**.

### Verified route on seed 7

Use `go run ./cmd/rebuild -seed 7` and choose **Wake up**. Other seeds can put the rooms and cards elsewhere.

1. Choose stack 2. Use the orange **Ember** die on **Jab** and aim at the first warrior. The forecast drops from 14 to 7 incoming. Click to defeat him. This is a good point to try **Save & title**, quit, relaunch and **Continue**.
2. Flip the leftmost 1 to 6. Spend it on **Haymaker** against the remaining warrior. Collect the upgrade and leave it unspent for this route.
3. Enter the portal on stack 2. Visit Camp on stack 1 and rest. The sample allows resting at full health. Use **L, 3** to find the King, **H, 3** to bring him forward, then **3** to enter.
4. Pay the leftmost 4 for Haymaker, target the King, then use the marked 1 on Guard. End the turn. The King deals 8 after block. On turn two, spend the 4 on Haymaker to win with **42 health**. Select **Wake up again** to start over.

## Follow one decision

The first graphical milestone was the paid Jab above. Its path is still short enough to trace across the client and engine.

1. [Input](../cmd/rebuild/input.go) looks up a command by its exact card, roll and target in the [legal choices](../engine/internal/run/choices.go). A roll has a different identity from its die. Equal numbers and repeated copies are safe to select independently.
2. [Run.Play](../engine/internal/run/run.go) checks the decision number and complete command, resolves on an isolated copy, then publishes state and records the command together. A rejection or failing hook discards all speculative work. Deal, draw, roll and offer randomness have separate saved streams.
3. [Combat](../engine/internal/fight/combat.go) pays once, applies the actual payment bonus and processes equipment in acquisition order. Only direct hits trigger the listeners. [Forecast](../engine/internal/run/view.go) uses the same rules to answer what happens if you play and then end the turn. It stops at a new decision, hides future draws and leaves live randomness alone.
4. [Playback](../cmd/rebuild/playback.go) consumes ordered events with source, target and public frames. It can place a hit on the contact frame without reconstructing the game from the final health total. The engine has no window, disk or clock dependency.

The second review removed duplicated upgrade state. A branch lives once on the owned card ID. Combat piles reference copies. A roll carries a die reference and face index, so both the display and the rules read the same carvings. Dropping combat at any exit drops temporary dice and grants with it. The run keeps the hero and [three piles](../engine/internal/dungeon/table.go) throughout.

### Saving, continuing and replaying

The [shared session](../session/core/slot.go) records the next complete decision before publishing it and atomically replaces `runs/core-v3/current.json` after each accepted decision. A failed recording cancels the move. A failed checkpoint keeps the recorded decision available for retry or recovery, including a pending pick. Chapter access lives in a separate profile. Both clients share the new folder and leave previous versions alone. Starting over archives the previous slot as `previous-*.json`. The last completed command recording is `last-run.json`. Use `-dir` for a separate slot. Save files contain private state. They are local files with corruption checks, and require a matching rules version and Core fingerprint.

[Restore](../engine/internal/run/record.go) reads a checkpoint directly. [A paid reveal](../engine/internal/fight/continuation.go) stores three distinct options and the work left to do. No suspended interpreter is needed. To independently check a checkpoint, including one waiting on a choice, run `go run ./cmd/rebuild -verify runs/core-v3/current.json`. This replays the embedded recording through ordinary validation and compares the full serialized result without writing anything.

### Authoring Core

[Core](../assets/core/core.lua) is required and read on launch. It supplies the class, dice, cards, branches, ability, equipment, encounters, moves, boss, rooms, rewards and chapter. Edit the Lua and relaunch the same executable. The sample title uses the first class and chapter by sorted key. [Content.New](../engine/internal/run/run.go) also accepts explicit keys.

The [loader](../content/read.go) checks tables against [definitions and references](../content/pack.go). Prefer data. For example, the glove's named Lua hook receives damage and requests a checked damage operation. It cannot access the run. Scripts have no standard libraries, global access or captured variables and run with an instruction budget. These are constraints for authored content. Running arbitrary untrusted mods remains outside this build.

## Verification record

The branch started at local main `f8000bb` after fetching origin at `8b6142d`, preserving both local documentation commits. The old game was built, launched and captured before implementing the attack. The rebuild uses the same assets and adapts the original drawing, puppet and sound code. Its rule dependencies are confined to [engine](../engine/internal/run/run.go) and its internal Core package.

| Treatment | Evidence |
|---|---|
| Retained | Compare the 1-to-6 flip and 5 / 3 / 4 roll sequence in [flip](../scenarios/dice-ability-flip.jsonl) and [borrow](../scenarios/dice-borrow.jsonl) with [engine cases](../engine/internal/run/invariants_test.go). Compare independent piles to [the original opening](../scenarios/stacks-start.jsonl). |
| Changed | [Journey tests](../engine/internal/run/journey_test.go) check the portal, automatic gear, Camp and per-copy upgrades. [Continuation tests](../engine/internal/run/record_test.go) exercise exact twin payments and duplicate offers. The sample lets you borrow on consecutive turns. |
| Retired | Star ladders, fragments, equipment cards and slots, the six-win quota and a sudden boss at full threat have no parity requirement. |

Run `mise run check`, `go test -race ./engine/... ./cmd/rebuild` and `go test -bench . -benchmem ./engine`. The existing `mise run perf` measures the original game. Its fixture now uses supported script instructions and three available debug cards. The rebuild logs CPU time spent in Draw during scripted launches, excluding screenshot readback. This excludes display latency and GPU completion.

The full project check, race checks and legacy profile passed. Both graphical commands built. The 27 new tests include 32 seeded completions with replay. Statement coverage was 93.6% in the engine and 92.3% in its Core loader. On an M3, one attack forecast averaged 2.7 µs. The 1280×720 continuation through victory spent 1.75 ms at the 95th percentile in Draw, with one frame reaching 87 ms. Initial asset loads can still hitch.

### Reproduce the graphical checks

Run from the repository root with a display. These [input files](../cmd/rebuild/testdata) send only normal mouse and keyboard actions. Coordinates use a 1920×1080 logical stage. Screenshots go to `dist/new`.

```sh
mkdir -p dist/new runs
go build -o dist/core ./cmd/rebuild
trial=$(mktemp -d runs/check-XXXXXX)
dist/core -seed 7 -dir "$trial" -script cmd/rebuild/testdata/start.input
dist/core -verify "$trial/current.json"
dist/core -seed 7 -dir "$trial" -script cmd/rebuild/testdata/escape.input
dist/core -verify "$trial"/previous-*.json
loss=$(mktemp -d runs/loss-XXXXXX)
dist/core -seed 7 -dir "$loss" -script cmd/rebuild/testdata/defeat.input
dist/core -verify "$loss"/previous-*.json
```

- Tested on Apple silicon. The win took 15 commands. Four empty turns after entering combat gave a five-command defeat. Both restarts returned to the table. The win produced identical recordings and checkpoints at 1280×720 and 960×540 with audio enabled on the smaller run. A separate nine-command route exercised the chest, upgrade, partial redraw and loan.
- Compared the original and rebuilt title, table, opening combat, aim, hit and ending at 1280×720. Corrected card masking, timing, the full-health Camp prompt and low-contrast numbers. The simpler HUD reports the current phase or encounter. Frames remain in `dist/reference`, `dist/new` and `dist/small` in this worktree.
- In `dist/variant`, the same binary ran a Lua-only change to the class, chapter, encounter, die faces and attack. Paid with the second matching 2, saved at three identical Guards, relaunched and chose the middle one. Replay verified both checkpoints. The attack paid once, dealt four damage, added a combat die and granted three block after the choice.

## Scope and next steps

The sample uses a single class and chapter, two phases, three card definitions and one boss. Each deal compares twelve candidates over short sequences of choices. Camp opens in the final phase. Each phase refreshes both tools. Flip and borrow are once per turn. These choices keep the sample quick to test. Balance and general content migration can wait.

1. Extend costs beyond one die and add interacting enemies, guard and disruption. Compare exact payment, timing and previews with small cases.
2. Add visible threat bargains and preserve previously exposed offers. Extend event and equipment operations, including Blacksmith combinations.
3. Add persistent chapter access and explicit class and chapter selection. Exercise additional content packs through the same API.
4. Measure a larger game and review save compatibility, authoring, distribution and platform coverage before considering a release switch.
