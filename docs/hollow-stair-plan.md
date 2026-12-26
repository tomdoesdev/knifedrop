# Hollow Stair implementation plan

**Scope.** Replace the exploration board on every journey in native Knifedrop. This supersedes the earlier freeform route proposal. The browser prototype illustrates picking and motion only. The game uses its own art, signs, commands, rewards and tactical fights. This plan stands on its own.

**Status.** The selection and pairing rules below are decided for this experiment. Sections marked *proposed* give the first implementation a concrete starting point. They are open to playtesting. Source links describe the code before migration.

## The player experience [Decided]

The map still asks **where do I go?** Choose a Crypt, Camp, Vault or another connected stop. The board asks **what will I face on the way?** The explorer stands below the grid and the exit sits above it. Neither occupies a slot.

Pick any bottom card. It slides to the centre of its row and the alternatives fade. Only slots linked from its **original position** open in the next row. Hover or focus a candidate to see where it leads and how it changes the journey. Continue upwards, taking exactly one card per row. The result is a straight vertical line. Undo is available until explicit commit.

### First acceptance fixture [Example]

Number rows from the bottom and columns from the left, both from one. Use this as an exact deal, independent of random generation. Give the player Quiet Corner and Skeletons in hand.

| Row | Pick | Slots opened in the next row |
| --- | --- | --- |
| 1 | Ghouls, column 2 | 1 Ghouls, 3 Rats, 4 Chest |
| 2 | Chest, column 4 | 2 Skeletons, 4 Rats. Column 3 Unknown Memory stays locked |
| 3 | Skeletons, column 2 | 1 Ghouls, 3 Chest, 5 Quiet Corner |
| 4 | Quiet Corner, column 5 | 2 Unknown Memory, 4 Ogre |
| 5 | Unknown Memory, column 2 | Exit |

The ordinary walk is **Ghouls fight → Chest → Skeletons fight → Quiet Corner → Unknown Memory**, before any destination guard. The Chest has a visible price. Both ways out lead to a fight.

Try the third pick three ways.

- **Pick** Skeletons. The other choices retire.
- **Replace** those Skeletons with Quiet Corner. Select Quiet Corner immediately, take the displaced Skeletons into hand and still open columns 1, 3 and 5. Preserve the two Skeletons copies separately.
- **Force** the locked Unknown Memory with the Skeletons in hand. Pick the Memory and add Skeletons to combat. Show them beside the central card. For this fixture, the Memory opens columns 2 Ogre, 4 Rats and 5 Quiet Corner. It keeps its own links.

Undo each variation. The same Chest fork, hand identities, threat preview and future random draws must return. Retained monsters cost threat and grow. Hand cards carry to the next board and spent slots refill.

## How the line becomes fights [Decided]

Read the **selected cards** in order after replacements. Pair each consecutive run of enemy cards from its start. Take the next two, advance past both, and repeat. An odd final enemy fights alone. A non-monster ends the run and keeps its place in the walk. There is no manual split, overlap or lookahead for a better match.

| Selected order | Encounter order |
| --- | --- |
| Five consecutive enemies | Rows 1+2, 3+4, then 5 alone |
| Skeletons, Rats, Skeletons, Ghouls, Ghouls | Skeletons + Rats, Skeletons + Ghouls, Ghouls alone |
| Ghouls, Ghouls, Rats | One higher-level Ghoul encounter, then Rats alone |
| Rats, Chest, Ghouls, Ghouls | Rats alone, Chest, one higher-level Ghoul encounter |

A matching pair makes **one themed encounter one level higher**. Two level-one Ghouls make level two. The promotion never raises global threat. A mixed fight must express both themes. A solo is a small tactical encounter whose composition and behaviour can change with threat. The player plays every fight. The preview shows their order and stakes, never a single summed damage bill.

During drafting, mark a trailing solo as provisional if another pick could pair with it. Closing a pair fixes it. Replacing an enemy with an event can split a run. Recompute the sequence after every edit.

## Build in this order [Proposed]

### 1. Make the board and the hand deterministic

Start with an exact headless fixture. Add command recording and scenario assertions alongside each rule, then complete save and client integration in stages 5 and 6. Keep the existing map transition in [takePath](../sim/delve_map.go). Set `Travel.To`, start one round and deal the new board. Preserve `Travel.From` until successful arrival. Rework [Delve and beginRound](../sim/delve.go) so a pick never starts another round.

**One size definition.** Replace the global 3×3 setting in [sim/delve_board.go](../sim/delve_board.go) with one named default shape, **columns 5, rows 5**. Resolve it once per new run and store it in run setup and state. Pass that shape through exact fixtures, saves, recordings and views. Internally use zero-based bottom-up coordinates and flat index `row * columns + column`. Convert only at input and display boundaries. Allocate cells and links from the shape. The number of picks, last row, progress, animations and legal targets all derive from it. Keep hand size and combat ranks independent.

*Proposed state.* Keep the board separate from the journey it produces.

| Data | Responsibility |
| --- | --- |
| Deal | Shape, immutable slot-to-card references, outgoing column lists, starting hand, alert snapshot and revealed bands |
| Draft | Ordered picks with source slot, action and optional physical hand card number. The next row is the draft length |
| Committed journey | Final hand, ordered encounter and event steps, source card numbers, cursor, pending fight, queued offers and return point |

Keep one owner for each physical `DelveCard.Num`. Project the draft over the deal to derive the current hand, selected cards and Force extras. Undo removes the last pick and projects again. Once committed, transfer ownership to the journey and hand, retire unused slots, and keep only the display history needed for walking.

*Proposed generation.* Adapt [drawNext and refill](../sim/delve_deal.go) and [dungeon decks](../assets/content/dungeons.lua). A 7×7 board can exceed a level deck. Refill in seeded order, respect appearance conditions and assign fresh copy numbers. Replace the current `on_round` calls to `row:bring` with compatible deal rules. Roll visible teams once using `delver.luck`, never during inspection.

1. Build rows from eligible content. Express restrictions such as “this prize opens only monsters” in Lua content using a general target-kind constraint. For the first generator, allow at most one such slot per non-final row. Reserve enough eligible enemies above it. The top row always leads to the exit.
2. For each adjacent row pair, reserve a distinct successor per source. Assign the restricted source first, then shuffle remaining destinations among unrestricted sources. Add distinct eligible links up to the desired branching factor, normally two or three, clamped to width. Sort the results for display.
3. Validate bounds, unique links, incoming coverage and a route to the exit from every slot. If the pool cannot support a restriction, substitute an eligible unrestricted source before finalizing the deal. Reject invalid content or exact fixtures with a specific error. No unbounded rerolls. A narrow board can have no locked slots, in which case Force is unavailable.

These constraints apply to the deal. Replacing a Chest never changes its edges. Replacing the monster above it is a legitimate way to pay a different price.

### 2. Add commands, preview and undo

Extend [sim.Command](../sim/command.go), [Run.Check, Apply and Legal](../sim/run.go) and [delve dispatch](../sim/delve_walk.go). Proposed verbs are `SelectSlot`, `ReplaceSlot`, `ForceSlot`, `UndoPick` and `CommitLine`. Keep `TakePath` for the map and `PickCard` for rewards.

- Validate phase, current row, slot bounds, reachability and physical card ownership against the projected hand. Replace requires an open slot. Force requires a locked slot and a held monster. An empty hand slot cannot be reused. Record the spend and selection atomically. Address the original slot by row and column so a delayed click cannot select the same column one row higher.
- Offer only legal commands. Reject stale clicks, double picks, early commit, unresolved character choices and edits during walking, loot or combat. Refusal changes no state, events or RNG. Choosing a hand action or hovering locally spends nothing.
- Give preview and commit one pure journey builder. Preview a candidate by appending it to a copy. On commit validate again, freeze the ordered steps and apply the hand changes once. Use [Run.Ahead](../sim/delve_row.go) as the precedent for running hooks on cloned state under assumed victories. Never leak rolled loot or advance the live `Delve.Rolled` counter.

### 3. Build small encounters and walk them

*Proposed encounter assembly.* Replace `clashAt`, `monstersFrom` and contiguous `From..Last` assumptions with explicit source lists. Keep `Clash`, opening auras, rank placement, level gains and relevant Lua pair interactions. Match by monster card ID. Use the higher source level plus one for a matching pair, capped at [TopLevel](../sim/delve_cards.go), currently three. Show a capped match in preview. Keep mixed levels per theme.

- Author small, threat-tiered Lua bands with meaningful roles. For example, low-alert Skeletons have a front defender and archer. Higher alert can bring a mage or drummer with a different plan. Reuse [Skeletons](../assets/content/monsters/skeletons.lua) and [Ghouls](../assets/content/monsters/ghouls.lua) behaviours. Extend the content reader and validation for compact mixed teams. Concatenating full `Who()` lists can hide the second theme.
- Budget up to three bodies for a solo or matching team, two per theme for a mixed pair. Each forced monster adds one authored representative of its theme and level to that row's encounter. Two forced rows in a pair still fit [six active ranks, nine total](../sim/ranks.go). Extras never consume a pair position or trigger a match. For a forced non-monster, fight the spent monster's solo team immediately before resolving the card. That card still breaks the run.
- Keep a destination guard as a distinct mandatory fight after the line, outside the grid. It cannot merge, be replaced or be forced away. Reserve mandatory participants before optional followers. Validate capacities at content load and preview. Defer excess followers visibly to the next fight instead of silently truncating a required participant.

*Proposed walk and settlement.* Use the existing `Walking` phase and advance until a choice, fight or end. Store the pending step **before** handing its clash to `delver.met` and `Run.meet`. This preserves the normal snapshot, fight seed, deck, gear and tactical input.

1. On a loss or lethal exhaustion stop immediately. On victory retain `Run.catchUp`'s `giveBack` and strain handling. Replace the row reconstruction in `beat` with completion of the pending encounter. Invoke `on_win` once with actual `Fought` and danger. Grant each earned spoil once. Advance the cursor before yielding to a reward prompt.
2. Resolve events when crossed. Quiet Corner uses its [Lua healing and strain deeds](../assets/content/board/events.lua) at that point. It cannot rescue someone killed earlier. A separator alone gives no rest. Only an explicit rest effect clears fatigue. Show any [arrival auras](../assets/content/board/arriving.lua) on the next fight.
3. Start with danger equal to the sum of participating monster card levels plus one for a pair. Count a forced card once. A matching pair's promotion changes combat only. Bind each prize to the most recent encounter, or the first upcoming one if none has occurred. Queue a leading prize until that victory. Show zero payout on a wholly peaceful line. Apply [Chest and Unknown Memory](../assets/content/board/prizes.lua) through `on_claim` with that danger. Keep experience, spendable memories, item offers and permanent deck picks distinct.
4. Use [Found, Choosing and Resume](../sim/delve_unknown.go) for each offer. Resume at the next unpaid step after the final pick or skip. Preserve reminders to spend memories and the existing gear and talent screens. Retain the round-end keepsake opportunity and normal stop rewards. Never run the old whole-board `gather` as well.
5. Initially omit terrain challenges, gambles, prisoner exchanges and adjacency-dependent traps from the deal. Later terrain can be a visible, one-use opening aura for the next fight. Replace `leaveStanding`'s search for an empty cell with a queued next-fight effect for supported standing cards. Keep effects in Lua hooks and auras. Combat needs only participants and opening effects.

### 4. Connect boards, threat and the Keeper

*Proposed timing.* Start with two hand slots. Keep the opening hand useful by offering one monster and one non-monster when the deck permits. At commit compute the price from the final hand before growth. Use a small base journey cost plus existing `HoldCost` for retained monsters, preserving the exemption for levels granted by threat. Charge once via `addThreat`. Remove the old deferred `Owed` payment for this flow. Explicitly cover every eligible monster with an `on_held` growth hook, including Ogre. Grow survivors once at board completion up to the cap. Refill only spent slots at the next deal. Keep card identities and level-transition hooks.

Keep the run's existing threat clock, notices and combat noise. Show the guaranteed cost and distinguish possible later noise. Freeze the current deal's visible teams. Higher alert changes future deals.

**Keeper priority.** If commitment fills threat, warn before confirmation and go directly to the Keeper. Carry any paid Force extras from skipped steps into the boss fight as reinforcements, so interruption cannot erase their cost. If noise fills it during combat, finish that fight and settle its earned rewards first. After any step, drain already-earned choices, then interrupt before the next step, guard or arrival. Skip unreached rewards. Use one pending Keeper encounter for both full threat and the final level exit. Preserve the boss band, collars, rank priority and held reinforcements within capacity. Reserve one place per forced foe still to fight before optional reinforcements. Validate the boss band plus hand capacity against the rank limit. Remove `meetKeeper`'s return to placement and room requests. Winning that fight ends the run.

Otherwise call [arrive](../sim/delve_map.go) exactly once. Keep Crypt guard and arrival loot, Camp rest, optional Vault opening, stairs, descent and the map's existing actions. The exit above a board simply completes that journey.

### 5. Persist and expose one shared view

- **Save and replay.** Extend [Delve.clone](../sim/delve.go) and [save validation and Continue](../sim/save.go). Deep-copy links, hand identities, picks, extras, cursor, pending encounter inputs and reward continuation. Validate dimensions before allocation, links, card references, replayed draft legality and phase consistency. Rebuild an active fight from its frozen opening instead of `clashAt(At)`, then replay combat commands only. Preserve seed, roll counter and fight number. Version the incompatible format and clearly reject old placement saves and recordings. Never reinterpret old command ordinals.
- **Headless first, terminal next.** Extend [Line](../headless/line.go), [DelveSetup, expectations and recordDelve](../headless/delve.go) with shape, exact rows, links and actions. Include the resolved shape in generated run recordings so changing defaults cannot alter replay. Use numbered card references. Teach the recorder to find a displaced copy in the projected hand even when its original home was a board slot. [Session.Do](../session/session.go) records accepted actions and saves them. Hover, focus and animation never enter the log.
- **Player knowledge.** Replace [rowOf](../player/delve.go)'s floor assumptions and update [choices](../player/choices.go). Expose dimensions, visible slots, next links, hand, legal commands, selected spine, separate forced foes, ordered fights, danger, effects, rewards and threat. Show assumptions and unavailable-action reasons. Update [terminal commands](../cmd/play/words.go) and [display](../cmd/play/delve.go) so any route can be inspected, played and undone without a mouse.

### 6. Replace the Ebiten exploration screen

Keep [app.go](../cmd/game/app.go)'s map, stop, loot, combat and ending dispatch. Replace the placement screen and [board.go](../cmd/game/board.go)'s fixed room coordinates, floor requests and drag-to-merge controls.

- Compute one layout from the usable viewport and view dimensions. Reserve space for actor, exit, hand, forecast and actions. Divide remaining width by columns and height by rows after gutters. Invert the row coordinate for drawing. Use the geometric centre even with an even column count. Reuse the same rectangles for rendering, [input zones](../cmd/game/input.go), focus, animation endpoints and resizing.
- Use native [art](../assets/look), board faces, character poses, signs and tips. Update [DelveCard.Signs](../sim/delve_signs.go) to drop obsolete adjacency hints. Highlight current legal picks, dim locked ones and reveal onward links on hover or keyboard focus. Show Replace and Force targets separately. Display pair brackets, level changes and forced attackers alongside the straight line.
- Animate accepted picks by card number in [moveScreen](../cmd/game/theatre.go). Slide to centre and fade siblings. Reverse on undo. Respect `prefs.Still`. Block stale hit zones during transitions. Rebuild the settled view directly on reload. Only explicit confirmation starts the walk.
- Update [walk.go](../cmd/game/walk.go) to follow journey steps, including distinct forced encounters on the same row. Remove range scans in `whosNext`. Auto-advance only while the simulation offers continuation. Never skip a choice or run an action twice because a frame was redrawn.

## Migration and acceptance gates

Land the replacement in stages. Temporary coexistence is for migration only. The finished game has one exploration system across all clients. Replace outdated board instructions in the design index and rules as part of that future cutover.

| Gate | Required checks |
| --- | --- |
| Deal and edit | Exact fixture above, duplicate hand copies, Force on open slot rejected, non-monster Force rejected, Replace on locked slot rejected, undo through multiple exchanges, no live RNG change from previews. Verify every slot has a normal route to the exit across seeded deals. |
| Combat | Test every pairing example, capped matches, non-monster breaks, two forced extras on one mixed pair, forced prize before payment, guard after the last solo, varied threat-tier behaviours and no dropped mandatory enemies. |
| Progression | Real fight win and loss, peaceful line, prize before first fight, skipped offer, retained monster growing then spent on the next board, refill, gear, talents, map actions, threshold at commit, during combat and at final exit. Check once-only XP, loot, threat and arrival. |
| Persistence | Reload during a draft, after Force, mid-second fight, at a reward choice and before the Keeper. Compare the next deal, events and combat outcome with uninterrupted play. Replay the same recording through terminal and Ebiten. |
| Dimensions and input | Change only the default numbers. Exercise 5×5, 7×7, 5 columns × 7 rows and 6 columns × 4 rows. Check pick count, exit, centring, all edge hit boxes, hand and forecast legibility, keyboard, undo, resize, reduced motion, save and reload. |

**Retire the old dependencies deliberately.** Replace [placement and stacking](../sim/delve_place.go), [layout reset](../sim/delve_reset.go), [room asks](../sim/delve_rooms.go), adjacency-based [danger and payout](../sim/delve_danger.go) and terrain judging. Preserve shared card lookup, victory facts and reusable effects. Remove corresponding Lua floor definitions, stop and Keeper `on_met` / `on_unmet`, neighbour rules, content validators, hints and obsolete commands together. Audit `cmd/game/input_test.go`, command coverage tests and test bots.

Add JSONL cases with each rule. Replace the old expectations in `board-resetting`, `delve-merging-rats`, `delve-nine-is-the-most`, `map-a-guarded-crypt`, `delve-saving-in-a-fight` and `delve-the-keeper-interrupts` under [scenarios](../scenarios). Review `room-*`, `challenge-*` and other board fixtures individually. Retire only assertions for removed mechanics. Re-record [the whole run](../scenarios/whole-run-through-the-board.jsonl) using the [recording procedure](tech.md) once the rules stabilize. Keep unrelated combat coverage green.

Run `mise run headless`, `mise run check`, then play the same seed in `mise run play` and `mise run game`. The release test is a complete map-to-Keeper run with no placement screen, row goals or adjacency bookkeeping.

## Playtest decisions still open

- Does the forced representative feel costly enough, especially when it buys a prize? Compare against the cost of holding it for another board.
- Do leading prizes and repeated prizes pay too much for a single easy fight? Check real gear and talent gains over a level.
- Is the warning about a Keeper interruption clear enough to justify losing the rest of a chosen line? Tune hand size, growth and threat together before widening the content pool.
