# Building the look

*How the real game draws itself. Part of [the look](../look.md).*

**It's built, and you can play a whole run in it with `mise run game`.** [What's missing](#whats-missing) is at the end.

![A fight in the real game](built/fight.png)

## The three rules

1. **Lua says what a card does, and the game works out its face from that.** Nobody types a number or picks a symbol for a card.
2. **A card is put together from layers.** You can swap any of them, and the picture most of all, without touching the others.
3. **People are puppets.** An animation moves bones, and not drawings.

They're the same idea three times: **keep what something is apart from how it looks.** Then either one can change on its own.

## Where it all is

| What | Where |
|---|---|
| What everything means, in signs | `sim/signs.go`, `sim/plan_signs.go`, and `sim/delve_signs.go` |
| What the player can see, signs and all | `player/`, which [every client draws from](../tech.md#what-the-player-knows) |
| Colours, poses, and clips, without drawing anything | `look/` |
| The game itself: drawing, the mouse, and playing back what happened | `cmd/game/` |
| Every picture, puppet, and font | `assets/look/` |
| What turns the drawings into those pictures | `docs/look/bake/`, with `mise run art` |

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
| **Range** | `range` | Worked out |
| **Badges** | Loud, how many uses are left, or that it's a bonus card | Worked out |

- **A picture never has a number, a symbol, or a word in it.** It's only the art, and the game draws everything else on top.
- **To swap a picture, swap the file.** No Lua and no Go changes.
- **A card with no picture still works.** Its first symbol stands in, drawn big.
- **A card you can put [in the line](../rules.md#cards-you-put-in-the-line) has a second picture,** of what's there once you have. Without one, a small copy of the card stands in.
- **Frames, symbols, and coins are files too,** so the whole game can be given a new style without touching a card.
- **Letters are drawn by the game,** so a name can be translated.

**Everything uses the same layers.** Items, cards on the board, talents, and the sign over an enemy's head are the same parts, put together in different shapes.

### Where the files go

```text
assets/look/
  look.json                colours, and which clip each card uses
  cards/headbutt.png       a picture for each card, by id
  placed/spike_pit.png     what's standing there once a card's in the line, by the card's id
  rooms/  items/           the same, for cards on the board and for items
  frames/                  a frame for each kind of card
  symbols/damage.png       a symbol for each thing that can happen
  coins/off_balance.png    a symbol for each aura, by id
  people/skeleton/         one person's parts, and what each hangs from
  people/you.json          the poses and clips for you, and foe.json for everyone else
  halls/  doors/  map/  stops/  board/    everything behind them
  fonts/                   the letters, and their licence
```

Like all of `assets/`, they [ship next to the program](../tech.md#shipping-the-game-decided), and are read when it starts.

**`sim` never looks in `look/`.** How something is drawn can't change what it does, so new art can't break a rule or a recorded run.

### Changing the art

**The drawings are the shapes in the mockups.** `mise run art` draws each one with Chrome, and saves it as a picture. It only takes a few seconds, and needs Bun and Chrome. Playing the game needs neither.

You can also put any picture of your own in the folder. `mise run art` would replace it with the drawing of the same name, so take that drawing out of the mockups too.

## Symbols from code [Decided]

**Each deed says itself in signs, right next to where it says itself in words.** They're `say` and `show`, in `sim/deeds.go`.

**A sign is a meaning and a number, and never a picture.** It says `block, 7`. The client decides that `block` is a blue shield. So `sim` still draws nothing, and the terminal prints the same signs as words: type `signs` in `mise run play`.

### From a list to lines

[How to read them](symbols.md#how-to-read-them-direction) has the rules for the player. These are the rules for the game:

1. **What you do to them shares a line,** in the order it's written.
2. **A coin gets its own line,** and so does each thing you do for yourself.
3. **Any moment but playing it starts with that moment's symbol, then ▸.** For example, `on_spring` is a trap symbol, ▸, and whatever's in the list.
4. **An aura brings its own numbers.** `apply("off_balance")` looks up how strong that is and how long it lasts, so changing it in `auras.lua` changes every card that gives it.

### What can't be worked out

**A script can't be read, and neither can an effect that only changes a rule.** Those have their signs typed in Lua, next to their `text`. [Content in Lua](../content.md#signs) says how.

### Numbers that change during a fight

**[Lua descriptions](../content.md#card-descriptions) bind words to effects.** The simulator supplies text and inline icon hints. The card face, its tooltip and the terminal share the values. The picture cache includes the rendered words and their colors so it cannot reuse an old number after a buff changes.

**Aiming uses a simulated play.** The individual blows update with the target's modifiers. Immediate HP loss includes other reactions and stops at the target's remaining health.

**The client never adds anything up itself.** If a number isn't in `player`, it goes there first. Then the terminal has it too.

## People are puppets [Direction]

**Each person is cut into parts, and each part is pinned to a bone.** Move the bones, and the paper follows. It suits the style, because cut paper is supposed to look jointed.

![A skeleton rig](pictures/rig.png)

| | What it is | How many |
|---|---|---|
| **Bones** | What each part hangs from, and the point where it turns | One set for each person |
| **Skin** | The paper pinned to each bone | One for each person |
| **Pose** | How far each bone is turned | One set for you, and one for all your enemies |
| **Clip** | Which poses to move through, how fast, and when it lands | The same |

**Everyone who fights you shares their poses.** A bone that somebody doesn't have is left out, so a rat and a skeleton both wind up and strike from the same few numbers. Bigger or stiffer people lean less.

**It's our own small format, because nothing bends.** Each part is stiff, and only turns, so the engine only has to draw a picture turned and moved. Tools such as Spine are for parts that bend, and [need a licence](https://en.esotericsoftware.com/spine-runtimes-license). If we ever want that, `look/` reads the files and `cmd/game/` draws them, so only `look/` would have to change.

**To add someone,** draw them in `docs/look/mockups/people.js`, say which shapes go on which bone in `docs/look/bake/puppets.js`, and run `mise run art`. Until then, they look like a skeleton.

### The clips

| Clip | When |
|---|---|
| Standing | All the time. You breathe harder as your pips fill |
| Winding up | A slow attack. **They hold this pose for as long as it takes,** so you can see it from their body as well as the sign |
| Hitting | Has one marked moment when it lands. You also have a kick, a headbutt, and a reach |
| Blocking, dodging, resting | Only you |
| Reeling, hurt, walking, dying | Anyone |

**A card can use a clip of its own,** which `look.json` lists by the card's id. If it doesn't, attacks punch, and everything else is a short gesture.

### From events to movement

**The rules finish first, and then the client plays back what happened.** An animation never decides anything.

| Event | What you see |
|---|---|
| `CardPlayed` | The card flies out of your hand, and your clip for it starts |
| `EnemyHurt` | At the clip's marked moment: they flinch, and the number pops up |
| `EnemyWoundUp` | They move into the winding up pose, and stay there |
| `EnemyBroken` | The sign snaps, and they reel |
| `PlayerAttacked` | They leap at you and hit. You block, or flinch if any got through |
| `AttackDodged` | They hit, and you lean out of the way |
| `EnemyPushed`, `EnemyDragged`, `EnemyMoved` | They slide or walk to `Target` |
| `EnemyDied` | They fall over |

`cmd/game/events.go` has the rest.

- **Use `Who`, and never the name,** because there could be two Skeletons.
- **You can always skip ahead.** Clicking finishes whatever's playing, and the screen always ends up matching `player.View`.
- **An event the client doesn't know is skipped.** So a new rule can't break the art.

## How we know it's right

| Test | What it makes sure of |
|---|---|
| `sim/signs_test.go` | Nothing is missing its signs, and a card's signs have the same numbers as its sentence |
| `look/look_test.go` | Everything in the game has a picture, no picture is left over, and every clip uses poses that exist |
| `cmd/game/game_test.go` | The whole recorded run plays with every animation, and the screen shows how things really stand after each step. Drawing never changes anything, and nothing is drawn twice |
| `cmd/game/shapes_test.go` | Shapes are filled in once, with smooth edges, and lines have round ends |
| `cmd/game/album_test.go` | Old cards are let go, and a screen full of cards keeps them all |
| `cmd/game/cards_test.go` | Cards that look different never share a picture |
| `cmd/game/pictures_test.go` | Pictures are found however they were read, and the right size is used |

**To keep it fast:**

- **Draw shapes with the pen,** and never with the engine's own `vector` package. The pen draws every shape and curve straight onto the screen. `cmd/game/shapes.go` says why that matters so much.
- **Only draw while drawing.** Anything that moves by itself does it in `move`, in `cmd/game/theatre.go`. That happens 60 times a second, however often the screen's drawn, so a slow computer doesn't slow the cards down as well. A test plays a whole run to check that drawing changes nothing.
- **Only draw when something's changed.** The game moves 60 times a second, but a fast screen asks for more pictures than that. `Draw` leaves the screen alone if nothing's moved, so never count on it being called.
- **Don't read any files while drawing,** apart from a picture that nobody saw coming. `cmd/game/soon.go` says which pictures will be needed next, and they're read in the background. If a new screen needs big pictures, add them there.
- **Let the pen choose how big a picture to use.** `cmd/game/pictures.go` keeps smaller copies of each one, and says why the engine shouldn't make its own.
- **Whole cards are kept once they've been put together,** because that's slow. `cmd/game/album.go` keeps every card on the screen, and up to 32 in all. It lets go of whichever was seen longest ago. Numbers with a thick edge are kept the same way.
- **Everything on a card has to be in its `key`,** or it could be drawn as a different card. A test checks that.
- **Whatever's behind a card isn't part of it,** such as the light around one that's [worth playing now](../rules.md#cards-worth-playing-now). So a card can shimmer without being put together again. `cmd/game/shimmer.go` draws that.
- **A zone's tip is a function,** so it's only put together when you point at it.

**To look at a screen without playing up to it,** give the game a script. [Tech](../tech.md#playing-the-real-game) says how.

## What's missing

- **Sound and music.** There isn't any, so settings has nothing for it.
- **[The letters](../look.md#letters-direction)** aren't the ones we want yet.
- **[Learning the symbols](../look.md#how-much-to-say-direction).** Hovering over anything explains it, and the menu has a page of them all. But a new symbol doesn't show its name the first few times, and there's no setting to keep names on.
- **Bigger symbols, and a controller.** The keyboard and mouse both work.
- **The map only shows the level you're on.**
- **How close an attack is to breaking** is a number, and not a bar.

## Open questions

- **Can someone change the art without starting the game again?** It'd make drawing much faster. *Suggestion: yes, but only while we're making it.*
- **Should each kind of enemy have a hit of its own?** They all strike the same way now. *Suggestion: start with the Keepers, because you meet them once and remember it.*
