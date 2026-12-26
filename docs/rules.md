# Exact rules

*Part of the [Knifedrop design](../DESIGN.md). The other documents say what we want, and why. This one says exactly what the prototype does, with every number, and where to find it in the code.*

**Everything here is a prototype choice, not a design decision.** All the content and numbers are **[Example]**s. If a rule feels wrong when you play it, change it.

[The plan](plan.md) says what isn't built, what's only half built, and what to look for when you play.

## Setup

The project uses **mise** for its tools and tasks. They're in `mise.toml`, and `mise tasks` lists them. To start, run `mise trust`, `mise install`, `mise run hooks`, and `mise run game`. [Tech](tech.md#checking-the-code) explains the hooks.

| Folder | What's in it |
|---|---|
| `sim/` | All the rules. Imports nothing about screens or input |
| `headless/`, `cmd/headless/` | Plays runs and fights from files, and checks how they went. See "Headless first" in [Tech](tech.md) |
| `session/` | A run someone is playing. It records and saves it, and finds the files in `assets/` |
| `scenarios/` | The runs and fights we use as tests |
| `player/` | What the player can see and do. Every client starts from it |
| `cmd/play/` | The whole game in the terminal (`mise run play`) |
| `cmd/game/` | [The real game](look/building.md), with art and animation (`mise run game`) |
| `look/` | Colours, puppets, poses, and clips for the real game. It reads them, and never draws anything |

The main dependencies are gopher-lua, which runs the [content](content.md), and [Ebitengine](tech.md#the-engine-direction), which draws the real game.

### Where the rules are

Everything in `sim/` is one package, because cards change fights and fights look up cards. The files split it up:

| To change | Look in |
|---|---|
| Everything you can tell the game to do | `command.go` |
| What happens in a turn, and in what order | `fight.go` |
| Playing and clearing cards, costs, and overexerting | `playing.go` |
| [Locked pips](#exertion), and getting your breath back | `pips.go` |
| [Chains](#chains) | `chains.go` |
| [Which cards stand out](#cards-worth-playing-now) | `player/timely.go`, because it's only about what you're told |
| [Fleet Footwork](#fleet-footwork), and [Pocket Sand and Sidestep](#pocket-sand-and-sidestep) | `dodging.go` |
| What cards can do to a fight, such as damage, block, and pushing | `actions.go`, and `use.go` for cards without a script |
| [Types of damage](auras.md#types-of-damage), and the boons that soften or answer a hit | `damage.go` |
| The deeds that cards, talents, auras, and enemies' moves are made of | `deeds.go` |
| The moments that they happen at | `moments.go` |
| Where enemies stand, and how they move | `ranks.go` |
| [Super effective range](#super-effective-range), and [taunting](#taunting) | `super.go` |
| Enemies and their turns | `enemies.go`, `enemy_turns.go` |
| [Cards from a trap](#cards-from-a-trap) | `traps.go` |
| [Anything you put in the line](#cards-you-put-in-the-line): traps, strikes, and totems | `placed.go` |
| Clocks, and breaking and delaying what's on them | `clocks.go` |
| Auras: what they are, and who has them | `auras.go`, `grants.go` |
| Items | `items.go` |
| Your belt, on the board and in a fight | `belt.go` |
| Cards that let you choose, such as Well Rested | `choosing.go` |
| What's in your deck, and what put it there | `deck.go` |
| Finding and taking cards from any pile | `piles.go` |
| [Remembering](#remembering): memories, trees, and what a talent gives you | `talents.go` |
| What a talent does to the rules of a fight, if it does more than react to something | `talent_rules.go` |
| You, between fights | `person.go` |
| Adventurers, their passives, and their abilities | `adventurers.go` |
| The run: starting and ending fights, and saving | `run.go`, `save.go` |
| [The board](#the-board): its cards, rounds, resting, and threat | `delve_cards.go`, `delve.go` |
| [Your hand and the deck](#your-hand-and-the-deck), and finding items | `delve_deal.go` |
| [The map](#the-map): drawing it, taking paths, and what each stop does | `delve_map.go` |
| Placing, stacking, and merging cards | `delve_place.go` |
| Putting the board back how it started | `delve_reset.go` |
| Walking the board | `delve_walk.go`, and `delver.go` for who does it |
| What a card on the board can do to you, to its neighbours, or to who you fight | `delve_deeds.go` |
| Who fights together, which auras everyone starts with, and the preview | `delve_row.go` |
| [Danger](#danger-and-what-it-pays), and what prizes pay | `delve_danger.go` |
| [Events](#events) you can gamble on, or give a card to | `delve_events.go` |
| [Challenges](#terrain), and what a fight remembers for them | `delve_challenges.go` |
| [Unknown memories](#unknown-memories), and experience | `delve_unknown.go` |
| [What each floor asks for](#what-each-floor-asks-for), and what comes of it | `delve_rooms.go` |
| The shape of the board, what touches what, and the dungeon's own monsters | `delve_board.go` |
| What you could do now, what a card would do before you play it, and what ending your turn would cost | `legal.go`, `forecast.go` |
| [The combat log](#the-combat-log): which half each thing goes in, and what caused it | `log.go` |
| What the player reads | `wording.go`, `delve_text.go`, and the names and text in `assets/content/` |
| What everything looks like [in signs](look/building.md#symbols-from-code-decided) | `signs.go`, `plan_signs.go` for enemies' plans, and `delve_signs.go` for the board |
| Lists of everything there is, for tests and for the page of symbols | `every.go` |
| How the Lua files are read | `content.go` and `content_fields.go`, then `content_deeds.go`, `content_cards.go`, `content_talents.go`, `content_traps.go`, `content_auras.go`, `content_people.go`, `content_delve.go`, and `content_delve_deeds.go` |
| What a script can see and do | `scripts_game.go` in a fight, `scripts_row.go` on the board, and `scripts.go` for how they run |

**The board never sees a fight.** A `delver` is you on the board. It says who you've met, and the run starts the fight, then says how it went when you've won. The preview of what's ahead uses the same `delver` on a copy, and counts every fight as won, so it can't disagree with the real rules.

## How the code fits together

The client sends a **command**. The simulation checks it, applies it, and returns a list of **events**. The client only shows what happened.

`Command` is in `sim/command.go`, and `Event` is in `sim/event.go`. A command that isn't allowed returns an error and changes nothing.

**Rules for the code**

- **A thing isn't its definition.** Piles hold particular cards, each with a number, and the definitions live in one table. So the state is plain data that's easy to print, compare, and save, and one card can change without changing every card like it.
- **You exist outside the fight.** `Person` is your health, threat, talents, memories, experience, keepsakes, lasting auras, and your cards, along with any that stay in your deck, such as Strain. A fight borrows those cards and gets items from your belt, and gives back what's left if you win.
- **All randomness comes from one seeded source per fight:** `rand.New(rand.NewPCG(seed, 0))` from `math/rand/v2`. Never use the global random functions, and never let the order of a Go map affect the rules.
- **Each fight's seed comes from the run's seed and the fight's number,** so a fight is the same however the last one went.
- **Cards, talents, items, adventurers, and enemies are Lua files,** covered in [Content in Lua](content.md). They only change the fight through a few helpers, such as `damage`, `gainBlock`, `push`, and `drag`.
- **Every run you play is recorded in a file** the headless runner can read, so any bug or great moment can be replayed or turned into a test.
- **Sort a pile before shuffling it,** so the result depends on which cards are in it, not their order. Otherwise, playing one of two identical cards would change later draws.

## In a fight

### A round

**Start of your turn**

1. Block goes to 0. Then, from the second round on, [strikes land and totems act](#cards-you-put-in-the-line).
2. If every pip is [locked](#exertion), this is a **winded turn**. You draw nothing.
3. Otherwise, the bar goes down by your adventurer's recovery, plus 1 for each of your own cards that you left unplayed last turn. Those are the ones from [your talents](#remembering) and your bare hands, and not [bonus cards](#bonus-cards) or anything that gets in your way. It never goes below 0. Then some [locked pips](#exertion) come back. Skip this in the first round.
4. Draw 5 cards in the first round, and 2 in every round after that. If the draw pile runs out, shuffle the discard pile into it.
5. **If you're now holding more than 5, choose which to discard,** until you have 5. [Bonus cards](#bonus-cards) don't count. You can't do anything else first. They have to be cards you could play, so negative cards and bad ones from a trap stay. You never have to discard your last two of those, even if that leaves you with more than 5.

**Your turn**

- **Normal turn:** play cards and clear negative cards as often as you like, plus one quick action.
- **Winded turn:** one quick action, then end your turn. So your belt still works. You keep your hand, but it does nothing for Patience.
- **You can go over 5 during your turn,** such as by finding cards with Well Rested. You only have to discard as a turn starts.

**End of your turn:** you keep your hand, apart from any [Strain](#exertion) and whatever a [chain](#chains) earned you.

**Enemies act** one at a time, from the front to the back. Acting moves an enemy's clock on by a turn, and if it runs out, what they were doing lands. Then they start their next move, and you see it straight away.

### Clocks

[Timers](combat.md#timers-direction) explains why. These are the exact rules:

- **Each move takes from 1 to 4 turns.** One that takes 1 lands as you end your turn. You see how long is left, how hard it will hit, and what it takes to break it.
- **Breaking:** once hits have done enough damage since the move started, it's lost. The enemy is left **reeling** for the rest of that turn, and starts its next move as your turn ends. More hits while it's reeling don't count towards anything. Damage from an aura, such as burning, never counts.
- **Each break makes the next one harder,** for that enemy, in that fight. It takes half as much again each time, so a 30 takes 45, then 60. Otherwise, an enemy who's alone and only has slow attacks would never get a turn.
- **Only a move that takes 2 turns or more can be broken,** unless you have [Toe to toe](#remembering). Delaying a quick one doesn't change that. It doesn't have to be an attack.
- **Delaying** adds a turn, and half the move's usual damage. A second delay adds the same again. Whatever you've already done towards breaking it still counts. The enemy's next move is back to normal.
- **A card that hits and delays does it in that order,** so if the hit breaks the move, there's nothing left to delay.
- **A clock stops, with no debt,** on a turn the enemy spends getting into place, waiting past rank 6, or losing to being Stunned. That's one turn for each time it's been stunned, even by the same card.
- **The next 4 turns each show their total damage.** This turn's is only what would get through to you, after your block, anything you'd [dodge](#fleet-footwork), and anything that misses. So if nothing would touch you, it's 0. If it would kill you, it still counts every attack. The turns after are in full, because block fades. It only counts moves that have started, so an enemy whose attack lands this turn adds nothing to the turns after.

### Exertion

- The bar has 10 pips, and starts each fight empty. After each card, check whether every pip that isn't locked is full. A card that costs nothing never overexerts you.
- If they are: the card **happens twice**, a Strain goes in your discard pile, 3 pips lock, and the turn ends.
- **The pips that lock are 3 of the full ones.** So from an unlocked bar, you're left with 7 full and 3 locked. It doesn't matter how far over you went.
- **A locked pip can't be used for anything,** so you overexert sooner, and have less to [dodge](#fleet-footwork) with. It isn't a full pip either, so it doesn't count for Worked up or Marta's passive. Lowering your exertion doesn't unlock it.
- **They come back as each turn starts:** 1 the first time, then 2, then 3, and so on. Overexerting again goes back to 1.
- **If you lock the last one, your next turn is a winded turn.** The turn after that starts with nothing locked and an empty bar.
- **If that card kills an enemy, nothing locks.** Those 3 pips are empty instead. You still get the Strain, the turn still ends, and anyone left still acts.
- The second time follows the enemy it was aimed at, even if the first one moved them. If they're dead, a sweep can still hit the ranks beside them. It's still one card, so it costs exertion once and is only loud once.
- **This still counts if the card wins the fight.** You keep the Strain.
- **You hold a Strain for one turn.** It counts towards the 5 you can hold, and you can't choose to discard it. As your turn ends, however it ends, every Strain in your hand goes in your discard pile. Then you can draw it again after a shuffle. A winded turn counts too.
- **Nothing clears a Strain in a fight.** Bad habits can throw it, but it only goes to your discard pile.
- **After a win, each Strain in your hand, draw pile, or discard pile stays in your deck** for the next fight.
- **Win with 5 Strain or more, and 5 of them turn into a stack of Exhausted.** Any others stay, and 10 make two stacks. On the board, it happens as soon as you have 5. Each stack takes 20% (10) off your maximum health, and puts a Worn Out in your deck in every fight. It lasts for the whole run. If your health is above the new maximum, it drops to match.
- **The fifth Exhaustion kills you,** even if you won the fight.

### Ranks

**Enemies stand in a line of six ranks,** with rank 1 closest to you. The numbers are all placeholders.

- **Some enemies have to be at the front, and some at the back.** Up close, only ranks 1 and 2 can hit you. Skeleton Archers, Skeleton Mages, and Goblin Slingers have to be in rank 5 or 6 to do anything. The rest can do what they do from [anywhere](#enemies).
- **Anyone who's out of place moves,** which takes their whole turn. They take the free rank closest to the end of the line they want, going past anyone in the way. If they can't get all the way, they still get as close as they can. So killing or pushing someone at the front buys you time, and so does dragging someone from the back.
- **If there's no free rank that's any closer, they wait.** But an enemy heading back changes places with the furthest one who's heading forward, if there is one, or they'd block each other forever. That takes both their turns. It doesn't happen if the other one couldn't have moved by itself, such as when it's Immobilized or Stunned.
- **They start a fight in place.** Whoever needs the front is there first, and whoever needs the back fills it from rank 6. Anyone else stands behind the ones at the front.
- **You can aim at anyone in the line,** with any card or item, and it costs the same.
- **A sweep** hits your target and the ranks either side.
- **Push** moves an enemy back two ranks. **Drag** moves it to rank 1. If someone's already there, the two swap. Nobody can be pushed past the last rank, but they still take the damage.
- **Slipping away** puts an enemy behind everyone else, or as far back as there's room.
- **If you move an enemy to a rank its attack can't be used from,** its [clock](#clocks) stops until it's back in place.
- **Anyone past rank 6 waits.** They can't act, and you can't aim at them. They join at the back when there's room. A fight can have nine enemies in all.
- **The Keeper never waits.** If he'd be too far back, he takes rank 6.

### Super effective range

[Combat](combat.md#super-effective-range-decided) explains why. These cards do something extra to an enemy in the right ranks. The numbers are all **[Example]**s:

| Card | Ranks | What else it does there |
|---|---|---|
| Punch | 1 and 2 | 2 block |
| Lunge | 3 and 4 | Vulnerability 3 until the next hit |
| Jab | 1 and 2 | Draw a [bonus card](#bonus-cards) |
| Haymaker | 1 and 2 | Vulnerability 3 until the next hit |
| Hammer fist | 1 and 2 | Draw a card |
| Throw | 1 and 2 | Vulnerability 3 until the next hit |
| Haul | 4 to 6 | Vulnerability 3 until the next hit |
| Shoulder Barge | 1 and 2 | 3 block |

- **Empty ranks count.** If the only enemy is in rank 3, a Jab gets nothing extra.
- **It goes by where they were as the card was played,** and happens after everything else the card does. So a Throw from rank 1 still gives them Vulnerability, once they've landed.
- **If the card happens twice,** each time goes by where they are by then.
- **Only the one you aim at has to be in range,** if the card hits more than one.

### Taunting

[Combat](combat.md#taunting-direction) explains why. For now, only Skeleton Warriors taunt you. **Hits on anyone behind one do 75% less damage,** rounded up, so a hit always does at least 1.

- **Behind means in a rank further back.** That includes another Skeleton Warrior.
- **Two in front are no better than one.**
- **It's worked out last,** after everything that adds to the hit. So less counts towards [breaking](#clocks) an attack too, and the Striker's rule adds nothing.
- **It's the same for every hit,** whether it's from a card, an item, a trap, or something in the line. Damage from [an aura](auras.md) isn't a hit, so that does as much as usual.

### Quick actions and your belt

[Your belt](items.md#your-belt-direction) explains why there's only one, and how it works on the board.

- **One quick action a turn:** use something from your belt, or use your active ability.
- **When a fight starts, everything on your belt that works in a fight is ready to use.** A few tools are only for the board, such as a Lure, and stay on your belt.
- Using one costs no exertion, and adds no threat.
- **Used up is gone,** on the board and in fights. An item with several uses goes back to its slot with whatever it has left, and shares those uses between the two.
- **You can't refill it in a fight.** Put tools on it from your hand while you set out the board.

### Well Rested

- You get one the first time you rest at [each camp](#the-map). It costs no exertion, and you choose one thing: find 2 cards in your draw pile, or heal 8.
- If your draw pile has only one card, you find that one. If it's empty, you can't choose to find.
- **Playing one uses it up for good.** If you don't, it stays in your hand like any other card, and in your deck between fights.
- It doesn't count as one of your own cards, for getting your breath back.

## Starting content

You start with 50 health.

### Adventurers

| | First tree | Recovery | Passive | Active ability, once per fight | Belt slots |
|---|---|---|---|---|---|
| **Marta** | Brawler | 1 | Attacks do 1 more damage for every 4 full pips, counted before paying for the card | Lower your exertion by 4 | 3 |
| **Pip** | Shaman | 2 | Five belt slots instead of three | Until the turn ends, using the belt doesn't need the quick action | 5 |

Everyone's belt starts empty.

Pip's ability uses the quick action itself, so it's only worth it for a turn when you want at least two things from the belt.

### Bare hands

Everyone starts with the same 11 cards, and keeps them for the whole run, unless [their keystone](#remembering) swaps some. They're all **[Example]**s:

| Card | Cost | What it does |
|---|---|---|
| 3 Punch | 2 | 6 damage |
| Roundhouse | 4 | 7 damage, sweeps |
| Headbutt | 1 | 3 damage, 3 block, and [delays](#clocks) |
| Lunge | 2 | 5 damage |
| Feint | 1 | [Delays](#clocks) |
| 2 Brace | 1 | 4 block |
| Guard | 2 | 7 block |
| Hunker | 3 | 11 block |

Some of these, and of the cards below, do more in their [super effective range](#super-effective-range).

### Remembering

[Talents](talents.md) explains why, and [lists what's in each tree](talents.md#the-first-two-trees-example). This is what the prototype decides. The numbers are all **[Example]**s:

- **You choose a keystone before you go anywhere.** It's free. You can't take a path or walk until you have.
- **A major costs 3 memories and a minor costs 1.** You start with none, and have room for 3 of each. Nothing can be swapped out.
- **Your keystone offers two or three majors.** Each pick decides your next choices. Minors can be taken at any time.
- **They come from [experience](#danger-and-what-it-pays),** and nothing else.
- **Opening another tree takes a keepsake,** and no memories. You choose one of its keystones too, whenever you like, but before you can take anything else from it. That one only adds its cards. It has no rule, and swaps nothing. Its majors and minors use the same room as your own.
- **You might find a keepsake** at the end of a round (10%). You stop finding them once you have enough to open every tree.
- **You can spend both whenever you aren't in a fight.** You can look through both trees at any time, and see what each major leads to.
- **Talents can add cards, remove them, or trade them.** A major's automatic changes affect cards from its keystone. When a talent offers a choice, pick one permanent card to give up for the new one. You can cancel before paying. Temporary cards, Strains and copies of the incoming card are ineligible.
- **Every Shaman major but Chain brings another Totem or Lightning.** Otherwise, you could take one that does nothing for the cards you chose before it.

**What the Brawler's keystones do**

| Keystone | Exactly |
|---|---|
| **Striker** | [Fleet Footwork](#fleet-footwork). Each blow counts for 2 more towards [breaking](#clocks) an attack. Punches become Jab (cost 2, 4 damage, and draw a [bonus card](#bonus-cards) in ranks 1 and 2), Braces become [Pocket Sand](#pocket-sand-and-sidestep) (cost 1), Guard becomes [Sidestep](#pocket-sand-and-sidestep) (cost 1), and Feint becomes Fake Out (cost 1, and draw a [bonus card](#bonus-cards), which costs 1 less if it's an attack). Headbutt becomes Dazing Headbutt (cost 2, 3 damage, and stunned, so its [clock](#clocks) stops for a turn). Roundhouse becomes [Weave](#fleet-footwork) (cost 1), and Lunge becomes Breather (free, lower your exertion by 4, and your turn ends). Hunker is gone, so none of the cards you woke up with are left. Adds 2 Flurry of Blows (cost 2, 1 damage, [3 times](#several-blows)), a Push Kick (cost 1, 2 damage, and [push](#ranks)), and [a chain](#chains) |
| **Heavy hands** | 2 Haymaker (cost 4, 13 damage, loud), Hammer fist (cost 3, 7 damage, and Vulnerability 3 until the next hit). No rule yet |
| **Grappler** | 2 Throw (cost 2, 4 damage and push), Shove (cost 2, 3 damage, push, and 3 block), Haul (cost 1, 2 damage and drag). No rule yet |

**What the Brawler's majors do.** [The Striker's paths](talents.md#the-striker) say which leads where. The other two keystones start with Worked up, Second wind, or Patience. Then it's Bad habits, All in, or Pain is fuel, and last, Tireless, Avalanche, or Titan:

| Major | Exactly |
|---|---|
| **Worked up** | Attacks do 1 more damage for every 2 full pips, counted before paying for the card |
| **Second wind** | Breaking an attack lowers your exertion by 4 |
| **Boxer** | Both Flurries become Jabs. The first [chain](#chains) you finish each turn also draws one card |
| **Monk** | All three Jabs become Flurries. Each direct blow adds [Poison](#several-blows) 1 |
| **Wither** | Lose Push Kick. Each direct blow adds 1 more Poison |
| **Patience** | Each of your own cards you leave unplayed gives you Fierce 2 until your next attack. It adds up until then |
| **Toe to toe** | Replace one card of your choice with Dazing Headbutt. You can break a quick attack, by doing as much damage as it would do to you |
| **Never still** | Add one Pocket Sand. You can [throw it](#pocket-sand-and-sidestep) at a slow attack before it's about to land, but that only delays it |
| **Keep going** | Lose Breather. Playing Uppercut gives you Rhythm, so next turn starts one Jab into One-two |
| **Bad habits** | You can play cards such as Strain and Daze as attacks, for 1 exertion and 7 damage, at anyone. They go to your discard pile, so they stay in your deck |
| **All in** | When you overexert on an attack, the second time happens to everyone in the line |
| **Pain is fuel** | Whenever a hit hurts you, lower your exertion by 2 |
| **Knockout** | Breaking an attack does as much damage to them as it would have done to you. That includes whatever delaying added |
| **Untouchable** | When an attack misses you because you Blinded them, your next attack happens twice. Overexertion still caps it at twice |
| **Who's next?** | Replace one card of your choice with Hammer fist. Your first kill each turn lowers your exertion by 2 |
| **Tireless** | Overexerting doesn't [lock any pips](#exertion). They're empty instead, as if you'd killed someone. You still get the Strain |
| **Avalanche** | Each attack costs 1 less for every one you've already played this turn. One that draws a card always costs at least 1, or a turn might never end |
| **Titan** | Whoever you attack is pushed back, and everyone behind them takes 5 damage |

**What the Brawler's minors do**

| Minor | Exactly |
|---|---|
| **Warmed up** | You start each fight with 4 exertion, and draw one more card |
| **Grudge** | If an attack lands before you break it, the damage you'd done counts towards breaking their next one |
| **Stubborn** | The first attack to hurt you each turn draws you a card |
| **Shake it off** | Clearing a negative card draws you a card |
| **Openings** | The first time each turn that you break an attack, or one misses you, draw a card |
| **Follow through** | When one of your blows kills someone, up to 3 damage left over hits the next enemy behind them. Once per blow |
| **Pile-up** | Pushing one enemy into another does 3 damage to both |
| **Cover up** | Overexerting gives you 6 block |

**If you'd draw one of these while enemies are acting, you get it as your next turn starts.**

**What the Shaman's talents do.** The first three are its keystones, and none has a rule yet. All of them offer Chain, Shifting ground, and Gathering storm, then the next three, then the last three. It has no minors

| Talent | Exactly |
|---|---|
| **Lightning** | 3 Lightning (cost 2): 10 damage to a rank next turn |
| **Totem** | 2 Totem (cost 2): stands in an empty rank, and does 3 damage a turn to the ranks either side |
| **Rain** | 2 Rain (cost 1): heal 3, and drench everyone for 2 turns. They can't burn, and take 2 more from each hit |
| **Chain** | Half of what you do to one enemy reaches the ones beside them |
| **Shifting ground** | Use your quick action to move anything you've put in the line |
| **Gathering storm** | Each strike that lands makes later ones in that fight do 3 more damage |
| **Rooted** | A Totem that's still standing when you win takes the next empty place on the board. Monsters beside it start the fight taking 2 more from each hit, and you still arrive [rested](#gaps), because it only ever takes a gap |
| **Grounded** | Enemies can't step into a rank where you've put something. You can still throw them there |
| **Eye of the storm** | Take in a Lightning yourself instead of calling it down. It costs nothing, and lowers your exertion by up to 5 |
| **Endless storm** | Anything still in the line when you win is there when the next fight starts, except traps |
| **Circle** | When one thing you've put in the line acts, the others act too, even a Lightning that isn't due yet |
| **Thunderhead** | Lightning lands straight away |

### Bonus cards

Some cards come to you in the middle of a fight, on top of what you'd usually hold. They're marked as **bonus cards**. For now, that's the Pocket Sand you get for losing [Fleet Footwork](#fleet-footwork), what you earn from [a chain](#chains), and what a Jab or a Fake Out draws.

- **They don't count towards the 5 you can hold,** so being given one never makes you discard something.
- **They don't count as cards you left unplayed.** So holding one gets you no breath.
- **You can't discard them,** whether that's because your hand is too full or to clear something.
- **One you're handed is gone when the fight ends,** if not before.
- **One you draw this way is your own,** from your deck. It's only a bonus card until you play it, and it's still in your deck for the next fight.
- **An attack from a Fake Out costs 1 less until you play it,** even on a later turn. An attack that draws a card still costs at least 1.
- **Something that only gets in your way is never a bonus card,** however you draw it. A Strain still takes up room.

### Chains

[Chains](combat.md#chains-direction) explains why. There's one so far:

| Chain | Play these in order | You earn |
|---|---|---|
| **One-two** | Jab, Jab, consecutively | Uppercut (free, 10 damage, ends your turn) |

- **Playing a different card interrupts the pair.** You can use your belt or ability in between. Finishing the pair resets it.
- **Keep going** lets you start the next turn with one Jab already counted after playing Uppercut. Open with a Jab to earn another Uppercut.
- **What you earn is an attack like any other,** so whatever helps your attacks helps it. It's never in your deck.
- **It's a [bonus card](#bonus-cards),** and it's gone when your turn ends, or if you clear a Fumble.
- **Overexerting ends your turn,** so finishing a chain that way earns you nothing.

**Clearing a Fumble** takes one attack from your hand, of your choice, and no exertion. Playing it as an attack with Bad habits interrupts a consecutive pair but leaves earned rewards in hand.

### Cards worth playing now

**A card stands out when something that's true right now makes this the moment for it.** In the game, it rises out of your hand with a glowing border that shimmers. The terminal says so in words. It's one of these:

- **The next card in a [chain](#chains) you've started,** such as another Jab after a Jab.
- **What a chain earned you,** because it's gone when your turn ends.
- **Anything that would get you [fleet-footed](#fleet-footwork) again,** such as Pocket Sand while you're flat-footed. It has to be able to right now, so there has to be someone you can throw it at.

**It never is if playing it would [overexert](#exertion) you, or kill you.** Overexerting ends your turn, so you'd lose what the chain earns. It's only ever a hint, and changes nothing about the card.

### Fleet Footwork

A Striker starts every fight **fleet-footed**. Each turn, you can spend up to 3 pips of exertion dodging incoming attacks.

- **Each attack card you play takes away one dodge pip for this turn.** Free attacks count. Several blows or a doubled attack still count once. Recovering exertion cannot restore this allowance.
- **Each pip dodges up to 3 damage from one attack.** A Rat's 3 costs 1, a Skeleton's 8 costs 3, and a fresh Striker can dodge 9 of an Ogre's 24. Play two Jabs first and you can dodge only 3. Play the Uppercut too and you take the whole hit if the Ogre can still attack.
- **Block comes off first,** and you only dodge what's left.
- **Dodging never [overexerts you](#exertion).** It stops 1 short of filling the pips that aren't locked. If that isn't enough for the whole hit, you dodge 3 damage for each exertion you had room for, and the rest hits you. You're still fleet-footed.
- **If you dodge all of an attack, it never hit you.** So you keep anything that lasts until the next hit. Only a miss from being Blinded triggers Untouchable or Openings.
- **It happens as they attack,** after you've stopped playing cards. You catch your breath afterwards, as your next turn starts.
- **What you'd dodge is already off [this turn's damage](#clocks),** and you're shown what it would cost in exertion. You also always see how you're standing, and the most you've breath to dodge.

**Overexerting leaves you flat-footed instead,** and you dodge nothing. Only something you play can do that. A new [Pocket Sand](#pocket-sand-and-sidestep) goes straight into your hand, as a [bonus card](#bonus-cards).

- **Blind anyone, and you're fleet-footed again straight away.** Flash Powder works too. Your remaining dodge allowance applies to other attacks this turn.
- **You need breath for the Pocket Sand too.** If you overexert with nothing left in your hand, you can recover so little that it would overexert you again, and you'd stay flat-footed. Any card you kept helps.
- **It has to be after you overexerted.** If you'd already Blinded someone, their miss doesn't count.
- **With [Never still](#remembering), throwing it at a slow attack early counts,** even though it only delays it. Otherwise, you have to wait for the turn it lands.
- **The new Pocket Sand stays in your hand until you play it.** Then it goes to your discard pile like any other, so you can draw it again this fight. It's still a bonus card when you do.

**Weave makes dodging cheap.** Until your next turn, an attack costs 1 exertion at most to dodge, however hard it hits.

- **It's no help against small hits.** A Rat's 3 already costs 1.
- **You still need the breath.** With no room for another 1, the next attack hits you.
- **It does nothing while you're flat-footed.** But if you Blind someone the same turn, it helps with everyone else.

**Breather is a card that ends your turn.** You lower your exertion by 4 first, before anyone attacks, so you can spend any dodge allowance you still have. The cards you're still holding count as usual when you catch your breath. It costs nothing, so it never overexerts you.

**Damage that isn't an attack can't be dodged,** such as bleeding.

### Pocket Sand and Sidestep

**Pocket Sand Blinds an enemy for this turn, so their attack misses you, however hard it is.** You aim it at an enemy whose attack lands as this turn ends. It doesn't matter if it's a quick attack or a slow one, or if you've hit them.

- **You can't throw it at someone who's still winding up,** unless you have [Never still](#remembering). Then you can throw it early, but that only [delays](#clocks) them.
- **You can't throw it at someone who has to get into place first,** because their attack won't land this turn.
- **It works while you're Immobilized,** because it isn't footwork. Sidestep and dodging don't.
- **Being Blinded for longer has no timing to get right.** Flash Powder can go on anyone, and lasts until they attack.

**You don't have to dodge an attack that misses,** so it takes nothing from [Fleet Footwork](#fleet-footwork).

**A miss deals no damage and starts no chain.** The enemy starts their next move. With Untouchable, the miss primes your next attack.

**Sidestep gets you to someone further back.** Whoever you aim it at swaps places with whoever's at the front, the same as if you'd [dragged](#ranks) them.

- **You can't aim it at someone in rank 1,** because you've already reached them.
- **It's also a way to defend.** Whoever goes to the back might not be able to hit you from there.

**Neither of these is an attack,** so they aren't helped by what helps attacks, and can't clear a Fumble.

### Several blows

**A card that hits several times is one attack, with several blows.** Flurry of Blows is the only one.

- **A bonus that lasts counts for every blow,** such as Marta's passive, Fierce, or Vulnerability. So does the Striker's rule.
- **One that ends with a hit or an attack only counts for the first,** such as what Patience gives you, or Vulnerability until the next hit.

**A Monk adds Poison 1 per direct blow, for a turn, up to 12 on each enemy.** Wither adds another 1 per blow. At the start of your next turn the enemy takes 1 damage per stack and the stacks expire. They get to act first. Damage from Poison or other reactions adds no stacks. Like any [Poison](auras.md#the-shared-words), it also halves their healing.

**[Example]** At zero exertion, a Monk's Flurry deals 3 damage now, counts for 9 towards breaking an attack, and leaves Poison 3 on a surviving enemy. With Wither it leaves 6. Either way it takes one dodge pip.

### Cards you put in the line

[Where enemies stand](combat.md#fighting-in-a-line-direction) matters more once you can put things there yourself. There are three kinds:

| | Where it can go | What it does |
|---|---|---|
| **A trap,** from [terrain](#cards-from-a-trap) | An empty rank | Waits for someone you move there |
| **A strike,** such as Lightning | Any rank | Lands as your next turn starts, on whoever's there by then. If nobody is, it's wasted |
| **Something that stands,** such as a Totem | An empty rank | Acts as each of your turns starts, on the ranks either side |

- **Only one trap or standing thing fits in a rank.** Strikes don't take up room.
- **An enemy who ends up where a Totem stands knocks it down,** whether they walked there or you threw them.
- **None of these count as your attacks,** because it isn't you doing the hitting. So nothing that helps your attacks helps them. They're still hits, so they can [break](#clocks) what an enemy is doing, and Vulnerability makes them hurt more.
- **They're gone when the fight ends,** unless a talent says otherwise. The cards are back in your deck.

### Cards from a trap

They're only in your deck for that fight, and each one works once. They aren't your own cards, so holding one doesn't give you any exertion back, and nothing that helps your attacks helps them.

| Trap | The bad ones | The good one |
|---|---|---|
| Spike Trap | 2 Spikes | Spike Pit |
| Loose Floor | 2 Loose Boards | Trapdoor |
| Tripwire | 2 Trip Lines | Snare |

| Card | Cost | If you're still holding it when your turn ends |
|---|---|---|
| Spike | 1 | You take 4 damage |
| Loose Board | 1 | You get Vulnerability 3 until the next hit |
| Trip Line | 1 | 3 threat |

**Playing one of these only gets rid of it.** Block doesn't help if it catches you, and it can kill you. That happens before the enemies act, and ending your turn by overexerting counts too. You can't discard one to clear a red card, or because your hand is too full.

| Card | Cost | On an enemy | Set in the line |
|---|---|---|---|
| Spike Pit | 1 | 4 damage | 12 damage |
| Trapdoor | 1 | Vulnerability 3 until the next hit | 4 damage, and stunned |
| Snare | 1 | [Delays](#clocks) them | 6 damage, and Vulnerability 3 until the next hit |

- **You can set one [in the line](#cards-you-put-in-the-line).** Any empty rank will do, but to use one straight on an enemy, they have to be one of the first 2.
- **It goes off when you push, drag, or [Sidestep](#pocket-sand-and-sidestep) someone there,** including anyone who gets swapped into that rank. Then it's gone.
- **Enemies who walk there by themselves don't set it off.** They can see it.

### Items

You put these on some monsters, or use them from your belt. Unless it says otherwise, they work on the Keeper too.

| Item | On some monsters | From your belt, in a fight |
|---|---|---|
| Potion | Heal 8, 14, or 22, by its level, once you've won. Not on the Keeper | Heal 12, 18, or 26, by its level |
| Rope | They start Immobilized for 2 turns, so whoever has to step up can't reach you | Drag an enemy to the front |
| Scroll of Fireball | They start with Burning 2 | 5 fire damage, sweeps, and Burning 2 for everyone it hits. It makes 1 threat |
| Flash Powder | They start Blinded | Blinds one enemy for its next attack, whenever that is |
| Bomb | They start with Vulnerability 3 until the next hit | 9 damage, sweeps |
| Oil | You start with Fierce 3 | Fierce 2 |
| Throwing Knife | They start with Bleeding 2 | 6 damage to any enemy |
| Bandage | Heal 6, once you've won. Not on the Keeper | Mending 2 for 5 turns, and you stop Bleeding |
| Waterskin | Clears a Strain, once you've won. Not on the Keeper | Lower your exertion by 4 |
| Flask of water | They start Soaked, so nothing they do can set you on fire | You stop Burning |
| Fused bomb | They start with a lit fuse, for 12 damage each | Goes off after 2 turns |
| Healing flask (three uses) | Heal 5, once you've won. Not on the Keeper | Heal 5 |
| Fine Sword | You start with Fierce 2, 3, or 4, by its level | |
| Holy Symbol | Only on the undead. They start with Vulnerability 2, 4, or 6, by its level | |
| Lure | They're a level higher. Not on the Keeper | |

**A Potion, a Fine Sword, and a Holy Symbol go up a level each time you go down one,** if they're in your hand.

### Enemies

Each enemy repeats its plan in order. The Ogre, Ghoul, Drummer, Gravedigger, Brood Rat, and Keepers always start with step one, and the rest start from a random one. The slow moves say how many turns they take, and how much damage [breaks](#clocks) them.

**Breaking something should take most of your effort while it's winding up.** With lower numbers, ordinary attacks broke nearly everything by accident, so nothing big ever landed.

| Enemy | Health | Attacks from | Plan |
|---|---|---|---|
| Rat | 6 | Front | 3 damage |
| Giant Rat | 12 | Front | 5 damage, then 4 damage and Bleeding 1 |
| Plague Rat | 5 | Front | 2 damage, and Vulnerability 3 until the next hit |
| Brood Rat | 8 | Anywhere | Call another Rat (2 turns, breaks at 7), then 2 damage |
| Skeleton | 18 | Front | 8 damage, 14 damage (2 turns, breaks at 14), then 5 damage and a Daze if any gets through. It only comes when the Bone King raises it |
| Skeleton Warrior | 10 | Front | 5 damage, then 9 damage (2 turns, breaks at 8). It [taunts you](#taunting) |
| Skeleton Brute | 16 | Front | 14 damage (3 turns, breaks at 13), then 6 damage |
| Skeleton Mage | 8 | Back | Give everyone else Mending 3 for 2 turns (2 turns, breaks at 7), then 4 damage, and Vulnerability 3 until the next hit |
| Skeleton Archer | 12 | Back | 5 damage, then 12 damage (2 turns, breaks at 9) |
| Cutthroat | 14 | Front | 7 damage and Bleeding 1, then slip behind everyone |
| Keeper's Hound | 13 | Front | 6 damage, then 4 damage and Bleeding 1 |
| Whelp | 7 | Front | 3 damage |
| Stalker | 16 | Front to pounce | 14 damage, and Torment 1 for 2 turns, if any of your pips are [locked](#exertion). If none are, 4 damage |
| Ogre | 46 | Front | 24 damage (3 turns, breaks at 30) |
| Goblin | 8 | Front | 4 damage, then 3 damage and slip behind everyone |
| Goblin Slinger | 7 | Back | 3 damage, then 7 damage (2 turns, breaks at 6) |
| Drummer | 12 | Anywhere | Beat a drum, so every other enemy has Fierce 2 while it lives, then 4 damage. When it dies, they each get Vulnerability 3 until the next hit |
| Ghoul | 22 | Front | 7 damage, then 4 damage and a Fumble. It always has Leech 4 |
| Crawling Hand | 6 | Front | 2 damage and a Fumble |
| Gravedigger | 16 | Anywhere | Dig up a Skeleton Warrior (2 turns, breaks at 12), then 5 damage, and Vulnerability 1 until you rest |
| Drowned Sister | 7 | Front | 3 damage, then 2 damage and a Daze |
| Cinder | 6 | Front | 3 fire damage, and Burning 2. It always has Thorns 1 |
| **The Bone King** | 45 | Anywhere | Raise a Skeleton, 20 damage (2 turns, breaks at 22), then 8 damage and a Daze |
| **The Drowned Abbess** | 42 | Anywhere | 8 damage, and Vulnerability 1 until you rest. Then give you a Strain and everyone else Aegis (2 turns, breaks at 20), then 13 damage |
| **The Furnace** | 63 | Anywhere | 32 fire damage (3 turns, breaks at 38) |

**An enemy that falls back stays put if the only gaps are at the front.** Two enemies never share a rank.

## The board

[The board](board.md) and [The dungeon](dungeon.md) explain why. **Choose one of three dungeons.** In the terminal, that's `mise run play -- -delve crown`, or `chapel` or `forge`.

- **Your health, Strain, and items carry on** from one fight to the next.
- **A fight starts when you walk into a monster,** with your real deck and belt.
- **What you'd meet and get is always shown before you walk.** It can't say what a fight will cost you, because that's up to you. It never says what's in an unknown memory, or what items you'd find.
- **It works the other way too.** Making noise in a fight adds threat: 1 for each loud card, and 1 for each enemy that screams.

### A round on the board

1. **The dungeon adds its monsters,** each in a random empty place on a floor with the fewest of them. There are 2 on level 1, and 3 on level 2. A guard or the Keeper counts as one of them. They're Rats, Skeletons, Ghouls, or an Ogre once [threat](#threat) allows it, at level 1 unless threat says more. You can move and merge them, but only on their own floor, and you can't set off with one in your hand. A card merged with one has to stay there too.
2. **You draw** until you're holding 5 cards that aren't tools, or 7 in all. Then [each floor asks for something](#what-each-floor-asks-for).
3. **You place cards.** Putting one on a taken place swaps it back into your hand, unless it [stacks or merges](#putting-cards-on-top-of-others). Until you set off, you can reset the board, which puts every card back where it was before you moved any. That includes your hand, your belt, and the dungeon's monsters. It costs nothing.
4. **You walk,** one card at a time. Terrain's [challenges](#terrain) are judged as you cross them.
5. **You get what's lying there,** which is loot and prizes, and then what a treasure room owes you. Then terrain that touched no fight goes back in the deck, at the same level.
6. **You look inside any unknown memories,** and might find a [keepsake](#remembering).
7. **Threat goes up** for each card you were holding when you set off, and not for anything you've found since. Then the ones that grow each round do. Another Prisoner leaves with [the card you gave them](#events), which grows, and comes back as the next round starts.

**What touches what:** terrain and prizes reach the places beside them on their floor, and directly above and below. A Sealed Coffin [counts the empty ones](#events) in all of those too. Everything else only reaches the places beside it on the same floor.

### What each floor asks for

**Each floor asks for one thing, and all three are different.** The game and the terminal show whether it has it as you move cards. It's settled when you set off, so nothing that happens on the way changes it.

| It asks you to | It has that if |
|---|---|
| Leave no empty places | All three places have a card |
| Leave an empty place | At least one doesn't |
| Have a fight, with nobody on their own | There's a fight, and every one has at least two cards of monsters. Merged cards count |
| Have exactly one card of monsters | There's one, and it isn't merged |
| Have some terrain | There's at least one |
| Have a prize | There's at least one |
| Start with a fight | The first place has a monster |
| Have three different kinds of card | It has three of monsters, terrain, prizes, and events. The Keeper counts as a monster |

**They're picked once you have your hand.** The rules set out random boards from it, and only use three that could each be met, with at least two at once. After 30 tries without finding any, the floors ask for nothing on that board, and nothing comes of it.

| On the way to | Floor 1 | Floor 2 | Floor 3 |
|---|---|---|---|
| **Crypt,** for each one you miss | Fierce 2, or 3 on level 2 | Mending 2 | Harrying: if an attack gets through, your exertion goes up by 1 |
| **Vault,** for each one you meet | 2 experience | 2 experience | Choose 1 of 3 cards, as an [Unknown memory](#unknown-memories) offers |
| **Camp** | Heal 5 | Clear 1 Strain | 2 experience |
| **Stairs** | Heal 6 | Clear 1 Strain | Heal 6 |

**On a Keeper's own board, it's his three,** at the same strength on both levels:

| Keeper | Floor 1 | Floor 2 | Floor 3 |
|---|---|---|---|
| **The Bone King** | Undying: gets back up once with half its health, unless you beat them all in the same turn | Looming: slow attacks do 6 more for each turn they wind up, so his axe does 26 | Crushing: if an attack gets through, you get Vulnerability 3 until the next hit |
| **The Drowned Abbess** | On edge: quick attacks do 1 more for each turn the fight has lasted | Mending 3 | Grasping: if an attack gets through, you get a Fumble, but only the first time for each of them |
| **The Furnace** | Stoked: attacks do 3 more for each quarter of its health it's lost | Stability: it can't be moved, Stunned, or Immobilized, and breaking its attack doesn't leave it reeling | Scorching: if an attack gets through, you get Burning 2 |

- **Everyone in any fight on the last floor gets a boss's help,** and not only the boss. So does anyone he raises. It adds no danger.
- **You get rewards at the end of the board,** before you look inside any unknown memories.
- **If the Keeper comes early,** what the floors were asking for is forgotten, and his board asks for something new.

### Danger, and what it pays

| In a fight | Danger |
|---|---|
| Each monster card, merged or not | Its level. A guard, a Lure, and threat all count. The Keeper is 3 |
| Each monster card after the first | 1 |
| Each piece of terrain touching it | Its level |
| You arrive tired | 1 |

| It pays | How much |
|---|---|
| **Experience,** for every fight you win | Its danger. 5 brings back a memory, and what's left over is kept |
| **A Chest,** for all the danger it touches | An item. With 5 danger, it's 2 items. With 9, it's 3 |
| **An Unknown memory,** for all the danger it touches | Choose 1 of 3 cards. With 5 danger, it's 1 of 4. With 9, take 2 of them |

A prize pays nothing if you haven't won a fight it touches.

### Gaps

| Before a fight | You start it |
|---|---|
| No gap since your last fight on this board | **Tired:** with 3 exertion |
| The place just before it was empty, or was a Quiet Corner or a Totem you left standing | **Rested:** with an extra card |
| Anything else | As usual |

Stairs aren't a gap.

### Terrain

Where there are three numbers, they're for levels 1, 2, and 3.

| Terrain | You | Them |
|---|---|---|
| Heavy silence | An attack card hits 1, 2, or 3 harder for each turn you've held it | Slow attacks hit 3, 5, or 7 harder for each turn they wind up. Quick ones hit 1, 2, or 3 harder for each turn the fight has lasted, after the first |
| Blood in the air | Your attacks do 1, 2, or 3 more for each quarter of your health you've lost | The same for them |
| Thin air | Slow 1, 2, or 3, so you recover that much less exertion a turn | Slow 1, so slow attacks take a turn longer |
| Spike Trap, Loose Floor, Tripwire | [Its cards](#cards-from-a-trap) are in your deck. At level 3, you get them twice | |

- **It grows a level when you win a fight it touches,** after that fight's danger is counted, and a level for each round you hold it. It stops at 3. **[Example]** With Rats above Thin air, and Skeletons to the left of it, the Rats fight in level 1 Thin air, and the Skeletons in level 2.
- **What it does to them has a name of its own:** they're Looming and On edge in Heavy silence, and you're both Stoked in Blood in the air. A [Keeper](#what-each-floor-asks-for) can be any of those for a second reason, and then they add up.
- **A turn that's added to an attack counts as winding up,** so Thin air makes Heavy silence worse. Delaying an attack does too, on top of the usual penalty.

**The challenges.** Each is judged on every fight you've already had in that terrain. If there weren't any, nothing happens. What you get lasts until you go down a level.

| Terrain | What it asks | Keep to it | Break it |
|---|---|---|---|
| Heavy silence | Win with a card you've held for 2 turns | **Patient:** you can hold 1 more card | 4, 6, or 8 threat |
| Blood in the air | Beat someone with at least 12 health in one turn, from full | **Bloodthirsty:** beating someone lowers your exertion by 1 | Lose 4, 6, or 8 health |
| Thin air | Don't overexert | **Full of breath:** your bar has 1 more pip | A Strain |

They add up if you do it again: Patient twice, and the others three times.

### Unknown memories

There are 8 cards you could find, and no talent gives you any of them. Each says how well it suits the deck you have, and that's how likely you are to be offered it. At least one of the cards you're offered always suits you better than most.

| Card | Cost | What it does |
|---|---|---|
| Steady Breath | 0 | Lower your exertion by 1, and Alacrity 1 for 2 turns |
| Quick Thinking | 1 | Draw 2 |
| Wild Swing | 5 | 17 damage |
| Wide Kick | 3 | 5 damage, sweeps |
| Shoulder Barge | 2 | 5 damage, and push |
| Kick Dirt | 1 | Vulnerability 3 until the next hit |
| Trip | 2 | 2 damage, and stunned, so its [clock](#clocks) stops for a turn |
| Grit | 2 | 5 block, and Protection 1 for 2 turns |

### What the board does to a fight

It only ever does it with [auras](auras.md), so combat knows nothing about boards.

| On the board | In the fight |
|---|---|
| A monster's level | [Something more they can do](#what-monsters-can-do) |
| Monsters side by side on one floor | They fight together. Some pairs also give one of them an aura |
| Terrain | [Its rule](#terrain), for everyone |
| A gap, or none | You start [rested or tired](#gaps) |
| A floor without [what it asks for](#what-each-floor-asks-for), on the way to a Crypt or the Keeper | Everyone on the last floor starts with something |
| Treasure beside Rats | Fierce 1 for each |
| A tool on some monsters | [What it says](#items) |
| A Totem you [left standing](#remembering) | Monsters beside it have Vulnerability 2 |
| Level 2 of the dungeon | Every enemy has Fierce 1 |
| Keeper's Collars | The Keeper has Vulnerability 1 for each of them |
| Monsters still in your hand when the Keeper comes | One from each of up to four cards fights beside him, without any abilities |

| Side by side | What it does |
|---|---|
| Rats and Skeletons | The Skeletons have Mending 2 |
| Rats and an Ogre | The Ogre has Fierce 3 |
| Ghouls and Skeletons | The Ghouls have Mending 2 |
| A Hound and anyone else | They have Fierce 2 |

### What monsters can do

| Monster | Level 2 adds | Level 3 adds |
|---|---|---|
| Rats | **Gnawing:** if an attack gets through, you get Bleeding 1 | **Grasping:** if an attack gets through, you get a Fumble, but only the first time for each of them |
| Skeletons | **Mending 2** | **Undying:** each gets back up once with half its health, unless you beat them all in the same turn |
| Ogre | **Crushing:** if an attack gets through, you get Vulnerability 3 until the next hit | **Stability** |
| Ghouls | **Harrying:** if an attack gets through, your exertion goes up by 1 | **Crushing,** as an Ogre has |
| Keeper's Hound | **Calling:** the first one adds 1 threat a turn | **Harrying:** if an attack gets through, your exertion goes up by 1 |

- **Everyone who comes with them can do it too,** such as a Gravedigger with the Skeletons.
- **Someone who gets back up does it as your turn starts,** so you see their plan before they act. The fight shows who's about to.

**Each card is a band, picked from a few when you first see it.** They're listed in full in `delve.lua`. **[Example]**

| Card | Who could be in it |
|---|---|
| Rats | Rats and a Giant Rat, with a Plague Rat or a Brood Rat |
| Skeletons | Warriors, with a Brute, Mage, Archer, Drummer, or Gravedigger |
| Ogre | One Ogre, with Goblins, Goblin Slingers, or a Cutthroat |
| Keeper's Hound | Hounds and Whelps, or a Stalker |
| Ghouls | Ghouls and Crawling Hands, with a Gravedigger, or a Skeleton Warrior and Archer |

- **There are at least three in a band.** Size 1 is three of them, size 2 is four, and size 3 is five. A bigger one is the same band, with more of it there.
- **A group is size 1 or 2 when you first see it,** each as likely as the other. Only threat makes it bigger, and only by one.
- **A Keeper always has two others with him:** a Skeleton Warrior and Archer, two Drowned Sisters, or two Cinders.
- **A fight has room for nine.** Any more than that never come.

**What they leave** lies where they stood until the round ends. It's a level higher for each extra card merged into them, and if they fought beside a different kind.

| Monster | What it leaves | What it's worth, by its level |
|---|---|---|
| Rats | Stolen Trinket | 1, 1, or 2 items |
| Skeletons | Nothing | |
| Ghouls | Stolen Trinket | 1, 1, or 2 items |
| Ogre | Ogre's Hoard | 1, 1, or 2 items |
| Keeper's Hound | Keeper's Collar | 1, 1, or 2 collars. Each makes hits on the Keeper do 1 more |

### Putting cards on top of others

- **Up to three cards of the same kind of monster merge.** Everyone from each card fights, all at the highest level among them.
- **A tool goes on whatever it works on.** A card holds as many tools as its level, and only one of each, except Potions, Fine Swords, and Healing flasks. It's used up once you're past, unless it has uses left.

### Your hand and the deck

- **You can hold two items,** as well as the tools on your belt. You leave behind any you've no room for.
- **You start with nothing,** and find every item. Each is picked at random from the dungeon's list.
- **Each level's deck has 19 cards:** 6 monsters, 5 terrain, 3 Unknown memories, 2 Chests, and one of each [event](#events).
- **If the deck runs out, the dungeon shuffles in its own cards again.** You don't get any of yours back.

### Events

| Event | What it does |
|---|---|
| Quiet Corner | Clears 2, 3, or 4 Strain, heals 6, 9, or 12, and counts as a [gap](#gaps). It's a level higher each time you go down |
| Sealed Coffin | You can open it when you get there. If it goes well, you find 2, 3, or 3 items. If it goes badly, a Ghoul joins your next fight |
| Another Prisoner | Keeps one card for you, and brings it back a level higher |

**The Sealed Coffin's odds:** it has 4 marks, and 1 starts good. Each empty place it touches, above and below included, turns another good, up to all 4. That's worked out as you open it. Then one mark is picked.

- **You can only open it once,** while you're standing there. Walking past does nothing.
- **Whoever climbs out follows you until your next fight,** on this board or a later one, the Keeper's included. They're at the front unless they fight from further back, and they add no [danger](#danger-and-what-it-pays).

**Giving Another Prisoner a card:** put it on top of them.

- **It adds no threat,** because you aren't holding it. It does nothing on the board either.
- **They take one card, and a tool counts.** Another one swaps places with them instead. They won't take a monster that the dungeon added, or another prisoner. Anything on top of the card goes back to you.
- **It comes back at the start of the next round,** a level higher, up to 3. That level counts when you hold it, so it adds more threat than before. It's one of your 5 cards again, so you draw one less.
- **If threat brings the Keeper first,** you get it straight back, at the level it was.

### Threat

| Threat | What changes, from the next round |
|---|---|
| 20 | You could meet Ogres. Any already in the deck wait until then |
| 40 | Every monster is at least level 2 |
| 60 | Every group is one bigger |
| 80 | Every monster is level 3 |
| 100 | The Keeper comes straight away |

- **What adds threat:** holding cards ([the numbers](threat.md#holding-cards-direction)), opening a vault, resting (3), breaking Heavy silence's challenge, loud cards, screams, a Hound's howling, and a Trip Line.
- **Nothing lowers it.**
- **Each level also shuffles in cards,** and again whenever you go down: a Keeper's Hound, and 2 more Skeletons, Thin air, or Blood in the air, depending on the Keeper.
- **If threat brings the Keeper early,** you take back your cards that you hadn't reached, and set them out around him with your hand. The dungeon's monsters you hadn't reached are gone, and he brings some new ones. You lose whatever was lying on the board.

### The map

**Each dungeon has two levels, and each level has its own map,** drawn from the seed. You see all of it from the start.

- **You take four paths to cross it.** From the way in, there are three columns of stops, and then the stairs. The first two columns have two or three stops, and the third has one of each kind, so every map has a camp on it.
- **Paths go to the nearest stops in the next column,** and never back.
- **Every path is one board.** So you walk four on each level, and the Keeper's after the last.

| Stop | When you arrive |
|---|---|
| Camp | Rest as long as it does something, or not at all. Each rest clears one Strain and adds 3 threat. The first one here also gives you a [Well Rested](#well-rested) card |
| Vault | Leave it, or open it for 2 items, and 10 threat. On level 2, that's 3 items, and 14 threat |
| Crypt | You find what's in a vault on the same level, and it adds no threat. An Ogre is fixed in the last place of the board on the way, a level higher than the dungeon's level |
| Stairs | You go straight down. On the last level, you meet the Keeper on one more board, in the last place |

## What you're always shown

Always show what a card costs, and where it's [super effective](#super-effective-range), before it's played. Always show what ending your turn would cost you, too.

### The combat log

**You can look back on everything that's happened in this fight,** round by round. It's in two halves:

| Half | What's in it |
|---|---|
| **What happened to you** | Attacks, damage, and conditions on you, your block and healing, and whatever your enemies did, such as moving, winding up, and helping each other |
| **What you did** | Damage to them, conditions on them, moving them, and breaking or delaying their attacks. Anything bad for an enemy goes here, whatever caused it |

- **It says what caused each thing,** such as a card, an item, a trap, a talent, or an enemy. Damage from a condition also says who or what gave it out: `The Skeleton takes 2 damage from burning (Scroll of Fireball).`
- **What everyone started the fight with is there too,** if it came from the board, such as terrain or an item.
- **If there are two enemies the same, it says which rank that one was in** at the time.
- **It only has what you've already been shown,** and starts again with each fight.

## Tests worth writing

Test the rules that are easy to get subtly wrong. Don't test every card. Write them as files in `scenarios/` where you can, and in Go only for things a single fight can't show, such as cards never vanishing over hundreds of random fights. **Search `scenarios/` for a rule's name before adding one,** because it may already be there.

**A few whole runs are recorded too,** as `scenarios/whole-run-*.jsonl`. They check that all the rules still work together, but say nothing about balance. [Tech](tech.md#recorded-runs) says what to do when one breaks.
