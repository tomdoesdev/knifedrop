# Add a card, enemy or ability

Start with a [scenario](tech.md#runs-as-files) that shows what the player should see. Write the rule in [Lua](../assets/content/). Use [debug content](tech.md#runs-as-files) in it, so that changing real cards or classes later won't break it. Then run the scenario and try it in the terminal.

[Example] To see how an item responds when a card moves an enemy, open the [Shepherd’s Crook](../assets/content/items/shepherds_crook.lua). Run `mise run headless -- scenarios/equipment-crook-gets-breath-back.jsonl`. A swap moves 2 enemies. You get exertion back once.

## Where everything goes

Keep each enemy or item in the same file as its own cards and effects. A class has a folder, with a file for its cards and another for its fragments. Put shared effects in [conditions](../assets/content/conditions/). Files load in path order. They can refer to one another in either direction. Use `after` when the order of effects matters.

### Adding an ability

| To add | Write | Where to register it |
|---|---|---|
| A card for a class | A `card` with a `class`, in the class’s `cards.lua` | Nothing, or the class’s `deck` to start with it |
| A star | An entry in the card’s `stars`, with only what’s different | Nothing |
| A memory fragment | A `fragment` with a `class`, in the class’s `fragments.lua` | Nothing |
| A class | A folder in `classes/`, with a `class` and at least 3 fragments | An adventurer’s `class`, to start as one. An elite’s `classes`, to win its fragments |
| An elite | A `delve_card` with `classes`, and an `enemy` | `led_by` in `dungeons.lua` |
| A stop on the map | A `delve_stop`, in `board/stops.lua` | `loud` or `quiet` in `dungeons.lua`, or `one_of` for an event |
| A card for anyone to find | A `card` with `suits`, in `cards/unknown_memories.lua` | Nothing |
| Equipment | A file in `items/` | `finds`, under `equipment` in `dungeons.lua` |
| An enemy | An `enemy`, in the file for its kind | The monster card’s `teams` for the stair and `enemies` for other encounters |
| A card on the board | A `delve_card`, in `monsters/` or `board/` | A `deck` in `dungeons.lua` |

See [how to animate a swing or finisher](look/building.md#how-everyone-moves).

### Fields

Run `mise run fields` to list the top-level Lua fields and types the game checks when loading the current content. The list includes optional fields. For nested fields or cases the current content doesn’t use, check the readers below.

| Definition | Reader and validation | Working example |
|---|---|---|
| Combat cards | [Cards](../sim/content_cards.go), [strikes and totems](../sim/content_placed.go) | [The Pugilist’s cards](../assets/content/classes/pugilist/cards.lua) |
| Equipment | [Items](../sim/content_items.go) | [Grudge Plate](../assets/content/items/grudge_plate.lua) |
| Classes and what’s always true | [Classes](../sim/classes.go) | [The Pugilist](../assets/content/classes/pugilist/class.lua) |
| Fragments | [Fragments](../sim/fragments.go) | [The Pugilist’s fragments](../assets/content/classes/pugilist/fragments.lua) |
| Stars | [Stars](../sim/growth.go) | [The Pugilist’s cards](../assets/content/classes/pugilist/cards.lua) |
| Maps and what a stop offers | [Maps](../sim/map_plan.go), [offers](../sim/offers.go) | [Dungeons](../assets/content/dungeons.lua), [stops](../assets/content/board/stops.lua) |
| Chains | [Chains](../sim/content_chains.go) | [A debug chain](../scenarios/content/debug.lua) |
| Adventurers and enemy plans | [People](../sim/content_people.go) | [Adventurers](../assets/content/adventurers.lua), [Rats](../assets/content/monsters/rats.lua) |

### Card descriptions

Use a placeholder for both the value and the unit. For example, `Deal {damage}.` shows the damage the attack would deal. If the card gives a bonus in certain ranks, use `critical` for the extra line or `{range}` in the main sentence.

[Example cards](../assets/content/classes/pugilist/cards.lua) · [How the game fills in values](../sim/descriptions.go) · [Preview tests](../sim/descriptions_test.go) · [Writing for players](writing.md)

### Keywords

List a card’s [keywords](combat.md#keywords) in `keywords`, such as `keywords = { "retain" }`. The game puts them on the card as labels and explains them, so leave them out of the description. A card can’t have both Retain and Ethereal, or both Expend and Purge.

An effect can change the keywords on your cards, so a fragment, an item or an aura can too. Say which cards: a shape, such as `"attack"`, one card’s ID, or `"all"` for everything except bad cards. If one effect gives a keyword and another takes it away, the card doesn’t have it.

```lua
effect {
  id = "steady_hands", name = "Steady hands", text = "you keep your attacks when your turn ends",
  give_keywords = { retain = "attack" },
}
```

[Every keyword](../sim/keywords.go)

### Power budget

Run `mise run budget` to compare what every card does with what it costs. It lists the weakest and strongest cards first. Name a card to see how its points add up, such as `mise run budget -- flurry_of_blows`.

Change the prices to suit the game you want, in the card builder’s Prices tab or in [the file](../cmd/budget/prices.lua). A card can’t be scored until everything it does has a price. If a card should break the budget, add an `exception` to the file and say why. A memory fragment has a price too, for what it adds each time you use its card. You set that by hand, because it depends on the card. A score is a reason to look at a card. [Play](plan.md) decides whether it’s right.

### Card builder

Run `mise run cards` to change your cards, or make new ones. It opens in its own window. The wording and score update as you type, using the game’s own rules and the same prices as `mise run budget`. The builder keeps drafts outside the project until you save. A saved card is in the game straight away, and only the lines you changed are rewritten. Run `mise run check` after you save, because recorded runs may no longer work.

Choose “New card” to make one. Every card has to come from somewhere, so say whether an unknown memory offers it or it belongs to a class. A class can start with some copies too. The builder works out its ID from its name. Until you [draw its picture](look/building.md#change-a-picture), the game shows a placeholder. To put a new card in a chain, edit the Lua.

Use **Prices** to search for a price, browse a category or show only what **Needs a price**. If a card can’t be scored, choose “Set a price” on that card. The tab shows which scores would change before you save. Prices don’t change the rules, so recorded runs still work.

A gold dot on a tab marks unsaved edits. The builder restores drafts and the effect trial setup when you reopen it. It skips card, class, price and deck drafts whose original files no longer match. If the effect library changed, choose **Recover a copy** to keep your edits under a new ID. Review the attachment before saving.

`mise run cards-app` makes an app that you can open from Finder. The rules are built into it, so make it again after you change any Go code. If you forget, the app tells you that it’s old. `mise run cards` is always up to date. To use the builder in a browser, run `mise run cards-web`.

**Stars** are at the top of a card. Choose ★, ★★ or ★★★ to change what the card does with that many. Each has its own preview, and its score says how much better it is than the one before. If you change something with 1 star, any later star that was the same changes too. The file only says what’s different.

Type in **Keywords** to find a [keyword](combat.md#keywords) by name or description. Choose a suggestion or press Enter to add it. If it replaces another keyword, the suggestion says which one. Click × to remove a tag or press Backspace in the empty field to remove the last tag. A keyword needs a price before the builder can score it. An effect that gives or takes away keywords has to be written in Lua.

**Combat role** controls which rules match a card, item or ability. **Auto** uses its actions. A swap alone is neutral. A swap with direct damage is offensive. Choose **Neutral**, **Offensive**, **Defensive** or **Both** to override that choice. A card marked **Both** uses the attack frame and matches both filters. It triggers an attack only once per resolution.

Under **Effects**, search for an aura and choose the entry labelled **Aura** to set its role. Auras start neutral. Their role is independent of whether they help or harm the holder. Use **Has offensive aura** or **Has defensive aura** to check a holder. Use **Is offensive** and **Is defensive** to check a card play, ability use or equipment activation. Using an item or your ability still has its own trigger.

Choose **Action list** to combine triggers. For a trigger such as **Calculate attack damage**, choose **Amount based on** to enter a fixed amount or scale it by strength, attacks or exertion. Interceptions include a required `stop()` action. Add any actions that should run when the effect stops something. **Play negative cards as** lets a negative card borrow an ordinary card’s action while the effect is active.

The choices under **Add action** depend on the trigger. **Leech health** needs an event amount, **Revive on death** needs a death and **Shuffle in negative cards** happens before the opening shuffle. An action on a health loss can check the damage type. The same check on a turn start would have no damage to inspect.

The builder leaves custom scripts and hand-written signs in Lua. Review the wording and signs when changing the amount or action.

Choose **Add action** on a card, fragment, effect, item or ability. Steps run from top to bottom. Use **Move up** to change the order.

- **Who to** applies to one step. For example, deal fire damage to the target and its neighbours, then give a status to **The target** alone. Use **Enemies hit earlier** to follow the enemies you hit even if they moved.
- **Times** repeats damage. To repeat all the actions on an attack, use the **Repeat an attack** effect.
- **Use a calculated amount** lets you count status stacks, health lost or exertion spent. Set a multiplier, divisor, rounding and limits. **Add a condition** checks the current value before that step.
- **Draw cards** takes cards from the deck. **Create cards** adds new copies. You can discount those cards for this turn or while held, and limit the discount to one type.
- **Delay a move** adjusts the enemy’s countdown. Choose how many turns and whether to delay attacks, preparations or both.

To deal 3 damage normally and 8 against a Burning enemy, set **Damage** to 3. Choose **Add a condition**, then **Has aura**, **Selected enemy** and **Burning**. Choose **Change amount** and enter 8 under **Damage instead**. This still counts as one hit.

You can also use **Has aura** under a trigger in **Effects**. Choose **You**, **Selected enemy**, **Any enemy** or **Every enemy**. An enemy waiting for a free rank does not count. Choose **No** to invert the test. For example, **Any enemy** with **No** means nobody in the line has the aura.

Open **Try against three enemies** before saving. Aim at rank 2 to check a sweep. Use **Starting aura** to compare hits with and without Burning. Review each hit, status change and countdown.

Choose **Move or swap enemies** for movement. **Move** pushes the target back or pulls it forward by up to five ranks. **Swap** exchanges the target with the enemy in a chosen rank, or exchanges two occupied ranks without aiming. For example, select **1** and **3** to trade those enemies without disturbing rank 2. A fragment that triggers when you play a card needs fixed ranks because the trigger has no target.

An Immobilized enemy stays in place, even if another enemy would displace it. **Allow moving Immobilized enemies** makes an exception for that action. Stability still stops the move. This exception only affects enemies.

Add **Movement** under **Keywords** if the player must be able to move to play the card. For an ability or equipment action, tick **Movement action**. Immobilized blocks these actions before they spend a card or charge. Moving an enemy alone does not require the player to move.

A swap with **Requires player movement** already has this restriction. Choose an enemy behind rank 1. Later actions aimed at **The target** follow that enemy to the front. Add **Give an aura** to Immobilize them, or **Deal damage** to make the card an attack in **Auto**.

Choose **Add triggered effect** on a saved card. Pick **Use existing rule** to reuse a compatible effect, or **Start from** to build a new one. The trial shows which test card stands in for your card. Editing a shared rule affects every attachment.

Under **Effects**, filter by **Editable** or **Lua only**. Choose a trigger under **When**. In **Result**, choose the action first. For **Gain a status**, select the status and set how many turns it lasts. Set the amount and delivery time below. In the test fight, open **Turn statistics** to check plays, hits and health changes.

For more than one result, start from **Action list** or choose **Use an action list** on a compatible immediate result. Add actions under one trigger, or add a second trigger. Update the in-game description after changing a list. **Edit an item or ability** changes an adventurer’s ability or an item’s active action, including uses per fight. You can use 1 item and your ability each turn.

Open **How it works** to check the calculation or **Edit wording** to write your own description. **Undo** reverses one edit. **Reset** returns to the rule and attachment you started with.

**How it looks** is on every saved card, aura and memory fragment. For a card, choose a movement for each blow, and the effects on you, on whoever it reaches, and in between. The preview shows how anyone in the game would do it. You can only see effects in the game itself. A look has its own save button, because it never changes the rules or a recorded run. To change how an item, an ability or an enemy looks, or to make a new movement or effect, [edit the Lua](look/building.md#how-everyone-moves).

Run `mise run cards-ui` to test the builder in a temporary project with Bun and Chrome. Outside macOS, set `CHROME` to the browser executable.

Define a new combat action in the [list of deeds](../sim/deeds.go): what it’s given, what it does, how to say it and which symbols show it. The loader reads its arguments from [the same list the builder uses](../sim/action_spec.go), so you don’t write a reader. If it needs something no other deed has, add a field to [`Deed`](../sim/deed.go). Keep that plain data, with no functions, so that pricing and previews can read it. If it should share another deed’s price, say so in [the budget](../budget/prices.go). To offer it in the builder, add its labels to the [builder’s list](../cmd/cards/deeds.go). The editor reads valid triggers, targets, damage types, durations and formula inputs from the simulation. The [metric definitions](../sim/metrics.go) also decide which subjects each formula can read. A test checks that every combat action has an editor or an explicit reason to stay in Lua. Run `mise run cards-ui` to check authoring against a temporary project.

### Deck builder

Choose the Decks tab in the card builder to see how strong a deck is and which cards hold it back. You can change any deck in the game, or make a new one. [Judge a deck](decks.md) explains the scores.

“Play test fights” compares 2 decks. “Test each card” plays the same fights with 1 fewer of each card.

Your decks are saved in [their own file](../cmd/budget/decks.lua), apart from the game. To use one in the game, choose “Put it in the game”. You’ll see every line that would change before anything is saved. Run `mise run check` afterwards, because recorded runs may no longer work.

The deck becomes what everyone who starts as that class has.

If you drop a card that has no class, and nothing else gives you it, an unknown memory offers it instead. The card moves to [that file](../assets/content/cards/unknown_memories.lua), and the builder says so before you confirm.

### Class editor

Choose the Classes tab in the card builder to change a class’s name, what’s always true of it, and its fragments. It shows the class’s starting deck and cards too, with links to change them.

Your changes stay together until you save. The builder shows every line that would change, and any problem the game would have with it. Run `mise run check` after you save, because recorded runs may no longer work.

- **For a fragment**, choose which cards it fits, then add triggers and actions. The builder can suggest the wording.
- **If a fragment is written as code**, the builder names its file, and you change it there.
- **A class needs at least 3 fragments**, so that an elite always has something to offer.

To make a whole new class, [write it in Lua](#adding-an-ability). Fragment triggers come from the [same registry](../sim/action_spec.go) that checks which effects can run during a card play. The builder lists every trigger available to that card.

### Deeds

A deed is one action, such as dealing damage or drawing a card. List deeds in the order they should happen. Use a [calculated amount](../assets/content/README.md#set-targets-and-calculate-amounts) for values that depend on the fight. See the [Lua reference](../assets/content/README.md) for arguments and the [combat](../sim/content_deeds.go) and [board](../sim/content_delve_deeds.go) readers for checks.

## Enemies

Use `plan` for a repeating sequence of moves. Use `choose` when the enemy needs to decide what to do. [Enemy tests](../sim/content_test.go) cover the first move, memory, summoning and scripted moves.

## Auras

Give an [aura](auras.md) to someone who gains an ability or condition for a time. An effect says what it does. The aura groups effects and sets how they combine. Each source specifies how much it gives and for how long.

Use `game:has` to check for an effect. For example, [Stunned](../assets/content/conditions/control.lua) checks for `unshaken` before it takes effect.

[Fields and duration](../sim/content_auras.go) · [How sources combine](../sim/grants.go) · [Content checks](../sim/content_policy_test.go)

### Signs

The game works out symbols from deeds when it can. Otherwise supply `signs`, one string per line. Put the quantity before its symbol. Use `n` for strength and `>` between a condition and its result. Type `signs` in a terminal fight to [check the result](../sim/signs_test.go).

### Moments

A hook runs when an event happens. Check the [list of moments](../sim/moments.go) for the event and what its amount means. If no hook fits, add one that other content can use. Keep rules for a single item in Lua.

[Example] `on_dodge` runs when a Blinded enemy misses. [Dodging with exertion](../sim/dodging.go) can prevent damage without triggering that hook.

[Example] `on_guarded` runs when your block or Protection stops damage, and its amount is how much. `on_moved` runs once for each card that moves an enemy, after you’ve paid for the card. `before_scale` adds a percentage to every hit, after your other bonuses.

The loader compiles [numeric modifiers](../assets/content/README.md#change-a-number) once. For example, `before_attack = n * (exertion / 4)` gives a bonus for each complete group of four exertion. At seven exertion and strength three this adds three damage to each hit.

### Stopping something

For a [move you can stop](../assets/content/README.md#stop-something), use a list with `stop()`. This lets the preview show the result without performing the action.

## The board

A level deck can contain ordinary monsters, prizes and events. [The loader](../sim/content_delve.go) checks that the Stair can deal a hand and link each row at every alert level. Keepers, elites, loot and surviving summons enter separately.

[Board cards, stops and teams](../sim/content_delve.go) · [Arrival rules](../sim/delve_rules.go) · [Board actions in Lua](../sim/scripts_row.go)

## Rules for scripts

Use `local` for variables and helper functions. The loader rejects assignments to globals, including built-in names such as `card` and `math`, even inside a hook. A hook can read a number or call a helper from its file, but it cannot change a captured variable or share a table between calls. Use an Aura to keep an effect in play.

A preview may ask the same question several times. Keep [queries](../sim/scripts_game.go) free of changes to the game. The [script runner](../sim/scripts.go) limits what scripts can access and how long they run. Test each branch in a scenario. An error can stay hidden until the game takes that branch.
