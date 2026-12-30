# Add a card, enemy or ability

This guide primarily covers the original game. For the rebuild use Studio’s **Core** page, the [Core pack](../assets/core/core.lua) and its [generated Lua reference](core-reference.md). The fields below still describe adventurer dice, equipment cards, elite fragments and stars. See [starting class](../DESIGN.md#starting-class-decided), [card upgrades](../DESIGN.md#card-upgrades-decided) and [equipment](../DESIGN.md#equipment-decided) for the decisions that supersede those rules.

Start with a [scenario](tech.md#runs-as-files) that shows what the player should see. Write the rule in [Lua](../assets/content/), and look up what you can use in the [Lua reference](../assets/content/README.md). Use [debug content](tech.md#runs-as-files) in the scenario, so that changing real cards or classes later won’t break it. Then run it and try it in the terminal.

## Authoring with existing mechanics

**[Design requirement](../DESIGN.md#go-and-lua-decided).** Authors combine existing operations in Lua. For instance, Lua describes a chapter’s phases and the constraints on each deal. Go checks those constraints and resolves the player’s choice to take a portal.

**In the rebuild**, the [extension test](../engine/internal/run/extension_test.go) adds a class and a three-phase chapter in Lua, then plays to the boss and replays the result. The [Core guide](rebuild-progress.md#authoring-core) explains how to try a change in Studio. The [dungeon fields below](#the-board) describe the original game’s win goal.

## Where everything goes

Keep each enemy or item in the same file as its own cards and effects. A class has a folder, with a file for its cards and another for its fragments. Put shared effects in [conditions](../assets/content/conditions/). Files load in path order, and can refer to one another in either direction. Use `after` when the order of effects matters.

### Adding an ability

| To add | Write | Where to register it |
|---|---|---|
| A player ability | An `ability` with `on_use` | A class’s `ability` |
| A card for a class | A `card` with a `class`, in the class’s `cards.lua` | Nothing, or the class’s `deck` to start with it |
| A star | An entry in the card’s `stars`, with only what’s different | Nothing |
| A memory fragment | A `fragment` with a `class`, in the class’s `fragments.lua` | Nothing |
| A class | A folder in `classes/`, with a `class` and at least 3 fragments for the [current loader](../sim/lua.go) | An adventurer’s `class` for starting decks. Existing elite `classes` lists supply the older fragment rewards |
| An elite | A `delve_card` with `classes`, and an `enemy` | `led_by` in `dungeons.lua`. To see more of them, add `elite` to another pile order |
| An ordinary encounter | A `delve_card` with `teams`, in `monsters/` | `meets` in `dungeons.lua`. For the first few fights, `meets` under `early` |
| A stop in a pile | A `delve_stop`, in `board/stops.lua` | A pile order or pool in `dungeons.lua`, or `one_of` for an event |
| A card for anyone to find | A `card` with `suits`, in `cards/unknown_memories.lua` | Nothing |
| Equipment | A file in `items/` | `finds`, under `equipment` in `dungeons.lua` |
| A die or enchantment | A `die` or `enchantment`, in `dice.lua` | An adventurer’s `dice`, or an offer in `board/stops.lua` |
| An enemy | An `enemy`, in the file for its kind | The monster card’s `teams` |
| A room or prize | A `delve_card`, in `monsters/` or `board/` | A pile order or pool in `dungeons.lua` |
| A tool | An `item` with `exploration` and `charges` | `stacks.tools` in `dungeons.lua` |
| [A tougher kind of fight](dungeon.md#who-youll-fight) | An `aura`, in `dungeons.lua` | `fights` in `dungeons.lua` |

To choose how it looks, see [how everyone moves](look/building.md#how-everyone-moves).

### Fields

Run `mise run fields` to list the top-level Lua fields and types the game reads from the current content. For nested fields, check the reader.

| Definition | Reader and validation | Working example |
|---|---|---|
| Combat cards | [Cards](../sim/lua_cards.go), [strikes and totems](../sim/lua_placed.go) | [The Pugilist’s cards](../assets/content/classes/pugilist/cards.lua) |
| Equipment | [Items](../sim/lua_items.go) | [Grudge Plate](../assets/content/items/grudge_plate.lua) |
| Classes and what’s always true | [Classes](../sim/card_classes.go) | [The Pugilist](../assets/content/classes/pugilist/class.lua) |
| Fragments | [Fragments](../sim/card_fragments.go) | [The Pugilist’s fragments](../assets/content/classes/pugilist/fragments.lua) |
| Stars | [Stars](../sim/card_growth.go) | [The Pugilist’s cards](../assets/content/classes/pugilist/cards.lua) |
| Stack orders, enemies and services | [Loading](../sim/dungeon_stacks_content.go), [dealing](../sim/dungeon_stacks_deal.go), [offers](../sim/dungeon_offers.go) | [Dungeons](../assets/content/dungeons.lua), [stops](../assets/content/board/stops.lua) |
| Chains in older scenarios | [Chains](../sim/lua_chains.go) | [A debug chain](../scenarios/content/debug.lua) |
| Adventurers and enemy plans | [People](../sim/lua_people.go) | [Adventurers](../assets/content/adventurers.lua), [Rats](../assets/content/monsters/rats.lua) |

### Card descriptions

Use a placeholder for both the value and the unit. For example, `Deal {damage}.` shows the damage the attack would deal. If the card gives a bonus in certain ranks, use `critical` for the extra line or `{range}` in the main sentence. A card with `only_ranks` has to say `{only_ranks}`.

For dice, distinguish a required [cost](../assets/content/README.md#dice) from a benefit for [paying with a certain enchantment](../scenarios/dice-paid-with.jsonl). Try [two equal rolls](dice.md#payment-and-bonuses) and switch payment or target. Check which plays are legal and whether the card and forecast show the actual outcome.

For multiple dice, [each socket checks one die](dice.md#sockets-in-the-current-build). Two odd numbers can differ. Requiring any matching pair would need a comparison across dice, still a proposal. The [temporary costs](../DESIGN.md#starting-class-decided) on existing decks are no guide to what a card should cost.

If a card gives out an aura, let its words read the numbers from that aura. Then you only change each number in one place.

- `{gripped.gripped_home}` is how strong the effect `gripped_home` is in the aura `gripped`, for 1 stack.
- `{weaken.lasts}` is how many turns the aura `weaken` lasts.

This works in a card’s `description` and `critical`, and in an effect’s `text` and `signs`. The number is the one in the Lua file, so it doesn’t change during a fight. If the aura doesn’t have that effect, the game won’t load.

For your own icons and live values, make a placeholder in [Studio](#studio). A live value shows its fallback text when the forecast can’t be sure of it.

[How the game fills in values](../sim/text_descriptions.go) · [Example hexes](../assets/content/classes/shaman/hexes.lua) · [Writing for players](writing.md)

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

`mise run budget` compares what every card does with what it costs, and Studio shows the same scores for cards and decks. They only count how many dice a card takes, not how hard its numbers are to roll, so treat a score as a hint. You [play](plan.md) to decide whether a card is right.

A new action or fragment still needs a [price](../internal/budget/prices.lua), or a card with it can’t be scored.

### Add a new action

Define it in the [list of deeds](../sim/deed_kinds.go): what it’s given, what it does, how to say it and which symbols show it. The loader reads its arguments from [the same list Studio uses](../sim/deed_registry.go), so you don’t write a reader. If it needs something no other deed has, add a field to [`Deed`](../sim/deed.go). Keep that plain data, with no functions, so that pricing and previews can read it. To offer it in Studio, add its labels to [Studio’s list](../cmd/studio/deeds.go). A test checks that every combat action has an editor or a reason to stay in Lua. Then run `mise run cards-ui`, which needs Bun and Chrome.

## Deeds

A deed is one action, such as dealing damage or drawing a card. List deeds in the order they should happen. The [Lua reference](../assets/content/README.md#things-that-happen-in-a-fight) has them all. For checks, see the [combat](../sim/lua_deeds.go) and [board](../sim/lua_dungeon_deeds.go) readers.

For a custom `on_use` function, give the card, ability or equipment an explicit `role`. That keeps combat and deck filters independent of the artwork.

## Enemies

Use `plan` for a repeating sequence of moves. Use `choose` when the enemy needs to decide what to do. [Enemy tests](../sim/lua_test.go) cover the first move, memory, summoning and scripted moves.

In this build [a slow move](../sim/lua_people.go) with `turns` requires `winds_up` and `breaks`. This works for [attacks, healing and summoning](../assets/content/monsters/skeletons.lua). Today’s [interrupt](../assets/content/conditions/control.lua) can both prevent and end a guard. The [design](enemy-plan.md#stopping-a-taunt-or-ending-a-guard) treats those as independent choices.

## Auras

Give an aura to someone who gains an ability or condition for a time. An effect says what it does. The aura groups effects and sets how they combine. Each source says how much it gives and for how long.

For a single matching effect at strength 1, put `aura = { max_stacks = 99 }` inside `effect`. [Fierce, Mending and Aegis](../assets/content/conditions/boons.lua) show three uses.

Set `hidden = true` to keep an aura out of player status lists, signs, tooltips and logs. Only hidden auras can omit all effects and hooks. For a one-stack marker, omit `max_stacks`, set `lasts = 1` and use `more = "starts_again"` to refresh it. Generated wording omits the hidden name, so describe the outcome players can see.

Use `game:has` to check for an effect. For example, [Stunned](../assets/content/conditions/control.lua) checks for `unshaken` before it takes effect.

[Fields and duration](../sim/lua_auras.go) · [How sources combine](../sim/aura_grants.go) · [Content checks](../sim/lua_policy_test.go)

### Signs

The game works out symbols from deeds when it can. Otherwise supply `signs`, one string per line. Put the quantity before its symbol. Use `n` for strength and `>` between a condition and its result. Type `signs` in a terminal fight to [check the result](../sim/text_signs_test.go).

### Moments

A hook runs when an event happens. Check the [list of moments](../sim/aura_moments.go) for the event and what its amount means. If no hook fits, add one that other content can use. Keep rules for a single item in Lua.

- `on_swing` runs when an enemy’s attack is over, even if it missed or you blocked it all. `on_hurting` only runs if some of it got through.
- `on_applied` runs when someone first gets an aura. `on_raised` runs when they already have it and get more. Its strength only counts what’s new.
- `on_called_back` runs when a script ends an aura early with `game:call_back`. The aura has already gone by then, but its strength still counts.
- `on_dodge` runs when a Blinded enemy misses.
- `on_guarded` runs when your block or Protection stops damage, and its amount is how much.
- `on_moved` runs once for each card that moves an enemy, after you’ve paid for the card.
- `before_scale` adds a percentage to every hit, after any other bonuses. It works for enemies too.

### Stopping something

For a [move you can stop](../assets/content/README.md#stop-something), use a list with `stop()`. This lets the preview show the result without performing the action.

## The board

In the current build, [Three Stacks](board.md) gives each pile an independent order. The [Lua guide](../assets/content/README.md#three-stacks-and-exploration-items) shows a complete table. Use `stacks` for the piles, tools, threat costs, win goal and Camp. Set `meets` and, for hidden elites, `led_by` on each level. The [loader](../sim/dungeon_stacks_content.go) checks the supply of rooms, available opponents and exploration items.

The threat fields here implement [today’s points](threat.md#in-the-current-build). [The proposed steps](threat.md#one-possible-model) have no Lua fields yet.

The [dealer](../sim/dungeon_stacks_deal.go) chooses one order per pile using the seed and level. Each `*` draws a weighted entry from that pile’s eligible pool without replacement. The [loader](../sim/dungeon_stacks_content.go) requires at least one pile that starts with an ordinary fight in every order. The [current orders](../assets/content/dungeons.lua) guarantee that in Chapel. The [game](../sim/dungeon_stacks.go) fills out all three piles in advance, then resolves hidden teams and `one_of` events as they’re revealed, including by a peek.

There’s no general Lua rule for the mix across piles. For example, [an event](../assets/content/board/stops.lua) can resolve to a second shop. Reproduce it with `mise run play -- -as marta -delve crown -seed 11`. The [wounded example](board.md#keep-the-shop-or-pass) supplies its own piles, so it differs even with the same seed.

Use `on_reach` for an event’s effects. A prize uses `on_claim` with the danger fixed at first sight. Merchant stock is set on the first visit. Check a reveal, a swap, a purchase and a return in [the same recording](../scenarios/stacks-merchant.jsonl). See [board hooks](../assets/content/README.md#board-hooks) for the order of effects.

[Arrival rules](../sim/dungeon_rules.go) · [Board actions in Lua](../sim/lua_scripts_dungeon.go)

### Checking a whole level

**[Agreed starting design](../DESIGN.md#designing-the-whole-table-decided).** Before showing a [phase](dungeon.md#phases-within-a-chapter), generate several complete deals for the three piles together. Simulate different sequences of choices through each and select the best valid deal under the designer’s rules. This comparison isn’t in the current build.

One option is to place a hidden portal first, or the boss card in the final phase, and work backwards to build each candidate. The order of generation is open. Placing the boss card needn’t decide who the boss is. In [the forge proposal](dungeon.md#who-did-you-wake), passing the forge and relighting it could lead to different opponents in the same deal.

1. **Check requirements.** Reject deals that break a hard rule. A limit on shops must count events that become shops. Keep a way forward to the [portal or boss](board.md#finding-the-way-forward), even at [maximum threat](../DESIGN.md#maximum-threat-decided). Check the table after a tool moves a card and leaves an elite blocking a pile. No legal move should strand the player by removing the last exit.
2. **Compare choices.** One way to think about the choices is a graph. Each point represents a possible state of the table and each link a player action. Compare sequences like keeping a shop through several fights, passing services or swapping cards. Include relevant history, revealed events, tools, inventory, shop stock, progress and threat. Three positions in the piles alone can’t tell you what’s possible.
3. **Prefer variety.** Do different choices lead to useful opportunities, or the same offer over and over? Sampling can help rank deals. It can’t prove that every sequence works or that the level will be fun. [Ask players](plan.md#which-details-matter) what made them change plans.

**Check [access to Camp](dungeon.md#reaching-camp-before-the-boss) across phases.** Try taking an early portal or bringing the boss forward with a swap. Every legal approach must offer a normal Camp before the player commits to the boss fight. A player may pass up Camp. A deal fails if its only Camp stays out of reach in an unused pile. Finding Camp on a few sampled paths can’t establish the guarantee.

Limit the search and make it repeatable with the same seed and rules. If a rule is impossible, explain the conflict, such as “Two piles always open with a shop, but only one shop is allowed.” Distinguish that from running out of attempts.

No map, stored graph or full combat simulation is required. The sample count, scoring weights, search method and exact Lua syntax are open.

Players still see Three Stacks and choose freely. The chosen orders stand, with no rerolls in response to player choices. A player can still move cards or leave a service in place. Changed threat can affect new encounters on reveal. [Former top cards](../DESIGN.md#three-stacks-decided) stay as shown. Replay the same choices to check the same results.

## Rules for scripts

Use `local` for variables and helper functions. The loader rejects assignments to globals, even inside a hook. A hook can read a number or call a helper from its file, but it can’t change a captured variable or share a table between calls. Use an aura to keep an effect in play.

A preview may ask the same question several times. Keep [queries](../sim/lua_scripts_fight.go) free of changes to the game. The [script runner](../sim/lua_scripts.go) limits what scripts can access and how long they run. Test each branch in a scenario. An error can stay hidden until the game takes that branch.
