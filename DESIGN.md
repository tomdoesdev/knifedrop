# Knifedrop: design

*Working title, a play on Daggerfall, which first inspired it.*

## Pitch

A 2D roguelite dungeon crawler where **you wake at the bottom of a dungeon and have to fight your way out**. You can’t remember who you were. Three stacks offer a way out. Keep a shop open while you fight for memories, or give it up to look for healing. As you win, you remember, and you choose what kind of person you turned out to have been.

You can put things off, but you can’t hold back the bad ones forever. The more you avoid, and the greedier you are, the more [threat](docs/threat.md) builds. When it’s full, the dungeon’s **Keeper** comes for you, ready or not.

**The central question of every run:** how much can I take on before the Keeper comes?

- **You’re a prisoner [Decided].** Everyone you can play as starts in a cell at the bottom of the dungeon, in chains and in the dark. The cell only has lanterns.
- **A hooded stranger lets you out, and the Keeper hunts you [Decided].** Threat is how close the Keeper is to finding you. [Open] Who is the stranger, and why did they help you?
- **The Keeper is the boss at the end of the run [Decided].** He stands between you and the way out. Beat him, and you escape.
- **The dungeon is a strange realm, not an ordinary prison [Direction].** What’s beyond the cell doesn’t have to look like a prison. You can find a camp with a fire out there, for example.
- **One character at a time [Direction].** There’s no party. The variety comes from [who they turn into](docs/classes.md).

## The spirit of the game

Every system should serve at least one of these. If it doesn’t, question it.

1. **You find out who you are by playing.** You start with nothing, and choose what to become as you go.
2. **Push yourself now, pay for it later.** You can do more this turn, but it costs you next turn.
3. **Greed has a price.** You can always take the treasure, but it brings the Keeper closer.
4. **Plan, then adapt.** You can always set out to build something. What the dungeon gives you is how you cope, or why you change your mind.
5. **Show the stakes.** Enemies show their plans. Each face-up card shows its cost and what you stand to gain. Looking under a card takes a Lantern charge.
6. **Losing hurts, but it isn’t the end.** You lose who you’d become, and go again as someone else.
7. **The climb shows your power.** You should feel yourself getting stronger by how far up you get.

**To judge a new idea,** ask what choice it gives the player, and whether they can understand it before they act. A card that only takes health offers little to decide. A card that costs health to stop an attack asks whether the next turn is worth it. Try the idea as a card, enemy, fragment or piece of equipment before you build a system for it.

## The documents

| Question | Read |
|---|---|
| What do I do between fights? | [Three Stacks](docs/board.md), [levels](docs/dungeon.md), [threat and the Keeper](docs/threat.md) |
| Who am I becoming? | [Classes, fragments and stars](docs/classes.md), [the Shaman](docs/shaman.md), [equipment](docs/items.md) |
| What can I do this turn? | [Combat](docs/combat.md), [dice](docs/dice.md), [enemy ideas](docs/enemy-plan.md) |
| What can I see and hear? | [Look](docs/look.md), [art and animation](docs/look/building.md), [sound](docs/sound.md), [writing](docs/writing.md) |
| How do I change it? | [Add content](docs/content.md), [Lua reference](assets/content/README.md), [run and test](docs/tech.md) |
| What’s next? | [Playtests](docs/plan.md), [ideas for later](docs/later.md) |

**Every named item, card, enemy and number in these documents is an example,** even where it isn’t labelled. The Lua files have the real ones.

- **[Decided]**: settled unless playtesting says otherwise
- **[Direction]**: where the design is currently heading
- **[Idea]**: suggested, not settled
- **[Open]**: needs a decision
- **[Example]**: only there to show how an idea might play

Keep one source for each decision. Delete a plan once it’s built, and remove a question once the user settles it.
