# Go remediation plan

The goal is for a preview, a command and a test of that command to agree. Preserve the engine's legal choices, saved commands, random streams, event order and game rules. Use local Lua scenes with the test pack. Leave the shipped content alone.

Run `mise run check` after each phase. Keep the original failing cases as independent Go test overlays until their fixes land. Put permanent tests in the affected packages and use KDH scenes for behaviour visible by text. Review the changes against the working tree at the start of this pass.

## 1. Establish the baseline

- Reproduce the three failures against the current tree. Record both outcomes of the hidden move, the exact card and roll chosen on release, and whether the dice refusal succeeds.
- Add controls for the underlying rules. Changing an unseen move can change actual damage while the visible forecast stays the same. Dragging Guard normally spends the indicated die. Two separate rolls showing 1 can pay and receive a mark.
- Finish with the controls passing. Strengthen each control with the disputed case in the corresponding phase.

## 2. Combat predictions

- Give each simulation its own record of withheld draws, rolls and enemy intentions. Distinguish the gap inside an action before an enemy can choose from an already withheld choice. Register a hidden choice once per enemy.
- Let forecasts and warning rehearsals share that record's rules. Keep actual play independent of the forecast. Treat use limits and temporary effects consistently when a hidden draw or move determines whether a response is spent.
- Keep a known estimate with a warning when hidden information can change it. Reserve an unavailable estimate for an unresolved decision. Avoid announcing that an enemy was definitely stopped if the rehearsal depends on hidden information.
- Check interrupts and delays against both hidden outcomes, including a control with an unlimited effect. Verify that a forecast without a warning agrees with actual health loss, and that forecasts reveal no hidden move. Check save and replay behaviour.

## 3. Combat interactions

- Resolve a click or drag against the current selection and legal commands without changing the screen. Return the proposed selection and any complete command. Only the execution path may change input state, play a sound or commit a move.
- Use that result for hover previews and for mouse and keyboard activation. Keep pointer guards and layout separate. An explicit drag supplies its own endpoints even when another card is waiting to cover a die.
- Compare the exact previewed and recorded commands for a drag during a cover, both payment directions and ordinary play. Check partial payments, cancellations, ability use, manual charges and occupied sockets.

## 4. KDH dice matching

- Keep all interchangeable roll IDs until a legal command satisfies the whole request. An exact ID fixes that roll. Distinct payment positions need distinct rolls. Preserve ambiguity errors for distinguishable dice and the distinction between omitted and empty payment.
- Use the same dice constraints for normal moves, forecasts and refusal assertions. Only default an omitted payment after applying the named constraints. Keep deterministic tray order and the existing command format.
- Check two identical rolls, a single roll, mixed names and IDs in both orders, repeated values, explicit conflicts, marked or held dice, refusals and replay.

## 5. Listener construction and final audit

- Build the complete roll trigger before collecting listeners. For a forecast retain an undisclosed roll. For a real roll use the physical result that just landed, including a second result from a borrowed die.
- Verify binding and mark conditions in both paths. Check that the listener needs no subsequent write to the trigger.
- Run the original three reproductions together, the KDH fixtures, the full checks and an uncached Go suite. Inspect the final diff for obsolete paths, unintended changes and formatting.

## Results

All five phases passed `mise run check` in order. The final audit also checked ability drops before the tray is drawn, preserved ability selection after an ineligible click and verified that KDH still asks for a missing modification.

| Case | Verified outcome | Permanent regression |
| --- | --- | --- |
| Hidden enemy move | Both outcomes show the same estimate of 1 with a question mark. The third enemy can still attack. Actual losses were 1 and 13. Unlimited effects still give a definite answer in the control cases. | [Enemy plans](../engine/internal/run/plan_test.go) and [KDH scene](../testdata/kdh/hidden-interrupt.jsonl) |
| Drag during a cover | Hover and release chose Guard with the same die, left Paint out of the command and gained 10 block. | [Combat input](../cmd/game/payment_test.go) |
| Two rolls showing 1 | Paint spends one and covers the other. The same request with `"fails":"dice"` is rejected. A single physical roll cannot do both jobs. | [KDH matching](../internal/play/table_test.go) and [KDH scene](../testdata/kdh/interchangeable-dice.jsonl) |
| Borrowed die | The binding responds to the new face even while the old roll remains in the tray. The preview keeps the new face hidden. | [Borrowed roll](../engine/internal/run/pace_test.go) |

All three original reproductions passed after the fixes. To repeat the repository checks, run `mise run check`, `mise exec -- go run ./cmd/kdh testdata/kdh/*.jsonl` and `mise exec -- go test -count=1 ./...`. The final run passed all 21 KDH scenarios and the uncached Go suite.

## Follow-up review of `322a1bf`

Each of the six phases below passed `mise run check` before the next began. The tests use the test pack and local scenes.

| Phase | What the checks cover |
| --- | --- |
| 1. Reproduce the failures | [Fading interrupt](../testdata/kdh/fading-interrupt.jsonl), [borrowing and holding](../testdata/kdh/borrow-or-hold.jsonl) and [dragging Guard](../cmd/game/hold_test.go) establish the underlying game rules. |
| 2. Predict aura use | [Forecast tests](../engine/internal/run/plan_test.go) compare both hidden moves. Both show 6 incoming with a warning. At 8 HP the player can die or survive with 2 HP. A permanent interrupt still guarantees a stop. |
| 3. Match dice | [KDH tests](../internal/play/table_test.go) require a choice between identical rolls when only one can be held. Borrowing by name takes the first legal interchangeable copy. Refusal checks and forecasts use the same references. |
| 4. Resolve a drag | [Focus tests](../cmd/game/hold_test.go) compare the full command before Tab, after Tab and on release. [Socket tests](../cmd/game/payment_test.go) check where the die lands. |
| 5. Remove redundant work | Forecasts skip the warning snapshot used for playback. [MoveCount](../engine/internal/run/record.go) reads the length of the committed history without copying it. |
| 6. Verify the changes | All 23 KDH scenarios and the uncached Go suite passed. Race checks passed for `internal/link`, `internal/checkpoint`, `session`, `internal/play` and `engine/internal/fight`. |

On an Apple M3, `BenchmarkForecast` went from 184 allocations and 53,768 bytes per call to 137 allocations and 48,680 bytes. Reading the count for 500 commands went from 98,304 bytes per call to zero. These measurements cover the two operations in isolation. To repeat the current benchmarks, run `mise exec -- go test -run '^$' -bench '^(BenchmarkForecast|BenchmarkMoveCount)$' -benchmem -benchtime=400ms -count=3 ./engine/internal/run`.

## Follow-up review of `31458fc`

Each phase passed `mise run check`. Both `mise exec -- go test -count=1 ./...` and `mise exec -- go test -race -count=1 ./...` passed across all 23 packages with tests. The game rules, command format and save format are unchanged.

| Phase | Result |
| --- | --- |
| 1. Pin down the behaviour | [Shared binding](../testdata/kdh/shared-binding.jsonl) shows how the same two values can mean defeat or survival. [Group interrupt](../testdata/kdh/group-interrupt.jsonl) checks a guaranteed stop. The [hover test](../cmd/game/hold_test.go) uses the window's tick and draw paths. |
| 2. Resolve dice | Play, preview and refusal checks distinguish payments that share a binding counter from those that use independent counters. Ordinary bindings and enchants still allow payment by value. Borrowing by name skips held dice and asks when the choice affects what can be held. |
| 3. Forecast group effects | The [engine tests](../engine/internal/run/plan_test.go) cover limited, fading and unlimited effects. A visible target can guarantee use of a delay or interrupt. A hidden reaction can still make the damage uncertain. |
| 4. End the drag | Releasing over Guard after pressing empty space commits nothing. The release frame and the next frame preview the same command and zero incoming damage. |
| 5. Avoid repeated work | KDH reuses one view per decision and formats only the requested page of choices. Static effects skip the hand, dice and enemy snapshots that Lua receives. |
| 6. Preserve independent histories | A candidate adds one immutable entry. Recordings and saves still contain all commands in order. A rejected write leaves the previous run and log intact. |
| 7. Verify | All 25 KDH scenarios passed. The 16 review cases produced the expected outcomes or requests for clarification. Output from 34 comparison commands matched the previous build byte for byte, including all 16 pages of a 308-choice fight. |

### Allocation checks

Approximate bytes allocated per operation on an Apple M3, measured with the test pack. The logged move benchmark uses a recorder that does no I/O. Full checkpoints and durable log writes still process the complete history.

| Operation | Before | After |
| --- | ---: | ---: |
| First 20 of 308 choices | 84.1 MB | 272 KB |
| Text preview of a two-die payment | 249 KB | 100 KB |
| Engine forecast of that payment | 38.4 KB | 37.3 KB |
| Logged move after 1, 500 or 5,000 commands | 295, 393 or 1,226 KB | 294–295 KB |

Repeat the measurements with the [KDH benchmarks](../internal/play/table_test.go) and the [history benchmark](../engine/internal/run/record_test.go).

```sh
mise exec -- go test -run '^$' -bench '^(BenchmarkChoicePage|BenchmarkPairForecast|BenchmarkLoggedMove)$' -benchmem -benchtime=250ms -p 1 ./engine/internal/run ./internal/play
```
