# Classes and rewards in the current game

**In the design**, your [starting class](../DESIGN.md#starting-class-decided) sets your deck, abilities and the four dice in your initial [dice pool](../DESIGN.md#dice-pools-decided). Dice introduced during a fight belong only to the combat dice pool. Your class cards come from your starting class all run. You shape your style through choices within that class, including [upgrading individual cards](../DESIGN.md#card-upgrades-decided).

Fights and exploration events can award card-upgrade currency. Spend it between fights or save it. No visit to Camp or a shop is required. [Equipment is ready](../DESIGN.md#equipment-decided) as soon as you find it. It can give you a reason to value a different card within your class. Acquiring or combining gear leaves your deck, upgrade choices and class pool unchanged.

**Every starting class can [manipulate dice in combat](../DESIGN.md#managing-bad-luck-decided).** A simple flip can leave the choice of die obvious. Look for ways a player could use the same ability to pursue different plans. [Adding one to a die](dice.md#adding-one-to-a-die) is one possibility. The engine can express [different costs and bonuses](dice.md#what-a-card-can-ask-for) independently of the class.

A separate [exploration action for each class](board.md#other-ways-to-explore) is an idea. It could change what you do between fights. The dice abilities below are used in combat.

The rest of this guide covers **today’s game**. It still assigns dice by adventurer and uses equipment cards, stars, teachers, cross-class benefits and merchant unlocks.

## Your class in this build

Your [adventurer](../assets/content/adventurers.lua) sets your starting class, [dice pool](dice.md#your-dice-and-this-turns-roll) and equipment slots. Your class determines your starting deck, the cards offered after a win and your ability. A class can also give you a passive effect.

- Marta’s **Double Up** lets you match one die to another. Each attack card gives you [Protection](../scenarios/attacking-gives-protection.jsonl) until next turn, even if it hits several times.
- Pip’s **Other Side** flips a die. Check the [spirit](shaman.md#spirit-dice) you’ll get as well as the number.

Today’s fragments can give you another class’s effects. They don’t give you that class’s dice ability.

## Cards or currency

**Memories** is the current name for currency. Spend it at [Camp](dungeon.md#at-a-camp) or a [merchant](dungeon.md#merchants). A **memory fragment** changes a card. An **Unknown memory** is a [prize](board.md#danger-and-rewards) that offers cards. Only the first is money.

The [prize pool](../sim/dungeon_unknown.go) in today’s game uses a card’s `suits` weight without checking your class. [Many of those cards](../assets/content/cards/unknown_memories.lua) belong to no class. Under the [class rule](../DESIGN.md#starting-class-decided), a prize could still offer a neutral card but couldn’t offer another class’s card.

Win a fight on a stack to earn currency and choose 1 of 3 cards from your starting class. Decline all 3 for extra currency. Taking another card means you draw your favourites less often. Saving up can be worth more than adding a card now.

[Reward checks in an older scenario](../scenarios/fight-rewards.jsonl) · [Amounts by danger](board.md#danger-and-rewards) · [Dungeon settings](../assets/content/dungeons.lua)

## Memory fragments in this build

An [elite](../assets/content/monsters/elites.lua) gives you an imbue slot and a choice of 3 fragments from its class. You can ask for another selection once. The elite you uncover determines the class. You choose whether to fight. In the design, an elite victory can earn upgrade currency. [Equipment from elites](../DESIGN.md#equipment-from-elites-idea) is still an idea.

Between fights, put a fragment into one copy of a card. It works when you use that copy. Some fit any card, others only attacks. For example, Chain Lightning makes one Flurry of Blows deal half its damage to the enemies on either side as well. The other copies stay the same.

In this build, merchants draw new stock from your starting class and classes whose fragments you own. Finding a fragment doesn’t refresh an existing shop.

### Imbue slots

Each card holds at most 1 fragment and each attached fragment uses 1 slot. You start with none. Elites grant 1 each and merchants sell up to 2 per run. Carry spare fragments until you have room. Forgetting a card returns its fragment.

Older scenarios check [imbuing a card](../scenarios/fragment-imbuing.jsonl), [elite rewards](../scenarios/elite.jsonl) and [mixing 3 classes](../scenarios/elite-from-a-third-class.jsonl) under the [fragment rules](../sim/card_fragments.go).

## Stars in this build

A card starts with 1 star. Dream at Camp or pay a merchant to add a star to that copy. The third costs more. Some cards stop at 2 or have no upgrades. In this build [equipment](items.md#copies-and-stars) gains stars from spare copies. [Smithing](../DESIGN.md#equipment-decided) replaces that progression.

[Older Camp scenario](../scenarios/camp-adding-a-star.jsonl) · [What stars change](../scenarios/stars.jsonl) · [Rules](../sim/card_growth.go)
