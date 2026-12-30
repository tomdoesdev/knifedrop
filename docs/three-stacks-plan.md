# Three Stacks for KnifeDrop

**Playtest status.** New runs in all three dungeons use [Three Stacks](board.md). See the [game screens](look/screens.md#whats-on-this-level), [playable example](board.md#try-the-fork-example) and [Lua authoring guide](../assets/content/README.md#three-stacks-and-exploration-items). The original grid remains available for explicit stair scenarios and older content packs.

After rewards, choose **one of three face-up cards** on the [prototype’s table](../prototypes/three-stacks/index.html). Only that stack advances. Keep a merchant while you fight for memories, or give up the shop to see what’s underneath.

- **Fight** starts dice combat immediately. Show the team, danger, effects and rewards. Leave health loss uncertain. Enemies block their own stack until beaten.
- **Use** a room or **× Pass** to uncover the next card. Pass permanently forfeits that service. **Leave shop** keeps the merchant and remaining stock.
- **Lantern** reveals the card beneath. Its reminder stays available for review. **Hook** swaps the top two, even blind. It only delays enemies. Neither triggers a card. Each gets one use per level.

**Playtest two levels of six wins each**, counting ordinary fights, Hounds and elites. The short prototype uses four. Show **Level 1 of 2 · 5/6 wins** and warn **“After this fight’s rewards, remaining rooms and shops expire.”** Below 100 threat, the sixth win leads straight to Camp. Take one option or leave, then descend or face the final Keeper.

## What draws the Keeper

Carry threat across levels. Thinking, idle enemies, passing, browsing, returning, gear, tools and Camp add none. Keep combat noise. Show costs and warnings **before** acting.

| Action | Playtest threat |
|---|---:|
| Win an ordinary fight, including a Hound pack | +4 |
| Win an elite fight | +6 total |
| Claim a separate stack prize, use Quiet Corner or consume an event | +2 each |
| Make the first successful purchase or trade at this merchant | +2 once |
| Open a [vault](../assets/content/board/stops.lua) | +10 / +14 / +18 by rank |

Combat loot adds nothing. Vaults charge only their rank cost, currently 10 then 14. At **20, 40, 60 and 80**, Hounds and tougher teams can enter unseen fights. Revealed cards stay fixed. Hound collars weaken the Keeper.

**Example across two levels.** Ten ordinary wins and two elites add 52. Seven services add 14. Assume 10 combat noise for 76 total. Both vaults along the way add 10 and 14, reaching 100.

## Who acts next

1. If you die, you lose. If you survive and defeat the Keeper, you escape.
2. Finish the action or fight. Grant all earned rewards, including collars, fragments and vault choices.
3. At 100, the Keeper takes priority over Camp, descent and further purchases. Otherwise enter Camp if due or resume play.

At 94, show **“Open vault · +10 threat · Choose your items, then face the Keeper.”**

Face your chosen Keeper exactly once, early or after the last Camp. Allow only gear, imbuing and **Fight** on approach. Disable stacks and tools. Only the Keeper’s own escorts join.

---

## Engineering checklist

All new counts, costs and healing amounts are starting values for playtesting.

### 1. Prove the loop in one dungeon

- [x] Exercise the [Bone King opening](../scenarios/stacks-start.jsonl) in a separate save directory. Script Merchant over Quiet Corner beside an easy fight. Verify a real victory, purchase, peek, swap, rest, return and early Keeper. Exercise both levels and all three Keepers.
- [x] Store three ordered piles in [Delve](../sim/delve.go). Track knowledge by stable card copy number, tool charges, level wins and the active encounter or visit.
- [x] Append typed [commands](../sim/command.go) for use, pass, leave, tool targeting and facing the Keeper. Resolve the granted item’s effect and charges from [Lua](../sim/content_items.go). Reuse purchases and rewards. Share phase, top copy, charge, depth and offer checks across [Check, Legal and Apply](../sim/run.go). Reject stale or duplicate actions without events, cost or random draws.
- [x] Bind the [frozen opening](../sim/stair_fight.go) to its source copy. Preserve dice, ranks, auras, standing summons and fight seeds. Consume the copy once on victory. Keep Lua `on_win`, [elite fragments and imbue slots](../assets/content/monsters/hidden.lua), class discovery and monster treasure.
- [x] Route combat, services and the last [reward choice](../sim/rewards.go) through one settlement function. Save pending rewards and destination. Emit each cost, reward and transition once, including across reloads.

### 2. Deal a finite level

- [x] Replace [default deal and validation](../sim/stack_content.go) with a win target and stack rules in [dungeons.lua](../assets/content/dungeons.lua). Seed the order once. Divide 10 ordinary fights and 2 elites into piles of 4 fights. Pad each tail with ordinary fights up to the target so two held shops cannot block progress.
- [x] Draw 3 noncombat cards per pile without replacement, including one merchant and one vault across the level. Allow at most 2 consecutive services. Never refill them. Keep Pass available for unaffordable or locked services.
- [x] Guarantee an approachable opener. Use the [early pool](../sim/encounters.go) until 3 ordinary wins across the run, then weighted `meets` filtered by `appears`. Validate every tier. Put elites in separate piles behind two fights followed by a service. This keeps Hook from bringing an elite forward before two wins. Rotate `led_by` without repeats until exhausted.
- [x] Resolve each card once when first shown, including a Lantern peek. Pin its team, rank, difficulty and prize tier. Reveal Unknown’s `one_of` result without consuming the event. Treat Strange Merchant as a shop throughout.
- [x] Save each [Visit](../sim/offers.go) by copy, including wares, sold counts and first purchase. Keep run limits and Lua prices based on current stars and purchases. Explain disabled offers. Leaving never regenerates stock.
- [x] Call [`on_notice`](../sim/delve.go) once per crossed tier and reapply reached tiers to the new pool on descent. Feed [Lua additions](../sim/scripts_row.go) into undisclosed ordinary slots after the early pool. Each dungeon adds a Hound. Crown adds two more fight entries. Keep alert scaling and [threat music](sound.md). Use separate seeded draws for encounters and stock so inspections cannot shift loot or combat.
- [x] Single fights cap at danger 3. Rebase [prizes](../assets/content/board/prizes.lua) from 5/9 to 2/3, using the last victory this level at first reveal, or 1 before any win. Update text and signs. Reserve the danger-5 toughness rule for stair fixtures. Replace grid `SetOut` healing with [Quiet Corner](../assets/content/board/events.lua) restoring 15% of maximum health plus the existing extra opening card.
- [x] Use one Lua cost per action and the existing threat accumulator. Ignore merchant, event and camp `on_arrive` taxes in stacks. Keep the vault’s own deed. Charge a prize once on claim even if the player declines its contents. Pass skips all reward hooks.

### 3. Move both clients and protect existing runs

- [x] Expose only tops, remembered details, depth, progress, costs and legal actions through [player](../player/stacks.go) and [session](../session/session.go). Replace the recorded stair shape with stack setup. Add exact deals, commands and assertions to [headless](../headless/stacks.go) and matching [terminal controls](../cmd/play/stacks.go). Keep hover, review and canceled targeting local.
- [x] Replace stair and path [scenes](../cmd/game/scenes.go) with the table and Keeper approach. Return directly after rewards without a movement click. Reuse combat, rewards, [shops and Camp](../cmd/game/visit.go). Separate targeting from normal actions for pointer and keyboard. Keep the 0–100 threat eye visible.
- [x] Use [save layout 31 and rules 30](../sim/save.go). Validate identities, phases, stock, counters and knowledge. Resume a pending fight by replaying accepted commands from its opening. Require matching rules and content for recordings and mid-fight replay. Between fights require matching layout and rules plus valid references.
- [x] Preserve incompatible saves through the [session](../session/session.go) before starting fresh. Stop if preservation fails. Keep old recordings for their original build. Never translate a committed route into stacks.

### 4. Verification and tuning

- [x] Test fixed seeds, the last card in a pile, blind Hook on enemies, remembered cards after swaps, canceled and duplicate actions, reset and descent. Verify independent piles, unchanged stock, Pass versus Leave and [hidden information](../player/stacks_test.go).
- [x] Cross several thresholds at once. Reach 100 by purchase, vault, mid-fight noise or win six. Assert exact loot and one boss. Test death at 100 and Keeper victory without another interception. Reload mid-turn, mid-reward and on approach. Compare events, choices and outcomes across replay, [terminal](../cmd/play/play_test.go) and game.
- [ ] With human players, compare 5, 6 and 7 wins per level against the [30–40 minute target](plan.md). Measure time between fights, recovery after damage, elite access, spending and early Keeper frequency. Ask when a player chose to save a shop or pass it.
- [x] Re-record [whole runs](tech.md#recorded-runs). Update [performance scripts](../tools/perf.js), content examples, guides and [screens](look/screens.md). Run `mise run headless` and `mise run check`.
- [x] Switch the default in both clients. Confine paths, hand swaps, forcing, route commitment, holding costs, paired fights and extra reinforcements to the legacy layout. Preserve command numbers.

### Automated playtest

The [run player](../tools/stacks/main.go) used legal actions, visible offers and combat forecasts with enchanted dice and Pip's spirit dice enabled. Each setting used seeds 2, 7 and 11, both starting adventurers and all three dungeons. Only the Lua win goal changed. All 54 runs finished.

| Wins to Camp | Runs | Escapes | Median ending threat | Runs reaching 100 |
|---|---:|---:|---:|---:|
| 5 | 18 | 10 | 63.5 | 0 |
| 6 | 18 | 9 | 70 | 0 |
| 7 | 18 | 13 | 86 | 0 |

This player tends to keep one merchant, then work down the first available pile. At six wins per level, it won all nine runs with Marta and lost all nine with Pip. Different win goals also change the number of reserve cards and the resulting sequence of encounters. The numbers describe this one strategy. Keep six wins for the first human playtest and check how players use Pip's spirits.

Replaying the 18 six-win runs with 3,142 saves and reloads across the runs preserved all expected endings. The [dice scenario](../scenarios/stacks-enchanted-dice.jsonl) checks an enchantment through a trade and a mid-fight reload. The [complete recording](../scenarios/whole-run-three-stacks.jsonl) also drives the packaged graphics check.
