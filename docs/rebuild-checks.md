# Rebuild checks

The [merged roadmap](rebuild-merged.md#roadmap) is the scope for this branch. Keep original saves and the default launch intact during comparison. Use [the design](../DESIGN.md) for new behaviour.

## Evidence

| Rule | Expected result | Evidence |
|---|---|---|
| Retain physical payment | Two equal rolls can have different effects. Keep the chosen copy through the preview and payment. | [Die identity](../headless/compare_test.go), [marked payment](../scenarios/dice-paid-with.jsonl) |
| Retain timing | A delay moves a cast later. A break prevents that cast. | [Break](../scenarios/breaking-an-attack.jsonl), [delay](../scenarios/delaying-an-attack.jsonl) |
| Retain luck decisions | Flip the selected face, redraw once, repay a loan next turn. Compare relative effects independently of shuffle algorithms. | [Flip](../scenarios/dice-ability-flip.jsonl), [redraw](../scenarios/redraw-your-first-hand.jsonl) |
| Change prevention | Each move defines what stops preparation and what ends an active effect. Test the two permissions independently. | [Enemy moves](rebuild-merged.md#10-enemies) |
| Change the journey | A portal preserves the run. A boss unlocks the next chapter. Spending the last threat step leaves current offers available. | [Journey requirements](rebuild-merged.md#6-a-whole-run) |
| Change rewards | A branch belongs to one copy. Gear is active on acquisition. Merging two pieces leaves the deck alone. | [Cards and equipment](rebuild-merged.md#5-cards-class-and-equipment) |
| Retire | Stars, cross-class fragments, a separate equip action, a forced boss at full threat and a six-win quota have no parity target. | [Original examples](../scenarios/) |

Run `go run ./tools/compare scenarios/*.jsonl` to check the reference against itself. That verifies the harness, including expectations and refused commands, across 528 original files. It does **not** establish equivalence between engines. The comparison stops at the first difference in view, legal options, ordered events or private data. Private evidence belongs in tests only. Use an equivalent setup at the start of each retained rule, and split the comparison where mechanics differ. Keep the original simulation tests for private invariants.

[Matched fights](../headless/retained_test.go) exercise both engines directly. For each of 24 seeds and three costs (an exact six, odd and even, two evens), give the original fight the same four faces as Core. Compare flipping, refusing an empty payment, legal subsets, physical payment, hit, timing and remaining state. Stop before the next independent shuffle. The [luck comparison](../headless/luck_test.go) tries all 31 nonempty redraw selections on a five-card hand with only three fresh cards, then checks each of four possible loans and the repayment turn. The [stack comparison](../headless/retained_stacks_test.go) checks a refused pass, a peek, a reload and swapping a chest ahead of the fight. Run `go test ./headless -run TestRetained -count=1`.

These comparisons cover equivalent setups. The sample uses its own authored damage, delay and break rules. Old tuning, class lists and every historical scenario are outside the comparison.

[Seeded journeys](../engine/internal/run/journeys_test.go) follow legal player commands across the shipped class and chapter combinations. On every move, restore a separate copy, run the command on both, compare steps and private facts, and check a replay of the resulting journey. That covers eight seeds for each of four starting combinations. Separately, [reachable victories](../engine/internal/run/journey_test.go) exercise the first chapter on 32 seeds. [A Lua-only extension](../engine/internal/run/extension_test.go) adds a class and a three-phase chapter and checks victory and reload on eight seeds.

## Engine evidence

The [fight](../engine/internal/fight/) can change the combat field. It has no access to a pile, shop or save. The [run](../engine/internal/run/) applies typed [facts](../engine/internal/run/facts.go) to a separate accepted state and checks it against the draft before publication. Tests rebuild each decision independently. The terminal uses the same public choices as the graphical client. Both submit the same [commands](../engine/internal/run/command.go). [Signed contributions](../engine/player/sum.go) explain how the payment, target and protection changed a result.

- [Enchantment, exact sockets and charge](../engine/internal/run/payment_test.go) follow one marked roll through restore, forecast, payment and replay.
- [Team formations](../engine/internal/run/formation_test.go) exercise prevention, active disruption, delaying and breaking a heal, then compare the remaining danger to the forecast.
- [Hooks and expiry](../engine/internal/run/hook_test.go) check data and script requests against the same action rules. [Removal](../engine/internal/fight/lifetime.go) distinguishes a renewed copy from the old one. The [reaction limit](../engine/internal/fight/hooks.go) stops a chain after 256 reactions. A deliberately looping removal reports the nested sources and leaves the original payment available.

The [second chapter](../assets/core/core.lua) exercises the [dealer](../engine/internal/dungeon/compare.go) and a second class without Go cases for either. [Held stock and forging](../engine/internal/run/service_test.go) and [threat, the Hook and restored offers](../engine/internal/run/danger_test.go) cover changed rules. The [deal study](../engine/design/study.go) exposes rejection reasons, sample paths and scoring to Studio. The sample counts a revealed mystery by its outcome. Invalid opening mixes fail separately from exhausting candidate attempts. The normal final Camp is guaranteed by its opening position. No legal command discards an exit. Scouting alone leaves a future threat assignment open.

## Clients and recovery

[Session faults](../session/core/slot_test.go) cover refusing a recording, keeping a move pending after a failed checkpoint, retry, a stale second writer, read failure and a win interrupted before unlocking the next chapter. [A paid pick](../session/core/pick_test.go) survives restarting in that gap. The clients share one Core folder and never open the original game's slot.

[Scripted controls](../cmd/rebuild/testdata/) use fresh directories. On seed 7, start and escape resume a fight, then finish in 15 commands at 42 HP. Defeat ends in five commands. Verify the archived checkpoint after restarting. With the resulting chapter profile and no active save, vault starts a Shaman, visits the trader between two threat bargains, combines gear, upgrades one copy, exposes two guards and makes a two-die payment. A disposable copy of Core follows the [paid reveal and restart](../tools/core-playthrough.js) through the same buttons. These checks exercise the sample content. Balance and the readability of each decision still need player feedback.

## Studio

Use **Core** in Studio to edit the rebuilt pack. [Field descriptions](../content/schema.go), [actions and hooks](../content/effects.go) and [trial reports](../engine/design/study.go) come from Go. The form writes an assignment above the final `return pack`, retaining the original declarations and named scripts. The Lua view edits the full source. Save checks the opened revision under a file lock. A trial follows the selected class and encounter without a player profile. It uses a short, deterministic attack policy. An unfinished trial is inconclusive. The [operation registry](../content/effects.go) binds each effect to its [combat handler](../engine/internal/fight/reaction.go), words, symbol and an optional price key. Studio uses existing prices for direct damage, block, delay and unconditional on-play effects with a price. Conditional, scripted and unpriced effects leave the score partial. Scoring and sampling do not tune the pack.

## Safety

- A failed Continue can retire only the exact bytes it rejected. A read failure doesn't authorize removing anything. See [the second-window regression](../session/session_test.go).
- Studio checks the current contents before undoing a published file. If a second editor changed it, that edit survives. See [rollback tests](../cmd/studio/transaction_test.go).
