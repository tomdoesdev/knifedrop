# What players need to see [Direction]

A player should be able to answer three questions at a glance. Who will hit me? When will it happen? How much health will I lose?

[Screen guide](look/screens.md) · [What the symbols mean](look/symbols.md) · [Change the art](look/building.md)

## Read a fight

**Look across the screen to see where enemies stand. Look up to see when they’ll act.** An attack hangs above its enemy. Each turn it drops closer to the red line. Attacks on that line land when you end your turn. They’re the only red ones.

**Everything of yours is along the bottom.** Your exertion and items are on the left, with a lamp that burns down as you play cards, your cards are in the middle, and **End turn** is on the right.

Make the immediate danger easiest to see. Show the health you stand to lose after defenses. Keep later attacks visible so the player can save a card for them.

Show the effect of a choice where the player is looking. While they aim a card, cross out any total that would change and show the new one beside it. When they delay a hit, the attack moves up and its damage rises. When they break a move, the attack disappears. The [combat log](rules.md#the-combat-log) explains the numbers.

## Read a card [Decided]

Keep the illustration separate from the frame, words, symbols and numbers. The game draws these layers from the [card definition](content.md#card-descriptions) and the current fight. A change to damage should never require a new picture.

- State the action, target and condition in words. Put the symbol after its number. In the terminal, spell out the unit.
- Show current values in hand. When the player aims, show the result against that target.
- Mark the ranks that give a bonus. Highlight the target’s rank and the extra effect when it applies.
- Give the same symbol the same meaning on a card, an enemy and the stair. Let the player inspect it for a [plain explanation](writing.md).

[Card layout](../cmd/game/description.go) · [Symbols](../sim/signs.go) · [Readability tests](../cmd/game/cards_test.go)

## Read the stair

Show which cards the last pick opened. Keep the chosen route, the cost of held monsters and the next fight visible together. A preview should make clear when it assumes victory. Keep the identities of hidden rewards private.

## Colour and shape

Use dark grey rooms, with a warm light on the player’s side **[Decided]**. Make panels, cards and tips nearly black, with pale words and a thin edge. The people and the attacks should then stand out more than your hand does. Give each enemy a silhouette players can recognize at a small size.

Put a card’s name on a band in the colour of its kind. Pick a band that makes the name easy to read, with a [contrast ratio](https://www.w3.org/WAI/WCAG22/Understanding/contrast-minimum.html) of at least 4.5 to 1. Every colour in the game’s code has a name in [palette.go](../cmd/game/palette.go).

Use red for harm, blue for defense, green for health and amber for exertion. Purple marks a bonus. Pair each colour with a shape, word or number. Check the screen in grey. See the [colour and symbol map](../assets/look/look.json).

## Movement

Follow the order of hits so players can tell which one broke a move or ended a fight. Keep the outcome clear when players skip an animation or reduce motion.

[Card movements](../assets/look/moves/) and [finishers](../cmd/game/camera.go) control how a hit looks. The [combat rules](combat.md) decide what it does.

[Open] On a small screen with six enemies, can a new player identify the next hit, the remaining damage needed to break it and their expected health loss?
