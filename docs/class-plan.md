# Plan: classes and techniques

*A proposal, not part of the [Knifedrop design](../DESIGN.md) yet. Once it's built, each rule moves to the document it belongs in and this file is deleted. Every named class, card, and number is an example.*

## The problem

Your deck never changes during a run. Even if you could find gear, a longsword would simply be a better rusty sword, so picking it up isn't a decision, and everyone who holds a sword plays the same way.

## The idea

**Your gear sets your starting deck. Your class decides what you can turn it into.**

1. **Every adventurer has a class,** such as Guardian or Warlock. It changes what a weapon does in their hands: a warlock's sword drains life, and a guardian's sword defends.
2. **After every second fight, you're offered three techniques and can learn one.** They suit your class and what you're holding. It replaces a card of your choice on that item.
3. **You find better gear, but techniques stay on the old item.** So a rusty sword you've worked on can be worth keeping.

## The rules

### Classes

- **A class is a tag on an adventurer.** They still have their own passive, ability, and recovery, so two warlocks can play differently. This replaces "No fixed classes" in [Adventurers](adventurers.md).
- **Anyone can still use any gear.**
- **Each weapon and offhand has a type,** such as sword or shield, and keeps one of its card spaces for your class.
- **Your deck stays at 12 cards.** The class card takes the place of a plain one.
- **Armour and charms have no class cards at first.**

| **[Example]** | Guardian | Warlock |
|---|---|---|
| Feels like | Attacking and defending with the same card | Spending health, then stealing it back |
| Sword | 4 damage, 3 block | 4 damage, heal 2 |
| Hammer | 6 damage, 5 block | 6 damage, heal 3 |
| Shield | A cheap 4 block | 5 block, heal 2 |
| Torch | 3 damage, 4 block | 3 damage, and sets them on fire |

For the prototype, Marta becomes a Guardian and Pip a Warlock. A light-fingered warlock is an odd mix, which the design already wants some adventurers to be.

### Techniques

- **You're offered three different ones,** picked at random from those for your class and the two items you're holding. You can say no.
- **You choose which card it replaces** on that item, including the class card or a technique you learned earlier.
- **Two things can't be replaced:** the item's signature card, and its bad cards. Both are part of what that item is.
- **An item holds up to two techniques.**
- **They belong to the item,** and stay on it if you put it down.
- **The offers come from the run's seed,** so quitting and coming back shows the same three.

**The choice:** which one fits what I'm building, and what do I give up for it?

### Finding gear

- **Some loot in the dungeon is gear.** You can see its cards before you decide.
- **You wear it or leave it.** Your old item stays where the new one was, with its techniques. There's no spare gear to carry yet.

**The choice:** take the better sword now and start again, or keep the one I've worked on?

## What the bot says

I tried a rough version: two classes, four item types, 24 techniques, and ten fights in a row. Enemies had 30% to 45% more health than usual, because at normal strength the bot won every run. Results are give or take 5% to 7%.

**Which picks you make matters.** Learning after every second fight, with bad cards protected:

| How it picks | Guardian wins | Warlock wins |
|---|---|---|
| The weakest of the three | 40% | 29% |
| At random | 62% | 54% |
| The strongest of the three | 82% | 77% |

**Every second fight is often enough.** In an earlier version of the test, picking well after every fight won 91% to 94%, and after every second fight 86% to 95%. Two items with room for two each fill up after four picks.

**Class cards should replace cards, not go on top.** Adding three class cards won 78% to 80%, against 71% for swapping in two. But adding three *plain* cards won 74%, so most of that gain comes from a bigger deck hiding the bad card, not from the class.

**Bad cards have to stay.** Swapping out the rusty sword's Fumble for one of the weakest techniques took it from 48% to 92%. Your first pick would always be "remove the Fumble".

**With that rule, keeping an old sword is a real decision:**

| Warlock's weapon | Wins |
|---|---|
| Rusty sword | 48% |
| Rusty sword, one good technique | 80% |
| Rusty sword, two techniques | 88% |
| A longsword you just found | 94% |

The longsword is still a little better, and has room for techniques of its own. If that turns out to be too easy a choice, it should come with a price, as the design says strong gear can.

**Never lose the only card that hits a row.** Without Cleave, the sword won almost nothing. That's why Cleave should be its signature card.

**How far to trust this:** the cards were rough, the bot always played as Marta, and "strongest" comes from testing each technique in the same kind of fight. It shows that picks matter, not that these cards are balanced.

## What it changes in the code

| Part | Change |
|---|---|
| Classes in Lua | A new `class` definition, listing its card and techniques for each type of item. Loading fails if a class is missing a type, so nobody ends up with an empty space |
| Gear in Lua | A `type`, and `"class"` in its list of cards to mark the space. The first card listed is the signature |
| Cards in Lua | `pay`, for cards that cost health. Only auras can hurt you today, and a warlock needs this. You can't pay with your last health |
| Rules | Offering, learning, and refusing, in their own file. Each item already has its own list of cards, so learning only changes that list |
| Saving | Saves the offer you're looking at. Saves made before this still load |
| Dungeon | Loot can be gear, not only items. This is the biggest change |

## Build order

Each step ends with something that works, has scenarios, and can be checked with `mise run check`.

| Step | What gets built | How we know it works |
|---|---|---|
| **1. Classes** | Class tags, item types, class cards, and paying with health | The same sword gives Marta and Pip different cards, in scenarios and in View deck |
| **2. Techniques** | Offers, learning, and refusing, without the page. The bot learns to pick, and its report shows how often each technique wins | Scenarios cover every rule above, and good picks still beat random ones |
| **3. The page** | Choosing a technique, and seeing what it would replace | You can play a run and build a deck |
| **4. Finding gear** | Gear as loot, a longsword and one more, and leaving your old item behind | You can swap a sword, go back, and find your techniques still on it |
| **5. Balance and documents** | Tune the numbers and enemy health, and move the rules into the design documents | No technique is always or never worth taking |

**Step 3 is the first good time to play it.** Stop there and see if choosing is fun before building step 4.

## What to watch

- **It takes a lot of cards.** Each class needs about four for each type of item: one class card and three techniques. Two classes and four types is 32. Four classes and six types would be 96. Add classes slowly.
- **Fights are too easy** for any of this to matter in a normal five-fight run. Step 5 has to fix that.
- **A five-fight run only gives two picks.** The dungeon has 11 packs, so up to five. Judge it there.

## Left for later

- Class cards on armour and charms
- Techniques at shrines, or carried by enemies you can see on the map
- Finding another class's techniques on a fallen adventurer's gear, which would be the only way to mix them
- A way to repair an item and remove a bad card
