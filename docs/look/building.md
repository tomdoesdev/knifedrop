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

## How you move

Start with [shared moves](../../assets/look/moves/everyone.lua) or a similar card in [Brawler](../../assets/look/moves/brawler.lua) or [Shaman](../../assets/look/moves/shaman.lua). The game reads every Lua file in [moves](../../assets/look/moves/) at startup.

| Lua entry | What to set |
|---|---|
| `moves` | List the `cards` and their `swings`. The sequence repeats if you run out of swings. Set `finisher` to override the clip’s choice. |
| `clip` | Give each step in `steps` a pose and a duration in milliseconds. Mark the impact with `"hit"`. Add a `sound` or `finisher` if needed. |
| `pose` | In `bodies`, define the pose for each adventurer. Give each bone’s turn in degrees from its drawn position. |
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

## Check the result

Run `mise run check`. Then [replay the scene](../tech.md#play-a-run) at normal speed and skip the animation. Both should end with the same characters, cards and health.

| If you see… | Check… |
|---|---|
| A wrong value or clipped text | [Symbols](../../sim/signs_test.go), [card layout and cache keys](../../cmd/game/cards_test.go) |
| A missing pose or clip | [Artwork](../../look/look_test.go), [movement files](../../look/moves_test.go) |
| The wrong enemy reacting | [Event playback](../../cmd/game/events.go). Match `Who` because two enemies can share a name. |
| A long pause or a stuck camera | [Swing timing](../../cmd/game/swings_test.go), [Keeper effects](../../cmd/game/uber_test.go) |
