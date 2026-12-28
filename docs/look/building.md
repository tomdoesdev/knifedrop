# Change the art or animation

Edit [assets/look](../../assets/look/) to change how the game looks. Edit [assets/content](../../assets/content/) to change the rules. The game uses the rules to check whether it can replay a saved run. A new animation should leave that run playable.

## Change a card [Decided]

Write the [card and its description](../content.md#card-descriptions) in Lua. Use placeholders for values such as damage. The terminal and the game both use the [player’s view](../tech.md#what-the-player-knows) to show what the card will do.

The game draws the frame, picture, name, description, cost, rank dots and badges separately. Leave words, numbers and symbols out of the illustration. Check the card in your hand and again while aiming it. A bonus can change the text and the space it needs.

### Change a picture

Find the file under [assets/look](../../assets/look/). For a card, use its Lua ID as the file name. For example, Punch uses [cards/punch.png](../../assets/look/cards/punch.png).

| To change | Edit the drawing | Check the result in |
|---|---|---|
| Card or object you place in a rank | [Card art](mockups/art.js) and [image names](bake/page.js) | `cards/` and `placed/` |
| Symbol or aura | [Icons](mockups/icons.js) and [colours](../../assets/look/look.json) | `symbols/` and `coins/` |
| Character | [People](mockups/people.js), [joints](mockups/rig.js) and [body parts](bake/puppets.js) | `people/` |

A card with no picture shows [a placeholder](../../assets/look/no-picture.png), so you can play it before you draw it. To list those cards, run `go test ./look -run Undrawn -v`.

Run `mise run art` to [build the images](bake/bake.js). This step needs Bun and Chrome. Set `CHROME` to the browser executable if it’s outside the default Mac location. Restart the game to see the result.

If you supply your own PNG, remove the drawing that generates the same file. Otherwise the next build will overwrite it.

### Change a symbol [Decided]

The [simulation](../../sim/signs.go) works out most symbols from what a card does. For example, it gives the client a quantity and the meaning “block”. The [game](../../cmd/game/signs.go) draws the number and a shield. The terminal can show the same information in words.

If a script needs to supply [its own symbols](../content.md#signs), check them against the description. Type `signs` in a terminal fight.

## How everyone moves

A **movement** is a word that everyone shares, such as Strike, Bonk, Bite or Cast. A card or an enemy only names the word. Whoever does it has their own version, called a clip. So a new card needs no new drawing, and a new character only needs their own version of each word.

The quickest way to choose one is **How it looks** in the [card builder](../content.md#card-builder). The game reads every Lua file in [moves](../../assets/look/moves/) when it starts.

| File | What’s in it |
|---|---|
| [movements.lua](../../assets/look/moves/movements.lua) | Every movement, the clips for it, and the effects that usually go with it. `usual` is for anything that doesn’t choose. |
| [cards.lua](../../assets/look/moves/cards.lua) | How each card, item and ability looks. |
| [auras.lua](../../assets/look/moves/auras.lua) | How each aura and memory fragment looks. |
| [enemies.lua](../../assets/look/moves/enemies.lua) | How each enemy attacks, does a `heavy` attack that it wound up for, and prepares. |
| [effects.lua](../../assets/look/moves/effects.lua) | [Every effect](#add-a-visual-effect), and a few `moment` entries that look the same whatever caused them, such as healing. |
| [everyone.lua](../../assets/look/moves/everyone.lua), [strikes.lua](../../assets/look/moves/strikes.lua), [brawler.lua](../../assets/look/moves/brawler.lua) | Your clips and poses. |
| [foes.lua](../../assets/look/moves/foes.lua) | Enemies’ clips and poses. |

A card, an item, an ability, and each part of an enemy can set these. Leave one out to use the movement’s own:

- `moves` is a movement for each blow. It starts again from the first if there are more blows.
- `target` is an effect on whoever it reaches, `self` is on whoever does it, and `between` goes from one to the other. Use `"none"` for no effect.
- `finisher` changes how a killing blow looks.

An aura or a fragment can set `lasts` for as long as someone has it, `gained` for when they get it, and `hurts` for when it hurts someone.

### Add a movement

1. Add a `movement` with a `name`, a `group`, what it `says` in the card builder, and `clips` for `you` and `foe`. Add someone’s ID to `clips` to give only them another one. Set `stays` if they do it without going over to their target.
2. Add each `clip`. Give every step a pose and a time in milliseconds, and mark the moment it lands with `"hit"`. Set `who = "foe"` for enemies. Add a `sound` or a `finisher` if needed.
3. Add each `pose`. In `bodies`, give one for `marta`, `pip` and `foe`. Someone who’s holding something may need their own. Each bone has a turn in degrees from how it was drawn.

The other entries are for special moments:

| Lua entry | What to set |
|---|---|
| `finisher` | Choose how to show a killing blow. Use `last` to change the final blow of a fight and `uber` for a special enemy. |
| `uber` | List the `enemies` that break apart when they die and set their `blood` colour. See [the Keepers](../../assets/look/moves/ubers.lua). |
| `escape` | Set how long each part of [getting out of the cell](screens.md#how-do-i-get-out) takes, and how fast you run. |

Marta and Pip both have knees. A shin hangs from a leg, so it turns with it. Pip has ankles too: turn a `foot` back by as much as its `leg` and `shin` have turned together, and it stays flat on the floor. The bones are listed in [puppets.js](bake/puppets.js) and [rig.js](mockups/rig.js).

Flurry of Blows uses a jab, a cross and a hook. Repeated hits on one enemy need separate swings. A sweep that hits several enemies at once uses one swing.

### Time a finishing blow

Use milliseconds for all times. See the [field definitions](../../look/moves.go) for details.

- Pick a different `swing` if needed. Set `zoom` for the camera and `dims` for the room.
- Set `speed` for slow motion. Use `early` to start before impact and `slow_for` for the duration.
- Use `throws` for distance and `lifts` for height. For Keepers, `tears` sets the delay before they break apart and `lingers` sets how long slow motion lasts then.

Only a direct blow from the player gets the camera move. A Keeper still breaks apart if Burning kills it. **Less movement** keeps the swing and skips the camera move, slow motion and breakup.

## Add a visual effect

An effect is there for a moment, such as a slash or a bolt, or for as long as someone has an aura, such as fire. Each one is an `effect` in [effects.lua](../../assets/look/moves/effects.lua). A [shader](../../assets/look/shaders/) draws it, and [the game](../../cmd/game/flares.go) decides where. An effect doesn’t say what it’s for, so anything can use it.

| Field | What to set |
|---|---|
| `name`, `says` | What the card builder calls it, and what it looks like. |
| `shader` | The shape. The same one in another colour or size can be a different effect. |
| `colour`, `size`, `takes` | How it looks, and how many milliseconds it lasts. |
| `bright` | The colour of its brightest part. Only `burst` uses it. |
| `low`, `high` | It’s around their feet, or around their head. Otherwise it’s around their chest. |
| `falls` | How far above them it starts, if it comes down on them. |
| `back` | `true` if it goes back towards whoever did it, such as for a pull. |
| `after` | How long it waits before it starts. |
| `sound` | A file in [assets/sound](../../assets/sound/). |
| `sparks` | How many fly off, with their `speed`, `size` and how long each `takes`. |
| `solid` | `true` if it covers what’s behind it. Otherwise it’s light, and only makes things brighter. |

Two settings change where an effect can be used:

- **From one person to another**: set `goes`. Set `lands` to how long it takes to get there, and whatever’s next waits for it.
- **For as long as an aura lasts**: set `full` to how many stacks look the strongest. Then `takes` is how long it takes to move on by one step, because it never ends by itself. It can have `drips` that run down them, and a `link` from the enemy who gave them the aura.

The game won’t start if something uses an effect that can’t go there, and it says which.

To make a new shape, add a `.kage` file to the shaders. Ebitengine has [a guide to the language](https://ebitengine.org/en/documents/shader.html). The game gives each shader a box, and 4 numbers in `custom`: how far along the box this dot is, how far across, how far through the effect it is, and a random number.

Draw it as an enemy hitting you, from right to left. The game turns it round when you hit them. A shader can also ask for these:

| Name | What it is |
|---|---|
| `Lands` | How far through the effect it is when it arrives. |
| `Long` | How many times longer than it’s wide the box is. |
| `Much` | How strong to look, from 0 to 1. |
| `Front` | An effect that lasts is drawn twice: 0 is behind the person, and 1 is in front. It’s 2 for one that’s only there for a moment. |
| `Bright` | The colour from `bright`. |

**Less movement** leaves out the sparks. The effect stays in one shape and fades. One for an aura keeps still.

## Check the result

Run `mise run check`. Then [replay the scene](../tech.md#play-a-run) at normal speed and skip the animation. Both should end with the same characters, cards and health.

| If you see… | Check… |
|---|---|
| A wrong value or clipped text | [Symbols](../../sim/signs_test.go), [card layout and cache keys](../../cmd/game/cards_test.go) |
| A missing pose or clip | [Artwork](../../look/look_test.go), [movement files](../../look/moves_test.go) |
| The wrong enemy reacting | [Event playback](../../cmd/game/events.go). Match `Who` because two enemies can share a name. |
| A missing effect, or one in the wrong place | [Effects](../../cmd/game/flares_test.go), [effects of auras](../../cmd/game/ailments_test.go), [their settings](../../look/effects_test.go) |
| The wrong movement, or none | [Movements](../../look/movements_test.go), [choosing them in the card builder](../../cmd/cards/looks_test.go) |
| A long pause or a stuck camera | [Swing timing](../../cmd/game/swings_test.go), [Keeper effects](../../cmd/game/uber_test.go) |
