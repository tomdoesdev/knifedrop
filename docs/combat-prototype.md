# Combat prototype: technical plan

*Part of the [Knifedrop design](../DESIGN.md). This is the build plan for the first playable version of [combat](combat.md). The design documents say what we want. This one says exactly what to build first.*

**Goal:** play a run of fights and find out whether exertion, the satchel, quick actions, and building a deck are fun together.

Everything here is a prototype choice, not a design decision. If a rule feels wrong when you play it, change it.

## What's in and what's out

| In | Left out for now |
|---|---|
| Eight fights in a row, with rests between them, or [a dungeon with three floors](#the-test-dungeon) | Bosses, chests, chasms, the lantern bearer, events, fighting the Keeper, the town |
| Two adventurers with a class each, three weapons, three offhands, techniques, and finding gear | Growth, retiring, risen adventurers, spare gear |
| Exertion, Strain, Exhaustion, and Well Rested | Fleeing, enemies surprising you, hidden plans |
| The satchel, belt, item cards, Rummage, and dropping | Rearranging the belt, items with several charges |
| Oil and bandages applied to gear | Sound |
| Attention, and what it brings | Events and bells |
| Saving around fights, and after every step in the dungeon | Saving during a fight |

## Setup

The project uses **mise** for its tools and tasks. This goes in `mise.toml`:

```toml
[tools]
go = "1.27.4"

[tasks.headless]
description = "Run fights from JSON Lines files, or everything in scenarios/"
run = "go run ./cmd/headless"

[tasks.web]
description = "Play the prototype in your browser"
run = "go run ./cmd/web"

[tasks.bot]
description = "Let the bot play many runs and print a report"
run = "go run ./cmd/bot"

[tasks.test]
description = "Run all the tests"
run = "go test ./..."

[tasks.check]
description = "Vet and test before calling anything done"
run = ["go vet ./...", "go test ./..."]
```

Then `mise trust`, `mise install`, and `mise run web`.

| Folder | What's in it |
|---|---|
| `sim/` | All the rules. Imports nothing about screens or input |
| `headless/`, `cmd/headless/` | Runs fights from files and checks how they went, and saves the ones you play. See "Headless first" in [Tech](tech.md) |
| `scenarios/` | The fights we use as tests |
| `cmd/web/` | A simple web page for playing with the mouse |
| `bot/`, `cmd/bot/` | Plays many runs and prints a report |

The only dependency is gopher-lua, which runs the [content](content.md).

### Where the rules are

Everything in `sim/` is one package, because cards change fights and fights look up cards. The files split it up:

| To change | Look in |
|---|---|
| What happens in a turn, and in what order | `fight.go` |
| Playing and clearing cards, costs, and overexerting | `playing.go` |
| What cards can do to a fight, such as damage, block, and pushing | `actions.go` |
| Enemies and their turns, and who's in each fight | `enemies.go`, `enemy_turns.go`, `encounters.go` |
| Auras: what they are, and who has them | `auras.go`, `grants.go` |
| Items, gear, and weight | `items.go`, `gear.go`, `weight.go` |
| What's in your deck, and what put it there | `deck.go` |
| What a class does to gear, and learning techniques | `classes.go`, `techniques.go` |
| You, between fights: the run, resting, and saving | `person.go`, `run.go`, `save.go` |
| Exploring: walking, seeing, doors, stairs, and picking things up | `dungeon.go`, and `tiles.go` for the map itself |
| Enemies on the map, and the Keeper | `packs.go` |
| How floors are drawn from a seed | `dig.go` |
| What the player reads | `wording.go`, and the names and text in `content/` |
| How the Lua files are read | `content.go`, then `content_cards.go`, `content_auras.go`, `content_people.go`, and `content_dungeons.go` |
| What a script can see and do | `scripts_game.go`, and `scripts.go` for how they run |

**Why a web page:** the browser already handles text, hovering, and clicking, so we can spend the time on the rules. It's only for the prototype, and doesn't decide anything about the real game's engine.

## How the code fits together

The client sends a **command**. The simulation checks it, applies it, and returns a list of **events**. The client only shows what happened.

```go
type Square struct{ Col, Row int } // Row 0 is the front

type CardID string // which kind of card, such as "slash"

// Card is one particular card. Its cost, name, and so on are in its CardKind.
type Card struct {
	ID   CardID
	Num  int  // no two are the same
	Slot Slot // the gear it's on, so oil on a weapon changes its attacks
}

// Gear is one particular piece of gear, with its own cards.
type Gear struct {
	ID    string
	Num   int
	Slot  Slot
	Cards []Card
}

type Subject int // 0 is you, and each enemy has its own number

type Command struct {
	Kind    CommandKind
	Index   int    // which hand card, satchel item, or belt slot
	Target  Square // where it's aimed, if it needs a target
	Discard []int  // hand cards given up to clear a negative card
	On      Slot   // which gear to apply an item to
	Item    CardID // what to drop
}

type Event struct {
	Kind   EventKind
	Who    Subject // who it happened to, or who did it
	Card   Card    // which card, if it's about one
	Target Square
	Amount int
	Name   string
}

// Apply checks the command, changes the fight, and reports what happened.
// If the command isn't allowed, it returns an error and changes nothing.
func (f *Fight) Apply(c Command) ([]Event, error)
```

**Commands:** play a card, take an item, use an item card, use a belt item, use the active ability, Rummage, drop an item, clear a negative card, end the turn.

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
2. Gaps in the satchel row are filled.
3. If you overexerted last turn without killing anyone, this is a **winded turn**. The bar becomes 5, or your blocked pips if there are more, plus whatever you went over 10 by. You draw nothing.
4. Otherwise, the bar goes down by your adventurer's recovery, plus 1 for each card from your gear that you left unplayed last turn. It never goes below your blocked pips. Skip this in the first round.
5. Draw 5 cards, minus one for each Fumble in your hand, but always at least 2. If the draw pile runs out, shuffle the discard pile into it.

**Your turn**

- **Normal turn:** play cards, take items, and clear negative cards as often as you like, plus one quick action.
- **Winded turn:** one quick action, then end your turn. You can't take items.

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

### The satchel and quick actions

- Combat items are shuffled at the start of a fight, and five are shown.
- Taking one adds its attention and puts it straight in your hand. You can take several in a turn, but only use one.
- **One quick action a turn:** use an item card, use a belt item, use your active ability, Rummage, or drop something.
- Rummage puts the row on the bottom and shows five more, for 2 attention. If Rummage was your quick action, you can do it again that turn for 4, then 6, and so on.
- Item cards cost no exertion, whoever is in the way. If you don't use one, it's discarded with the rest of your hand, and can be drawn again.
- Used consumables are gone. Everything else goes back in your pack after the fight.
- Items applied to gear last until the fight ends. Each piece of gear holds one, and a new one replaces it. A bandage needs gear with block cards, so it can't go on a torch.
- **Losing an action** to Flash Powder uses it up for good. If the enemy was only going to move, its attack is still to come.

### Weight

- Add up your satchel items, belt items, rations, and idol. For every 2 over your comfortable load, rounded up, one pip is blocked, up to seven. Each pip after that shuffles a Strain into your deck as the fight starts.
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
| **Pip** | 2 | Five belt slots instead of three | The next item you take adds no attention | Marta's three, plus a Potion and a Throwing Knife |

Marta's blocked pips count as full, so a heavy load makes her hit harder. Pip's ability uses the quick action, so it's really for an item you'll take on a later turn.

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

| Item | Attention | Effect |
|---|---|---|
| Potion (two of them) | 1 | Heal 12 |
| Oil | 1 | Apply to your weapon: its attacks do 2 more damage |
| Bandage | 1 | Apply to your shield or armour: each of its block cards also heals 1 |
| Waterskin | 1 | Lower your exertion by 4 |
| Throwing Knife | 0 | 6 damage to any enemy, ignoring anyone in the way |
| Grappling Hook (reusable) | 0 | Drag an enemy to the front |
| Bomb | 3 | 9 damage to a row |

**Belt only:** Scroll of Fireball does 5 damage to a row and immolates everyone it hits: 2 damage a turn for 3 turns, and each screams for 1 attention. Flash Powder blinds one enemy, so it loses its next action. Belt items add no attention themselves.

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

**Not built:** using items while you explore, such as drinking a draught at a suspicious wall. The bot can't explore yet either, so **nothing here has been balanced.**

## Are these numbers sensible?

`mise run bot` plays every build with the same 60 seeds, in seven styles, and prints a report. This is how often it cleared all eight fights, give or take 13% for each build:

| Build | Normal | No satchel | Never overexerts | Often overexerts | Takes the idol | No techniques | Random techniques |
|---|---|---|---|---|---|---|---|
| Marta, rusty sword, shield | 80% | 8% | 0% | 5% | 78% | 48% | 82% |
| Marta, rusty sword, torch | 82% | 2% | 0% | 20% | 85% | 60% | 80% |
| Marta, hammer, shield | 97% | 33% | 0% | 17% | 90% | 78% | 95% |
| Marta, hammer, torch | 97% | 7% | 3% | 32% | 95% | 87% | 92% |
| Pip, rusty sword, shield | 32% | 0% | 0% | 0% | 37% | 22% | 32% |
| Pip, rusty sword, torch | 57% | 0% | 0% | 5% | 55% | 15% | 30% |
| Pip, hammer, shield | 88% | 13% | 0% | 7% | 90% | 45% | 65% |
| Pip, hammer, torch | 78% | 3% | 3% | 17% | 95% | 43% | 65% |
| **All** | **76%** | **8%** | **1%** | **13%** | **78%** | **50%** | **68%** |

`mise run bot -- -techniques` compares the techniques. Each is learned before the run, with no others, so luck with the offers can't matter. Give or take 10%:

| Gear | Nothing learned | With one technique |
|---|---|---|
| Marta, rusty sword | 54% | Riposte 61%, Judgement 75%, Hold the line 74% |
| Marta, hammer | 82% | Quake 98%, Sunder 90%, Counterweight 93% |
| Marta, shield | 63% | Wall 72%, Shove 85%, Rally 73% |
| Marta, torch | 73% | Ward light 80%, Dazzle 82%, Purge 88% |
| Pip, rusty sword | 18% | Blood price 26%, Wither 28%, Siphon 37% |
| Pip, hammer | 45% | Grave blow 72%, Blood smash 60%, Marrow 70% |
| Pip, shield | 33% | Pact 41%, Life tap 42%, Dark shell 39% |
| Pip, torch | 30% | Immolate 43%, Soul fire 42%, Ember drain 43% |

**What it suggests**

- **Techniques matter, and so does which you pick.** Choosing well wins 76% of runs, choosing at random 68%, and refusing them all 50%.
- **Every technique did better than learning nothing,** by 6 to 27 points. The smallest gains, such as Dark shell and Riposte, are within the margin of error.
- **A row attack on a hammer is the best thing to learn,** because a hammer has none of its own. Quake wins nearly every run for Marta.
- **When you overexert is nearly everything.** Never doing it wins 1% of runs, and doing it at every chance wins 13%.
- **The satchel may matter too much.** Without it, the bot wins 8%.
- **The idol isn't a burden yet.** Carrying it from fight two wins as often as leaving it. Greed is meant to have a price, so this needs another look.
- **The last fight does nearly all the killing.** Most of the other seven are only there to wear you down.
- **Marta is still stronger than Pip, and the hammer than the rusty sword.** The gap is widest for Pip with the sword. The rusty sword is meant to be bad, but perhaps not that bad.
- **How often you rest matters on a longer run.** In an older test of ten easier fights, give or take 3%, resting whenever it had 2 Strain won 89% of runs. Resting off every one won 84%, because the noise caught it in 7% of them. At 4 attention a rest instead of 3, that fell to 62%.
- **Well Rested is worth having.** In the same test, rations that did nothing but let you rest won 81%, and ones that gave 2 cards won 89%. Giving 3 or 5 won no more than 2.

**How far to trust it:** the bot adds up damage perfectly and never gets bored or greedy, so people will win less often. Trust the gaps between builds more than the win rates. It plans one turn at a time, so it's poor at saving things for later, hardly ever rummages, and can't tell us what's fun.

**Testing a change:** run it, change a number, run it again, and compare. Builds the change doesn't touch should stay exactly the same.

## Build order

Each step ends with something you can play or check. Don't start the next one until it works, and has scenarios for its new rules.

| Step | Build | Done when |
|---|---|---|
| **1. One fight** (built) | Git, mise, the card piles, playing cards, block, one Skeleton, and the headless runner | You can win or lose against a Skeleton |
| **2. Exertion** (built) | The bar, overexerting, winded turns, Strain, and clearing Fumble and Daze | Headless fights cover every rule about the bar |
| **3. The page** (built) | The fight so far on a simple web page, with cards you can hover over and click | You can play a whole fight with the mouse, and going all out feels powerful and risky |
| **4. Rows** (built) | The grid, reach costs, pushing, all four enemies and their plans, both weapons and offhands, and a choice of fights | Who you attack first is a real question |
| **5. Items** (built) | The satchel, item cards, dragging with the Grappling Hook, belt, Rummage, dropping, weight, and applying items to gear | You sometimes choose an item over a card |
| **6. The run** (built) | Several fights, resting, attention, the idol, and both adventurers | You can play a whole run, and someone else can play without help |
| **7. The bot** (built) | Many runs with a report of the numbers below | You can change a number and see what it does |
| **8. Classes and techniques** (built) | Class cards, learning techniques, finding gear, and a longer, harder run | The same sword plays differently for Marta and Pip, and no technique is always or never worth taking |

**From step 4 on, each step adds its rules to the simulation first, then to the page.** Play after every step, and play whole runs properly after step 6.

### The page

A web page in the spirit of **Caves of Qud**: a dark teal world, monospaced text, and small pixel pictures in two or three colours. There's no sound yet.

- **While you explore,** the map fills the page, and follows you. It's lit from where you're standing, and what you remember is dim. Press `M` to see the whole floor.
- **Walk with the keyboard,** or click somewhere to travel there. `X` explores for you. Both stop as soon as anything happens.
- **In a fight,** click a card and then an enemy, or use the number keys, arrows, and Enter. Choosing a card shows what it would really do to each enemy.
- **Press `?`** for all the keys.
- **`T` shows the techniques you're offered,** and what each could replace. `W` shows gear you're standing on, next to what you'd leave behind for it.
- **`View deck`, or `D`,** shows every card in your deck and what put it there, at any time. It never shows the order. During a fight it includes anything the fight added, such as a Daze, and marks what you've cleared.
- **The page is only sent what you know,** so it can't give away a fake wall, or someone round the corner.
- **Every run is recorded** in the same format as the headless runner.
- **Close it whenever you like.** Your run is [saved](tech.md#saving), and it's there when you come back.

**How it works:** a small Go program serves the page to your own computer only. The page sends a command, and gets back what happened and how things stand now. **It never works out a rule itself,** so throwing it away later loses nothing. It's plain HTML, CSS, and JavaScript in `cmd/web/page/`, with no framework or build step. `map.js` draws the dungeon, `sprites.js` has the pictures as text, and `game.js` does everything else.

**To add a picture,** draw it in `sprites.js` with 12 rows of 12 characters, under the enemy's `id`. A test makes sure nobody's been forgotten.

Headless fights cover testing, and the page covers playing.

Always show the full cost, including reach, before a card is played.

## Tests worth writing

Test the rules that are easy to get subtly wrong. Don't test every card. Write them as files in `scenarios/` where you can, and in Go only for things a single fight can't show, such as cards never vanishing over hundreds of random fights.

- **Same seed, same fight:** playing the same commands twice gives identical events.
- **Overexerting:** at 9 exertion, a card costing 4 ends the turn at 13. The winded turn sets the bar to 8, and Pip starts the turn after at 6.
- **Overexerting to win** still leaves a Strain, which is there in the next fight.
- **Blocked pips:** with 7 blocked, the bar never drops below 7. Dropping the idol lowers it by the pips freed.
- **Reach:** a back-row target costs 0, 1, or 2 extra, depending on who's in the way. Lunge never pays extra.
- **Pushing a Skeleton back** cancels its attack, and it spends its action moving.
- **A taken item** is in your hand straight away, and is discarded if you don't use it.
- **Fumble:** two in your hand means you draw three. You never draw fewer than two.
- **Illegal commands** return an error and change nothing.
- **Cards never vanish:** after every command, the total across all piles is what it should be.

## What to find out

Write down answers after each session. These matter more than the win rate.

1. Did exertion make you stop and think, or did you just play everything? Did you ever hold back to catch your breath?
2. Did you ever overexert on purpose? Was it worth it?
3. How often did you take an item? Did the attention put you off?
4. Did you use your quick action most turns? Which use won most often?
5. Did you ever draw two item cards at once, and did it feel bad?
6. Did oil or a bandage change how you played the rest of a fight?
7. Did Marta and Pip feel different with the same gear? Did you ever learn something because it fit your deck, and not because it was strong?
8. Did you take the idol? Did you regret it? And did you ever leave a better weapon behind, because of what you'd taught yours?
9. In the dungeon, did you ever sneak past someone, or creep up on them? Or did you fight everything?
10. Did the Keeper scare you, and did you get away?

**The bot's report** should cover: runs cleared, rounds per fight, attention at the end, items taken per fight, times overexerted, and how each quick action was spent.

**What would make us rethink the design**

- Players win most fights without touching the satchel.
- Overexerting is always right, or never right.
- Every turn plays out the same way, whatever the enemies are planning.
