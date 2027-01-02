# What Knifedrop still needs

**Start with the findings below.** Two are fixed: a portal that never opened, and effects that broke without a word. The next priority is making combat previews easier to trust. These apply to rules that already exist.

This review accompanies the [feature inventory](engine-features.md). The priorities below are recommendations. The [engine plan](engine-plan.md) and [design decisions](../DESIGN.md) remain the sources for agreed work.

## Four findings from playing by text

All four cases used the [test pack](../testdata/core/core.lua) or an isolated copy. The numbers are observations from those cases. The deal failure requires an opening that [the current sample chapter](../assets/core/dungeons/gaol/rooms.lua) does not use.

### 1. A valid move can lead to a portal that never opens

**Fixed on 2 January 2027.** The loader refuses a phase that [no deal can fit](../content/reveal.go). If 100 random deals all fail, the dealer [builds one](../engine/internal/dungeon/table.go) that fits. Seeds that worked before still give the same rooms. Stage 9’s limits for a whole phase can use the same search. What follows describes the problem as it was.

[Validation](../content/deals.go) counts the kinds written in `opening`. [Generation](../engine/internal/dungeon/table.go) then turns mysteries into actual rooms. [Selection](../engine/internal/dungeon/compare.go) checks limits against those resolved kinds and can give up after 100 attempts. Failing the [portal command](../engine/internal/run/journey.go) rolls back the phase and random stream. Trying again from the same state yields the same failure.

**[Example] Reproduction.** In a temporary copy of the test pack, use this second phase for `gaol`. Set `unknown.outcomes` to `{"wares"}`, where `wares` is a shop.

```lua
{cards={"fire","unknown","spark","hoard","throne","sentries"},
 opening={"camp","mystery","event"}, limits={shop=0}}
```

- With seed 7, the pack loads and phase one starts. Sending `{"swap":2,"on":2}` followed by `{"enter":2}` exposes the portal and fails to enter it. Starting KDH with `-pack test -chapter gaol -seed 7 -lua '{room="gate"}'` reports `no valid deal in 100 attempts: opening has 1 shop, limit 0`.
- Now give the mystery 50 copies of `"wares"` followed by one `"line"` fight. The opening is possible. Seed 1 succeeds and seed 7 still fails. The deterministic part of the search checks only the first 50 outcome positions. Random attempts can miss the remaining one.

**Change.** At load time, check whether some assignment of actual room copies and mystery outcomes satisfies the three opening slots and limits together. Keep one valid assignment as a fallback if scoring finds no candidate. Continue sampling normally for variety. Reuse the same constraint checks for stage 9's phase-wide limits. Preserve successful seeds where possible and review replay compatibility when changing selection.

**Pass when** the first pack fails to load with the chapter, phase and conflicting limit, the second advances on both seeds, and save, restore and replay agree across the portal. Never relax a hard limit to rescue a deal.

### 2. Combat forecasts can hide the size of the next hit

**Improve with stage 7.** [Forecast](../engine/internal/run/forecast.go) separates immediate and later changes for each existing enemy. For the player it subtracts final health from starting health. That total is correct, but it answers only one of two useful questions.

**[Example]** At 24 health, a play healed 12 and the enemy then hit for 7. KDH previewed “Recover 5 health”. The player ended at 29 as predicted. The preview alone did not explain how much of the gain would be lost by ending the turn.

**Change.** Expose health after the play and after the response separately, retaining the net total. Use those results in both clients. Known rank changes are built. With placement, include arrivals and blocked summons. The [current forecast](../engine/player/view.go) tracks only enemies present when the decision began.

**Pass when** the preview explains 24 → 36 → 29, an interrupted pick can show a known immediate result with an unknown follow-up, and neither client reveals future rolls, choices or hidden aura names. Compare predictions with actual steps after restoring the same state.

### 3. An author can miss a broken effect

**Fixed on 2 January 2027.** Playing by text and tests now [name each effect that was left out](tech.md#effects-that-break), when, and why. A test fails unless it expects that. The `limit` event is gone, so nothing about it reaches players. Studio doesn’t show this yet. What follows describes the problem as it was.

[Reaction handling](../engine/internal/fight/hooks.go) keeps forced turns playable by skipping certain failures. The same `limit` event can signal a faulty script or an excessive reaction chain. [KDH narration](../internal/play/told.go) suppresses it. [KDH assertions](../internal/play/facts.go) can still see the event if the author knows to look for it.

**[Example]** I gave test gear a `turn_end` script returning `{op="block", amount=0.5}`. The move completed normally. A KDH test confirmed `did.1.kind` was `limit`. No warning appeared in the normal reply.

**Change.** Give tests and Studio an author-only report with the source definition, hook and reason. Fail a strict scenario on an unexpected omission. Preserve the [existing player fallback](../engine/internal/run/trouble_test.go) and keep hidden details out of public steps and logs shown to players.

**Pass when** a bad script and a reaction loop produce distinct author messages, a scenario can explicitly expect either, and play and replay still finish the turn identically.

### 4. KDH formats thousands of choices to show twenty

**Fix in the text client first.** [Payments](../engine/internal/fight/payment.go) combine exact dice, modifiers and targets. [KDH](../internal/play/look.go) formats the entire list before slicing a page. [Name lookup](../internal/play/who.go) repeatedly rebuilds the visible lists.

**[Example]** I used a test scene with eight copies in hand, each costing three `any` dice, dealing damage and covering a separate roll. Four extra rolls gave eight available rolls against six enemies. That creates 8 × 56 payment sets × 5 dice to cover × 6 targets = 13,440 plays. Including redraws, abilities, borrowing and ending the turn, KDH listed **13,708 legal commands**.

On this machine, separate invocations of a prebuilt KDH took about 6.3 seconds for page one and 6.2 seconds for page two. Previewing end turn in the same scene took about 0.02 seconds. These are local observations about this constructed KDH case. The graphical game was outside this measurement.

**Change.** Slice the commands before formatting and build visible names once per request. Benchmark enumeration, formatting and previews separately before changing the shared engine. [Forecast](../engine/internal/run/forecast.go) currently enumerates legal choices again for each request, which also matters for [automated trials](../engine/design/study.go).

**Pass when** only the requested page is formatted, all pages concatenate to the original ordered commands, and every printed command still selects the same copies. Keep the large scene as a benchmark.

## Gameplay gaps already in the plan

These stages extend working systems. Each row gives one case worth proving across Lua, the engine, both clients and a resumed run.

| Stage | Missing capability | Check before calling it complete |
|---|---|---|
| [7. Enemies and positions](stage-7.md) | Push, pull, swaps, immovable occupants, crossing effects, traps, totems and placement. [Plans, health checks](stage-7.md#1-changing-plans) and [moving](stage-7.md#2-changing-places) are built. Objects and placement aren’t. | Move an enemy during the response. It acts once, its guard follows the intended copy and victory works with only objects left. |
| [8. Abilities and dice](engine-plan.md#8-abilities-and-dice) | Several abilities with independent charges, paid equipment actions, adding to or setting a result and creating a result. [Carving](carving.md#holding-a-die) already built keeping an unspent die. | Saving after one use preserves the other ability's charges. |
| [9. Elites and deals](engine-plan.md#9-elites-and-deals) | A distinct unpassable elite kind and limits across the entire resolved phase. Existing limits cover only the opening. | A mystery buried below the opening counts toward the phase limit. A feasible phase always deals. |
| [10. Rooms](engine-plan.md#10-rooms-with-choices) | Lua-defined choices, prices and results, multiple shop lots, configurable Camp, upgrade reselection and reusable windows. Today an event gives a reward. | Buy one lot, leave, save and return. Only that lot stays sold. A final Camp still offers healing. |
| [11. Ownership](engine-plan.md#11-more-to-find-and-own) | Consumables, class exploration actions, ability rewards, permanent die replacement, disclosed reward odds and out-of-combat inspection. | An item stays spent, a reward never rerolls on load, and a die replacement leaves exactly four owned dice. |
| [12. Between runs and comfort](engine-plan.md#12-between-runs-and-comfort) | One item passed to a later run, saved reduced-motion preferences and separate volumes. | Interrupt saving on both sides of the handoff. The item arrives once. Presentation settings leave the same recording and outcome. |

## Additional capabilities worth considering

| When to consider it | Current constraint and smallest useful addition |
|---|---|
| **When a second action needs a follow-up choice** | [Pick](../engine/internal/fight/continuation.go) knows how to keep one card and apply deferred block. [Carving](../engine/internal/run/carve.go) lets a reward ask for a die, outside a fight. A new choice of die, item or recipient during a fight needs its own saved state. Share the rules for recording the paid source, offered copies and unfinished result. Test closing the game between payment and choice. |
| **When authors need conditional actions** | [`only`](../content/only.go) gates an effect. It cannot generally make the whole card illegal. Let the engine check a visible prerequisite before payment and explain an unmet condition to both clients. Never let a hidden condition leak through the legal move list. |
| **When a play needs several selected targets** | [Target selection](../engine/internal/fight/choices.go) supports one chosen foe or a predefined group. Choosing a subset or splitting repeated hits needs explicit target identities. Define whether order matters and what happens if the first hit kills a later target. Check the forecast against the full sequence. |
| **When a player needs control over a pile** | A [reveal](../engine/internal/fight/continuation.go) creates new copies from an authored list. It cannot select an existing discard, inspect the top of the draw pile or reorder cards. Start with one operation that moves a specific copy and preserves its charge. Reveal only the cards the player paid to see. |
| **When equipment needs to affect exploration** | [Hooks](../content/effects.go) cover combat. There is no general hook for entering a room, making a purchase, claiming a reward or finishing a fight. Add a specific moment and a constrained operation when a rule needs them. Verify it runs exactly once and never during a preview. |
| **When a loss is difficult to explain** | The run keeps a [defeat portrait](../engine/internal/fight/harm.go) and a recording. [Events and causes](../engine/player/view.go) can support a short account of the decisive turn, including the source of damage and what absorbed it. Check deaths caused by a condition or reaction, with hidden sources redacted. |
| **Before distributing frequent content updates** | [Compatibility](../engine/internal/run/record.go) requires the same format and exact Core revision. Even a comment edit can strand a save. Choose a support window and provide an actionable compatibility message and backup path before committing to migrations. Profile unlocks already have a separate path. |
| **When authoring the split Core pack** | Studio cannot open the pack the game ships. Start with read-only validation and trial support for the real file set. Add editing with per-file conflict checks later. |
| **Before comparing builds automatically** | A [trial](../engine/design/study.go) scores plays and charges by the selected target's loss minus net player health loss, then stops after at most 64 decisions. This can undervalue sweeps. Include all enemies in the comparison, exercise abilities, redraw and borrowing, and keep inconclusive trials separate from losses. |

I would keep broader ideas such as persistent auras, boss pools, variable threat, difficulty history and third-party packs on the [deferred list](later.md). The existing design leaves those choices open. The portal fix, clearer forecasts and author diagnostics have concrete uses today.
