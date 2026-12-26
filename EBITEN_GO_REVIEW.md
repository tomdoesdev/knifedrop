# Knifedrop Go code review

**Reviewed revision** — `4a04454`. The working tree was clean at the time of review.

The review covered the Ebiten client, Go HTTP server, shared simulation, session management, and player views. It excluded the HTML and TypeScript prototype. Ebiten runs the simulation in-process. The HTTP server is a separate frontend. Both use the same session and simulation code.

The review identified **3 high-priority gameplay issues, 7 medium-priority correctness and integration issues, and 1 lower-priority performance issue**. Fix the first three before treating the Ebiten client as ready to play.

## High priority

### 1. A run can be won without fighting the Keeper

[sim/delve_row.go:48–72](sim/delve_row.go#L48-L72) · [sim/delve_row.go:114–136](sim/delve_row.go#L114-L136) · [sim/ranks.go:169](sim/ranks.go#L169) · [sim/delve_walk.go:294–302](sim/delve_walk.go#L294-L302)

`muster.join` stops adding enemies when all nine ranks are full. Followers and earlier monster bands can occupy every rank before the Keeper's band arrives. Processing the Keeper card still sets `m.Keeper = true`. The `neverWaits` function can only rearrange enemies already admitted to the fight. When the player defeats the ordinary enemies, `beat` checks the flag and awards the run.

**Reproduced in two headless scenarios.** With seed 1 and `ratsx3`, `skeletonsx2`, and `bone_king:3!` in the last three Crown slots, the encounter contained nine ordinary enemies and no Bone King. A second scenario used nine rats and three bombs to verify the win. It ended with one fight, three rounds, and 44 health remaining.

The second scenario can be supplied as JSON Lines to `go run ./cmd/headless /dev/stdin`.

```jsonl
{"run":{"seed":1,"deck":["punch"],"delve":{"id":"crown","row":["","","","","","","rats[rat+rat+rat+rat+rat]x3","rats[rat+rat+rat+rat]x2","bone_king:3!"],"belt":["bomb","bomb","bomb"]}}}
{"walk":true}
{"belt":"bomb","at":"r2"}
{"end":true}
{"belt":"bomb","at":"r5"}
{"end":true}
{"belt":"bomb","at":"r2"}
{"expect":{"run":{"outcome":"won"},"enemies":[]}}
```

**Suggested fix.** Reserve space for the Keeper and its required escorts before truncating other bands. Keep each enemy paired with its starting auras. Add a regression test that includes followers and a crowded Keeper encounter.

### 2. Opening a second talent tree consumes a keepsake but leaves the tree unusable

[cmd/game/talents.go:113–117](cmd/game/talents.go#L113-L117) · [cmd/game/talents.go:231–251](cmd/game/talents.go#L231-L251) · [cmd/game/app.go:153–159](cmd/game/app.go#L153-L159) · [sim/talents.go:235–237](sim/talents.go#L235-L237) · [sim/talents.go:284–292](sim/talents.go#L284-L292) · [sim/talents.go:324–327](sim/talents.go#L324-L327)

The talents screen sends every tree without a selected keystone to `closed`. This screen offers an Open Tree button and keystone cards with tooltips only. Opening a second tree consumes a keepsake. The screen then displays `t.Why` saying the tree is already open.

The separate keystone chooser requires `Undecided()`, which becomes false once the player has a talent from the first tree. Ebiten provides no way to choose the second keystone, which all further talents in that tree require.

**Scenario evidence.** The [talent opening scenario](scenarios/talent-opening-a-tree.jsonl#L2-L10) starts with Striker, opens Shaman, and successfully remembers Totem for free. The native controls stop short of that last step.

**Suggested fix.** Give an open tree with no keystone its own UI state. Reuse the keystone chooser for the selected tree and submit `sim.Remember` for eligible choices.

### 3. Clicking to skip an animation can immediately end the next turn

[cmd/game/app.go:221–245](cmd/game/app.go#L221-L245) · [cmd/game/input.go:113–146](cmd/game/input.go#L113-L146) · [cmd/game/hand.go:384–416](cmd/game/hand.go#L384-L416) · [cmd/game/theatre.go:204–216](cmd/game/theatre.go#L204-L216)

Pointer processing runs before animation skipping. The disabled End Turn button still registers a zone with the ID `"end"`. On release, the client compares the ID captured on press with the current zone and invokes the current callback.

**Trigger inferred from the input path.**

1. End a turn and start the enemy animation.
2. Press the mouse over the disabled End Turn button to skip playback.
3. Hold until the next turn draws the same button enabled, with no discard required.
4. Release over the button. The new callback can end the fresh turn.

Other zones that reuse IDs across state changes may have the same problem.

**Suggested fix.** Consume the entire skip gesture before normal pointer processing. Clear held and dragging state and suppress activation until release. Gate gameplay keyboard commands during playback too.

## Medium priority

### 4. A failed autosave can leave the client showing an obsolete game state

[session/session.go:169–186](session/session.go#L169-L186) · [sim/delve_walk.go:39–48](sim/delve_walk.go#L39-L48) · [sim/run.go:279–282](sim/run.go#L279-L282) · [cmd/game/app.go:122–133](cmd/game/app.go#L122-L133) · [cmd/web/main.go:172–183](cmd/web/main.go#L172-L183)

Both frontends interpret `events == nil && err != nil` as a rejected command. Placing, retrieving, or buckling a board card can succeed without emitting events.

If recording succeeds and the subsequent autosave fails, the command has already changed the simulation. Ebiten returns without refreshing its view. The server returns HTTP 422. A player who retries the apparently failed action operates on an already modified run.

**Suggested fix.** Return a result that explicitly distinguishes refusal, successful application, and a persistence warning. Refresh the view after every applied command and show save failures in the native client. Test a failing save destination with a working recorder.

### 5. Loading an invalid replay can crash the native client on its next action

[cmd/game/app.go:61–71](cmd/game/app.go#L61-L71) · [session/session.go:57–66](session/session.go#L57-L66) · [session/session.go:155–171](session/session.go#L155-L171)

When a replay fails after a valid setup, `session.Replay` intentionally returns a partial session without a recorder. Ebiten logs the error and enters that session. The next valid command calls `s.record.Encode` on a nil encoder before `apply` installs its recovery handler. Automatic walking can trigger this without further player input.

**Suggested fix.** Reject failed replays before entering the session, or provide a read-only inspection mode that disables both user commands and automatic progression.

### 6. The native client cannot use belt tools while walking

[cmd/game/walk.go:19–30](cmd/game/walk.go#L19-L30) · [cmd/game/walk.go:69–86](cmd/game/walk.go#L69-L86) · [cmd/game/walk.go:152–158](cmd/game/walk.go#L152-L158) · [sim/delve_place.go:96–99](sim/delve_place.go#L96-L99)

The simulation permits belt tools to be placed on rooms ahead of the player while walking. The walking screen provides room tooltips without belt selection or placement controls. It normally advances after 1.15 seconds.

**Scenario evidence.** In the [walking belt scenario](scenarios/delve-belt-while-walking.jsonl#L2-L7), the player passes a quiet corner, puts a rope on the skeletons in room 2, then enters combat with the skeleton tangled. Ebiten cannot perform the placement step.

**Suggested fix.** Show the carried belt and eligible upcoming rooms. Pause automatic advancement while the player interacts with these controls.

### 7. Tools attached to fixed cards cannot be retrieved through the board UI

[cmd/game/board.go:83–99](cmd/game/board.go#L83-L99) · [cmd/game/board.go:189–197](cmd/game/board.go#L189-L197) · [cmd/game/board.go:234–242](cmd/game/board.go#L234-L242) · [sim/delve_place.go:254–274](sim/delve_place.go#L254-L274)

The board draws attached tools, stacked cards, and given cards, but `cardsOn` and room selection only handle top-level cards. The player cannot pick up a fixed Keeper or select an attached tool independently.

**Reproduced in the simulation.** With `bone_king:3!` in slot 1 and a rope on the belt, both `{"put":"rope","in":1}` and `{"back":"rope"}` succeed. The native board has no selectable zone for the second action.

**Suggested fix.** Register separate interaction zones for removable attachments. Resolve nested card numbers recursively and use each attachment's own `CanBack` value.

### 8. Keyboard confirmation can attack a different enemy from the one being previewed

[cmd/game/fight.go:137–147](cmd/game/fight.go#L137-L147) · [cmd/game/fight.go:279–284](cmd/game/fight.go#L279-L284) · [cmd/game/picking.go:209–224](cmd/game/picking.go#L209-L224)

The preview gives mouse hover priority. Enter submits `c.Targets[a.aiming]`. Leaving the cursor over the second legal enemy and selecting a targeted card by number key can preview damage on that enemy while Enter attacks the first. Hovering an unrelated zone can also suppress the keyboard preview.

**Suggested fix.** Use one effective target for preview and confirmation, updated by the most recent targeting input. Test switching between mouse hover and arrow keys before pressing Enter.

### 9. The board forecast omits deterministic end-of-round threat

[sim/delve_row.go:360–377](sim/delve_row.go#L360-L377) · [sim/delve.go:245–259](sim/delve.go#L245-L259) · [cmd/game/board.go:442–486](cmd/game/board.go#L442-L486)

`walkAhead` stops after collecting rewards. Completing the round also charges held-card threat and applies held-card effects. The summary uses `Ahead.Threat`, which omits that known cost. Individual cards have holding-cost tooltips. The aggregate display gives no warning when there are zero fights because `dangers` returns early.

**Reproduced headlessly.** With seed 1, 99 threat, an empty Crown row, a camp destination, and a rope in hand, the forecast showed zero additional threat. Walking raised threat to 100 and triggered the Keeper.

**Suggested fix.** Include deterministic end-of-round charges in the forecast or display them separately in the summary. Show whether they trigger the Keeper, even with zero fights. Avoid counting an already committed cost twice during walking.

### 10. The HTTP server holds its global mutex across network I/O and bypasses command validation

[cmd/web/main.go:53](cmd/web/main.go#L53) · [cmd/web/main.go:116–140](cmd/web/main.go#L116-L140) · [cmd/web/main.go:154–172](cmd/web/main.go#L154-L172) · [headless/line.go:63–79](headless/line.go#L63-L79) · [headless/line.go:216–225](headless/line.go#L216-L225)

**Availability.** The shared mutex covers both request-body decoding and response writing. A partially delivered POST or a blocked response can stall every other run request. The server uses `http.Serve` without configured read or write deadlines.

**Validation.** The command endpoint decodes directly into `headless.Line`, bypassing the checks in `headless.Parse`. A request containing multiple commands can silently select one. A move referencing an existing placed card without `at` can dereference a nil pointer during command conversion.

**Suggested fix.** Bound and validate request bodies before locking, reusing the shared line parser for commands. Apply the command and capture a detached response snapshot under lock, then release the lock before writing. Configure HTTP deadlines. Test that a stalled POST allows a concurrent GET to finish and that malformed commands receive a client error.

## Lower priority

### 11. Rendering performs avoidable filesystem lookups every frame

[cmd/game/fight.go:222–226](cmd/game/fight.go#L222-L226) · [look/look.go:113–116](look/look.go#L113-L116) · [cmd/game/start.go:45](cmd/game/start.go#L45) · [cmd/game/kit.go:53–63](cmd/game/kit.go#L53-L63)

Rendering auras with no positive stack count calls `Look.Has`, which performs `fs.Stat` for each applicable aura on each frame. The title screen also repeatedly checks whether a save exists. The image cache already remembers both loaded and missing pictures.

**Suggested fix.** Cache static asset existence alongside images and refresh save availability on title-screen entry or relevant session changes. Code inspection confirmed the repeated calls. Their frame-time impact was not profiled.

## Verification and coverage

These results were recorded during the original review of `4a04454`.

| Check | Result |
| --- | --- |
| `mise run check` | Passed |
| `go test -count=1 ./...` | Passed |
| `go test -race -count=1 ./...` | Passed |
| `go vet ./...` | Passed |
| `golangci-lint run ./...` | Passed with zero issues |
| `mise run headless` | All 397 scenarios passed |
| Additional headless probes | Confirmed Keeper omission and victory, missing threat in the forecast, and legal attachment retrieval |
| Working tree at the end of the original review | Clean |

### Coverage gaps

The largest gap is the Ebiten interaction layer. The [client playback test](cmd/game/game_test.go#L75-L89) checks command playback and view synchronization. The [animation skipping test](cmd/game/game_test.go#L122-L137) directly calls `a.do` and `a.hurry`. These tests bypass much of the rendered interaction and pointer lifecycle.

Prioritize regression tests for crowded Keeper fights, second-tree selection, pointer press and release across animation skipping, failed saves after commands that emit no events, and concurrent HTTP requests with stalled bodies.

### Limits of the evidence

The additional simulation scenarios ran through standard input. The UI, persistence-failure, and HTTP-stall findings came from tracing Go code. The review did not include an interactive GUI playthrough, an injected filesystem failure, a network-stall experiment, or frame-time profiling. The original review made no file changes, commits, or external posts.
