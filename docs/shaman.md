# Shaman design [Direction]

**You choose when to send your spirits out, and they help you as they come home.** Unleash every spirit of a kind to strike now, or send them one at a time to [hex](#hexes-direction) an enemy. The puzzle is who gets them, and which hexes to keep going.

**You can play it as [Pip](character.md).** [Pip’s deck](#try-it) isn’t balanced yet. Every name and number is an [Example](../DESIGN.md#how-to-read-these-documents).

## Who the Shaman is

The [Pugilist](classes.md) jumps in and keeps the pressure on. **The Shaman gathers power, and chooses what to spend it on.** You should feel the spirits building up around you, and enjoy the moment you release them. It’s a magic class, so much of that power goes into cursing enemies, and not only hitting them.

**Spirits gather around you [Direction].** They don’t stand in the line and fight. You don’t need a real totem pole to hold them.

**The drum is how you call them [Idea].** It’s part of the look and sound, and not a rule to keep track of.

**Where this comes from.** The word “shaman” comes from the Evenki people of Siberia. In many Siberian traditions, a shaman drums to travel between worlds and speak with spirits. We borrow the drum and the call. Make up our own spirits and rituals, and don’t copy real ones.

## How spirits work [Direction]

There are 3 kinds of spirit: **Bear, Wolf and Hawk.** [You start each fight with one of each](../scenarios/dormant-you-start-with-one-of-each.jsonl), and can have up to 3 of each.

1. **Keep.** A spirit that’s with you is ready to use. It [does nothing by itself](#spirits-at-home-do-nothing-direction).
2. **Send.** A card can **hex** an enemy, which sends 1 spirit to haunt it. Or it can **unleash** every spirit of a kind, which does more for each one, now. A spirit you’ve sent is **dormant**, so you can’t use it until it’s back.
3. **Get them back.** A dormant spirit comes back by itself. You can also **wake** one early.

**How a spirit comes back depends on how you used it [Direction].**

| What you did | What comes back | When |
|---|---|---|
| Let a hex wear off | The spirit you sent | [It comes home, and rests for a turn](../scenarios/haunting-wears-off-and-the-wolf-rests.jsonl) |
| Defeated a hexed enemy | The spirit you sent | [As your next turn starts](../scenarios/haunting-can-finish-them-as-it-lands.jsonl) |
| Set off a hex, so it used up its turns | The spirit you sent | [It rests for a turn](../scenarios/haunting-setting-off-a-hex.jsonl) |
| Called back a hex | The spirit you sent | [At once](../scenarios/haunting-pulling-back-goes-by-its-level.jsonl) |
| Unleashed them | [Only 1](../scenarios/dormant-unleashing-tires-it.jsonl), however many you spent | As your next turn starts |

**So you never need a filler card to get a spirit back.** You used to play block cards only because they called a Bear.

**Waking makes every resting spirit ready now.** It doesn’t bring back one that’s haunting an enemy. **Calling** gives you one more, even if you have some already. [Example] Evoke The Spirits [does both](../scenarios/haunting-rousing-wakes-and-calls.jsonl), so it’s how you build a pack.

**An unleash card always spends all of its kind.** Snap spends every Wolf, whether that’s 1 or 3. A hex card only sends 1, so you can [hex several enemies](../scenarios/haunting-hex-two-enemies.jsonl).

**More spirits do more.** One gives you a small bonus, and 3 give you a big one. So playing a card early costs you the better version of it.

**You can see it coming.** Snap’s own number goes up each time you get another Wolf.

**Most cards do their normal job without any spirits.** You just don’t get the extra part. Hex cards are different, because [they need a spirit to send](#hexes-direction).

### What each spirit is for [Idea]

| Spirit | Unleashed | As a hex | As it comes home from a hex |
|---|---|---|---|
| Bear | Block | Makes an enemy hit softly, and gives you a little block | Gives you block |
| Wolf | Damage | Hunts one enemy down | You hit harder |
| Hawk | Draws cards | Weakens attacks a little, and copies your other hexes | Draws cards |

**Hawk also opens the way [Direction].** Hexes are slow, and a taunt makes you get through one enemy to reach another. A Hawk interrupts the taunt, and doesn’t ignore it, so a guard is still a problem to solve.

**Hawk supports the other two [Direction].** Bear defends and Wolf attacks. Hawk does a bit of everything, but it’s at its best when a Bear or a Wolf is already out. It should spend most of its time away from you.

A card that spends 2 kinds should do something neither could do alone. That’s how a deck built around one spirit still finds a use for the others.

### What you see [Idea]

**A spirit’s head hovers at your back while you have one.** The bear is at your shoulder, the hawk at your elbow and the wolf at your hip. It’s a reminder that you have them. The icons under you do the counting.

**More spirits look hotter.** One is white, 2 are yellow, and 3 are orange. Each is darker than the last, so you can tell them apart even if you see colours differently.

**When you hex an enemy, the spirit flies from you to them, and floats over them.** It turns purple on the way. It stays there until the hex wears off. So you can see where all your spirits are: with you, or haunting someone. It’s purple so it doesn’t look like one of yours. The higher the hex’s level, the darker and pinker it is. An enemy with more than one hex shows each head, one below the other.

**When a hex ends, the spirit flies home.** While it rests, it’s faint and grey beside you. So you can always see where every spirit is, and which ones are ready.

**Channel Spirits looks like a drain.** Wobbling purple strands join you to the enemy, and lumps of light run along them to you. It’s the same purple as your hexes, because it’s your hexes that it strengthens.

### Why 3 is the most

**A fourth Wolf is a waste.** So you can’t save up forever, and a full set tells you it’s time to spend.

## Spirits at home do nothing [Direction]

**A spirit helps when you send it out, and again as it comes home.** While it waits with you, it does nothing by itself. So there’s no reason to hold one back, except to use it later.

**They used to help you just for being there.** Each Bear guarded you, each Wolf made you hit harder, and each Hawk helped you recover. You got that without choosing anything, and Pip was hard to hurt. [Example] Without it, an automatic player that plans a whole turn loses about 15 health in a hard fight, not 11. In a normal fight it loses 2, not 1.

**So the Shaman has no passive for now.** Pip’s ability only draws a bonus card. If the class needs a passive, it should reward sending spirits out, or bringing them home.

**Passives for spirits at home [Idea].** These give you something for holding on, so they pull the other way. Try one only if sending everything out is always the best plan.

| Spirit | Passive | Why you might like it |
|---|---|---|
| Bear | Keep 2 block for each Bear when your turn ends. | You build a wall over several turns. |
| Bear | Enemies that hit you take 1 for each Bear. | You want to be attacked. It suits a deck of Bear hexes. |
| Wolf | Your first hit each turn deals 2 more for each Wolf. | One big attack is as good as lots of small ones. |
| Wolf | Your hits deal 2 more for each Wolf to an enemy below half health. | The pack hunts the weak, so you choose who to finish. |
| Hawk | Attacks from rank 3 or further back deal 2 less for each Hawk. | It answers archers, and leaves close fighters to the Bear. |
| Hawk | At 3 Hawks, draw 1 more card each turn. | A full set is worth protecting. |

Each of these could be a [fragment](classes.md#memory-fragments-decided) instead, so that your run changes what your spirits do.

## Hexes [Direction]

**A hex sends 1 spirit to haunt an enemy. It goes off [as it lands](../scenarios/haunting-goes-off-as-it-lands.jsonl), and again as each of your turns starts. It wears off a little each turn.** You send the spirit when you play the card, so you can’t use it for anything else until it’s back.

- **A hex has a level, from 1 to 3.** A higher level does more. After each turn, [it loses a level](../scenarios/haunting-loses-a-level-each-turn.jsonl). At 0, it’s over.
- **Every hex sends [only 1 spirit](../scenarios/haunting-one-spirit-at-level-1.jsonl), and starts at level 1.** [Channel it](#strengthening-a-hex-direction) to make it stronger.
- **It goes off on [at least 3 turns](../scenarios/haunting-lasts-2-more-turns-at-level-1.jsonl).** That’s as it lands, and on your next 2 turns. To allow this, a hex can’t end on its first turn after it lands. Channel a new hex once, and it’s [stronger but doesn’t last longer](../scenarios/haunting-feeding-a-new-hex-keeps-it-at-2-turns.jsonl).
- **Spread them round.** Each hex holds 1 spirit, so 3 Wolves can haunt 3 enemies. Then keep the ones you want going, and call back the ones you want to cash in.
- **You can stack different kinds.** One enemy can have a Bear, a Wolf and a Hawk at once. [You can’t use a hex on an enemy that already has it](../scenarios/haunting-sending-another-isnt-allowed.jsonl), so 2 of the same card push you to spread them. A Hawk’s copy doesn’t count.
- **It goes off without you.** Set it up this turn, and use your next turn for something else.
- **You need a spirit to send.** Without one, [you can’t play the card](../scenarios/haunting-needs-a-spirit-to-send.jsonl). It used to give a small condition and nothing else, which felt like wasting it.

**A hex helps at once [Direction].** It used to do nothing until your next turn. So a Bear didn’t help with the attack you played it for.

**Hexes are where the Shaman’s power is.** They do most of their work over time, and [direct damage](#hitting-hard-direction) follows up on them.

### Getting your spirits back

**When a hex wears off, its spirit comes home and rests for a turn.** If the enemy dies first, it’s ready as your next turn starts. It doesn’t come back at once, or the card that defeated the enemy could use it again for nothing.

**Every hex has 2 parts [Direction].** One is what it does when it goes off. The other is its finisher, if you call it back. Both are stronger for each level it has at that moment.

[Example] This is what the first 3 do. It’s for each level, unless it says so.

| Hex | As it lands, and each turn | If you call it back | Good for |
|---|---|---|---|
| Bear’s Grip | At level 1: Weaken 6, and you gain 3 block. At 2: 10 and 5. At 3: 16 and 8. | [You gain 8 block](../scenarios/haunting-pulling-back-a-bear-blocks.jsonl) | Staying safe |
| Wolf at the Door | At level 1: it takes 6, and gets Bleeding 1. At 2: 9 and 2. At 3: 12 and 3. | [It takes 8](../scenarios/haunting-pulling-back-goes-by-its-level.jsonl) | Wearing someone down, or finishing them now |
| Hawk’s Shadow | Its attacks deal 4 less while it’s haunted | It gets Immobilized 1 | Helping your other hexes |

**So there are 3 ways to use a hex.** This is what a level 3 Wolf does with each:

| What you do | What happens |
|---|---|
| Leave it alone | It bites for 12, then 8, then 4. |
| [Set it off](#setting-off-a-hex-direction) | It bites for all 24 now, and gives all its Bleeding. The Wolf comes home to rest. |
| Call it back | It takes 24 now, but gets no Bleeding. The Wolf is back at once. |

**Every spirit helps you as it comes home [Direction].** What it does depends on its kind, and how much depends on its hex’s level. So sending spirits out protects you too, and a stronger hex helps more.

[Example] This is for each level:

| Spirit | As it comes home | How long it lasts |
|---|---|---|
| Bear | [You gain 3 block](../scenarios/haunting-a-bear-blocks-as-it-comes-home.jsonl) | Until your next turn, like any block |
| Wolf | [Your hits do 2 more damage](../scenarios/haunting-a-wolf-howls-as-it-comes-home.jsonl) | Until your next turn ends |
| Hawk | You draw 1 card | |

**The level depends on how it comes home:**

- **It wears off.** It’s at level 1 by then. You get it as your turn starts, in time to use it.
- **You set it off.** It’s the level it had when you used the card, for [a Bear](../scenarios/haunting-setting-off-a-bear-blocks-for-its-level.jsonl) or [a Wolf](../scenarios/haunting-setting-off-a-hex.jsonl).
- **[Its enemy dies](../scenarios/haunting-a-bear-blocks-if-they-die.jsonl).** It’s the level it has then.
- **You call it back.** It does its finisher for every level instead, which is bigger.

**Spirit Recall ends every hex on one enemy, and returns the spirits at once [Direction].** You can send them again in the same turn. You also get what each one gives you as it comes home. Bring your Bear home just before a big hit, and its block is there to meet it.

### Spreading a hex [Direction]

**Aim a Hawk at someone new, and your Bear and Wolf hexes are copied to them.** The first enemy keeps its hexes. A copy starts at level 1, and does the same each turn as the real one. It wears off a turn sooner, unless you channel it.

**A copy has no spirit in it.** So [nothing comes home when it ends](../scenarios/haunting-copies-send-nobody-home.jsonl), and you can’t call it back. Otherwise you’d get more spirits than you sent.

**Against one enemy, a Hawk only softens its attacks.** That’s weaker than a Bear, because a Hawk’s real job is to help the others.

### Strengthening a hex [Direction]

**Channelling is the only way to raise a hex’s level.** It raises every hex on one enemy by 1, up to 3. [You can’t use it on an enemy with nothing to raise](../scenarios/haunting-feeding-needs-a-hex.jsonl). A hex loses a level each turn, so you’re choosing which ones to feed.

**The new level helps straight away.** The hex [does the extra as you channel it](../scenarios/haunting-feeding-does-the-extra-now.jsonl), but it doesn’t do everything again. [Example] Raise a Bear’s Grip from 1 to 2, and its Weaken goes from 6 to 10, not to 16. You gain 2 more block, for 5 in all. This can [defeat the enemy](../scenarios/haunting-feeding-can-defeat-them.jsonl). It used to do nothing until your next turn, which surprised players.

**What it costs [depends on the hex](../scenarios/haunting-price-goes-by-its-level.jsonl) [Direction].** If an enemy has more than one, it [goes by the highest level](../scenarios/haunting-price-goes-by-the-highest-level.jsonl). [Example] These are the costs for Channel Spirits:

| The highest level on it | Cost |
|---|---|
| 1 | 1 |
| 2 or 3 | 2 |

**You see the cost before you choose.** The card shows the lowest it could be, with a “+” if it could be more. When you aim it at someone, it shows what it costs on them.

### Setting off a hex [Direction]

**This does every turn a hex has left, all at once.** [Example] Feeding Frenzy sets off [every Bear and Wolf hex](../scenarios/haunting-setting-off-a-hex.jsonl) on one enemy, [copies too](../scenarios/haunting-setting-off-a-copy.jsonl). Then they’re over, and the spirits come home to rest. So hex someone, channel them, and then cash it all in.

**It leaves Hawk’s Shadow alone.** A Hawk does nothing each turn, so ending it early would only hurt you.

### Hitting hard [Direction]

**Rend follows up on a Wolf.** [Example] It deals 8, and [1 more for each Bleeding on the enemy you hit](../scenarios/haunting-hitting-harder-if-they-bleed.jsonl). It doesn’t use the Bleeding up.

**So who you hit matters.** Hexes on other enemies don’t help. The longer a Wolf has been at someone, the harder Rend hits them.

**Rend is the only big attack Pip starts with.** Hexes do damage as they land now, so Pip doesn’t need a second one.

### Ideas for hexes [Idea]

**These are older than the rules above.** They’re for hexes that spend a whole set and wait for something to happen, so change them before you build one.

**A full set could do something new.** These have a bonus that only comes with 3 spirits, so it’s worth the wait.

| Hex | Spends | For each spirit | Bonus with 3 |
|---|---|---|---|
| Buried Alive | Every Bear | Its next attack deals 6 less. | It’s stunned as well. |
| Marked Prey | Every Wolf | Your next hit on it deals 6 more. | If it dies, the mark jumps to the next enemy. |
| Blind Flock | Every Hawk | Its next attack from the back deals 5 less. | Every enemy in the back ranks misses instead. |

**A mix.** Each kind adds its own part, and having them all does something new.

| Hex | Spends | What each kind adds | With one of each |
|---|---|---|---|
| Turned Around | Every Bear and Hawk | Bears weaken its next attack. Hawks blind it. | It hits the enemy beside it instead. |
| The Chase | Every Wolf and Hawk | Wolves bite. Hawks draw cards when it dies. | When it dies, the hex jumps to the next enemy. |
| Blood Price | Every Bear and Wolf | Bears give you block when it attacks. Wolves bite. | It takes as much damage as you block. |
| The Wild Court | Every spirit | Bears block, Wolves bite and Hawks make it miss. | All of it happens on its next attack. |

**Give each new hex its own second part.** It should belong to the hex, and not only to the kind of spirit. Two Bear hexes can then do different things when you call them back.

**Later, some could have different triggers.** The first 3 all go off as your turn starts. Others could go off when you hit an enemy, when it dies, or when it moves.

### Hexes and broken moves

**A hex’s damage isn’t a hit, so it won’t [break a move](combat.md).** You still need your own attacks for that. This keeps Wolf hexes from doing everything.

**If you break a move, that attack never comes.** A hex carries on.

## When you don’t draw what you need [Direction]

1. **Only hex cards need a spirit.** Every other card’s normal part is worth something without one.
2. **One spirit is enough.** You never miss out because you have 1 Wolf and needed 2. You get a smaller bonus.
3. **Spirits wait for you.** Call them now, and use them when the right card turns up.

This is why there’s no wildcard spirit any more. It only filled gaps, and few cards have one now.

## Example cards [Example]

**Cards that wake or call**

| Card | Cost | What it does |
|---|---|---|
| Evoke The Spirits | 2 | Call a Bear, a Wolf and a Hawk. Wake every dormant spirit. |
| Keen Eye | 1 | The target takes 2 more damage from the next hit. Call a Hawk. |

**Cards that are better with a spirit beside you**

| Card | Cost | What it does |
|---|---|---|
| Hawk’s Cry | 2, or 1 with a Hawk | [Interrupt](combat.md#where-enemies-stand) every enemy, so they can’t guard each other. Then deal 4. |

**Cards that follow up on a hex**

| Card | Cost | What it does |
|---|---|---|
| Rend | 2 | Deal 8, and 1 more for each Bleeding on it. |

**Cards that unleash**

| Card | Cost | Normally | Spends | With 1 | With 2 | With 3 |
|---|---|---|---|---|---|---|
| Swoop | 1 | Deal 3. | Every Hawk | Draw 1 | Draw 2 | Draw 4 |
| Snap | 1 | Deal 3. | Every Wolf | 5 more | 8 more | 11 more |
| Shelter | 1 | Deal 2. | Every Bear | 5 block | 8 block | 11 block |

**Cards that bring spirits back**

| Card | Cost | What it does |
|---|---|---|
| Spirit Recall | 1 | Deal 5. Every spirit haunting it comes back to you, and its hex does its finisher. |

**Cards that work on a hex**

| Card | Cost | What it does |
|---|---|---|
| Channel Spirits | 1 or 2, [depending on the hex](#strengthening-a-hex-direction) | Every hex on it goes up 1 level, and does the extra now. |
| Feeding Frenzy | 3 | Every Bear and Wolf hex on it does all its turns now, and then ends. |

**Cards that spend more than one kind**

| Card | Cost | Normally | What it spends |
|---|---|---|---|
| Stand Together | 3 | Deal 6. | Every Wolf deals 3, and every Bear blocks 3. With both kinds, delay its attack. |
| Wild Hunt | 4 | Deal 8. | Every spirit. Each Wolf deals 5, each Bear blocks 5 and each Hawk draws 1. |

**Give cards different shapes.** Snap is best with 1 Wolf, because it’s cheap and starts strong. Wild Hunt is best with all of them. So which card you hold changes how long you wait.

## The choice every turn

**Do I keep my spirits guarding me, or let them go to destroy my enemies?** Enemies [show their next moves](combat.md), so you can work out what you need.

- **Keep** them when lots of small hits are coming, or a better card is.
- **Unleash** them when it defeats someone, breaks a move or stops a hit this turn.
- **Hex** when you can see trouble coming, and want this turn for something else.
- **Choose who gets them.** Hex everyone a little, or put all 3 kinds on one enemy.
- **Channel** the hexes you want to keep. The rest wear off.
- **Set them off** when you need the damage now.
- **Call them back** when the finisher is worth more than the turns it has left.
- **Call something else** when one kind is full.

## Weaknesses to keep

- **It starts small.** You only have one of each spirit on turn 1. Building a pack takes cards and time.
- **Letting go leaves you open.** Unleash everything, and you have nothing to send next turn. Hex with your Bear, and you can’t use it on anyone else until it’s back or you wake another.
- **Hexes need time.** They do a little at once, but most of it comes later, and they wear off if you don’t channel them.
- **You need cards that send them.** A spirit does nothing until you use it.
- **Cards compete for the same spirits.** Snap spends every Wolf, and Wolf at the Door sends one away.

## Making it our own

The idea comes from the runes of the Death Knight in World of Warcraft. Five things make it ours:

- **You decide how long they’re gone.** Runes refill on a timer. Here, it depends on which hexes you keep going.
- **Spirits help as they come back.** A rune just refills. Here, a hex that ends gives you something, so when it ends matters.
- **An Unleash spends them all.** A rune card has a fixed price. Here, the same card is small or huge, and you choose when.
- **You can get them back.** A spent rune is gone until it refills. Here, you can end a hex early to bring its spirits home.
- **There’s only one thing to track.** Death Knights also fill a second bar. We have [exertion](combat.md#exertion) already, so don’t add another.

## What the game can already do

The [rough versions](#try-it) use all of these, except where it says no.

| Part | Is it there? |
|---|---|
| Counting each kind, up to 3 | Yes. Each kind was a stacking [aura](auras.md). |
| Spending every spirit, and doing more for each | Yes. For damage, the number on the card grows as you call more. [Try it](../scenarios/spirits-more-does-more.jsonl). |
| Spending every kind at once | Yes. [Try it](../scenarios/spirits-everything-at-once.jsonl). |
| Overexerting on an Unleash | Yes. It [spends them once and does everything twice](../scenarios/spirits-overexerting.jsonl). |
| Saying which spirits a card spends without a script | No. The cards use scripts for now. A shared rule would suit them better, once we know which ones stay. |
| Showing your spirits | Each has an icon under you, with how many. A Bear, Wolf or Hawk also hovers at your back, and [gets hotter](#what-you-see-idea) as you call more. |
| Showing when you have what a card asks for | Yes. The card [lights up](../scenarios/spirits-cards-light-up.jsonl) if you have any spirit it would spend. |
| Spirits that help while they’re with you | Yes, but Pip’s don’t any more. It [stops as soon as a spirit leaves you](../scenarios/spirit-link-stops-when-you-hex.jsonl), and starts again [when you call it back](../scenarios/spirit-link-comes-back-when-you-call.jsonl). The damage that’s coming changes with it. |
| A hex that waits, then goes off once | Yes. It can wait for [any attack](../scenarios/hex-bears-grip.jsonl), even one you block, or only [one from the back](../scenarios/hex-hawks-shadow.jsonl). |
| A hex that gets stronger with each spirit | [Yes](../scenarios/hex-three-bears.jsonl). |
| Showing that a later attack will miss | Only on the turn it lands. Blinded already works like this. |
| A hex of every kind on one enemy | [Yes](../scenarios/hex-every-kind-at-once.jsonl). |
| Calling spirits back from an enemy | [Yes](../scenarios/hex-calling-spirits-back.jsonl). |
| A second part for each hex, if you call it back | [Yes](../scenarios/call-back-every-hex-at-once.jsonl). It uses `on_called_back`, which [any aura can use](content.md#moments). |
| Getting your spirits back when a hexed enemy dies | Yes, [next turn](../scenarios/hex-comes-back-if-they-die.jsonl). |
| A hex that goes off every turn and wears off | [Yes](../scenarios/haunting-loses-a-level-each-turn.jsonl). An effect on the hex uses up a stack after the others have run. |
| A spirit that rests for a turn when it comes home | [Yes](../scenarios/haunting-wears-off-and-the-wolf-rests.jsonl). A hidden aura holds it until the turn has started. |
| Doing all of a hex’s turns at once | [Yes](../scenarios/haunting-setting-off-a-hex.jsonl). It uses `go_off`. |
| A card that only works on some enemies | [Yes](../scenarios/haunting-feeding-needs-a-hex.jsonl). It uses [`can_target`](../assets/content/README.md). |
| Damage that depends on who you hit | [Yes](../scenarios/haunting-hitting-harder-if-they-bleed.jsonl). It uses `before_blow`. |
| A card that costs more depending on who you aim it at | [Yes](../scenarios/haunting-price-goes-by-its-level.jsonl). Any `before_cost` script can [look at the target](../assets/content/README.md). |
| Spreading a hex to another enemy | Yes. The copy is a [separate aura](../assets/content/classes/shaman/hexes.lua). |
| The hexes with a bonus or a mix | Not checked. Hitting another enemy instead probably needs a new rule. |
| A spirit floating over a hexed enemy | Yes. It’s always a kind of purple, so you can tell it from the ones at your back. |

**You don’t need a new system for class resources yet.** Auras are enough for a first test. Build something general if a second class needs it.

## To settle [Open]

**1. What does [overexerting](combat.md#overexertion) on an Unleash do?** *Suggestion:* spend the spirits once, and do everything twice. It’s how overexerting works on other cards, so there’s nothing new to learn. But [Example] an earlier Rend with 3 Wolves dealt 52 this way. Check that it isn’t the only plan worth making. A hex card only sends 1 spirit, even then.

**2. Can you choose not to spend?** You might want Snap’s normal damage, and to keep your Wolves. *Suggestion:* no. Having to spend them all is the point, and it makes you think before you play the card.

**3. Is it always best to wait for 3?** If so, there’s no choice to make. *Suggestion:* give each deck some cards that are good with 1. Enemies that hit early also punish waiting.

**4. Does the Shaman need a passive?** [Spirits at home do nothing](#spirits-at-home-do-nothing-direction) now, so there isn’t one. *Suggestion:* play without one first. If you miss it, reward sending spirits out or bringing them home, and not keeping them.

**5. What does a [star](classes.md#stars-decided) do?** *Suggestion:* the second makes a card better at its own job. The third adds a bonus when you spend 3 spirits.

**6. Do spirits that are away count towards your 3?** They don’t yet. So you can send out 3 Bears and wake another. Any that come home past 3 are lost. *Suggestion:* leave it. Waking another is one way to have a spirit ready again, and Spirit Recall is the other.

**7. Is Feeding Frenzy worth its cost?** It’s best at level 3, which takes a Channel too. *Suggestion:* play it first, then change the cost and not the rule.

**8. How much should Rend get from each Bleeding?** [Example] It gets 1 now. In automatic fights, 2 made little difference. *Suggestion:* play it at 1. Raise it if following a Wolf with Rend doesn’t feel worth it.

**9. Is the Hawk’s hex worth it?** It follows the same rules as the other two, but we haven’t designed it as carefully. *Suggestion:* decide after you’ve played with several enemies.

## Ideas we set aside

- **Spirit Link: spirits that help while they’re with you.** You got something for doing nothing, and it made Pip hard to hurt. It also worked against sending spirits out.
- **Hexes that landed at level 2.** That was only so they’d go off 3 times. But it also doubled what they did on the turn you played them, so Pip hit too hard and took almost no damage.
- **Channelling past level 3 to do the finisher.** Channel had 2 jobs, and cost too much for either. Setting off a hex is a card of its own now.
- **Raising a hex by using the same card again.** Two Bears on one enemy almost switched it off, and there was less reason to spread your hexes.
- **Maul, and attacks that count every hex in the fight.** Maul was the Bear’s big attack. Each hex you sent made every big hit stronger, whoever you aimed at, on top of the damage hexes already do.
- **Rend and Maul spending your spirits.** You had to give up your spirits to do any real damage, so Pip was weak against a group.
- **Hexes that spent every spirit and waited to go off.** You put a whole set on one enemy, so there was no reason to hex a second. Nothing you did afterwards changed much.
- **A Channel that cost more each time you played it.** It ignored what you were channelling, so the best plan was to repeat it on whatever was in front of you.
- **Furious Howl.** It woke your spirits and gave everyone Vulnerability. Evoke The Spirits wakes them now, and a Wolf coming home makes you hit harder.
- **Calling every spirit with a card.** You started with none, and cards called them as well as doing their own job. A hexed spirit was gone, so you had to play cards you didn’t want just to get it back.
- **A Hawk hex that only stopped attacks from the back.** Most enemies attack from the front, so it hardly ever went off.

- **Cards that ask for a mix.** Rend asked for exactly 2 Wolves, and did nothing extra with 1. You could spend spirits a few at a time, so you never had to choose who got them.
- **A link that changed when you hexed.** Bears that were away made you hit harder. So hexing cost you nothing, because you always got some kind of help. It could also count more than 3 of a kind.
- **One hex for each enemy.** A new hex replaced the old one. It was a surprise in play, and it stopped you from going all in.
- **Ancestors.** They counted as any spirit, to fill a gap in a mix. There are no gaps now.
- **Unleashing everything with every card.** You’d have 3 spirits in total, and matching ones would be stronger together. It was close to the orbs in Slay the Spire, and every Unleash card did much the same thing.
- **Spirits that grow in your hand.** You’d hold a spirit card, and it would get stronger each turn. Fights are often too short for that, and waiting could always be the best plan.
- **Drum beats.** You’d play an attack, defense or utility beat, and it would change your cards. It was a second system to watch on top of the spirits.
- **Spirits that land in a rank later.** That’s closer to the [Stormcaller](classes.md#future-classes-idea).

## What happens to the old Shaman [Open]

- **Lightning and Rain** fit the Stormcaller better. You can still be offered them after a fight, but you don’t start with them.
- **Totems** stand in the enemy line, and spirits don’t. Like Lightning and Rain, you can still find one, but it could go to another class.
- **Fragments.** Chain Lightning and Thunderclap are about storms. Vision, Spirit Ward and Soul Drinker already suit spirits.
- **The elite.** The one who teaches the Shaman is called the Stormcaller. If that becomes a class, the Shaman needs a new teacher.

## Try it

**In the game:** start a run as Pip. The [rules and cards](../assets/content/classes/shaman/) have dormant spirits, and hexes you keep going. After you play, ask whether you hexed more than one enemy, and whether you had to think about which hex to channel. After a fight, you can also find Snap, Shelter, Stand Together and Wild Hunt, or one of the older storm cards.

```bash
mise run game
```

**In a single test fight:** there are 3 older versions to compare. They don’t have dormant spirits, so a spirit you spend is gone. In all of them, a card spends every spirit of its kind. They’re [debug content](../scenarios/content/spirits.lua), so players never get them. The cards have placeholder pictures, and the enemies are as tough as the ones in the example fight.

**Start with Spirit Link and hexes:**

| Fight | Command |
|---|---|
| A short one, against 2 enemies | `mise run game -- -replay scenarios/try-hexes-two-enemies.jsonl` |
| A longer one, against 1 slow enemy | `mise run game -- -replay scenarios/try-hexes-one-slow-enemy.jsonl` |

It has 20 cards: 3 that call each kind, 2 of each hex, 2 Call Backs, and Rend, Maul and Swoop. The hexes are Bear’s Grip, Wolf at the Door and Hawk’s Shadow.

**Compare it with Bears, Wolves and Hawks, but no link or hexes:**

| Fight | Command |
|---|---|
| A short one, against 2 enemies | `mise run game -- -replay scenarios/try-bears-wolves-and-hawks-two-enemies.jsonl` |
| A longer one, against 1 slow enemy | `mise run game -- -replay scenarios/try-bears-wolves-and-hawks-one-slow-enemy.jsonl` |

It has 16 cards: 3 that call each kind, and 7 that spend them.

**Or with only Bears and Wolves:**

| Fight | Command |
|---|---|
| A short one, against 2 enemies | `mise run game -- -replay scenarios/try-bears-and-wolves-two-enemies.jsonl` |
| A longer one, against 1 slow enemy | `mise run game -- -replay scenarios/try-bears-and-wolves-one-slow-enemy.jsonl` |

It has 14 cards: 4 that call each kind, and 6 that spend them.

You draw the same cards each time. To change that, change the `seed` in the file.

They use the suggestions for the [open questions](#to-settle-open), except for stars, which aren’t there yet.

**What an automatic player found [Example].** We compared Pip’s starting deck at 7 points.

| Rules | Normal fights | Long fights |
|---|---|---|
| Before hexes went off every turn | Loses about 4 health | Loses about 9 |
| Hexes went off every turn, but not as they landed | Loses about 10, wins them all | Loses about 23, wins 80% |
| Hexes go off as they land | Loses about 4, wins them all | Loses about 11, wins 95% |
| Spirits help as they come home | Loses about 2, wins them all | Loses about 9, wins them all |
| Bear’s Grip has a number for each level | Loses about 3, wins them all | Loses about 9, wins 97% |
| Rend counts Bleeding, and Maul is gone | Loses about 2, wins them all | Loses about 5, wins 99% |
| Hexes land at level 1, not 2 | Loses about 3, wins them all | Loses about 9, wins them all |

Going off as they land made most of the difference. The Bear’s Grip row makes the Bear look worse than it is. The automatic player can’t judge a hex with its own number for each level, so it only plays Bear’s Grip half as often. It only plans 1 turn ahead, so it hardly uses Channel or Feeding Frenzy. Play it before you change the numbers.

**What we’ve learned so far.** Spirit Link and hexes felt good at first, but Pip became too strong, so [Spirit Link is gone](#spirits-at-home-do-nothing-direction). Players expect to put more than one hex on an enemy. The colours showed what you could do, such as “a white wolf and a yellow bear”. There were plenty of ways to call spirits. Three kinds felt good to play, but there weren’t many different cards. Cards felt weak without their spirits, so look at that once the system is settled. We aren’t balancing the numbers yet.

After you play, ask:

- Did you know which spirits you had without looking?
- When did you wait for more spirits, and was it worth it?
- Did you ever spend 1 spirit on purpose, or did you always wait for 3?
- Was it hard to choose who to hex?
- Did you ever put every hex on one enemy, and did it feel strong enough?
- When did you want to call spirits back?
- Did you ever leave a hex alone, or was calling it back at once always better?
- Did you ever call a spirit you had no use for?
- Did sending your spirits away feel risky?
- Did you ever call spirits back to be safe, and not because the hex was useless?
- Did you ever keep every spirit, because guarding was too good?
- Could you tell why your numbers changed when a spirit left?
