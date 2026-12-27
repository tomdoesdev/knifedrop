package sim

import (
	"io/fs"
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

const (
	hurts    = `aura { id = "a", name = "A", text = "?", on_turn = { hurt(n) } } `
	helpless = `effect { id = "helpless", name = "Helpless", text = "?", before_act = { stop() } } `
	stunned  = `aura { id = "a", name = "A", effects = { helpless = true } } `
)

// taught puts a card called x in your deck.
const taught = `talent { id = "bare_hands", name = "B", cards = { "x" } } `

// aTree is the least an adventurer could start with.
const aTree = `card { id = "t", name = "T", cost = 1, on_use = { damage(1) } } talent { id = "t", name = "T", cards = { "t" } } tree { id = "t", name = "T", text = "?", keystones = { "t" } } `

func TestContentMistakes(t *testing.T) {
	card := func(fields string) string { return taught + "\ncard { id = \"x\", name = \"X\", " + fields + " }" }
	item := func(fields string) string {
		return "\n" + `aura { id = "w", name = "W", text = "?", on_turn = { heal(1) } }` + "\nitem { cost = 1, charges = 1, auras = { \"w\" }, id = \"x\", name = \"X\", " + fields + " }"
	}
	worn := func(fields string) string {
		return "\nitem { cost = 1, id = \"x\", name = \"X\", " + fields + " }"
	}
	enemy := func(fields string) string { return "\nenemy { id = \"x\", name = \"X\", health = 5, " + fields + " }" }
	row := func(fields string) string { return "delve_card { id = \"x\", name = \"X\", " + fields + " }" }
	terrain := func(fields string) string { return hurts + row(`kind = "terrain", on_fight = { apply("a") }, `+fields) }
	who := func(fields string) string {
		return aTree + `adventurer { id = "x", name = "X", tree = "t", recovery = 1, passive = "?", ` + fields + ` }`
	}
	tree := func(fields string) string {
		return card(`cost = 1, on_use = { damage(1) }`) + ` talent { id = "a", name = "A", cards = { "x" } } talent { id = "b", name = "B", cards = { "x" } }
			tree { id = "t", name = "T", text = "?", ` + fields + ` }`
	}
	// keystone is one that leads to a, b, c, and d, unless you change how.
	keystone := func(fields string) string {
		text := card(`cost = 1, on_use = { damage(1) }`) + ` tree { id = "t", name = "T", text = "?", keystones = { "k" } } talent { id = "k", name = "K", cards = { "x" }, ` + fields + ` }`
		for _, id := range []string{"a", "b", "c", "d"} {
			text += ` talent { id = "` + id + `", name = "?", cards = { "x" } }`
		}
		return text
	}
	// Use a complete path so the loader can check the first major's deck changes.
	major := func(fields string) string {
		path := keystone(`majors = { "a" }, paths = { a = { "b", "d" }, b = { "c" }, d = { "c" } }`)
		return strings.Replace(path, `id = "a", name = "?", cards = { "x" }`, `id = "a", name = "?", `+fields, 1)
	}
	for _, test := range []struct{ name, text, want string }{
		{"a trade that also adds a card", major(`replace_with = "x", cards = { "x" }`), "cannot accompany other deck changes"},
		{"a trade for a missing card", major(`replace_with = "missing"`), `there's no card called "missing" that could be yours`},
		{"a major removing another tree's card", major(`loses = { "rock" }`), `"k" does not teach "rock" for "a"`},
		{"a tree with a missing talent", tree(`keystones = { "a", "z" }`), `tree "t": there's no talent called "z"`},
		{"a talent in two places", tree(`keystones = { "a", "b" }, minors = { "a" }`), `"a" is somewhere else already`},
		{"a talent everyone has, in a tree", tree(`keystones = { "a", "b", "bare_hands" }`), `everyone starts with "bare_hands"`},
		{"a talent in no tree", tree(`keystones = { "a" }`), `talent "b": it isn't in a tree`},
		{"a major that leads nowhere", keystone(`majors = { "a", "b" }, paths = { a = { "c" } }`), `tree "t": "k": "b" has to lead somewhere`},
		{"a major that comes up twice", keystone(`majors = { "a" }, paths = { a = { "b" }, b = { "a" } }`), `"a" comes up twice on the same path`},
		{"a major that nothing leads to", keystone(`majors = { "a" }, paths = { a = { "b" }, b = { "c" }, d = { "c" } }`), `nothing leads to "d"`},
		{"paths without names", keystone(`paths = { { "a" } }`), "paths should be lists, each with a name"},
		{"swapping a card nobody has", keystone(`swaps = { rock = "x" }, majors = { "a" }, paths = { a = { "b", "d" }, b = { "c" }, d = { "c" } }`), `nobody starts with a card called "rock"`},
		{"losing a card nobody has", keystone(`loses = { "rock" }, majors = { "a" }, paths = { a = { "b", "d" }, b = { "c" }, d = { "c" } }`), `nobody starts with a card called "rock"`},
		{"a minor that loses cards", tree(`keystones = { "a" }, minors = { "b", "c" }`) + ` talent { id = "c", name = "C", cards = { "x" }, loses = { "punch" } }`, `"c" isn't a keystone`},
		{"handing you a card nobody could keep", `effect { id = "e", name = "E", text = "?", on_kill = { add_to_hand("rock") } }`, `there's no card called "rock" that could be yours`},
		{"swapping for nothing", keystone(`swaps = { x = 1 }`), "swaps should be names that each stand for another"},
		{"a minor with majors", tree(`keystones = { "a" }, minors = { "b", "c" }`) + ` talent { id = "c", name = "C", cards = { "x" }, majors = { "a" } }`, `"c" isn't a keystone`},
		{"hitting them half a time", card(`cost = 1, on_use = { damage(1, 0.5) }`), "damage needs how many times: a whole number"},
		{"dodging while you hit", card(`cost = 1, on_use = { damage(1), step_past() }`), "can't be part of an attack"},
		{"a talent with a missing card", taught, `test.lua:1: talent "bare_hands": there's no card called "x" that could be yours`},
		{"equipment that does nothing while you wear it", "\nitem { id = \"x\", name = \"X\", cost = 1, charges = 1, on_use = { block(5) } }", "needs auras"},
		{"missing equipment grant", item(`on_use = { add_to_hand("missing") }`), `there's no card called "missing"`},
		{"wearing a missing aura", worn(`auras = { "rock" }`), `item "x": there's no aura called "rock"`},
		{"wearing something that runs out", hurts + `aura { id = "short", name = "S", text = "?", lasts = 2, on_turn = { hurt(1) } }` + worn(`auras = { "short" }`), "short ends by itself"},
		{"charges with nothing to spend them on", hurts + worn(`charges = 1, auras = { "a" }`), "needs both charges and on_use"},
		{"a card using itself up", card(`cost = 1, on_play = { use_up() }, on_use = { heal(1) }`), "use_up is only for an aura"},
		{"a keyword that isn't one", card(`cost = 1, keywords = { "sticky" }, on_use = { heal(1) }`), `there's no keyword called "sticky"`},
		{"keywords that can't go together", card(`cost = 1, keywords = { "retain", "ethereal" }, on_use = { heal(1) }`), "can't have both retain and ethereal"},
		{"a card you can't play that does nothing", card(`keywords = { "unplayable" }, text = "?"`), "can't be played, so it needs on_wait"},
		{"giving a keyword that isn't one", `effect { id = "e", name = "E", text = "?", give_keywords = { sticky = "all" } }`, `there's no keyword called "sticky"`},
		{"giving a keyword to nothing", `effect { id = "e", name = "E", text = "?", give_keywords = { retain = "blocks" } }`, `there's no card or sort of card called "blocks"`},
		{"a question that's only asked once", `effect { id = "e", name = "E", text = "?", once_a_turn = true, before_cost = function() return 1 end }`, "once_a_turn is for something it does at a moment, or before_blow"},
		{"a passive that says it twice", who(`passive = "?", slots = 1, ability = { name = "A", on_use = { recover(1) } }, effects = { e = 1 }`) + ` effect { id = "e", name = "E", text = "?", on_turn = { heal(1) } }`, "written from the effects"},
		{"a condition for nothing", `effect { id = "e", name = "E", text = "?", adds = "damage_dealt", only_if = function() return true end }`, "only_if is for something it does at a moment"},
		{"a talent with an item", taught + item(`on_use = { heal(1) }`), `there's no card called "x" that could be yours`},
		{"a talent that does nothing", `talent { id = "a", name = "A" }`, "needs cards or effects"},
		{"a talent with an aura's name", hurts + helpless + `talent { id = "a", name = "A", effects = { helpless = true } }`, "already an aura with this ID"},
		{"two of a talent", taught + taught, "there are two of these"},
		{"an adventurer with no such tree", strings.Replace(who(`slots = 1, ability = { name = "A", on_use = { recover(1) } }`), `tree = "t"`, `tree = "oak"`, 1), `no tree called "oak"`},
		{"coming after a missing effect", `effect { id = "e", name = "E", text = "?", marker = true, after = { "rock" } }`, `test.lua:1: effect "e": after: there's no effect called "rock"`},
		{"company that doesn't exist", row(`kind = "treasure", items = { 1, 1, 1 }`) + ` delve_pair { id = "p", name = "P", cards = { "x", "rock" }, on = "x", gives = { apply("a") } } ` + hurts, `delve_pair "p": there's no delve card called "rock"`},
		{"coming after itself", `effect { id = "e", name = "E", text = "?", marker = true, after = { "f" } } effect { id = "f", name = "F", text = "?", marker = true, after = { "e" } }`, "it ends up waiting for itself"},
		{"spelling", card(`cots = 1, on_use = { damage(1) }`), `test.lua:2: card "x": cots isn't something this can have`},
		{"broken Lua", "card {", "test.lua"},
		{"no id", `card { name = "X", cost = 1, on_use = { damage(1) } }`, "needs id"},
		{"no name", `card { id = "x", cost = 1, on_use = { damage(1) } }`, "needs name"},
		{"no cost", card(`on_use = { damage(6) }`), "needs cost"},
		{"words for a number", card(`cost = 1, on_use = { damage("6") }`), "test.lua:2: damage needs damage: a whole number, 1 or more"},
		{"part of a number", card(`cost = 1, on_use = { damage(1.5) }`), "damage needs damage: a whole number"},
		{"less than nothing", card(`cost = 1, on_use = { damage(-1) }`), "damage needs damage: a whole number, 1 or more"},
		{"spelling something it does", card(`cost = 1, on_use = { damge(6) }`), `there's nothing called "damge"`},
		{"no effect", card(`cost = 1`), "does nothing"},
		{"doing nothing in particular", card(`cost = 1, on_use = {}`), "on_use is empty"},
		{"doing something without a list", card(`cost = 1, on_use = damage(1)`), "on_use should be a table"},
		{"doing something that isn't a deed", card(`cost = 1, on_use = { damage }`), "on_use should be a list of things to do"},
		{"ranks the wrong way around", card(`cost = 1, on_use = { damage_ranks(3, 1, 2) }`), "the first rank before the last one"},
		{"a rank that isn't there", card(`cost = 1, on_use = { apply_ranks(1, 7, "burning") }`), "the last rank, from 1 to 6"},
		{"being given too much", card(`cost = 1, on_use = { damage(1, 2, "fire", 3) }`), "damage was given too much"},
		{"damage nobody has heard of", card(`cost = 1, on_use = { damage(1, "sonic") }`), `there's no damage called "sonic"`},
		{"a card with an effect's strength", card(`cost = 1, on_use = { damage(n) }`), "damage can't use n, because that's for effects"},
		{"an aura that ends your turn", `aura { id = "b", name = "B", text = "?", on_hurt = { end_turn() } }`, "end_turn is only for something you use"},
		{"a card that does what an aura does", card(`cost = 1, on_use = { mend(1) }`), "mend can't be used here"},
		{"a range with nobody in it", card(`cost = 1, on_use = { block(1) }, range = { 1, 2 }, in_range = { heal(1) }`), "range needs something to aim at"},
		{"a range that does nothing", card(`cost = 1, on_use = { damage(1) }, range = { 1, 2 }`), "needs in_range"},
		{"something extra with no range", card(`cost = 1, on_use = { damage(1) }, in_range = { heal(1) }`), "needs range"},
		{"a range past the last rank", card(`cost = 1, on_use = { damage(1) }, range = { 5, 7 }, in_range = { heal(1) }`), "range should be the first and last rank"},
		{"a range that's backwards", card(`cost = 1, on_use = { damage(1) }, range = { 3, 2 }, in_range = { heal(1) }`), "range should be the first and last rank"},
		{"an enemy with a missing aura", enemy(`auras = { "rock" }, plan = { { damage = 1 } }`), `there's no aura called "rock"`},
		{"text that could be wrong", card(`cost = 1, on_use = { damage(6) }, text = "7 damage"`), "doesn't need text"},
		{"a script without text", card(`cost = 1, on_use = function() end`), "needs text"},
		{"negative without text", card(`clear = { cards = 1 }`), "needs text"},
		{"playing a negative card", card(`clear = { cards = 1 }, text = "bad", on_use = { damage(1) }`), "on_use isn't something"},
		{"clearing for free", card(`clear = {}, text = "bad"`), "clear needs one of cards or attacks"},
		{"two ways to clear", card(`clear = { cards = 1, attacks = 1 }, text = "bad"`), "clear needs one of cards or attacks"},
		{"spelling in clear", card(`clear = { card = 1 }, text = "bad"`), "card isn't something this can have"},
		{"in your way but playable", card(`clear = { cards = 1 }, text = "bad", on_use = { damage(1) }`), "on_use isn't something"},
		{"using up a card you haven't played", card(`text = "bad", on_wait = { use_up() }`), "use_up is only for an aura"},
		{"outlasting nothing", hurts + `aura { id = "b", name = "B", ends = "dawn", text = "?", on_turn = { hurt(n) } }`, "ends should be"},
		{"outlasting a fight for a turn", `aura { id = "b", name = "B", ends = "rest", lasts = 1, text = "?", on_turn = { hurt(n) } }`, "can't also use lasts"},
		{"reacting outside a fight", `aura { id = "b", name = "B", ends = "rest", text = "?", after_removed = { hurt(n) } }`, "can end outside a fight"},
		{"two of a card", card(`cost = 1, on_use = { damage(1) }`) + item(`on_use = { heal(1) }`), "there are two of these"},
		{"a card nobody teaches", `card { id = "x", name = "X", cost = 1, on_use = { damage(1) } }`, "no talent gives it to you"},
		{"a missing variable", card(`cost = 1, on_use = { damage(lots) }`), `there's nothing called "lots"`},
		{"a global", "lots = 1", `"lots" needs to be local`},
		{"files", `io.open("x")`, `there's nothing called "io"`},
		{"random numbers", `math.random()`, `math has nothing called "random" here`},
		{"an enemy with no plan", enemy(``), "needs plan"},
		{"a step that does nothing", enemy(`plan = { { damage = 1 }, { front = true } }`), "enemy \"x\", step 2: needs either damage or prepare"},
		{"a step from both ends", enemy(`plan = { { damage = 1, front = true, back = true } }`), "can't need both front and back"},
		{"a slow step you can't break", enemy(`plan = { { damage = 1, turns = 2, winds_up = "waits" } }`), "breaks"},
		{"a step that takes too long", enemy(`plan = { { damage = 1, turns = 5, breaks = 1, winds_up = "waits" } }`), "turns can't be more than 4"},
		{"breaking a quick step", enemy(`plan = { { damage = 1, breaks = 1 } }`), "so they need turns"},
		{"breaking it by killing it", enemy(`plan = { { damage = 1, turns = 2, breaks = 999, winds_up = "waits" } }`), "it would be dead before you broke it"},
		{"a step that does both", enemy(`plan = { { damage = 1, prepare = "waits" } }`), "needs either damage or prepare"},
		{"a harmless daze", enemy(`plan = { { prepare = "waits", on_hurting = { add_card("x") } } }`), "on_hurting needs damage"},
		{"giving you a missing card", enemy(`plan = { { damage = 1 }, { damage = 1, on_hurting = { add_card("rock") } } }`), `enemy "x", step 2: there's no negative card called "rock"`},
		{"giving you a useful card", item(`on_use = { heal(1) }`) + ` enemy { id = "y", name = "Y", health = 1, plan = { { damage = 1, on_hurting = { add_card("x") } } } }`, `no negative card called "x"`},
		{"a move's script without text", enemy(`plan = { { damage = 1, on_land = function() end } }`), "step 1: needs text"},
		{"a move's text without a script", enemy(`plan = { { damage = 1, text = "?" } }`), "doesn't need text"},
		{"a move its plan can't say", enemy(`plan = { { damage = 1, on_hurting = { block(1) } } }`), "step 1: on_hurting: block can't be used here"},
		{"a move that depends on nothing", enemy(`plan = { { prepare = "waits", on_land = { mend(size) } } }`), "mend can't use size"},
		{"a move with a strength", enemy(`plan = { { damage = 1, on_hurting = { mend(n) } } }`), "mend can't use n, because only an effect has a strength"},
		{"a move giving as much as gets through", hurts + enemy(`plan = { { damage = 1, on_hurting = { gain("a", size) } } }`), "gain can't be used here"},
		{"a move using itself up", enemy(`plan = { { damage = 1, on_land = { use_up() } } }`), "use_up is only for an aura"},
		{"summoning nobody", enemy(`plan = { { prepare = "calls", on_land = { summon("bat") } } }`), `enemy "x", step 1: there's no enemy called "bat"`},
		{"an effect that summons", `effect { id = "e", name = "E", text = "?", on_turn = { summon("bat") } }`, "summon is only for an enemy's move"},
		{"half a stack", `effect { id = "e", name = "E", text = "?", on_turn = { hurt(n * 0.5) } }`, "can only be multiplied by a whole number"},
		{"clearing that hits nobody", `card { id = "x", name = "X", text = "?", clear = { cards = 1 }, on_clear = { damage(1) } }`, "on_clear: damage needs an enemy"},
		{"a move that remembers", "local n = 0" + enemy(`plan = { { damage = 1 }, { damage = 1, text = "?", on_land = function() n = n + 1 end } }`), "can't change a variable"},
		{"spelling in a step", enemy(`plan = { { damage = 1, frnt = true } }`), "step 1: frnt isn't something this can have"},
		{"steps without tables", enemy(`plan = { 5 }`), "plan should be a list of tables"},
		{"choosing without names", enemy(`plan = { { damage = 1 } }, choose = function() end`), "needs a name, so choose can pick it"},
		{"two steps with one name", enemy(`plan = { { name = "a", damage = 1 }, { name = "a", damage = 2 } }`), `there are two steps called "a"`},
		{"choosing from a fixed start", enemy(`fixed_start = true, plan = { { name = "a", damage = 1 } }, choose = function() end`), "doesn't need fixed_start"},
		{"two of an enemy", enemy(`plan = { { damage = 1 } }`) + enemy(`plan = { { damage = 1 } }`), "there are two of these"},
		{"keeping up nothing real", "\n" + `effect { id = "e", name = "E", text = "?", keeps_up = "luck", how_much = function() return 1 end } aura { id = "w", name = "W", max_stacks = 1, effects = { e = 1 } }`, `there's no aura called "luck"`},
		{"keeping up something without saying how much", "\n" + `effect { id = "e", name = "E", text = "?", keeps_up = "w" }`, "keeps_up and how_much go together"},
		{"slots below none", who(`slots = -1, ability = { name = "A", on_use = { recover(1) } }`), `slots should be a whole number`},
		{"a useless ability", who(`slots = 1, ability = { name = "A" }`), `adventurer "x", ability: does nothing`},
		{"an ability you aim", who(`slots = 1, ability = { name = "A", on_use = { damage(1) } }`), "abilities can't be aimed"},
		{"an ability without a name", who(`slots = 1, ability = { on_use = { recover(1) } }`), "ability: needs name"},
		{"an aura with a missing card", `aura { id = "a", name = "A", ends = "run", text = "?", before_fight = { shuffle_in("rock") } }`, `aura "a": there's no card called "rock" that gets in your way`},
		{"an aura with a useful card", item(`on_use = { heal(1) }`) + ` aura { id = "a", name = "A", ends = "run", text = "?", before_fight = { shuffle_in("x") } }`, `no card called "x" that gets in your way`},
		{"an aura's card that never reaches your deck", `aura { id = "a", name = "A", lasts = 2, text = "?", before_fight = { shuffle_in("rock") } }`, "has to last for the whole fight"},
		{"more cards for more stacks", `aura { id = "a", name = "A", before_fight = { shuffle_in("rock", n) } }`, "shuffle_in can't use n"},
		{"an aura that does nothing", `aura { id = "a", name = "A", lasts = 2 }`, "does nothing"},
		{"two of an aura", hurts + hurts, "there are two of these"},
		{"a delve card of no kind", `delve_card { id = "a", name = "A", kind = "hat" }`, `there's no kind called "hat"`},
		{"a delve monster with nobody in it", `delve_card { id = "a", name = "A", kind = "monster" }`, "enemies is for a monster or a keeper"},
		{"a delve monster whose levels do nothing", `enemy { id = "e", name = "E", health = 1, plan = { { damage = 1 } } } delve_card { id = "a", name = "A", kind = "monster", enemies = { { "e", "e", "e", "e", "e" } } }`, "gains needs 2 lists"},
		{"a delve monster without enough of them", `enemy { id = "e", name = "E", health = 1, plan = { { damage = 1 } } } delve_card { id = "a", name = "A", kind = "monster", enemies = { { "e", "e" } } }`, "each list in enemies needs 5"},
		{"a delve card with two levels", `delve_card { id = "a", name = "A", kind = "event", on_reach = { hurt { 1, 2 } } }`, "hurt needs a number for each of 3 levels"},
		{"terrain with no effect", row(`kind = "terrain"`), "terrain needs on_fight"},
		{"hurting at no level", row(`kind = "event", on_reach = { hurt { 0, 0, 0 } }`), "hurt needs health, at some level"},
		{"a fight's deed in the board", row(`kind = "event", on_reach = { damage(1) }`), "on_reach: damage is only for fights"},
		{"the board's deed in a fight", card(`cost = 1, on_use = { clear_strain(1) }`), "on_use: clear_strain is only for the board"},
		{"a board card giving a missing aura", row(`kind = "event", on_reach = { gain("a") }`), `there's no aura called "a"`},
		{"neighbours that don't exist", hurts + row(`kind = "event", beside = { hat = { apply("a") } }`), `there's nothing called "hat" to be beside`},
		{"neighbours without lists", hurts + row(`kind = "event", beside = { apply("a") }`), "beside should be lists, each for a kind of card"},
		{"treasure that heals for its neighbours", row(`kind = "treasure", for_each_beside = { event = { heal(1) } }`), "for_each_beside.event: heal can't be used here"},
		{"becoming nothing", row(`kind = "event", becomes = "b"`), `there's no delve card called "b"`},
		{"a prize that never pays", row(`kind = "prize"`), "on_claim is for prizes, and they need it"},
		{"a prize that doesn't say what it is", row(`kind = "prize", on_claim = function(row, danger) row:find_items(danger) end`), "text is for prizes"},
		{"a hook that should be a function", row(`kind = "monster", appears = true`), "appears should be a function"},
		{"half a challenge", terrain(`challenge = { text = "?" }`), "needs kept"},
		{"a challenge on something else", row(`kind = "event", challenge = { text = "?", kept = function(fight) return true end, on_kept = { heal(1) }, on_broken = { hurt(1) } }`), "on_won and challenge are for terrain"},
		{"an aura that's gone before it's any use", hurts + row(`kind = "event", on_reach = { gain("a") }`), "a would be gone before the next fight"},
		{"a card that could suit you by itself", card(`cost = 1, on_use = { damage(1) }, suits = 3`), "suits should be a function"},
		{"paying to arrive", `delve_stop { id = "a", name = "A", on_arrive = { items(1), threat(1) } }`, "on_arrive: threat can't be used here"},
		{"paying for nothing", `delve_stop { id = "a", name = "A", on_open = { threat(1) } }`, "on_open needs something to find"},
		{"a room with too little to give", `delve_stop { id = "a", name = "A", on_met = { heal(1) } }`, "on_met needs one for each of 3 floors"},
		{"a room that helps nobody", hurts + `delve_stop { id = "a", name = "A", on_unmet = { gain("a"), gain("a"), gain("a") } }`, "on_unmet: gain can't be used here"},
		{"a room that's both kinds", hurts + `delve_stop { id = "a", name = "A", on_met = { heal(1), heal(1), heal(1) }, on_unmet = { apply("a"), apply("a"), apply("a") } }`, "but not both"},
		{"a gamble on something else", row(`kind = "treasure", gamble = { likes = "empty", on_well = { heal(1) }, on_badly = { hurt(1) } }`), "gamble and on_given are for events"},
		{"a gamble that likes nothing", row(`kind = "event", gamble = { likes = "hats", on_well = { heal(1) }, on_badly = { hurt(1) } }`), `there's nothing called "hats" for it to like`},
		{"half a gamble", row(`kind = "event", gamble = { likes = "empty", on_well = { heal(1) } }`), "needs on_badly"},
		{"letting nobody loose", row(`kind = "event", on_reach = { follow("nobody") }`), `there's no enemy called "nobody"`},
		{"hurting a card", row(`kind = "event", on_given = { hurt(1) }`), "on_given: hurt can't be used here"},
		{"a room for rats", hurts + row(`kind = "event", on_reach = { heal(1) }, on_unmet = { apply("a"), apply("a"), apply("a") }`), "on_unmet is for a Keeper"},
		{"asking for nothing", `delve_ask { id = "a", name = "A" }`, "needs met"},
		{"a trap that catches nobody", `card { id = "a", name = "A", ground = true, cost = 1, on_caught = {} }`, "on_caught is empty"},
		{"a trap that springs on nobody", `card { id = "a", name = "A", ground = true, cost = 1, on_use = { block(1) }, on_spring = { damage(1) } }`, "on_spring is for a card you can aim"},
		{"a catch on a card of yours", card(`cost = 1, on_use = { block(1) }, on_caught = { hurt(1) }`), "on_caught isn't something"},
		{"a trap from a talent", card(`cost = 1, on_use = { damage(1) }, on_spring = { damage(1) }`), "on_spring isn't something"},
		{"a strike that does nothing", card(`cost = 1, on_strike = {}`), "on_strike is empty"},
		{"a strike that's good for you", card(`cost = 1, on_strike = { heal(1) }`), "on_strike is only for what happens to an enemy"},
		{"an aura with the wrong cards", card(`cost = 1, on_use = { damage(1) }`) + ` aura { id = "a", name = "A", before_fight = { shuffle_in("x") } }`, `no card called "x" that gets in your way`},
		{"an aura that puts cards in too late", `aura { id = "a", name = "A", text = "?", before_fight = function() end }`, "before_fight has to be a list"},
		{"two of an effect", `effect { id = "e", name = "E", text = "?", marker = true } effect { id = "e", name = "E", text = "?", marker = true }`, "there are two of these"},
		{"an effect that does nothing", `effect { id = "e", name = "E", text = "?" }`, "make it a marker"},
		{"a marker that does something", `effect { id = "e", name = "E", text = "?", marker = true, on_turn = { hurt(n) } }`, "isn't only a marker"},
		{"an effect without text", `effect { id = "e", name = "E", on_turn = { hurt(n) } }`, "needs text"},
		{"adding to nothing", `effect { id = "e", name = "E", text = "?", adds = "luck" }`, `there's nothing called "luck" to add to`},
		{"a deed nobody can do", `effect { id = "e", name = "E", text = "?", on_turn = { dance() } }`, `there's nothing called "dance"`},
		{"hitting nobody", `effect { id = "e", name = "E", text = "?", on_chain = { damage(n) } }`, "on_chain: damage needs an enemy, and this isn't about one"},
		{"a size nothing has", `effect { id = "e", name = "E", text = "?", on_chain = { draw(size) } }`, "on_chain: draw can't use size"},
		{"an effect giving a missing aura", `effect { id = "e", name = "E", text = "?", on_chain = { gain("luck") } }`, `effect "e": there's no aura called "luck"`},
		{"an effect costing you a turn", `effect { id = "e", name = "E", text = "?", on_chain = { gain("a") } }` + helpless + stunned, "a only works on enemies"},
		{"curing a missing effect", `effect { id = "e", name = "E", text = "?", on_turn = { cure("luck") } }`, `there's no effect called "luck"`},
		{"once a turn for nothing", `effect { id = "e", name = "E", text = "?", adds = "damage_dealt", once_a_turn = true }`, "once_a_turn is for something it does at a moment"},
		{"a hook that's a number", `effect { id = "e", name = "E", text = "?", on_turn = 2 }`, "on_turn should be a table"},
		{"a misspelt hook", `effect { id = "e", name = "E", text = "?", on_trun = { hurt(n) } }`, "on_trun isn't something"},
		{"a missing effect", `aura { id = "a", name = "A", effects = { luck = 1 } }`, `there's no effect called "luck"`},
		{"an effect with no strength", helpless + `aura { id = "a", name = "A", effects = { helpless = 0 } }`, "helpless should be a whole number, 1 or more, or true"},
		{"half an effect", helpless + `aura { id = "a", name = "A", effects = { helpless = "1" } }`, "helpless should be a whole number"},
		{"an aura's hook without text", `aura { id = "a", name = "A", on_turn = { hurt(n) } }`, "needs text"},
		{"aura text that could be wrong", helpless + `aura { id = "a", name = "A", text = "?", effects = { helpless = true } }`, "doesn't need text"},
		{"giving monsters what's yours", hurts + `delve_rule { id = "r", name = "R", on_tired = { apply("a") } }`, "on_tired: apply can't be used here"},
		{"giving you what's theirs", hurts + `delve_rule { id = "r", name = "R", on_deeper = { gain("a") } }`, "on_deeper: gain can't be used here"},
		{"a rule about a missing aura", `delve_rule { id = "r", name = "R", on_rested = { gain("rock") } }`, `there's no aura called "rock"`},
		{"not stopping anything", `effect { id = "e", name = "E", text = "?", before_act = { use_up() } }`, "before_act has to be a list with stop() in it"},
		{"stopping what's already happened", `effect { id = "e", name = "E", text = "?", on_turn = { stop() } }`, "stop is only for a moment that can be stopped"},
		{"getting up from nothing", `effect { id = "e", name = "E", text = "?", on_turn = { get_up() } }`, "get_up is only for on_death"},
		{"a missing aura", item(`on_use = { gain("a") }`), `there's no aura called "a"`},
		{"a missing aura in a step", enemy(`plan = { { damage = 1, on_hurting = { gain("a") } } }`), `there's no aura called "a"`},
		{"no stacks", helpless + stunned + item(`on_use = { apply("a", 0) }`), "apply needs stacks: a whole number, 1 or more"},
		{"costing you a turn", helpless + stunned + item(`on_use = { gain("a") }`), "a only works on enemies"},
		{"an enemy costing you a turn", helpless + stunned + enemy(`plan = { { damage = 1, on_hurting = { gain("a") } } }`), "a only works on enemies"},
		{"a file that never ends", "while true do end", "this script never ends"},
		{"changing math", "math.floor = 1", "a script can't set math.floor"},
		{"counting", "local n = 0" + item(`text = "?", on_use = function(game) n = n + 1 end`), "can't change a variable from outside it"},
		{"counting in a helper", "local n = 0 local function count() n = n + 1 end" + item(`text = "?", on_use = function(game) count() end`), "can't change a variable"},
		{"counting in a function inside", "local n = 0" + item(`text = "?", on_use = function(game) local function count() n = n + 1 end count() end`), "can't change a variable"},
		{"counting in a table", "local t = {}" + item(`text = "?", on_use = function(game) t.n = 1 end`), `can't use the table "t"`},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := loadText(test.text); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("got %v, want it to mention %s", err, test.want)
			}
		})
	}
}

func TestTextComesFromTheNumbers(t *testing.T) {
	for fields, want := range map[string]string{
		`damage(6)`:                              "6 damage",
		`sweep(6), push()`:                       "6 damage to it and the enemies next to it, push it back 2 ranks",
		`block(2), heal(3), recover(4), draw(1)`: "2 block, heal 3 health, recover 4 exertion, draw 1 card",
		`draw(2)`:                                "draw 2 cards",
		`damage(2, 3), delay()`:                  "2 damage, 3 times, delay it by 1 turn",
		`damage_ranks(1, 2, 6)`:                  "6 damage to ranks 1 and 2",
		`damage_ranks(4, 4, 6), damage_all(1)`:   "6 damage to rank 4, 1 damage to every enemy",
		`apply_ranks(2, 5, "x", 2)`:              "enemies in ranks 2 to 5 get Mark 2",
	} {
		lib, err := loadDebug(`effect { id = "x", name = "Mark", text = "?", bad = true, on_turn = { hurt(1) } } aura { id = "x", name = "Mark", max_stacks = 9, effects = { x = 1 } }
			card { cost=1,id = "x", name = "X", on_use = { ` + fields + ` } }`)
		if err != nil {
			t.Error(err)
		} else if got := lib.cards["x"].Text; got != want {
			t.Errorf("%s: got %q, want %q", fields, got, want)
		}
	}
}

// useScript runs a script on a hurt adventurer facing a Skeleton, with an Archer
// two ranks behind it, and gives back anything it panicked with.
func useScript(t *testing.T, script string) (f *Fight, failed any) {
	t.Helper()
	lib, err := loadDebug(`local three = 3 card { cost=1,id = "x", name = "X", text = "?", on_use = function(game, target) ` + script + ` end }`)
	if err != nil {
		t.Fatal(err)
	}
	f = fightWith(NewEnemy("debug_skeleton", 0), NewEnemy("debug_archer", 2))
	f.Health = 20
	f.Exertion = 6
	defer func() { failed = recover() }()
	lib.cards["x"].Play(f, 0)
	return f, nil
}

// scriptActions is what has to be true after each script.
var scriptActions = map[string]func(f *Fight) bool{
	`game:damage(target, three)`:         func(f *Fight) bool { return f.Enemies[0].Health == 15 },
	`game:sweep(target, 3)`:              func(f *Fight) bool { return f.Enemies[0].Health == 15 && f.Enemies[1].Health == 12 },
	`game:push(target)`:                  func(f *Fight) bool { return f.Enemies[0].At == 2 },
	`game:push(target)game:drag(target)`: func(f *Fight) bool { return f.Enemies[0].At == 2 }, // the Archer is there now
	`game:apply(target, "stunned")`:      func(f *Fight) bool { return f.PlannedDamage(f.Enemies[0]) == 0 },
	`game:gain_block(3)`:                 func(f *Fight) bool { return f.Block == 3 },
	`game:heal(3)`:                       func(f *Fight) bool { return f.Health == 23 },
	`game:recover(3)`:                    func(f *Fight) bool { return f.Exertion == 3 },
	`game:apply(target, "burning", 2) game:heal(game:stacks(target, "burning"))`:                                                                                                  func(f *Fight) bool { return f.Health == 22 },
	`game:apply(game.you, "bleeding")`:                                                                                                                                            func(f *Fight) bool { return f.Stacks(You, "bleeding") == 1 },
	`game:apply(target, "burning") game:heal(game:spend(target, "burning", 5))`:                                                                                                   func(f *Fight) bool { return f.Health == 21 && len(f.grants) == 0 },
	`game:damage(target, 99) game:apply(target, "burning") game:heal(game:stacks(target, "burning") + game:spend(target, "burning"))`:                                             func(f *Fight) bool { return f.Health == 20 && len(f.grants) == 0 },
	`game:apply(target, "burning", 2) if game:has(target, "burning") then game:heal(1) end game:cure(target, "burning") if not game:has(target, "burning") then game:heal(1) end`: func(f *Fight) bool { return f.Health == 22 && len(f.grants) == 0 },
	`game:mend(game.you, 3)`:                       func(f *Fight) bool { return f.Health == 23 },
	`game:damage(target, 5) game:mend(target, 3)`:  func(f *Fight) bool { return f.Enemies[0].Health == 16 },
	`game:damage(target, 5) game:mend(target, 30)`: func(f *Fight) bool { return f.Enemies[0].Health == 18 },
	`game:add_card("fumble")`:                      func(f *Fight) bool { return len(f.Discard) == 1 && f.Discard[0].ID == "fumble" },
	`game:draw(3)`:                                 func(f *Fight) bool { return len(f.Hand) == 8 },
}

func TestScriptActions(t *testing.T) {
	for script, works := range scriptActions {
		if f, failed := useScript(t, script); failed != nil || !works(f) {
			t.Errorf("%s didn't work: %v", script, failed)
		}
	}
}

func TestScriptMistakesStopTheGame(t *testing.T) {
	for script, want := range map[string]string{
		`game:damage(3)`:                 "bad argument",
		`game:damage(target)`:            "bad argument",
		`game:heal(-3)`:                  "whole number, 0 or more",
		`game:heal(0.5)`:                 "whole number, 0 or more",
		`game:heal(thre)`:                `there's nothing called "thre"`,
		`game.heal(3)`:                   "bad argument",
		`game:apply(target, "brning")`:   `there's no aura called "brning"`,
		`game:apply(3, "burning")`:       "bad argument",
		`game:has(target, "immolated")`:  `there's no effect called "immolated"`,
		`game:hurt(target, 3)`:           "only an aura can use hurt",
		`game:add_card("punch")`:         `there's no negative card called "punch"`,
		`game:summon("bat")`:             `there's no enemy called "bat"`,
		`game:summon("debug_skeleton")`:  "only an enemy's move can summon anyone",
		`game:win()`:                     `game has nothing called "win" here`,
		`game.health = 100`:              "a script can't set game.health",
		`item { id = "y" }`:              "a script can't define anything new",
		`total = 1`:                      "needs to be local",
		`while true do end`:              "this script never ends",
		`while true do game:draw(0) end`: "this script never ends",
	} {
		if _, failed := useScript(t, script); failed == nil || !strings.Contains(failed.(string), want) || !strings.HasPrefix(failed.(string), "card x.on_use: ") {
			t.Errorf("%s: got %v, want it to mention %s", script, failed, want)
		}
	}
}

// The limit is for one script, not for all of them together.
func TestLongScripts(t *testing.T) {
	lib, err := loadDebug(`card { cost=1,id = "x", name = "X", text = "?", on_use = function(game) for i = 1, 20000 do game:heal(0) end game:heal(1) end }`)
	if err != nil {
		t.Fatal(err)
	}
	f := fightWith(NewEnemy("debug_ogre", 0))
	f.Health = 20
	for range 5 {
		lib.cards["x"].Play(f, 0)
	}
	if f.Health != 25 {
		t.Errorf("health %d, want 25", f.Health)
	}
}

// A script can lead to another one, such as a card that hurts someone whose aura does
// something about it. Each needs its own interpreter.
func TestScriptsInsideScripts(t *testing.T) {
	lib := withContent(t, `aura { id = "z", name = "Z", text = "?", on_applied = function(game) game:heal(1) end }
		card { cost=1,id = "x", name = "X", text = "?", on_use = function(game) game:gain_block(5) game:apply(game.you, "z") game:draw(1) end }`)
	f := fightWith(NewEnemy("debug_ogre", 0))
	f.Health = 20
	lib.cards["x"].Play(f, 0)
	if f.Block != 5 || f.Health != 21 || len(f.Hand) != 6 {
		t.Errorf("block %d, health %d, %d cards; want 5, 21, and 6", f.Block, f.Health, len(f.Hand))
	}
}

// These scripts run whenever anyone looks at a card or an enemy, so they can't
// be allowed to change the fight.
func TestQuestionsCannotChangeAnything(t *testing.T) {
	if n, failed := askForBonus(t, `return math.floor(game.health / 3)`); n != 6 || failed != nil {
		t.Errorf("got %d and %v, want 6", n, failed)
	}
	for script, want := range map[string]string{
		`game:heal(1) return 1`: "because this script can only look",
		`return 1.5`:            "has to return a whole number, 0 or more",
		`return -1`:             "has to return a whole number, 0 or more",
		``:                      "has to return a whole number, 0 or more",
	} {
		if _, failed := askForBonus(t, script); !says(failed, want) {
			t.Errorf("%q: got %v, want it to mention %s", script, failed, want)
		}
	}
}

// askForBonus uses a script as an adventurer's attack bonus.
func askForBonus(t *testing.T, script string) (answer int, failed any) {
	t.Helper()
	lib, err := loadText(aTree + `adventurer { id = "x", name = "X", tree = "t", recovery = 1, slots = 1,
		ability = { name = "A", on_use = { recover(1) } }, effects = { e = 1 } }
		effect { id = "e", name = "E", text = "?", before_attack = function(game) ` + script + ` end }`)
	if err != nil {
		t.Fatal(err)
	}
	f := fightWith(NewEnemy("debug_ogre", 0))
	f.Health = 20
	defer func() { failed = recover() }()
	return lib.auras["x"].parts[0].asks[beforeAttack](f, You, moment{}), nil
}

func TestEnemiesThatThink(t *testing.T) {

	hurt := NewEnemy("debug_stalker", 3)
	hurt.Health = 5
	second := hurt
	second.At, second.step, second.acted = 1, 0, true
	for _, test := range []struct {
		script string
		e      Enemy
		want   int
	}{
		{`return "a"`, hurt, 0},
		{`return "b"`, hurt, 1},
		{`if me.health == 5 and me.max_health == 16 and not me.in_front and me.last == nil then return "b" end return "a"`, hurt, 1},
		{`if me.in_front and me.last == "pounce" then return "b" end return "a"`, second, 1},
		{`if game.round == 1 and game.health == 20 and game.max_health == 50 and game.block == 1 and game.exertion == 2
			and game.strains == 3 and game.winded then return "b" end return "a"`, hurt, 1},
	} {
		if got, failed := chooseStep(t, test.script, test.e); got != test.want || failed != nil {
			t.Errorf("%s: got %d and %v, want %d", test.script, got, failed, test.want)
		}
	}
	for script, want := range map[string]string{
		`return "c"`:                    "c isn't one of its steps",
		`return 1`:                      "1 isn't one of its steps",
		``:                              "nil isn't one of its steps",
		`game:gain_block(1) return "a"`: "because this script can only look",
		`me.health = 9 return "a"`:      "a script can't set me.health",
		`return game.draw_pile`:         `game has nothing called "draw_pile"`,
	} {
		if _, failed := chooseStep(t, script, hurt); !says(failed, want) {
			t.Errorf("%q: got %v, want it to mention %s", script, failed, want)
		}
	}
}

// chooseStep uses a script to pick an enemy's next step.
func chooseStep(t *testing.T, script string, e Enemy) (step int, failed any) {
	t.Helper()
	lib, err := loadText(`enemy { id = "x", name = "X", health = 9, plan = { { name = "a", damage = 1 }, { name = "b", damage = 2 } },
		choose = function(game, me) ` + script + ` end }`)
	if err != nil {
		t.Fatal(err)
	}
	f := fightWith(NewEnemy("debug_ogre", 0))
	f.Health = 20
	f.Block, f.Exertion, f.Winded = 1, 2, true
	f.Draw = append(f.Draw, made(Strain, Strain, Strain)...)
	defer func() { failed = recover() }()
	return lib.enemies["x"].choose(f, e), nil
}

// A script couldn't use an action with the same name as something it can read.
func TestNoNameMeansTwoThings(t *testing.T) {
	for name := range gameFields {
		if actions[name] != nil {
			t.Errorf("game.%s and game:%s() have the same name", name, name)
		}
	}
}

// A fixed plan can't tell us whether a script saw both sides of the fight
// before committing to its first attack.
func TestEnemyChoosesAfterOpeningAuras(t *testing.T) {
	withContent(t, `enemy { id = "observer", name = "Observer", health = 9,
		plan = { { name = "wait", damage = 1 }, { name = "strike", damage = 9 } },
		choose = function(game, me)
			if game.exertion == 3 and game:stacks(me, "slow") == 1 then return "strike" end
			return "wait"
		end }`)
	you := newPerson(Setup{Health: 50, MaxHealth: 50})
	f, _ := startFight(1, you, []Enemy{NewEnemy("observer", 0)}, OpeningAuras{
		Yours:      []AuraStack{{Aura: "arriving_tired", Stacks: 1}},
		AllEnemies: []AuraStack{{Aura: "slow", Stacks: 1}},
	})
	if got := f.PlannedDamage(f.Enemies[0]); got != 9 {
		t.Errorf("opening attack plans %d damage, want 9", got)
	}
}

func TestEnemiesRememberWhatTheyDid(t *testing.T) {
	withContent(t, `enemy { id = "swinger", name = "Swinger", health = 9, plan = { { name = "low", damage = 1 }, { name = "high", damage = 2 } },
		choose = function(game, me) if me.last == "high" then return "low" end return "high" end }`)
	f := fightWith(NewEnemy("swinger", 0))
	for turn, want := range []int{2, 1, 2, 1} {
		if got := f.PlannedDamage(f.Enemies[0]); got != want {
			t.Errorf("turn %d: it plans %d damage, want %d", turn+1, got, want)
		}
		f.pass(t)
	}
}

func TestAuraText(t *testing.T) {
	lib, err := loadDebug(`effect { id = "hot", name = "Hot", text = "{n} damage a turn", on_turn = { hurt(n) } }
		effect { id = "raw", name = "Raw", text = "+{n} from hits", adds = "damage_taken" }
		aura { id = "a", name = "Ablaze", lasts = 3, max_stacks = 5, effects = { raw = 1, hot = 4 } }
		aura { id = "b", name = "Bold", ends = "hit", effects = { raw = 2 } }
		aura { id = "c", name = "Cold", lasts = 1, effects = { raw = 1 }, text = "shivers", on_turn = { hurt(n) } }
		card { cost=1,id = "x", name = "X", on_use = { damage(6), apply("a", 2) } }
		card { cost=1,id = "y", name = "Y", on_use = { heal(1), gain("b") } }
		card { cost=1,id = "z", name = "Z", on_use = { heal(1), gain("c") } }`)
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[CardID]string{
		"x": "6 damage, Ablaze 2 for 3 turns",
		"y": "heal 1 health, you get Bold",
		"z": "heal 1 health, you get Cold for 1 turn",
	} {
		if got := lib.cards[id].Text; got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
	for id, want := range map[AuraID]string{
		"a": "4 damage a turn, +1 from hits", // in the order the effects are written
		"b": "+2 from hits",
		"c": "+1 from hits, shivers",
	} {
		if got := lib.auras[id].Text; got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

// Each step's script has to be its own, and know how much damage got through.
func TestMovesWithScripts(t *testing.T) {
	withContent(t, `enemy { id = "x", name = "X", health = 50, fixed_start = true, plan = {
		{ damage = 10, text = "one", on_land = function(game, me, move) game:mend(me, move.size) end },
		{ prepare = "waits", text = "two", on_land = function(game, me, move) game:mend(me, 20 + move.size) end },
		{ damage = 1, text = "three", on_hurting = function(game, me) if me.in_front then game:mend(me, 1) end end, on_land = { retreat() } } } }`)
	f := fightWith(NewEnemy("x", 0))
	f.Enemies[0].Health = 1
	for turn, want := range []struct {
		plan   string
		block  int
		health int
	}{{"hits for 10, one", 4, 7}, {"waits: two", 0, 27}, {"hits for 1, then moves back, three", 0, 28}} {
		if got := f.Plan(f.Enemies[0]); got != want.plan {
			t.Errorf("turn %d: the plan is %q, want %q", turn+1, got, want.plan)
		}
		f.Block = want.block
		f.pass(t)
		if got := f.Enemies[0].Health; got != want.health {
			t.Errorf("turn %d: it has %d health, want %d", turn+1, got, want.health)
		}
	}
	if f.Enemies[0].At != 2 {
		t.Error("it should slip back after its script")
	}
}

// When a fight is set up by hand, its enemies have to judge what you set up.
func TestRethinking(t *testing.T) {
	withContent(t, `enemy { id = "x", name = "X", health = 9, plan = { { name = "calm", damage = 1 }, { name = "cruel", damage = 2 } },
		choose = function(game) if game.strains > 0 then return "cruel" end return "calm" end }`)
	first, fixed := NewEnemy("x", 0), NewEnemy("x", 1)
	if err := fixed.SetStep(1); err != nil {
		t.Fatal(err)
	}
	f := fightWith(first, fixed)
	f.Draw = append(f.Draw, made(Strain)...)
	if f.Rethink(); f.Enemies[0].step != 1 || f.Enemies[1].step != 0 {
		t.Errorf("they chose steps %d and %d, want the first to think again and the other to do as it was told", f.Enemies[0].step+1, f.Enemies[1].step+1)
	}
}

func TestMovesWithStacks(t *testing.T) {
	withContent(t, `aura { id = "sore", name = "Sore", max_stacks = 5, text = "?", on_applied = function() end }
		enemy { id = "x", name = "X", health = 50, fixed_start = true, plan = { { damage = 1, on_hurting = { gain("sore", 3) } }, { prepare = "yells", on_land = { apply_others("sore", 2) } } } }`)
	f := fightWith(NewEnemy("x", 0), NewEnemy("debug_ogre", 1))
	for _, want := range []string{"hits for 1, gives you Sore 3", "yells: other enemies get Sore 2"} {
		if got := f.Plan(f.Enemies[0]); got != want {
			t.Errorf("the plan is %q, want %q", got, want)
		}
		f.pass(t)
	}
	if yours, others := f.Stacks(You, "sore"), f.Stacks(f.Enemies[1].num, "sore"); yours != 3 || others != 2 {
		t.Errorf("you have %d and the other enemy has %d, want 3 and 2", yours, others)
	}
}

// Numbers are never used twice, even once someone has died.
func TestNewcomersGetNewNumbers(t *testing.T) {
	f := fightWith(NewEnemy("debug_ogre", 0), NewEnemy("debug_ogre", 1))
	f.kill(0)
	if f.summon("debug_skeleton"); f.Enemies[0].num != 2 || f.Enemies[1].num != 3 {
		t.Errorf("they're numbers %d and %d, want 2 and 3", f.Enemies[0].num, f.Enemies[1].num)
	}
}

// summonerFight is against someone who calls a Stalker every turn, and heals if
// there's no room for one.
func summonerFight(t *testing.T) *Fight {
	t.Helper()
	withContent(t, `enemy { id = "x", name = "X", health = 50, fixed_start = true, plan = {
		{ prepare = "calls", text = "?", on_land = function(game, me) if not game:summon("debug_stalker") then game:mend(me, 5) end end } } }`)
	f := fightWith(NewEnemy("x", 0))
	f.Enemies[0].Health = 1
	return f
}

func TestSummoning(t *testing.T) {
	f := summonerFight(t)
	seen := map[Subject]bool{1: true}
	for turn := range Ranks - 1 {
		f.Health = 50
		checkNewcomers(t, f.pass(t), seen)
		if len(f.Enemies) != turn+2 {
			t.Fatalf("turn %d: %d enemies, want one more each turn", turn+1, len(f.Enemies))
		}
		if n := countWhere(f.Enemies, func(e Enemy) bool { return e.unsure }); n > 0 {
			t.Errorf("turn %d: %d of them haven't chosen what to do", turn+1, n)
		}
	}
}

// checkNewcomers makes sure nobody joins with a number that's been seen before.
func checkNewcomers(t *testing.T, events []Event, seen map[Subject]bool) {
	t.Helper()
	for _, e := range events {
		if e.Kind != EnemyJoined {
			continue
		}
		if seen[e.Who] {
			t.Errorf("two enemies are number %d", e.Who)
		}
		seen[e.Who] = true
	}
}

func TestNewcomersWaitATurn(t *testing.T) {
	f := summonerFight(t)
	if f.pass(t); len(f.Enemies) != 2 || f.Health != 50 {
		t.Errorf("%d enemies, and you have %d health, want the newcomer to act after you've seen its plan", len(f.Enemies), f.Health)
	}
}

func TestSummoningWithNoRoom(t *testing.T) {
	f := summonerFight(t)
	for range Ranks {
		f.Health = 50
		f.pass(t)
	}
	if len(f.Enemies) != Ranks {
		t.Errorf("%d enemies, want it to stop when the line is full", len(f.Enemies))
	}
	i := f.enemyNumbered(1)
	if f.Enemies[i].Health != 6 {
		t.Errorf("it has %d health, want it to have been told there was no room", f.Enemies[i].Health)
	}
}

// The files are next to the program, so any of them could be missing.
func TestEveryFileIsNeeded(t *testing.T) {
	content := os.DirFS("../assets/content")
	paths, err := luaFiles(content)
	if err != nil || len(paths) == 0 {
		t.Fatalf("no content found: %v", err)
	}
	was := loaded
	defer func() { loaded = was }() // or every test after this one fails too
	for _, missing := range paths {
		if err := Load(allBut(t, content, paths, missing)); err == nil {
			t.Errorf("it loaded without %s", missing)
		}
	}
	if loaded != was {
		t.Error("content that didn't load replaced what was there")
	}
}

// A file can use what's in a later one, however deep they are.
func TestFilesCanBeInAnyOrder(t *testing.T) {
	lib, err := loadLibrary(fstest.MapFS{
		"a/card.lua":      {Data: []byte(`card { id = "x", name = "X", cost = 1, on_use = { apply("a") } }`)},
		"b/deep/aura.lua": {Data: []byte(`aura { id = "a", name = "A", effects = { helpless = true } }`)},
		"c.lua":           {Data: []byte(helpless + taught)},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !lib.auras["a"].stops(beforeAct) {
		t.Error("the aura didn't get its effect")
	}
}

func TestMistakesSayWhichFolder(t *testing.T) {
	_, err := loadLibrary(fstest.MapFS{"a/b.lua": {Data: []byte("\n" + `effect { id = "e", name = "E" }`)}})
	if err == nil || !strings.HasPrefix(err.Error(), `a/b.lua:2: effect "e": needs text`) {
		t.Errorf("got %v", err)
	}
}

func TestEffectsWaitForTheOnesTheyComeAfter(t *testing.T) {
	effect := func(id, fields string) string {
		return `effect { id = "` + id + `", name = "?", text = "?", marker = true` + fields + ` } `
	}
	lib, err := loadText(effect("a", `, after = { "c" }`) + effect("b", "") + effect("c", "") + effect("d", ""))
	if err != nil {
		t.Fatal(err)
	}
	var got string
	for i, e := range lib.effects {
		got += string(e.ID)
		if e.order != i {
			t.Errorf("%s has order %d, want %d", e.ID, e.order, i)
		}
	}
	if got != "bcad" {
		t.Errorf("got %s, want a to wait for c and nothing else to move", got)
	}
}

func TestOnlyLuaFilesChangeTheVersion(t *testing.T) {
	files := fstest.MapFS{"a.lua": {Data: []byte("-- a")}}
	version := func() string {
		v, err := contentVersion(files)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	was := version()
	files[".DS_Store"] = &fstest.MapFile{Data: []byte("?")}
	if version() != was {
		t.Error("a file that isn't content changed the version")
	}
	files["a.lua"] = &fstest.MapFile{Data: []byte("-- b")}
	if version() == was {
		t.Error("changing the content didn't change the version")
	}
}

func allBut(t *testing.T, content fs.FS, paths []string, missing string) fstest.MapFS {
	t.Helper()
	files := fstest.MapFS{}
	for _, path := range paths {
		text, err := fs.ReadFile(content, path)
		if err != nil {
			t.Fatal(err)
		}
		if path != missing {
			files[path] = &fstest.MapFile{Data: text}
		}
	}
	return files
}
