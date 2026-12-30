# Classes, fragments and stars

You start a run as one class. You beat elites to win pieces of others, called **memory fragments**, and put each one into a single card. So the mix you’ve made is in your hand, and not in a list of bonuses.

## Your class [Decided]

Your class gives you a starting deck, cards to find after each fight, something that’s always true of you, and an ability that changes your dice.

| Class | How it fights | Ability | Where you’ll find it |
|---|---|---|---|
| Pugilist | Hits often, breaks slow attacks, and stays safe by attacking | **Double Up.** Make one die match another. | Marta starts as one. The Champion teaches it. |
| [Shaman](shaman.md) | Rolls spirits on its dice, and sends them to hex enemies | **Other Side.** Flip a die over. | Pip starts as one. The Stormcaller teaches it. |
| Berserker | Hits harder the worse things get | **Blood for It.** Raise a die, and lose 1 health for each number. | Only as fragments. The Red Butcher teaches it. |
| Trapper | Decides where enemies stand, and how long they last | **Lie in Wait.** Keep a die, with its number, for next turn. | Only as fragments. The Poacher teaches it. |

- **Each ability does something different: copy, flip, raise or keep.** So each class wants different cards. None of them roll again, because a second roll is more luck, and these should feel like skill.
- **You don’t get another class’s ability with its fragments.** Your own class should always feel different.
- **Give every new class one rule of the game to bend.** That tells you what belongs in its cards, and what doesn’t.

An [adventurer](../assets/content/adventurers.lua) sets your class, your dice, your equipment slots and one passive.

[Open] The Berserker and the Trapper have no cards of their own yet. What does each one need before you’d start a run as it?

[Idea] **Stormcaller** could be a class that sets up storms to land later, and makes sure enemies are there. The Shaman’s Lightning, Totem and Rain could start it. An elite already has the name, so the Shaman would need a new teacher.

## Memory fragments [Decided]

An elite blocks one [stack](dungeon.md#what-each-card-offers). Winning the fight earns both of these:

1. **An imbue slot**, whatever its class.
2. **1 of 3 fragments** from its class. You can look for others once.

Put a fragment into 1 copy of a card between fights. It stays there until the run ends, and only works while you use that card. Some fit any card, and some only fit attacks. You can mix fragments from any number of classes.

[Example] Chain Lightning fits an attack. Put it into one Flurry of Blows, and half the damage that copy does also hits the enemies on each side.

[Open] You choose whether to fight an elite, but not which class it teaches. Does winning a fragment still feel like your choice?

### Imbue slots

Each fragment in a card uses 1 slot. You start with none. Elites give you 1 each, and a [merchant](dungeon.md#merchants) can sell you up to 2 in a run. A fragment without a free slot waits in your bag. If you lose a card for the rest of the run, its fragment goes back there too.

**A card should be able to hold several fragments [Direction].** The limit of 1 was a mistake. It isn’t built. A card’s fragment is 1 value, so it has to become a list in the rules, saves, terminal, screen and Studio. [Open] Does a card need a limit too, or are slots enough?

[Put one in a card](../scenarios/fragment-imbuing.jsonl) · [Beat an elite](../scenarios/elite.jsonl) · [Mix 3 classes](../scenarios/elite-from-a-third-class.jsonl) · [The rules](../sim/card_fragments.go)

## Cards or memories [Decided]

After every fight, choose 1 of 3 cards from your class, or turn them down for more memories. Every fight gives you a few memories, whichever you choose. A more [dangerous](board.md#danger-and-rewards-decided) fight gives you more. A merchant also sells cards from every class you have a fragment from.

Each card you add means you see your best cards less often. So saying no is a real choice.

**Memories are money.** Spend them at a [camp](dungeon.md#at-a-camp) or with a [merchant](dungeon.md#merchants). You can hold as many as you like.

[See what a fight offers](../scenarios/fight-rewards.jsonl) · [Change the amounts](../assets/content/dungeons.lua)

## Stars [Decided]

A card starts with 1 star. Each upgrade adds a star to that copy, and 3 is the most. **The second star should make a card better at its job. The third should change how you use it.** Add a star when you dream at a camp, or pay a merchant for one. The third costs more.

Some cards are powerful from the start, so they have fewer upgrades or none.

[Add a star](../scenarios/camp-adding-a-star.jsonl) · [What stars change](../scenarios/stars.jsonl) · [The rules](../sim/card_growth.go)
