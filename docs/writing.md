# Writing for players

*Part of the [Knifedrop design](../DESIGN.md). How to write anything a player can read, in the game or the terminal.*

**Game text follows the plain language standard, ISO 24495-1:2023.** It says that readers should get what they need, find it easily, understand it, and be able to use it. For us, a player should know what will happen before they choose.

## The rules

1. **Say what happens, and to whom.** Write "Stun the target", and not "Stun".
2. **Put the condition first if it decides whether to read on.** Write "When you break an attack, recover 4 exertion".
3. **Use one word for one thing.** [The list](#one-word-for-one-thing) says which.
4. **Use everyday words.** If a word only makes sense to someone who knows the code or the design documents, find another.
5. **Keep sentences short.** Aim for 15 words, and never go over 25. Give each idea its own sentence.
6. **Talk to the player as "you".** Say who does each thing, instead of "is done".
7. **Write numbers as digits.** Write "3 cards", and "1 to 3" instead of "1–3".
8. **Don't make symbols, capitals, or short forms carry the meaning.** Write "experience" and "health", and not "XP" and "HP". Don't join facts with "/" or "·".
9. **When something isn't allowed, say why,** and what to do instead if there's something.

**Names can have character.** Cards, talents, and monsters are called what suits them. The words that explain them are plain.

## One word for one thing

| Write | For | Not |
|---|---|---|
| exertion | What cards cost, and what's on the bar | pips, breath |
| recover exertion | Getting some back | lower your exertion, catch your breath |
| exertion you have used | How full the bar is | full pips |
| locked exertion | What you can't use after you overexert | locked pips |
| hit | Each time something does damage directly | blow |
| break a move | Doing enough damage with hits to stop what an enemy is preparing | |
| route | The cards you pick to walk past on the stair | line |
| rank | A place in the line of enemies | spot, position |
| defeat | What you do to an enemy | beat, kill |
| negative card | A card that you have to clear, such as Daze | a card that gets in your way |
| off balance | An enemy whose move you've just broken | reeling |
| place, placed | Putting a Totem, Lightning, or trap in a rank | put in the line, set |
| at the end of your turn | When your turn ends | turn end |

The design documents and the code can still say "pip" for one step of the exertion bar.

## Checking it

[Plain language checks](../sim/plain_test.go) inspect evaluated Lua captions, descriptions, conditions and move text. They catch sentence length and unambiguous vocabulary problems. Review context-sensitive words such as “line” and “set” yourself.
