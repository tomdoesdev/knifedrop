# Gear and your deck

*Part of the [Knifedrop design](../DESIGN.md), which explains the status tags. This covers how the gear you wear becomes your cards, and how often you draw them.*

## Items are the source of cards [Direction]

The item is the real thing. Cards are what it lets you do. One item can matter in both exploration and combat.

**[Example]** Some items, and how they might work:

| Item | Exploring | In combat |
|---|---|---|
| Rope with grappling hook | Cross a chasm | You find it by rummaging, as a card: drag a back-row enemy to the front |
| Flaming torch (offhand) [Idea] | Something useful, with a downside. See "Offhand items" below | When equipped, adds flaming attacks that can ignite enemies |
| Ration | Eaten when you rest | Puts [Well Rested](dungeon.md#rations-direction) cards in your deck |
| Potion of Major Restoration | Not decided | On your belt: drink it instantly. In your pack: it can turn up when you rummage |
| Lockpicks [Idea] | Open locked doors | Not used in combat |
| Golden idol [Idea] | Valuable, but heavy | Its weight blocks some of your exertion bar, unless you drop it |

## Combat deck [Direction]

A simple, Slay the Spire-style deck. **Your equipped gear decides which cards are in it, and it always has 12.** Better gear gives you better cards, not more of them. Items you find by rummaging are added on top, for that fight only.

### Gear slots [Direction]

There are a few big slots instead of lots of small ones, so finding a new item really changes how you play.

| Slot | Cards | What it's for |
|---|---|---|
| Weapon | 4 | Your attacks, and how tiring it is to reach past other enemies |
| Offhand | 3 | Defence or tricks, plus an exploring use |
| Armour | 3 | Blocking. Heavy armour can add negative cards |
| Charm | 2 | Unusual cards that change your plan |
| Belt | 0 | How many belt items you can carry |
| Backpack | 0 | Your comfortable load, and how many items you find when you rummage |

- **Two-handed weapons** fill the weapon and offhand slots, and give 7 cards.
- **Empty card slots add weak cards,** such as Punch or Flinch. Otherwise, taking gear off would give you a smaller, more reliable deck.
- **Gear can include negative cards.** Low-quality gear has more of them, so finding better gear is a way of cleaning up your deck. See "Negative cards" below.
- **Better backpacks raise your comfortable load,** so you can carry more before fights get harder. An item's own weight never changes.
- **Backpacks are a trade-off.** A big one could carry more but show fewer items when you rummage, while a small, tidy one does the opposite.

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

### What's on an item [Direction]

Every item that gives cards has:

1. **A signature card.** It can't be replaced, and it's the card you get if you find the item by rummaging. It should be the one the item can't do without, such as a sword's only attack on a whole row.
2. **Its other cards,** which can include negative ones.
3. **A card from your class,** if it's a weapon or an offhand. It takes the place of a plain one, so the same item is different for each [class](adventurers.md#classes-direction).
4. **Room for up to two [techniques](#techniques-direction).** Without a limit, you could replace everything, and a hammer would stop feeling like a hammer.

### How your deck changes

1. **Swap gear.** This replaces a whole group of cards.
2. **Learn [techniques](#techniques-direction),** which replace cards on what you're holding.
3. **Rummage for items.** These cards only last for the fight.

You can only swap gear when you rest, but you can equip something new when you first find it. Otherwise, you'd explore with one offhand item and switch to another before every fight.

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

**Better gear lies around in the dungeon,** and you can see its cards before you decide.

**The choice:** take the better sword and start again, or keep the one I've taught so much?

**[Idea]** Techniques could also come from shrines, or from enemies you can see on the map, which gives you a reason to fight.

**[Idea]** Your fallen adventurer's gear could have techniques from another class, which would be the only way to mix them.

**[Idea]** Repairing or cleaning an item could remove one of its negative cards.

### Negative cards [Direction]

Not every card in your deck helps you. Negative cards come from four places:

| Source | How long it lasts | What it's for |
|---|---|---|
| Your gear | As long as the item is equipped | The price of using that item |
| Enemies, such as a hit that dazes you | This fight only | A threat you can see coming and try to avoid |
| [Overexerting](combat.md#strain-direction), or a ridiculously [heavy pack](items.md#weight-direction) | Until you clear it, in a fight or by resting | The price of one huge turn, or of too much greed |
| [Exhaustion](combat.md#exhaustion-direction) | The rest of the run | The lasting price of pushing yourself too often |

- **Strong gear can have them too,** not just junk. Heavy armour could protect you well but slow you down.
- **Each one does one clear thing:** clogs up your hand, tires you, or puts you at risk.
- **There's always a way to deal with it,** at a price.
- Once you've dealt with one, it goes to the graveyard for the rest of the fight. Negative cards from gear and Exhaustion are back in your deck for the next fight, but a Strain you clear is gone for good.

## Offhand items [Direction]

Every offhand item should have three things:

1. A use in combat, through the cards it adds.
2. A use while exploring.
3. A downside.

**The choice:** you only have one offhand, so what you explore with is also what you fight with.

**[Example] A torch:** it adds flaming attacks that can ignite enemies, helps you while exploring, and makes you easier to notice. Its flaming attacks could be loud. A shield would protect you better in a fight, but do less while exploring.

The exploring uses should build on things the game already has, such as obstacles, attention, and how fights start, instead of each needing its own system.

## Card piles

| Pile | What it's for |
|---|---|
| Draw pile | Cards you can still draw |
| Discard pile | Reusable cards you've played, and unplayed cards from your hand. When the draw pile runs out, shuffle this to make a new one. |
| Graveyard | Cards exiled from this fight. They're never shuffled back in. |

Where each card goes:

| Card | Pile | After the fight |
|---|---|---|
| Gear card, such as Cleave, played or not | Discard | Back in your deck |
| Negative card from gear, dealt with | Graveyard | Back in your deck |
| Negative card from an enemy | Wherever the card says | Gone for good |
| Potion you rummaged for, not played | Discard | The potion is still in your inventory |
| Potion you rummaged for, played | Graveyard, or discard if it has uses left | That use of the potion is gone for good |
| Grappling hook you rummaged for, played or not | Discard | The hook is still in your inventory |

## Draw odds

You draw 5 cards from 12 each turn. These are exact odds for a fresh hand, before items or enemy cards are added.

**What each card count means**

| Cards | Example | Average in hand | At least one in a turn | At least two in a turn |
|---|---|---|---|---|
| 1 | One technique or negative card | 0.4 | 42% | None |
| 2 | Charm | 0.8 | 68% | 15% |
| 3 | Offhand, or armour | 1.2 | 84% | 36% |
| 4 | Weapon | 1.7 | 93% | 58% |
| 7 | Two-handed weapon | 2.9 | Almost always | 95% |

You see 10 of your 12 cards in your first two turns, so any one card has an 83% chance of turning up by then.

**What different gear feels like**

These assume weapons are all attacks, shields and armour are mostly defence, and charms are mostly neither.

| Gear | Attack / defence / negative / other | Turns with no attack | Turns with no defence | Turns with a negative card |
|---|---|---|---|---|
| Weapon, shield, light armour | 5 / 5 / 0 / 2 | 3% | 3% | None |
| Weapon, attacking offhand, light armour | 6 / 3 / 0 / 3 | 1% | 16% | None |
| Two-handed weapon, light armour | 7 / 3 / 0 / 2 | Almost never | 16% | None |
| Weapon, shield, heavy armour | 4 / 6 / 1 / 1 | 7% | 1% | 42% |
| Poor weapon, shield, light armour | 4 / 5 / 1 / 2 | 7% | 3% | 42% |
| Poor weapon, offhand, and armour | 3 / 4 / 3 / 2 | 16% | 7% | 84% |

**What this tells us**

- **Every slot is noticeable.** Even the smallest, the charm, shows up in two turns out of three.
- **Giving up your shield is a real risk without any extra rules:** about one turn in six has no defence.
- **One negative card is a price. Three is misery.** With three, you'd see at least one in five turns out of six, and two or more in a third of them. Starting gear should have one at most.

**Adding cards mid-fight thins out your gear**

| Cards in the deck | Chance of drawing a particular card in a turn |
|---|---|
| 12 | 42% |
| 13 | 38% |
| 15 | 33% |

## Example negative card

**[Example] Fumble:** you can't play it, and it stays in your hand. For each Fumble you're holding, you draw one fewer card. To get rid of it, you discard attack cards worth at least 3 exertion in total, without paying their exertion. It could come from a rusty sword, or from an enemy that dazes you.

## Open questions [Open]

1. **How badly can negative cards clog your hand?** *Suggestion: always draw at least two cards, so you can never be locked out of a fight.*

## More ideas [Idea]

- **Unidentified loot:** a card's text is hidden until played, and some are cursed.
- **Learn by doing:** cards evolve according to how you use them.
