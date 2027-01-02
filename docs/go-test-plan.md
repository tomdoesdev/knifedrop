# Go test simplification plan

**Start with the engine tests.** They finished last in every full run. Reusing the test pack and the run already restored for each move avoids repeated parsing and 1,280 extra restores across two journey tests. Keep all seeds in the default suite.

I reviewed 463 top-level tests in 91 Go test files across 22 packages, including the new CLI and text play tests. Every test in the inventory ran under `go test ./...`. The count excludes subtests, other worktrees and `BenchmarkForecast`, which runs separately. Two redundant tests can go and four can fold into their neighbours, leaving **457 top-level tests**.

## Measured results

| Trial | Median wall time | Range | Median for `engine/internal/run` |
|---|---:|---:|---:|
| Current suite | 12.94 s | 12.25–20.59 s | 11.76 s |
| Sections 1–3, all seeds | 11.78 s | 11.60–11.90 s | 10.69 s |
| Sections 1–3 plus optional short mode | 7.30 s | 7.27–7.76 s | 6.05 s |

The full trial saved **1.16 seconds** at the median. One baseline run was unusually slow. Treat the numbers as estimates. Go runs packages concurrently, so individual savings do not add up to the wall time saved.

I alternated three runs of each variant on the same snapshot with Go 1.27.5 on macOS arm64, a warm build cache and `go test -count=1 -json ./...`. Temporary Go overlays held the proposed changes. The last variant also used `-short`. All nine runs passed. No test or production changes are part of this plan.

In a separate coverage comparison against the working tree, the current suite and sections 1–3 covered exactly the same 4,377 blocks and 6,514 statements across the eight affected packages. Matching coverage does not prove the assertions are equivalent. The checks to retain are listed below.

## 1. Remove duplicated work in the engine

- [Load the unchanged test pack once](../engine/internal/run/journey_test.go#L10) per test process. Have [`startFight`](../engine/internal/run/run_test.go#L11) call `ready` and enter the fight. Each case still gets a fresh run. The 31 redraw masks and 16 invalid checkpoint cases no longer need separate Lua loads. Their respective median times fell from 0.19 s and 0.15 s to 0.01 s each. Keep edited packs private. [`TestPackedItemAddsNothing`](../engine/internal/run/supply_test.go#L377) even edits gear definitions in place.
- [Reuse the restored journey](../engine/internal/run/journeys_test.go#L52). In the sample, `TestSeededJourneys` and `TestShippedJourneys` made 837 and 443 extra restores respectively. Each time, they played the same command a third time for a forecast check. Save once before the choice, restore the twin from those bytes, and compare a fresh save with those bytes after forecasting. Play both runs and compare steps, state, history and choices **before** using the twin to finish the turn when `Uncertain` is false. Keep the final replay and the [standalone forecast check](../engine/internal/run/hook_test.go#L56).
- [Reuse views in `TestAnyAuras`](../engine/internal/run/soak_test.go#L145). Read each run's view once after the play. Use those views for equality, the secret check and immediate losses. Refresh the twin's view if it advances. Keep all 150 generated packs and the requirement for 60 valid fights. The observed run accepted 75.

## 2. Merge tests that exercise the same path

No two top-level test bodies matched exactly after ignoring comments and indentation. Two tests repeat checks already covered elsewhere. Four more can fold into existing tests with their unique assertions preserved.

| Where | Change | Regression checks to retain |
|---|---|---|
| [Session migration](../session/slot_test.go#L204) | Drop `TestPackagedChapterAccess`. It writes the same temporary `core-v9/chapters.json` and calls `priorChapters` as in the version 9 case of `TestEveryOldFolderKeepsItsChapters`. | Losing the unlock for any supported old format. Keep the [actual app path test](../session/places_test.go#L12). |
| [Session recovery](../session/slot_test.go#L83) | Fold [`TestFinishedRunOpensWithoutWriting`](../session/slot_test.go#L310) into `TestRecoverWinAndStartFresh`. Compare `last-run.json` with `os.SameFile` before and after the second reopen, then call `verifyFresh` on that slot. This saves one full trip to the boss. | Rewriting the record, announcing an unlock twice or carrying the win into a new run. Keep the separate `current.json` failure with changed content. |
| [Puppet loading and poses](../look/look_test.go#L46) and [movements](../look/movements_test.go#L25) | Load each person once in `TestEveryoneHasEveryMovement`. Loading already covers `TestEveryoneIsAPuppet`. Move the clip loop from `TestClipsUsePosesThatExist` alongside `canDoEverything`. | An unreadable puppet, an unknown pose in **any** clip or a movement with no landing. Report the person and clip, and keep checking the other people. |
| [Marked payment](../engine/internal/run/invariants_test.go#L15) and [damage breakdown](../engine/internal/run/sum_test.go#L7) | Return the play and end-turn steps from `checkPrediction`. Move `TestPaymentExplanation` into `TestActualPayment` and use the end-turn steps in `TestPlaybackIsolation` to avoid staging the same defence twice. | Charging the wrong die, losing the +5 bonus or −2 overkill adjustment, consuming block at the wrong time or sharing mutable playback data. Retain replay after the deliberate mutations. |
| [Two writers to one log](../internal/play/log_test.go#L68) | Merge `TestLogHasOneWriter` and `TestLogTakesAMoveOnce` into two named cases for a stale writer submitting the same move or a different one. Give each its own log. | The first write must succeed and the stale write must fail, leaving the file and the second writer’s state unchanged. The same-move case currently checks only the error. |

## 3. Cut repeated setup and calculations

- **Content** — [`TestFileProblems`](../content/read_test.go#L95) currently loads 12 invalid packs five times each. Run the 11 single-message assertions once each and repeat the ordered multi-message case five times. That reduces 60 loads to 16. The median fell from 0.49 s to 0.10 s. Keep [`TestErrorsSayWhere`](../content/read_test.go#L269) for exact error order and all distinct `TestAuthorErrors` inputs.
- **Game** — Use a bare app in [`TestEquipmentPage` and `TestDialogueButtonsResize`](../cmd/game/dialogue_test.go#L67), and a small combat view in [`TestEveryDieLands`](../cmd/game/playback_test.go#L97). Use turn 2 for the dice test to skip first-turn actor setup. The [two card text tests](../cmd/game/fan_test.go#L146) need only the kit. Image reading accounted for about two thirds of sampled game CPU time. Keep [keyboard navigation](../cmd/game/focus_test.go#L15), drawing, journal and scene tests on real app instances.
- **Audio** — In [`strength`](../tools/compose/compose_test.go#L37), use `math.Sincos` for the two values at the same angle. The median for `TestEveryoneIsInTune` fell from 5.95 s to 4.09 s. Keep all 10 voices, four notes per voice, 121 frequency offsets and the eight-cent limit.
- **Engine helpers** — In [`TestEveryRoomSavesAndLoads`](../engine/internal/run/room_test.go#L28), call `restore` alone. It [already calls `identical`](../engine/internal/run/record_test.go#L42). Move the one-die-for-two-slots rejection out of the ten-row [socket table](../engine/internal/fight/payment_test.go#L9). The choice count is independent of the cost and faces.
- **Text commands** — [`TestEveryChoiceReadsBack`](../internal/play/exact_test.go#L45) already runs the three packs in parallel and shares a view and offers within each decision. Pass the existing `Exact(c)` string to `readsBack` for parsing and diagnostics. Go evaluates diagnostic arguments even on success, so this cuts three encodings per offer to one. Keep all 72 paths, the uniqueness check, whole-command equality and the final action check. Only four of 66,697 offers were `combine`, so trimming paths risks losing that action.

## 4. Offer a shorter local run if needed

No existing test checks `testing.Short()`. An opt-in `go test -short ./...` could reduce only the following loops. Leave `mise run test`, `mise run check` and the pre-push hook at full strength.

| Sweep | Default | Short trial |
|---|---:|---:|
| [Random auras](../engine/internal/run/soak_test.go#L19) | 150 attempts, at least 60 accepted | First 30 attempts, at least 10 accepted |
| [Inventory journeys](../engine/internal/run/bag_journeys_test.go#L14) | 25 seeds per start | First 5 per start |
| [Test and shipped journeys](../engine/internal/run/journeys_test.go#L14) | 8 seeds per chapter and class | First 2 per chapter and class |

These are trial values. Short mode intentionally misses some interactions. Keep the checks that items actually move and that a backpack fills, all classes and chapters, the complete command round-trip test and all focused regressions in both modes.

## Further simplifications to consider

These are readability improvements outside the timing trial. Pick them up when editing those files.

- [Hidden futures](../engine/internal/run/invariants_test.go#L99) and [hidden supplies](../engine/internal/run/supply_test.go#L390) can share the comparison of public views, choices and every forecast. Keep the different hidden inputs in their own tests.
- Let [`events`](../engine/internal/run/record_test.go#L110) use [`kinds`](../engine/internal/run/move_test.go#L46) to collect step names. In [`TestLimitOnAHit`](../engine/internal/run/pace_test.go#L86), use the forecast already made by [`told`](../engine/internal/run/supply_test.go#L36) instead of forecasting twice. Keep the separate path for tests that edit live state and cannot replay it.
- The invalid [battle](../engine/internal/run/identity_test.go#L10), [aura](../engine/internal/run/aura_test.go#L351), [belt](../engine/internal/run/tool_test.go#L70) and [placement](../engine/internal/run/bag_test.go#L131) cases can share a helper that saves a damaged run and expects restore to fail. Use a fresh state per mutation. Keep bad checksums and incompatible formats separate.
- [`busy`](../cmd/game/playback_test.go#L18) and [`bagGame`](../cmd/game/bag_test.go#L24) load the default pack and immediately replace it. Pass the intended content into the app constructor. Use [`openingHand`](../cmd/game/payment_test.go#L34) for the repeated opening sequence in [the journal tests](../cmd/game/journal_test.go#L44). Keep a fresh app, gallery and save directory for each test.
- Combine [`TestTimingWords` and `TestPlainWords`](../engine/internal/words/card_test.go#L11) into a named table of single-line descriptions. Keep all 12 cases. The [dialog fixtures](../cmd/game/internal/dialog/layout_test.go#L13) can return `fstest.MapFS` directly to remove the type assertions in the layout and inventory tests.

## What to leave alone

- `TestSeededJourneys` and `TestShippedJourneys` run the same helper on deliberately different content. `TestBaggedJourneys` adds equipment moves omitted by `Choices`. `TestReachable` requires a win. Random walks can finish in defeat or stop at the move limit.
- Keep [`TestRedrawOneCopy`](../engine/internal/run/invariants_test.go#L297) alongside the mask sweep. It checks reload, rejection and replay. Keep engine decisions, mouse and keyboard behavior, text disambiguation and recovery after interrupted writes independently testable.
- The remaining packages cover different interfaces. I found no clear candidates to remove.

| Packages | Tests | Coverage to keep |
|---|---:|---|
| `cmd/game/internal/binding`, `cmd/kdh`, `cmd/studio` | 19 | Key meanings, command-line flags, piped input, editing, server behavior and Studio dependency tracking |
| `engine/design`, `engine/internal/dungeon` | 11 | Scene isolation, error messages, legal deals and selection policy |
| `internal/checkpoint`, `internal/fit`, `internal/luafile`, `internal/picture` | 10 | Competing writers, rotations, Lua behavior and pixel conversion |
| `tools/context`, `tools/coreref`, `tools/prepare` | 4 | Links, generated reference, action symbols and packaged assets |

## How to verify each change

1. Run affected packages with `go test -count=3 -shuffle=on` and their package paths. Check failure messages still identify the input, seed or person. Run `go test -race ./engine/internal/run ./internal/play ./cmd/game` after changing shared setup.
2. Compare covered blocks and review the retained assertions. Compare command counts on the same fixtures. Counts can change when the fixtures do.
3. Run `mise run check`. Time at least three fresh `go test -count=1 -json ./...` processes on the same checkout. Compare medians and ranges for the whole command and affected packages. Keep a change for speed only when the result is repeatable.
