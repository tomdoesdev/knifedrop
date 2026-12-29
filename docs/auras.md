# Auras

An aura gives you or an enemy one or more effects for a time. Check its strength, what triggers it and when it ends. The same aura works the same way whether it came from a card, equipment or the route.

## Conditions and boons [Decided]

A **condition** makes life harder. A **boon** helps. You can often answer one with the other. Check the differences below before you spend a card.

### Damage and healing

| Aura | What changes |
|---|---|
| Bleeding | At the start of your turn, [half of it becomes damage](../scenarios/bleeding-halves-each-turn.jsonl), rounded up, until it’s gone. |
| Burning, Poison, Torment | Each deals damage at the start of your turn. Poison also [halves healing](../scenarios/poison-halves-healing.jsonl), rounded up. |
| Mending | Restores health each turn, after those conditions deal damage. A fatal condition can defeat you first. |
| Fierce | Your attacks hit harder. A card that hits several times can benefit each time. |
| Vulnerability | Each hit against the target deals more damage. |
| Weaken | Each hit from whoever has it deals less damage, leaving [at least 1](../scenarios/weaken-makes-hits-smaller.jsonl). It works [on you too](../scenarios/weaken-makes-your-hits-smaller.jsonl), but true damage ignores it. |
| Protection | Reduces damage, leaving [at least 1](../scenarios/protection-always-leaves-one.jsonl). Torment ignores it. |
| Aegis | Stops the next hit before you spend block or dodge. |
| Leech | A hit can heal the attacker, up to the amount of damage that got through. |
| Thorns | Hurts the attacker when a hit lands, even if block absorbs it. |

**Damage types [Decided].** Bleeding deals physical damage. Burning deals fire damage. Poison deals poison damage. Torment deals true damage. True damage ignores Protection. Lightning is a card, with no separate damage type. Show a type when it changes a choice.

### Control

| Aura | What to expect |
|---|---|
| Blinded | The next attack misses. Moving doesn’t use up Blind. |
| Stunned | The enemy loses its next action. Its current move pauses. |
| Alacrity | An enemy prepares new slow attacks faster. On you, Alacrity increases recovery. |
| Stability | Prevents pushes, pulls and stuns. If you break the enemy’s move, it starts the next one immediately. |

[Example] A stun pauses an Ogre’s attack. A [delay](combat.md#how-to-stop-a-hit) also buys time, but makes the hit stronger.

## What happens when you apply an aura again?

- **Start the timer again.** Burning, Poison and Torment gain strength. The newest application sets the duration for the whole stack.
- **Add strength.** Fierce, Vulnerability and Weaken add up. Each source can end at a different time.
- **Add to what’s left.** Bleeding has no timer. It loses as much as it deals, so it never deals more in total than the Bleeding you gave. [Example] Bleeding 10 deals 5, 3, 1 and then 1.
- **Extend the effect.** Applying Mending again adds time. Stunning an enemy again costs it another action.
- **Stop another attack.** Each stack of Blinded makes one attack miss. Each stack of Aegis stops one hit.

See [damage](../assets/content/conditions/harm.lua), [control](../assets/content/conditions/control.lua) and [boons](../assets/content/conditions/boons.lua) for limits and durations. To add an aura, use the [authoring guide](content.md#auras).
