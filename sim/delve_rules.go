package sim

// Some things are true of any fight on the board, such as arriving tired. The rules only say
// that they've happened, and Lua says which auras that gives someone.
//
// To add one, put it in rulesForYou or rulesForThem, and look for it with ruled where it matters.
const (
	onTired  = "on_tired"  // you're in a fight, without resting since the last one
	onRested = "on_rested" // you rested just before it
	onDeeper = "on_deeper" // for every level you've gone down, for everyone you fight
	onCollar = "on_collar" // for every collar you've found, for the Keeper
)

var (
	rulesForYou  = []string{onTired, onRested}
	rulesForThem = []string{onDeeper, onCollar}
)

// readRule adds to what's there, so more than one file can have some.
func (in *interpreter) readRule(d *definition) {
	d.text("name") // which is only for whoever's reading the file
	for _, field := range rulesForYou {
		in.rules[field] = append(in.rules[field], in.readRowList(d, field, func(r rowDeed) bool { return r.name != "gain" })...)
	}
	for _, field := range rulesForThem {
		in.rules[field] = append(in.rules[field], in.readRowList(d, field, func(r rowDeed) bool { return r.name != "apply" })...)
	}
}

// ruled is the auras that something gives, that many times over.
func ruled(cat *Catalog, field string, times int, from string) []AuraStack {
	return collect(cat.rules[field], func(r rowDeed) (AuraStack, bool) {
		n := times * r.n.At(1)
		return r.gives(n, from), n > 0
	})
}

// does is what some auras do, in words.
func does(cat *Catalog, auras []AuraStack, on holder) string {
	return together(collect(auras, func(a AuraStack) (string, bool) {
		k := a.Aura.Kind(cat)
		return k.words(a.Stacks, on), !k.Hidden
	}))
}

// stackedUp is what they're called, and how much of each there is.
func stackedUp(cat *Catalog, auras []AuraStack) string {
	return together(collect(auras, func(a AuraStack) (string, bool) {
		return a.Aura.stacked(cat, a.Stacks), !a.Aura.Kind(cat).Hidden
	}))
}

// Collared is what some collars do to the Keeper.
func (cat *Catalog) Collared(n int) string {
	auras := ruled(cat, onCollar, n, "")
	if names := stackedUp(cat, auras); names != "" {
		return "the Keeper has " + names + ": " + does(cat, auras, theyHave)
	}
	return ""
}
