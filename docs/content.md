# Add a card, enemy or ability

Start with a [scenario](tech.md#runs-as-files) that shows what the player should see. Write the rule in [Lua](../assets/content/). Use [debug content](tech.md#runs-as-files) in it, so that changing real cards or classes later won't break it. Then run the scenario and try it in the terminal.

[Example] To see how an item responds when a card moves an enemy, open the [Shepherd’s Crook](../assets/content/items/shepherds_crook.lua). Run `mise run headless -- scenarios/equipment-crook-gets-breath-back.jsonl`. A swap moves 2 enemies. You get exertion back once.

## Where everything goes

Keep each enemy or item in the same file as its own cards and effects. A class has a folder, with a file for its cards and another for its fragments. Put shared effects in [conditions](../assets/content/conditions/). Files load in path order. They can refer to one another in either direction. Use `after` when the order of effects matters.

### Add an encounter or exploration item

Start with the [Lua examples](../assets/content/README.md#three-stacks-and-exploration-items). Declare cards and items once, then edit the [dungeon](../assets/content/dungeons.lua) to choose which piles use them. A pile’s `orders` fix the sequence. Each `"*"` takes one eligible draw from its weighted pool. The dungeon grants up to two exploration items independently of combat equipment.

### Adding an ability

| To add | Write | Where to register it |
|---|---|---|
| A player ability | An `ability` with `on_use`, or an inline table | Set an adventurer’s `ability` to its ID in [adventurers.lua](../assets/content/adventurers.lua) |
| A card for a class | A `card` with a `class`, in the class’s `cards.lua` | Nothing, or the class’s `deck` to start with it |
| A star | An entry in the card’s `stars`, with only what’s different | Nothing |
| A memory fragment | A `fragment` with a `class`, in the class’s `fragments.lua` | Nothing |
| A class | A folder in `classes/`, with a `class` and at least 3 fragments | An adventurer’s `class`, to start as one. An elite’s `classes`, to win its fragments |
| An elite | A `delve_card` with `classes`, and an `enemy` | `led_by` in `dungeons.lua`. To see more of them, add `elite` to another pile order |
| An ordinary encounter | A `delve_card` with `teams`, in `monsters/` | `meets` in `dungeons.lua`. For the first few fights, `meets` under `early` |
| A stop in a pile | A `delve_stop`, in `board/stops.lua` | A pile order or pool in `dungeons.lua`, or `one_of` for an event |
| A card for anyone to find | A `card` with `suits`, in `cards/unknown_memories.lua` | Nothing |
| Equipment | A file in `items/` | `finds`, under `equipment` in `dungeons.lua` |
| An enemy | An `enemy`, in the file for its kind | The monster card’s `teams` for stacks and `enemies` for other encounters |
| A room or prize | A `delve_card`, in `monsters/` or `board/` | A pile order or pool in `dungeons.lua` |
| A tool | An `item` with `exploration` and `charges` | `stacks.tools` in `dungeons.lua` |
| [A tougher kind of fight](board.md#how-tough-a-fight-is-example) | An `aura`, in `dungeons.lua` | `fights` in `dungeons.lua` |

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
| Stack orders, enemies and services | [Loading](../sim/stack_content.go), [dealing](../sim/stack_deal.go), [offers](../sim/offers.go) | [Dungeons](../assets/content/dungeons.lua), [stops](../assets/content/board/stops.lua) |
| Chains | [Chains](../sim/content_chains.go) | [A debug chain](../scenarios/content/debug.lua) |
| Adventurers and enemy plans | [People](../sim/content_people.go) | [Adventurers](../assets/content/adventurers.lua), [Rats](../assets/content/monsters/rats.lua) |

Each `ability` slot, `stacks` plan, `early`, `equipment`, `always`, `while_used`, `clear`, `choose` and `rule` takes one record. A one-record wrapper still works. An ability can also name a shared definition. For plans, levels, offers and lists of actions, keep entries in order without gaps or named fields alongside the entries.

For an unknown memory, set a fixed weight with `suits = 2`. Use a callback for a weight that changes with the person. Studio writes a number for new memories and leaves existing functions in place. An explicit zero never wins a draw. Omitting the field leaves the card outside this pool.

### Card descriptions

A negative card can use its description as its plain text. A separate `text` overrides that summary. For a custom `on_use` function, give the card, ability or equipment activation an explicit `role`. That keeps combat and deck filters independent of the artwork. Older libraries without roles retain the previous sign fallback.

Use a placeholder for both the value and the unit. For example, `Deal {damage}.` shows the damage the attack would deal. If the card gives a bonus in certain ranks, use `critical` for the extra line or `{range}` in the main sentence.

If a card gives out an aura, let its words read the numbers from that aura. Then you only change each number in one place.

* `{gripped.gripped_home}` is how strong the effect `gripped_home` is in the aura `gripped`, for 1 stack.
* `{weaken.lasts}` is how many turns the aura `weaken` lasts.

This works in a card’s `description` and `critical`, and in an effect’s `text` and `signs`. The number is the one in the Lua file, so it doesn’t change during a fight. If the aura doesn’t have that effect, the game won’t load, and Studio won’t save. [How it works](../sim/strength_words.go) · [Tests](../sim/strength_words_test.go) · [Example hexes](../assets/content/classes/shaman/hexes.lua)

If a card can only be aimed at certain ranks, give the first and last, such as `only_ranks = { 1, 2 }`. Its description has to say `{only_ranks}`. The card builder keeps this field, but you can only change it in the card’s file.

[Example cards](../assets/content/classes/pugilist/cards.lua) · [How the game fills in values](../sim/descriptions.go) · [Preview tests](../sim/descriptions_test.go) · [Writing for players](writing.md)

### Reusable text and inline icons

Run `mise run cards` and open **Browse → Placeholders → New placeholder**. Give it a name and check its ID. The ID becomes the part inside braces and stays fixed after you save. A name can change later. IDs start with a lowercase letter and use lowercase letters, digits and underscores. Built-in names and aura IDs are reserved.

* **Image icon** lets you choose a symbol, coin or previous import. **Import PNG** copies a local image into the project when you save. Use a PNG up to 512 × 512 pixels and 512 KB. A square with a transparent background works well. The **Text alternative** stands in for it in plain text.
* **Combat value** reads the same facts as an effect. Use **Current fight** for a value before the play, such as the selected enemy’s health or your stacks of a status. Choose a moment under **Read at** for event facts. For instance, **Each direct blow → Event amount** reads the first matching blow in the play forecast. Choose a reacting effect to read its strength. Multiplication, division, rounding, addition and the minimum and maximum use the same order as an effect. Yes and no give 1 and 0. Showing a result from a hidden status needs explicit permission.

In a card’s **Wording** or rank bonus, put the cursor where the token belongs or select text to replace. Choose **Insert placeholder** to search saved tokens and the built-ins available for those actions. **New placeholder → Save & insert** returns to the same place. Keep `{damage}` for the game’s usual damage symbol, bonuses and multi-hit formatting. Mix it with your own tokens, for example `Deal {damage}. {my_icon} Impact {my_value}.` once those IDs exist. Double literal braces, as in `{{example}}`. Use up to 64 live values in each caption.

Use **Test this card** to see a play forecast. The static card shows **Fallback text**. A selected-enemy fact needs an aim. Event facts use the first matching event during the forecast, including a forced turn, and follow the chosen enemy for aimed hits. If no such event occurs, or a hidden draw makes the result uncertain, the fallback stays in place. A card cannot predict an arbitrary future event.

**Used by** links back to cards using the token. Remove references before choosing **Remove placeholder**. Studio checks saved definitions including upgrades and scenario cards, and keeps the art for reuse. Save `assets/content/placeholders.lua` and any imported files under `assets/look/inline/` with the project. Manually edited declarations are available for use but protected from rewriting.

### Dice and enchantments

Run `mise run cards`, then choose **New die** or **New enchantment**. Studio works out the ID from the name. It stays fixed after you save. Both go in `assets/content/dice.lua`.

* **A die** has 6 numbers. Opposite sides are above and below each other in the form. **Always on it** is for enchantments that every die of this kind has. **Room for more** is how many you can add during a run.
* **An enchantment** goes on the whole die, on one side, or on either. It can change what its side shows, put others on each side, or do something. **Add trigger** has the same actions as a memory fragment. It also has the moments when you roll, spend, turn or don’t use the die.

The die beside the form shows every side. Choose a side to put it up. An enchantment that only goes on one side goes on that one.

Use **Try it in a fight** to play any card with your die, or to end your turn without using it. The same fight runs with a plain die, so you can compare them. Choose **The first enemy has 1 health left** to see what happens when you defeat it. If a card needs charging, this only puts your die towards it.

**Where it is** lists the files that use your die or enchantment. A new one isn’t in the game until something gives it out. Events and adventurers can, and you change what they give in Lua. You can’t remove something while other content needs it.

If one uses custom Lua, the form shows it but can’t change it. [Every option](../assets/content/README.md#kinds-of-dice-and-enchantments) · [How Studio reads and saves them](../cmd/cards/dice.go) · [Tests](../cmd/cards/dice_test.go)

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

**Browse** opens your library. Pick a type, then use the filter, grid or list to find an entry. Return to **Browse** for the same search and scroll position. Press **⌘K** or **Ctrl+K** to search across types and workspaces. Use the arrow keys and Enter to open a result. In a narrow window, **Preview** switches from the form to the test or budget panel. **Edit** takes you back.

Choose **Edit Lua** to work on the [whole source file](#edit-lua-in-studio). **Lua files** in the top bar also lists game and scenario files that have no form, including enemies, board rules and dungeons.

The **New** button creates another document of the selected type. Its arrow opens a menu with all creation choices. For effects and auras, check the destination shown under the choice. From a card or class, new rules and auras go to **Game content**. From a debug entry they stay in **Debug only**.

Choose “New card” to make one. Every card has to come from somewhere, so say whether an unknown memory offers it or it belongs to a class. A class can start with some copies too. The builder works out its ID from its name. Until you [draw its picture](look/building.md#change-a-picture), the game shows a placeholder. To put a new card in a chain, edit the Lua.

Use **Prices** to search for a price, browse a category or show only what **Needs a price**. If a card is missing a price, choose “Set a price” on that card. Combat-dependent effects have no fixed score. Try those cards in a fight preview to see how their conditions affect the result. You can still set prices for their ordinary actions. The tab shows which scores would change before you save. Prices don’t change the rules, so recorded runs still work.

A dot on a document tab marks unsaved edits. Open several new cards, auras, effects, decks or classes at once. **Open tabs** lists them all when space runs out. **Keep draft & close** removes the tab and keeps the draft in Browse and quick search. The **Unsaved** filter finds it again. Look changes have their own save button.

When two windows edit the same project, the second writer keeps a separate recovery copy. Its address includes `#recovery=` and a copy ID. A reload restores that window’s work. After reopening Studio, use **Recovery…** on the tab strip to switch between copies by date. When a quick action or aura has changed on disk, review keeps independent edits and asks which version to use for conflicting fields. The list of actions counts as one field.

The builder remembers tabs, drafts, theme and trial settings for each project. If another save changes the source of a draft, the builder keeps the draft for comparison. **Review on latest version** is available for compatible changes. For a rule, **Recover a copy** keeps the edit under a new ID. Review its attachment before saving. **Discard draft** removes the local edit.

`mise run cards-app` makes an app that you can open from Finder. The rules and web interface are built into it, so make it again after changes to either. Finder opens the last project you used. To select a particular checkout, run the app’s executable from that checkout’s root with the builder closed. If you forget, the app tells you that it’s old. `mise run cards` is always up to date. To use the builder in a browser, run `mise run cards-web`.

**Stars** are at the top of a card. Choose ★, ★★ or ★★★ to change what the card does with that many. Each has its own preview, and its score says how much better it is than the one before. If you change something with 1 star, any later star that was the same changes too. The file only says what’s different.

Type in **Keywords** to find a [keyword](combat.md#keywords) by name or description. Choose a suggestion or press Enter to add it. If it replaces another keyword, the suggestion says which one. Click × to remove a tag or press Backspace in the empty field to remove the last tag. A keyword needs a price before the builder can score it. An effect that gives or takes away keywords has to be written in Lua.

**Combat role** controls which rules match a card, item or ability. **Auto** uses its actions. A swap alone is neutral. A swap with direct damage is offensive. Choose **Neutral**, **Offensive**, **Defensive** or **Both** to override that choice. A card marked **Both** uses the attack frame and matches both filters. It triggers an attack only once per resolution.

Under **Browse → Auras**, search by aura name or ID and open its entry to edit its role, duration, stack limit and visibility. Auras start neutral. Their role is independent of whether they help or harm the holder. Use **Has offensive aura** or **Has defensive aura** to check a holder. Use **Is offensive** and **Is defensive** to check a card play, ability use or equipment activation. Using an item or your ability still has its own trigger.

Choose **Action list** to combine triggers. For a trigger such as **Calculate attack damage**, choose **Amount based on** to enter a fixed amount or scale it by strength, attacks or the dice you’ve used. Interceptions include a required `stop()` action. Add any actions that should run when the effect stops something. **Play negative cards as** lets a negative card borrow an ordinary card’s action while the effect is active.

The choices under **Add action** depend on the trigger. **Leech health** needs an event amount, **Revive on death** needs a death and **Shuffle in negative cards** happens before the opening shuffle. An action on a health loss can check the damage type. The same check on a turn start would have no damage to inspect.

Studio’s visual forms edit literal fields and action lists. They preserve computed or commented logic in the Lua file. You can inspect generated effects and use them in other definitions. Write separate aura strengths in `effects` when you need to tune them individually. [Example hexes](../assets/content/classes/shaman/hexes.lua).

Use **Edit Lua** for custom scripts and hand-written signs. Review the wording and signs when changing the amount or action.

Choose **Add action** on a card, fragment, effect, item or ability. Steps run from top to bottom. Use **Move up** to change the order.

- **Who to** applies to one step. For example, deal fire damage to the target and its neighbours, then give a status to **The target** alone. **Original rank** uses whoever stands there now. **Original sweep group** follows the enemies in the initial aim, even if a check skips the sweep. **Enemies hit earlier** counts each surviving enemy actually hit once. Opening and saving an old sweep preserves its original source. Editing the list makes its shared aim explicit.
- **Times** repeats damage. To repeat all the actions on an attack, use the **Repeat an attack** effect.
- **Use a calculated amount** lets you count status stacks, health lost or exertion spent. Set a multiplier, divisor, rounding and limits. **Add a condition** checks the current value before that step. A failed step leaves the next step free to run. Under **Given**, a failed check leaves a once-per-turn trigger available. Both use [the same comparison format](../assets/content/README.md#set-targets-and-calculate-amounts) and [bounded calculation](../sim/formula.go).
- **Draw cards** takes cards from the deck. **Create cards** adds new copies. You can discount those cards for this turn or while held, and limit the discount to one type.
- **Delay a move** adjusts the enemy’s countdown. Choose how many turns and whether to delay attacks, preparations or both.

To deal 3 damage normally and 8 against a Burning enemy, set **Damage** to 3. Choose **Add a condition**, then **Has aura**, **Selected enemy** and **Burning**. Choose **Change amount** and enter 8 under **Damage instead**. This still counts as one hit.

You can also use **Has aura** under **Given** in **Effects**. Choose **You**, **Selected enemy**, **Any enemy** or **Every enemy**. An enemy waiting for a free rank does not count. Choose **No** to invert the test. For example, **Any enemy** with **No** means nobody in the line has the aura.

Open **Try against three enemies** before saving. Aim at rank 2 to check a sweep. Use **Starting aura** to compare hits with and without Burning. Review each hit, status change and countdown.

Choose **Move or swap enemies** for movement. **Move** pushes the target back or pulls it forward by up to five ranks. **Swap** exchanges the target with the enemy in a chosen rank, or exchanges two occupied ranks without aiming. For example, select **1** and **3** to trade those enemies without disturbing rank 2. A fragment that triggers when you play a card needs fixed ranks because the trigger has no target.

An Immobilized enemy stays in place, even if another enemy would displace it. **Allow moving Immobilized enemies** makes an exception for that action. Stability still stops the move. This exception only affects enemies.

Add **Movement** under **Keywords** if the player must be able to move to play the card. For an ability or equipment action, tick **Movement action**. Immobilized blocks these actions before they spend a card or charge. Moving an enemy alone does not require the player to move.

A swap with **Requires player movement** already has this restriction. Choose an enemy behind rank 1. Later actions aimed at **The target** follow that enemy to the front. Add **Give an aura** to Immobilize them, or **Deal damage** to make the card an attack in **Auto**.

Choose **Add triggered effect** on a saved card. Pick **Use existing rule** to reuse a compatible effect, or **Start from** to build a new one. The trial shows which test card stands in for your card. Editing a shared rule affects every attachment.

Under **Effects**, filter by **Editable** or **Lua only**. The rule form reads from top to bottom.

1. **Given** holds optional checks. Leave it empty to run every time the trigger fires. With two or more checks, choose **All conditions** or **Any condition**.
2. **When** sets the trigger and, where available, **Once per turn**. The trigger determines which checks and actions are possible. Review any removals before confirming a switch.
3. **Then** sets the action, amount, limits and delivery time. For **Gain a status** or **Give target a status**, set turns to **0** to use the aura’s own timer.

To track a temporary condition, open **Browse → Auras**. Choose **Game content** to make the aura available on cards, or **Debug only** to keep it in test fights. Select **New aura**. Give it a name and check the Lua ID before saving. The ID stays fixed when you rename it. Leave the **Effects** list empty and **Hidden from players** checked. The default marker lasts one turn, has one stack and refreshes when gained again. You can also choose **New status** under **Attach** when writing an effect.

The Effects list includes definitions generated by Lua helpers. You can link these effects and inspect them in Studio. Edit the helper in Lua to change a generated definition. Open the granting aura to change its artwork. An aura without artwork uses the memory coin until you choose an image.

Bleeding consumes its own stacks. It must be the only named effect on its matching aura, at strength one. Use an action that gives Bleeding to apply it from a different source. A holder restriction such as `only = "them"` applies to behavior, tag queries and wording.

Open any aura to see **Effects**. **Add effect** attaches a named effect. Each row has its own **Strength** per stack. For example, **Barbed** grants **Barbs ×1**, so two stacks supply a strength of two to Barbs. Add other effects in separate rows. Use the picker in a row to replace that effect, or **Remove** to detach it. A visible aura needs at least one effect or its own Lua behavior.

**Open effect** takes you to the shared definition in its own tab. Editing that definition can affect every owner. Changing a strength or removing a row on the aura only changes that aura. The test fight uses the saved versions of linked effects. Save a definition before testing its changes from another tab. Custom hooks stay in Lua. When Lua calculates the list, you can inspect the resulting effects and strengths but must change that mapping in the file.

After saving, pick the aura in **Give an aura** on a card or in a rule’s **Then** section. In another rule, use **Given → Add condition → Has aura** for a **Yes** or **No** check, or **Status stacks** for a count. Open **Starting conditions** in the test fight to put an aura on either side. The trial shows hidden stacks and timers. Open **Why?** to inspect a move. Choose **End turn** to check expiry. **Turn statistics** shows plays, hits and health changes.

For more than one result, start from **Action list** or choose **Use an action list** on a compatible immediate result. Add actions under one trigger, or add a second trigger. Update the in-game description after changing a list. **Browse → Effects → Equipment actions** edits what an item does when activated.

Open **How it works** to check the calculation or **Edit wording** to write your own description. **Undo** reverses one edit. **Reset** returns to the rule and attachment you started with.

**How it looks** is on saved cards, assigned abilities, visible auras and memory fragments. For a card, choose a movement for each blow, and the effects on you, on whoever it reaches, and in between. The preview shows how anyone in the game would do it. You can only see effects in the game itself. A look has its own save button, because it never changes the rules or a recorded run. To change how an item or an enemy looks, or to make a new movement or effect, [edit the Lua](look/building.md#how-everyone-moves).

Run `mise run cards-ui` to test the builder in a temporary project with Bun and Chrome. Outside macOS, set `CHROME` to the browser executable.

Define a new combat action in the [list of deeds](../sim/deeds.go): what it’s given, what it does, how to say it and which symbols show it. The loader reads its arguments from [the same list the builder uses](../sim/action_spec.go), so you don’t write a reader. If it needs something no other deed has, add a field to [`Deed`](../sim/deed.go). Keep that plain data, with no functions, so that pricing and previews can read it. If it should share another deed’s price, say so in [the budget](../budget/prices.go). To offer it in the builder, add its labels to the [builder’s list](../cmd/cards/deeds.go). The editor reads valid triggers, targets, damage types, durations and formula inputs from the simulation. The [metric definitions](../sim/metrics.go) also decide which subjects each formula can read. A test checks that every combat action has an editor or an explicit reason to stay in Lua. Run `mise run cards-ui` to check authoring against a temporary project.

### Player abilities

Open **Browse → Abilities** in `mise run cards`, or search for a name or adventurer with **⌘K**. Pick **Game content** for playable adventurers. **Debug only** edits the scenario overlay. Each adventurer has one active ability independent of class, passive and equipment. You may use it once per turn and spend one of its 1–99 uses per fight. You can still use an item that turn.

* Choose **New ability**, give it a name and check its suggested Lua ID. Edit the starter block action or replace it with **Add action**. To make an extra draw, choose **Draw cards → Bonus cards** and set the amount to 1. Remove the starter action if you only want the draw. Actions run in order and determine whether the player needs a target.
* Leave the description blank for automatic wording. **Insert placeholder** offers numbers from the actions and project icons. A custom sentence stays as written when you edit the actions. In **Test fight**, choose **Use ability**, then **End turn** to test additional charges. Unassigned abilities use the test adventurer.
* Choose **Keep unassigned** to store a new ability in `editor_abilities.lua`. Choose **Give to** and save to replace one adventurer’s ability. The old ability stays in the library. Studio lifts an inline definition into a named entry beside its adventurer the first time you replace it. To switch back, open that entry and assign it again.
* Assign the same library entry to another adventurer to share future edits. **Duplicate** makes an independent copy, including from an inline ability. **Remove ability** is available for unassigned entries. Custom Lua and commented action lists stay protected. Save or reset a pending edit before replacing its slot.
* After saving, open the ability to edit each adventurer’s movement and self effect. The look belongs to that adventurer’s slot and is saved separately. Launch the updated game and start a new run as the recipient to try the change. Saving game rules changes the content revision and can invalidate earlier saves or replays.

### Edit Lua in Studio

1. Choose **Edit Lua** on a saved card, effect, aura, ability, class or placeholder. Studio opens the whole file at the definition. For a generated effect or ability, it opens the call inside the helper. For a fragment that uses custom code, choose **Edit fragment in Lua**. You can also choose **Lua files** from anywhere in the library.
2. Check the file and workspace. **Game** covers `assets/content`. **Debug** covers `scenarios/content`, which can use game definitions. Studio edits one existing file at a time. Use your project editor for new files or changes that require several files to compile together.
3. Edit the saved Lua. Use **Find** (⌘F or Ctrl+F), **Go to line**, **Undo** and **Redo**. Tab indents. Press Escape then Tab to move focus out of the code. **Validate** (⌘S or Ctrl+S) checks the game on its own, then the game together with the scenario definitions. Follow the line link for a problem in the current file. You can also open the editor from a startup error to repair a broken file.
4. Review the changed lines side by side. Typing again clears the approval to save. Choose **Save Lua** and confirm the file to write it and return to the refreshed builder. Run `mise run check` to exercise the tests and recordings. A change to the compiled game can invalidate saves and replays.

The Lua editor starts from disk. Unsaved visual drafts stay separate. If you edit the same definition both ways, the visual draft may need review. Studio normally keeps a recovery copy of your Lua draft outside the project along with the other drafts. During startup repair, recovery is paused. **Reset** discards your edits after confirmation. **Back to Studio** and switching files also ask before discarding edits.

If the project changes on disk, Studio blocks the save. If your file changed, compare the versions and copy the edits you need before choosing **Reload file**. If only another file changed, **Reload file** keeps your text. Validate again against the latest project.

### Deck builder

Choose **Browse → Decks** in the card builder to see how strong a deck is and which cards hold it back. You can change any deck in the game, or make a new one. [Judge a deck](decks.md) explains the scores.

“Play test fights” compares 2 decks. “Test each card” plays the same fights with 1 fewer of each card.

Your decks are saved in [their own file](../cmd/budget/decks.lua), apart from the game. To use one in the game, choose “Put it in the game”. You’ll see every line that would change before anything is saved. Run `mise run check` afterwards, because recorded runs may no longer work.

The deck becomes what everyone who starts as that class has.

If you drop a card that has no class, and nothing else gives you it, an unknown memory offers it instead. The card moves to [that file](../assets/content/cards/unknown_memories.lua), and the builder says so before you confirm.

### Class editor

Choose **Browse → Classes → New class**, or open the arrow next to **New** from any editor.

1. Enter the name and what the class is about. Check the suggested **Class ID**. You can change it before the first save. Renaming a saved class keeps its ID and folder.
2. For a starting deck, use **Copy a saved deck** or **Add a card**. Adjust the number of copies with **−** and **+**. This copies the list of cards without changing the source deck. Leave the list empty for a class with fragments only.
3. Choose any passive effects. Review the three suggested memory fragments and use **Change** to edit each one. They start with your class name because fragment IDs must be unique across classes.
4. Review **What will change in the game** and choose **Save to the game**. The builder creates `class.lua`, `fragments.lua` and `cards.lua` in a new `assets/content/classes/<id>/` folder. It reopens the saved class in the same tab.

Use **New card for this class** to create a card it can offer. Change its starting deck in **Decks**. You can also give a class its first deck by selecting that class in a deck and choosing **Put it in the game**.

Saving a class leaves the roster and rewards alone. To start a run as this class, give it a deck and set an [adventurer’s](../assets/content/adventurers.lua) `class` to its ID in Lua. To let players earn the fragments, include the ID in an elite’s `classes` list.

Your changes stay together until you save. The builder shows every line that would change, and any problem the game would have with it. Run `mise run check` after you save, because recorded runs may no longer work.

- **For a fragment**, choose which cards it fits, then add triggers and actions. The builder can suggest the wording.
- **If a fragment is written as code**, choose **Edit fragment in Lua** beside its path.
- **A class needs at least 3 fragments**, so that an elite always has something to offer.

Fragment triggers come from the [same registry](../sim/action_spec.go) that checks which effects can run during a card play. The builder lists every trigger available to that card.

### Deeds

A deed is one action, such as dealing damage or drawing a card. List deeds in the order they should happen. Use a [calculated amount](../assets/content/README.md#set-targets-and-calculate-amounts) for values that depend on the fight. See the [Lua reference](../assets/content/README.md) for arguments and the [combat](../sim/content_deeds.go) and [board](../sim/content_delve_deeds.go) readers for checks.

## Enemies

Use `plan` for a repeating sequence of moves. Use `choose` when the enemy needs to decide what to do. [Enemy tests](../sim/content_test.go) cover the first move, memory, summoning and scripted moves.

## Auras

Give an [aura](auras.md) to someone who gains an ability or condition for a time. An effect says what it does. The aura groups effects and sets how they combine. Each source specifies how much it gives and for how long.

For a single matching effect at strength 1, put `aura = { max_stacks = 99 }` inside `effect`. [Fierce, Mending and Aegis](../assets/content/conditions/boons.lua) show three uses. Studio gives you both an effect entry and an aura entry. Editing the name changes both. Edit a reaction on the effect and the duration or stack limit on the aura. Each has its own tags. For other strengths or additional links, move the nested settings into a separate `aura` with its own `id`, `name` and `effects`.

Set `hidden = true` on an aura to keep it out of player status lists, signs, tooltips and logs. Hidden auras need no artwork. Only hidden auras can omit all effects and hooks. For a one-stack marker, omit `max_stacks`, set `lasts = 1` and use `more = "starts_again"` to refresh it. Omit `lasts` to keep it for the fight. A grant can override the duration.

Rules can read `has:you:<id>` or `stacks:target:<id>` with the same subjects as visible auras. Generated wording omits the hidden name. Review custom descriptions and existing wording when changing visibility. Describe the outcome players can see.

Use `game:has` to check for an effect. For example, [Stunned](../assets/content/conditions/control.lua) checks for `unshaken` before it takes effect.

[Fields and duration](../sim/content_auras.go) · [How sources combine](../sim/grants.go) · [Content checks](../sim/content_policy_test.go)

### Signs

The game works out symbols from deeds when it can. Otherwise supply `signs`, one string per line. Put the quantity before its symbol. Use `n` for strength and `>` between a condition and its result. Type `signs` in a terminal fight to [check the result](../sim/signs_test.go).

### Moments

A hook runs when an event happens. Check the [list of moments](../sim/moments.go) for the event and what its amount means. If no hook fits, add one that other content can use. Keep rules for a single item in Lua.

`on_swing` runs when an enemy’s attack is over, even if it missed or you blocked it all. `on_hurting` only runs if some of it got through.

`on_applied` runs when someone first gets an aura. `on_raised` runs when they already have it and get more. Its strength only counts what’s new, and its amount is how many stacks they have now. [Example] A [hex](shaman.md#hexes-direction) uses it to do the extra as you raise its level.

`on_called_back` runs when a script ends an aura early with `game:call_back`. It has already gone by then, but its strength still counts. [Example] A [hex](shaman.md#hexes-direction) helps you at once if you call its spirit home.

[Example] `on_dodge` runs when a Blinded enemy misses. [Dodging with exertion](../sim/dodging.go) can prevent damage without triggering that hook.

[Example] `on_guarded` runs when your block or Protection stops damage, and its amount is how much. `on_moved` runs once for each card that moves an enemy, after you’ve paid for the card. `before_scale` adds a percentage to every hit, after any other bonuses. It works for enemies too.

The loader compiles [numeric modifiers](../assets/content/README.md#change-a-number) once. For example, `before_attack = n * (dice_used / 2)` gives a bonus for each complete pair of dice you’ve used. After five dice, at strength three, this adds six damage to each hit.

### Stopping something

For a [move you can stop](../assets/content/README.md#stop-something), use a list with `stop()`. This lets the preview show the result without performing the action.

## The board

Three Stacks resolves one team per encounter. Add an ordinary group in `meets` or an elite in `led_by`. The [loader](../sim/stack_content.go) checks the pools at each threat tier, the supply of rooms and the exploration items. The [Lua guide](../assets/content/README.md#three-stacks-and-exploration-items) includes a complete three-pile example.

Explicit stair fixtures still support pairs. Each `delve_pair` needs exactly one `apply` in `gives`. The [legacy checks](../sim/content_delve.go) verify the supply for those fixtures.

[Board cards, stops and teams](../sim/content_delve.go) · [Arrival rules](../sim/delve_rules.go) · [Board actions in Lua](../sim/scripts_row.go) · [What overexerting costs](../sim/pips.go)

## Rules for scripts

Use `local` for variables and helper functions. The loader rejects assignments to globals, including built-in names such as `card` and `math`, even inside a hook. A hook can read a number or call a helper from its file, but it cannot change a captured variable or share a table between calls. Use an Aura to keep an effect in play.

A preview may ask the same question several times. Keep [queries](../sim/scripts_game.go) free of changes to the game. The [script runner](../sim/scripts.go) limits what scripts can access and how long they run. Test each branch in a scenario. An error can stay hidden until the game takes that branch.
