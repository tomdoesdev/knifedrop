# Enemy ability plan [Idea]

Most enemies hit you, and some add a condition to the hit. This plan gives them more to do, and makes what they do easier to see. Every enemy, move and number here is an [Example].

## The problem

**Enemies rarely make you change your mind.** You check how much damage is coming and when, and then you block it or break it. Only a few enemies spend a turn on anything else. Only the Stalker looks at what you’ve done before it chooses.

**Some abilities never happen.** They’re just true. A Skeleton Warrior used to protect everyone behind it from the start of the fight, and still attacked every turn. You never saw it decide to.

## What makes a good ability

1. **It’s a move.** It hangs above the enemy, so you can see it coming.
2. **It costs a turn.** An enemy that’s protecting or shouting isn’t attacking.
3. **You can answer it in 2 ways.** [Example] Break it, move your target, or wait until it ends.
4. **It asks a new question.** If the answer is always “block more”, it’s only another attack.
5. **You can tell what it was with the sound off.** Each kind of ability has its own movement and effect.

An enemy needs 1 signature move. A group is interesting when its signature moves work together.

## The abilities

### Better versions of what’s there

| Now | Change | What you ask yourself |
|---|---|---|
| Protection that’s always on | **Taunt.** In the game. The enemy yells, and guards whoever’s worth the most for a time. | Do I wait, hit someone else or stop the guard? |
| A buff for everyone else that lasts until the enemy dies | **Rally.** The buff goes to one enemy, and you can see which. | Do I stop the one shouting, or the one it’s shouting at? |
| Calling for help every few turns | **Call.** Help comes to a rank that’s marked first. A Totem or another enemy can fill it. | Can I take that place before they do? |
| Slipping to the back after a hit | **Hit and run.** It leaves something behind in the rank it was in. | Do I follow it, or deal with what it left? |

### New ones

| Ability | What happens | What you ask yourself |
|---|---|---|
| **Swap in** | A strong enemy at the back changes places with a weak one at the front. | Is my best card about to miss its range? |
| **Brace** | It’s ready for the next hit. A big hit is wasted, and a small one uses it up. | What’s my smallest attack? |
| **Punish** | It watches for one thing this turn, such as a third attack, and hits back if you do it. | Is one more card worth it? |
| **Drain** | It takes from another enemy to make itself stronger. | Do I finish the weak one first, so there’s nothing to take? |
| **Mark** | It marks you now, and everyone who hits you later does more. | Do I clear the mark, or break the hits? |
| **Last stand** | It changes its plan when it’s nearly dead. | Can I finish it this turn? If not, should I leave it alone? |

## What the rules need

Each of these is general, so any enemy can use it from Lua.

- **An enemy can give itself an aura.** At the moment it can only give one to you or to the others. Brace and Last stand need this.
- **A move can be aimed at one other enemy.** Guarding picks whoever has the most [worth](../sim/guarding.go). Rally, Swap in and Drain can use the same choice.
- **An enemy can react to your cards.** Punish needs this.

## What you’ll see and hear

[Visual effects](look/building.md#add-a-visual-effect) are separate from the rules, so changing one never breaks a saved run.

| Kind of ability | Movement | Effect |
|---|---|---|
| Taunt, rally, call | Throws its head back and yells | Rings of sound, and a shout |
| Protect, brace | Holds its guard until it ends | A flash along the shield |
| A blade | Swings through | A slash that follows the swing |
| Lightning | A blow lands | A bolt from the enemy you hit to each enemy it jumps to |

**A taunting enemy yells once, and then keeps its guard up.** Little shields circle whoever it’s guarding, and a link shows who the guard comes from.

## The order

1. **Effects.** Slashes, rings, bolts and sparks are in the game. Chain Lightning, a Drummer, a Brood Rat and enemies with blades use them.
2. **Taunt.** It’s in the game. Play it before going further.
3. **Improve what’s there.** Rally and Call, because the enemies already exist.
4. **New abilities.** Add 1 at a time, each to an enemy that needs something to do.

## To settle [Open]

- **How many signature moves can one fight have** before it’s too much to read?
- **Do enemies get easier if they attack less?** Only playing will tell.
