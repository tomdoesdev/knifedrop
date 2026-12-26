# Sound

*How the real game sounds, and how it's made. Part of the [design index](../DESIGN.md), which explains the status tags.*

**Every sound and all of the music is made by a program in this project,** from nothing but sums. `mise run sound` makes all of it again in a few seconds. It fills `assets/sound`, and the game plays whatever's there.

## What it's for [Direction]

1. **You should be able to hear what happened.** Blocking a hit, dodging it, and taking it are three different sounds.
2. **Breaking an attack is the best sound in the game.** It snaps, something heavy goes, and the pieces fall on the stone. The music gets out of its way.
3. **It's made of what the game's made of.** Cards are paper, buttons are wood, knives are metal, and everything's in a stone hall.
4. **The quietest things are what you do most.** Picking up a card should never get annoying.

## The music [Direction]

**It's all one tune.** It climbs d, f, a, and then it's a long way down from the d above. Each place plays it differently:

| Tune | When | What it's like |
|---|---|---|
| `title` | Before a run | A slow waltz, on a lute |
| `stair` | Choosing your way, and setting out the line | Mostly wind and drips, with pieces of the tune. You'll hear it for longest, so it leaves you room to think |
| `fight` | Fights, and walking between them | Low strings that never stop running |
| `keeper` | [The Keeper](threat.md) | Slower and much heavier. Its second note is too close to its first |
| `camp` | At a camp | The same tune in a major key, by a fire |
| `escaped` | Getting out | The only time you hear the tune finish. Once |
| `died` | Not getting out | It falls the rest of the way. Once |

- **Walking and choosing a card keep whatever's playing,** so it doesn't change every few seconds.
- **A tune carries on from where it stopped,** so you don't hear the same few bars at the start of every fight.

## Where it all is

| What | Where |
|---|---|
| The sounds themselves | `assets/sound/` |
| What makes them | `cmd/compose/`: effects in `effects.go`, monsters in `voices.go`, and music in `tunes.go` |
| Which sound goes with what | `cmd/game/hearing.go` |
| Playing them | `cmd/game/speaker.go` |

### Where the files go

```text
assets/sound/
  hit.wav  hit-2.wav       an effect. The numbered ones are more takes of it, and the game goes round them
  cards/lightning.wav      a card's own sound, by its id
  auras/burning.wav        somebody getting an aura, by its id
  types/fire.wav           being hurt by an aura, by the type of damage
  people/skeleton.wav      somebody being beaten, by their id
  music/fight.mp3          a tune
  music/loops.json         how long each is before it goes round, in samples
```

**Nothing needs a sound of its own.** Without one:

- a card uses the sound of how you move for it, such as a punch
- an aura sounds good or bad, by whether it's good for you
- damage sounds like a hit

Monsters are the exception. A test checks that everyone you can beat has a voice.

## Changing it

- **To change one,** find it in `cmd/compose/`, and run `mise run sound -- -only hit`. That matches any part of a name, so `-only music/` is all of the music.
- **It never deletes anything.** If you rename a sound, or make fewer takes of it, delete the old files yourself, or the game will still play them.
- **To use one of your own,** put it in the folder with the same name, and take its recipe out of `cmd/compose/`, or `mise run sound` will replace it. Effects are WAV files, with 44,100 samples a second.
- **A tune of your own that goes round** needs its first second again at the end, and its length without that in `loops.json`. `cmd/compose` writes both.
- **Making the music needs ffmpeg,** to squash it. Playing the game doesn't.
- **How loud something is** is in decibels, next to its name. It's worked out from how loud it seems, and not its highest peak. So two sounds with the same number should seem as loud as each other.

**Tests check** that every instrument's in tune, nothing clicks or crackles, every tune joins up when it goes round, and everything the game asks for exists. **They can't tell you if it sounds good.** Only listening can.

## Playing it

- **What you hear and what you see start at the same moment,** at any fight speed. If a sound has to wait for something to land, that's in `cmd/game/events.go`, next to the picture.
- **Skipping only plays the last few,** because it does everything that's left at once.
- **Sound and Music are in the settings,** and each can be off.
- **`-mute` never opens the speakers,** for a computer that hasn't got any. Scripts and measuring are always silent.
- **It's only in the real game.** Everything you can hear, you can also see, so the terminal isn't missing anything.

## Open questions

- **Does it sound good?** Nobody's listened to much of it yet. *Suggestion: play a few fights, and start with whatever annoys you first.*
- **Should threat change the music?** The fight could get another layer at each level. *Suggestion: yes, but once the tunes themselves are settled.*
- **Should each Keeper have a tune?** They share one now. *Suggestion: yes, because you meet them once and remember it.*
