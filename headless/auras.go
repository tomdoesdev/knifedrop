package headless

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"knifedrop/sim"
)

// Auras is what someone has, or what they should have.
type Auras map[sim.AuraID]Aura

// Aura is how much of one there is. It's written as only a number, unless it also says how
// long it's for.
type Aura struct {
	Stacks int
	sim.Term
}

type wholeAura struct {
	Stacks int `json:"stacks"`
	sim.Term
}

// UnmarshalJSON reads 3, or something like {"stacks": 3, "until": "hit"}.
func (a *Aura) UnmarshalJSON(b []byte) error {
	if json.Unmarshal(b, &a.Stacks) == nil {
		return nil
	}
	var all wholeAura
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(&all); err != nil {
		return err
	}
	if all.Until != "" && !all.Until.Known() {
		return fmt.Errorf("nothing lasts until %q", all.Until)
	}
	*a = Aura(all)
	return nil
}

// MarshalJSON writes it the same way.
func (a Aura) MarshalJSON() ([]byte, error) {
	if a.Term == (sim.Term{}) {
		return json.Marshal(a.Stacks)
	}
	return json.Marshal(wholeAura(a))
}

func (a Aura) String() string {
	b, err := json.Marshal(a)
	if err != nil {
		return err.Error()
	}
	return string(b)
}

// sorted is every ID, in the same order each time.
func (all Auras) sorted() []sim.AuraID { return slices.Sorted(maps.Keys(all)) }

// give starts someone off with some auras.
func give(f *sim.Fight, who sim.Subject, auras Auras) error {
	for _, id := range auras.sorted() {
		if !id.Known(f.Catalog) {
			return fmt.Errorf("there's no aura called %q", id)
		}
		f.SetAura(who, sim.AuraStack{Aura: id, Stacks: auras[id].Stacks, Term: auras[id].Term})
	}
	return nil
}

// lasting is auras you already have as a run starts.
func lasting(cat *sim.Catalog, auras Auras) ([]sim.Lasting, error) {
	var all []sim.Lasting
	for _, id := range auras.sorted() {
		l, err := auras[id].lasting(cat, id)
		if err != nil {
			return nil, err
		}
		all = append(all, l)
	}
	return all, nil
}

func (a Aura) lasting(cat *sim.Catalog, id sim.AuraID) (sim.Lasting, error) {
	if !id.Known(cat) {
		return sim.Lasting{}, fmt.Errorf("there's no aura called %q", id)
	}
	kind := id.Kind(cat)
	if a.Term == (sim.Term{}) {
		a.Term = kind.Usual()
	}
	if !a.Outlasts() {
		return sim.Lasting{}, fmt.Errorf("%s wouldn't outlast a fight, so say what it's until", id)
	}
	if most := kind.MaxStacks; a.Stacks < 1 || a.Stacks > most {
		return sim.Lasting{}, fmt.Errorf("%s has to be from 1 to %d, not %d", id, most, a.Stacks)
	}
	return sim.Lasting{Aura: id, Stacks: a.Stacks, Until: a.Until}, nil
}

// checkAuras compares all of someone's with what they should have. How long each one lasts
// only matters if you've asked.
func (m *mismatches) checkAuras(what string, on []sim.AuraOn, want Auras) {
	if want == nil {
		return
	}
	got := Auras{}
	for _, a := range on {
		got[a.ID] = seen(a, want[a.ID])
	}
	if !maps.Equal(got, want) {
		m.add(what, got, want)
	}
}

// seen is what there is of an aura, leaving out whatever wasn't asked about.
func seen(a sim.AuraOn, want Aura) Aura {
	got := Aura{Stacks: a.Stacks}
	if want.Turns > 0 {
		got.Turns = a.Left
	}
	if want.Until != "" && len(a.Parts) > 0 {
		got.Until = a.Parts[0].Until
	}
	return got
}
