# Attention and the Keeper

*Part of the [Knifedrop design](../DESIGN.md), which explains the status tags. This covers how the dungeon notices you, what happens when it does, and the final boss.*

## Attention [Direction]

**Attention is how much the dungeon has noticed you.** It rises when you're loud or greedy. It takes the place of a timer, but you decide how fast it goes.

| Quiet | Loud | Lowers it |
|---|---|---|
| Walking | Fighting, a little | Shrines |
| Picking a lock | Fights that drag on | Beating a boss |
| Most cards | Loud cards, such as heavy hammer blows | |
| Resting at a shrine | Resting anywhere else | |
| | Opening chests, bashing down doors | |
| | Taking a relic | |
| | Taking items from the satchel, and rummaging | |

- **It comes from greed, not mistakes.** Being hurt, unlucky, or low on supplies never raises it. Otherwise, the game would kick you when you're already down.
- **Nothing is hidden or random.** You always see your attention, and how much an action will add before you do it.
- **Only some cards are loud.** Most cards add nothing, or you'd pay for every card twice.
- **Defence has to work too.** A careful build takes longer to win, but overexerts less, so it has less Strain to rest off. A fast attacking deck shouldn't be the only way to stay quiet.

**The main risk:** players could become too cautious and skip the fun parts. Chests should only add a little, and the rewards for being noticed need to be tempting.

### Attention levels [Direction]

Higher levels are more dangerous, but **have better loot**. Being noticed should feel like a gamble, not just a punishment.

**[Example]** How the levels might work:

| Level | What you notice | What changes |
|---|---|---|
| Unnoticed | Silence, dripping water | Normal enemies and loot |
| Stirring | Distant footsteps, doors creaking | Better loot, and an event |
| Searching | Lights moving in the dark | Better loot again, an event, and a lantern bearer on patrol |
| Awake | Drums, things moving in the walls | The best normal loot, tougher enemies, and an event |
| The hunt | Silence again | The Keeper comes for you |

### Events [Direction]

Reaching a new level sets off **one event**, such as a horde of the dead or a powerful enemy arriving. Beating it gives you great loot.

- **You always know it's coming,** because you can see how close you are to the next level.
- **It never happens during a boss fight, or straight after another event.** It waits instead.
- **Each level's event happens once between bosses,** so you can't lower your attention and set it off again for more loot.

**Bells** let you start the next event early. Ringing one takes you straight to the next level. A strong player rings it when they're healthy and ready, instead of waiting for a bad moment.

### The lantern bearer [Direction]

A lantern bearer patrols the map, moving when you do. If its light reaches you, your attention jumps. You can see where it is, so you can avoid it, or ambush it for a reward.

### Cursed rooms [Direction]

Some rooms are harder and louder than normal, but hold much better loot. They're always marked, so going in is your choice.

## The Keeper [Direction]

The Keeper owns the dungeon and everything in it, including the relics and the dead. When your attention is full, **the hunt begins**.

- **He starts at the entrance to the floor,** and you can see him on the map.
- **He takes one step each time you do.** You can stay ahead of him, but every fight or rest lets him get closer.
- **You can always get round him.** The way out is often behind him, so floors need loops and side routes, not one long corridor. If you go down a floor, he follows.
- **Shrines can't hide you any more.** The only ways to end the hunt are to leave or beat a boss.
- **If he catches you, you have to fight him.** For most builds, that means death.

**He's the final boss of the game.** You'll meet him long before you can beat him, and he'll probably kill you many times. But it's a real fight with no special rules, so an incredible build can win. Beating him is the true ending.

**Some treasure can only be opened during the hunt.** The Keeper's own vaults stay sealed until he leaves to look for you. The scariest part of a run should also be the most tempting.

**[Idea] Give something back.** Drop a relic, and he stops to collect it, buying you some distance.

**Relaxed mode:** the hunt never starts. Attention, events, and better loot still work. It's there for anyone who wants it, but the game is designed around the Keeper.

## Starting numbers

**[Example]** These are placeholders for the first prototype. Change them freely, as long as the idea behind them survives.

Attention goes from 0 to 100. A new level starts at 25, 50, and 75, and the hunt begins at 100.

| What happens | Attention |
|---|---|
| A normal fight | +3 |
| Each round after the fifth | +1 |
| Play a loud card | +1 |
| Take a small item from the satchel | 0 or +1 |
| Take a powerful item from the satchel | +3 |
| Rummage | +2, and more each time you repeat it in a turn |
| Open a chest | +4 |
| Bash down a door | +5 |
| Rest away from a shrine | +3 |
| The lantern bearer's light reaches you | +15 |
| Take a relic | +20 |
| Shrine | -15 |
| Beat a boss | -40 |

**Example:** each floor has three fights, two chests, and one shrine. This is how much attention different builds would have when they reach the first boss, after three floors:

| Build | Rounds per fight | Rests per floor | Attention per floor | At the first boss |
|---|---|---|---|---|
| Fast, and rarely overexerts | 4 | 0 | +2 | 6 |
| Fast, but overexerts often | 4 | 3 | +11 | 33 |
| Slow, but rarely overexerts | 8 | 0 | +11 | 33 |
| Slow, and overexerts often | 8 | 5 | +26 | 78 |

A fast attacker and a careful defender end up about the same, which is what we want. This is only arithmetic. It leaves out loud cards, the satchel, and lantern bearers, and hasn't been tested.

## Open questions [Open]

1. **How quickly should attention rise?** How often should a normal run reach the hunt? *Suggestion: most early runs should see it, so players meet the Keeper soon.*
2. **How fast does the Keeper catch up during a fight, and what if he arrives in the middle of one?** *The prototype has him take two steps each round, and if he reaches you, that's the end of the run. Suggestion: keep the steps, but have him join the fight.*
3. **What are the events, and what do they give you?** *Suggestion: start with one for each attention level.*
4. **What does beating the Keeper lead to?** Does the game end, or does it unlock something new?
