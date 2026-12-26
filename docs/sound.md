# Sound and music [Direction]

Players should be able to hear whether they blocked a hit, dodged it or took damage. Show each outcome on screen too, so the game works with the sound off.

## What should stand out?

Keep common sounds quiet. Picking up a card happens often. Breaking an enemy’s move deserves a clear snap that cuts through the music.

Use sounds that suit the scene. Cards rustle, wooden buttons click and metal strikes stone. Start each sound when the action happens, even when the player changes the speed.

## Music

Use the same theme to connect the rooms. Give the player space to think on the stair, a steady pulse in a fight and a heavier sound when the Keeper arrives. Let the theme resolve when the player escapes.

Keep the music going through short pauses and reward choices. When a tune returns, pick up where it left off. See [how the game chooses the music](../cmd/game/hearing.go).

## Playing it

Adjust sound effects and music separately in Settings. Use `mise run game -- -mute` to play without opening an audio device. The terminal is silent.

## Change a sound

1. Edit the [effect](../cmd/compose/effects.go), [voice](../cmd/compose/voices.go) or [music](../cmd/compose/tunes.go) in the composer.
2. Run `mise run sound -- -only hit` to rebuild names containing `hit`. Run `mise run sound` for all [audio files](../assets/sound/). Building the music requires ffmpeg.
3. Check for old files after renaming a sound or reducing the number of variations. The composer leaves them in place and the game can still play them.
4. Run `mise run check`. The [composer tests](../cmd/compose/compose_test.go) check pitch and loops. The [game tests](../cmd/game/hearing_test.go) check which sounds play. Listen in a fight to judge whether the player can tell them apart.

[Open] Would a change in music help players notice rising threat? Can they recognize each Keeper by sound?
