# Building the look

*How to turn the mockups into the real game. Part of [the look](../look.md).*

**None of this is built.** It fits inside [Building the real game](../plan.md#building-the-real-game), which says when. This says how.

**The names of files, fields, and functions that don't exist yet are [Example]s.** So are all the cards and numbers.

## The three rules

1. **Lua says what a card does, and the game works out its face from that.** Nobody types a number or picks a symbol for a card.
2. **A card is put together from layers.** You can swap any of them, and the picture most of all, without touching the others.
3. **People are puppets.** An animation moves bones, and not drawings.

They're the same idea three times: **keep what something is apart from how it looks.** Then either one can change on its own.

## What we have already

| What | Where it is today |
|---|---|
| Cards, items, enemies, and conditions | Lua files in `assets/content/`, covered in [Content in Lua](../content.md) |
| What a card does | A list of [deeds](../content.md#deeds), such as `{ damage(3), delay(), block(3) }` |
| A sentence for each deed | `say`, in `sim/deeds.go`. That's how a card's text writes itself |
| What the player knows | `player.View`, which [every client draws from](../tech.md#what-the-player-knows) |
| What just happened | [Events](../tech.md#architecture-direction), in order. Each says who it's about and which card |

**So most of the work is already done.** The game writes a card's sentence from its Lua. Symbols are a second way of saying the same thing.

## Cards are made in Lua [Decided]

**A new card is one entry in a Lua file.** It works, and has a face, before anyone draws anything.

```lua
card { id = "headbutt", name = "Headbutt", cost = 1,
  on_use = { damage(3), delay(), block(3) } }
```

Change `damage(3)` to `damage(5)`, and the card says 5 the next time the game starts. There's no second place to change it, so the card can't be wrong about itself.

![How a card is put together](pictures/layers.png)

## A card's layers [Decided]

| Layer | Where it comes from | Who makes it |
|---|---|---|
| **Frame** | What kind of card it is, which is worked out from its deeds | Drawn once for each kind |
| **Picture** | A file named after the card's `id` | Drawn for each card |
| **Name** | `name` | Lua |
| **What it does** | `on_use`, and any other moments it has | Worked out |
| **Cost** | `cost`, and anything making it cheaper right now | Worked out |
| **Reach** | `reach` | Worked out |
| **Badges** | Loud, how many uses are left, or that it's a bonus card | Worked out |

- **A picture never has a number, a symbol, or a word in it.** It's only the art, and the game draws everything else on top.
- **To swap a picture, swap the file.** No Lua and no Go changes.
- **A card with no picture still works.** Its first symbol stands in, drawn big.
- **Frames, symbols, and coins are files too,** so the whole game can be given a new style without touching a card.
- **Letters are drawn by the game,** so a name can be translated.

**Everything uses the same layers.** Items, cards on the board, talents, and the sign over an enemy's head are the same parts, put together in different shapes.

### Where the files go

```text
assets/
  content/                 what things do, as now
  look/
    cards/headbutt.png     a picture for each card, by id
    frames/attack.png      a frame for each kind of card
    symbols/damage.png     a symbol for each thing that can happen
    coins/off_balance.png  a symbol for each condition, by id
    people/                puppets, covered below
```

Like all of `assets/`, they [ship next to the program](../tech.md#shipping-the-game-decided), and are read when it starts.

**`sim` never looks in `look/`.** How something is drawn can't change what it does, so new art can't break a rule or a recorded run.

## Symbols from code [Decided]

**Each deed says itself in symbols, right next to where it says itself in words.** In `sim/deeds.go`, a deed already has `say`. It gets a partner:

```go
"block": func(g *given) deed {
	q := g.amount("block")
	return deed{
		do:   some(q, yours((*Fight).gainBlock)),
		say:  words("%d block", q),       // there now
		show: signs(toYou, "block", q),   // new
	}
},
```

**A sign is a meaning and a number, and never a picture.** It says `block, 7`. The client decides that `block` is a blue shield. So `sim` still draws nothing, and the terminal can print the same signs as words.

```go
type Sign struct {
	Means string  // "damage", "block", "delay", or the id of an aura
	N     int     // 0 if it has no number
	Times int     // how many times, if it's more than once
	Coin  bool    // it stays on someone
	Good  bool    // for whoever has it
	Turns int     // how long it lasts
	Then  []Sign  // what comes after ▸
}
```

### From a list to lines

[How to read them](symbols.md#how-to-read-them-direction) has the rules for the player. These are the rules for the game:

1. **What you do to them shares a line,** in the order it's written.
2. **A coin gets its own line,** and so does each thing you do for yourself.
3. **Any moment but playing it starts with that moment's symbol, then ▸.** For example, `on_spring` is a trap symbol, ▸, and whatever's in the list.
4. **A condition brings its own numbers.** `apply("off_balance")` looks up how strong that is and how long it lasts, so changing it in `auras.lua` changes every card that gives it.

**We tried this.** `mockups/compose.js` reads Lua and writes the symbols using only these rules. We gave it all 45 fight cards in `assets/content/`, and compared the results with the cards we'd drawn by hand. Every one of them came out the same, except Rain. **That one was our mistake:** we'd left off how long its condition lasts. That's why nobody should be typing them.

It's only a sketch. The real one belongs in Go, where the Lua has already been read.

### What doesn't fit so easily

| What | What to do |
|---|---|
| **A card that's a script** can't be read, so it already needs its own `text` | It needs its own `signs` in Lua too, and loading fails without them. No card uses a script today |
| **A script's numbers** depend on the moment | Let `signs` be a function too, like the ones that work out a number |
| **A line that won't fit** | Loading warns if a card needs more than three lines. It's probably too complicated |
| **Effects that only change a rule,** the [markers](../plan.md) | One symbol each, found by id. The words are there when you hold on it |
| **A deed with no `show`** | Loading fails if a card uses it, the same as one with no `say` |

### Numbers that change during a fight

**The Lua number is where a card starts, and not always what it'll do.** `player.Card` already says how much is being added (`Bonus`), how much cheaper it is (`Cheaper`), and what it would do to each enemy (`Targets`).

- **The client puts the real number on the card,** and turns it green if it's gone up.
- **It never adds anything up itself.** If a number isn't in `player`, it goes there first. Then the terminal has it too.

### Enemies, conditions, and the board

- **An enemy's plan** uses the same signs. `Lands`, `Hits`, and `Breaks` in `player.Enemy` already say how high it hangs, how hard it hits, and what would snap it. Only the extras, such as what happens if it gets past your block, are still just a sentence.
- **A coin** comes from the aura: its symbol from its id, and its numbers from its effects.
- **Cards on the board** have deeds of their own in `sim/delve_deeds.go`, each with a `say`. They need a `show` as well.

## People are puppets [Direction]

**Each person is cut into parts, and each part is pinned to a bone.** Move the bones, and the paper follows. It suits the style, because cut paper is supposed to look jointed.

![A skeleton rig](pictures/rig.png)

Open `mockups/rig.html` in a browser to see it move.

### Four separate things

| | What it is | How many |
|---|---|---|
| **Rig** | Which bones there are, and what each hangs from | One for each body shape |
| **Skin** | The paper pinned to each bone | One for each person |
| **Pose** | How far each bone is turned | A handful for each rig |
| **Clip** | Which poses to move through, and how fast | A handful for each rig |

**A new enemy with a body we know only needs a skin.** Marta and the skeleton warrior in that picture have the same bones, the same eight poses, and different paper.

*Suggestion: four rigs would cover everyone we've drawn.*

| Rig | Who |
|---|---|
| **Person** | You, skeletons, goblins, cutthroats, the ogre, and most Keepers. The bones can be longer or shorter |
| **Beast** | Rats, hounds, and the stalker |
| **Robe** | Anyone whose legs you can't see, such as the mage and the drowned |
| **Lump** | Cinders and crawling hands. Two or three bones that squash and stretch |

### Pinned to a bone

- **What they're holding** is its own part, so anyone can be given a different sword.
- **Marks for the game to use:** over the head for the plan, on the chest for where hits land, and at the feet for the health bar. They move with the body.
- **Loose things,** such as a scarf or a cape, follow a little late. It's cheap, and makes everything feel alive.

### The clips everyone needs

| Clip | When |
|---|---|
| Standing | All the time. Slower breathing at rest, and faster as your pips fill |
| Winding up | A slow attack. **They hold this pose for as long as it takes,** so you can see it from their body as well as the sign |
| Hitting | Has one marked moment when it lands |
| Blocking, dodging, hurt | You mostly |
| Reeling | Their attack was broken |
| Walking, being pushed | Moving along the line |
| Dying | One each at most. Paper can simply fall over |

**A card can ask for a clip of its own,** such as a kick. If it doesn't, attacks use Hitting, and everything else uses a short gesture.

### From events to movement

**The rules finish first, and then the client plays back what happened.** An animation never decides anything.

| Event | What you see |
|---|---|
| `CardPlayed` | Your clip for that card starts |
| `EnemyHurt` | At the clip's marked moment: they flinch, the number pops up, and the sound plays |
| `EnemyWoundUp` | They move into the winding up pose, and stay there |
| `EnemyBroken` | The sign snaps, and they reel |
| `PlayerAttacked` | They hit. You block if `Blocked` stopped it all, and flinch if any got through |
| `AttackDodged` | They hit, and you lean out of the way |
| `EnemyPushed`, `EnemyDragged`, `EnemyMoved` | They slide or walk to `Target` |
| `EnemyDied` | They fall over |

- **Use `Who`, and never the name,** because there could be two Skeletons.
- **Clips can overlap, but the order can't change.** Three enemies hitting you should take one second, and not three.
- **You can always skip ahead.** Clicking finishes whatever's playing, and what's on the screen always ends up matching `player.View`.
- **An event the client doesn't know is skipped.** So a new rule can't break the art.

### What to make them with [Open]

**The rig in the mockup is about 70 lines, because nothing bends.** Each part is stiff, and only turns. That suits paper, and doesn't need an animation library: an engine only has to draw a picture, turned and moved.

| Option | For | Against |
|---|---|---|
| **Our own small format** (suggested) | Stiff parts only need turning. Rigs, poses, and clips could be Lua, like everything else | We'd need a way to pose people, even if it's only a page like `rig.html` with sliders |
| **[Spine](https://en.esotericsoftware.com/spine-runtimes)** | The best known tool for this. Parts can bend | You need [a licence to ship its runtime](https://en.esotericsoftware.com/spine-runtimes-license). We didn't find an official one for Go |
| **An open source editor,** such as [Rigby2D](https://alternativeto.net/software/rigby2d/about/) or [Bone 2D](https://github.com/iamgatz/Bone-2D/wiki) | Free, and saves JSON that we could read | We haven't tried them, or checked if they're looked after. We'd still write the part that plays it |

*Researched 2026-12-25 from search results only. Nothing here has been tested, and licences need checking before we choose.*

*Suggestion: start with our own, and only for the Person rig. If we find ourselves wanting parts that bend, look at the others then. Keep reading the file apart from playing it, so that changing our mind is cheap.*

**It doesn't decide the engine.** Ebitengine and raylib-go can both draw a picture turned to any angle.

## What order to build it in

Steps 1 and 2 don't need an engine, so they could start now.

1. **Give every deed a `show`,** and put the signs in `player.Card`. The terminal prints them, so you can check them without a client. *Done when:* every card has signs, and a test fails if one doesn't.
2. **The same for plans, conditions, and the board.** *Done when:* nothing the player sees is only a sentence.
3. **Draw one card from its layers** in the new engine, with no pictures. *Done when:* every card in the game can be shown on one screen, like [this sheet](pictures/cards.png).
4. **Add pictures by id.** *Done when:* you can drop a file in the folder, start the game, and see it.
5. **One rig and four clips:** standing, winding up, hitting, and hurt. Use it for you and one skeleton. *Done when:* a fight between them plays from events alone.
6. **Everyone else who's a Person,** then the other three rigs.

**Check that it feels good after step 5, before drawing anyone else.** It's the cheapest time to change our minds.

## How we'll know it's right

- **No card is missing its signs.** One test goes through all the content.
- **The numbers in the signs are the numbers in the sentence.** One test compares the two for every card, so neither can drift.
- **The usual [scenarios](../tech.md#headless-first-decided) still pass,** untouched. None of this is allowed to change a rule.
- **Every id in `look/` belongs to something.** A test finds pictures of cards that don't exist, and lists the cards that still need one.
- **Turning the art off changes nothing.** The game can be played through with the folder empty.

## Open questions

- **Which tool makes the puppets?** *Suggestion: our own small format first.* See [above](#what-to-make-them-with-open).
- **Where does a card say which clip it uses?** *Suggestion: a small Lua file in `look/`, so that what a card does and how it looks stay apart.*
- **Can someone change the art without starting the game again?** It'd make drawing much faster. *Suggestion: yes, but only while we're making it.*
- **Are the pictures shapes or pixels?** Shapes stay sharp at any size, but an engine may not draw them itself. *Suggestion: draw them as shapes, and save them as pictures at twice the size.*
- **How do you turn off movement?** Some people need to. *Suggestion: each clip jumps straight to its last pose, and signs still change.*
