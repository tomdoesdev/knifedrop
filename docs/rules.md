# Check a rule

Find the question below. Open the example to see the starting position, moves and expected result. To play an example without a screen, run `mise run headless -- scenarios/overexerting.jsonl` with the file you want.

See [how to read a scenario](tech.md#runs-as-files) or [how to play a run](core.md).

## In a fight

| Question | Examples and rules |
|---|---|
| What happens when a turn ends? | [Turn order](../sim/fight.go), [enemy order](../scenarios/enemies-act-in-order.jsonl), [new hand](../scenarios/a-new-hand-each-turn.jsonl), [full hand](../scenarios/a-hand-holds-ten.jsonl) |
| What does a keyword do? | [Every keyword](../sim/keywords.go), [when an effect changes them](../scenarios/effects-change-keywords.jsonl) |
| Can I stop this move? | [Timing](../sim/clocks.go), [repeated breaks](../scenarios/breaking-gets-harder.jsonl), [delay after damage](../scenarios/delaying-doesnt-undo-the-damage.jsonl), [out of range](../scenarios/a-clock-stops-out-of-range.jsonl) |
| What if I fill the bar? | [Overexertion](../scenarios/overexerting.jsonl), [winning](../scenarios/overexerting-to-win.jsonl), [recovery](../sim/pips.go), [the next fight](../scenarios/overexerting-ends-with-the-fight.jsonl) |
| What changes if I move an enemy? | [Ranks](../sim/ranks.go), [swaps](../scenarios/pushing-swaps-places.jsonl), [range bonuses](../sim/super.go), [guarding](../scenarios/guarding.jsonl) |
| What happens to a bonus card? | [End of the turn](../scenarios/found-cards-are-discarded-too.jsonl), [ownership](../scenarios/chain-bonus-cards-are-still-yours.jsonl), [broken chains](../scenarios/fumble-breaks-a-chain.jsonl) |
| What stops an incoming hit? | [Protection from attacking](../scenarios/attacking-gives-protection.jsonl), [dodging with exertion](../sim/dodging.go), [block before dodge](../scenarios/fleet-footwork-block-first.jsonl), [Pocket Sand](../scenarios/pocket-sand-only-what-is-coming.jsonl), [Aegis](../scenarios/aegis.jsonl) |
| What if the target moves? | [Several hits](../scenarios/several-blows.jsonl), [repeated attack](../scenarios/playing-twice-follows-the-target.jsonl), [Lightning](../scenarios/lightning.jsonl), [Totem](../scenarios/totem.jsonl) |

## Between fights

| Question | Examples and rules |
|---|---|
| What can I change on the stair? | [Try the fork](board.md#try-the-fork-example), [swap, force and undo](../scenarios/stair-fork.jsonl), [pairs](../scenarios/stair-mixed-pairs.jsonl) |
| Who will I fight? | [A hidden fight](../scenarios/hidden-fight.jsonl), [who it could be](../assets/content/dungeons.lua), [when it’s decided](../sim/encounters.go) |
| What comes after a grid? | [The next one](../scenarios/grid-the-next-one.jsonl), [the way down](../scenarios/grid-the-way-down.jsonl), [the Keeper](../scenarios/grid-the-last-one.jsonl) |
| What starts the next fight? | [Enemy teams](../assets/content/monsters/), [arrival effects](../assets/content/board/arriving.lua), [who joins](../sim/stair_walk.go) |
| Which rewards will I get? | [Prize amounts](../assets/content/board/prizes.lua), [eligible cards](../assets/content/cards/unknown_memories.lua), [payment and Keeper interruptions](../sim/stair_test.go) |
| Why do these enemies have more health? | [Small, big and Keeper fights](board.md#how-tough-a-fight-is-example) |
| What do I get for a win? | [Cards or memories](../scenarios/fight-rewards.jsonl), [amounts](../assets/content/dungeons.lua) |
| Where are the elites? | [On the grid](../scenarios/elite-on-the-grid.jsonl), [who it could be](../assets/content/dungeons.lua) |
| When can I change my equipment? | [Before every fight](../scenarios/equipment-before-every-fight.jsonl) |
| What does an elite teach me? | [A fragment and a slot](../scenarios/elite.jsonl), [mixing 3 classes](../scenarios/elite-from-a-third-class.jsonl), [which card it changes](../scenarios/fragment-only-its-own-card.jsonl), [copying one](../scenarios/event-copying-a-fragment.jsonl) |
| What can I do at a camp? | [Sleep](../scenarios/camp-sleeping.jsonl), [add a star](../scenarios/camp-adding-a-star.jsonl), [forget a card](../scenarios/camp-forgetting-a-card.jsonl) |
| What can I buy? | [A visit to a merchant](../scenarios/merchant.jsonl), [prices](../assets/content/board/stops.lua) |
| Where can I get equipment? | [Dungeon rewards](../assets/content/dungeons.lua), [stops](../assets/content/board/stops.lua), [playing it without a slot](../scenarios/equipment-without-slots.jsonl) |

## The combat log

Type `log` in the terminal. The [log](../player/log.go) separates what happened to you from what you did. Check [where an effect came from](../scenarios/log-says-where-it-came-from.jsonl) or [how an enemy’s damage adds up](../scenarios/log-explains-their-damage.jsonl).
