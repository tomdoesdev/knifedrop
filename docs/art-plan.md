# Inked art plan [Idea]

This plan brings the [inked mock-ups](look/mockups/ink/) into the game. It changes how the game looks and what it tells you, and none of its rules. Stages 1 to 4 are built, and every picture in stage 5 is inked. Panels, cards and tips are dark. A fight has its [new layout](#4-the-layout-of-a-fight-built). Checking the [colours of the effects](#5-the-other-pictures-started) is left.

![A fight in the inked style: dark grey halls, warm light on the floor, and black shadows on everyone.](look/pictures/ink-fight.png)

## What we already know

**The new drawings can move.** The game builds each person from separate pictures that turn at the joints. We cut the inked Marta into those pieces and tried 11 of the game’s poses. Her elbows, knees and neck hold together when she punches, blocks and kicks.

![Marta in 6 poses, with a black edge round each piece and then round all of her.](look/pictures/ink-joints.png)

**Put a black edge round every piece.** An arm then stands out from the body behind it. The edge is part of the picture, so the [code that draws people](../cmd/game/actor.go) stays as it is.

**The art build has to allow for a new stance.** A pose says how far to turn each limb from how it was drawn. The new Marta stands differently, so the same turn ends in the wrong place. The build can correct this once, so nobody has to edit her 39 poses in [moves](../assets/look/moves/).

![A cross punch falls short with the old poses, and reaches the right height once the build allows for the new stance.](look/pictures/ink-poses.png)

Stage 1 tested the rest. See [what we found](#what-stage-1-found).

## Decide first [Open]

| Question | Suggestion |
|---|---|
| Do rooms go from violet to dark grey, and cards from pale to dark? | **Decided: yes.** Panels, cards and tips are [dark in the game now](#2-the-colours-of-a-fight-built). The other rooms are dark too, since [stage 5](#5-the-other-pictures-started). |
| Do we keep the lines that show which turn an attack lands on? | **Decided: yes, but fainter.** We [tried 3 versions](#which-turn-an-attack-lands-on), and chose lines across the screen. |
| Does everything of yours move into one strip along the bottom? | **Decided: yes.** It’s [in the game now](#4-the-layout-of-a-fight-built). |

Two things stay the same. Pictures still [leave out words, numbers and symbols](look.md#read-a-card-decided). The game still shows how much damage breaks an attack when you aim at it.

## Which turn an attack lands on

![3 versions of the same 2 fights: lines across the screen, totals stacked over Marta, and totals side by side with no lines.](look/pictures/ink-lines.png)

Lines and people compete for the same space. Each version gives something up.

| Version | What works | What it costs |
|---|---|---|
| **Across.** A line for each turn, as in the game now. | You can follow any attack along its line to that turn’s total. There’s room for 4 turns. | People are about a sixth smaller than in the first mock-up. They’re still about a third bigger than in the game now. |
| **Column.** Only the red line goes across. Later totals are stacked over your head. | People stay nearly full size. | Four turns crowd the top of the screen, and one attack nearly touches the threat number. |
| **Row.** No lines. The totals are side by side over your head. | People stay full size, and it’s the calmest screen. | You match attacks to totals by counting small diamonds. |

**Decided: across.** It’s the only one where place alone tells you when an attack lands. It also changes the least for people who already play. It’s readable in grey and at a third of its size.

![Six enemies in the version with lines across. This turn’s 2 attacks are on the red line.](look/pictures/ink-lines-across.png)

**Draw Keepers wide, not tall.** In all 3 versions, a tall Keeper’s crown is behind his own attack on the red line.

**Missing from the mock-ups:** the marks on the floor that show who can reach you, block, conditions, and hits that reach more than one enemy. [Stage 4](#4-the-layout-of-a-fight-built) found places for them.

To see each version, open [lines.html](look/mockups/ink/lines.html) and add `?as=across`, `?as=column` or `?as=row`. Add `&full` for 6 enemies, or `&boss` for a Keeper.

## Aiming a card

While you aim, the screen shows what would happen if you let go. Everything that would change is bright, and the rest sinks back.

![Haymaker aimed at the Ghoul. Its attack is broken, and that turn’s total falls from 23 to 9.](look/pictures/ink-aim-breaks.png)

| What you want to know | Where to look |
|---|---|
| Who am I aiming at? | The arrow, the light behind them and the ring under them. Everyone else gets darker. |
| Will it break their attack? | A broken knife covers the attack. If it won’t break, you see how close you’d get, such as [6/12](look/pictures/ink-aim-not-enough.png). |
| How hard are the others to break? | The number beside the small broken knife over each attack. |
| How much will it hurt them? | The striped part of their health bar, and the number beside it. A [skull](look/pictures/ink-aim-kills.png) means they’d be defeated. |
| What will still hit me? | The totals over your head. The old total is crossed out beside the new one. |
| What does it cost? | The stripes in your [lamp](#exertion-decided), and what you’d have left beside it. |
| Am I close enough for the bonus? | The purple dots on the floor match the ones on the card. |

**One part was new.** The game used to change your totals only once you’d played the card. It [tries each card on a copy of the fight](../sim/forecast.go) to see what it would do, and now works out the new totals there too.

**Cards you aren’t holding drop down and go dark.** In the game now, the card you’re holding moves up. It would cover health bars here, because people are bigger.

To try other cards and targets, open [aim.html](look/mockups/ink/aim.html) and add `?card=1&at=2`. Cards count from 0, and ranks from 1.

## The stages

Each stage ends with something to look at or play. Work on a branch until a whole run has no old pictures in it.

### 1. One fight that moves (built)

Marta fights a Skeleton Warrior in one inked hall. Everything else keeps its old look.

- Add the [inking code](look/mockups/ink/ink.js) to the [art build](look/bake/page.js).
- Let each person in [puppets.js](look/bake/puppets.js) say that they’re inked, and how their stance differs. Old and new people can then be built side by side.
- Turn the shadows and lines into the same picture files as now. This stage needs no change to the game’s code.

**Stop and choose [Open].** Play the fight. If the art doesn’t work in motion, put the old pictures and the art build back. Nothing else is lost.

#### What stage 1 found

![The same fight before and after stage 1. Only Marta, the skeleton and the hall have changed.](look/pictures/ink-in-game.png)

| Question | Answer |
|---|---|
| Do the poses still work? | Yes. We drew all 53 of Marta’s and all 37 of the Skeleton Warrior’s beside the old ones. No pose was edited. |
| What needed fixing? | Marta’s coat tails went through the floor when she sat, so they now hang from her back leg. Her far arm was too dark to see in a jab. |
| Is it slower? | No. A frame took 16.7 milliseconds before and after, in 2 runs each. |
| Does it use more memory? | The people’s pictures take about 1 MB more. In 1 of the 2 fights we measured, graphics memory rose from 325 to 581 MB. We thought the new pictures caused it, but in stage 3 [the old art did the same](#what-the-bone-kings-dungeon-found). |
| Is it bigger to download? | Yes. The hall went from 0.2 to 2.5 MB, because it’s blurred and has soft light. |

The title screen, the cell and the lamp still looked out of place. [Stage 5](#5-the-other-pictures-started) replaced them.

### 2. The colours of a fight (built)

Panels, cards and tips are nearly black, and the name of a card is on a band in the colour of its kind. This changes every screen, not only fights.

Every colour in the game’s code has a name in [palette.go](../cmd/game/palette.go), and each name says what the colour is for. A [test](../cmd/game/palette_test.go) checks that colours with a meaning match [look.json](../assets/look/look.json).

![The same fight with pale cards and with dark ones.](look/pictures/ink-colours.png)

The table compares how much each colour stands out from the card behind it. A higher number is easier to read, and small text needs at least 4.5.

| On a card | Pale | Dark |
|---|---|---|
| Words | 15.7 | 10.7 |
| Damage | 4.2 | 5.0 |
| Block | 5.0 | 8.0 |
| Health | 4.1 | 7.4 |
| Exertion | 3.6 | 8.4 |
| Threat | 5.8 | 6.2 |
| Bonus | 6.9 | 8.8 |

| Question | Answer |
|---|---|
| What stands out in grey? | The people and the attacks. Before, the brightest thing was your hand. |
| Can you read every card’s name? | Yes. We made the bands darker on items, treasure and prizes, because their names were too faint. |
| Do the other screens still work? | Yes. We looked at the map, stair, shop, camp, rewards, deck, settings and both endings. |

The map, the stair and the cell were still purple. [Stage 5](#5-the-other-pictures-started) changed them.

**Check:** the fight in grey, and [whether card text fits](../cmd/game/cards_test.go).

### 3. Everyone else

All 32 people in the game are inked.

All [3 dungeons](../assets/content/dungeons.lua) are done too, with their halls, so everyone in a fight is in the same style. Give each new enemy the same stance as now where you can, because enemies share their poses.

**Check:** each enemy can be recognized as a black shape at a third of its size.

#### What the Bone King’s dungeon found

![All 25 enemies of the dungeon, in 6 fights made up for the picture.](look/pictures/ink-bone-kings-dungeon.png)

| Question | Answer |
|---|---|
| Do the poses still work? | Yes. We drew all 37 poses of each enemy, and no pose was edited. |
| What needed fixing? | Staffs were behind the people holding them. Anyone low down was almost black, so `fall` now sets how dark each person gets towards the floor. |
| Can you tell them apart as black shapes? | All but the rat and the plague rat. They had the same shape before too, so only their colour and boils differ. |
| Is it slower? | No. A frame takes 16.7 milliseconds with both the old and new art. Both have a slow frame now and then. |
| Does it use more memory? | Not that we could see. We measured 3 fights. Graphics memory was the same in 2, about 310 MB. In the third it was 573 MB with the old art and 317 MB with the new. |
| Is it bigger to download? | Yes. The pictures of people went from about 2 to 7 MB. |

#### What the other 2 dungeons found

![The Drowned Abbess and the Furnace in their halls, and an ordinary fight in each.](look/pictures/ink-other-dungeons.png)

| Question | Answer |
|---|---|
| Do the poses still work? | Yes. We drew all 37 poses of the 2 Keepers and their helpers, and no pose was edited. |
| How are the halls different? | They share their arches and layout. The Abbess has church windows and a flooded floor. The Furnace has fires behind bars, and embers on the floor. |
| What needed fixing? | The church windows were bright enough to compete with the enemies, so they’re darker now. The Keepers are smaller than before, so they no longer cover the marks for their attacks. |
| Is it slower, or does it use more memory? | No. Both are the same as with the old art, in 2 runs of each Keeper’s fight. |
| Is it bigger to download? | Yes. Each hall went from about 0.2 to 2.5 MB. All the pictures of people are now about 9 MB, from 2 MB. |

#### What Pip and the stranger found

![Pip asleep in the cell, the stranger unlocking the gate, Pip running through it, and Pip kicking a Ghoul.](look/pictures/ink-pip.png)

| Question | Answer |
|---|---|
| Do the poses still work? | Yes. We drew all 53 of Pip’s and all 37 of the stranger’s, and no pose was edited. |
| Do the cell and the escape still work? | Yes. Pip’s staff still leans on the wall, the stranger’s key reaches the lock, and Pip runs through the gate. |
| What needed fixing? | Pip’s staff and near arm were almost black, so both are lighter now. |
| Is it slower, or does it use more memory? | No. Both are the same as with the old art, in 2 runs of one of Pip’s fights. |
| Is it bigger to download? | A little. Pip and the stranger take about 0.5 MB together. |

The cell and the title screen were still purple and flat, so the people stood out from them. [Stage 5](#5-the-other-pictures-started) replaced those rooms.

### 4. The layout of a fight (built)

![Marta aims Punch at a Crawling Hand. It would be defeated, so this turn’s total of 18 is crossed out, and 13 is beside it.](look/pictures/ink-layout.png)

- Your exertion, items and ability are in one panel at the bottom left. Your cards are beside it, then your piles and **End turn**.
- People are about 28% bigger **[Example]**. At camps and merchants they’re the size they were, to fit the pictures there.
- Only this turn’s attacks are red. Later ones are pale.
- A tip about someone goes between the attacks and the health bars, so you can still read everyone else’s. A long one gets more columns.
- While you choose a card, the totals over your head show what [would still hit you](../scenarios/what-still-hits-you.jsonl). The terminal says so too.

| What was missing from the mock-ups | Where it is |
|---|---|
| Who can reach you | The red and blue marks on the floor, but fainter |
| Block | The shield at the left end of your health |
| Conditions | Under each health bar |
| A hit that reaches several enemies | They all stay lit, and each health bar shows its loss |
| Who’s still to come | The top right, under your deck |
| Chains | Over your piles |

On a screen that’s taller than 16:9, everyone stands lower and the lines spread out. To change a size, see the numbers at the top of [theatre.go](../cmd/game/theatre.go) and [strip.go](../cmd/game/strip.go).

**Check [Open]:** ask someone new who will hit them, when, and how much health they’ll lose. These are the [3 questions](look.md) a fight has to answer.

#### Exertion [Decided]

**Your exertion is a lamp, with its numbers beside it.** The oil is what you have left. The game shows:

- What you have left, what you’ve used, and what you’d have left next turn.
- What the card you’re holding would use, in stripes. The stripes are blue for what dodging would use.
- An iron band over what’s locked.
- What happens if a card overexerts you. The oil turns red, the flame goes out, and a red strip lists the effects. The Strain card is in the card’s tip.

Your portrait and class name are no longer in the panel. The game draws the lamp in [lamp.go](../cmd/game/lamp.go).

These were the ideas to choose from:

![The diamonds, and 4 ideas to replace them, at the same 4 moments in a fight.](look/pictures/ink-exertion.png)

The diamonds counted up and showed 5 things in one row, so you had to work out what you could still do. Each idea answers **how much have I got left?** first. A card overexerts you if it costs that much or more.

| Idea | Good at | Weak at |
|---|---|---|
| [Numbers](look/pictures/ink-exertion-numbers.png) | Exact, and quickest to compare with a card’s cost | Nothing to notice from the corner of your eye |
| [Bar](look/pictures/ink-exertion-bar.png) | Shows what you’ve used, the card’s cost and the danger together | The smallest words of the 4 |
| [Lamp](look/pictures/ink-exertion-lamp.png) | Easy to feel: it burns down, goes out and is topped up | Takes the place of your portrait, and your panel gets wider sooner |
| [Face](look/pictures/ink-exertion-face.png) | You see yourself tire | Hides your face for much of a fight |

To see one, open [exertion.html](look/mockups/ink/exertion.html) with `?idea=lamp` or `?compare`.

### 5. The other pictures (started)

| What | Pictures | Drawn so far |
|---|---|---|
| Cards | 44 | **All of them, and they’re in the game** |
| Halls | 9 | **All of them, and they’re in the game** |
| The stair, map, rooms, doors and stops | 24 | **All of them, and they’re in the game** |
| The cell’s chain and gate | 3 | **All of them, and they’re in the game** |
| Small items and things you place | 8 | **All of them, and they’re in the game** |

![Every card picture in ink.](look/pictures/ink-cards.png)

People on cards are put together from the same parts as in a fight. If you change how Marta looks, build the art again and her cards change too.

Pip can find some cards that show Marta, such as Weave. A card has one picture, whoever holds it. Do we want a picture for each person? **[Open]** It needs a small change to the game’s code.

![The title, the cell, the doors, the map, the stair and a merchant, in ink.](look/pictures/ink-rooms.png)

The game’s code colours the caves and tunnels on the map. Gold is where you can go next, red is an elite, and everything else is bare stone. To change them, edit the 10 colours under “The map” in [palette.go](../cmd/game/palette.go).

![A totem and lightning in a fight, and the 6 small items.](look/pictures/ink-things.png)

Black doesn’t show on an item’s slot, so an item’s darkest shadow is in its own colour. An enemy can stand in front of something you’ve placed, so you can tell what it is from its sides.

The 83 symbols and 39 coins can stay, because the mock-ups use the same symbols. Look at each effect against the darker rooms, and change its colour if it’s too bright.

#### Effects [Open]

An effect needs a black edge and 2 or 3 flat colours, like the people. The game has 54, and these still need work:

| How well they fit | Effects | What to do |
|---|---|---|
| Clash | 17, from 6 drawings: shell, ball, smoke, rings, cracked floor and circle of signs | Draw them again |
| Too soft | 8: the light that lifts off people, and lightning | Less blur and fewer sparkles |
| Close | 9: stars, dust, poison, bite, splash, slash and pierce | Add a dark edge |
| Fit | 20: hits, shock, fire, venom, blood, block, Protection, Aegis, chains, guards, cracks, burning, bleeding, claws, arrow, gust, pull and rain | Nothing |

A hit is a jagged star that tears open from the middle. Fire is separate tongues that leap up, then tear away from the floor. They’re in the game. The hit is one drawing, so a tap, a huge hit and a shock share it.

Protection is a glint that slides across the person’s own picture when they gain it. Nothing stays round them. **[Decided]** It’s in the game.

Block is a battered knight’s shield. It grows as it fades in, holds for a moment, and fades out. **[Decided]** It’s in the game.

![4 inked shields for block: a skull, a knight’s, a round one and a face.](look/pictures/ink-shields.png)

The [other 3 shields](look/mockups/ink/shields.js) stay as mock-ups. Any effect can use a picture now.

![Venom and blood, as they look now and in ink.](look/pictures/ink-splashes.png)

Venom is a thick splash that bubbles, then runs down. Blood is long drops that fly up and away. **[Decided]** They’re in the game.

![Aegis on people of different sizes: a gold halo behind their head and a gold edge.](look/pictures/ink-aegis.png)

Aegis lasts until it stops an attack, so its look can’t hide whoever has it. It’s a saint’s [halo](look/mockups/ink/aegis.js) round their head and a gold edge. When they gain it, the halo drops into place and a gold glint slides across them. **[Decided]** It’s in the game. When it stops an attack, you still see the old bubble, Parry. That needs its own look.

A new drawing also needs `solid = true` in [effects.lua](../assets/look/moves/effects.lua), or its black edge won’t show.

### 6. Tidy up

- Delete the old drawings, and the parts of the build that only they used.
- Update [What players need to see](look.md), [Change the art](look/building.md) and the pictures in [Read the screens](look/screens.md).

## What could go wrong

| Risk | What to do |
|---|---|
| Dark people get lost in dark rooms. | Keep the pool of light behind them, and check in grey at every stage. |
| Shadows are painted on, so they turn with an arm. | It wasn’t noticeable in stage 1, even when the skeleton fell over. |
| Bigger pictures slow the game down or fill the graphics memory. | Neither has happened [so far](#what-the-other-2-dungeons-found). Measure both again with the game’s [stopwatch](../cmd/game/probe.go) after each later stage. |
| The mock-ups share some names with the older drawing code. | The [build](look/bake/bake.js) keeps the inked code to itself. Add anything else it needs to the list there. |
| The game’s code is being changed at the same time. | Stage 1 avoids it. Finish that work before stage 2 starts. |
