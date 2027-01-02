# Dialogue layouts

Run `mise run ui-preview` from the project root. The preview draws sample data with the game's renderer and opens no player profile. The game itself reads the layouts on startup. Relaunch `mise run game` to use your edits in play. Layouts and themes live outside Core, so changing them leaves saves and replays alone.

## Preview and reload

| Key | In the preview |
|---|---|
| **N** or **P** | Move between 23 examples, including each inventory window, carving and binding a die, a long reward, three matching offers, an empty bag, missing and disabled actions, both threat prices and collections with a short last page. |
| **R** | Validate all layouts and themes, then refresh the current example. While you hold an item, **R** turns it instead. This also reloads [the keys](tech.md#change-the-keys). An open comparison keeps its selected copy. A broken edit leaves the previous layout on screen with the error above it. Fix the file and press **R** again. |
| **G** | Toggle guides. Teal marks the anchor region, gold the panel, green the pointer areas and red any small dialogue text or button labels below 22 logical units after fitting. |
| **Tab** or **arrows** | Tab moves focus in layout order. Arrows go to whatever is in that direction. Diamonds mark the focused button. While the mouse holds an item, the arrows turn it. Move the mouse to point instead. |
| **Enter** or **click** | Follow page links or open comparisons. Gameplay actions report what was selected without changing a run. |
| **Escape** | Put back a held item or return from a comparison. Otherwise exit the preview. |

Try **Equipment** first. The [base layouts](../assets/look/ui/dialogues.lua) include Equipment, Collect and Keep one. In `equipment`, replace the entire anchor line with the line below, removing the previous horizontal offset. Press **R** in the bag example.

```lua
anchor = { region = "play_area", point = "center" },
```

The shipped Equipment sheet opens on the right. Resize the preview across widescreen, laptop and 4:3 proportions to check both the frame and the click targets.

## Try a different arrangement

In `keep_one`, change the choices from `layout = "row"` to `layout = "column"`. Give the panel this anchor.

```lua
anchor = { region = "play_area", point = "right", x = -50 },
```

A row puts the card, forecast and action in a column for each offer. A column places them side by side for each offer. With room beside the panel, hovering or focusing a small card shows a larger portrait there. Only **Keep** commits a choice. If several cards look identical, each button still selects the copy above or beside it.

## Compose a panel

- **Placement**. Anchor the whole panel to `play_area` under the HUD, or `beside_hero` to leave space for the character. Points are `center`, `top`, `bottom`, `left`, `right` and corners such as `top_left`. Optional `x` and `y` offsets go right and down. Negative values go left and up. The panel stays inside its region.
- **Size**. Use logical units on the game's 1920-wide stage. Set `width` from 500 to 1800 and `gap` from 0 to 80. Height follows the contents. The client checks space for a full set of choices and scales the whole panel to fit. Buttons and pointer targets move together.
- **Appearance**. Choose a named style from [themes.lua](../assets/look/ui/themes.lua). Each theme combines a palette accent (`gold`, `teal`, `ember` or `violet`) with initial `heading` (28–80), `caption` and `text` (22–42) sizes. A panel stacks `children` vertically. Nest a `row` of equal-width children or a `column` with its own gap. A `heading`, `caption` or `text` uses literal `text` or a named `value`. Words wrap, then shrink if needed. A short label still reads best. An `icon` uses the name of a [symbol](../assets/look/symbols) without its extension. Text, cards and icons can specify `height` from 40 to 540.
- **Interaction**. A `button` needs a label in `text` and an allowed `action`. Set `secondary = true` for a quieter link such as Back. Tab follows the order of buttons in the table. Arrows go to the nearest control in that direction. Enter activates the focused button. Escape can close Equipment or open the menu while a paid decision remains pending.

| Panel | Data to show once | Action |
|---|---|---|
| `reward` | `reward.name` and `reward.benefit` | `reward.claim` |
| `take_one` | `reward.name` and `reward.benefit`. In `choices` with `source = "offers"`, repeat `each` with a `card` bound to `offer.card` | `offer.take` inside `each` and `reward.none` outside |
| `keep_one` | In `choices` with `source = "offers"`, repeat `each` with a `card` bound to `offer.card` and text bound to `offer.forecast` | `offer.keep` inside `each` |
| `equipment` | In a `list` with `source = "gear"`, supply `empty` text and repeat `each` with `item.name` and `item.text` | `close` outside the list |

## Inventory windows

A class with [places for its equipment](content.md#places-for-equipment) uses a window from [inventory.lua](../assets/look/ui/inventory.lua) in place of `equipment`. The file has three: `slots`, `grid` and `mixed`, which has both. The class names one in `inventory`.

| Kind | What it shows | Set |
|---|---|---|
| `slot` | One slot, with its name above | `value` is the container’s key. `height` from 72 to 540. |
| `grid` | One grid, with its name above | `value`, plus the most `columns` and `rows` it needs, up to 8 each. `cell` is the size of a cell, from 72 to 160. |
| `backpack` | Items without a place | `columns`, `rows` and `cell`. More items go on another page. |

Show each container once, `backpack` once, and `detail.name` and `detail.text` for the item under the pointer. Include the actions `item.turn` and `close`. The window sets the room for a grid, and the class sets its real shape, so several classes can share a window. A grid smaller than its room is centred.

The game compares windows with classes when it starts. It stops if a class has a container that its window leaves out, or a grid that’s too big for it. The engine decides where an item can go. The window only asks.

## Choices and costs

[Visits](../assets/look/ui/visits.lua) share one offer template between Trader and bargains. Bind `room.name`, `reward.name`, `reward.benefit`, `price` and `choice.help`. The primary action is `buy` or `accept`. Include `leave` to return to the stacks. An unavailable purchase still shows the button and the shortfall. Focusing it never spends anything. The price stays visible while hover or keyboard focus changes the help text.

A shop or bargain that sells a card uses `shop_card` or `bargain_card` instead. Replace the two `reward` lines with `choices` from `offers`, each showing its `offer.card`, so the player can read the card before paying.

Camp uses `room.name`, `camp.heal` and `choice.help`, with `rest`, `forgetting` and `leave`. The `fire` element places the animated campfire. If the engine offers no cards to forget, the row closes up around Rest. Full health still allows Rest.

## Dice

A `die` shows one of the player’s dice with its six faces. Use it inside a `list` with `source = "dice"`, and bind it to `entry.die`. It’s drawn to fit its `height`, which is 460 unless you set it. Its `action` says what the player can choose: the whole die, each face or, without one, nothing.

| Panel | File | Data | Actions |
|---|---|---|---|
| `carve` | [visits.lua](../assets/look/ui/visits.lua) | `entry.die`, `carving.name`, `carving.effect` and `carving.help` | `face.mark` on the die, with `carve` and `decline` outside the list |
| `bind` | The same | The same | `die.mark` on the die, with `bind` and `decline` outside |
| `loan` | [collections.lua](../assets/look/ui/collections.lua) | `entry.die` and `die.text` | `die.borrow` on the die and `close` outside |
| `dice` | The same | The same | `close` |

Marking only shows how the die would be. `carve` or `bind` makes the change.

## Lists and comparisons

A `list` uses one `each` template and an `empty` message. Set `rows` and `columns` together, from 1 to 6 each and up to 12 entries per page. Omitting both yields one column of three. The `gap` separates entries. A short last page leaves unused positions blank so the pager stays put. Back or Escape from a comparison restores the previous page and focused entry.

The [collection layouts](../assets/look/ui/collections.lua) use Lua helpers for the deck grid and a common comparison frame. Each helper returns ordinary layout data.

| Panel | Entry or comparison | Actions |
|---|---|---|
| `deck` and `forgetting` | List of `cards` with an `entry.card` portrait | `entry.upgrade` or `entry.forget` inside the list and `close` outside. The combat deck stays read-only. |
| `recipes` | `room.name` and a list of `recipes` with `recipe.pair` and `recipe.result` | `recipe.review` inside the list and `leave` outside |
| `upgrade` | Show `current.card` once. Repeat `branch.card` in `choices` with `source = "branches"` | Place `branch.choose` in the same `each` as `branch.card`. Include `back` outside the choices. |
| `merge` | Each of `left`, `right` and `result` has a `.name` and `.effect` | Only `combine` spends the two displayed pieces. Include `back`. |

Each upgrade entry supplies both its illustration and its command. Move or restyle the template as a unit. A rapid second click where you opened a comparison cannot spend an upgrade or merge ingredients.

Use `hideunavailable = true` on `entry.upgrade` or Camp’s `forgetting` button to reclaim the space when no eligible command exists. Prices remain visible when an offer is unaffordable. The engine forecasts the result of buying, accepting a bargain or resting, including any coins in the reward.

Each required binding and action must occur once in its scope. The loader checks all sheets before startup or reload. It rejects unknown fields, unavailable actions, missing data and grids too large for the panel.

## Extend and verify

Lua describes presentation. The [reader](../internal/luafile/table.go) limits evaluation, rejects unknown fields and accepts no callback in a layout. These are trusted project assets. The [layout package](../cmd/game/internal/dialog/) knows about geometry and approved names. The [client](../cmd/game/dialogue.go) supplies public data, existing card portraits and forecasts. It looks up the legal command for the current decision and exact object. Hidden cards, random streams, save data and arbitrary command strings stay outside Lua.

To support a new window, register its required data and actions in [the contracts](../cmd/game/internal/dialog/bindings.go), bind them to a public view or local controls in the client, and open it from the appropriate screen. Keyboard focus follows the active panel’s drawn buttons and page links automatically. Reuse an existing component before introducing a new kind. A new kind needs validation, sizing, drawing and a focused test. New gameplay decisions also require engine support.

Run `go test ./cmd/game/...` to check layout rules and input. With a display, `mise run playthrough` opens a disposable run with three lookalike offers. It saves the choice, loads [a preview with a longer prompt](../cmd/game/testdata/dialogues.lua), then double-clicks the second offer. The runner checks the exact copy and payment and verifies replay. In the Vault it also backs out of the forge and upgrade comparisons, opens them again by keyboard and verifies which pieces and card changed. Compare `pick/paid.png`, `pick/restore.png` and `pick/focused.png` under the printed output directory.
