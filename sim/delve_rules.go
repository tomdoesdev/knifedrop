package sim

// Some things are true of any fight on the board, such as arriving tired. The rules only say
// that they've happened, and Lua says which auras that gives someone.
//
// To add one, put it in rulesForYou or rulesForThem, and look for it with ruled where it matters.
const (
	onTired  = "on_tired"  // you're in a fight, with no gap since the last one
	onRested = "on_rested" // you left a gap just before it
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
		in.rules[field] = append(in.rules[field], in.readRowList(d, field, func(r rowDeed) bool { return r.starts == nil || !r.yours })...)
	}
	for _, field := range rulesForThem {
		in.rules[field] = append(in.rules[field], in.readRowList(d, field, func(r rowDeed) bool { return r.starts == nil || r.yours })...)
	}
}

// ruled is the auras that something gives, that many times over.
func ruled(field string, times int, from string) []AuraStack {
	var all []AuraStack
	for _, r := range loaded.rules[field] {
		if n := times * r.n.At(1); n > 0 {
			all = append(all, r.gives(n, from))
		}
	}
	return all
}

// does is what some auras do, in words.
func does(auras []AuraStack, on holder) string {
	var all []string
	for _, a := range auras {
		all = append(all, a.Aura.Kind().words(a.Stacks, on))
	}
	return together(all)
}

// stackedUp is what they're called, and how much of each there is.
func stackedUp(auras []AuraStack) string {
	var all []string
	for _, a := range auras {
		all = append(all, a.Aura.stacked(a.Stacks))
	}
	return together(all)
}

// Resting is what a gap just before a fight does for you.
func Resting() string { return does(ruled(onRested, 1, ""), youHave) }

// Collared is what some collars do to the Keeper.
func Collared(n int) string {
	auras := ruled(onCollar, n, "")
	return "the Keeper has " + stackedUp(auras) + ": " + does(auras, theyHave)
}
