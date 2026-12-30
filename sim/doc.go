// Package sim holds all the rules of Knifedrop. It knows nothing about screens
// or input: a client sends commands, and gets back events that say what happened.
//
// docs/combat.md explains the rules, and links to a scenario for each.
//
// # Finding your way around
//
// The first word of a file's name says what it's about:
//
//	run_      a whole run: commands, saves and cheats
//	dungeon_  what's between fights: the stacks, who you meet, and what you're offered
//	fight_    one fight: ranks, damage, history and forecasts
//	enemy_    what enemies are, and what they do on their turn
//	person_   you: what lasts from one fight to the next
//	card_     cards, equipment, classes and fragments, and playing them
//	dice_     rolling dice, building them, and paying with them
//	deed_     one thing that can happen, such as damage(4)
//	aura_     what someone can have, and how it reacts or changes a number
//	text_     how all of it is said, in words and in signs
//	lua_      reading content files, and running their scripts
//
// # How a run goes
//
// [Compile] turns Lua files into a [Catalog], which never changes. [Catalog.NewRun] starts a [Run]
// from one. The same seed, setup and commands always give the same run.
//
// [Run.Apply] checks a [Command]. If it isn't allowed, nothing changes. Otherwise it happens, in the
// fight or between fights, and everything that comes of it settles before Apply returns. That can end
// a fight or start one. Between fights, [Run.Fight] is the last one, or a stand-in before the first.
//
// # Who owns what
//
//   - A [Catalog] owns its definitions. Runs share it, and only read it.
//   - A [Person] belongs to the run, and each [Fight] shares it. So health, threat and gear are always the same in both.
//   - A forecast plays on a copy of the fight that can't see the draw order or the next roll.
//   - An [Event] keeps its own copy of what it's about, so a client can hold on to it.
package sim
