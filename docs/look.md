# What players need to see

A player should be able to [judge a risk](../DESIGN.md#what-makes-a-choice-matter) before committing. What can I gain? What will it cost? What do I still have time to change? The layout and colours below are the visual language of the current game.

[Change the art](look/building.md)

## Read the table

On [Three Stacks](board.md), make it easy to compare the three top cards. Distinguish what you can do now from what you’ve seen underneath. A player should know that leaving a shop keeps it available and passing gives it up. Keep hidden information out of previews.

For [a threat bargain](threat.md#the-sword-in-the-stone), a number alone won’t tell the player how to prepare. Show both prices and highlight the one that applies. Preview the new enemy behavior or the effect of the alternative cost, such as the change in maximum health. Make clear that every [previously exposed top card](../DESIGN.md#three-stacks-decided) stays as shown. Can players tell they can still visit the shop at [maximum threat](threat.md#at-maximum-threat)?

## Read a fight

**Look across to see where enemies stand. Look up to see when they’ll act.** Keep a [timeline above each enemy](../DESIGN.md#combat-forecasts-decided). A move descends past small turn markers towards the line for this turn. That movement should make the shrinking time to act easy to see, even when the player’s attention is on the hand and dice below.

Today the [red line and three higher guides](../cmd/game/fight.go) run across the fight. Diamonds at the left mark later turns. Each enemy’s sign shows its current plan. [Long delays](../cmd/game/theatre.go) keep the sign at the top until it comes within view. A delay sends a hit back up and makes it stronger. Breaking the move stops it.

Keep [the forecast](combat.md#reading-the-forecast) legible while aiming. Cross out a changed total and show the new one beside it. Mark a lethal result on whoever would die. Use a question mark for an unknown result. A known kill can still be clear when the player’s survival is uncertain.

Show [who protects whom](combat.md#who-guards-whom). Can the player distinguish a planned taunt from a guard already reducing damage? Before the player breaks a swing, show [whether the guard would end too](enemy-plan.md#stopping-a-taunt-or-ending-a-guard) and who would still have protection.

## Read a card

Keep the illustration separate from the frame, words, symbols and numbers. The game draws these layers from the [card definition](content.md#card-descriptions) and the current fight. A change to damage should never require a new picture.

- State the action, target and condition in words. Put the symbol after its number. In the terminal, spell out the unit.
- Distinguish requirements from [bonuses](combat.md#conditional-bonuses). Mark the ranks or payment that earn a bonus and highlight the extra effect when it applies.
- Show the result for the chosen dice and target. Switching between two dice with the same number can change the result.
- Give the same symbol the same meaning everywhere. Let the player inspect it for a [plain explanation](writing.md).
- Give an aura a blue rim if it helps whoever has it, even an enemy, and a red one if it hurts them.

[Card layout](../cmd/game/description.go) · [Symbols](../sim/text_signs.go) · [Readability tests](../cmd/game/cards_test.go)

### Possible direction for card art

Try **graphic novel illustration with a screen-printed feel**. Use bold silhouettes, heavy ink outlines, a few flat colours and sharp, angular shadows. Crop close enough that players can recognise the sweep of a hawk’s beak or the shape of a wolf’s jaw at hand size.

Check the illustration in the [resting hand and the expanded card](../cmd/rebuild/hand_face.go). When the cards overlap, can players tell them apart at a glance and still read the name, both dice costs and the effect on a laptop?

## Colour and shape

Use dark grey rooms, with a warm light on the player’s side. Make panels, cards and tips nearly black, with pale words and a thin edge. The people and the attacks should then stand out more than your hand does. Give each enemy a silhouette players can recognize at a small size.

Put a card’s name on a band in the colour of its kind. Pick a band that makes the name easy to read, with a [contrast ratio](https://www.w3.org/WAI/WCAG22/Understanding/contrast-minimum.html) of at least 4.5 to 1. Every colour in the game’s code has a name in [palette.go](../cmd/game/palette.go).

Use red for harm, blue for defense, green for health and amber for dice. Purple marks a bonus. Pair each colour with a shape, word or number. Check the screen in grey. See the [colour and symbol map](../assets/look/look.json).

## Movement

Follow the order of hits so players can tell which one broke a move or ended a fight. Keep the outcome clear when players skip an animation or reduce motion.

[Card movements](../assets/look/moves/) and [finishers](../cmd/game/camera.go) control how a hit looks. The [combat rules](combat.md) decide what it does.

## The ending

When a win opens a chapter, [name it in the announcement](dungeon.md#climbing-into-a-new-chapter) and tell players they can start there from the title screen. Show which chapters are available for a fresh run. Can players distinguish starting fresh from continuing a saved run? Can they still find earlier chapters after a loss? Keep the boss out of the choices.

[The current ending](../cmd/game/start.go) shows the outcome, a summary of the run and **Wake up again**. Can players explain which choice left them vulnerable, or how their build helped them escape? Showing the fatal move after a loss or a first glimpse of daylight after a win could help tell that story.

## Check the smallest screen

With six enemies, can a new player spot the next hit and tell how much health they’ll lose? Can they tell whether they can break the move and how much damage that would take?
