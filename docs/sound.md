# Sound and music [Direction]

Players should be able to hear whether they blocked a hit, dodged it or took damage. Show each outcome on screen too, so the game works with the sound off.

## How should it feel?

Heavy, cold and wrong. The dungeon is too big, something in it is alive, and you can’t trust what you hear. Think of madness, the unknown and the dark.

- **Weight.** Use iron, bone, stone and wet things. Keep the pitch low. Push deep sounds until small speakers can play some of them.
- **Something else is here.** Put a second, inhuman voice under a human one. Add whispers with no words, slow breathing and chanting from below.
- **Nothing settles.** The tune climbs d, f, a, then slips to a flat. Use notes that rub against each other, instruments a little out of tune, and falls that never reach the bottom.
- **Leave space.** Constant noise stops being frightening. Go quiet before something heavy.

Good news can sound hollow, but never sour. Keep the sour notes for harm, so that players can tell the two apart.

## What should stand out?

Keep common sounds quiet. Picking up a card happens often. Breaking an enemy’s move deserves a clear snap that cuts through the music.

Use sounds that suit the scene. Cards rustle like old skin, buttons click like bone and iron strikes stone. Start each sound when the action happens, even when the player changes the speed.

Build an effect from layers that make the action clear. Leave room for sounds you hear often. On character select, the lantern catches with a single quiet rush of flame. Choosing someone whose lamp is already lit plays just the button press.

- **Make it from a material.** [Iron, bone, fire and wet things](../tools/compose/matter.go) sound a little different every time. A few pure notes sound like a bell, however low they are.
- **Put it somewhere.** Each effect has a place, from `near` to `abyss`. The further in it is, the more echo it has.
- **Keep block and hurt apart.** A block is all iron. Being hurt is bone and flesh.

## Music

Use the same theme to connect the rooms. Give the player space to think between fights and a steady pulse in one. The Keeper’s music has seven beats in a bar, so it limps. Let the camp be the one warm place. Let the theme resolve only when the player escapes.

Keep the music going through short pauses and reward choices. When a tune returns, pick up where it left off. See [how the game chooses the music](../cmd/game/hearing.go).

## Threat

The Keeper wakes up as [threat](threat.md) rises. Layers go over the tune that’s playing: breathing, then whispers and chanting, then a fall that never ends, then your own heartbeat. Every point of threat makes something louder, and the tune sinks to make room.

- **Match the eye.** The music uses the same threat number as the eye at the top of the screen. It never hints at anything the player can’t see.
- **Keep fights clear.** The layers replace the tune instead of adding to it, so a fight stays about as loud as before.
- **Let camp help.** The layers are quieter there, but they don’t go away.
- **Keep the layers for threat.** Don’t put breathing or whispers in any tune.
- **Leave out a beat.** The game can’t keep two tunes exactly in time.

Change when each layer starts and how loud it gets in [dread.lua](../assets/look/moves/dread.lua). Set threat in the test menu to hear it.

## Playing it

Adjust sound effects and music separately in Settings. Changing the effects level takes about 5 ms and includes sounds already playing. Muting clears those sounds once they fade out. Use `mise run game -- -mute` to play without opening an audio device. The terminal is silent.

The [effects mixer](../cmd/game/effect_mixer.go) limits how many effects play at once and favours impacts and important results. The [playback rules](../cmd/game/effects.go) merge duplicates and rank what’s left. Music has its own players, for crossfades and for layering threat.

When you upgrade the audio engine, check that a whole device request fits in the [player buffer](../cmd/game/speaker.go). A short pull inserts silence even when the source WAV and the mix are clean. The [device-free tests](../cmd/game/effects_test.go) check the refill pattern.

## Change a sound

The lantern uses [Warm Flare](../tools/compose/recordings/lantern.wav), a 275 ms recording made with Sound and mixed for quick hovers. Run `mise run sound -- -only lantern` from the project root to copy the 44.1 kHz stereo WAV unchanged and clear the two retired takes. Keep this master outside the generated asset folder so a clean build can always restore it.

1. Edit the [effect](../tools/compose/effects.go), [voice](../tools/compose/voices.go) or [music](../tools/compose/tunes.go) in the composer. What the effects are made of is in [matter.go](../tools/compose/matter.go). The frightening parts that they share with the music are in [dread.go](../tools/compose/dread.go).
2. Run `mise run sound -- -only hit` to rebuild names containing `hit`. Run `mise run sound` for all [audio files](../assets/sound/). Building the music requires ffmpeg.
3. Check for old files after renaming a sound or reducing the number of variations. Apart from the retired lantern takes, the composer leaves them in place and the game can still play them.
4. Run `mise run check`. The [composer tests](../tools/compose/compose_test.go) check pitch and loops. The [game tests](../cmd/game/hearing_test.go) check which sounds play. Listen in a fight to judge whether the player can tell them apart.

[Open] Does the music help players notice rising threat? Can they recognize each Keeper by sound?
