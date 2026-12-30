# Judge a deck

A deck can be weak even when every card in it is fair. Check what your draws are worth, whether you can afford your hand, and whether you’ll have the kind of card you need. Then play test fights, because points can’t see combinations.

Use the [deck builder](content.md#deck-builder) to do this for you. These rules are a guide [Direction]. Every number here is an [Example]. [Playing](plan.md) decides whether a deck is right.

## You can’t afford every card

You draw 5 cards each turn and discard what you don’t play. Every card you discard gives back 1 exertion. So playing a card costs you its exertion, and the 1 you’d have got back.

[Example] Marta plays 2 cards a turn and discards 3. She gets back 4 exertion, which pays for 2 cards that cost 2 each. If her cards cost less than that, she can play more of them. If they cost more, she plays fewer, so each one has to do more.

## A bigger deck isn’t always stronger

You draw the same number of cards each turn however big your deck is. So a deck’s score is for an average turn, and it only moves for 2 reasons:

- **Your average draw changes.** A card that’s worth less than your average draw pulls the score down, even if it’s fair for what it costs.
- **You can afford a different number of cards.** Dear cards mean you play fewer, and cheap ones mean you play more.

[Example] If a deck’s average draw is worth 4.7 points, adding a card worth 3.5 lowers its score.

The deck builder says which reason it is when you choose a card or change a deck. The score doesn’t count what’s always true of a class, or what a fragment or a star adds. The test fights count the class.

## Five questions to ask

| Question | How the deck builder answers it | What to do about it |
|---|---|---|
| **Is it strong enough?** | It works out how many cards you can keep playing each turn, and adds up their [points](content.md#power-budget). It compares that with a turn of cards that are exactly on budget. | Change the weak links first. |
| **Is each draw worth having?** | It takes out 1 copy of each card and works out the deck’s power again. If the deck gets stronger, that card is a weak link. | Remove it, make it do more, or give it a job that points can’t see. |
| **Does it lean one way?** | It compares how many cards attack and how many defend. With half as many again of one, the deck leans that way. For example, 6 attacks and 4 defenses is attack-heavy. | Nothing, if that’s who you want to be. |
| **Will the first hand let you down?** | It works out the chance of starting with no attack, or no defense. | Above 10%, add 1 more of what’s missing, or make the deck smaller. |
| **Do its cards work together?** | It shows how often you start with a whole [chain](combat.md#chains), and plays the same test fights with this deck and another one. | Trust the fights over the points if they disagree. Then play it yourself. |

The first-hand odds deal Innate cards before filling the remaining spaces from the rest of the deck. An all-Innate opening can grow to ten. If more than ten qualify, the game draws ten from those cards. The same rule applies to chain odds. These odds are for the hand you’re dealt, before you [redraw any of it](combat.md#how-a-turn-works). The auto-player never redraws.

## How far to trust the test fights

The auto-player starts at the normal 50 health, so health-based attacks, healing and low-health effects work as they do in play. Wins count actual victories. If a deck leaves its class blank, the fights use the adventurer’s starting class. Two losing decks can both lose all 50 health.

An auto-player plays them with the real rules. It can’t see what you’ll draw next. It looks 1 turn ahead, and uses your prices to guess what an aura is worth. That’s enough to compare 2 decks, but it won’t find a clever plan. A person might do better with a deck that needs one.

[Open] In these fights, a deck of nothing but attacks loses the least health. Defeating an enemy, or breaking its move, prevents more damage than block does. Is that how the game should feel?

[Change the rules and the test fights](../cmd/budget/decks.lua) · [How a deck is scored](../budget/deck.go) · [How the auto-player chooses](../trial/trial.go)
