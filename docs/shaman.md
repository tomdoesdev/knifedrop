# Shaman design [Direction]

**Your dice are your spirits.** What you roll decides who’s with you this turn. Send a spirit to [haunt an enemy](#hexes-direction), or put it into something else. The ones you send help you as they come home.

Play it as Pip, with `mise run game -- -as pip`. The deck isn’t balanced yet. Every name and number is an [Example]. The [cards and hexes](../assets/content/classes/shaman/) have the current ones.

## Who the Shaman is

The [Pugilist](classes.md) jumps in and keeps the pressure on. **The Shaman listens for who has come, and chooses where they go.** It’s a magic class, so much of its power goes into cursing enemies, and not only hitting them.

The word “shaman” comes from the Evenki people of Siberia. In many Siberian traditions, a shaman drums to travel between worlds and speak with spirits. We borrow the drum and the call for the look and sound [Idea]. Make up our own spirits and rituals, and don’t copy real ones.

## Spirit dice [Direction]

A Spirit Die has a **Bear, Wolf or Hawk** on every side. Each spirit has a low side and a high side, and a flip always gives you a different one.

**A spirit helps with whatever you spend it on [Direction].** So there’s a choice for every die: send it, or use it here.

| Spirit | When you spend its die [Example] | What it’s for |
|---|---|---|
| Wolf | Each of the card’s hits does 3 more damage | Hunting one enemy down |
| Bear | You gain 3 block | Staying safe |
| Hawk | You draw 1 card | Helping the other two |

You have the spirit you want 70% of the time, or 96% if you can flip a die. Most cards work without a certain spirit, so a bad roll doesn’t waste your turn.

**Anyone can have a Spirit Die.** Cards ask for the spirit, and not for the die or the class.

## Hexes [Direction]

**A hex sends the spirit you paid with to haunt an enemy.** It works for a few turns, and then the spirit comes home and helps you.

- **It has a level, from 1 to 3.** It starts at 1. A higher level does more. After each turn, it loses a level. At 0, it’s over.
- **It never ends on its first turn.** So one that lands at level 1 softens 2 turns of attacks.
- **An enemy can have one of each kind.** You can’t use a hex on an enemy that already has it, so 2 of the same card push you to spread them.
- **Its damage isn’t a hit,** so it won’t [break a move](combat.md#how-to-stop-a-hit). You still need your own attacks for that.
- **A spirit comes home when its hex wears off, its enemy dies, or you call it back.** The level it has then decides how much it helps, so calling one back early gives you more.
- **Hawk’s Shadow copies your Bear and Wolf hexes to its target.** A copy has no spirit in it, so nothing comes home when it ends.

Give each new hex its own second part, so two Bear hexes can do different things when you call them back.

## Pip’s deck [Example]

**Low dice and high dice both have a job.** Low ones block and channel. High ones hit. Any die fills a charge. Evoke The Spirits puts Spirit on all your dice, which is how you build a pack.

- **Send** a spirit when you can see trouble coming.
- **Use it here** when a bigger hit, some block or another card matters more now.
- **Channel** the hexes you want to keep. The rest wear off.
- **Recall** them when coming home is worth more than the turns they have left.
- **Charge** something big with what’s left over.

**Weaknesses to keep:** you can’t be sure who’ll come, hexes need time, and every spirit you send is a die you didn’t use here.

## Cards to redesign [Open]

These spent spirits that waited beside you, and nothing waits any more. You can’t find them until they have a new design. Their drawings are still in [cards.js](look/mockups/ink/cards.js).

| Card | What it used to do |
|---|---|
| Snap | Deal 3, and spend every Wolf to add 5, 8 or 11 |
| Shelter | Deal 2, and spend every Bear for 5, 8 or 11 block |
| Swoop | Deal 3, and spend every Hawk to draw 1, 2 or 4 |
| Stand Together | Deal 6. Spend every Wolf and Bear for damage and block. With both, delay its attack |
| Keen Eye | Vulnerability 2, and call a Hawk |

*Suggestion:* make them ask for spirits you roll together. Stand Together could take a Wolf and a Bear.

## To settle [Open]

1. **Can you play Evoke The Spirits more than once in a fight?** Each time puts another Spirit on every die. *Suggestion:* play it first. If it does too much, give it Expend.
2. **Do Hawk’s Shadow, Evoke The Spirits and Wild Hunt come up enough?** *Suggestion:* lower the 2 charges before you change what they do.
3. **Are high Wolves and Bears worth more than low ones?** A hex takes any number, so you’d send the low one and hit with the high one. *Suggestion:* leave it. It gives low dice another job.
4. **What does a [star](classes.md#stars-decided) do?** Most of these cards don’t have any yet.
5. **What happens to the storm cards?** Lightning, Rain and Totem are older than spirits, and could go to [another class](classes.md#your-class-decided).

## What we tried, and why it went

- **Spirits that help while they’re with you.** You got something for doing nothing, and it worked against sending them out.
- **Hexes that landed at level 2.** Pip hit too hard and took almost no damage.
- **Raising a hex by using the same card again.** Two Bears on one enemy almost switched it off, and there was less reason to spread your hexes.
- **Hexes that spent every spirit at once.** You put a whole set on one enemy, so nothing you did afterwards changed much.
- **Holding up to 3 of each spirit.** You had to track who was with you, who was away and who was resting. Dice show you all of that at a glance.
- **The die’s number picks the spirit.** You had to remember what each number meant. Now it’s drawn on the die.

## What to ask after a run

- Did you ever put a spirit into an attack or a block, and not a hex? Was it a hard choice?
- Did you flip a die for its spirit, or only for its number?
- Did you hex more than one enemy, and did you have to think about which to channel?
- Did you ever leave a hex alone, or was calling it back at once always better?
