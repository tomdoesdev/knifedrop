# Change the art or animation

See [what players need to see](../look.md) and [design intent](../../DESIGN.md) for the reasons behind the art.

Edit [assets/look](../../assets/look/) to change how the game looks. Edit [Core](../content.md) to change the rules. New art or animation never affects a saved run.

**Much of the art is waiting to be used.** It was made for more content than the game has now. The game draws the people, halls, cards, items, symbols, stacks and dialogues, and uses some of the movements. It doesn’t use these yet.

- [Visual effects](#add-a-visual-effect), including the ones for auras. It uses only the shaders for burning a card and for the campfire.
- [Finishing blows](#time-a-finishing-blow), and how the music follows threat.
- The `sound` of a clip. The [client](../../cmd/game/sound.go) chooses each sound.
- Pictures in `placed`, `board`, `cell`, `frames` and `effects`.

The [loader](../../look/moves.go) still reads and checks all of the movement files, so they stay in working order.

## Change a card

A [card](../content.md#cards) names its picture in `art`. The game draws the frame, picture, name, words, cost and badges separately. Leave words, numbers and symbols out of the illustration. Check the card in your hand and again while aiming it. The hand crops the picture when cards overlap.

### Change a picture

Find the file under [assets/look](../../assets/look/). The file’s name is what you write in Core. For example, `art = "punch"` uses [cards/punch.png](../../assets/look/cards/punch.png). Several cards can share a picture.

| To change | Edit the drawing | Check the result in |
|---|---|---|
| Card | `CARD_ART` in [cards.js](mockups/ink/cards.js), under the picture’s name | `cards/` |
| Equipment | `ITEM_ART` in [things.js](mockups/ink/things.js), under the picture’s name | `items/` |
| Something you place in a rank | `PLACED_ART` in [things.js](mockups/ink/things.js), under the picture’s name | `placed/` |
| Symbol or aura | [Icons](mockups/icons.js) and [colours](../../assets/look/look.json) | `symbols/` and `coins/` |
| Spirit that hovers near someone | `SPIRIT_ART` in [spirits.js](mockups/ink/spirits.js) | `effects/` |
| Character | [People](mockups/ink/people.js) or [other enemies](mockups/ink/foes.js), and their joints in `INKED` in [puppets.js](bake/puppets.js) | `people/` |
| Hall you fight in | `PLACES` in [rooms.js](mockups/ink/rooms.js) | `halls/` |
| [Three Stacks](../board.md) | [Stack art](../../assets/look/stacks/). An exploration item names a picture in `stacks/gear` | `stacks/`, and [what each kind of card shows](../../cmd/game/stacks.go) |
| Other scenes, including the cell, doors and stops | `SCENES` in [places.js](mockups/ink/places.js), under the file’s name | `halls/`, `cell/`, `doors/`, `board/` and `stops/` |

On a card, draw one big shape doing one thing, because you mostly see it about 170 dots wide. Keep it away from the top left corner, where the cost goes. `pose('marta', 'block')` gives you someone from the game, drawn as they are in the fight. Marta’s poses for cards are in `CARD_POSES` in [cards.js](mockups/ink/cards.js). Some are copies of poses in the game, so if you change one, check the other. To build only the cards, run `bun docs/look/bake/bake.js cards`.

A card with no picture still works, so you can play it before you draw it. The space stays dark.

Everything is drawn in ink: dark grey halls, warm light on the floor, and black shadows on everyone.

- **Put a black edge round every piece** of a person, so an arm stands out from the body behind it.
- **Draw bosses wide, not tall,** or their crown is behind their own attack on the red line.
- **Check that you can recognize each enemy** as a black shape at a third of its size.
- **Give an item’s darkest shadow its own colour,** because black doesn’t show on an item’s slot.

`on('head')` puts every shape after it on that bone. If they stand differently from their old drawing, `stance` says how far to turn each bone back, so the same poses still work. `size` makes someone bigger, and `fall` sets how dark they get towards the floor.

Run `mise run art` to [build the images](bake/bake.js). To build only the inked ones, run `bun docs/look/bake/bake.js equipment,cards,placed,inked,inked_too,inked_halls,inked_places`. If a body part has a new name or number, delete its old picture. This step needs Bun and Chrome. Set `CHROME` to the browser executable if it’s outside the default Mac location. Restart the game to see the result.

The game is drawn for a screen that’s 1920 by 1080. On a taller one, a picture behind everything is stretched to fill it. To check that, make the window taller.

If you supply your own PNG, remove the drawing that generates the same file. Otherwise the next build will overwrite it.

### Change a symbol

The engine says what an effect means, such as “block”. The [game](../../cmd/game/pen.go) draws the symbol with that name. To add a symbol for a new operation, name it in the [list of operations](../content.md#add-a-new-operation).

A [mark or an enchant on a die](../dice.md#marks-enchants-and-bindings) has its picture and colour in [badges.lua](../../assets/look/badges.lua). One that isn’t there uses the picture with its own name in `coins`. Without a picture, players see its first letter. A binding has no picture. It gives the whole die brass edges.

## How everyone moves

A **movement** is a word that everyone shares, such as Strike, Bonk, Bite or Cast. A card or an enemy only names the word. Whoever does it has their own version, called a clip. So a new card needs no new drawing, and a new character only needs their own version of each word.

The game reads every Lua file in [moves](../../assets/look/moves/) when it starts.

| File | What’s in it |
|---|---|
| [movements.lua](../../assets/look/moves/movements.lua) | Every movement, the clips for it, and the effects that usually go with it. `usual` is for anything that doesn’t choose. |
| [cards.lua](../../assets/look/moves/cards.lua) | How each card looks, under its picture’s name. A card that isn’t here moves the usual way. |
| [auras.lua](../../assets/look/moves/auras.lua) | How each aura looks. |
| [enemies.lua](../../assets/look/moves/enemies.lua) | How each enemy attacks, does a `heavy` attack that it wound up for, and prepares. |
| [effects.lua](../../assets/look/moves/effects.lua) | [Every effect](#add-a-visual-effect), and a few `moment` entries that look the same whatever caused them, such as healing. |
| [everyone.lua](../../assets/look/moves/everyone.lua), [strikes.lua](../../assets/look/moves/strikes.lua), [brawler.lua](../../assets/look/moves/brawler.lua) | Your clips and poses. |
| [foes.lua](../../assets/look/moves/foes.lua) | Enemies’ clips and poses. |
| [spells.lua](../../assets/look/moves/spells.lua) | Ranged casting gestures. Adventurers and enemies release each spell on the same beat, with poses for their own bodies. |

A card and each part of an enemy can set these. Leave one out to use the movement’s own:

- `moves` is a movement for each blow. It starts again from the first if there are more blows.
- `target` is an effect on whoever it reaches, `self` is on whoever does it, and `between` goes from one to the other. Use `"none"` for no effect.
- `finisher` changes how a killing blow looks.

An aura can set `lasts` for as long as someone has it, `gained` for when they get it, and `hurts` for when it hurts someone.

### Add a movement

1. Add a `movement` with a `name`, a `group`, what it `says` it looks like, and `clips` for `you` and `foe`. Add someone’s ID to `clips` to give only them another one. Set `stays` if they do it without going over to their target.
2. Add each `clip`. Give every step a pose and a time in milliseconds, and mark the moment it lands with `"hit"`. Set `who = "foe"` for enemies. Add a `sound` or a `finisher` if needed.
3. Add each `pose`. In `bodies`, give one for `marta`, `pip` and `foe`. Someone who’s holding something may need their own. Each bone has a turn in degrees from how it was drawn.

The other entries are for special moments:

| Lua entry | What to set |
|---|---|
| `finisher` | Choose how to show a killing blow. Use `last` to change the final blow of a fight and `uber` for a special enemy. |
| `uber` | List the `enemies` that break apart when they die and set their `blood` colour. See [the bosses](../../assets/look/moves/ubers.lua). |
| `escape` | Set how long each part of getting out takes, and how fast you run. |
| `dread` | Set how [the music gets worse](../sound.md#threat) as threat rises. |

Marta and Pip both have knees. A shin hangs from a leg, so it turns with it. Pip has ankles too: turn a `foot` back by as much as its `leg` and `shin` have turned together, and it stays flat on the floor. The bones are listed in [puppets.js](bake/puppets.js). Their basic poses are in [everyone.lua](../../assets/look/moves/everyone.lua).

Set `open = true` in a pose to spread the casting hand. The rig switches between parts marked `hand = "open"` and `hand = "closed"` halfway through the step. Parts without a mark always show. In the art builder, `hand` names the bone whose cutout changes. A joint can have a second pair of coordinates for its position on the closed hand.

For a ranged spell, put `"hit"` on the release pose. The game then waits for the `between` effect’s `lands` time before showing the result. Force Push holds its pose through contact. Force Pull closes the hand and draws back while the hook is still attached. The card’s rules decide whether the target changes rank.

Flurry of Blows uses a jab, a cross and a hook. Repeated hits on one enemy need separate swings. A sweep that hits several enemies at once uses one swing.

### Time a finishing blow

Use milliseconds for all times. See the [field definitions](../../look/moves.go) for details.

- Pick a different `swing` if needed. Set `zoom` for the camera and `dims` for the room.
- Set `speed` for slow motion. Use `early` to start before impact and `slow_for` for the duration.
- Use `throws` for distance and `lifts` for height. For a special enemy, `tears` sets the delay before they break apart and `lingers` sets how long slow motion lasts then.

The game doesn’t play these yet. When it does, someone who wants less movement should keep the swing and skip the camera move, slow motion and breakup.

## Add a visual effect

An effect is there for a moment, such as a slash or a bolt, or for as long as someone has an aura, such as fire. Each one is an `effect` in [effects.lua](../../assets/look/moves/effects.lua). A [shader](../../assets/look/shaders/) or a picture draws it. The game doesn’t draw these yet, so this section describes what the files mean. An effect doesn’t say what it’s for, so anything can use it.

| Field | What to set |
|---|---|
| `name`, `says` | What it’s called, and what it looks like. |
| `shader` | The shape. The same one in another colour or size can be a different effect. |
| `picture` | Use it instead of `shader` for a picture in [effects](../../assets/look/effects/), such as the shield for block. It grows as it fades in, then fades out. If the effect lasts, it’s a halo that turns behind their head, and it can have a `shader` as well. Then `size` is the widest it can be. |
| `colour`, `size`, `takes` | How it looks, and how many milliseconds it lasts. |
| `bright` | The colour of its brightest part, for shaders that use `Bright`. |
| `from` | For a travelling effect, the joint it leaves. Use `"cast"` for a palm or the stone on a staff and `"breath"` for the mouth or furnace grate. A body without that joint uses its usual spot. |
| `tied` | Keep a travelling effect attached to both people while they move. |
| `hovers` | `"high"`, `"middle"`, `"low"` or `"over"`. If the effect lasts, its picture floats behind them, at their shoulder, elbow or hip, or over their head. Then it isn’t a halo. |
| `crosses` | For a picture that hovers. If someone else loses the same picture as this person gets it, it flies over from them, and takes this many milliseconds. Both effects need this. That’s how a spirit you send gets to an enemy, and how it comes home. If there’s a gap in between, it waits where it is. |
| `colours` | A colour for each stack, for a picture that hovers. Draw it in greys, because white takes the colour. |
| `low`, `high` | It’s around their feet, or around their head. Otherwise it’s around their chest. |
| `overhead` | Set to `true` for an upright picture or shader above one character. It follows the posed head, or the chest on headless creatures. Works for a short effect or a lasting aura. Use `size` for its height in stage units. Leave out `high`, `low`, `hovers`, `skin`, `drips`, `falls` and `goes`. |
| `split` | Optional cutting shader for a lasting overhead picture. For example, use `picture = "shield"` and `split = "fracture"`. Each gain plays the break once, then the halves stay apart. For less movement, show the settled break. |
| `falls` | How far above them it starts, if it comes down on them. |
| `back` | `true` if it goes back towards whoever did it, such as for a pull. |
| `after` | How long it waits before it starts. |
| `with` | Another short effect on the same person. Each layer counts its own `after` from the original event. For instance, `frost_impact` adds `chill` to a shatter. Use `target = "chill"` for just the blue glint and falling snowflakes. |
| `sound` | A file in [assets/sound](../../assets/sound/). |
| `sparks` | How many fly off, with their `speed`, `size` and how long each `takes`. `edged` gives them a black edge. |
| `solid` | `true` if it covers what’s behind it. Otherwise it’s light, and only makes things brighter. |
| `skin` | `true` if it’s on the person’s own picture, such as light sliding over them. It stops at their edge, and `size` makes no difference. If the effect lasts, its first step starts when they get the aura, or get more of it. |

Two settings change where an effect can be used:

- **From one person to another**: set `goes`. Set `lands` to how long it takes to get there, and whatever’s next waits for it.
- **For as long as an aura lasts**: set `full` to how many stacks look the strongest. Then `takes` is how long it takes to move on by one step, because it never ends by itself. It can have `drips` that run down them, and a `link` from the enemy who gave them the aura.

The game won’t start if something uses an effect that can’t go there, and it says which. It checks this even though it doesn’t draw them.

For example, this creates a short overhead picture that a card can use as `target = "warning"`. Add `full = 1` to the effect to use it as an aura’s `lasts` instead. The anchor makes room for headgear, combat flags and floating numbers.

```lua
effect { id = "warning", name = "Warning", picture = "hawk", overhead = true, colour = "#ffffff", size = 48, takes = 640 }
```

To make a new shape, add a `.kage` file to the shaders. Ebitengine has [a guide to the language](https://ebitengine.org/en/documents/shader.html). The game gives each shader a box, and 4 numbers in `custom`: how far along the box this dot is, how far across, how far through the effect it is, and a random number.

For an effect around one person, draw it as an enemy hitting you, from right to left. The game turns it round when you hit them. For a travelling effect, `custom.x` runs from 0 at the caster to 1 at the target in either direction. Use `low` to follow the floor. A shader can also ask for these:

| Name | What it is |
|---|---|
| `Lands` | How far through the effect it is when it arrives. |
| `Long` | How many times longer than it’s wide the box is. |
| `Much` | How strong to look, from 0 to 1. |
| `Front` | An effect that lasts is drawn twice: 0 is behind the person, and 1 is in front. It’s 2 for one that’s only there for a moment. |
| `Bright` | The colour from `bright`. |

With `skin`, the shader also gets the person’s picture. Read it with `imageSrc0At(srcPos)`. Then `custom` goes from their back to their front, and from their head to their feet. [glint.kage](../../assets/look/shaders/glint.kage) is an example.

For less movement, leave out the sparks. The effect should stay in one shape and fade. One for an aura should keep still.

### Earlier notes on ink effects

The following were suggestions for matching the people’s inked edges and flat colours. They aren’t an inventory of unfinished work. In this renderer a drawing needs `solid = true` for its black edge to show.

- **Draw again:** shell, ball, smoke, rings, cracked floor and circle of signs. Parry, for when Aegis stops an attack, is one of the shells.
- **Less blur and fewer sparkles:** the light that lifts off people, and lightning.
- **Add a dark edge:** stars, dust, poison, bite, splash, slash and pierce.

## Check the result

Run `mise run check`. Then play the scene at normal speed, and again while skipping the animation. Both should end with the same characters, cards and health.

| If you see… | Check… |
|---|---|
| A wrong value or clipped text | [The words](../../engine/internal/words/card.go), [card layout](../../cmd/game/fan_test.go) |
| A missing pose or clip | [Artwork](../../look/look_test.go), [movement files](../../look/moves_test.go) |
| The wrong enemy reacting | [Playback](../../cmd/game/playback.go). Match the enemy’s number, because two can share a name. |
| The wrong movement, or none | [Movements](../../look/movements_test.go), and the picture’s name in `cards.lua` |
| Someone missing | [People](../../look/look_test.go). Check that `art` in Core matches their folder. |
