# Add a card, enemy or ability

Start with a [scenario](tech.md#runs-as-files) that shows what the player should see. Write the rule in [Lua](../assets/content/), and look up what you can use in the [Lua reference](../assets/content/README.md). Use [debug content](tech.md#runs-as-files) in the scenario, so that changing real cards or classes later won’t break it. Then run it and try it in the terminal.

## Where everything goes

Keep each enemy or item in the same file as its own cards and effects. A class has a folder, with a file for its cards and another for its fragments. Put shared effects in [conditions](../assets/content/conditions/). Files load in path order, and can refer to one another in either direction. Use `after` when the order of effects matters.

### Adding an ability

| To add | Write | Where to register it |
|---|---|---|
| A player ability | An `ability` with `on_use` | A class’s `ability` |
| A card for a class | A `card` with a `class`, in the class’s `cards.lua` | Nothing, or the class’s `deck` to start with it |
| A star | An entry in the card’s `stars`, with only what’s different | Nothing |
| A memory fragment | A `fragment` with a `class`, in the class’s `fragments.lua` | Nothing |
| A class | A folder in `classes/`, with a `class` and at least 3 fragments | An adventurer’s `class`, to start as one. An elite’s `classes`, to win its fragments |
| An elite | A `delve_card` with `classes`, and an `enemy` | `led_by` in `dungeons.lua`. To see more of them, add `elite` to another pile order |
| An ordinary encounter | A `delve_card` with `teams`, in `monsters/` | `meets` in `dungeons.lua`. For the first few fights, `meets` under `early` |
| A stop in a pile | A `delve_stop`, in `board/stops.lua` | A pile order or pool in `dungeons.lua`, or `one_of` for an event |
| A card for anyone to find | A `card` with `suits`, in `cards/unknown_memories.lua` | Nothing |
| Equipment | A file in `items/` | `finds`, under `equipment` in `dungeons.lua` |
| A die or enchantment | A `die` or `enchantment`, in `dice.lua` | An adventurer’s `dice`, or an offer in `board/stops.lua` |
| An enemy | An `enemy`, in the file for its kind | The monster card’s `teams` |
| A room or prize | A `delve_card`, in `monsters/` or `board/` | A pile order or pool in `dungeons.lua` |
| A tool | An `item` with `exploration` and `charges` | `stacks.tools` in `dungeons.lua` |
| [A tougher kind of fight](board.md#how-tough-a-fight-is-example) | An `aura`, in `dungeons.lua` | `fights` in `dungeons.lua` |

To choose how it looks, see [how everyone moves](look/building.md#how-everyone-moves).

### Fields

Run `mise run fields` to list the top-level Lua fields and types the game reads from the current content. For nested fields, check the reader.

| Definition | Reader and validation | Working example |
|---|---|---|
| Combat cards | [Cards](../sim/content_cards.go), [strikes and totems](../sim/content_placed.go) | [The Pugilist’s cards](../assets/content/classes/pugilist/cards.lua) |
| Equipment | [Items](../sim/content_items.go) | [Grudge Plate](../assets/content/items/grudge_plate.lua) |
| Classes and what’s always true | [Classes](../sim/classes.go) | [The Pugilist](../assets/content/classes/pugilist/class.lua) |
| Fragments | [Fragments](../sim/fragments.go) | [The Pugilist’s fragments](../assets/content/classes/pugilist/fragments.lua) |
| Stars | [Stars](../sim/growth.go) | [The Pugilist’s cards](../assets/content/classes/pugilist/cards.lua) |
| Stack orders, enemies and services | [Loading](../sim/stack_content.go), [dealing](../sim/stack_deal.go), [offers](../sim/offers.go) | [Dungeons](../assets/content/dungeons.lua), [stops](../assets/content/board/stops.lua) |
| Chains | [Chains](../sim/content_chains.go) | [A debug chain](../scenarios/content/debug.lua) |
| Adventurers and enemy plans | [People](../sim/content_people.go) | [Adventurers](../assets/content/adventurers.lua), [Rats](../assets/content/monsters/rats.lua) |

### Card descriptions

Use a placeholder for both the value and the unit. For example, `Deal {damage}.` shows the damage the attack would deal. If the card gives a bonus in certain ranks, use `critical` for the extra line or `{range}` in the main sentence. A card with `only_ranks` has to say `{only_ranks}`.

If a card gives out an aura, let its words read the numbers from that aura. Then you only change each number in one place.

- `{gripped.gripped_home}` is how strong the effect `gripped_home` is in the aura `gripped`, for 1 stack.
- `{weaken.lasts}` is how many turns the aura `weaken` lasts.

This works in a card’s `description` and `critical`, and in an effect’s `text` and `signs`. The number is the one in the Lua file, so it doesn’t change during a fight. If the aura doesn’t have that effect, the game won’t load.

For your own icons and live values, make a placeholder in [Studio](#studio). A live value shows its fallback text when the forecast can’t be sure of it.

[How the game fills in values](../sim/descriptions.go) · [Example hexes](../assets/content/classes/shaman/hexes.lua) · [Writing for players](writing.md)

## Studio

Run `mise run cards` to change or make cards, effects, auras, abilities, classes, dice, enchantments, decks and prices. Previews and test fights use the game’s own rules. `mise run cards-web` opens it in a browser, and `mise run cards-app` builds an app for Finder. Build the app again after you change any Go code.

- **Nothing is in the game until you save.** Drafts stay outside the project. A save only rewrites the lines you changed, and shows them first. Run `mise run check` afterwards, because recorded runs may no longer work.
- **Game content or Debug only.** The first is `assets/content`. The second is `scenarios/content`, which doesn’t ship.
- **An ID stays fixed after the first save.** You can change the name later.
- **Forms edit literal fields and action lists.** Anything computed or commented stays as it is, and you change it in Lua. Enemies, board rules, dungeons and what events give out are only in Lua.
- **Editing a shared effect changes everything that uses it.** Changing a strength on an aura only changes that aura.
- **A saved definition isn’t always in the game.** Something has to [give it out](#adding-an-ability).
- **A look has its own save button,** because it never changes the rules or a recorded run.
- **Two windows on one project keep separate recovery copies.** Use **Recovery…** on the tab strip to switch between them.

### Edit Lua in Studio

Choose **Edit Lua** on a saved definition, or **Lua files** in the top bar. **Validate** checks the game by itself, then with the scenario definitions. Studio edits one existing file at a time, so use your own editor for new files, or for changes to several files that only work together. It also opens from a startup error, to repair a broken file. If the project changes on disk, Studio blocks the save until you compare.

### Points and scores

`mise run budget` compares what every card does with what it costs, and Studio shows the same scores for cards and decks. **They still count exertion, and not dice, so don’t use them to balance.** The [dice work](dice.md#whats-left) has to fix that first. The test fights have the same problem. You [play](plan.md) to decide whether a card is right.

A new action or fragment still needs a [price](../cmd/budget/prices.lua), or a card with it can’t be scored.

### Add a new action

Define it in the [list of deeds](../sim/deeds.go): what it’s given, what it does, how to say it and which symbols show it. The loader reads its arguments from [the same list Studio uses](../sim/action_spec.go), so you don’t write a reader. If it needs something no other deed has, add a field to [`Deed`](../sim/deed.go). Keep that plain data, with no functions, so that pricing and previews can read it. To offer it in Studio, add its labels to [Studio’s list](../cmd/cards/deeds.go). A test checks that every combat action has an editor or a reason to stay in Lua. Then run `mise run cards-ui`, which needs Bun and Chrome.

## Deeds

A deed is one action, such as dealing damage or drawing a card. List deeds in the order they should happen. The [Lua reference](../assets/content/README.md#things-that-happen-in-a-fight) has them all. For checks, see the [combat](../sim/content_deeds.go) and [board](../sim/content_delve_deeds.go) readers.

For a custom `on_use` function, give the card, ability or equipment an explicit `role`. That keeps combat and deck filters independent of the artwork.

## Enemies

Use `plan` for a repeating sequence of moves. Use `choose` when the enemy needs to decide what to do. [Enemy tests](../sim/content_test.go) cover the first move, memory, summoning and scripted moves.

## Auras

Give an aura to someone who gains an ability or condition for a time. An effect says what it does. The aura groups effects and sets how they combine. Each source says how much it gives and for how long.

For a single matching effect at strength 1, put `aura = { max_stacks = 99 }` inside `effect`. [Fierce, Mending and Aegis](../assets/content/conditions/boons.lua) show three uses.

Set `hidden = true` to keep an aura out of player status lists, signs, tooltips and logs. Only hidden auras can omit all effects and hooks. For a one-stack marker, omit `max_stacks`, set `lasts = 1` and use `more = "starts_again"` to refresh it. Generated wording omits the hidden name, so describe the outcome players can see.

Use `game:has` to check for an effect. For example, [Stunned](../assets/content/conditions/control.lua) checks for `unshaken` before it takes effect.

[Fields and duration](../sim/content_auras.go) · [How sources combine](../sim/grants.go) · [Content checks](../sim/content_policy_test.go)

### Signs

The game works out symbols from deeds when it can. Otherwise supply `signs`, one string per line. Put the quantity before its symbol. Use `n` for strength and `>` between a condition and its result. Type `signs` in a terminal fight to [check the result](../sim/signs_test.go).

### Moments

A hook runs when an event happens. Check the [list of moments](../sim/moments.go) for the event and what its amount means. If no hook fits, add one that other content can use. Keep rules for a single item in Lua.

- `on_swing` runs when an enemy’s attack is over, even if it missed or you blocked it all. `on_hurting` only runs if some of it got through.
- `on_applied` runs when someone first gets an aura. `on_raised` runs when they already have it and get more. Its strength only counts what’s new.
- `on_called_back` runs when a script ends an aura early with `game:call_back`. The aura has already gone by then, but its strength still counts.
- `on_dodge` runs when a Blinded enemy misses. [Dodging with exertion](../sim/dodging.go) can prevent damage without triggering it.
- `on_guarded` runs when your block or Protection stops damage, and its amount is how much.
- `on_moved` runs once for each card that moves an enemy, after you’ve paid for the card.
- `before_scale` adds a percentage to every hit, after any other bonuses. It works for enemies too.

### Stopping something

For a [move you can stop](../assets/content/README.md#stop-something), use a list with `stop()`. This lets the preview show the result without performing the action.

## The board

The [Lua guide](../assets/content/README.md#three-stacks-and-exploration-items) has a complete three-pile example. The [loader](../sim/stack_content.go) checks the pools at each threat tier, the supply of rooms and the exploration items. Explicit stair scenarios still use their [older checks](../sim/content_delve.go), and support pairs.

[Arrival rules](../sim/delve_rules.go) · [Board actions in Lua](../sim/scripts_row.go)

## Rules for scripts

Use `local` for variables and helper functions. The loader rejects assignments to globals, even inside a hook. A hook can read a number or call a helper from its file, but it can’t change a captured variable or share a table between calls. Use an aura to keep an effect in play.

A preview may ask the same question several times. Keep [queries](../sim/scripts_game.go) free of changes to the game. The [script runner](../sim/scripts.go) limits what scripts can access and how long they run. Test each branch in a scenario. An error can stay hidden until the game takes that branch.
