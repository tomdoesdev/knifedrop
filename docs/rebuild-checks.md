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

## Safety

- A failed Continue can retire only the exact bytes it rejected. A read failure doesn't authorize removing anything. See [the second-window regression](../session/session_test.go).
- Studio checks the current contents before undoing a published file. If a second editor changed it, that edit survives. See [rollback tests](../cmd/studio/transaction_test.go).
