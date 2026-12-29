package sim

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Placeholder is shared by every card using its ID. Images are relative
// to the artwork library. The simulator never reads files to describe a card.
type Placeholder struct {
	ID, Name, Fallback, Image        string
	When                             When
	Effect                           EffectID
	Value                            string
	Times, Divide, Add, Minimum, Cap int
	RoundUp, Reveal                  bool
}

func (cat *Catalog) Placeholders() []Placeholder {
	return project(every(cat.placeholders), func(id string) Placeholder { return cat.placeholders[id] })
}

// Built-in quantities are local to one part of one card. Reserve their
// names globally so adding an action can never change what a token means.
var builtInWords = strings.Fields("damage hurt recover discount pull push draw find bonus block heal threat timing range only_ranks dodge_cost")

var wordID = regexp.MustCompile(`^[a-z][a-z0-9_]{0,47}$`)
var wordPicture = regexp.MustCompile(`^(symbols|coins|inline)/[a-zA-Z0-9_-]{1,72}$`)

func (in *interpreter) readPlaceholder(d *definition) {
	p := Placeholder{ID: d.id, Name: d.text("name"), Fallback: d.text("fallback"), Image: d.text("image")}
	d.reject(!wordID.MatchString(p.ID), "use a lowercase ID starting with a letter, up to 48 letters, numbers or underscores")
	_, status := in.auras[AuraID(p.ID)]
	d.reject(status || slices.Contains(builtInWords, p.ID), "{%s} already names a built-in value or aura", p.ID)
	d.reject(!validLabel(p.Name) || !validLabel(p.Fallback), "supply a name and fallback, each up to 80 characters on one line")
	if p.Image == "" {
		p.readValue(d)
		if err := in.checkPlaceholder(p); err != nil {
			d.fail("%v", err)
		}
	} else {
		d.reject(!wordPicture.MatchString(p.Image), "choose a symbol, coin or imported icon")
	}
	in.placeholders[p.ID] = p
}

func validLabel(text string) bool {
	return strings.TrimSpace(text) != "" && len([]rune(text)) <= 80 && !strings.ContainsAny(text, "\x00\r\n")
}

func (p *Placeholder) readValue(d *definition) {
	p.Value, p.When, p.Effect = d.text("value"), When(d.text("when")), EffectID(d.text("effect"))
	p.Times, p.Divide, p.Cap = cmp.Or(d.number("times", 1), 1), cmp.Or(d.number("divide", 1), 1), cmp.Or(d.number("cap", 1), 10000)
	p.Add, p.Minimum = d.number("add", -10000), d.number("minimum", 0)
	p.RoundUp, p.Reveal = d.flag("round_up"), d.flag("reveal")
}

func (p Placeholder) formula() Rule {
	return Rule{When: p.When, Value: p.Value, Times: p.Times, Divide: p.Divide, Add: p.Add, Minimum: p.Minimum, Cap: p.Cap, RoundUp: p.RoundUp}
}

// Reuse the actual hook schemas, including future measures. The hand has
// a candidate card and optionally an aim, but no reacting effect or event.
func PlaceholderTimings() []Trigger {
	// Legacy definitions can still render their fallback. Only offer
	// moments reachable within the forecast of playing a card.
	return slices.DeleteFunc(placeholderSchemas(), func(t Trigger) bool {
		return t.When == onAbility || t.When == onItem || t.When == onFightStart
	})
}

func placeholderSchemas() []Trigger {
	now := slices.DeleteFunc(slices.Concat(ruleFacts, streaks, targetFacts), func(s string) bool { return s == "strength" })
	all := []Trigger{{Values: now, Actions: []string{}}}
	for _, k := range moments {
		all = append(all, Trigger{When: k.when, Values: k.values(anAura), Actions: []string{}})
	}
	for _, w := range asked {
		all = append(all, triggerFor(w, []string{}))
	}
	for _, w := range stoppable {
		all = append(all, Trigger{When: w, Values: interception(w).values(aStop), Actions: []string{}})
	}
	return all
}

func (in *interpreter) checkPlaceholder(p Placeholder) error {
	t, ok := find(placeholderSchemas(), func(t Trigger) bool { return t.When == p.When })
	if !ok || !t.supports(p.Value) {
		return fmt.Errorf("cannot read %q at this time", p.Value)
	}
	if err := in.checkBasis(p.Value); err != nil {
		return err
	}
	if err := p.formula().bounds(); err != nil {
		return err
	}
	return in.checkDisclosure(p)
}

// Offer effect strength only for a source that can actually answer the
// selected hook. Script and rule effects share the compiled hook tables.
func (cat *Catalog) PlaceholderSources() map[When][]EffectID {
	sources := map[When][]EffectID{}
	for _, e := range cat.effects {
		for w := range e.on {
			sources[w] = append(sources[w], e.ID)
		}
		for w := range e.asks {
			sources[w] = append(sources[w], e.ID)
		}
	}
	return sources
}

func (in *interpreter) checkDisclosure(p Placeholder) error {
	m, _ := parseMetric(p.Value)
	if in.auras[m.status].Hidden && !p.Reveal {
		return fmt.Errorf("confirm showing a result from a hidden aura")
	}
	if p.Value == "strength" {
		e, ok := find(in.effects, func(e Effect) bool { return e.ID == p.Effect })
		return invalidIf(!ok || e.on[p.When] == nil && e.asks[p.When] == nil, "choose an effect with this trigger")
	}
	return invalidIf(p.Effect != "", "only strength can name an effect")
}

// Image text is the alternative for readers without art, never painted
// alongside the image. Values retain their key for per-copy evaluation.
func (p Placeholder) span() Span {
	s := Span{Text: p.Fallback, Image: p.Image}
	if p.Image == "" {
		s.key = p.ID
	}
	return s
}
