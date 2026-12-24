# The prototype

*Part of the [Knifedrop design](../DESIGN.md). This is the first playable version of [the row](dungeon.md) and [threat](threat.md), joined to [combat](combat.md). The design documents say what we want. This one says exactly what the prototype does.*

**Goal:** find out whether planning a row of cards and fighting what's in it make each other better, and whether [talents](talents.md) change how you play.

Everything here is a prototype choice, not a design decision. If a rule feels wrong when you play it, change it.

## What's in and what's out

| In | Left out for now |
|---|---|
| Four dungeons made of cards, with a Keeper and a map for each level | [Threat changing the map](threat.md#threat-on-the-map-idea), [affixes](threat.md#affixes-direction), [the Keeper's chest](treasure.md#the-keepers-chest-direction), packing your own delve deck, leaving early, the town |
| Fights in a line, seen from the side, with terrain that can change their clocks | [Your own slow attacks](combat.md#your-own-slow-attacks-direction) |
| Two adventurers, who fight with their bare hands and remember [talents](#remembering) from two trees | [Gear](character.md#gear-direction), blessings, forgetting a talent, and the other trees |
| Exertion, Strain, Exhaustion, and Well Rested | Fleeing, enemies surprising you, hidden plans |
| One belt for the row and fights, and items with several uses | Sound |
| Saving after everything you do between fights | Saving during a fight |

## Setup

The project uses **mise** for its tools and tasks. They're in `mise.toml`, and `mise tasks` lists them. To start, run `mise trust`, `mise install`, `mise run hooks`, and `mise run web`. [Tech](tech.md#checking-the-code) explains the hooks.

| Folder | What's in it |
|---|---|
| `sim/` | All the rules. Imports nothing about screens or input |
| `headless/`, `cmd/headless/` | Plays runs and fights from files, and checks how they went. See "Headless first" in [Tech](tech.md) |
| `session/` | A run someone is playing. It records and saves it, and finds the files in `assets/` |
| `scenarios/` | The runs and fights we use as tests |
| `player/` | What the player can see and do. Every client starts from it |
| `cmd/play/` | The whole game in the terminal (`mise run play`) |
| `cmd/web/` | A simple web page for playing with the mouse |

The only dependency is gopher-lua, which runs the [content](content.md).

### Where the rules are

Everything in `sim/` is one package, because cards change fights and fights look up cards. The files split it up:

| To change | Look in |
|---|---|
| Everything you can tell the game to do | `command.go` |
| What happens in a turn, and in what order | `fight.go` |
| Playing and clearing cards, costs, and overexerting | `playing.go` |
| [Locked pips](#exertion), and getting your breath back | `pips.go` |
| [Chains](#chains) | `chains.go` |
| [Fleet Footwork](#fleet-footwork), and [Slip and Sidestep](#slipping-an-attack) | `dodging.go` |
| What cards can do to a fight, such as damage, block, and pushing | `actions.go`, and `use.go` for cards without a script |
| The deeds that cards, talents, auras, and enemies' moves are made of | `deeds.go` |
| The moments that they happen at | `moments.go` |
| Where enemies stand, and how they move | `ranks.go` |
| Enemies and their turns | `enemies.go`, `enemy_turns.go` |
| [Cards from the ground](#cards-from-the-ground) | `traps.go` |
| [Anything you put in the line](#cards-you-put-in-the-line): traps, strikes, and totems | `placed.go` |
| Clocks, and breaking and delaying what's on them | `clocks.go` |
| Auras: what they are, and who has them | `auras.go`, `grants.go` |
| Items | `items.go` |
| Your belt, in the row and in a fight | `belt.go` |
| Cards that let you choose, such as Well Rested | `choosing.go` |
| What's in your deck, and what put it there | `deck.go` |
| Finding and taking cards from any pile | `piles.go` |
| [Remembering](#remembering): memories, trees, and what a talent gives you | `talents.go` |
| What a talent does to the rules of a fight, if it does more than react to something | `talent_rules.go` |
| You, between fights | `person.go` |
| Adventurers, their passives, and their abilities | `adventurers.go` |
| The run: starting and ending fights, and saving | `run.go`, `save.go` |
| [The row](#the-row): its cards, rounds, resting, and threat | `delve_cards.go`, `delve.go` |
| [Drawing your hand](#drawing-your-hand), and finding items | `delve_deal.go` |
| [The map](#the-map): drawing it, taking paths, and what each stop does | `delve_map.go` |
| Placing, stacking, merging, and sacrificing cards | `delve_place.go` |
| Walking the row | `delve_walk.go`, and `delver.go` for who does it |
| What a card in the row can do to you, to its neighbours, or to who you fight | `delve_deeds.go` |
| Who fights together, which auras everyone starts with, and the preview | `delve_row.go` |
| Terrain, danger and prizes in The Trial | `delve_trial.go` |
| The shape of the board, what touches what, and the monsters the dungeon adds in The Descent | `delve_board.go` |
| What you could do now, what a card would do before you play it, and what ending your turn would cost | `legal.go`, `forecast.go` |
| What the player reads | `wording.go`, `delve_text.go`, and the names and text in `assets/content/` |
| How the Lua files are read | `content.go` and `content_fields.go`, then `content_deeds.go`, `content_cards.go`, `content_talents.go`, `content_traps.go`, `content_auras.go`, `content_people.go`, `content_delve.go`, and `content_delve_deeds.go` |
| What a script can see and do | `scripts_game.go`, and `scripts.go` for how they run |

**The row never sees a fight.** A `delver` is you in the row. It says who you've met, and the run starts the fight and tells it when you've won. The preview of what's ahead uses the same `delver` on a copy, and counts every fight as won, so it can't disagree with the real rules.

**Why a web page:** the browser already handles text, hovering, and clicking, so we can spend the time on the rules. It's only for the prototype, and doesn't decide anything about the real game's engine.

## How the code fits together

The client sends a **command**. The simulation checks it, applies it, and returns a list of **events**. The client only shows what happened.

`Command` is in `sim/command.go`, and `Event` is in `sim/event.go`. A command that isn't allowed returns an error and changes nothing.

**Rules for the code**

- **A thing isn't its definition.** Piles hold particular cards, each with a number, and the definitions live in one table. So the state is plain data that's easy to print, compare, and save, and one card can change without changing every card like it.
- **You exist outside the fight.** `Person` is your health, threat, talents, memories, keepsakes, rations, lasting auras, and your cards, along with any that stay in your deck, such as Strain. A fight borrows those cards and gets items from your belt, and gives back what's left if you win.
- **All randomness comes from one seeded source per fight:** `rand.New(rand.NewPCG(seed, 0))` from `math/rand/v2`. Never use the global random functions, and never let the order of a Go map affect the rules.
- **Each fight's seed comes from the run's seed and the fight's number,** so a fight is the same however the last one went.
- **Cards, talents, items, adventurers, and enemies are Lua files,** covered in [Content in Lua](content.md). They only change the fight through a few helpers, such as `damage`, `gainBlock`, `push`, and `drag`.
- **Every run you play is recorded in a file** the headless runner can read, so any bug or great moment can be replayed or turned into a test.
- **Sort a pile before shuffling it,** so the result depends on which cards are in it, not their order. Otherwise, playing one of two identical cards would change later draws.

## Exact rules

### A round

**Start of your turn**

1. Block goes to 0. Then, from the second round on, [strikes land and totems act](#cards-you-put-in-the-line).
2. If every pip is [locked](#exertion), this is a **winded turn**. You draw nothing.
3. Otherwise, the bar goes down by your adventurer's recovery, plus 1 for each of your own cards that you left unplayed last turn. Those are the ones from [your talents](#remembering) and your bare hands, and not [bonus cards](#bonus-cards) or anything that gets in your way. It never goes below 0. Then some [locked pips](#exertion) come back. Skip this in the first round.
4. Draw 5 cards in the first round, and 2 in every round after that. If the draw pile runs out, shuffle the discard pile into it.
5. **If you're now holding more than 5, choose which to discard,** until you have 5. [Bonus cards](#bonus-cards) don't count. You can't do anything else first. They have to be cards you could play, so negative cards and bad ones from the ground stay. You never have to discard your last two of those, even if that leaves you with more than 5.

**Your turn**

- **Normal turn:** play cards and clear negative cards as often as you like, plus one quick action.
- **Winded turn:** one quick action, then end your turn. So your belt still works. You keep your hand, but it does nothing for Patience.
- **You can go over 5 during your turn,** such as by finding cards with Well Rested. You only have to discard as a turn starts.

**End of your turn:** you keep your hand.

**Enemies act** one at a time, from the front to the back. Acting moves an enemy's clock on by a turn, and if it runs out, what they were doing lands. Then they start their next move, and you see it straight away.

### Clocks

[Timers](combat.md#timers-direction) explains why. These are the exact rules:

- **Each move takes from 1 to 4 turns.** One that takes 1 lands as you end your turn. You see how long is left, how hard it will hit, and what it takes to break it.
- **Breaking:** once hits have done enough damage since the move started, it's lost. The enemy is left **reeling** for the rest of that turn, and starts its next move as your turn ends. More hits while it's reeling don't count towards anything. Damage from an aura, such as burning, never counts.
- **Each break makes the next one harder,** for that enemy, in that fight. It takes half as much again each time, so a 30 takes 45, then 60. Otherwise, an enemy who's alone and only has slow attacks would never get a turn.
- **Only a move that takes 2 turns or more can be broken,** unless you have [Toe to toe](#remembering). Delaying a quick one doesn't change that. It doesn't have to be an attack.
- **Delaying** adds a turn, and half the move's usual damage. A second delay adds the same again. Whatever you've already done towards breaking it still counts. The enemy's next move is back to normal.
- **A card that hits and delays does it in that order,** so if the hit breaks the move, there's nothing left to delay.
- **A clock stops, with no debt,** on a turn the enemy spends stepping up, waiting past rank 6, or losing to an aura such as Blinded or Dazed.
- **The next 4 turns each show their total damage.** Your block is already taken off this turn's, and never off the ones after, because it fades. It only counts moves that have started, so an enemy whose attack lands this turn adds nothing to the turns after.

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
- **Nothing clears a Strain in a fight.** It stays in your hand, and counts towards the 5 you can hold. Bad habits can throw it, but it only goes to your discard pile.
- **After a win, each Strain in your hand, draw pile, or discard pile stays in your deck** for the next fight.
- **Win with 5 Strain or more, and 5 of them turn into a stack of Exhausted.** Any others stay, and 10 make two stacks. In the row, it happens as soon as you have 5. Each stack takes 20% (10) off your maximum health, and puts a Worn Out in your deck in every fight. It lasts for the whole run. If your health is above the new maximum, it drops to match.
- **The fifth Exhaustion kills you,** even if you won the fight.

### Ranks

**Enemies stand in a line of six ranks,** with rank 1 closest to you. The numbers are all placeholders.

- **Up close, only ranks 1 and 2 can hit you.** Anyone further back who has to be at the front steps up to the first free place there, which takes their whole turn. If there's no room, they wait. So killing or pushing one at the front buys you time.
- **Each card says how many enemies deep it reaches,** and costs the same for any of them. It's the first 2 for most, and that's what they do if nothing here says otherwise. Empty ranks don't count, so someone is always first.
- **You can only aim at someone the card reaches.** What it does after that can go further, such as a sweep, or an overexerted attack with [All in](#remembering).
- **Items always reach anyone.**
- **A sweep** hits your target and the ranks either side.
- **Push** moves an enemy back two ranks. **Drag** moves it to rank 1. If someone's already there, the two swap. Nobody can be pushed past the last rank, but they still take the damage.
- **Slipping away** puts an enemy behind everyone else.
- **If you move an enemy to a rank its attack can't be used from,** its [clock](#clocks) stops until it's back in place.
- **Anyone past rank 6 waits.** They can't act, and you can't aim at them. They join at the back when there's room. A fight can have nine enemies in all.
- **The Keeper never waits.** If he'd be too far back, he takes rank 6.

### Quick actions and your belt

[Your belt](items.md#your-belt-direction) explains why there's only one, and how it works in the row.

- **One quick action a turn:** use something from your belt, or use your active ability.
- **When a fight starts, everything on your belt that works in a fight is ready to use.** A few tools are only for the row, such as lockpicks, and stay on your belt.
- Using one costs no exertion, and adds no threat.
- **Used up is gone,** in the row and in fights. An item with several uses goes back to its slot with whatever it has left, and shares those uses between the row and fights.
- **You can't refill it in a fight.** Put tools on it from your hand while you set out the row.

### Well Rested

- A ration gives you 2. They cost no exertion, and you choose one thing: find 2 cards in your draw pile, or heal 8.
- If your draw pile has only one card, you find that one. If it's empty, you can't choose to find.
- **Playing one uses it up for good.** If you don't, it stays in your hand like any other card, and in your deck between fights.
- It doesn't count as one of your own cards, for getting your breath back.

## Starting content

You start with 50 health, and 3 rations to eat when you rest.

### Adventurers

| | First tree | Recovery | Passive | Active ability, once per fight | Belt |
|---|---|---|---|---|---|
| **Marta** | Brawler | 1 | Attacks do 1 more damage for every 4 full pips, counted before paying for the card | Lower your exertion by 4 | Potion, Rope, Scroll of Fireball |
| **Pip** | Shaman | 2 | Five belt slots instead of three | Until the turn ends, using the belt doesn't need the quick action | Potion, Rope, Flash Powder, Throwing Knife, Lockpicks |

Pip's ability uses the quick action itself, so it's only worth it for a turn when you want at least two things from the belt.

### Bare hands

Everyone starts with the same 11 cards, and keeps them for the whole run, unless [their keystone](#remembering) swaps some. They're all **[Example]**s:

| Card | Cost | What it does |
|---|---|---|
| 3 Punch | 2 | 6 damage |
| Roundhouse | 4 | 7 damage, sweeps |
| Headbutt | 1 | 3 damage, 3 block, and [delays](#clocks) |
| Lunge | 2 | 5 damage, and [reaches](#ranks) the first 4 |
| Feint | 1 | [Delays](#clocks), and reaches the first 3 |
| 2 Brace | 1 | 4 block |
| Guard | 2 | 7 block |
| Hunker | 3 | 11 block |

### Remembering

[Talents](talents.md) explains why, and [lists what's in each tree](talents.md#the-first-two-trees-example). This is what the prototype decides. The numbers are all **[Example]**s:

- **You choose a keystone before you go anywhere.** It's free. You can't take a path or walk until you have.
- **A major costs 3 memories and a minor costs 1.** You start with none, and have room for 3 of each. Nothing can be swapped out.
- **Your keystone offers three majors, and each major you take leads to three more.** You take them in order. Minors can be taken at any time.
- **Every round you finish brings back 1,** whatever you did in it.
- **Beating a monster might bring back more.** There's a 20% chance of 1 for each of its levels, and another for each card merged into it. So letting them grow, or merging them, makes it more likely.
- **Opening another tree takes a keepsake,** and no memories. You choose one of its keystones too, whenever you like, but before you can take anything else from it. That one only adds its cards. It has no rule, and swaps nothing. Its majors and minors use the same room as your own.
- **You might find a keepsake** at the end of a round (10%), or by praying (40%, 50%, or 60%, by the card's level). Praying is the only event so far. You stop finding them once you have enough to open every tree.
- **You can spend both whenever you aren't in a fight.** You can look through both trees at any time, and see what each major leads to.
- **A talent's cards are added to your deck.** Only a keystone can take any out. It turns cards you woke up with into others, or gets rid of them.
- **Every Shaman major but Chain brings another Totem or Lightning.** Otherwise, you could take one that does nothing for the cards you chose before it.

**What the Brawler's keystones do**

| Keystone | Exactly |
|---|---|
| **Striker** | [Fleet Footwork](#fleet-footwork). Each blow counts for 2 more towards [breaking](#clocks) an attack. Punches become Jab (cost 2, 4 damage, and draw a [bonus card](#bonus-cards)), Braces become [Slip](#slipping-an-attack) (cost 1), Guard becomes [Sidestep](#slipping-an-attack) (cost 1), and Feint becomes Fake Out (cost 1, and draw a [bonus card](#bonus-cards), which costs 1 less if it's an attack). Headbutt becomes Dazing Headbutt (cost 1, 3 damage, and dazed, so its [clock](#clocks) stops for a turn). Roundhouse becomes [Weave](#fleet-footwork) (cost 1), and Lunge becomes Breather (free, lower your exertion by 4, and your turn ends). Hunker is gone, so none of the cards you woke up with are left. Adds 2 Flurry of Blows (cost 1, 1 damage, [3 times](#several-blows)), a Push Kick (cost 1, 2 damage, and [push](#ranks)), and [a chain](#chains) |
| **Heavy hands** | 2 Haymaker (cost 4, 13 damage, loud), Hammer fist (cost 3, 7 damage, and off balance). No rule yet |
| **Grappler** | 2 Throw (cost 2, 4 damage and push), Shove (cost 2, 3 damage, push, and 3 block), Haul (cost 1, 2 damage and drag, [reaches](#ranks) anyone). No rule yet |

**What the Brawler's majors do.** [The Striker's paths](talents.md#the-striker) say which leads where. The other two keystones start with Worked up, Second wind, or Patience. Then it's Bad habits, All in, or Pain is fuel, and last, Tireless, Avalanche, or Titan:

| Major | Exactly |
|---|---|
| **Worked up** | Attacks do 1 more damage for every 2 full pips, counted before paying for the card |
| **Second wind** | Breaking an attack lowers your exertion by 4 |
| **Combination** | Finishing a chain draws a card, as well as what you earn |
| **Patience** | Each of your own cards you leave unplayed makes your next attack do 2 more damage. It adds up until you attack |
| **Toe to toe** | You can break a quick attack, by doing as much damage as it would do to you |
| **Never still** | You can [slip](#slipping-an-attack) a slow attack before it's about to land, but that only delays it |
| **Keep going** | What you earn from a chain counts as its first card. So after an Uppercut, a Flurry of Blows earns you another |
| **Bad habits** | You can play cards such as Strain and Daze as attacks, for 1 exertion and 7 damage, at anyone. They go to your discard pile, so they stay in your deck |
| **All in** | When you overexert on an attack, the second time happens to everyone in the line |
| **Pain is fuel** | Whenever a hit hurts you, lower your exertion by 2 |
| **Knockout** | Breaking an attack does as much damage to them as it would have done to you. That includes whatever delaying added |
| **Untouchable** | If no attack hurts you for a whole turn, your next one happens twice. It lasts until you use it. If you overexert on it, it still only happens twice |
| **Who's next?** | Beating someone lowers your exertion by 4 |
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
| **Follow through** | When one of your blows kills someone, the damage left over hits the next enemy behind them. Once per blow |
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
| **Rooted** | A Totem that's still standing when you win takes the next empty place in the row. Monsters beside it start the fight taking 2 more from each hit. In [The Trial](#the-row), you still catch your breath there, because it only ever takes a gap |
| **Grounded** | Enemies can't step into a rank where you've put something. You can still throw them there |
| **Eye of the storm** | Take in a Lightning yourself instead of calling it down. It costs nothing, and lowers your exertion by up to 5 |
| **Endless storm** | Anything still in the line when you win is there when the next fight starts, except traps from the ground |
| **Circle** | When one thing you've put in the line acts, the others act too, even a Lightning that isn't due yet |
| **Thunderhead** | Lightning lands straight away |

### Bonus cards

Some cards come to you in the middle of a fight, on top of what you'd usually hold. They're marked as **bonus cards**. For now, that's the Slip you get for losing [Fleet Footwork](#fleet-footwork), what you earn from [a chain](#chains), and what a Jab or a Fake Out draws.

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
| **One-two** | Jab, Flurry of Blows | Uppercut (free, 10 damage) |

- **Only your turn ending or clearing a Fumble breaks it.** You can play anything else in between, and use your belt and ability.
- **Finishing it starts it again,** so a second Jab and Flurry of Blows earn you a second Uppercut.
- **When someone [misses you](#slipping-an-attack), your hook counts as a Jab.** So your next turn starts with the chain already going. It's the only thing that starts one outside your turn.
- **What you earn is an attack like any other,** so whatever helps your attacks helps it. It's never in your deck.
- **It's a [bonus card](#bonus-cards),** and it's gone when your turn ends, or if you clear a Fumble.
- **Overexerting ends your turn,** so finishing a chain that way earns you nothing.

**Clearing a Fumble** takes one attack from your hand, of your choice, and no exertion. If you've [turned it into an attack](#remembering) with Bad habits and throw it at someone instead, that doesn't break your chain.

### Fleet Footwork

[Talents](talents.md#fleet-footwork-direction) explains why. A Striker starts every fight **fleet-footed**, which dodges every attack that would hit them:

- **It costs 1 exertion for every 3 damage, rounded up,** separately for each attack. So a Rat's 3 costs 1, a Skeleton's 8 costs 3, and an Ogre's 24 costs 8. A hit of more than 27 is too big to dodge completely, however fresh you are.
- **Block comes off first,** and you only dodge what's left.
- **Dodging never [overexerts you](#exertion).** It stops 1 short of filling the pips that aren't locked. If that isn't enough for the whole hit, you dodge 3 damage for each exertion you had room for, and the rest hits you. You're still fleet-footed.
- **If you dodge all of an attack, it never hit you.** Nothing that comes with being hurt happens, it doesn't use up Off balance, and Untouchable still counts the turn. But it didn't miss either, so there's no hook, and nothing for Openings.
- **It happens as they attack,** after you've stopped playing cards. You catch your breath afterwards, as your next turn starts.
- **You're shown what you'd dodge if you ended your turn now,** and what it would cost. You also always see how you're standing, and the most you've breath to dodge.

**Overexerting leaves you flat-footed instead,** and you dodge nothing. Only something you play can do that. A new [Slip](#slipping-an-attack) goes straight into your hand, as a [bonus card](#bonus-cards).

- **Slip anyone, and you're fleet-footed again straight away.** So you also dodge everyone else who attacks this turn.
- **You need breath for the Slip too.** If you overexert with nothing left in your hand, you can recover so little that it would overexert you again, and you'd stay flat-footed. Any card you kept helps.
- **It has to be after you overexerted.** If you'd already slipped someone, their miss doesn't count.
- **With [Never still](#remembering), slipping a slow attack early counts,** even though it only delays it. Otherwise, you have to wait for the turn it lands.
- **The new Slip stays in your hand until you play it.** Then it goes to your discard pile like any other, so you can draw it again this fight. It's still a bonus card when you do.

**Weave makes dodging cheap.** Until your next turn, an attack costs 1 exertion at most to dodge, however hard it hits.

- **It's no help against small hits.** A Rat's 3 already costs 1.
- **You still need the breath.** With no room for another 1, the next attack hits you.
- **It does nothing while you're flat-footed.** But if you slip someone the same turn, it helps with everyone else.

**Breather is a card that ends your turn.** You lower your exertion by 4 first, before anyone attacks, so you can dodge with what you got back. The cards you're still holding count as usual when you catch your breath. It costs nothing, so it never overexerts you.

**Damage that isn't an attack can't be dodged,** such as bleeding.

### Slipping an attack

**Slip makes someone miss you, however hard they hit.** You aim it at an enemy whose attack lands as this turn ends. It doesn't matter if it's a quick attack or a slow one, or if you've hit them.

- **You can't slip an attack that's still winding up,** unless you have [Never still](#remembering). Then you can slip a slow one early, but that only [delays](#clocks) it.
- **It reaches anyone,** because it's their attack that's coming to you.
- **You can't slip someone who has to step up first,** because their attack won't land this turn.

**You don't have to dodge an attack that misses,** so it takes nothing from [Fleet Footwork](#fleet-footwork).

**When they miss, you hook them for 4.** It's you doing the hitting, so whatever lasts helps it, and so does the Striker's rule. It doesn't draw a card. Then they start their next move.

**Sidestep gets you to someone further back,** and reaches the first 3. Whoever you aim it at swaps places with whoever's at the front, the same as if you'd [dragged](#ranks) them.

- **You can't aim it at someone in rank 1,** because you've already reached them.
- **It's also a way to defend.** Whoever goes to the back might not be able to hit you from there.

**Neither of these is an attack,** so they aren't helped by what helps attacks, and can't clear a Fumble.

### Several blows

**A card that hits several times is one attack, with several blows.** Flurry of Blows is the only one.

- **A bonus that lasts counts for every blow,** such as Worked up, Marta's passive, or an enemy being drenched. So does the Striker's rule.
- **One that's used up only counts for the first,** such as Patience, or an enemy being off balance.

**[Example]** Marta's a Striker with Worked up, and plays Flurry of Blows:

| Exertion | Each blow | In all | Towards a break |
|---|---|---|---|
| 0 | 1 | 3 | 9 |
| 4 | 4 | 12 | 18 |
| 8 | 7 | 21 | 27 |

### Cards you put in the line

[Where enemies stand](combat.md#fighting-in-a-line-direction) matters more once you can put things there yourself. There are three kinds:

| | Where it can go | What it does |
|---|---|---|
| **A trap,** from [the ground](#cards-from-the-ground) | An empty rank | Waits for someone you move there |
| **A strike,** such as Lightning | Any rank | Lands as your next turn starts, on whoever's there by then. If nobody is, it's wasted |
| **Something that stands,** such as a Totem | An empty rank | Acts as each of your turns starts, on the ranks either side |

- **Only one trap or standing thing fits in a rank.** Strikes don't take up room.
- **An enemy who ends up where a Totem stands knocks it down,** whether they walked there or you threw them.
- **None of these count as your attacks,** because it isn't you doing the hitting. So nothing that helps your attacks helps them. They're still hits, so they can [break](#clocks) what an enemy is doing, and being off balance or drenched makes them hurt more.
- **They're gone when the fight ends,** unless a talent says otherwise. The cards are back in your deck.

### Items

These are all tools in the row that also work in a fight. They're all **[Example]**s.

| Item | On a card in the row | From your belt, in a fight |
|---|---|---|
| Potion | Heal 8, 14, or 22, by its level | Heal 12, 18, or 26, by its level |
| Rope | Skip an obstacle, or monsters start tangled | Drag an enemy to the front |
| Scroll of Fireball | Monsters start immolated | 5 damage, sweeps, and immolates everyone it hits: 2 damage a turn for 3 turns, and each screams for 1 threat |
| Flash Powder | Monsters start blinded | Blinds one enemy, so its [clock](#clocks) stops for a turn |
| Bomb | Skip an obstacle | 9 damage, sweeps |
| Oil | You hit harder in that fight | Your attacks do 2 more damage for the rest of the fight |
| Throwing Knife | Monsters start bleeding | 6 damage to any enemy |
| Bandage | Heal 6 | Heal 2 a turn, for 5 turns |
| Waterskin | Clears a Strain | Lower your exertion by 4 |
| Flask of water | Skip a fire, or monsters start soaked | Soaks an enemy |
| Fused bomb | Monsters start with a lit fuse | Goes off after 2 turns |
| Healing flask (three uses) | Heal 5 | Heal 5 |

### Enemies

Each enemy repeats its plan in order. The Ogre, Ghoul, Drummer, Gravedigger, and Keepers always start with step one, and the rest start from a random one. The slow moves say how many turns they take, and how much damage [breaks](#clocks) them.

**Breaking something should take most of your effort while it's winding up.** With lower numbers, ordinary attacks broke nearly everything by accident, so nothing big ever landed.

| Enemy | Health | Attacks from | Plan |
|---|---|---|---|
| Rat | 6 | Front | 3 damage |
| Skeleton | 18 | Front | 8 damage, 14 damage (2 turns, breaks at 14), then 5 damage and a Daze if any gets through |
| Archer | 12 | Anywhere | 5 damage, then 12 damage (2 turns, breaks at 9) |
| Cutthroat | 14 | Front | 7 damage and bleeding, then slip behind everyone |
| Keeper's Hound | 13 | Front | 6 damage, then 4 damage and bleeding |
| Ogre | 46 | Front | 24 damage (3 turns, breaks at 30) |
| **The Bone King** | 60 | Anywhere | Raise a Skeleton, 20 damage (2 turns, breaks at 22), then 8 damage and a Daze |
| **The Drowned Abbess** | 55 | Anywhere | 8 damage, which hexes you, give you a Strain (2 turns, breaks at 20), then 13 damage |
| **The Furnace** | 75 | Anywhere | 32 damage (3 turns, breaks at 38) |

**Nothing in the row brings these yet.** They're here to show what enemies can do, and `scenarios/` plays them:

| Enemy | Health | Attacks from | Plan |
|---|---|---|---|
| Ghoul | 22 | Front | 7 damage, healing itself for what gets through, then 4 damage and a Fumble |
| Drummer | 12 | Anywhere | Beat a drum, so every other enemy hits harder while it lives, then 4 damage |
| Stalker | 16 | Front to pounce | 14 damage if any of your pips are [locked](#exertion), or 4 if none are |
| Gravedigger | 16 | Anywhere | Dig up a Skeleton, then 5 damage, which hexes you |

## The row

[The dungeon](dungeon.md) and [Threat and the Keepers](threat.md) explain the rules. This is only what the prototype adds or decides. It's here to find out **how exploring and combat affect each other**.

**Choose one of four dungeons.** In the terminal, that's `mise run play -- -delve crown`, or `chapel`, `forge` or `trial`.

**[The Trial](prototype.md#next-building-your-own-fights-idea)** has one level ending with the Bone King. The map still has guards, but the row has no random fixtures, boons or banes. You place the terrain yourself. It affects both adjacent fights. Hold it and it grows, costing as much threat as a monster. Place it beside no fight and it goes back into the deck unchanged.

**Try two plans for the same hand** with `mise run play -- -from scenarios/trial-two-plans.jsonl`. The two packs of Rats are together and the Skeletons come straight after the prize. That's 6 danger and 2 memories. Enter `back rats#6`, `put rats#6 7` and `put skeletons 5` to split the fights and leave gaps. Now you start every fight fresh, but the prize pays nothing.

Heavy silence counts the turns spent winding up before a hit lands. An Ogre takes three turns to attack, so it earns two bonuses. Thin air gives it another turn to wind up. Delaying the blow also adds a turn and still carries the usual damage penalty. Quick attacks have no wind-up, so they count the turns the fight has lasted instead: nothing on the first turn, one bonus on the second, and so on. Delaying one, or making it move forward first, gives it another.

**[The Descent](#the-descent)** has the same cards on a board of three floors.

**A fight starts when you walk into a monster,** with your real deck and belt. Your health, Strain, and items carry on from one fight to the next.

**The row decides who you fight, and what everyone starts with.** It only ever does it with [auras](auras.md), so combat knows nothing about rows. **[Example]**

| In the row | In the fight |
|---|---|
| A monster's level | [Something more they can do](#what-monsters-can-do) |
| The size of a group | More enemies |
| Monsters side by side | They fight together. Some pairs also give one of them an aura: Rats keep Skeletons knitting back together |
| Merged monsters | Everyone from each card, all at the highest level among them |
| Fire, or water | Monsters beside it start Burning, or Soaked |
| A noisy chest | Monsters beside it are a level higher |
| Treasure beside Rats | They're Greedy, and hit harder |
| A Rope, or a Holy Symbol | The monsters it's on lose their first turn, or take more damage |
| A Fine Sword | You hit harder for that fight |
| A Totem you [left standing](#remembering) | Monsters beside it are Watched, and take more from each hit |
| An uncovered Loose Floor | You start Off balance |
| Monsters on [a trap, or a shrine](#traps-and-boons) | You get its cards in your deck for that fight |
| Creeping Rust | You're Hexed until you rest |
| Deeper levels | Everyone hits harder |
| Sacrifices, and Keeper's Collars | The Keeper hits harder, or takes more damage |
| Monsters still in your hand when the Keeper comes | One from each of up to four cards fights beside him, without any abilities |

- **It works the other way too.** Making noise in a fight adds threat, so it brings the Keeper closer. That's 1 for each loud card, and 1 for each enemy that screams. A long fight adds nothing by itself.
- **A Flooded Room gives you a real Strain,** which stays in your deck. It's one whatever the room's level, and a higher level only means better treasure.
- **A Camping Kit clears Strain and heals you,** and heals 6 more for each fire beside it. A fire that's been put out doesn't count. **[Example]**
- **Treasure gives you gold, and items.** The items go into your hand at the end of the round, after the threat for what you're holding is counted. Gold does nothing yet.
- **What you'd meet is always shown before you walk.** It can't say what a fight will cost you, because that's up to you.
- **The Keeper is a card in a last row.** You can put tools on him, and cards around him.

### The Descent

**[The board test](prototype.md#then-a-board-of-three-floors-idea).** It works like The Trial, apart from this:

- **There are three floors of three places.** You walk each from left to right, and then take the stairs down. Stairs aren't a gap.
- **Terrain and prizes also reach the cards above and below them.** Everything else only affects what's beside it on the same floor, so monsters never join up across floors.
- **When you win a fight, any terrain touching it grows a level,** up to 3. Its danger has already been counted by then, so only later fights feel it. Terrain that touched a fight is still gone when the round ends.
- **The dungeon adds two monsters at the start of each round,** in random places. They're Rats, Skeletons, or an Ogre, and threat makes them worse like any others. You can move and merge them, but you can't set off with one in your hand. They add no threat.
- **A guard counts as one of the two, and so does the Bone King.** They both stand in the last place, and you can't move them.
- **If threat brings the Keeper early,** the dungeon's monsters you hadn't reached are gone, and don't go into your hand.
- **The deck has 5 monsters, 6 terrain, and 5 prizes.** Prizes pay 1, 2, or 3 memories at 6, 9, and 12 danger.

**[Example]** With Rats above Thin air, and Skeletons to the left of it, the Rats fight in level 1 Thin air, and the Skeletons in level 2.

### What monsters can do

[Levels and groups](dungeon.md#levels-and-groups-direction) explains why these are separate, and [Threat makes monsters worse](threat.md#threat-makes-monsters-worse-direction) says when threat raises each. The prototype uses the numbers there. **[Example]**

| Monster | Level 2 adds | Level 3 adds |
|---|---|---|
| Rats | **Gnawing:** you bleed if a bite gets through | **Underfoot:** the first bite to get through from each one puts a Fumble in your deck |
| Skeletons | **Knitting:** each heals 2 a turn | **Undying:** each gets back up once with half its health, unless you beat them all in the same turn |
| Ogre | **Crushing:** you're off balance if a hit gets through | **Furious:** breaking its attack doesn't leave it reeling, so it starts again straight away |
| Keeper's Hound | **Calling:** the first one adds 1 threat a turn | **Harrying:** your exertion goes up by 1 if a bite gets through |

- **Everyone who comes with them can do it too,** such as an Archer with the Skeletons.
- **Someone who gets back up does it as your turn starts,** so you see their plan before they act. The fight shows who's about to.

| Size | Rats | Skeletons | Ogre | Hound |
|---|---|---|---|---|
| 1 | 2 | 1 | 1 | 1 |
| 2 | 3 | 2 | And a Cutthroat | 2 |
| 3 | 4 | 2, and an Archer | And an Archer | 3 |
| 4 | 5 | 3, and an Archer | And another Cutthroat | 4 |
| 5 | 6 | 3, and 2 Archers | And another Archer | 5 |

- **A group is size 1, 2, or 3 when you first see it,** each as likely as the others. Only threat makes it bigger, so 4 and 5 are rare.
- **As many Skeletons climb out of an Open Grave as its level.**
- **A fight has room for nine.** Any more than that never come.

### Drawing your hand

**The deck only has things that take up a place in the row.** You never draw a tool, because [items are found, not drawn](dungeon.md#items-are-found-not-drawn-direction).

- **You draw until you're holding five cards that aren't tools,** but never past seven cards in all. So the more tools you hold, the less you're dealt.
- **You can hold two items in your hand,** as well as the tools on your belt. That counts tools, and cards you pack such as a Camping Kit or a Treasure Map.
- **You're never dealt an item you've no room for.** It stays where it is in the deck, and you get the next card instead. Taking back cards you'd set out can leave you with more than two, and you keep them.
- **You leave behind any tools you find and have no room for.** You're told how many before you walk, so you can use some first, or put them on your belt. You can't take an offered tool if you're full, either.
- **You start with the tools on your belt,** and find the rest in treasure. Each is picked at random from the dungeon's list.
- **You also pack a few cards that take up a place,** such as a Camping Kit. They're spread evenly over the levels.
- **If the deck runs out, the dungeon shuffles in its own cards again.** You don't get any of yours back.

### Traps and boons

These follow [Fighting on a trap](dungeon.md#fighting-on-a-trap-direction) and [Building on a boon](dungeon.md#building-on-a-boon-direction). **[Example]** The three numbers are for each level of the dungeon.

| In the background | If you leave it empty | If you fight there | With treasure there |
|---|---|---|---|
| Spike Trap | Lose 3, 5, or 7 health | 2 Spikes and a Spike Pit | Nothing |
| Loose Floor | You start your next fight this round off balance | 2 Loose Boards and a Trapdoor | Nothing |
| Tripwire | 4, 6, or 8 threat | 2 Trip Lines and a Snare | Nothing |
| Shrine | Heal 6, 9, or 12 | 2 Blessings | Nothing |
| Hidden Alcove | 15, 25, or 40 gold | The gold is added to what they leave behind | The treasure is worth that much more |

- **Anything else you put there covers it,** and nothing happens.
- **If monsters who fight together cover several, you get the cards from all of them.**
- **The alcove's gold is part of the treasure.** A Treasure Map doubles it, and fire halves it.
- **You see all of this before you walk,** in the place itself and in what's ahead.

### Cards from the ground

They're only in your deck for that fight, and each one works once. They aren't your own cards, so holding one doesn't give you any breath back, and nothing that helps your attacks helps them. **[Example]**

| Card | Cost | If you're still holding it when your turn ends |
|---|---|---|
| Spike | 1 | You take 4 damage |
| Loose Board | 1 | You're off balance |
| Trip Line | 1 | 3 threat |

**Playing one of these only gets rid of it.** Block doesn't help if it catches you, and it can kill you. That happens before the enemies act, and ending your turn by overexerting counts too. You can't discard one to clear a red card, or because your hand is too full.

| Card | Cost | On an enemy | Set in the line |
|---|---|---|---|
| Spike Pit | 1 | 4 damage | 12 damage |
| Trapdoor | 1 | Off balance | 4 damage, and tangled |
| Snare | 1 | [Delays](#clocks) them | 6 damage, and off balance |
| Blessing | 0 | It isn't aimed. Heal 4, and draw a card | |

- **You can set one [in the line](#cards-you-put-in-the-line).** Any empty rank will do, but to use one straight on an enemy, they have to be one of the first 2.
- **It goes off when you push, drag, or [Sidestep](#slipping-an-attack) someone there,** including anyone who gets swapped into that rank. Then it's gone.
- **Enemies who walk there by themselves don't set it off.** They can see it.

### The map

[The map](dungeon.md#the-map-direction) explains the idea. **Each dungeon has two levels, and each level has its own map,** drawn from the seed. You see all of it from the start.

- **You take four paths to cross it.** From the way in, there are three columns of stops, and then the stairs. The first two columns have two or three stops, and the third has one of each kind, so every map has a camp on it.
- **Paths go to the nearest stops in the next column,** and never back.
- **A path is 1, 2, or 3 rounds.** Half are 1, a third are 2, and the rest are 3. From a camp, they're always at least 2, so pressing on always saves you a round.
- **You draw a hand for each round, not for the map.** Whatever you're holding comes with you.

| Stop | When you arrive | On the way |
|---|---|---|
| Camp | Rest as often as you like, or press on, and your next path is a round shorter | One less fixed card in each row |
| Vault | Leave it, or open it for 40 gold and 2 items, and 10 threat. On level 2, that's 70 gold, 3 items, and 14 threat | Boons are 20% more likely |
| Crypt | You find what's in a vault on the same level, and it adds no threat | Banes are 20% more likely. In the last row, an Ogre is fixed in the last place, a level higher than the dungeon's level, or higher still if threat is |
| Stairs | You go straight down. On the last level, the Keeper is there | |

- **Rows have 1 fixed card on level 1, and 2 on level 2.** On the last two of your four paths, there's one more.
- **Each rest clears one Strain and adds 3 threat.** You can eat one thing as you rest, for [Well Rested](#well-rested) cards. Camps are the only place to stop and rest, so you can't do it between levels.

## The page

A web page in the spirit of **Caves of Qud**: a dark teal world, monospaced text, and small pixel pictures in two or three colours. There's no sound yet.

- **The map comes first.** Click a stop to set off for it, or press its number. Every path has a dash for each round, and the ones you can take are gold. While you're on the way, the top of the page counts down the rounds, and `M` shows the map again.
- **You plan the row with cards.** Drag them into place, or click one and then a place. `Enter` sets off, and then you can't change it.
- **Then you watch yourself walk it.** Your cards become a corridor of rooms, seen from the side. You go from room to room without pressing anything, and see what each one does to you.
- **You only stop when something needs you:** a fight, a card to choose, or something you could remember after a win. `Enter` hurries you along. Any other key stops you, and so does choosing something from your belt.
- **Fights are seen from the side too,** with you on the left. The two ranks that can hit you are tinted red. The corridor stays along the top, so you can see what's left.
- **In a fight,** click a card and then an enemy, or use the number keys, arrows, and Enter. Your belt is in a strip above your hand, on `Z` to `B`. Choosing a card shows what it would really do to each enemy.
- **Inspect an enemy by clicking it,** when you haven't chosen a card. You see its health, what it's doing and when that lands, what would break it, and what every aura on it does. `I` shows everyone in the line. It never shows what they'll do after that, or uses up anything.
- **When your hand is too full,** click the cards to discard, or use their numbers, then press `Enter`.
- **Each enemy has a square for every turn left** on something slow, and the damage that would break it. The row of numbers over your head is the total coming on each of the next four turns. Your block is already off this turn's number, which turns blue. How much you have is beside your health bar. Choosing a card also shows if it would break something.
- **The faded part of your health bar is what you'd lose if you ended your turn now.** A skull over your head means it would kill you. Both change as you play cards. [Forecasts](auras.md#forecasts) explains what's counted.
- **`End turn` says how much health you'd lose too,** and so does any card that would end your turn, by overexerting or because that's what it does. If it depends on who you aim it at, it gives both ends, such as `lose 5 to 24 health`.
- **If you fight with your feet, a sign over your head says how you're standing.** Green is fleet-footed, with how much you've breath to dodge. Yellow is out of breath. Red is flat-footed, and then any card that would get your footing back lights up, along with whoever you could use it on.
- **Press `?`** for all the keys.
- **`T` shows both trees,** what each talent does, what it leads to, and what you could take now. Until you've chosen a keystone, you can switch between them to see their paths. The button at the top says how many memories you have, and any keepsakes.
- **Anything you put in the line is drawn in its rank.** A strike is only a name with a `↯`, because it hasn't landed yet. With Shifting ground, there's a button for each thing you could move.
- **`View deck`, or `D`,** shows every card in your deck and what put it there, at any time. It never shows the order. During a fight it includes anything the fight added, such as a Daze, and marks what you've cleared.
- **The page is only sent what you know,** so it can't give away what's in the deck, or in the treasure.
- **Every run is recorded** in the same format as the headless runner. `New run` offers the same one again.
- **Close it whenever you like.** Your run is [saved](tech.md#saving), and it's there when you come back.

**How it works:** a small Go program serves the page to your own computer only. The page sends a command, and gets back what happened and how things stand now. **It never works out a rule itself,** so throwing it away later loses nothing. It's plain HTML, CSS, and JavaScript in `assets/page/`, with no framework or build step. `map.js` draws the map, `row.js` draws the row, `room.js` paints each of its rooms, `sprites.js` has the pictures as text, and `game.js` does everything else.

**To add a picture,** draw it in `sprites.js` with 12 rows of 12 characters, under the enemy's or item's `id`. For a card in the row, paint its room in `room.js`, under the card's `id`. A stop on the map works the same way. Monsters don't need one, because the room shows who's in it. Tests make sure nothing's been forgotten.

Headless fights cover testing. You can play on the page, or [in the terminal](tech.md#playing-in-the-terminal).

Always show what a card costs, and who it reaches, before it's played. Always show what ending your turn would cost you, too.

## Tests worth writing

Test the rules that are easy to get subtly wrong. Don't test every card. Write them as files in `scenarios/` where you can, and in Go only for things a single fight can't show, such as cards never vanishing over hundreds of random fights. **Search `scenarios/` for a rule's name before adding one,** because it may already be there.

**A few whole runs are recorded too,** as `scenarios/whole-run-*.jsonl`. They check that all the rules still work together, but say nothing about balance. [Tech](tech.md#recorded-runs) says what to do when one breaks.

## What to find out

**Playing is how we judge balance.** Write down answers after each session.

1. Did exertion make you stop and think, or did you just play everything? Did you ever hold back to catch your breath?
2. Did you ever overexert on purpose? Was it worth it? Did you see a lost turn coming, and stop in time?
3. Did you go out of your way to rest? Could you reach a camp when you needed one? Did you ever let yourself get exhausted on purpose?
4. Did you use your belt in fights, or save it for the row? Did you ever regret which one you spent it on?
5. Did you use your quick action most turns? Which use won most often?
6. Did you refill your belt with what you found, or stack it on cards straight away?
7. Did each talent change how you played, or only make you stronger? Did you ever pick a minor because of a major you had, or the other way round?
8. Could you tell which turn was going to hurt? What did you do with the quiet ones?
9. Did you block, break, delay, slip, dodge, and outrun attacks, or did one always win? Did you ever regret a delay?
10. Did the Brawler and the Shaman feel like different games? Did you ever open the other tree, and was it better than going further in your own?
11. Did the Keeper scare you, or did he only end the run?
12. How far into a run did your build start to work? Did you ever save up your memories? Did you find a keepsake in time for it to matter?
13. Did your bare hands' cards get in the way later on? Would you have thrown some out?
14. As the Striker, could you always tell what to do about each attack? Were groups hard in a way you could plan for, or only unfair? Did you hold back so you could dodge, and did you ever give up your footwork on purpose? How hard was it to get back?

[First prototype](prototype.md#what-to-look-for) has more questions, about the row and how it joins to fights.

**What would make us rethink the design**

- Players win most fights without touching their belt.
- Overexerting is always right, or never right.
- Every turn plays out the same way, whatever the enemies are planning.
