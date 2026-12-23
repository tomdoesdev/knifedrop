# Combat prototype

*Part of the [Knifedrop design](../DESIGN.md). This is the first playable version of [combat](combat.md), and a small dungeon to fight in. The design documents say what we want. This one says exactly what the prototype does.*

**Goal:** play a run of fights and find out whether exertion, Rummage, quick actions, and building a deck are fun together.

Everything here is a prototype choice, not a design decision. If a rule feels wrong when you play it, change it.

## What's in and what's out

| In | Left out for now |
|---|---|
| Eight fights in a row, with rests between them, [a dungeon with three floors](#the-test-dungeon), or [a dungeon made of cards](#the-row) | Bosses, chests, chasms, the lantern bearer, events, fighting the Keeper, the town |
| Two adventurers with a class each, three weapons, three offhands, techniques, and finding gear | Growth, retiring, risen adventurers, spare gear |
| Exertion, Strain, Exhaustion, and Well Rested | Fleeing, enemies surprising you, hidden plans |
| Rummage, the belt, item cards, items with several uses, and dropping | Rearranging the belt |
| Oil and bandages applied to gear | Sound |
| Attention, and what it brings | Events and bells |
| Saving around fights, and after every step in the dungeon | Saving during a fight |

## Setup

The project uses **mise** for its tools and tasks. They're in `mise.toml`, and `mise tasks` lists them. To start, run `mise trust`, `mise install`, and `mise run web`.

| Folder | What's in it |
|---|---|
| `sim/` | All the rules. Imports nothing about screens or input |
| `headless/`, `cmd/headless/` | Runs fights from files and checks how they went, and saves the ones you play. See "Headless first" in [Tech](tech.md) |
| `scenarios/` | The fights we use as tests |
| `player/` | What the player can see, remember, and do. Every client starts from it |
| `cmd/play/` | The whole game in the terminal (`mise run play`) |
| `cmd/web/` | A simple web page for playing with the mouse |

The only dependency is gopher-lua, which runs the [content](content.md).

### Where the rules are

Everything in `sim/` is one package, because cards change fights and fights look up cards. The files split it up:

| To change | Look in |
|---|---|
| What happens in a turn, and in what order | `fight.go` |
| Playing and clearing cards, costs, and overexerting | `playing.go` |
| What cards can do to a fight, such as damage, block, and pushing | `actions.go` |
| Where enemies stand, on the grid or in ranks, and how they move | `grid.go` |
| Enemies and their turns, and who's in each fight | `enemies.go`, `enemy_turns.go`, `encounters.go` |
| Auras: what they are, and who has them | `auras.go`, `grants.go` |
| Items, gear, and weight | `items.go`, `gear.go`, `weight.go` |
| Cards that let you choose, such as Well Rested | `choosing.go` |
| What's in your deck, and what put it there | `deck.go` |
| What a class does to gear, and learning techniques | `classes.go`, `techniques.go` |
| You, between fights: the run, resting, and saving | `person.go`, `run.go`, `save.go` |
| Exploring: walking, seeing, doors, stairs, and picking things up | `dungeon.go`, and `tiles.go` for the map itself |
| Enemies on the map, and the Keeper | `packs.go` |
| [The row](#the-row): its cards, rounds, and threat | `delve_cards.go`, `delve.go` |
| Placing, stacking, merging, and sacrificing cards | `delve_place.go` |
| Walking the row, and what each card does to you | `delve_walk.go` |
| Who fights together, which auras everyone starts with, and the preview | `delve_row.go` |
| How floors are drawn from a seed | `dig.go` |
| What you could do now, what a card would do before you play it, and what ending your turn would cost | `legal.go`, `forecast.go` |
| What the player reads | `wording.go`, `delve_text.go`, and the names and text in `content/` |
| How the Lua files are read | `content.go`, then `content_cards.go`, `content_auras.go`, `content_people.go`, `content_dungeons.go`, and `content_delve.go` |
| What a script can see and do | `scripts_game.go`, and `scripts.go` for how they run |

**Why a web page:** the browser already handles text, hovering, and clicking, so we can spend the time on the rules. It's only for the prototype, and doesn't decide anything about the real game's engine.

## How the code fits together

The client sends a **command**. The simulation checks it, applies it, and returns a list of **events**. The client only shows what happened.

`Command` is in `sim/fight.go`, and `Event` is in `sim/event.go`. A command that isn't allowed returns an error and changes nothing.

**Rules for the code**

- **A thing isn't its definition.** Piles hold particular cards, each with a number, and the definitions live in one table. So the state is plain data that's easy to print, compare, and save, and one sword can change without changing every sword.
- **You exist outside the fight.** `Person` is your health, attention, gear, pack, lasting auras, and the cards that stay in your deck, such as Strain. A fight borrows those cards and your pack, and gives back what's left if you win.
- **All randomness comes from one seeded source per fight:** `rand.New(rand.NewPCG(seed, 0))` from `math/rand/v2`. Never use the global random functions, and never let the order of a Go map affect the rules.
- **Each fight's seed comes from the run's seed and the fight's number,** so a fight is the same however the last one went.
- **Cards, gear, items, adventurers, and enemies are Lua files,** covered in [Content in Lua](content.md). They only change the fight through a few helpers, such as `damage`, `gainBlock`, `push`, and `drag`.
- **Every fight you play is recorded in a file** the headless runner can read, so any bug or great moment can be replayed or turned into a test.
- **Sort a pile before shuffling it,** so the result depends on which cards are in it, not their order. Otherwise, playing one of two identical cards would change later draws.

## Exact rules

### A round

**Start of your turn**

1. Block goes to 0.
2. If you overexerted last turn without killing anyone, this is a **winded turn**. The bar becomes 5, or your blocked pips if there are more, plus whatever you went over 10 by. You draw nothing.
3. Otherwise, the bar goes down by your adventurer's recovery, plus 1 for each card from your gear that you left unplayed last turn. It never goes below your blocked pips. Skip this in the first round.
4. Draw 5 cards, minus one for each Fumble in your hand, but always at least 2. If the draw pile runs out, shuffle the discard pile into it.
5. Anything you took by rummaging last turn joins your hand, even on a winded turn. It never lowers how many you draw.

**Your turn**

- **Normal turn:** play cards and clear negative cards as often as you like, plus one quick action.
- **Winded turn:** one quick action, then end your turn. That can be an item you took last turn, or another Rummage.

**End of your turn:** discard your hand, except Fumbles.

**Enemies act** one at a time, from the front row to the back, and left to right. Then each one shows its next plan.

### Exertion

- The bar holds 10, and starts each fight at your blocked pips. After each card, check whether it has reached 10. A card that costs nothing never overexerts you.
- If it has: the card **happens twice**, a Strain goes on top of your draw pile, and the turn ends. The next turn is a winded turn.
- **If that card kills an enemy, you keep your breath:** the next turn is a normal one. You still get the Strain, the turn still ends, and anyone left still acts.
- The second time follows the enemy it was aimed at, even if the first one moved them. If they're dead, only the rest of a row can still be hit. It's still one card, so it costs exertion once and is only loud once.
- **This still counts if the card wins the fight.** You keep the Strain.
- **Ending your turn clears one Strain** from your hand, if at least 2 cards from your gear are still unplayed. Not on the turn you overexert, and not while you hold a Worn Out.
- **After a win, each Strain in your hand, draw pile, or discard pile stays in your deck** for the next fight.
- **Win with 5 Strain or more, and you lose all of it and gain a stack of Exhausted.** Each stack takes 20% (10) off your maximum health, and puts a Worn Out in your deck in every fight. It lasts for the whole run. If your health is above the new maximum, it drops to match.
- **The fifth Exhaustion kills you,** even if you won the fight.

### Rows and targets

- The grid is three columns by three rows. Each occupied square in the same column, closer to you than the target, adds 1 exertion.
- A card that hits a whole row costs the same as aiming at the enemy you pick in it.
- **Push** moves an enemy back one row. **Drag** moves it to the front of its column. If the square is taken, the two enemies swap.
- **Enemies move** to the row they want in one action, using their own column if it's free, or the nearest free one, preferring the left. If the row is full, they wait.
- If you move an enemy to a row its attack can't be used from, the attack is cancelled and its plan becomes "move". It hasn't used the attack up, so it comes once the enemy is back in place.
- **An enemy at the very back can't be pushed further.** Only the card's damage counts.

### Ranks

Fights in [the row](#the-row) are seen from the side, so there's no grid. **Enemies stand in single file instead, in six ranks,** with rank 1 closest to you. The numbers are all placeholders. Everything else works as it does above, apart from this:

| On the grid | In ranks |
|---|---|
| Has to be in the front row | Has to be in rank 1 or 2 |
| Each enemy in the same column, closer to you, adds 1 exertion | The first one is free, then each enemy in the way adds 1 |
| Hits a whole row | Hits your target, and the ranks either side |
| Push moves it back a row | Push moves it back two ranks |
| Drag moves it to the front of its column | Drag swaps it into rank 1 |
| Slips to the back row | Slips behind everyone |

- **A gap stays open until someone fills it.** Stepping up takes an enemy its whole turn, so killing or pushing one at the front buys you time.
- **Anyone past rank 6 waits.** They can't act, and you can't aim at them. They join at the back when there's room. A fight can have nine enemies in all.
- **The Keeper never waits.** If he'd be too far back, he takes rank 6.

### Rummage and quick actions

- **One quick action a turn:** use an item card, use a belt item, use your active ability, Rummage, or drop something.
- **Rummage** shows the next three combat items from your pack, or all of them if there are fewer. You have to take one, or nothing, before you do anything else. What you take is set aside until your next turn, and the rest are shuffled. If you take nothing, those three go to the back, in the same order. You can't rummage in an empty pack.
- Taking an item adds 2 attention, then 4, 7, 11, and so on, going up by one more each time. It starts from 2 again in the next fight. Taking nothing adds none, and doesn't make the next one louder. Pip's ability makes the next item you take silent, but it still counts.
- Item cards cost no exertion, whoever is in the way. If you don't use one, it's discarded with the rest of your hand, and can be drawn again.
- Using an item spends one of its uses, and most only have one. After its last use, it's gone. Until then, it goes to your discard pile, or stays on your belt if that's where it was. What's left goes back where it came from after the fight. The Grappling Hook never runs out.
- Items applied to gear last until the fight ends. Each piece of gear holds one, and a new one replaces it. A bandage needs gear with block cards, so it can't go on Pip's torch. It can go on Marta's, because Beacon blocks.
- **Losing an action** to Flash Powder uses it up for good. If the enemy was only going to move, its attack is still to come.

### Weight

- Add up the combat items in your pack, belt items, rations, and idol. For every 2 over your comfortable load, rounded up, one pip is blocked, up to seven. Each pip after that shuffles a Strain into your deck as the fight starts.
- If you use or drop something mid-fight, work it out again. The bar goes down by the number of pips you free.
- Dropped items come back if you win.

### Negative cards

| Card | What it does | How to clear it |
|---|---|---|
| Fumble | Can't be played. Stays in your hand, and you draw one fewer card | Discard attack cards costing 3 or more in total |
| Daze | Can't be played | Discard any one other card you could play |
| Strain | Can't be played. Stays in your deck between fights | End your turn with 2 of your cards unplayed, rest, or use a Well Rested |
| Worn Out | Can't be played. While you hold it, cards you leave unplayed recover nothing | Discard any two other cards you could play |

You can't clear one negative card by giving up another. A Strain can't be cleared by discarding. An item card can help clear a Daze or a Worn Out, but isn't an attack, so it can't clear a Fumble. Clearing costs no exertion or quick action. The negative card goes to the graveyard, and the cards you gave up go to the discard pile.

### Well Rested

- A ration gives you 2, and a luxurious ration 4. They cost no exertion, and you choose one thing: find 2 cards in your draw pile, clear a Strain from your hand, draw pile, or discard pile, or heal 8.
- If your draw pile has only one card, you find that one. If it's empty, you can't choose to find.
- **Playing one uses it up for good.** If you don't, it's discarded as usual, and stays in your deck between fights.
- It doesn't count as one of your gear's cards, for getting your breath back or for clearing a Strain.

## Starting content

You start with 50 health, a comfortable load of 16, and 3 rations.

### Adventurers

| | Recovery | Passive | Active ability, once per fight | Belt |
|---|---|---|---|---|
| **Marta** | 1 | Attacks do 1 more damage for every 4 full pips, counted before paying for the card | Lower your exertion by 4 | Potion, Scroll of Fireball, Flash Powder |
| **Pip** | 2 | Five belt slots instead of three | The next item you take by rummaging is silent | Marta's three, plus a Potion and a Throwing Knife |

Marta's blocked pips count as full, so a heavy load makes her hit harder. Pip's ability uses the quick action, so it's for a Rummage on a later turn. The more you've taken already, the more it saves.

### Classes and techniques

Marta is a **Guardian**, and Pip is a **Warlock**. [Adventurers](adventurers.md#classes-direction) explains classes, and [Gear and your deck](gear-and-deck.md#techniques-direction) has the rules for techniques. These are the prototype's cards, all **[Example]**s:

| Gear | Guardian's card | Guardian's techniques | Warlock's card | Warlock's techniques |
|---|---|---|---|---|
| **Sword** | Guarded slash (cost 2, 4 damage, 3 block) | Riposte, Judgement, Hold the line | Drain (cost 3, 8 damage, heal 3) | Blood price, Wither, Siphon |
| **Hammer** | Braced blow (cost 3, 6 damage, 4 block) | Quake, Sunder, Counterweight | Soul crush (cost 3, 7 damage, heal 3) | Grave blow, Blood smash, Marrow |
| **Shield** | Cover (cost 1, 4 block) | Wall, Shove, Rally | Bone ward (cost 2, 6 block, heal 2) | Pact, Life tap, Dark shell |
| **Torch** | Beacon (cost 2, 3 damage, 4 block) | Ward light, Dazzle, Purge | Hellfire (cost 1 and 1 health, 5 damage, burning) | Immolate, Soul fire, Ember drain |

- **Offers come after your 2nd, 4th, and 6th wins,** and last until your next fight.
- **Some cards cost health,** once, even if they happen twice. You can't play one with your last health.
- **If you swap gear before choosing,** you can only learn what works with what you hold now.

### Gear

Pick one weapon and one offhand. Everyone wears the same armour and charm. Your class card takes the place of one Slash, Smash, Block, Jab, or Parry.

| Gear | Cards |
|---|---|
| **Rusty sword** | 2 Slash (cost 2, 6 damage), Cleave (cost 4, 7 damage to a row), Fumble |
| **Hammer** | 2 Smash (cost 4, 11 damage, loud), Crush (cost 3, 7 damage), Barge (cost 2, 4 damage and push) |
| **Shield** | 2 Block (cost 2, 7 block), Bash (cost 1, 3 damage, 3 block, and off balance) |
| **Torch** | 2 Jab (cost 1, 4 damage), Sweep (cost 3, 3 damage to a row and burning, loud) |
| **Longsword**, only found | 2 Slash, Cleave, Thrust (cost 2, 5 damage, ignores enemies in the way) |
| **Buckler**, only found | 2 Parry (cost 1, 5 block), Bash |
| **Leather armour** | 2 Brace (cost 1, 4 block), Hunker (cost 3, 11 block) |
| **Duellist's ring** | Focus (cost 1, draw a card), Lunge (cost 2, 5 damage, ignores enemies in the way) |

### Items

Everything weighs 1, except the idol, which weighs 10. That's heavier than the example in [Items](items.md), because at 5 you could carry it for free by the time you found it.

| Item | Effect |
|---|---|
| Potion (two of them) | Heal 12 |
| Oil | Apply to your weapon: its attacks do 2 more damage |
| Bandage | Apply to your shield or armour: each of its block cards also heals 1 |
| Waterskin | Lower your exertion by 4 |
| Throwing Knife | 6 damage to any enemy, ignoring anyone in the way |
| Grappling Hook (reusable) | Drag an enemy to the front |
| Bomb | 9 damage to a row |

**Belt only:** Scroll of Fireball does 5 damage to a row and immolates everyone it hits: 2 damage a turn for 3 turns, and each screams for 1 attention. Flash Powder blinds one enemy, so it loses its next action. Belt items add no attention themselves.

**Only in the dungeon:** a Healing flask heals 5, and has three uses.

### Enemies

Each enemy repeats its plan in order, starting from a random step. The Ogre, Ghoul, Drummer, and Gravedigger always start with step one.

| Enemy | Health | Attacks from | Plan |
|---|---|---|---|
| Skeleton | 18 | Front | 8 damage, 8 damage, then 5 damage and a Daze if any gets through |
| Archer | 12 | Any row | 5 damage, take aim, then 12 damage |
| Cutthroat | 14 | Front | Move to the front, then 7 damage and bleeding, and slip to the back row |
| Ogre | 46 | Front | Raise club, then 18 damage |
| Ghoul | 22 | Front | 7 damage, healing itself for what gets through, then 4 damage and a Fumble |
| Drummer | 12 | Any row | Beat a drum, so every other enemy hits harder while it lives, then 4 damage |
| Stalker | 16 | Front to pounce | 14 damage if you're winded, or 4 if you aren't |
| Gravedigger | 16 | Any row | Dig up a Skeleton, then 5 damage, which hexes you |

### The eight fights

| Fight | Front row | Back row |
|---|---|---|
| 1 | Skeleton | Archer |
| 2 | Skeleton | Cutthroat, Archer |
| 3 | Two Skeletons | Cutthroat |
| 4 | Two Skeletons | Archer, Cutthroat |
| 5 | Ogre, Skeleton, Cutthroat | Archer |
| 6 | Ghoul, Skeleton | Cutthroat, Drummer |
| 7 | Ghoul, Stalker, Skeleton | Gravedigger, Archer |
| 8 | Ogre, Ghoul | Drummer, Archer |

Fill columns from the left in each row. If the back row is full, use the middle one. That puts back-row enemies behind front-row ones, so reach matters from the first fight.

- **After each fight,** rest or carry on. Each rest clears one Strain, and adds 3 attention every time. You can eat one thing as you rest, for [Well Rested](#well-rested) cards.
- **After fights two, four, and six,** you can learn a [technique](#classes-and-techniques).
- **After fight two,** you're offered the golden idol. Leaving with it is a better win, but it can block up to four pips for Marta or five for Pip, who carries more. You can drop it mid-fight.

### Attention

Attention starts at 0 and carries over between fights.

| What happens | Attention |
|---|---|
| Start a fight | +3 |
| Each round after the fifth | +1 |
| Play a loud card | +1 |
| Rest | +3 |

Without a full dungeon, attention needs a stand-in price, or items would be free. **Each time it passes 25, 50, or 75, the next fight has an extra Cutthroat, and winning it gives you a Potion.** At 100, the run ends, or [the hunt begins](#the-test-dungeon) if you're in the dungeon.

- **You always know before you go on.** The 3 attention for starting a fight is added after counting who's waiting, so it can only bring someone to the fight after.
- **Extra enemies fill the back row,** then the middle.
- **In a run of fights, reaching 100 ends it straight away,** even in the middle of a fight. Winning the last fight first still counts as getting out.

## The test dungeon

Three floors, drawn from the seed, so every run is a new place. It's what you get when you open the page. [The dungeon](dungeon.md#movement-direction) has the ideas behind it. These are the prototype's own choices, and all the numbers are **[Example]**s.

**The goal:** find the golden idol, behind an iron door on the lowest floor, and carry it back up and out. Or leave whenever you like, with whatever you have.

**Seeing**

- **Your light reaches 7 tiles.** A brazier lights 5 around it, and you can see that from anywhere in line with it.
- **Lines of sight work both ways.** If someone could see you, you could see them, given enough light.
- **A door swings shut behind you,** and hides what's past it.

**Enemies**

- **They notice you from 6 tiles, plus 1 for each attention level.** Someone asleep only notices you within your attention level, so at first you can walk right up to them.
- **Attack someone asleep,** and their whole pack loses its first turn. Anyone your attention drew doesn't.
- **Once they notice you, they're as fast as you are.** They lose you after 4 turns without seeing you. If they're only wandering, they move every other turn.
- **They don't use stairs,** and can't open iron doors.
- **A pack's fight is dealt the same,** whenever you meet it. You can't leave it until it's won.

**Getting around**

- **A locked iron door** opens if you have the effect it needs. If you don't, you can bash it down for 5 attention, which also wakes everyone within 12 tiles.
- **A fake wall** is just a wall until you can see through illusions. The game never admits it's there.
- **A door you've been through stays open,** so putting down the key or the gem can't trap you.
- **You can pick things up and put them down for free,** but it takes a turn. Taking the idol adds 20 attention, and wakes everyone within 20 tiles.
- **Each floor has a piece of gear lying around:** a buckler, then a longsword, then a hammer or a torch. Swapping takes a turn, and leaves your old one there. You can come back for it.
- **Resting takes 10 turns,** and you can't do it with anyone awake in sight. It costs its attention every time.
- **A shrine takes away 15 attention, once.** Resting there is always quiet.

**The Keeper**

- **At 100 attention, he comes in** by the stairs furthest from you. You can always see where he is.
- **He takes one step for each of yours,** and two for each round you spend fighting. Doors, iron, and fake walls don't slow him down.
- **He follows you by the stairs,** as far behind as he was.
- **If he reaches you, the run is over.** You can't fight him yet.

**Not built:** using items while you explore, such as drinking a draught at a suspicious wall. **Nothing here has been balanced either.**

## The row

The dungeon phase from the [rewrite pitch](rewrite-pitch.md), joined to the fights above. It's here to find out **how exploring and combat affect each other**. Choose a dungeon that starts with "The row" on the page, or run `mise run play -- -delve crown`. The pitch explains the rules. This is only what the prototype adds or decides.

**A fight starts when you walk into a monster,** with your real deck, belt, and pack. Enemies stand in [ranks](#ranks). Your health, Strain, and items carry on from one fight to the next.

**The row decides who you fight, and what everyone starts with.** It only ever does it with [auras](auras.md), so combat knows nothing about rows. **[Example]**

| In the row | In the fight |
|---|---|
| A card's level | More enemies |
| Monsters side by side | They fight together. Some pairs also give one of them an aura: Rats keep Skeletons knitting back together |
| Merged monsters | One more enemy for each card, and an aura: Rats swarm, Skeletons heal, Ogres are enraged, and Hounds raise threat |
| Fire, or water | Monsters beside it start Burning, or Soaked |
| A noisy chest | Monsters beside it are a level higher |
| Treasure beside Rats | They're Greedy, and hit harder |
| A Rope, or a Holy Symbol | The monsters it's on lose their first turn, or take more damage |
| A Fine Sword | You hit harder for that fight |
| An uncovered Loose Floor | You start Off balance |
| Creeping Rust | You're Hexed until you rest |
| Deeper levels, and high threat | Everyone hits harder |
| Sacrifices, and Keeper's Collars | The Keeper hits harder, or takes more damage |
| Monsters still in your hand when the Keeper comes | Up to four of them fight beside him |

- **It works the other way too.** Threat is the same number as [attention](#attention), so noise in a fight brings the Keeper closer.
- **A Flooded Room gives you real Strain,** which stays in your deck.
- **Treasure gives you gold, and items for your pack.** Gold does nothing yet.
- **What you'd meet is always shown before you walk.** It can't say what a fight will cost you, because that's up to you.
- **The Keeper is a card in a last row.** You can put tools on him, and cards around him.

**Left out for now:** choosing what to pack, a party, [affixes](rewrite-pitch.md#affixes-direction), [the Keeper's chest](rewrite-pitch.md#the-keepers-chest-direction), and leaving early.

## The page

A web page in the spirit of **Caves of Qud**: a dark teal world, monospaced text, and small pixel pictures in two or three colours. There's no sound yet.

- **You plan the row with cards.** Drag them into place, or click one and then a place. `Enter` sets off, and then you can't change it.
- **Then you watch yourself walk it.** Your cards become a corridor of rooms, seen from the side. You go from room to room without pressing anything, and see what each one does to you.
- **You only stop when something needs you:** a fight, a card to choose, or a technique to learn. `Enter` hurries you along. Any other key stops you, and so does choosing something from your belt.
- **Fights in the row are seen from the side too,** with you on the left. The two ranks that can hit you are tinted red. The corridor stays along the top, so you can see what's left.
- **While you explore on foot,** the map fills the page, and follows you. It's lit from where you're standing, and what you remember is dim. Press `M` to see the whole floor.
- **Walk with the keyboard,** or click somewhere to travel there. `X` explores for you. Both stop as soon as anything happens. They go around anyone you remember sleeping, not only those you can see.
- **In a fight,** click a card and then an enemy, or use the number keys, arrows, and Enter. Choosing a card shows what it would really do to each enemy.
- **The faded part of your health bar is what you'd lose if you ended your turn now.** A skull over your head means it would kill you. Both change as you play cards. [Forecasts](auras.md#forecasts) explains what's counted.
- **Press `?`** for all the keys.
- **`T` shows the techniques you're offered,** and what each could replace. `W` shows gear you're standing on, next to what you'd leave behind for it.
- **`View deck`, or `D`,** shows every card in your deck and what put it there, at any time. It never shows the order. During a fight it includes anything the fight added, such as a Daze, and marks what you've cleared.
- **The page is only sent what you know,** so it can't give away a fake wall, or someone round the corner.
- **Every run is recorded** in the same format as the headless runner.
- **Close it whenever you like.** Your run is [saved](tech.md#saving), and it's there when you come back.

**How it works:** a small Go program serves the page to your own computer only. The page sends a command, and gets back what happened and how things stand now. **It never works out a rule itself,** so throwing it away later loses nothing. It's plain HTML, CSS, and JavaScript in `cmd/web/page/`, with no framework or build step. `map.js` draws the dungeon, `row.js` draws the row, `room.js` paints each of its rooms, `sprites.js` has the pictures as text, and `game.js` does everything else.

**To add a picture,** draw it in `sprites.js` with 12 rows of 12 characters, under the enemy's `id`. For a card in the row, paint its room in `room.js`, under the card's `id`. Monsters don't need one, because the room shows who's in it. Tests make sure nothing's been forgotten.

Headless fights cover testing. You can play on the page, or [in the terminal](tech.md#playing-in-the-terminal).

Always show the full cost, including reach, before a card is played. Always show what ending your turn would cost you, too.

## Tests worth writing

Test the rules that are easy to get subtly wrong. Don't test every card. Write them as files in `scenarios/` where you can, and in Go only for things a single fight can't show, such as cards never vanishing over hundreds of random fights. **Search `scenarios/` for a rule's name before adding one,** because it may already be there.

**A few whole runs are recorded too,** as `scenarios/whole-run-*.jsonl`. They check that all the rules still work together, but say nothing about balance. [Tech](tech.md#recorded-runs) says what to do when one breaks.

## What to find out

**Playing is how we judge balance.** Write down answers after each session.

1. Did exertion make you stop and think, or did you just play everything? Did you ever hold back to catch your breath?
2. Did you ever overexert on purpose? Was it worth it?
3. How often did you rummage? Did the attention put you off, was the item still useful a turn later, and how often did you take nothing?
4. Did you use your quick action most turns? Which use won most often?
5. Did you ever have two item cards in your hand at once, and did it feel bad to use only one?
6. Did oil or a bandage change how you played the rest of a fight?
7. Did Marta and Pip feel different with the same gear? Did you ever learn something because it fit your deck, and not because it was strong?
8. Did you take the idol? Did you regret it? And did you ever leave a better weapon behind, because of what you'd taught yours?
9. In the dungeon, did you ever sneak past someone, or creep up on them? Or did you fight everything?
10. Did the Keeper scare you, and did you get away?

**What would make us rethink the design**

- Players win most fights without rummaging.
- Overexerting is always right, or never right.
- Every turn plays out the same way, whatever the enemies are planning.
