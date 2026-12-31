# Sound and music

Players should be able to hear whether they blocked a hit, dodged it or took damage. Show each outcome on screen too, so the game works with the sound off. The rest of this page covers the mix and the tools.

## How should it feel?

Heavy, cold and wrong. The dungeon is too big, something in it is alive, and you can’t trust what you hear. Think of madness, the unknown and the dark.

- **Weight.** Use iron, bone, stone and wet things. Keep the pitch low. Push deep sounds until small speakers can play some of them.
- **Something else is here.** Put a second, inhuman voice under a human one. Add whispers with no words, slow breathing and chanting from below.
- **Nothing settles.** Use notes that rub against each other, instruments a little out of tune, and falls that never reach the bottom.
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

Use the same theme to connect the rooms. Give the player space to think between fights and a steady pulse in one. The boss’s music has seven beats in a bar, so it limps. Let the camp be the one warm place. Let the theme resolve only when the player escapes.

Keep the music going through short pauses and reward choices. When a tune returns, pick up where it left off. See [how the game chooses the music](../cmd/game/sound.go).

## Threat

Sound can help a player feel the cost of a [threat bargain](threat.md#the-sword-in-the-stone). The consequences still need to be clear on screen before the player accepts.

The music has four layers for this, in the order they should arrive: slow breathing, whispers and chanting, the sensation of falling, then your own heartbeat. The tune fades back as they rise. **The game doesn’t play them yet.** They were made for a meter from 0 to 100, so they need fitting to [steps of threat](threat.md#in-the-engine).

- **Match the screen.** The music follows the same threat the player can see. It never hints at anything they can’t.
- **Keep fights clear.** Lower the music under the layers so attacks still cut through.
- **Let camp help.** The layers are quieter there, but they don’t go away.
- **Keep the layers for threat.** Don’t put breathing or whispers in any tune.
- **Leave out a beat.** The game can’t keep two tunes exactly in time.

When each layer starts and how loud it gets are in [dread.lua](../assets/look/moves/dread.lua).

## Playing it

Turn the sound on or off in the menu. There’s no separate volume for music and effects yet. The terminal is silent, and so is a [scripted run](tech.md#scripted-play) unless you add `-audio`.

The [effects mixer](../cmd/game/effect_mixer.go) limits how many effects play at once and favours impacts and important results. The [playback rules](../cmd/game/effects.go) merge duplicates and rank what’s left. Music has its own players, for crossfades. The game plays only [some of the sounds](../cmd/game/sound.go) so far. The rest are there to use, including a voice for each enemy.

When you upgrade the audio engine, check that a whole device request fits in the [player buffer](../cmd/game/speaker.go). A short pull inserts silence even when the source WAV and the mix are clean.

## Change a sound

The lantern uses [Warm Flare](../tools/compose/recordings/lantern.wav), a 275 ms recording made with Sound and mixed for quick hovers. Run `mise run sound -- -only lantern` from the project root to copy the 44.1 kHz stereo WAV unchanged and clear the two retired takes. Keep this master outside the generated asset folder so a clean build can always restore it.

1. Edit the [effect](../tools/compose/effects.go), [voice](../tools/compose/voices.go) or [music](../tools/compose/tunes.go) in the composer. What the effects are made of is in [matter.go](../tools/compose/matter.go). The frightening parts that they share with the music are in [dread.go](../tools/compose/dread.go).
2. Run `mise run sound -- -only hit` to rebuild names containing `hit`. Run `mise run sound` for all [audio files](../assets/sound/). Building the music requires ffmpeg.
3. Check for old files after renaming a sound or reducing the number of variations. Apart from the retired lantern takes, the composer leaves them in place and the game can still play them.
4. Run `mise run check`. The [composer tests](../tools/compose/compose_test.go) check pitch and loops. Listen in a fight to judge whether the player can tell them apart.

When listening, can players tell that the danger has risen? Can they still hear a move break over the music?
