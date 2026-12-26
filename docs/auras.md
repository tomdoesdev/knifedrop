# Auras

*Part of the [Knifedrop design](../DESIGN.md), which explains the status tags. This covers conditions, such as burning, and anything else that's true about you or an enemy for a while.*

**An aura is something that's true about someone for now.** Good and bad ones work the same way, like in World of Warcraft. That includes being on fire, but also things like seeing through illusions because of a gem you carry. **[Direction]**

**The rest of the game looks for what you have, never where you got it.** A card on the board that hides what it is asks "can they see through illusions?", not "are they carrying the gem?". Then a potion, a spell, or an adventurer's passive can give the same thing, and the card never needs to change.

## The shared words

**Every card, monster, and terrain uses the same short list, so you only learn each word once.** It means the same on you, on a Rat, and on the Keeper, or as close to it as it can. This is how *Guild Wars 2* does it, with its [boons](https://wiki.guildwars2.com/wiki/Boon) and [conditions](https://wiki.guildwars2.com/wiki/Condition). **[Direction]**

- **Few words, and many ways to use them.** A new card should give an old word in a new way, before it brings a new one.
- **Most fights should only have three or four of these in them.** So each kind of monster should have one or two that it's known for.
- **You always get to do something.** Losing a whole turn feels bad, so nothing does that to you without warning.

### Conditions [Decided]

**These are the bad ones.** The list is decided, and N is how much of it there is. Anything marked **[Idea]** fills in a gap, so decide it by playing.

| | On an enemy | On you |
|---|---|---|
| **Bleeding** | N physical damage at the start of each of your turns | The same |
| **Burning** | N fire damage at the start of each of your turns | The same |
| **Poison** | N poison damage at the start of each of your turns, and healing does half as much, rounded up **[Idea]** | The same |
| **Torment** | N true damage at the start of each of your turns | The same |
| **Blinded** | Its next attack misses. Each stack is one more | Nothing Blinds you yet |
| **Slow** | Its slow attacks take N more turns | You recover N less exertion a turn **[Idea]** |
| **Stunned** | Its [clock](rules.md#clocks) stops for a turn. Each stack is one more | Nothing can do this. If it ever does, it should be [something you walked into](#left-for-later) |
| **Immobilized** | It can't move itself. You can still push it, drag it, and swap it | You can't dodge or [Sidestep](rules.md#pocket-sand-and-sidestep). Pocket Sand still works |
| **Vulnerability** | Hits on it do N more damage | The same |

- **Block doesn't stop the four that do damage,** because it has already faded by then. Protection helps against all of them except Torment. **[Idea]**
- **Slow and Stunned aren't the same.** Stunned stops what they're doing now. Slow makes everything they start take longer.
- **Being Blinded waits for an attack.** Moving or preparing something doesn't use it up. Pocket Sand only lasts for the turn, so you have to [time it](rules.md#pocket-sand-and-sidestep).
- **Being broken isn't a condition.** It's what happens when you [break an attack](combat.md#answering-an-attack-direction), and nothing else can give it to someone.

### Boons [Decided]

| | What it does |
|---|---|
| **Fierce** | Hits do N more damage. On you, that's your attacks, not items |
| **Mending** | Heals N at the start of each of your turns |
| **Aegis** | The next attack to hit does nothing, however hard it is. Each stack is one more |
| **Alacrity** | The opposite of Slow. You recover N more exertion a turn, and an enemy's slow attacks take N fewer turns, but always at least 1 **[Idea]** |
| **Protection** | Every hit does N less damage, but always at least 1. So does anything that does damage each turn, except true damage |
| **Stability** | Can't be pushed, dragged, Stunned, or Immobilized, and starts again straight away if you break its attack. You can still Blind it, delay it, or Sidestep past it |
| **Leech** | Each hit that gets through heals up to N, and never more than it did **[Idea]** |
| **Thorns** | Whoever lands an attack takes N damage, even if it was blocked, or if it killed |

- **Protection is for lots of small hits, and Aegis is for one big one.** Aegis goes before block and dodging, so it saves both.
- **Leech changes what blocking is worth,** because every point that gets through counts twice. Poison and Thorns both answer it.
- **Most have an opposite.** Protection and Vulnerability, Aegis and Blinded, Alacrity and Slow, Stability and Immobilized. The gap beside Fierce is where hits that do less would go. Don't fill it until a card needs it.

### Getting more of the same

**How one stacks depends on the word, and never on who gave it.** You see one coin with the total. Hold on it to see each source, and when it ends.

| | Which | What more of it does |
|---|---|---|
| **Builds up, and starts again [Decided]** | Bleeding, Burning, Poison, Torment | The numbers add up, and all of it lasts as long as the newest |
| **Builds up** | Fierce and Vulnerability **[Decided]**. Protection, Leech, and Thorns **[Idea]** | The numbers add up, and each part ends in its own time |
| **Lasts longer** | Mending and Stunned **[Decided]**. Slow, Immobilized, Alacrity, and Stability **[Idea]** | The turns add up. If one is stronger, it takes over until it ends, and the weaker one waits |
| **Counts down** | Blinded **[Decided]**, and Aegis **[Idea]** | One for each attack it stops |

## Types of damage

**All damage has a type, and only one of them does anything by itself. [Decided]** The others are there so that something else can care about them.

| Type | Where it comes from | What cares about it |
|---|---|---|
| **Physical** | Fists, blades, arrows, spikes, and Bleeding | Block stops incoming attacks |
| **Fire** | Flamethrower, Cinders, the Furnace, and Burning | Soaked prevents ignition |
| **Poison** | Poison | Nothing else yet |
| **True** | Torment | Protection doesn't reduce it |

- **Only show a type once something cares about it.** Physical is what you'd expect, so it's never mentioned.
- **No resistances or weaknesses.** Then you'd have to check every enemy before choosing a card, and a deck would be right or wrong before the fight began. **[Direction]**
- **No lightning, and no kinds of physical damage,** such as crushing or slashing. It's far too much to learn for what it adds. **[Decided]**


## When a hit gets through

**A hit that gets past your block can do something extra, and it's always said the same way:** "if an attack gets through, ...". Block it all, and nothing extra happens. **[Direction]**

Most of them only give you a condition you already know. [What monsters can do](rules.md#what-monsters-can-do) lists them.

## The three parts

| Part | What it is | Example |
|---|---|---|
| **Effect** | One thing that can happen | Burning: fire damage each turn. Pinned: can't move |
| **Aura** | A name, which effects it has, and what more of it does | Poison: damage each turn, and less healing |
| **Grant** | One source's part in someone's aura: how much, and how long it's for | Burning 2 for two turns from Flamethrower |

- **Whatever gives an aura says how much and how long.** So a Hammer fist gives Vulnerability 3 until the next hit, and Rain gives Vulnerability 2 for 2 turns, and they're one aura.
- **Many auras can share an effect.** Thorns could be part of something else one day, at whatever strength it likes.
- **Other things react to the effect, not the aura.** Water ends everything with the burning effect, including auras that haven't been thought of yet.
- **Some effects are only markers.** They do nothing themselves, and wait for something else to look for them, such as being soaked, which stops an enemy setting anyone on fire.

How to write them is in [Content in Lua](content.md#auras).

## How they work

- **Who:** you, or one enemy.
- **Every source is kept separately.** If two different cards both give someone Vulnerability, that's two grants.
- **What you see is the total, up to the aura's limit.** [Getting more of the same](#getting-more-of-the-same) says how it adds up.
- **Each part ends in its own way.** With Vulnerability 3 until the next hit, and 2 for the whole fight, the first hit does 5 more, and every one after that does 2 more. Two that both wait for a hit are used up by the same one.
- **When only some get used up,** the one that would have run out first goes first.
- **They end with the fight,** unless they say otherwise. See [Outside fights](#outside-fights).

### Keeping up another aura

**An aura can keep up a different one, for as long as someone has it.** Frenzied gives you Fierce that depends on how much your enemies are bleeding, and it's worked out again whenever that changes. What you see is one Fierce, and everything that looks for it works as usual.

### How they end

| Way | Example |
|---|---|
| Time runs out | Burning, after 3 turns |
| A hit, or your next attack, ends it | Vulnerability from a Hammer fist. Fierce from Patience |
| It does its job, which uses up a stack | Blinded, Aegis, and Stunned |
| Whoever gave it dies | Fierce, from the Drummer |
| Something cures it | Water, for Burning |
| What keeps it up stops | Fierce, from a [Rupture Axe](items.md), once nobody's bleeding |
| You rest | Vulnerability, from the Drowned Abbess |
| You go down a level | Full of breath, from [a challenge](board.md#challenges-direction) you kept to |
| The run ends | Exhausted, from too much Strain |

An aura that never ends any other way lasts the whole fight. **Only the last three outlast a fight,** and only on you.

### When things can react

These are the **moments** in an aura's own life. An effect or an aura can react to any of them.

| Moment | When | Good for |
|---|---|---|
| `before_applied` | Someone's about to get it. It can say no | Stability, which refuses to be Stunned |
| `on_applied` | They have it now, and didn't before | Something that happens once, straight away |
| `on_turn` | As each of your turns starts | Burning |
| `on_hurting` | An enemy that has it has just got an attack past your block | A bite that makes you bleed |
| `before_removed` | The last of it is about to go, but still counts | Refusing to go |
| `on_time_up` | The same, but only if its time has run out | A fuse going off |
| `after_removed` | It's gone | Leaving something else behind |
| `on_giver_died` | The same, but only if whoever was keeping it up has died | Losing heart when their leader dies |

**There are also moments in the fight itself,** such as breaking an attack, being missed, or killing someone. Most talents are an effect that reacts to one of those. [Content in Lua](content.md#moments) has the full list, and what can happen at each.

- **An aura can also stop something else that's about to happen,** such as an attack, a turn, or a push. [Content in Lua](content.md#stopping-something) lists what can be stopped.
- **If one effect says no, the whole aura doesn't happen.** So one that Stuns and burns can't burn someone who can't be Stunned.
- **More of the same isn't a new arrival.** `on_applied` only happens when someone goes from not having it to having it, and the last four only when the last source goes.
- **A fuse only goes off when its time runs out,** not if its carrier dies first. For any other reason it might have gone, a script can [ask why](content.md#moments).
- **An aura can refuse to go,** by giving itself again in `before_removed`.

### When things happen

1. **As your turn starts,** auras do whatever they do each turn. Enemies go first, so you win if the last one burns to death before you'd bleed to death. Block doesn't help.
2. **Then each one loses a turn of its time,** and ends if there's none left. An aura an enemy gives you counts the turn that's about to start.
3. **When a hit lands,** Aegis can stop it. If not, auras add to its damage, and then Protection takes some off. Then whatever lasts until the next hit ends, and Thorns answer.
4. **When an enemy dies,** its own auras go, [what its death does](content.md#enemies) happens, and so does anything it was keeping up on others.

**Damage from an aura isn't a hit.** Nothing blocks it, adds to it, or gets used up by it. Only Protection makes it less, and not if it's true damage.

### Forecasts

**The game shows exactly how hard a card would hit before you play it,** by trying it on a copy of the fight. This matters most for the card that fills the bar, because it happens twice. The first hit might use up an aura the second was counting on. Damage that comes later, such as burning, isn't in the number.

**The same copy shows if a card would [break](rules.md#clocks) what an enemy is doing.**

**It also shows how much health you'd lose by ending your turn now,** and warns you if that would kill you. This is worked out the same way, by ending the turn on a copy. So it counts your block, enemies that move instead of attacking, and any bleeding as your next turn starts.

**A card that would end your turn shows the same thing,** worked out by playing it on the copy. The copy has nothing left to draw, so it can't give away your next card. If you draw something that [catches you](rules.md#cards-from-a-trap), you could lose more than it said.

## The auras so far

All of these are **[Example]**, in `assets/content/`, each next to whatever gives it. **Most of what gives one is a [shared word](#the-shared-words).** These are where the newer ones come from:

| Aura | Where it comes from |
|---|---|
| Torment | The Stalker, if its pounce gets through |
| Immobilized | A movement restriction |
| Aegis | The Drowned Abbess, for everyone else |
| Alacrity | Steady Breath |
| Protection | Grit |
| Leech | Ghouls always have it |
| Thorns | Cinders always have it |

**The rest only come from one place, or you meet them one at a time:**

| Aura | What it does | Where it comes from |
|---|---|---|
| Exhausted | A fifth less maximum health, and a Worn Out card in your deck, for each stack | Finishing a fight with 5 Strain |
| Taunting | Hits on anyone behind it do 75% less damage, [unless it's Stunned](rules.md#taunting) | A Skeleton Warrior, always |
| Soaked | Nothing it does can set anyone on fire | Scenario setup |
| Fused | 12 damage when 2 turns are up | Timed damage in scenarios |
| Charged | Your strikes do more | Gathering storm, for each one that lands |
| Deflecting, Resounding, Stomping, Cleaving, Snagging | Something the first time each turn | A Buckler, Bell Charm, Iron Boots, Greatsword, or Hookblade. [Each copy has its own go](items.md#during-a-fight) |
| Kindled | Gain a Flamethrower at the start of each turn, for that turn only | A [Burning Gauntlet](items.md) |
| Barbed | Each blow of your attacks gives them Bleeding 1 | [Spiked Knuckles](items.md) |
| Frenzied | Keeps you Fierce, by 1 for every 4 Bleeding on your enemies | A [Rupture Axe](items.md) |
| Rupturing | Gain a Rupture at the start of each turn, for that turn only | A [Rupture Axe](items.md) |
| Rhythm | Start the next turn one Jab into One-two | Keep going |
| Weaving | Dodging an attack costs you 1 exertion at most | [Weave](rules.md#fleet-footwork) |
| Untouched | Your next attack happens twice | Untouchable, when someone you Blinded misses |

**[The board gives out more](#how-the-board-changes-a-fight-direction),** such as Heavy silence and Arriving tired. What a monster's level lets it do is [an aura too](rules.md#what-monsters-can-do).

### Talents [Direction]

**What a talent changes is an aura you have in every fight.** Either the effect reacts to something in the fight, or it adds to a number, or the rules look for it. They never look for the talent. So an item, a shrine, or [gear](character.md#gear-direction) could give you the same thing later, and nothing else would have to change.

**It's why trees mix.** Each effect bends one shared rule, and doesn't know which others you have.

## How the board changes a fight [Direction]

**Whatever happens on [the board](board.md) becomes an aura as the fight starts.** Combat never needs to know about floors, neighbours, or terrain. It only asks who has which aura, which is what auras were made for.

**[Example]**

| On the board | As the fight starts |
|---|---|
| It touches Thin air | You're all Slow |
| Skeletons at [level 2](board.md#monsters-direction) | They have Mending |
| A floor in [a boss's room](board.md#rooms-direction) doesn't have what it asks for | Everyone on the last floor has something that helps them, such as Fierce |
| There was no [gap](board.md#gaps-direction) before it | You're Arriving tired |
| It touches [a trap](board.md#traps-decided) | You have an aura that puts its cards in your deck, as Exhaustion does with Worn Out. It ends with the fight |

A new card then only has to say which aura it gives, in Lua, and the combat rules don't change. [Exact rules](rules.md#what-the-board-does-to-a-fight) lists every one.

## Outside fights

**[Direction]** Auras work the same way outside a fight, so the dungeon can ask about them too. **[Example]** Uses:

- **Illusions:** a card on the board shows what it really is, if you can see through them.
- **Locked doors and chests:** something you carry gives you an aura that opens that kind of lock. So could a spell.
- **Boons and curses:** a blessing or a curse that lasts for a level.

**What's built:** auras belong to you, not the fight. `run.Has("exposed")` gives the right answer during a fight, between fights, and after quitting and coming back. Keeping to [a challenge](board.md#challenges-direction) gives you one that lasts for the rest of the level.

**What isn't built:** nothing on the board looks for an aura yet, and what your [equipment](items.md) gives you only counts in a fight.

## What isn't an aura

Auras are for things that **come and go, and that something else might care about**. These stay in the rules, because the rules own them:

- **Exertion, block, and being winded.** Scripts can still read most of them. Exhaustion is an aura, because it's something you *are*, and other things may want to look for it.
- **What you've put in the line,** such as a trap or a totem. It belongs to a place, not a person.

**An adventurer's passive is an aura that never ends,** if it does something in a fight. Marta's is.

## Open questions

1. **Are the parts marked [Idea] right?** *Suggestion: play them before deciding. Watch how much Poison cuts healing, and whether Slow on you is worth noticing.*
2. **Does anything pile up too fast?** Bleeding, Fierce, and Vulnerability all add up now, and what the Abbess gives you stays until you rest. *Suggestion: if you can't answer it in time, make each stack smaller before changing how it stacks.*

## Left for later

- **Leech for you.** Try it on one talent first. Enemies don't block, so yours would nearly always work. It has to be small, or you'd never need to rest. **[Decided]**
- **Attacks that do true damage.** They'd take away one of [your answers](combat.md#answering-an-attack-direction), so they should be rare, slow, and easy to see coming. You could still dodge one **[Decided]**, break it, or Blind them. **[Idea]**
- **Stuns that you walk into.** An enemy could have its guard up, and Stun you if you hit it. You can see it coming, so it's your choice.
- **Auras on ranks or objects,** such as burning ground. Traps, strikes, and totems belong to a rank, but each is [only a card lying there](rules.md#cards-you-put-in-the-line) until it does something, so they don't need this.
- **Hidden auras.** So far you can see everything that affects a fight. If that changes, each grant needs to say who can see it.
- **Auras that weaken,** such as hitting for less. Protection makes a hit weaker for whoever takes it, but nothing makes someone's own hits weaker yet.
- **More moments and numbers,** such as reacting to gaining block, or a longer exertion bar. Each is a small change in the rules, so add them when something needs one.
