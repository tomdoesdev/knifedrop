# Running and testing Knifedrop

After reviewing [mise.toml](../mise.toml), run `mise trust` and `mise install`. Use `mise tasks` for the current commands.

## Checking the code

`mise run check` includes [scenario replay](../headless/headless_test.go). Run one file with `mise run headless -- scenarios/stair-fork.jsonl`. Use `mise run fix` for formatting. Optional Git hooks install with `mise run hooks` and check the working tree, including unstaged changes.

[Context audit and trial results](../tools/context/RESULTS.md) explain how to repeat the fault checks.

## Playing in the terminal

```sh
printf 'select 2\nscout select 9\n' | mise run play -- -from scenarios/stair-start.jsonl
mise run play -- -seed 7 -as pip
```

Type `help`, `inspect r2` or `log`. Use `-continue` to resume. A failed replay can be inspected up to the failure.

## Playing the real game

```sh
mise run game -- -replay scenarios/stair-start.jsonl
echo 'wait 500; point 960 950; wait 700; shot fight.png' | mise run game -- -replay scenarios/stair-fork.jsonl -script -
```

See [script steps](../cmd/game/script.go), [profiling](../cmd/game/probe.go) and [sound](sound.md#playing-it). Both clients accept linked stairs. The old placement fixtures only run headlessly.

## What the player knows

[Session](../session/session.go) owns recording and saving. Both clients show [View](../player/view.go) and [Scout](../player/stair.go). [Privacy checks](../player/knowledge_test.go) vary hidden draws and compare scouted play against an uninterrupted run.

## Runs as files

A recording is also a test fixture. Start from a [fight](../scenarios/fumble.jsonl), [exact deal](../scenarios/stair-fork.jsonl) or [whole run](../scenarios/whole-run-through-the-board.jsonl). Each JSON line has at most one setup or action. Attach `expect` for the resulting state or `fails` for part of a refusal.

| Need | Source |
|---|---|
| Commands and valid combinations | [Line](../headless/line.go) and [rejected examples](../headless/headless_test.go) |
| Starting cards, effects and enemies | [Setup and RunSetup](../headless/setup.go), [aura durations](../headless/auras.go) |
| Board | [DelveSetup](../headless/delve.go) and [one-based slots and links](../headless/stair.go) |
| Checks | [Expect, ExpectRun, ExpectEnemy](../headless/expect.go), [forecast](../headless/delve.go), [messages and secrets](../headless/shown.go) |

Use `go doc ./headless Line` or `go doc ./headless Expect` for the JSON keys. Omitted expectations skip that check. Empty lists check for nothing. Use a physical copy number when duplicates matter.

## Recorded runs

Find the first divergence. If the rule change was intentional, play a fresh run to the same outcome, copy its recording from `runs/terminal` or `runs/game`, add a note and retain the final assertions. Patching individual moves can hide a change in the random sequence.

## Saving

Each client has its own save. File replays never replace it. [Session tests](../session/session_test.go) distinguish refusal, failed save and crash. [Save tests](../sim/save_test.go) exercise reconstruction from combat entry and accepted commands. Lua changes invalidate combat replay, so keep cosmetic edits outside the rules folder.

## Shipping the game [Decided]

Ship the program alongside `assets/`. [The loader](../session/assets.go) also supports running from the project root.

## The engine [Direction]

[Ebitengine](https://ebitengine.org) draws the game. [Import and call restrictions](../.golangci.yml) keep the simulation independent of the screen, input and wall clock.
