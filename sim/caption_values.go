package sim

import (
	"slices"
	"strconv"
)

// A forecast already runs the command on a private fight. Observe just the
// requested moments there, never simulate a second play from a fact reader.
// Values are frozen on first occurrence, including zero and lethal hits.
type captionProbe struct {
	card    Card
	aim     Subject
	pending map[When][]Placeholder
	values  map[string]string
}

func (f *Fight) captionFor(c Command) *captionProbe {
	if c.Kind != PlayCard || len(f.Catalog.placeholders) == 0 {
		return nil
	}
	card := CardByNumber(f.Hand, c.Num)
	k := f.kind(card)
	if !k.Words().live() && !k.Critical.live() {
		return nil
	}
	probe := &captionProbe{card: card, aim: f.playedTarget(card, c.Target), pending: map[When][]Placeholder{}, values: map[string]string{}}
	probe.watch(f, k.Words())
	probe.watch(f, k.Critical)
	probe.observe(f, "", moment{candidate: card, them: probe.aim})
	return probe
}

// Bound extra fact reads in large, script-generated descriptions.
func countLive(d Description) int {
	n := 0
	for _, s := range d {
		if s.key != "" {
			n++
		}
	}
	return n
}

func (d Description) live() bool {
	return slices.ContainsFunc(d, func(s Span) bool { return s.key != "" })
}

func (p *captionProbe) watch(f *Fight, d Description) {
	for _, s := range d {
		if s.key != "" {
			word := f.Catalog.placeholders[s.key]
			p.pending[word.When] = append(p.pending[word.When], word)
		}
	}
}

// An unaimed card has no implicit rank-one target. For an aimed sweep,
// ignore collateral hits even if they were resolved before the selected one.
func (p *captionProbe) observe(f *Fight, w When, m moment) {
	if p == nil || len(p.pending[w]) == 0 || f.uncertain {
		return
	}
	if p.aim != You && m.them != You && m.them != p.aim {
		return
	}
	if m.candidate.ID != "" && m.candidate.Num != p.card.Num {
		return
	}
	p.capture(f, w, m)
}

func (p *captionProbe) capture(f *Fight, w When, m moment) {
	// Stop watching resolved facts. Repeated tokens share one read and
	// later hits cannot overwrite the first (even if its value was zero).
	p.pending[w] = slices.DeleteFunc(p.pending[w], func(word Placeholder) bool {
		if p.values[word.ID] != "" {
			return true
		}
		if !word.available(f, m) {
			return false
		}
		p.values[word.ID] = word.number(f, m)
		return true
	})
}

func (p Placeholder) available(f *Fight, m moment) bool {
	if !p.Reveal && f.Catalog.auras[m.aura].Hidden {
		return false
	}
	if p.Effect != "" {
		return p.Effect == m.effect
	}
	return m.them != You || !requiresTarget(p.Value)
}

func (p Placeholder) number(f *Fight, m moment) string {
	n := p.read(f, m)
	return strconv.Itoa(p.formula().calculate(amountInput(n)))
}

func (p Placeholder) read(f *Fight, m moment) int {
	// Role and tag queries normally include every aura. Card text may only
	// expose those hidden contributions with the author's explicit opt-in.
	if metric, ok := parseMetric(p.Value); ok && !p.Reveal && (metric.tag != "" || metric.kind == "offensive" || metric.kind == "defensive") {
		return metric.value(f, m, false)
	}
	return f.ruleValue(p.Value, m)
}

// Keep the catalog's fallback spans unchanged. Card faces and critical
// captions may be shared across several copies and deferred target previews.
func (d Description) filled(values map[string]string) Description {
	copy := slices.Clone(d)
	for i, s := range copy {
		if n, ok := values[s.key]; ok {
			copy[i].Text = n
		}
	}
	return copy
}

func (f *Fight) liveWords(card Card, d Description) Description {
	if !d.live() {
		return d
	}
	probe := captionProbe{pending: map[When][]Placeholder{}, values: map[string]string{}}
	probe.card = card
	probe.watch(f, d)
	probe.observe(f, "", moment{candidate: card})
	return d.filled(probe.values)
}

func (f *Fight) DescribeCritical(card Card) Description {
	return f.liveWords(card, f.kind(card).Critical)
}

func (p *captionProbe) finish(f *Fight, out *Prediction) {
	if p == nil {
		return
	}
	if len(out.Words) == 0 || !f.kind(p.card).Targeted {
		out.Words = f.Describe(p.card)
	}
	out.Words = out.Words.filled(p.values)
	out.Critical = f.kind(p.card).Critical.filled(p.values)
}

func (c CardKind) HasLiveText() bool { return c.Description.live() || c.Critical.live() }

// Custom distinguishes literal authored spacing around standalone images
// and values from the compact legacy number-and-symbol layout.
func (d Description) Custom() bool {
	return slices.ContainsFunc(d, func(s Span) bool { return s.Image != "" || s.key != "" })
}
