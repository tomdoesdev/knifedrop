# Gear and your deck

*Part of the [Knifedrop design](../DESIGN.md), which explains the status tags. This covers how the gear you wear becomes your cards, and how often you draw them.*

**[Your character](character.md) replaces this for the game we're building,** and says where your cards come from, and what gear does. This is the older, bigger design. The prototype used to follow it, but now only [negative cards](#negative-cards-direction) work this way.

## Items are the source of cards [Direction]

The item is the real thing. Cards are what it lets you do. One item can matter both in [the row](dungeon.md) and in a fight. For things you pack, [Items](items.md#one-set-of-items-direction) says how.

**[Example]** Some items, and how they might work:

| Item | In the row | In combat |
|---|---|---|
| Rope with grappling hook | Cross a chasm, or tangle some monsters | Drag an enemy to the front |
| Flaming torch (offhand) [Idea] | Something useful, with a downside. See "Offhand items" below | Adds flaming attacks that can ignite enemies |
| Ration | Eaten when you rest | Puts [Well Rested](dungeon.md#rations-direction) cards in your deck |
| Lockpicks [Idea] | Open a chest or a locked door quietly | Not used in combat |

## Combat deck [Direction]

A simple, Slay the Spire-style deck. **Your equipped gear decides which cards are in it, and it always has 12.** Better gear gives you better cards, not more of them. Items you use in a fight come from [your belt](items.md#your-belt-direction), and never join the deck.

### Gear slots [Direction]

There are a few big slots instead of lots of small ones, so finding a new item really changes how you play.

| Slot | Cards | What it's for |
|---|---|---|
| Weapon | 4 | Your attacks, and how tiring it is to reach past other enemies |
| Offhand | 3 | Defence or tricks, plus a use in the row |
| Armour | 3 | Blocking. Heavy armour can add negative cards |
| Charm | 2 | Unusual cards that change your plan |

- **Two-handed weapons** fill the weapon and offhand slots, and give 7 cards.
- **Empty card slots add weak cards,** such as Punch or Flinch. Otherwise, taking gear off would give you a smaller, more reliable deck.
- **Gear can include negative cards.** Low-quality gear has more of them, so finding better gear is a way of cleaning up your deck. See "Negative cards" below.

The card counts are starting points. "Draw odds" below shows what they mean in play.

### Weapon styles [Direction]

A weapon's costs and noise give it its feel.

**[Example]** Some possible styles:

| Weapon | Style | Noise |
|---|---|---|
| Dagger | Cards costing 1 or 2, so you play lots of them | Quiet |
| Sword | A balanced mix of costs | Mostly quiet |
| Spear | Attacks past other enemies at no extra cost, with weaker hits | Mostly quiet |
| Hammer | Cards costing 3 or 4, good for one huge turn | Loud, but ends fights fast |

**[Idea]** How long its attacks take could be part of a weapon's style too, now that some of yours are [slow](combat.md#your-own-slow-attacks-direction).

### What's on an item [Direction]

Every item that gives cards has:

1. **A signature card.** It can't be replaced. It should be the one the item can't do without, such as a sword's only attack on a whole row.
2. **Its other cards,** which can include negative ones.
3. **A card from your class,** if it's a weapon or an offhand. It takes the place of a plain one, so the same item is different for each [class](adventurers.md#classes-direction).
4. **Room for up to two [techniques](#techniques-direction).** Without a limit, you could replace everything, and a hammer would stop feeling like a hammer.

### How your deck changes

1. **Swap gear.** This replaces a whole group of cards.
2. **Learn [techniques](#techniques-direction),** which replace cards on what you're holding.
3. **Use items.** These cards only last for the fight.

You can only swap gear when you [rest](dungeon.md#resting-direction), but you can equip something new when you first find it. Otherwise, you'd walk the row with one offhand item and switch to another before every fight.

### Techniques [Direction]

**After every second fight you win, you're offered three techniques, and can learn one.** Your gear decides where your deck starts. What you learn decides what it turns into.

- **They suit your class and what you're holding.** A warlock with a sword is offered a warlock's sword techniques. You can say no to all of them.
- **You choose which card it replaces on that item,** including your class card or a technique you learned before.
- **Two things can't be replaced:** the item's signature card, and its negative cards. Both are part of what that item is. Otherwise, everyone's first technique would replace the Fumble.
- **They belong to the item.** If you put it down, they stay on it. So a rusty sword you've worked on can be worth keeping when you find a better one.
- **They stay on it even after you die.** You're not just winning back a sword from a fallen adventurer, you're winning back **your** sword.
- **The offers come from the run's seed,** so quitting and coming back doesn't change them.

**The choice:** which one fits what I'm building, and what do I give up for it?

**[Example]** On a sword, a guardian might learn Riposte, a cheap attack that also blocks. A warlock might learn Siphon, a heavy one that heals.

### Finding gear [Direction]

**You find better gear in the dungeon,** as [loot in the row](dungeon.md#loot-lands-in-the-row-direction), and you can see its cards before you decide.

**The choice:** take the better sword and start again, or keep the one I've taught so much?

**[Idea]** Techniques could also come from a boon, or from a certain monster in the row, which gives you a reason to fight it.

**[Idea]** Your fallen adventurer's gear could have techniques from another class, which would be the only way to mix them.

**[Idea]** Repairing or cleaning an item could remove one of its negative cards.

### Negative cards [Direction]

Not every card in your deck helps you. Negative cards come from five places:

| Source | How long it lasts | What it's for |
|---|---|---|
| Your gear | As long as the item is equipped | The price of using that item |
| Enemies, such as a hit that dazes you | This fight only | A threat you can see coming and try to avoid |
| [Fighting on a trap](dungeon.md#fighting-on-a-trap-direction) | This fight only, and each one catches you once | The price of the ground you chose |
| [Overexerting](combat.md#strain-direction), or a [Flooded Room](dungeon.md#obstacles-direction) | Until you [rest](dungeon.md#resting-direction) | The price of one huge turn, or of what you walked through |
| [Exhaustion](combat.md#exhaustion-direction) | The rest of the run | The lasting price of pushing yourself too often |

- **Strong gear can have them too,** not just junk. Heavy armour could protect you well but slow you down.
- **Each one does one clear thing:** clogs up your hand, tires you, or puts you at risk.
- **There's always a way to deal with it,** at a price. For a Strain, that has to wait until after the fight.
- Once you've dealt with one, it goes to the graveyard for the rest of the fight. Negative cards from gear and Exhaustion are back in your deck for the next fight.

## Offhand items [Direction]

Every offhand item should have three things:

1. A use in combat, through the cards it adds.
2. A use in the row.
3. A downside.

**The choice:** you only have one offhand, so what you walk the row with is also what you fight with.

**[Example] A torch:** it adds flaming attacks that can ignite enemies, and lights up the row, but its attacks are loud, so they add threat. A shield would protect you better in a fight, but do less in the row.

Uses in the row should build on things the game already has, such as obstacles, threat, and boons and banes, instead of each needing its own system. **[Open]** They might work the same way as [accessories](items.md#your-gear-gives-you-items-direction), and give you a card.

## Card piles

| Pile | What it's for |
|---|---|
| Draw pile | Cards you can still draw |
| Discard pile | Reusable cards you've played or [had no room for](combat.md#your-hand-direction). When the draw pile runs out, shuffle this to make a new one. |
| Graveyard | Cards exiled from this fight. They're never shuffled back in. |

Where each card goes:

| Card | Pile | After the fight |
|---|---|---|
| Gear card, such as Cleave, once you've played it | Discard | Back in your deck |
| Negative card from gear, dealt with | Graveyard | Back in your deck |
| Negative card from an enemy | Wherever the card says | Gone for good |
| Card from a trap, once it's played or it's caught you | Graveyard | Gone for good |

## Draw odds

You start a fight with 5 of your 12 cards. These are exact odds for that first hand. After that, you [keep what you don't play](combat.md#your-hand-direction) and draw 2 a turn, so what you're holding depends on how you play.

**What each card count means**

| Cards | Example | Average in your first hand | At least one | At least two |
|---|---|---|---|---|
| 1 | One technique or negative card | 0.4 | 42% | None |
| 2 | Charm | 0.8 | 68% | 15% |
| 3 | Offhand, or armour | 1.2 | 84% | 36% |
| 4 | Weapon | 1.7 | 93% | 58% |
| 7 | Two-handed weapon | 2.9 | Almost always | 95% |

You see 7 of your 12 cards by your second turn, and 9 by your third. So any one card has a 58% chance of turning up by then, and then a 75% chance.

**What different gear feels like**

These assume weapons are all attacks, shields and armour are mostly defence, and charms are mostly neither.

| Gear | Attack / defence / negative / other | First hands with no attack | With no defence | With a negative card |
|---|---|---|---|---|
| Weapon, shield, light armour | 5 / 5 / 0 / 2 | 3% | 3% | None |
| Weapon, attacking offhand, light armour | 6 / 3 / 0 / 3 | 1% | 16% | None |
| Two-handed weapon, light armour | 7 / 3 / 0 / 2 | Almost never | 16% | None |
| Weapon, shield, heavy armour | 4 / 6 / 1 / 1 | 7% | 1% | 42% |
| Poor weapon, shield, light armour | 4 / 5 / 1 / 2 | 7% | 3% | 42% |
| Poor weapon, offhand, and armour | 3 / 4 / 3 / 2 | 16% | 7% | 84% |

**What this tells us**

- **Every slot is noticeable.** Even the smallest, the charm, is in two first hands out of three.
- **Giving up your shield is a real risk without any extra rules:** about one first hand in six has no defence.
- **One negative card is a price. Three is misery.** With three, you'd start five fights out of six with at least one, and a third of them with two or more. They stay in your hand until you clear them, so they add up. Starting gear should have one at most.

**Adding cards mid-fight thins out your gear**

| Cards in your draw pile | Chance that a particular one is in the next 2 you draw |
|---|---|
| 12 | 17% |
| 13 | 15% |
| 15 | 13% |

## Example negative card

**[Example] Fumble:** you've fumbled an attack. To be rid of it, you discard an attack of your choice, which also breaks any [chain](combat.md#chains-direction) you have going. If you have no attack to give up, it stays, and takes up [room in your hand](combat.md#your-hand-direction). It could come from a rusty sword, or from an enemy that dazes you.

**The choice:** which attack can I do without, and can it wait until I've finished my chain?

**Considered and left out**

- **Giving up attacks worth enough exertion.** You often didn't have them, so it was only a card you couldn't use.
- **Making your next attack weaker.** Losing the attack says the same thing more simply.

## More ideas [Idea]

- **Unidentified loot:** a card's text is hidden until played, and some are cursed.
- **Learn by doing:** cards evolve according to how you use them.
