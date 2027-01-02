package play

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"knifedrop/engine"
)

// Check is one line of a test. A test that goes wrong is over, so there's no
// need to undo anything.
func (t *Table) check(l line) error {
	if l.moves() && len(t.missed) > 0 {
		return t.unexpected() // from before this move
	}
	if l.has("fails") {
		return t.refusal(l)
	}
	now, err := t.result(l)
	if err != nil {
		return err
	}
	if l.has("expect") {
		err = t.expect(l.words["expect"], now)
	}
	return errors.Join(err, t.unexpected())
}

// Unexpected is an effect that was left out and that the test doesn't know
// about. To expect one, check anything about what was skipped.
func (t *Table) unexpected() error {
	if len(t.missed) == 0 {
		return nil
	}
	return fmt.Errorf("the test doesn’t expect this:\n%s", strings.Join(faulty(t.missed), "\n"))
}

// Result does what the line says, and gives what there is to check.
func (t *Table) result(l line) (facts, error) {
	switch {
	case l.verb == "expect":
		return t.facts(), nil
	case l.verb == "try":
		v := t.run.View()
		c, f, err := t.forecast(v, l.words["try"])
		return foreseen(v, c, f), err
	case !l.moves():
		if l.has("expect") {
			return nil, fmt.Errorf("%q has nothing to check", l.verb)
		}
		_, err := t.ask(l)
		if errors.Is(err, errNoWindow) {
			err = nil // a test can take pictures, for when it's shown in a window
		}
		return nil, err
	}
	before := t.run.View()
	c, err := t.question(before, l).choice()
	if err != nil {
		return nil, err
	}
	steps, err := t.run.Play(c)
	if err != nil {
		return nil, err
	}
	t.missed = t.run.Skipped()
	now := t.facts()
	maps.Copy(now, did(before, steps))
	return now, nil
}

func (t *Table) expect(x any, now facts) error {
	want, ok := x.(map[string]any)
	if !ok || len(want) == 0 {
		return errors.New(`expect needs something to check, such as {"foes.1.health":0}`)
	}
	var wrong []string
	for _, name := range slices.Sorted(maps.Keys(want)) {
		if err := now.agree(name, want[name]); err != nil {
			wrong = append(wrong, err.Error())
		}
		t.checked(name)
	}
	if len(wrong) > 0 {
		return errors.New(strings.Join(wrong, "\n  "))
	}
	return nil
}

// Checked counts it. A test that knows about one skipped effect has looked.
func (t *Table) checked(name string) {
	t.checks++
	if strings.HasPrefix(name, "skipped.") {
		t.missed = nil
	}
}

// Agree compares a value and its kind. Something that isn't there is never
// the same as zero.
func (f facts) agree(name string, want any) error {
	have, ok := f[name]
	if !ok {
		return fmt.Errorf("there’s no %q now. There is: %s", name, f.near(name))
	}
	if n, ok := whole(want); ok {
		want = n
	}
	if have != want {
		return fmt.Errorf("%s is %s, not %s", name, quoted(have), quoted(want))
	}
	return nil
}

func quoted(x any) string {
	if s, ok := x.(string); ok {
		return fmt.Sprintf("%q", s)
	}
	return fmt.Sprint(x)
}

// Near lists what does exist in the closest place to a wrong name.
func (f facts) near(name string) string {
	for {
		i := strings.LastIndex(name, ".")
		name = name[:max(i, 0)]
		if out := f.under(name); len(out) > 0 {
			return strings.Join(out, ", ")
		}
	}
}

func (f facts) under(place string) []string {
	var out []string
	for name := range f {
		if rest, ok := strings.CutPrefix(name, place+"."); ok || place == "" {
			if !ok {
				rest = name
			}
			next, _, _ := strings.Cut(rest, ".")
			out = append(out, next)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// Refusal proves that the game refuses a move because of one part of it. All
// of the line has to exist, and changing only that part has to be allowed.
func (t *Table) refusal(l line) error {
	why, _ := l.words["fails"].(string)
	if l.has("expect") {
		return errors.New("a move that fails has no result to expect")
	}
	a := t.question(t.run.View(), l)
	prove := a.proves
	switch {
	case why == "now":
		prove = func(string) error { return a.never() }
	case !verbs[l.verb].canFail(why):
		return fmt.Errorf(`%q can’t fail because of %v. Use "now", or "on", "dice" or "face" with a move that takes it`, l.verb, l.words["fails"])
	}
	if err := prove(why); err != nil {
		return err
	}
	t.checks++
	return nil
}

// A hold, release or ability names the die in the subject itself.
func (v verb) canFail(why string) bool {
	return slices.Contains([]string{"on", "dice", "face"}, why) && (v.takes(why) || why == "dice" && v.subject == rollSubject)
}

// Never proves that the move isn't possible now, whoever it's on and whatever
// pays for it. It has to be one that this place could offer.
func (a *ask) never() error {
	if err := a.now(); err != nil {
		return err
	}
	for word := range a.words {
		if verbs[a.verb].takes(word) {
			return fmt.Errorf("leave out %q, because nothing else matters if you can’t %s now", word, a.verb)
		}
	}
	return a.couldHere()
}

func (a *ask) couldHere() error {
	if !verbs[a.verb].here(place(a.v)) {
		return fmt.Errorf("nobody would expect to %s here", a.verb)
	}
	switch verbs[a.verb].subject {
	case pairSubject, redrawSubject, rewardSubject:
		return fmt.Errorf("check can.%s instead", a.verb)
	}
	x := request{action: a.verb}
	if err := a.subject(&x); err != nil {
		return err // a misspelled name is never a successful refusal
	}
	left := a.candidates()
	if len(left) > 0 && left.subject(x) == nil {
		return errors.New("the game allows this move")
	}
	return nil
}

func (a *ask) proves(why string) error {
	if err := a.now(); err != nil {
		return err
	}
	if why == "on" && !a.has("on") {
		return errors.New("say who it’s on, so that it can be the reason")
	}
	said, err := a.exactly()
	if err != nil {
		return err
	}
	if allowed := a.matching(said.same); len(allowed) != 0 {
		// An ambiguous payment is a mistake in the test itself.
		return cmp.Or(said.dice.distinguish(a.v.Combat, allowed), errors.New("the game allows this move"))
	}
	alternatives := a.matching(func(c engine.Command) bool { return said.but(why, c) })
	if len(alternatives) == 0 {
		return fmt.Errorf("the game refuses this, but not only because of %q", why)
	}
	if why == "on" {
		// Changing only the target still requires one unambiguous payment.
		return said.dice.distinguish(a.v.Combat, alternatives)
	}
	return nil
}

// Refusal checks compare the entire request. Omitted fields must be
// absent on the legal command too, so a default cannot hide another error.
func (x request) same(c engine.Command) bool {
	return x.aim(c) && x.target == c.Target && x.dice.paid(c) && x.branch == c.Branch
}

func (x request) aim(c engine.Command) bool {
	return x.action == c.Action && x.source.matches(c.Source) && x.modify.matches(c.Modify)
}

// But says if a choice only differs in the part that should be to blame.
func (x request) but(why string, c engine.Command) bool {
	if why == "on" {
		return x.aim(c) && c.Target != 0 && x.dice.paid(c)
	}
	return x.aim(c) && x.target == c.Target
}

// Exactly uses the normal reader but permits no automatic payment or
// dead target. Only the field under test may explain the refusal.
func (a *ask) exactly() (request, error) {
	spec := verbs[a.verb]
	if !spec.here(place(a.v)) {
		return request{}, fmt.Errorf("you can’t %s now, whatever you choose", a.verb)
	}
	if spec.takes("dice") && !a.has("dice") {
		return request{}, errors.New("say which dice, so that they can’t be the reason by accident")
	}
	x, err := a.request()
	if err != nil {
		return request{}, err
	}
	if x.target != 0 && a.v.Combat != nil && slices.ContainsFunc(a.v.Combat.Foes, func(e engine.Enemy) bool {
		return e.ID == x.target && e.HP == 0
	}) {
		return request{}, errors.New("that enemy is already dead")
	}
	return x, nil
}
