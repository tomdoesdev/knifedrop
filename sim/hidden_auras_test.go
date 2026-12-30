package sim

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// Compile both the grant and the checks so these tests catch accidental
// filtering during validation, as well as during the fight.
const markerContent = `
aura { id="debug_latch", name="Latch", hidden=true, lasts=2, more="starts_again" }
aura { id="debug_count", name="Counter", hidden=true, lasts=1, max_stacks=3 }
effect { id="debug_check", name="Check", text="Bonus damage", rule={
	when="before_attack", action="damage", value="one", times=2, divide=1, cap=2,
	conditions={{value="has:you:debug_latch",op="=",number=1}} } }
card { id="debug_set", name="Set", cost="free",
	on_use={gain("debug_latch",1), block(2), apply("debug_count",2)} }
card { id="debug_probe", name="Probe", cost="free", description="Deal {damage}.",
	on_use={damage(1,3)}, while_used={effects={debug_check=1}} }
card { id="debug_read", name="Read", cost="free", on_use={
	damage(1,{value="stacks:target:debug_count"}),
	block(1,{check="has:you:debug_latch",op="=",threshold=0})} }
`

func TestTemporaryMarker(t *testing.T) {
	f := withContent(t, markerContent).workshopFight()
	f.Hand = made("debug_set", "debug_probe", "debug_read")
	checkNextPlay(t, f, 0, 0)
	if f.Block != 2 || f.Stacks(You, "debug_latch") != 1 || f.Stacks(f.Enemies[0].num, "debug_count") != 2 {
		t.Fatal("grant to player or enemy missing")
	}
	checkNextPlay(t, f, 9, 0)
	checkNextPlay(t, f, 2, 0)
	if f.Block != 2 {
		t.Fatal("Has aura = No passed too early")
	}
	checkMarkerTimers(t, f)
	f.Hand = made("debug_probe", "debug_read")
	checkNextPlay(t, f, 3, 0)
	checkNextPlay(t, f, 0, 0)
	if f.Block != 1 {
		t.Fatal("Has aura = No did not match after expiration")
	}
}

func checkMarkerTimers(t *testing.T, f *Fight) {
	t.Helper()
	f.pass(t)
	if f.Stacks(f.Enemies[0].num, "debug_count") != 0 || f.turnsLeft(You, "debug_latch") != 1 {
		t.Fatal("timers were not independent")
	}
	f.giveAura(You, "debug_latch", 2, Term{})
	f.pass(t)
	if f.Stacks(You, "debug_latch") != 1 || f.turnsLeft(You, "debug_latch") != 1 {
		t.Fatal("reapplying at the cap did not refresh the marker")
	}
	f.pass(t)
	if f.Stacks(You, "debug_latch") != 0 {
		t.Fatal("marker did not expire")
	}
}

// A blank log line would still trigger an animation if the ID survived
// in the event, sign or source. Inspect all public fields.
func checkNoMarker(t *testing.T, values ...any) {
	t.Helper()
	data, err := json.Marshal(values)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"latch", "debug_count", "counter"} {
		if strings.Contains(strings.ToLower(string(data)), secret) {
			t.Fatalf("exposed %s in %s", secret, data)
		}
	}
}

func TestMarkerPresentation(t *testing.T) {
	cat := withContent(t, markerContent+`
		enemy { id="debug_keeper_test", name="Tester", health=50, plan={
			{damage=2,on_hurting={gain("debug_latch",1)},on_land={apply_others("debug_count",1)}}} }
		effect { id="debug_handout", name="Handout", text="Gain Latch", rule={
			when="on_attack",action="gain",aura="debug_latch",value="one",times=1,divide=1,cap=1} }
		effect { id="debug_native", name="Native", text="Gain Latch", on_attack={gain("debug_latch",1)} }
		card { id="debug_hand", name="Hand", cost="1-6", on_use={damage(2)}, while_used={effects={debug_handout=1, debug_native=1}} }
		card { id="debug_zone", name="Zone", cost="free", on_use={damage(2)}, range={1,2}, in_range={apply("debug_count",1)} }
	`)
	f := cat.fightWith(cat.NewEnemy("debug_keeper_test", 0))
	f.SetAura(You, AuraStack{Aura: "debug_latch", Stacks: 1, From: "Opening"})
	f.logOpening()
	e := f.Enemies[0]
	checkNoMarker(t, f.Plan(e), f.PlanSigns(e), f.Log())
	if f.Plan(e) != "hits for 2" || len(f.Log()) != 0 {
		t.Fatalf("unexpected plan or opening log: %q %v", f.Plan(e), f.Log())
	}
	checkMarkerCards(t, cat)
	checkMarkerTrace(t, f)
	checkHiddenZone(t, cat.workshopFight())
}

// A marker in a rank bonus must still be applied in the right ranks
// without lighting them up when the player aims the card.
func checkHiddenZone(t *testing.T, f *Fight) {
	t.Helper()
	f.Hand = made("debug_zone")
	c := f.Kind(f.Hand[0])
	if len(c.Range) != 0 || c.Super != "" || f.SuperAt(f.Hand[0], 0) {
		t.Fatal("hidden grant produced a rank cue")
	}
	checkNextPlay(t, f, 2, 0)
	if f.Stacks(f.Enemies[0].num, "debug_count") != 1 {
		t.Fatal("missing rank bonus")
	}
}

func checkMarkerCards(t *testing.T, cat *Catalog) {
	t.Helper()
	for _, id := range []CardID{"debug_set", "debug_hand", "debug_zone"} {
		c := id.Kind(cat)
		checkNoMarker(t, c.Text, c.Plainly(), c.Signs, cat.Notes(c.Signs))
		if len(c.Signs) != 1 || strings.Contains(c.Text, ",") || strings.HasSuffix(c.Text, ". ") {
			t.Fatalf("stray grant or punctuation: %q, %+v", c.Text, c.Signs)
		}
	}
}

func checkMarkerTrace(t *testing.T, f *Fight) {
	t.Helper()
	var steps []RuleStep
	f.TraceRules(&steps)
	f.Hand = made("debug_set")
	events := mustApply(t, f, Command{Kind: PlayCard, Num: f.Hand[0].Num})
	events = append(events, f.pass(t)...)
	checkNoMarker(t, events, f.Log())
	if !slices.ContainsFunc(events, func(e Event) bool { return e.Kind == BlockGained && e.Amount == 2 }) {
		t.Fatal("visible result disappeared")
	}
	for _, stage := range []string{"gained", "ended"} {
		if !slices.ContainsFunc(steps, func(s RuleStep) bool { return s.Source == "debug_count" && s.Stage == stage }) {
			t.Errorf("missing author trace for %s: %+v", stage, steps)
		}
	}
}

// A hidden aura can also carry effects. Its damage and visible grants
// should survive even though the player's event stream omits its identity.
func TestHiddenAuraConsequences(t *testing.T) {
	cat := withContent(t, `
		effect { id="debug_latch", name="Latch", text="More damage", adds="damage_dealt" }
		aura { id="debug_latch", name="Latch", hidden=true, lasts=1, effects={debug_latch=2},
			text="Take fire damage", on_turn={hurt(3,"fire"),gain("protection",1,2)} }
		aura { id="debug_count", name="Counter", hidden=true, text="Refuse",
			before_applied=function() return false end }
	`)
	f := cat.workshopFight("debug_latch")
	f.giveAura(You, "debug_count", 1, Term{})
	if len(f.events) != 0 || f.Stacks(You, "debug_count") != 0 {
		t.Fatal("hidden refusal became public or was ignored")
	}
	checkNextPlay(t, f, 5, 0)
	events := f.pass(t)
	checkNoMarker(t, events, f.Log())
	if !slices.ContainsFunc(events, func(e Event) bool { return e.Kind == AuraHurt && e.Amount == 3 }) ||
		!slices.ContainsFunc(events, func(e Event) bool { return e.Kind == AuraGained && e.Aura == "protection" }) {
		t.Fatalf("lost visible consequences: %+v", events)
	}
}

func TestMarkerIsAuthorableButPrivatePassivesAreNot(t *testing.T) {
	if _, err := loadText(`aura { id="empty", name="Empty" }`); err == nil {
		t.Fatal("accepted an accidentally empty visible aura")
	}
	cat := withContent(t, markerContent)
	const id AuraID = "debug_latch"
	if !slices.Contains(cat.AuthorableAuras(), id) || slices.Contains(cat.EveryAura(), id) {
		t.Fatal("marker must be selectable without requiring a picture")
	}
	passive := cat.cards["debug_probe"].own
	if passive == "" || slices.Contains(cat.AuthorableAuras(), passive) ||
		cat.checkBasis("has:you:"+string(passive)) == nil || cat.checkMetrics(Rule{Aura: passive}) == nil {
		t.Fatal("a private owner passive became authorable")
	}
}
