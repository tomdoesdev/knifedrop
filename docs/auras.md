# Auras

*Part of the [Knifedrop design](../DESIGN.md), which explains the status tags. This covers conditions, such as burning, and anything else that's true about you or an enemy for a while.*

**An aura is something that's true about someone for now.** Good and bad ones work the same way, like in World of Warcraft. That includes being on fire, but also things like seeing through illusions because of a gem you carry. **[Direction]**

**The rest of the game looks for what you have, never where you got it.** A card on the board that hides what it is asks "can they see through illusions?", not "are they carrying the gem?". Then a potion, a spell, or an adventurer's passive can give the same thing, and the card never needs to change.

## The three parts

| Part | What it is | Example |
|---|---|---|
| **Effect** | One thing that can happen | Burning: damage each turn. Screaming: makes noise |
| **Aura** | A name, how it ends, and which effects it has, each with a strength | Immolated: burning 2 and screaming 1, for 3 turns |
| **Grant** | One source's part in someone's aura | The Immolated that came from your Fireball |

- **Many auras can share an effect.** Burning and Immolated both burn, at whatever strength they like.
- **Other things react to the effect, not the aura.** Water puts out everything with the burning effect, including auras that haven't been thought of yet.
- **What an aura does is separate from how it ends.** "Loses its turn" can be used up after one turn, or last for three.
- **Some effects are only markers.** They do nothing themselves, and wait for something else to look for them, such as Soaked, which stops you catching fire.

How to write them is in [Content in Lua](content.md#auras).

## How they work

- **Who:** you, or one enemy.
- **Every source is kept separately.** If two different cards both knock someone off balance, that's two grants.
- **What you see is the total, up to the aura's limit.** Two grants of an aura with a limit of 1 show as 1.
- **Using one up can leave another.** With two sources of Off balance, the first hit uses one, and the enemy is still off balance for the second.
- **The same source again** adds to its own grant, up to the limit, and starts its time again.
- **When only some get used up,** the one that would have run out first goes first.
- **They end with the fight,** unless they say otherwise. See [Outside fights](#outside-fights).

### How they end

| Way | Example |
|---|---|
| Time runs out | Burning, after 3 turns |
| A hit, or losing a turn, uses it up | Off balance. Blinded |
| Whoever gave it dies | Inspired, from the Drummer |
| Something cures it | Water, for anything burning |
| You rest | Hexed, from the Drowned Abbess |
| You go down a level | Full of breath, from [a challenge](board.md#challenges-direction) you kept to |
| The run ends | Exhausted, from too much Strain |

An aura that never ends any other way lasts the whole fight. **Only the last three outlast a fight,** and only on you.

### When things can react

These are the **moments** in an aura's own life. An effect or an aura can react to any of them.

| Moment | When | Good for |
|---|---|---|
| `before_applied` | Someone's about to get it. It can say no | A soaked enemy can't be set on fire |
| `on_applied` | They have it now, and didn't before | Screaming. Water putting out a fire |
| `on_turn` | As each of your turns starts | Burning |
| `on_hurting` | An enemy that has it has just got an attack past your block | A bite that makes you bleed |
| `before_removed` | The last of it is about to go, but still counts | Refusing to go |
| `on_time_up` | The same, but only if its time has run out | A fuse going off |
| `after_removed` | It's gone | Leaving something else behind |
| `on_giver_died` | The same, but only if whoever was keeping it up has died | Losing heart when the Drummer dies |

**There are also moments in the fight itself,** such as breaking an attack, being missed, or killing someone. Most talents are an effect that reacts to one of those. [Content in Lua](content.md#moments) has the full list, and what can happen at each.

- **If one effect says no, the whole aura doesn't happen.** A soaked enemy doesn't burn or scream.
- **More of the same isn't a new arrival.** `on_applied` only happens when someone goes from not having it to having it, and the last four only when the last source goes.
- **A fuse only goes off when its time runs out,** not if its carrier dies first. For any other reason it might have gone, a script can [ask why](content.md#moments).
- **An aura can refuse to go,** by giving itself again in `before_removed`.

### When things happen

1. **As your turn starts,** auras do whatever they do each turn. Enemies go first, so you win if the last one burns to death before you'd bleed to death. Block doesn't help.
2. **Then each one loses a turn of its time,** and ends if there's none left. An aura an enemy gives you counts the turn that's about to start.
3. **When a hit lands,** auras change its damage. Then any that are used up by a hit lose one stack.
4. **When an enemy dies,** its own auras go, and so does anything it was keeping up on others.

**Damage from an aura isn't a hit.** Nothing blocks it, adds to it, or gets used up by it.

### Forecasts

**The game shows exactly how hard a card would hit before you play it,** by trying it on a copy of the fight. This matters most for the card that fills the bar, because it happens twice. The first hit might use up an aura the second was counting on. Damage that comes later, such as burning, isn't in the number.

**The same copy shows if a card would [break](rules.md#clocks) what an enemy is doing.**

**It also shows how much health you'd lose by ending your turn now,** and warns you if that would kill you. This is worked out the same way, by ending the turn on a copy. So it counts your block, enemies that move instead of attacking, and any bleeding as your next turn starts.

**A card that would end your turn shows the same thing,** worked out by playing it on the copy. The copy has nothing left to draw, so it can't give away your next card. If you draw something that [catches you](rules.md#cards-from-a-trap), you could lose more than it said.

## The auras so far

All of these are **[Example]**, in `assets/content/auras.lua` and `assets/content/effects.lua`.

| Aura | What it does | Where it comes from | What it shows |
|---|---|---|---|
| Blinded, or Dazed | Its [clock](rules.md#clocks) stops for a turn | Flash Powder, or the Striker's Dazing Headbutt | Something the rules look for |
| Immolated | Burning, and screams once for 1 threat | Scroll of Fireball | Two effects at once |
| Off balance | The next hit does 3 more | A Hammer fist, a Trapdoor, a Loose Board that catches you, and several cards in their [super effective range](rules.md#super-effective-range) | Something you set up, then use |
| Exhausted | A fifth less maximum health, and a Worn Out card in your deck, for each stack | Finishing a fight with 5 Strain | Something that never goes away |
| Bleeding | Loses 2 health a turn, for 2 turns | The Cutthroat, and a Throwing Knife on the board | Block it all, and it never starts |

**These come from items you find, or from enemies:**

| Aura | What it does | Where it comes from | What it shows |
|---|---|---|---|
| Inspired | Hits for 2 more, then off balance if the Drummer dies | The Drummer, while it lives | Who should you kill first? |
| Mended | Heals 3 a turn, for 2 turns | A Skeleton Mage, for everyone else | Someone at the back who's worth getting to |
| Taunting | Hits on anyone behind it do 75% less damage | A Skeleton Warrior, always | Something that protects others for as long as it's there |
| Soaked | Puts out fire, and can't burn, for 2 turns | A flask of water | Auras that affect each other |
| Fused | 12 damage when 2 turns are up | A fused bomb | Something that happens at the end |
| Hexed | You take 1 more from each hit, until you rest | The Drowned Abbess, and the Gravedigger | Something you carry into the next fight |

**These come from [talents](talents.md):**

| Aura | What it does | Where it comes from | What it shows |
|---|---|---|---|
| Drenched | Soaked, and takes 2 more from each hit, for 2 turns | Rain | An old effect in a new mix |
| Poised | Your next attack does more | Patience, for each card you leave unplayed | Something your next attack uses up |
| Charged | Your strikes do more | Gathering storm, for each one that lands | Something that builds up over a fight |
| Necrosis | Take 1 damage per stack at the start of the player's next turn, up to 12 | Monk and Wither | Counts individual blows |
| Rhythm | Start the next turn one Jab into One-two | Keep going | Carries progress across turns |
| Off target | Its attack misses you this turn | [Slip](rules.md#slipping-an-attack) | Something you do to one enemy, and only for now |
| Weaving | Dodging an attack costs you 1 exertion at most | [Weave](rules.md#fleet-footwork) | Something that only helps if you already dodge |
| Untouched | Your next attack happens twice | Untouchable, when a slipped attack misses | A reward for defending well |

**[The board gives out more](#how-the-board-changes-a-fight-direction),** such as Thin air, Greedy, and Arriving tired. What a monster's level lets it do is [an aura too](rules.md#what-monsters-can-do).

### Talents [Direction]

**What a talent changes is an aura you have in every fight.** Either the effect reacts to something in the fight, or it adds to a number, or the rules look for it. They never look for the talent. So an item, a shrine, or [gear](character.md#gear-direction) could give you the same thing later, and nothing else would have to change.

**It's why trees mix.** Each effect bends one shared rule, and doesn't know which others you have.

## How the board changes a fight [Direction]

**Whatever happens on [the board](board.md) becomes an aura as the fight starts.** Combat never needs to know about floors, neighbours, or terrain. It only asks who has which aura, which is what auras were made for.

**[Example]**

| On the board | As the fight starts |
|---|---|
| It touches Thin air | You recover less exertion, and their slow attacks take longer |
| Skeletons at [level 2](board.md#monsters-direction) | They're Knitting, and heal each turn |
| A floor in [a boss's room](board.md#rooms-direction) doesn't have what it asks for | Everyone on the last floor has something that helps them, such as being Dug in |
| There was no [gap](board.md#gaps-direction) before it | You're Arriving tired |
| It touches [a trap](board.md#traps-decided) | You have an aura that puts its cards in your deck, as Exhaustion does with Worn Out. It ends with the fight |

A new card then only has to say which aura it gives, in Lua, and the combat rules don't change. [Exact rules](rules.md#what-the-board-does-to-a-fight) lists every one.

## Outside fights

**[Direction]** Auras work the same way outside a fight, so the dungeon can ask about them too. **[Example]** Uses:

- **Illusions:** a card on the board shows what it really is, if you can see through them.
- **Locked doors and chests:** something you carry gives you an aura that opens that kind of lock. So could a spell.
- **Boons and curses:** a blessing or a curse that lasts for a level.

**What's built:** auras belong to you, not the fight. `run.Has("exposed")` gives the right answer during a fight, between fights, and after quitting and coming back. Keeping to [a challenge](board.md#challenges-direction) gives you one that lasts for the rest of the level.

**What isn't built:** nothing on the board looks for an aura yet, and carrying something doesn't give you one.

## What isn't an aura

Auras are for things that **come and go, and that something else might care about**. These stay in the rules, because the rules own them:

- **Exertion, block, and being winded.** Scripts can still read most of them. Exhaustion is an aura, because it's something you *are*, and other things may want to look for it.
- **What you've put in the line,** such as a trap or a totem. It belongs to a place, not a person.

An adventurer's passive could become an aura that never ends. It isn't one yet, because nothing needs to look for one.

## Open questions

1. **Should anything remove your own auras?** *Suggestion: a bandage could stop bleeding, as well as healing you. The cure is built, so it's only a question of whether you want it.*
2. **How much should fire and water meet?** Soaked works, but you only get it from a flask you might find, and only a Scroll of Fireball sets anyone alight. *Suggestion: leave it, unless we add terrain for either.*
3. **Should carrying something be enough,** or should some things need a slot? *Suggestion: only something you're wearing. Items in your hand or on your belt are there to be used.*

## Left for later

- **Auras on ranks or objects,** such as burning ground. Traps, strikes, and totems belong to a rank, but each is [only a card lying there](rules.md#cards-you-put-in-the-line) until it does something, so they don't need this.
- **Hidden auras.** So far you can see everything that affects a fight. If that changes, each grant needs to say who can see it.
- **Auras that weaken,** such as hitting for less. Every number only adds for now.
- **More moments and numbers,** such as reacting to gaining block, or a longer exertion bar. Each is a small change in the rules, so add them when something needs one.
