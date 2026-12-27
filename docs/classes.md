# Classes, fragments and stars

You start a run as one class. You beat elites to win pieces of others, called **memory fragments**, and put each one into a single card. So the mix you’ve made is in your hand, and not in a list of bonuses.

Every number here is an [Example].

## Your class [Decided]

Your class gives you 3 things:

- **A starting deck.** The Pugilist starts with 12 cards.
- **Cards to find.** After every fight, you can take 1 of 3 cards from your class.
- **Something that’s always true of you.** The Pugilist is [hard to hurt](combat.md#hard-to-hurt), and each hit counts for more towards breaking a move.

| Class | How it fights | Where you’ll find it |
|---|---|---|
| Pugilist | Hits often, breaks slow attacks, and stays safe by attacking | [Marta](character.md) starts as one. The Champion teaches it. |
| Shaman | Places magic in the enemy line, then moves enemies into it | [Pip](character.md) starts as one. The Stormcaller teaches it. |
| Berserker | Hits harder the worse things get | Only as a second class. The Red Butcher teaches it. |
| Trapper | Decides where enemies stand, and how long they last | Only as a second class. The Poacher teaches it. |

**You have one second class at most.** The first fragment you take from another class sets it. After that, you can only win fragments from those 2.

[Open] The Berserker and the Trapper have no cards of their own yet, only fragments. The Shaman has a small set of cards. What does each one need before you’d start a run as it?

## Memory fragments [Decided]

An elite waits at the end of some [stairs](board.md). The map shows its class before you choose your path. Beat it, and you get:

1. **An imbue slot**, whatever its class.
2. **1 of 3 fragments** from its class. You can look for others once. If the elite isn’t from a class you can use, you only get the slot.

Put a fragment into 1 copy of a card while you plan a route. It stays there until the run ends, and your other copies don’t change. A fragment only works while you use its card. Some fit any card, and some only fit attacks.

[Example] Chain Lightning fits an attack. Put it into one Flurry of Blows, and half the damage that copy does also hits the enemies on each side.

### Imbue slots

Each fragment in a card uses 1 slot. You start with none.

- Every elite you beat gives you 1.
- A [merchant](dungeon.md#merchants) can sell you up to 2 in a run. The second costs more.
- A fragment without a free slot waits in your bag. If you lose a card for the rest of the run, its fragment goes back there too.
- To get a second copy of a fragment, find the Echoing Hall. It’s an [event](dungeon.md#events).

[Try putting one in a card](../scenarios/fragment-imbuing.jsonl) · [Beat an elite](../scenarios/elite.jsonl) · [An elite from a third class](../scenarios/elite-from-a-third-class.jsonl) · [The rules](../sim/fragments.go)

## Cards or memories [Decided]

After every fight, choose 1 of 3 cards from your class. If none of them suit you, take memories instead. Every fight gives you a few memories, whichever you choose. A more [dangerous](board.md#danger-and-rewards-decided) fight gives you more.

[Example] You win a fight worth 3 danger. You get 5 memories. Turn down the cards, and you get 6 more.

Each card you add means you see your best cards less often. So saying no is a real choice.

**Memories are money.** Spend them at a [camp](dungeon.md#at-a-camp) or with a [merchant](dungeon.md#merchants). You can hold as many as you like.

[See what a fight offers](../scenarios/fight-rewards.jsonl) · [Change the amounts](../assets/content/dungeons.lua)

## Stars [Decided]

A card starts with 1 star. Each upgrade adds a star to that copy, and 3 is the most. A star can change anything about a card.

[Example] Flurry of Blows, for 1 exertion:

| Stars | What it does |
|---|---|
| 1 | Hits twice for 2 damage. |
| 2 | Hits 3 times for 2 damage. |
| 3 | Hits 3 times for 2 damage. Each hit gives you Fierce 1 this turn. |

The second star should make a card better at its job. The third should change how you use it. Add a star when you dream at a camp, or pay a merchant for one. The third costs more.

A card that has no second star yet can’t be upgraded. The Pugilist’s starting cards all have 3. You can [add stars to others](content.md#card-builder) in the card builder.

[Add a star](../scenarios/camp-adding-a-star.jsonl) · [What stars change](../scenarios/stars.jsonl) · [The rules](../sim/growth.go)
