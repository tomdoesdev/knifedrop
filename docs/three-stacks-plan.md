# Three Stacks for KnifeDrop [Proposal]

After rewards, choose **one of three face-up cards** on the [prototype’s table](../prototypes/three-stacks/index.html). Only that stack advances. Keep a merchant while you fight for memories, or give up the shop to see what’s underneath.

- **Fight** starts dice combat immediately. Show the team, danger, effects and rewards. Leave health loss uncertain. Enemies block their own stack until beaten.
- **Use** a room or **× Pass** to uncover the next card. Pass permanently forfeits that service. **Leave shop** keeps the merchant and remaining stock.
- **Lantern** reveals the card beneath. Its reminder stays available for review. **Hook** swaps the top two, even blind. It only delays enemies. Neither triggers a card. Each gets one use per level.

**Playtest two levels of six wins each**, counting ordinary fights, Hounds and elites. The short prototype uses four. Show **Level 1 of 2 · 5/6 wins** and warn **“After this fight’s rewards, remaining rooms and shops expire.”** Below 100 threat, the sixth win leads straight to Camp. Take one option or leave, then descend or face the final Keeper.

## What draws the Keeper

Carry threat across levels. Thinking, idle enemies, passing, browsing, returning, gear, tools and Camp add none. Keep combat noise. Show costs and warnings **before** acting.

| Action | Proposed threat |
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

- [ ] Start with an opt-in Bone King run in a separate save directory. Script Merchant over Quiet Corner beside an easy fight. Verify a real victory, purchase, peek, swap, rest, return and early Keeper before expanding to both levels and all three Keepers.
- [ ] Store three ordered piles in [Delve](../sim/delve.go). Track knowledge by stable card copy number, tool charges, level wins and the active encounter or visit.
- [ ] Append typed [commands](../sim/command.go) for use, pass, leave, peek, hook and facing the Keeper. Reuse purchases and rewards. Share phase, top copy, charge, depth and offer checks across [Check, Legal and Apply](../sim/run.go). Reject stale or duplicate actions without events, cost or random draws.
- [ ] Bind the [frozen opening](../sim/stair_fight.go) to its source copy. Preserve dice, ranks, auras, standing summons and fight seeds. Consume the copy once on victory. Keep Lua `on_win`, [elite fragments and imbue slots](../assets/content/monsters/hidden.lua), class discovery and monster treasure.
- [ ] Route combat, services and the last [reward choice](../sim/rewards.go) through one settlement function. Save pending rewards and destination. Emit each cost, reward and transition once, including across reloads.

### 2. Deal a finite level

- [ ] Replace [grid settings and validation](../sim/content_delve.go) with a win target and stack rules in [dungeons.lua](../assets/content/dungeons.lua). Seed the order once. Divide 10 ordinary fights and 2 elites into piles of 4 fights. Pad each tail with ordinary fights up to the target so two held shops cannot block progress.
- [ ] Draw 3 noncombat cards per pile without replacement, including one merchant and one vault across the level. Allow at most 2 consecutive services. Never refill them. Keep Pass available for unaffordable or locked services.
- [ ] Guarantee an approachable opener. Use the [early pool](../sim/encounters.go) until 3 ordinary wins across the run, then weighted `meets` filtered by `appears`. Validate every tier. Put elites in separate piles behind two fights followed by a service. This keeps Hook from bringing an elite forward before two wins. Rotate `led_by` without repeats until exhausted.
- [ ] Resolve each card once when first shown, including a Lantern peek. Pin its team, rank, difficulty and prize tier. Reveal Unknown’s `one_of` result without consuming the event. Treat Strange Merchant as a shop throughout.
- [ ] Save each [Visit](../sim/offers.go) by copy, including wares, sold counts and first purchase. Keep run limits and Lua prices based on current stars and purchases. Explain disabled offers. Leaving never regenerates stock.
- [ ] Call [`on_notice`](../sim/delve.go) once per crossed tier and reapply reached tiers to the new pool on descent. Feed [Lua additions](../sim/scripts_row.go) into undisclosed ordinary slots after the early pool. Each dungeon adds a Hound. Crown adds two more fight entries. Keep alert scaling and [threat music](sound.md). Use separate seeded draws for encounters and stock so inspections cannot shift loot or combat.
- [ ] Single fights cap at danger 3. Rebase [prizes](../assets/content/board/prizes.lua) from 5/9 to 2/3, using the last victory this level at first reveal, or 1 before any win. Update text and signs. Retire the danger-5 toughness rule. Replace grid `SetOut` healing with [Quiet Corner](../assets/content/board/events.lua) restoring 15% of maximum health plus the existing extra opening card.
- [ ] Use one Lua cost per action and the existing threat accumulator. Remove merchant, event and camp `on_arrive` taxes. Keep the vault’s own deed. Charge a prize once on claim even if the player declines its contents. Pass skips all reward hooks.

### 3. Move both clients and protect existing runs

- [ ] Expose only tops, remembered details, depth, progress, costs and legal actions through [player](../player/delve.go) and [session](../session/session.go). Replace the recorded stair shape with stack setup. Add exact deals, commands and assertions to [headless](../headless/stair.go) and matching [terminal controls](../cmd/play/words.go). Keep hover, review and canceled targeting local.
- [ ] Replace stair and path [scenes](../cmd/game/scenes.go) with the table and Keeper approach. Return directly after rewards without a movement click. Reuse combat, rewards, [shops and Camp](../cmd/game/visit.go). Separate targeting from normal actions for pointer and keyboard. Keep the 0–100 threat eye visible.
- [ ] Bump both [save layout (currently 30) and rules (29)](../sim/save.go). Validate identities, phases, stock, counters and knowledge. Resume a pending fight by replaying accepted commands from its opening. Require matching rules and content for recordings and mid-fight replay. Between fights require matching layout and rules plus valid references.
- [ ] Preserve incompatible saves with `SetAside` before starting fresh. Stop if preservation fails. Keep old recordings for their original build. Never translate a committed route into stacks.

### 4. Gates before replacing the grid

- [ ] Test fixed seeds and exhausted piles, blind Hook on enemies, remembered cards after swaps, canceled and duplicate actions, reset and descent. Verify independent piles, unchanged stock, Pass versus Leave and [hidden information](../player/knowledge_test.go).
- [ ] Cross several thresholds at once. Reach 100 by purchase, vault, mid-fight noise or win six. Assert exact loot and one boss. Test death at 100 and Keeper victory without another interception. Reload mid-turn, mid-reward and on approach. Compare events, choices and outcomes across replay, [terminal](../cmd/play/play_test.go) and game.
- [ ] Compare 5, 6 and 7 wins per level against the [30–40 minute target](plan.md). Measure time between fights, recovery after damage, elite access, spending and early Keeper frequency. Ask when a player chose to save a shop or pass it. Add a run auto-player using only public choices to find stalls. The [trial player](../trial/trial.go) covers individual fights.
- [ ] Re-record [whole runs](tech.md#recorded-runs). Update [performance scripts](../tools/perf.js), content examples, guides and [screens](look/screens.md). Run `mise run headless` and `mise run check`.
- [ ] Once both clients pass, switch the default. Retire grid paths, map hand, hand swaps, forcing, commitment, holding tax, auto-pairs and forced or held reinforcements. Reserve retired command numbers.
