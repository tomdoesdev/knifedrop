package sim

import "slices"

// ActionSpec describes one Lua combat call. The loader and authoring tools
// share its argument order, defaults and options. Labels belong to the editor.
type ActionSpec struct {
	Args     []ActionArg `json:"args"`
	Target   string      `json:"target,omitempty"` // "selected" accepts a target override
	Discount bool        `json:"discount,omitempty"`
	Movement bool        `json:"movement,omitempty"` // accepts a trailing allow_immobilized
}

// Key names a value across calls with different argument positions. Only a
// scalable argument can be multiplied by a formula or replaced by a check.
type ActionArg struct {
	Key      string `json:"key"`
	Kind     string `json:"kind"`
	Optional bool   `json:"optional,omitempty"`
	Scale    bool   `json:"scale,omitempty"`
}

// The Lua word, its syntax and its implementation live in one registry.
type deedBuilder struct {
	ActionSpec
	build func(*given) deed
}

// DescribeAction returns an independent copy so an editor can prepare a
// draft without changing the grammar of subsequent content loads.
func DescribeAction(name string) (ActionSpec, bool) {
	op, ok := deeds[name]
	if !ok {
		return ActionSpec{}, false
	}
	spec := op.ActionSpec
	spec.Args = append([]ActionArg{}, spec.Args...)
	return spec, true
}

func (s ActionSpec) canScale() bool {
	return slices.ContainsFunc(s.Args, func(a ActionArg) bool { return a.Scale })
}

func identifier(kind string) ActionArg { return ActionArg{Key: kind, Kind: kind} }
func number(key string) ActionArg      { return ActionArg{Key: key, Kind: "number"} }
func scaled(key string) ActionArg      { return ActionArg{Key: key, Kind: "number", Scale: true} }
func optional(arg ActionArg) ActionArg { arg.Optional = true; return arg }

func withArgs(args ...ActionArg) ActionSpec { return ActionSpec{Args: args} }
func moveArgs(args ...ActionArg) ActionSpec { return ActionSpec{Args: args, Movement: true} }
func handArgs(args ...ActionArg) ActionSpec { return ActionSpec{Args: args, Discount: true} }

// The short Lua calls for areas and ranks keep their own combat semantics.
// A rank range comes before the same arguments as a single-target call.
func (s ActionSpec) to(target string) ActionSpec {
	s.Target = target
	if target == "ranks" {
		s.Args = slices.Concat([]ActionArg{{Key: "from_rank", Kind: "rank"}, {Key: "to_rank", Kind: "rank"}}, s.Args)
	}
	return s
}

var (
	damageTypeArg = optional(identifier("damage_type"))
	cardArg       = identifier("card")
	hitArgs       = withArgs(scaled("damage"), optional(number("times")), damageTypeArg)
	giftArgs      = withArgs(identifier("aura"), optional(scaled("stacks")), ActionArg{Key: "until", Kind: "term", Optional: true})
	drawArgs      = handArgs(scaled("cards"))
)
