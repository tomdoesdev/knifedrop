# Things to revise

These already work, but they need another look. Add one whenever something feels wrong, even if you don’t know the answer yet. New ideas go in [ideas for later](later.md), and missing engine features in [engine gaps](engine-gaps.md).

For each one, say what happens now and what bothers you. Remove it once it’s done.

## Fights

| What | What happens now | What to look at |
|---|---|---|
| The wait before your next card | The game ignores clicks until every hit has played. [Example] A Jab with one extra hit from gear takes 1.1 seconds. Space skips the rest. | Could you pick your next card while the hits finish? End turn should probably still wait, so that a double click can’t end two turns. [Playback](../cmd/game/playback.go) |
| Which dice the game picks for you | It takes the [lowest total that fits](../engine/payment.go), then the fewest dice, then the fewest marks. It doesn’t look at what the card does with them. [Example] Jab does 3 more damage with an Ember die, but the game pays with a lower plain die, and prefers a plain one even if both show the same number. | Should it choose the dice that earn the card’s bonus? When is it better to save them for another card? `kdh` picks dice with the same rule, so change both together. |
| Labels for guards | When several enemies guard at once, their labels can cover each other. | Where could they go when there’s more than one? [Guard lines](../cmd/game/formation.go) |
