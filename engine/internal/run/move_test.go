package run

import (
	"slices"
	"strings"
	"testing"

	"knifedrop/engine/internal/words"
	"knifedrop/internal/check"
)

// Facing is a fight with one enemy or more. Each only has the move given for
// it, and the first move of a list is called "one", the next "two" and so on.
// Anything after " enemy " is about the enemy and not its move.
func facing(t *testing.T, moves []string, changes ...string) *Run {
	t.Helper()
	names := []string{"one", "two", "three"}
	var defs, foes, team string
	for i, m := range moves {
		m, about, _ := strings.Cut(m, " enemy ")
		if !strings.Contains(about, "moves=") {
			about += ",moves={\"" + names[i] + "\"}"
		}
		defs += names[i] + "={name=\"Move " + names[i] + "\"," + m + "},"
		foes += names[i] + "={name=\"Foe " + names[i] + "\",art=\"warrior\",hp=60," + strings.TrimPrefix(about, ",") + "},"
		team += "\"" + names[i] + "\","
	}
	return duel(t, append([]string{`moves = {`, `moves = {` + defs, `enemies = {`, `enemies = {` + foes, `team={"warrior","warrior"}`, `team={` + team + `}`}, changes...)...)
}

// Agreed checks that the forecast, a saved fight and the fight itself all say
// the same about ending the turn. It gives the steps.
func agreed(t *testing.T, r *Run) []Step {
	t.Helper()
	f, err := r.Forecast(choice(t, r, "end"))
	check.NoError(t, err)
	was, twin := r.View().HP, restore(t, r)
	steps := end(t, r)
	end(t, twin)
	identical(t, r, twin)
	check.ErrorIf(t, was-r.View().HP != f.Incoming, "lost %d, told %d", was-r.View().HP, f.Incoming)
	replay(t, r)
	return steps
}

func kinds(steps []Step) (out []string) {
	for _, s := range steps {
		out = append(out, s.Kind)
	}
	return out
}

// PlainJab is the card that the tests change. Only that card has this text.
const plainJab = `cost="any", damage=12, bonus=5, mark="ember"`

const fury = `cards = {`
const furyAura = `auras={fury={name="Fury",turns=3,effects={{when="power",op="add",amount=5}}}},cards = {`

// A move announces recipients, even at full health. A second effect on
// the same actor must not brighten that actor twice.
func TestAnnouncedMoveTargets(t *testing.T) {
	r := facing(t, []string{
		`turns=2,parts={{op="heal",amount=22}}`,
		`turns=2,parts={{damage=1},{guard=1,protection=50,duration=2},{op="block",amount=2,to="others"}}`,
		`turns=2,parts={{op="block",amount=2,to="all"}}`,
	})
	foes := r.View().Combat.Foes
	one, two, three := foes[0].ID, foes[1].ID, foes[2].ID
	equal(t, "self", foes[0].MoveTargets, []ID{one})
	equal(t, "attack, guard and other allies", foes[1].MoveTargets, []ID{0, one, three})
	equal(t, "everyone", foes[2].MoveTargets, []ID{0, one, two, three})
}

// A summon has no target yet. Never expose the recipient of a hidden
// condition by lighting it alongside a public effect.
func TestOnlyVisibleTargets(t *testing.T) {
	r := facing(t, []string{
		`turns=2,summon="warrior"`,
		`turns=2,parts={{op="aura",aura="fury"},{op="lasting",amount=2,rank=1}}`,
	}, fury, `auras={fury={hidden=true}},cards = {`)
	foes := r.View().Combat.Foes
	check.ErrorIf(t, len(foes[0].MoveTargets) != 0, "summon lights %+v", foes[0].MoveTargets)
	equal(t, "visible rank", foes[1].MoveTargets, []ID{foes[0].ID})
}

// The example in the plan: three parts, in order, and everyone can see them.
func TestMoveWithParts(t *testing.T) {
	cry := `turns=1,preventable=true,parts={{damage=4,hits=3},{guard=2,protection=50,duration=2,removable=true},{op="aura",aura="fury",to="others"}}`
	r := facing(t, []string{cry, `turns=1,damage=6`}, fury, furyAura)
	foes := r.View().Combat.Foes
	var told []string
	for _, x := range foes[0].Parts {
		told = append(told, x.Text+" "+x.Ends)
	}
	equal(t, "parts", told, []string{"4 damage, 3 times ", "Protect rank 2 by 50% for 2 turns can be dispelled", "Every other enemy gains Fury can be removed"})
	check.ErrorIf(t, foes[0].Damage != 12 || foes[1].Damage != 11, "the second enemy hits harder after the first: %d %d", foes[0].Damage, foes[1].Damage)
	steps := agreed(t, r)
	equal(t, "steps", kinds(steps), []string{"act", "strike", "hurt", "strike", "hurt", "strike", "hurt", "guard", "aura", "strike", "hurt", "turn"})
	check.ErrorIf(t, r.View().HP != 50-23, "health %d", r.View().HP)
	for _, s := range steps[:9] {
		foe := s.Then.Combat.Foes[0]
		check.ErrorIf(t, foe.Due != 0 || foe.Intent != "Move one", "%s shows %s in %d", s.Kind, foe.Intent, foe.Due)
		check.ErrorIf(t, s.Then.Combat.Foes[1].Damage != 11, "the number changed to %d at %s", s.Then.Combat.Foes[1].Damage, s.Kind)
	}
}

// Stopping a move stops all of it, and the guard that's up stays.
func TestStoppingEveryPart(t *testing.T) {
	move := `turns=1,threshold=6,preventable=true,parts={{damage=4},{op="lasting",amount=5}}`
	for name, jab := range map[string]string{"break": `damage=12`, "interrupt": `interrupt=true,damage=1`} {
		r := facing(t, []string{move}, plainJab, `cost="any",`+jab)
		play(t, r, attack(t, r))
		check.ErrorIf(t, r.View().Combat.Foes[0].Due != 2, "%s: due %d", name, r.View().Combat.Foes[0].Due)
		steps := agreed(t, r)
		check.ErrorIf(t, slices.Contains(kinds(steps), "strike") || slices.Contains(kinds(steps), "lasting"), "%s: %v", name, kinds(steps))
	}
}

// Once it has begun, an answer can't stop the rest, and only delays the next.
func TestAnswersToOnePart(t *testing.T) {
	move := `turns=1,threshold=3,preventable=true,parts={{damage=1},{op="lasting",amount=5},{damage=2}}`
	for answer, due := range map[string]int{`op="interrupt"`: 1, `op="damage",amount=3`: 1, `op="delay",amount=2,limit="turn"`: 3} {
		r := facing(t, []string{move}, `ability="turn"}`, `ability="turn",gear={"spikes"}}`, `gear = {`, `gear = { spikes={name="Spikes",art="guard",effects={{when="struck",`+answer+`}}},`)
		steps := agreed(t, r)
		check.ErrorIf(t, len(only(steps, "strike")) != 2 || len(only(steps, "lasting")) != 1, "%s: %v", answer, kinds(steps))
		for _, kind := range []string{"break", "interrupt"} {
			check.ErrorIf(t, len(only(steps, kind)) != 0, "%s: it stopped a move with %s", answer, kind)
		}
		foe := r.View().Combat.Foes[0]
		check.ErrorIf(t, foe.Due != due || foe.Break != 3, "%s: due %d, %d to break", answer, foe.Due, foe.Break)
	}
}

// A dead enemy doesn't finish its move, and neither does one that has won.
func TestMoveCutShort(t *testing.T) {
	r := facing(t, []string{`turns=1,parts={{damage=4,hits=3},{op="lasting",amount=5}}`, `turns=9,damage=1`},
		`ability="turn"}`, `ability="turn",gear={"spikes"}}`, `gear = {`, `gear = { spikes={name="Spikes",art="guard",effects={{when="struck",op="damage",amount=30}}},`)
	check.ErrorIf(t, r.View().Combat.Foes[0].Damage != 12, "the attack is still 3 hits of 4: %d", r.View().Combat.Foes[0].Damage)
	steps := agreed(t, r)
	check.ErrorIf(t, len(only(steps, "hurt")) != 2 || len(only(steps, "lasting")) != 0, "%v", kinds(steps))
	r = facing(t, []string{`turns=1,parts={{damage=30,hits=3},{op="lasting",amount=5}}`})
	f, err := r.Forecast(choice(t, r, "end"))
	check.NoError(t, err)
	check.ErrorIf(t, !f.Lethal || r.View().Combat.Foes[0].Damage != 90, "%+v", f)
	check.ErrorIf(t, len(only(end(t, r), "hurt")) != 2 || r.View().Decision != Defeat, "the fight went on")
}

// What you have can answer the first enemy by getting in the way of the second,
// whose attack then never comes. Its number stays, and says so.
func TestStoppedBeforeItLands(t *testing.T) {
	for answer, stopped := range map[string]bool{
		`op="delay",amount=2,to="enemies"`: true, `op="interrupt",rank=2`: true, `op="damage",amount=3,rank=2`: true,
		`op="lose",amount=500,rank=2`: true, `op="delay",amount=2,rank=1`: false, `op="block",amount=1`: false,
	} {
		r := facing(t, []string{`turns=1,damage=1`, `turns=1,threshold=3,preventable=true,damage=4,hits=2`}, `ability="turn"}`, `ability="turn",gear={"spikes"}}`,
			`gear = {`, `gear = { spikes={name="Spikes",art="guard",effects={{when="struck",limit="turn",`+answer+`}}},`)
		first, second := r.View().Combat.Foes[0], r.View().Combat.Foes[1]
		check.ErrorIf(t, first.Stopped || second.Stopped != stopped || second.Damage != 8, "%s: %t, %t with %d damage", answer, first.Stopped, second.Stopped, second.Damage)
		steps := agreed(t, r)
		check.ErrorIf(t, (len(only(steps, "strike")) == 1) != stopped, "%s: %v", answer, kinds(steps))
		for _, s := range steps[:2] { // until the answer comes
			check.ErrorIf(t, s.Then.Combat.Foes[1].Stopped != stopped, "%s: the warning changed at %s", answer, s.Kind)
		}
	}
}

// A part can find nothing to do. Players still see that the move landed.
func TestPartsWithNothingToDo(t *testing.T) {
	r := facing(t, []string{`turns=1,parts={{op="heal",amount=9},{op="lasting",amount=4,rank=5},{guard=1,protection=50,duration=2},{op="block",amount=3,rank=1}}`})
	equal(t, "steps", kinds(agreed(t, r)), []string{"act", "block", "turn"})
}

// A rank is a place, so whoever stands there when the move lands gets it.
func TestEffectAtARank(t *testing.T) {
	r := facing(t, []string{`turns=1,parts={{op="lasting",amount=4,rank=2}}`, `turns=9,damage=1`, `turns=9,damage=1`},
		`name="Jab"`, `name="Jab",effects={{when="played",op="lose",amount=2,rank=3}}`)
	check.ErrorIf(t, r.View().Combat.Foes[0].Parts[0].Text != "The enemy at rank 2 gains 4 lasting block", "%q", r.View().Combat.Foes[0].Parts[0].Text)
	play(t, r, attack(t, r))
	agreed(t, r)
	foes := r.View().Combat.Foes
	check.ErrorIf(t, foes[0].Lasting != 0 || foes[1].Lasting != 4 || foes[2].HP != 58, "%+v", foes)
}

// Block, answers and counts see every hit, and one that protects from a hit
// only protects from one. An aura for the next attack covers all of it.
func TestEveryHitCounts(t *testing.T) {
	flurry := []string{`turns=1,damage=4,hits=3`}
	for aura, want := range map[string]int{
		`shell={name="Shell",fades="effect",effects={{when="incoming",op="stop"}}}`: 8,
		`shell={name="Shell",ends="hit",effects={{when="incoming",op="stop"}}}`:     0,
		`shell={name="Shell",effects={{when="incoming",every=2,op="stop"}}}`:        8,
		`shell={name="Shell",effects={{when="struck",op="block",amount=1}}}`:        10,
	} {
		r := facing(t, flurry, fury, `auras={`+aura+`},cards = {`, `cost="any", block=10`, `cost="any",effects={{when="played",op="aura",aura="shell"}}`)
		play(t, r, defence(t, r))
		f := r.View()
		steps := agreed(t, r)
		check.ErrorIf(t, f.HP-r.View().HP != want || len(only(steps, "strike")) != 3, "%s: lost %d", aura, f.HP-r.View().HP)
	}
}

// Your own attack works in the same way, and the bonus counts for every hit.
func TestCardWithHits(t *testing.T) {
	r := facing(t, []string{`turns=9,damage=1`}, plainJab, `cost="any",damage=2,hits=3`, fury,
		`auras={edge={name="Edge",ends="attack",effects={{when="power",op="add",amount=1}}}},cards = {`, `cost="any", block=10`, `cost="any",effects={{when="played",op="aura",aura="edge"}}`)
	check.ErrorIf(t, !strings.Contains(strings.Join(cardText(r, attack(t, r).Source), " · "), "Deal 2 damage · Hit 3 times"), "%q", cardText(r, attack(t, r).Source))
	play(t, r, defence(t, r))
	c := attack(t, r)
	f, err := r.Forecast(c)
	check.NoError(t, err)
	steps := play(t, r, c)
	check.ErrorIf(t, f.Loss != 9 || len(only(steps, "hit")) != 3 || r.View().Combat.Foes[0].HP != 51, "%+v %v", f, kinds(steps))
	check.ErrorIf(t, len(r.View().Combat.Auras) != 0, "the aura stayed")
	replay(t, r)
}

// An attack on everyone goes from front to back, and asks for no target.
func TestAttackOnEveryone(t *testing.T) {
	three := []string{`turns=1,threshold=5,damage=1`, `turns=9,damage=1`, `turns=9,damage=1`}
	for ranks, want := range map[string][]int{``: {50, 50, 50}, `,ranks={1,2}`: {50, 50, 60}, `,rankbonus=1,bonusranks={3}`: {50, 50, 48}} {
		r := facing(t, three, plainJab, `cost="any",damage=5,hits=2,to="enemies",effects={{when="hit",op="lasting",amount=1}}`+ranks)
		c := findCommand(t, r, func(c Command) bool { return c.Action == "play" && cardName(r, c.Source) == "Jab" })
		check.ErrorIf(t, c.Target != 0, "it asked for a target")
		f, err := r.Forecast(c)
		check.NoError(t, err)
		steps := play(t, r, c)
		var left []int
		for i, e := range r.View().Combat.Foes {
			left = append(left, e.HP)
			check.ErrorIf(t, f.Foes[i].Loss != 60-e.HP, "%s: told %+v", ranks, f.Foes[i])
		}
		equal(t, ranks, left, want)
		check.ErrorIf(t, r.View().Combat.Lasting != len(only(steps, "hit")) || len(only(steps, "break")) != 1, "%s: %v", ranks, kinds(steps))
		replay(t, r)
	}
}

// Whoever is behind a drain gets what was really lost, if they're alive.
func TestDrain(t *testing.T) {
	r := facing(t, []string{`turns=1,parts={{op="drain",amount=8,rank=2},{op="drain",amount=3}}`, `turns=9,damage=1`}, plainJab, `cost="any",damage=20`, `cost="any", block=10`, `cost="any",effects={{when="played",op="drain",amount=7,to="enemies"}}`)
	play(t, r, attack(t, r))
	agreed(t, r)
	foes := r.View().Combat.Foes
	check.ErrorIf(t, foes[0].HP != 51 || foes[1].HP != 52 || r.View().HP != 47, "%d %d %d", foes[0].HP, foes[1].HP, r.View().HP)
	check.ErrorIf(t, foes[0].Parts[1].Amount != 3 || foes[0].Parts[0].Harm || foes[0].Attack, "%+v", foes[0].Parts)
	play(t, r, defence(t, r))
	check.ErrorIf(t, r.View().HP != 50 || r.View().Combat.Foes[0].HP != 44, "you recover, but never above your maximum")
	replay(t, r)
}

// An aura that takes health gives it to whoever gave the aura.
func TestLeech(t *testing.T) {
	leech := `auras={leech={name="Leech",harmful=true,effects={{when="turn",op="drain",amount=4,to="self"}}}},cards = {`
	r := facing(t, []string{`turns=1,parts={{op="aura",aura="leech",to="target"},{damage=6}}`}, fury, leech, plainJab, `cost="any",damage=10`)
	play(t, r, attack(t, r))
	agreed(t, r)
	check.ErrorIf(t, r.View().HP != 40 || r.View().Combat.Foes[0].HP != 54, "an enemy's: %d %d", r.View().HP, r.View().Combat.Foes[0].HP)
	r = facing(t, []string{`turns=1,damage=6`}, fury, leech, plainJab, `cost="any",damage=1,effects={{when="hit",op="aura",aura="leech",to="target"}}`)
	play(t, r, attack(t, r))
	agreed(t, r)
	check.ErrorIf(t, r.View().HP != 48 || r.View().Combat.Foes[0].HP != 55, "yours: %d %d", r.View().HP, r.View().Combat.Foes[0].HP)
}

// Nobody recovers health from a fight that's over, or after they die.
func TestDrainAtTheEnd(t *testing.T) {
	r := facing(t, []string{`turns=1,parts={{op="drain",amount=99}}`})
	end(t, r)
	check.ErrorIf(t, r.View().HP != 0 || r.View().Decision != Defeat, "defeat with %d health", r.View().HP)
	r = facing(t, []string{`turns=1,damage=5`}, `hp=60`, `hp=6`, plainJab, `cost="any",damage=1,effects={{when="hit",op="drain",amount=99}}`)
	end(t, r)
	play(t, r, attack(t, r))
	check.ErrorIf(t, r.View().HP != 45 || r.View().Decision != Reward, "won with %d health", r.View().HP)
}

// The number over an enemy counts what happens before its move lands. It's as
// big as the attack is, whoever would be left to see it.
func TestNumbersOverEnemies(t *testing.T) {
	rally := `turns=1,parts={{op="aura",aura="fury",to="others"}}`
	r := facing(t, []string{rally, `turns=1,damage=6`, `turns=2,damage=6`}, fury, furyAura)
	numbers := func(v View) (out []int) {
		for _, e := range v.Combat.Foes {
			out = append(out, e.Damage)
		}
		return out
	}
	equal(t, "before", numbers(r.View()), []int{0, 11, 6})
	for _, s := range agreed(t, r) {
		if s.Kind == "strike" {
			equal(t, "as it lands", numbers(s.Then), []int{0, 11, 6}) // the last one hasn't counted down yet
		}
	}
	equal(t, "after", numbers(r.View()), []int{0, 16, 16})
	r = facing(t, []string{`turns=1,damage=49`, `turns=1,damage=49`, `turns=1,damage=4,hits=2`})
	equal(t, "lethal", numbers(r.View()), []int{49, 49, 8})
	// Every enemy gets stronger when the turn ends, and nobody would live to see the last hits.
	r = facing(t, []string{`turns=1,damage=49`, `turns=1,damage=20,hits=4`}, fury, furyAura, `ability="turn"}`, `ability="turn",gear={"horn"}}`,
		`gear = {`, `gear = { horn={name="Horn",art="guard",effects={{when="turn_end",op="aura",aura="fury",to="enemies"}}},`)
	equal(t, "at the end of the turn", numbers(r.View()), []int{54, 100})
	before, err := r.Save()
	check.NoError(t, err)
	r.View()
	after, err := r.Save()
	check.NoError(t, err)
	check.ErrorIf(t, string(before) != string(after), "looking at the numbers changed the run")
}

// Threat can open with any move, so its warning lists everything too.
func TestThreatListsEveryPart(t *testing.T) {
	p := edited(t, func(s string) string {
		return strings.NewReplacer(`{{{enemy="bow",move="rush"}}}`, `{{{enemy="bow",move="roar"},{enemy="late",move="rush"}}}`,
			`enemies = {`, `enemies = {late={name="Late",art="warrior",hp=9,moves={"cut"}},`,
			`moves = {`, `moves = {roar={name="Roar",turns=1,parts={{damage=3,hits=2},{summon="late"},{op="heal",amount=2}}},`).Replace(s)
	})
	r, err := p.New(Start{Class: "shaman", Chapter: "vault", Seed: 7})
	check.NoError(t, err)
	want := "Archer opens with Roar (3 damage, 2 times, then summon Late, then it recovers 2 health) in 1 turn and Late opens with Rush (12 damage) in 1 turn"
	check.ErrorIf(t, r.View().NextDanger != want, "%q", r.View().NextDanger)
	step := p.p.Chapters["vault"].Danger[0]
	check.ErrorIf(t, len(affects(p.p, []string{"bow"}, step)) != 2, "the enemy that it could call was left out")
}

// Scripts see the move that lands until it's over, with one hit and how many.
func TestScriptsSeeHits(t *testing.T) {
	r := facing(t, []string{`turns=2,parts={{op="block",amount=1},{damage=4,hits=3}}`}, `scripts = {`, `scripts = {look=function(n,see) local e=see.enemies[1] return {op="lasting",amount=e.damage*100+e.hits*10+e.turns} end,`,
		`name="Jab"`, `name="Jab",effects={{when="played",script="look",to="self",text="Look"}}`)
	play(t, r, attack(t, r))
	check.ErrorIf(t, r.View().Combat.Lasting != 432, "%d", r.View().Combat.Lasting)
}

func TestMoveMistakes(t *testing.T) {
	for move, want := range map[string]string{
		`damage=3,parts={{damage=2}}`: "put the attack, guard or summon in parts",
		``:                            "choose an attack, a guard, a summon or parts",
		`damage=1,guard=2,protection=5,duration=1`: "choose an attack, a guard, a summon or parts",
		`heal=3`:                                       "heal: unknown field",
		`hits=3,guard=2,protection=5,duration=1`:       "hits needs damage",
		`damage=3,hits=11`:                             "from 2 to 10",
		`parts={{damage=3,op="block",amount=2}}`:       "part 1: choose one thing",
		`parts={{damage=3},{}}`:                        "part 2: say what this does with op",
		`parts={{op="damage",amount=4}}`:               "part 1: write damage = 4 for an attack",
		`parts={{op="block",amount=4,when="turn"}}`:    "when: unknown field",
		`parts={{op="lose",amount=4,to="all",rank=2}}`: "takes the place of to",
		`parts={{op="drain",amount=4,to="self"}}`:      "drain can’t take health from whoever gets it",
		`parts={{op="lose",amount=4,rank=7}}`:          "rank is from 1 to 6",
		`parts={{script="thorns"}}`:                    "a script needs text",
		`parts={{guard=1,protection=5,duration=1},{guard=2,protection=5,duration=1}}`: "only holds one guard",
		`parts={{op="heal"}}`:                        "heal needs an amount",
		`parts={{op="lose",to="player"}}`:            "lose needs an amount",
		`parts={{op="damage",amount=9,to="all"}}`:    "write damage = 9 for an attack",
		`parts={{op="interrupt",to="self"}}`:         "nothing can interrupt a move once it has begun",
		`parts={{op="drain",amount=4,to="enemies"}}`: "so use others, rank or player",
		`parts={{script="sly",text="x"}}`:            "write damage = 9 for an attack",
		`parts={{damage=4,turns=2}}`:                 "only an effect uses to, text or turns",
		`parts={{op="add",amount=1}}`:                "add cannot run on move",
	} {
		_, err := loaded(func(s string) string {
			return strings.NewReplacer(`moves = {`, `moves = {bad={name="Bad",turns=1,`+move+`},`, `scripts = {`, `scripts = {sly=function(n) return {op="damage",amount=9} end,`).Replace(s)
		})
		check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), want), "%s: expected %q, got %v", move, want, err)
	}
	for card, want := range map[string]string{
		`damage=3,to="all"`:             "to is only for an attack on all",
		`damage=0,to="enemies"`:         "to is only for an attack on all",
		`damage=3,to="enemies",delay=1`: "this card attacks everyone",
		`damage=3,effects={{when="hit",op="drain",amount=1,to="all"}}`:           "so use enemies, others or target",
		`damage=3,to="enemies",effects={{when="played",script="hurt",text="x"}}`: "say who this reaches with to",
		`damage=3,hits=1`: "hits needs damage",
		`damage=3,to="enemies",effects={{when="played",op="delay",amount=1}}`: "say who this reaches with to",
		`damage=3,effects={{when="died",op="drain",amount=1,to="enemies"}}`:   "never happens to this kind",
	} {
		_, err := loaded(func(s string) string {
			return strings.NewReplacer(plainJab, `cost="any",`+card, `scripts = {`, `scripts = {hurt=function(n) return {op="lose",amount=1} end,`).Replace(s)
		})
		check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), want), "%s: expected %q, got %v", card, want, err)
	}
}

func cardText(r *Run, id ID) []string {
	for _, c := range r.View().Combat.Hand {
		if c.ID == id {
			return words.DescribeCard(c).Lines
		}
	}
	return nil
}

// Spiked gives the player something that answers every hit.
func spiked(effects string) []string {
	return []string{`ability="turn"}`, `ability="turn",gear={"spikes"}}`, `gear = {`, `gear = { spikes={name="Spikes",art="guard",effects={` + effects + `}},`}
}

// An enemy can die after you end your turn and before its own. The fight goes
// on, so its save has to load.
func TestSaveAfterAnEarlyDeath(t *testing.T) {
	for name, r := range map[string]*Run{
		"at the end of your turn": facing(t, []string{`turns=1,damage=1`, `turns=1,damage=1`}, spiked(`{when="turn_end",op="lose",amount=60,rank=1}`)...),
		"in another's move":       facing(t, []string{`turns=1,parts={{op="lose",amount=99,to="others"},{damage=1}}`, `turns=1,damage=1`, `turns=2,damage=1`}),
	} {
		f, err := r.Forecast(choice(t, r, "end"))
		check.NoError(t, err)
		for _, o := range f.Foes {
			check.ErrorIf(t, o.Cancelled != o.Falls, "%s: only enemies killed before acting lose their move: %+v", name, o)
		}
		for range 2 {
			check.ErrorIf(t, len(only(agreed(t, r), "strike")) != 1, "%s: the wrong enemies attacked", name)
		}
	}
}

// What dies on your spikes doesn't finish its move. Whoever comes next hits as
// hard as its number said, and the first number still says all of its attack.
func TestNumbersBehindAnEarlyDeath(t *testing.T) {
	spikes := spiked(`{when="struck",op="damage",amount=60}`)
	for _, c := range []struct {
		first, effects string
		want           []int
	}{
		{`turns=1,parts={{damage=4,hits=3},{op="aura",aura="fury",to="others"}}`, ``, []int{12, 6}},
		{`turns=1,damage=4,hits=3`, `{when="fallen",op="aura",aura="fury"}`, []int{12, 11}},
	} {
		r := facing(t, []string{c.first, `turns=1,damage=6 enemy effects={` + c.effects + `}`}, append([]string{fury, furyAura}, spikes...)...)
		foes := r.View().Combat.Foes
		equal(t, "told", []int{foes[0].Damage, foes[1].Damage}, c.want)
		check.ErrorIf(t, size(only(agreed(t, r), "hurt")[1].Parts) != c.want[1], "it hit harder or softer than that")
	}
}

// A broken move can make way for one that lands at once. Its damage isn't
// part of the move that you see.
func TestNumberIsOnlyAboutThisMove(t *testing.T) {
	r := facing(t, []string{`turns=1,threshold=3,damage=4,hits=3 enemy moves={"one","crush"}`}, append(spiked(`{when="turn_end",op="damage",amount=5,to="enemies"}`), fury, `rules={broken=0},cards = {`)...)
	check.ErrorIf(t, r.View().Combat.Foes[0].Damage != 12, "%+v", r.View().Combat.Foes[0].Parts)
}

// What a hit gives or breaks is for after the attack.
func TestOneAttackAtATime(t *testing.T) {
	edge := `auras={edge={name="Edge",ends="attack",most=1,effects={{when="power",op="add",amount=5}}}},cards = {`
	r := facing(t, []string{`turns=9,damage=1`}, fury, edge, plainJab, `cost="any",damage=2,hits=3,effects={{when="hit",op="aura",aura="edge"}}`)
	var sizes []int
	for range 2 {
		for _, s := range only(play(t, r, attack(t, r)), "hit") {
			sizes = append(sizes, s.Amount)
		}
		end(t, r)
	}
	equal(t, "hits", sizes, []int{2, 2, 2, 7, 7, 7})
	r = facing(t, []string{`turns=1,threshold=4,damage=1`}, plainJab, `cost="any",damage=4,hits=3,effects={{when="hit",op="damage",amount=4}}`)
	steps := play(t, r, attack(t, r))
	check.ErrorIf(t, len(only(steps, "break")) != 1, "neither a later hit nor an answer stops another: %v", kinds(steps))
}

// Each step says which one it follows from, also when an aura ends.
func TestEndOfAnAuraHasACause(t *testing.T) {
	r := facing(t, []string{`turns=1,damage=4,hits=2`}, fury, `auras={shell={name="Shell",ends="hit",effects={{when="incoming",op="reduce",amount=1}}}},cards = {`,
		`cost="any", block=10`, `cost="any",effects={{when="played",op="aura",aura="shell"}}`)
	play(t, r, defence(t, r))
	steps := end(t, r)
	ended := only(steps, "cleanse")[0]
	check.ErrorIf(t, steps[ended.Parent-1].Kind != "strike" || ended.Parent != 3, "it follows from %d in %v", ended.Parent, kinds(steps))
}

// A script on a hit always has an enemy, also when the card attacks everyone.
func TestScriptOnEveryHit(t *testing.T) {
	r := facing(t, []string{`turns=9,damage=1`, `turns=9,damage=1`}, plainJab, `cost="any",damage=2,to="enemies",effects={{when="hit",script="hurt",text="Lose 1"}}`, `scripts = {`, `scripts = {hurt=function(n) return {op="lose",amount=1} end,`)
	play(t, r, findCommand(t, r, func(c Command) bool { return c.Action == "play" && cardName(r, c.Source) == "Jab" }))
	for _, e := range r.View().Combat.Foes {
		check.ErrorIf(t, e.HP != 57, "%s has %d", e.Name, e.HP)
	}
}

// An enemy that joins can bring an aura from threat. The number over the one
// behind it knows that before the turn ends.
func TestNumberCountsWhoJoins(t *testing.T) {
	p := edited(t, func(s string) string {
		return strings.NewReplacer(`danger={{{enemy="bow",move="rush"}}}`, `danger={{{enemy="late",aura="might"}}}`,
			`enemies = {`, `enemies = {caller={name="Caller",art="warrior",hp=99,moves={"call"}},late={name="Late",art="warrior",hp=9,moves={"cut"}},
				proud={name="Proud",art="warrior",hp=99,moves={"cut"},effects={{when="power",op="add",amount=5,only={on="any",aura="might"}}}},`,
			`moves = {`, `auras={might={name="Might",text="Strong"}},moves = {call={name="Call",turns=1,summon="late"},`,
			`opening={"bargain","bargain","shop"}`, `opening={"bargain","fight","shop"}`, `team={"shield","keeper","bow"}`, `team={"caller","proud"}`).Replace(s)
	})
	r, err := p.New(Start{Class: "shaman", Chapter: "vault", Seed: 7})
	check.NoError(t, err)
	stacks := r.View().Stacks
	id := stacks[slices.IndexFunc(stacks[:], func(room Room) bool { return room.Kind == "fight" })].ID
	r.live.Board.Threat, r.live.Board.Exposed[id] = 1, 1
	enter(t, r, "fight")
	check.ErrorIf(t, r.View().Combat.Foes[1].Damage != 12, "told %d", r.View().Combat.Foes[1].Damage)
	check.ErrorIf(t, r.View().HP-restored(t, r).HP != 12, "it hit for something else")
}

// Restored is how a copy of the run looks once the turn has ended.
func restored(t *testing.T, r *Run) View {
	t.Helper()
	twin := restore(t, r)
	end(t, twin)
	return twin.View()
}

// A rank is always an enemy, so an aura can delay whoever stands there, also
// if the player gives it to someone else.
func TestAuraDelaysARank(t *testing.T) {
	r := facing(t, []string{`turns=5,damage=1`, `turns=1,parts={{op="aura",aura="slow",to="others"},{damage=1}}`}, fury, `auras={slow={name="Slow",effects={{when="turn",op="delay",amount=1,rank=1}}}},cards = {`)
	steps := end(t, r)
	check.ErrorIf(t, len(only(steps, "delay")) != 1, "%v", kinds(steps))
}

// An enemy can die in its own move before it has hit anyone. Its number still
// counts what the one in front gives it first.
func TestNumberOfAnEnemyThatDiesBeforeItsHit(t *testing.T) {
	r := facing(t, []string{`turns=1,parts={{op="aura",aura="fury",to="others"}}`, `turns=1,parts={{op="lose",amount=2,to="player"},{damage=6}}`},
		append([]string{fury, furyAura}, spiked(`{when="hurt",op="damage",amount=60,rank=2}`)...)...)
	check.ErrorIf(t, r.View().Combat.Foes[1].Damage != 11, "told %d", r.View().Combat.Foes[1].Damage)
	check.ErrorIf(t, len(only(agreed(t, r), "strike")) != 0, "it was meant to die first")
}
