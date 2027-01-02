package run

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"knifedrop/internal/check"
)

// A script that fails can't trap the player. The end of a turn leaves it out,
// and so does the number shown on a move.
func TestFailingScriptsNeverTrap(t *testing.T) {
	for when, script := range map[string]string{"struck": "half", "power": "odd", "incoming": "odd", "turn": "late"} {
		effect := fmt.Sprintf(`{when=%q,script=%q,text="x"}`, when, script)
		name := "enemies.warrior effect 1 on " + when
		r := duel(t, append(foesEffects(effect), `scripts = {`, `scripts = {half=function(n) return {op="block",amount=0.5} end,late=function(n,see) return see.turn>1 and {op="block",amount=0.5} or {} end,odd=function(n) return {op="add",amount=-n} end,`)...)
		attempt(t, r, attack(t, r))
		found := r.Skipped()
		attempt(t, r, choice(t, r, "end"))
		if len(found) == 0 {
			found = r.Skipped() // from both enemies, but it's one mistake
		}
		check.ErrorIf(t, len(found) != 1 || found[0].Effect+" on "+found[0].When != name || !strings.Contains(found[0].Why, "amount"), "%s: reported %v", effect, found)
		check.ErrorIf(t, r.View().Combat.Foes[0].Damage != 7, "%s: shown %d", effect, r.View().Combat.Foes[0].Damage)
		replay(t, r)
	}
}

// Enemies that set each other off can't make every attack illegal either.
func TestEndlessEnemiesCanBeAttacked(t *testing.T) {
	r := duel(t, append(foesEffects(`{when="hurt",op="heal",amount=1},{when="hurt",op="lose",amount=1,to="others"}`), `damage=12`, `damage=1`)...)
	skips(t, r, attack(t, r), "enemies.warrior effect 1 on hurt", "enemies.warrior effect 2 on hurt")
	replay(t, r)
}

// What doubles itself stops at a limit, so the save can always be opened.
func TestStacksStop(t *testing.T) {
	r := cursed(t, `{when="played",op="aura",aura="it"}`, `it={name="Rage",effects={{when="turn",op="aura",aura="it",amount=3,to="self"}}}`)
	jab(t, r, 0)
	for range 12 {
		end(t, r)
		r = restore(t, r)
	}
	check.ErrorIf(t, r.View().Combat.Auras[0].Stacks != 999, "stacks %d", r.View().Combat.Auras[0].Stacks)
}

// "Others" leaves out whoever hurt you, and not the enemy you were aiming at.
func TestAnswerWhoeverHurtYou(t *testing.T) {
	r := duel(t, `hp=15, moves={"cut","cleave"}`, `hp=15, moves={"cut"},effects={{when="played",op="lose",amount=1}}`,
		`ability="turn"}`, `ability="turn",gear={"spikes"}}`,
		`gear = {`, `gear = { spikes={name="Spikes",art="guard",effects={{when="hurt",op="lose",amount=2,to="others"}}},`, `damage=12`, `damage=1`)
	play(t, r, attack(t, r))
	foes := r.View().Combat.Foes
	check.ErrorIf(t, foes[0].HP != 12 || foes[1].HP != 13, "%d and %d", foes[0].HP, foes[1].HP)
	replay(t, r)
}

// The order of your equipment never changes a hit, even with a script.
func TestScriptOrder(t *testing.T) {
	double, more := `{when="power",script="double",text="x"}`, `{when="power",op="add",amount=5}`
	for _, effects := range []string{double + "," + more, more + "," + double} {
		r := duel(t, append(foesEffects(effects), `scripts = {`, `scripts = {double=function(n) return {op="add",amount=n} end,`)...)
		check.ErrorIf(t, r.View().Combat.Foes[0].Damage != 19, "%s: %d", effects, r.View().Combat.Foes[0].Damage)
	}
}

// You only hear about the moves that you break.
func TestWhoBrokeIt(t *testing.T) {
	r := duel(t, append(foesEffects(`{when="turn_end",op="damage",amount=5,to="others"}`), `damage=7, turns=1`, `damage=7, turns=1, threshold=5`,
		`ability="turn"}`, `ability="turn",gear={"cheer"}}`,
		`gear = {`, `gear = { cheer={name="Cheer",art="guard",effects={{when="broken",op="lasting",amount=50}}},`)...)
	steps := end(t, r)
	check.ErrorIf(t, len(only(steps, "break")) == 0 || r.View().Combat.Lasting != 0, "lasting %d", r.View().Combat.Lasting)
}

// A loss that happens whatever you roll is certain, so the forecast has it.
func TestForecastCertainRolls(t *testing.T) {
	r := duel(t, `ability="turn"}`, `ability="turn",gear={"toll"}}`, `health=50`, `health=70`,
		`gear = {`, `gear = { toll={name="Toll",art="guard",effects={{when="rolled",op="lose",amount=10,to="player"}}},`)
	c := choice(t, r, "end")
	f, err := r.Forecast(c)
	check.NoError(t, err)
	check.ErrorIf(t, !f.Lethal || f.Open || f.Incoming != 30, "forecast %+v", f)
	play(t, r, c)
	check.ErrorIf(t, r.View().Decision != Defeat, "survived")
	replay(t, r)
}

// The loader explains what can never work, before anyone plays it.
func TestAuthorsHearAboutIt(t *testing.T) {
	for problem, effect := range map[string]string{
		"unknown reference typo":  `{when="turn_end",script="typo",text="x"}`,
		"say when this happens":   `{op="block",amount=1}`,
		"cannot run on turn":      `{when="turn",script="big",text="x"}`,
		"the dead can’t have":     `{when="died",op="block",amount=1}`,
		"unknown hook prevent":    `{when="prevent",op="block",amount=1}`,
		"every must be 2 or more": `{when="turn",every=1,op="block",amount=1}`,
		"no aura has the tag bad": `{when="turn",op="block",amount=1,only={tag="bad"},text="x"}`,
	} {
		_, err := loaded(func(s string) string {
			s = strings.Replace(s, `scripts = {`, `scripts = {big=function(n) return {op="add",amount=1} end,`, 1)
			return strings.Replace(s, `hp=15,`, `hp=15, effects={`+effect+`},`, 1)
		})
		check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), problem), "want %q, got %v", problem, err)
	}
}

// Something that gives you a one-turn aura every turn never misses one.
func TestRenewedEachTurn(t *testing.T) {
	for again, want := range map[string][]string{
		"":                 {"It 1", "It 2", "It 3"},
		`again="restart",`: {"It 1", "It 1", "It 1"},
	} {
		r := cursed(t, `{when="played",op="aura",aura="form",text="Get It each turn"}`, `form={hidden=true,effects={{when="turn",op="aura",aura="it",to="self"}}},
			it={name="It",turns=1,`+again+`effects={{when="power",op="add",amount=5}}}`)
		jab(t, r, 0)
		for i, now := range want {
			end(t, r)
			r = restore(t, r)
			check.ErrorIf(t, mine(r) != now, "%s turn %d: %q", again, i, mine(r))
		}
		replay(t, r)
	}
}

// Three turns are three turns, even if an aura gives it while it ends.
func TestGivenDuringACountdown(t *testing.T) {
	r := duel(t, append(foesEffects(`{when="hit",op="aura",aura="fuse",to="target",only={on="target",aura="done",none=true}},{when="hit",op="aura",aura="done",to="target"}`),
		`health=50`, `health=99`, `damage=7`, `damage=1`, `classes = {`, `auras={done={name="Done",text="Done"},fuse={name="Fuse",turns=1,effects={{when="expire",op="aura",aura="burn",to="self"}}},
		burn={name="Burn",turns=3,effects={{when="turn",op="lose",amount=5,to="self",flat=true}}}},classes = {`)...)
	var got []int
	for range 6 {
		hp := r.View().HP
		end(t, r)
		got = append(got, hp-r.View().HP)
	}
	equal(t, "burn", got, []int{2, 7, 7, 7, 2, 2})
	replay(t, r)
}

// Getting an aura again from someone else, while it counts down, never makes
// it shorter.
func TestRenewedByAnother(t *testing.T) {
	r := duel(t, `name="Jab"`, `name="Jab",effects={{when="hit",op="aura",aura="thorn",to="target"},{when="hit",op="aura",aura="it",to="target"}}`,
		`classes = {`, `auras={thorn={name="Thorn",turns=9,effects={{when="turn",op="lose",amount=1,to="self"}}},it={name="It",turns=1,text="It"}},classes = {`,
		`damage=12`, `damage=1`, `hp=15, moves={"cut","cleave"}`, `hp=99, moves={"cut"},effects={{when="hurt",op="aura",aura="it",to="self",only={aura="thorn"}}}`)
	jab(t, r, 0)
	end(t, r)
	check.ErrorIf(t, len(r.View().Combat.Foes[0].Auras) != 2, "%+v", r.View().Combat.Foes[0].Auras)
	replay(t, r)
}

// The order you got two auras in doesn't change what one attack ends.
func TestOneAttackEndsTwo(t *testing.T) {
	for _, order := range [][2]string{{"stance", "parry"}, {"parry", "stance"}} {
		gives := fmt.Sprintf(`{when="played",op="aura",aura="%s"},{when="played",op="aura",aura="%s"}`, order[0], order[1])
		r := cursed(t, gives, `stance={name="Stance",ends="hit",effects={{when="expire",op="aura",aura="parry",to="self"}}},
			parry={name="Parry",ends="hit",effects={{when="incoming",op="stop"}}}`)
		jab(t, r, 0)
		hp := r.View().HP
		end(t, r)
		check.ErrorIf(t, hp != r.View().HP, "%s lost %d", order, hp-r.View().HP)
		replay(t, r)
	}
}

// Separate copies share the limit too.
func TestCopiesStop(t *testing.T) {
	r := cursed(t, `{when="played",op="aura",aura="it",amount=400}`, `it={name="Rage",again="apart",effects={{when="turn",op="aura",aura="it",to="self"}}}`)
	jab(t, r, 0)
	end(t, r)
	end(t, r)
	total := 0
	for _, a := range r.View().Combat.Auras {
		total += a.Stacks
	}
	check.ErrorIf(t, total != 999, "%d stacks", total)
	replay(t, r)
}

// The dead give nothing that needs them alive, and nobody says goodbye to
// what they had.
func TestTheDeadAreGone(t *testing.T) {
	r := duel(t, append(foesEffects(`{when="hit",op="aura",aura="curse",to="target"}`), `damage=12`, `damage=99`, `health=50`, `health=99`,
		`classes = {`, `auras={held={name="Held",ends="giver",text="Held"},curse={name="Curse",effects={{when="turn",op="aura",aura="held",to="self"}}}},classes = {`)...)
	end(t, r)
	giver := r.live.Combat.Auras[0].From
	play(t, r, findCommand(t, r, func(c Command) bool { return c.Action == "play" && c.Target == giver }))
	end(t, r)
	for _, a := range r.live.Combat.Auras {
		check.ErrorIf(t, a.Key == "held" && a.From == giver, "the dead still give Held")
	}
	replay(t, r)

	r = cursed(t, give, `it={name="Doom",turns=1,effects={{when="timeout",op="lose",amount=99,to="self"}}}`)
	jab(t, r, 0)
	check.ErrorIf(t, len(only(end(t, r), "cleanse")) != 0, "announced on the dead")
	replay(t, r)
}

// An extra die joins next turn's roll, and a forecast knows that it's there.
func TestForecastCountsExtraDice(t *testing.T) {
	r := duel(t, append(bound(`{when="rolled",op="lose",amount=5,to="player"}`, "Bone"), `name="Jab"`, `name="Jab",extradice=1`, `damage=12`, `damage=1`, `health=50`, `health=99`)...)
	c, hp := attack(t, r), r.View().HP
	f, err := r.Forecast(c)
	check.NoError(t, err)
	play(t, r, c)
	end(t, r)
	check.ErrorIf(t, f.Open || f.Incoming != hp-r.View().HP, "forecast %d, lost %d", f.Incoming, hp-r.View().HP)
	replay(t, r)
}

// A script that breaks during play can name a hidden aura. Players never see
// that, and an author still can.
func TestFaultsKeepSecrets(t *testing.T) {
	for _, script := range []string{`return {op="aura",aura="secret",amount=-n}`, `return {op="lose",amount=see.target.aura.secret}`} {
		r := cursed(t, `{when="hit",script="odd",text="x"}`, `secret={hidden=true}`, `scripts = {`, `scripts = { odd=function(n,see) `+script+` end,`)
		c := attack(t, r)
		_, forecast := r.Forecast(c)
		_, played := r.Play(c)
		for _, err := range []error{forecast, played} {
			check.ErrorIf(t, err == nil || strings.Contains(err.Error(), "secret"), "told the player: %v", err)
			check.ErrorIf(t, errors.Unwrap(err) == nil || !strings.Contains(errors.Unwrap(err).Error(), "cards.jab effect 1 on hit"), "no help for the author: %v", errors.Unwrap(err))
		}
	}
}

// A cleanse takes what players can see before anything hidden.
func TestCleanseWhatYouSee(t *testing.T) {
	r := cursed(t, `{when="played",op="aura",aura="secret",amount=3},{when="played",op="aura",aura="bad",amount=3},{when="played",op="cleanse",amount=2}`,
		`secret={hidden=true,harmful=true},bad={name="Bad",harmful=true,text="Bad"}`)
	jab(t, r, 0)
	check.ErrorIf(t, mine(r) != "Bad 1", "%s", mine(r))
	replay(t, r)
}

// A card that only checks the target still has to ask for one.
func TestCheckNeedsATarget(t *testing.T) {
	r := duel(t, `block=10,`, `block=10,effects={{when="played",op="block",amount=5,only={on="target",aura="it"}}},`,
		`classes = {`, `auras={it={name="Marked",text="Marked"}},classes = {`)
	for _, c := range r.Choices() {
		check.ErrorIf(t, c.Action == "play" && cardName(r, c.Source) == "Guard" && c.Target == 0, "never asks for the enemy")
	}
}

// The loader refuses what can never work in an aura, a check or a step.
func TestAuthorsHearAboutAuras(t *testing.T) {
	for problem, c := range map[string][2]string{
		"never grow":                 {``, `it={name="It",again="apart",effects={{when="grown",op="block",amount=1}}}`},
		"nothing can cure":           {``, `it={name="It",kept=true,effects={{when="cured",op="block",amount=1}}}`},
		"only fade each turn":        {``, `it={name="It",text="x",fades="effect"}`},
		"each tag once":              {``, `it={name="It",text="x",tags={"bad","bad"}}`},
		"so it needs a name":         {``, `it={name="It",effects={{when="turn",op="aura",aura="secret"}}}`},
		"nothing can remove it":      {`{when="played",op="cleanse",aura="it"}`, `it={name="It",text="x",kept=true}`},
		"ends with its giver":        {`{when="played",op="aura",aura="it",to="target"}`, `it={name="It",text="x",ends="giver"}`},
		"more than 3 of it":          {`{when="played",op="block",amount=1,only={aura="it",least=5}}`, `it={name="It",text="x",most=3}`},
		"only aura and cleanse":      {`{when="played",op="block",amount=1,aura="it"}`, `it={name="It",text="x"}`},
		"amount must be from":        {`{when="played",op="block",amount=-1}`, ``},
		"say what this does with op": {`{when="played",amount=1}`, ``},
		"unknown operation damge":    {`{when="played",script="typo",text="x"}`, ``},
		"this does with op":          {`{when="played",script="nothing",text="x"}`, ``},
		"would do nothing to":        {`{when="played",op="aura",aura="it",to="target"}`, `it={name="It",effects={{when="struck",op="delay",amount=1}}}`},
		"only works on enemies":      {`{when="played",op="aura",aura="it"}`, `it={name="It",effects={{when="turn",op="interrupt",to="self"}}}`},
		"so use effect for fades":    {``, `it={name="It",fades="amount",effects={{when="turn",op="interrupt",to="enemies"}}}`},
	} {
		_, err := loaded(func(s string) string {
			s = strings.Replace(s, `scripts = {`, `scripts = {typo=function(n) return {op="damge",amount=1} end,nothing=function(n) return {amount=1} end,`, 1)
			s = strings.Replace(s, `name="Jab"`, `name="Jab",effects={`+c[0]+`}`, 1)
			return strings.Replace(s, `classes = {`, `auras={secret={hidden=true},`+c[1]+`},classes = {`, 1)
		})
		check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), problem), "want %q, got %v", problem, err)
	}
	for step, problem := range map[string]string{
		`{enemy="bow",move="rush"},{enemy="bow",move="cut"}`: "only have one first move",
		`{enemy="bow",aura="it"},{enemy="bow",aura="it"}`:    "each aura once",
		`{enemy="bow",move="rush",stacks=4}`:                 "need an aura",
		`{move="rush"}`:                                      "name an enemy",
	} {
		_, err := loaded(func(s string) string {
			s = strings.Replace(s, `{enemy="bow",move="rush"}`, step, 1)
			return strings.Replace(s, `classes = {`, `auras={it={name="It",text="x"}},classes = {`, 1)
		})
		check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), problem), "want %q, got %v", problem, err)
	}
}

// A short copy given while enemy auras count down never replaces a longer one
// that has already had its turn.
func TestRenewedAfterItsTurn(t *testing.T) {
	for again, want := range map[string][]int{`again="restart",`: {7, 5, 5, 0}, "": {12, 15, 15, 0}} {
		r := duel(t, `health=50`, `health=99`, `hp=15, moves={"cut","cleave"}`, `hp=15, moves={"bite","wait","wait","wait"},effects={{when="hit",op="aura",aura="bleed",to="target"},{when="hit",op="aura",aura="fuse",to="target"}}`,
			`moves = {`, `moves = { bite={name="Bite",damage=1,turns=1},wait={name="Wait",parts={{op="heal",amount=1}},turns=1},`,
			`classes = {`, `auras={bleed={name="Bleed",turns=3,`+again+`effects={{when="turn",op="lose",amount=5,to="self"}}},
			fuse={name="Fuse",turns=1,again="restart",effects={{when="expire",op="aura",aura="bleed",turns=1,to="self"}}}},classes = {`)
		var got []int
		for range want {
			hp := r.View().HP
			end(t, r)
			got = append(got, hp-r.View().HP)
		}
		equal(t, again, got, want)
		replay(t, r)
	}
}

// A cleanse counts the stacks as they are when it gets to them.
func TestCleanseCountsAgain(t *testing.T) {
	r := cursed(t, `{when="played",op="aura",aura="bad"},{when="played",op="aura",aura="worse",amount=2},{when="played",op="cleanse",amount=3}`,
		`bad={name="Bad",harmful=true,effects={{when="cured",op="aura",aura="worse",amount=5,to="self"}}},worse={name="Worse",harmful=true,text="Worse"}`)
	jab(t, r, 0)
	check.ErrorIf(t, mine(r) != "Worse 5", "%s", mine(r))
	replay(t, r)
}

// Nothing can end with its giver if that's you, so nobody gets it.
func TestYouOutliveYourGifts(t *testing.T) {
	r := cursed(t, `{when="played",op="aura",aura="it"}`, `it={name="It",turns=1,effects={{when="turn",op="aura",aura="held",to="self"}}},held={name="Held",text="Held",ends="giver"}`)
	jab(t, r, 0)
	end(t, r)
	check.ErrorIf(t, mine(r) != "", "%s", mine(r))
}

// Adding time without a limit takes the limit away.
func TestExtendedForever(t *testing.T) {
	r := cursed(t, `{when="played",op="aura",aura="it",turns=2},{when="played",op="aura",aura="it"}`, `it={name="It",text="It",again="extend"}`)
	jab(t, r, 0)
	for range 3 {
		end(t, r)
	}
	check.ErrorIf(t, mine(r) != "It 1", "%s", mine(r))
	replay(t, r)
}

// A card that only hits at some ranks, or spares one enemy, asks for a target.
func TestEveryAttackIsAimed(t *testing.T) {
	for _, about := range []string{`damage=0,rankbonus=7,bonusranks={1,2}`, `block=1,effects={{when="played",op="lose",amount=2,to="others"}}`} {
		r := duel(t, `cost="any", damage=12, bonus=5, mark="ember"`, `cost="any",`+about)
		for _, c := range r.Choices() {
			check.ErrorIf(t, c.Action == "play" && cardName(r, c.Source) == "Jab" && c.Target == 0, "%s has no target", about)
		}
	}
}
