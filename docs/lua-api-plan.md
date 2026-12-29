# Simplifying the Lua content API

## Scope and baseline

Keep the common path readable as data. The review counted 64 lists among 68 literal `on_use` fields in 42 gameplay files, two custom choosers among 29 enemy plans, nine constant weights among 15 memory cards and 27 auras with a single matching effect at strength one. These are opportunities to remove repetition, not conversion quotas. Preserve the sandbox for enemy decisions, spirit interactions and dungeon rewards. Combat, board actions, presentation and budget calculations keep their own runtimes.

Start from the populated worktree, including pending Shaman, Studio and scenario changes. Work in the order below. Run the focused package tests after each slice. Make shipping Lua edits after the corresponding readers and safe Studio paths work. Use small temporary Lua libraries or scenario-only definitions for behavior tests. The examples below illustrate syntax, without prescribing balance.

## Milestones

### 1. Read nested definitions without losing data (review 3)

- [x] Split `sim/content_fields.go` into an optional single record and a sequence reader. Keep bare records and dense one-element wrappers where already accepted. Check keys before iterating, reject mixed fields, holes and extra entries on singular records, keep source locations and distinct script keys.
- [x] Audit ability, equipment, map, class always, card clear, choose, passive fields and rule. Preserve real lists for levels, offers, fights, plans and conditions. Keep map-valued fields such as effect strengths separate.
- [x] In `sim/content_delve.go` validate exactly one permitted grant before assigning `Pair.Gives`. Cover missing, empty, multiple, forbidden and malformed grants, including mixed tables. Load the seven existing pairs and nested debug dungeon.

### 2. Accept simple answers directly (review 1)

- [x] Give `CardKind` a typed optional weight reader. In `sim/content_cards.go` distinguish absent, `suits = 0`, `suits = 2` and `suits = function(you) return 2 + you.strains end`. Keep filtered, sorted offers and random draws in `sim/delve_unknown.go`. Add only the specific numeric weight to the policy allowlist. Reject negative and fractional literals.
- [x] Update Studio creation and export in `cmd/cards/fresh.go` and `layers.go`. Reopen both forms. Compare constant and callback choices, zero weight and debug filtering. Convert only constant weights. Check the strength supplied by maintained effects and recall before replacing the three spirit answers with `how_much = n` and Bear's Grip with `on_called_back = { block(n) }`. Keep decisions in Lua.

### 3. Register a simple status once (review 2)

- [x] Expand this example through the existing effect and aura phases in `sim/content.go` and `content_auras.go`.

```lua
effect {
  id = "fierce", name = "Fierce", text = "hits do {n} more damage",
  adds = "damage_dealt", aura = { max_stacks = 99 },
}
```

- [x] Copy the nested options before supplying the shared ID, name and unit effect. Keep independent tags and aura lifetime settings. Reject overrides, extra behavior and collisions in either order. Preserve debug provenance, source diagnostics, hidden grants, effect ordering and lookups by both IDs. Compare with the long form, including references by another aura. Keep mixed statuses such as Poison separate.
- [x] Teach Studio source discovery and patching to show both entries and edit supported fields without splitting the pair. Lock computed expressions and the fixed effect link. Migrate only matching, simple examples after a save/reopen test.

### 4. Share calculations and comparisons (review 4)

- [x] Extract a bounded amount from `sim/rule.go`, `rule_runtime.go`, `action_options.go`, `deed.go` and `placeholders.go`. Share validation, integer math and reads. Bound the input, multiply, divide with optional upward rounding, add, then clamp. Preserve positional multipliers, rule requirements, placeholder defaults, flat Studio data and trace context. Keep event eligibility, metric lookup and hidden-value disclosure checks.
- [x] Accept one comparison in both contexts, for example `block(3, { check = { value = "health", op = "<", number = 8 } })` and the same `check` inside a rule. Retain action `check/op/threshold` and rule `conditions` with all/any. Reject conflicting forms. Validate operators, limits, measures and inferred aim in the right context.
- [x] Test arithmetic parity, failed checks before once-per-turn consumption, earlier steps visible to later ones, skipped step only, a single hit with `instead`, delayed amount capture, modifiers, live descriptions, forecasts and traces. Keep move timing and visibility local to their current domains.

### 5. Make sweep targeting explicit (review 5)

- [x] In `sim/use.go`, `deed.go`, `deeds.go` and `action_options.go` distinguish the selected subject, the current occupant of the original rank, those originally aimed at and surviving subjects actually hit. Preserve the original group snapshot and group application semantics. Keep legacy implicit targeting.
- [x] In Studio make the original group a named choice. Emit explicit targets for new or edited ambiguous lists, including range actions. Preserve untouched source and explicit choices. Test push, defeat, repeated blows, a sweep that never connects, ordering and source reopen. Confirm generated words, pricing and targeting still agree.

### 6. Keep words and artwork separate from rules (review 6)

- [x] In `sim/content_cards.go` and `descriptions.go` allow negative cards to use the plain accessible rendering of their description when text is absent. Preserve overrides, signs, clearing rules and validation. Remove redundant Daze and Fumble prose.
- [x] Give scripted uses explicit gameplay metadata for hit classification. Preserve the existing sign fallback for legacy scripts and migrate every shipped script according to its current classification. Check icon-only edits, role, costs and forecasts. Action lists continue to derive their facts from deeds.

### 7. Round-trip the shared Studio subset (review 7)

- [x] Replace simple hook regular expressions in `cmd/cards/effect_source.go` with parsed literal action lists, `sim.ActionSpec` and trigger validation. Share the reader and writer with native reactions where equivalent. Preserve specialized hooks, duration, conditions, delays and modifiers. Never evaluate arbitrary Lua in the editor to reconstruct source.
- [x] Exercise open, metadata edit, behavior edit, save and reopen with the new and legacy forms. Keep unsupported or computed content and comments intact or read-only. Check unrelated bytes, stale writes and malformed drafts. Update `assets/content/README.md`, `docs/content.md` and relevant Studio guidance.

## Migration and release checks

- Record the baseline compiled revision and compare gameplay before and after the Lua conversions. Do not modify save layout, rules checks, compiled-program hashing or recording stamps. Executable Lua edits change the catalog revision, so older in-fight saves and stamped recordings need their original content. Between-fight saves retain the existing rules check. Handwritten scenarios may omit stamps. Investigate a divergence at its first action and revert an unsafe conversion rather than adjusting balance or rewriting expected results.
- Run focused `go test ./sim ./cmd/cards`, scenario replay through `go test ./headless`, then `mise run check` (vet, lint, all packages). Run `mise run cards-ui` with Bun and Chrome where available. Inspect the final diff and check whitespace. Record exact results, any unavailable checks and reasons for retained long forms here.

## Execution log

Plan written before implementation. Worktree baseline includes unrelated edits and untracked files. No reset, staging, commit or publication is planned.

- Baseline catalog `7ae4326ab1d6`. Saved a temporary copy of the input Lua and a budget report for comparison. The loader suite passed. Multiple worn grants remain a list because equipment stores every grant. A played card has one private aura slot.
- Converted nine static weights and four Shaman callbacks. Focused simulation, Studio and headless tests passed. The Studio new-card form still asks for a positive weight to make a new card obtainable. Authored zero weights remain valid.
- The shorthand and a two-editor save/reopen test passed. Migrated Fierce, Mending and Aegis as examples covering a stat, ordering and an interception. Keep separate definitions where designers tune individual strengths, especially spirits and composite hexes.
- Extracted `sim.Formula` for calculated actions, rules and live placeholders. The Lua field names and Studio JSON stay flat. Go callers that build a keyed `sim.Rule` or `sim.Placeholder` literal put its amount fields in `Formula: sim.Formula{...}`. A single `check` uses the same comparison in both places. Existing multi-condition rules and flat action checks remain readable. The focused tests cover rounding, limits, event context, turn limits, forecasts and a single replacement hit.
- Added `target = "aimed"` for direct applications. The original aim is captured once. The selected subject, current occupant of the original rank and surviving enemies actually hit stay distinct. [A skipped sweep](../scenarios/aimed-and-hit.jsonl) exercises the difference in the headless runner. Studio keeps untouched lists byte-for-byte, writes the original group when editing old shared applications and starts new ones on the selected enemy. Existing one-turn Blind timing stays in the simulator.
- Removed duplicate short text for Daze and Fumble. A negative card without an override now uses the accessible description. Shipped scripted uses declare their combat role, including the active upgrades of Grudge Plate and Spiked Knuckles. The shipping policy test enforces this. Only scripts with no declared role still consult the damage sign.
- Studio uses parsed action calls, the action parameter definitions and trigger validation for simple hooks. A native call must survive a read-back comparison before Studio emits it for a rule. A paired status can change its name, tags and duration without rewriting its effect. The unit association is fixed. Computed, duplicate or commented logic that the form cannot preserve stays in Lua. Tests cover optional settings that evaluate to nil, separate declarations, a tags-only edit and reopening both halves of a pair.
- The first full run found that the new scenario card needed five sign lines. Kept the three target steps in the fixture and moved the earlier-step and replacement hit checks into `TestCheckedActionSequence`. Fixed complexity findings by separating source recognition, validation and writing. Kept the existing lint limits and all save and replay checks.

### Verification and rollout

| Check | Result |
| --- | --- |
| `mise run check` | Passed. Go vet succeeded, golangci-lint reported 0 issues and all packages with tests passed, including simulation, headless scenarios and Studio. |
| `mise run cards-ui` | Passed. Bun ran the browser checks in Chrome against a temporary project. |
| `go run ./cmd/budget` | All 62 lines matched the pre-migration report byte for byte. |
| Temporary comparison with the original Lua | Passed. With the same loader and debug overlay, compared 236 card and star variants, 261 auras, 200 seeded memory draws and three levels of Shaman spirit strengths and Bear recall events. These counts include fixtures. |
| `git diff --check` | Passed. |

The comparison checked card frames, attack classification, targeting, costs, signs, plain wording and activation roles. For auras it checked name, wording, duration, reapplication, cap, visibility and ordered effect strengths. To reproduce it for another migration, copy the input Lua before editing, compile both directories with the same debug overlay, compare these fields by ID and star, then use identical seeds and starting characters for the draws and the same stacks for each recall. Run the budget report on each checkout. Keep the shipped catalog separate from the test overlay when reading the release revision.

The shipped catalog changed from `7ae4326ab1d6` to `8a616eb2d08e`. Keep the original Lua with any stamped recording or mid-fight save that needs it. Finish an active fight on the matching revision before upgrading. Between fights the normal rules and saved-reference checks still apply. No save format, rules stamp, hash algorithm or recorded run changed.

See the [Lua reference](../assets/content/README.md) and [Studio author guide](content.md) for the new forms. Existing libraries can adopt them independently. To migrate another matching status, check that the names and IDs match and the only link is fixed at strength one. Move its aura settings into the effect and remove the separate aura in the same edit. Reopen both Studio entries, check tags and duration, then repeat the scenario and budget checks. Keep a separate declaration whenever the strength should stay editable.
