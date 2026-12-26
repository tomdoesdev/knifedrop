# Executable rules

The [design](../DESIGN.md) explains why. For the exact numbers, open a linked case and run it with `mise run headless -- scenarios/overexerting.jsonl`, substituting the file you want. Search `scenarios/` for a card ID. [Tech](tech.md#runs-as-files) covers the format.

## In a fight

[Turn order](../sim/fight.go) · [keeping your hand](../scenarios/keeping-your-hand.jsonl) · [forced discards](../scenarios/a-hand-too-full.jsonl) · [enemy order](../scenarios/enemies-act-in-order.jsonl)

### Clocks

[Attack timing](../sim/clocks.go) · [successive breaks](../scenarios/breaking-gets-harder.jsonl) · [delaying after damage](../scenarios/delaying-doesnt-undo-the-damage.jsonl) · [out of range](../scenarios/a-clock-stops-out-of-range.jsonl)

### Exertion

[Recovery and locks](../sim/pips.go) · [overexertion](../scenarios/overexerting.jsonl) · [winning](../scenarios/overexerting-to-win.jsonl) · [repeated locks](../scenarios/locked-pips-start-over.jsonl) · [fatal exhaustion](../scenarios/dying-of-exhaustion.jsonl)

### Ranks

[Rank limits](../sim/ranks.go) · [swapping](../scenarios/pushing-swaps-places.jsonl) · [moving back](../scenarios/ranks-retreating.jsonl)

### Super effective range

[Bonus rules](../sim/super.go) · [card numbers and targeting](../sim/descriptions_test.go)

### Taunting

[Behind the defender](../scenarios/taunting-only-protects-behind.jsonl) · [stun](../scenarios/taunting-stunned.jsonl) · [multiple defenders](../scenarios/taunting-doesnt-add-up.jsonl)

### Adventurers

[Starting slots, recovery and abilities](../assets/content/adventurers.lua) · [starting deck](../assets/content/talents/bare_hands.lua) · [equipment](items.md)

### Remembering

[Prices and limits](../sim/talents.go) · [eligibility](../sim/talent_rules.go) · [trees and paths](../assets/content/talents/) · [second tree](../scenarios/talent-opening-a-tree.jsonl)

### Bonus cards

[Hand space](../scenarios/bonus-cards-dont-fill-your-hand.jsonl) · [ownership](../scenarios/jab-bonus-cards-are-still-yours.jsonl) · [breaking a chain](../scenarios/fumble-breaks-a-chain.jsonl)

### Cards worth playing now

[Shared highlights](../player/timely.go) · [cost and damage previews](../player/player_test.go)

### Fleet Footwork

[Definition](../assets/content/talents/brawler/striker/footwork.lua) · [dodge order](../sim/dodging.go) · [blocking first](../scenarios/fleet-footwork-block-first.jsonl)

### Pocket Sand and Sidestep

[Timing](../scenarios/pocket-sand-only-what-is-coming.jsonl) · [empty front](../scenarios/sidestep-to-an-empty-front.jsonl)

### Several blows

[Multiple hits](../scenarios/several-blows.jsonl) · [following a moved target](../scenarios/playing-twice-follows-the-target.jsonl)

### Cards you put in the line

[Placed cards](../sim/placed.go) · [Lightning](../scenarios/talent-lightning.jsonl) · [Totem](../scenarios/talent-totem.jsonl)

### Cards from a trap

[Trap effects](../assets/content/board/traps/) · [triggering a trap](../scenarios/trap-set-and-pushed-onto.jsonl) · [holding one](../scenarios/trap-cant-be-thrown-away.jsonl)

## The board

### A round on the board

[Try the fork](board.md#try-the-fork) · [swap, force and undo](../scenarios/stair-fork.jsonl) · [mixed pairs](../scenarios/stair-mixed-pairs.jsonl) · [payment, interrupted journeys and saves](../sim/stair_test.go)

### What monsters can do

[Teams and abilities](../assets/content/monsters/) · [Keepers](../assets/content/keepers/) · [capacity tests](../sim/delve_test.go)

### What the board does to a fight

[Opening conditions](../assets/content/board/arriving.lua) · [frozen encounter](../sim/stair_fight.go) · [threat](../sim/delve.go)

### Unknown memories

[Eligible cards](../assets/content/cards/unknown_memories.lua) · [rewards](../assets/content/board/prizes.lua) · [choosing](../scenarios/unknown-memory-choosing.jsonl)

### Events

[Board hooks](../assets/content/board/events.lua) · [stair eligibility](../sim/stair_deal.go)

### The map

[Dungeon decks](../assets/content/dungeons.lua) · [paths](../sim/delve_map.go) · [stops](../assets/content/board/stops.lua) · [preparing gear](../scenarios/camp-preparing.jsonl)

## The combat log

[Both halves](../player/log.go) · [source attribution](../scenarios/log-says-where-it-came-from.jsonl) · [attack calculation](../scenarios/log-explains-their-damage.jsonl)

For presentation, [look/](../look/) reads colours, puppets, poses, clips and finishers. [Building the look](look/building.md) covers animation.
