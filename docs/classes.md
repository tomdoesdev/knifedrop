# Classes, fragments and stars

You start a run as one class. You beat elites to win pieces of others, called **memory fragments**, and put each one into a single card. So the mix you’ve made is in your hand, and not in a list of bonuses.

Every number here is an [Example].

## Your class [Decided]

Your class gives you:

- **A starting deck.** The Pugilist starts with 12 cards.
- **Cards to find.** After every fight, you can take 1 of 3 cards from your class.
- **Something that’s always true of you.** The Pugilist is [hard to hurt](combat.md#hard-to-hurt), and each hit counts for more towards breaking a move.

| Class | How it fights | Where you’ll find it |
|---|---|---|
| Pugilist | Hits often, breaks slow attacks, and stays safe by attacking | [Marta](character.md) starts as one. The Champion teaches it. |
| Shaman | Rolls spirits on its dice, and sends them to [hex](shaman.md#hexes-direction) enemies. They help it as they come home | [Pip](character.md) starts as one. The Stormcaller teaches it. |
| Berserker | Hits harder the worse things get | Only as fragments. The Red Butcher teaches it. |
| Trapper | Decides where enemies stand, and how long they last | Only as fragments. The Poacher teaches it. |

**You can mix fragments from any number of classes [Decided].** Your [imbue slots](#imbue-slots) are the only limit on how many you can use. A merchant also sells cards from every class you have a fragment from.

**The Shaman’s deck isn’t balanced yet [Example].** Some of the cards you find later are gone until they suit spirit dice. See the [Shaman design](shaman.md#cards-to-redesign-open).

[Open] The Berserker and the Trapper have no cards of their own yet, only fragments. What does each one need before you’d start a run as it?

### Future classes [Idea]

These aren’t in the game. Each one needs a clear reason to play it before it needs any cards.

| Class | How it might fight | What’s different about it |
|---|---|---|
| Stormcaller | Reads the sky, and sets up storms that land later | The [Shaman](shaman.md) rolls spirits, and chooses where to send them. The Stormcaller commits to a place and a time, and makes sure enemies are there. The Shaman’s Lightning, Totem and Rain could start this class. |

[Open] An elite is already [called the Stormcaller](../assets/content/monsters/elites.lua), and teaches the Shaman’s fragments. It could teach this class instead.

## Memory fragments [Decided]

An elite is a card on the [grid](dungeon.md#what-each-card-offers), so you can go to it or around it. You find out who it is, and which class it teaches, when you get there. Beat it, and you get:

1. **An imbue slot**, whatever its class.
2. **1 of 3 fragments** from its class. You can look for others once.

[Open] You choose whether to fight an elite, but not which class it teaches. Does winning a fragment still feel like your choice?

Put a fragment into 1 copy of a card while you plan a route. It stays there until the run ends, and your other copies don’t change. A fragment only works while you use its card. Some fit any card, and some only fit attacks.

[Example] Chain Lightning fits an attack. Put it into one Flurry of Blows, and half the damage that copy does also hits the enemies on each side.

### Imbue slots

Each fragment in a card uses 1 slot. You start with none.

- Every elite you beat gives you 1.
- A [merchant](dungeon.md#merchants) can sell you up to 2 in a run. The second costs more.
- A fragment without a free slot waits in your bag. If you lose a card for the rest of the run, its fragment goes back there too.
- To get a second copy of a fragment, find the Echoing Hall. It’s an [event](dungeon.md#events).

[Try putting one in a card](../scenarios/fragment-imbuing.jsonl) · [Beat an elite](../scenarios/elite.jsonl) · [Mix 3 classes](../scenarios/elite-from-a-third-class.jsonl) · [The rules](../sim/fragments.go)

## Cards or memories [Decided]

After every fight, choose 1 of 3 cards from your class. If none of them suit you, take memories instead. Every fight gives you a few memories, whichever you choose. A more [dangerous](board.md#danger-and-rewards-decided) fight gives you more.

[Example] You win a fight worth 3 danger. You get 5 memories. Turn down the cards, and you get 6 more.

Each card you add means you see your best cards less often. So saying no is a real choice.

**Memories are money.** Spend them at a [camp](dungeon.md#at-a-camp) or with a [merchant](dungeon.md#merchants). You can hold as many as you like.

[See what a fight offers](../scenarios/fight-rewards.jsonl) · [Change the amounts](../assets/content/dungeons.lua)

## Stars [Decided]

A card starts with 1 star. Each upgrade adds a star to that copy, and 3 is the most. A star can change anything about a card.

[Example] Flurry of Blows:

| Stars | What it does |
|---|---|
| 1 | Hits twice for 2 damage. |
| 2 | Hits 3 times for 2 damage. |
| 3 | Hits 3 times for 2 damage. Each hit gives you Fierce 1 this turn. |

The second star should make a card better at its job. The third should change how you use it. Add a star when you dream at a camp, or pay a merchant for one. The third costs more.

Not every card has 3 stars. Some are powerful from the start and don’t get better, so they have fewer upgrades or none. Stars are optional, and you can [add them](content.md#card-builder) in the card builder.

[Add a star](../scenarios/camp-adding-a-star.jsonl) · [What stars change](../scenarios/stars.jsonl) · [The rules](../sim/growth.go)
