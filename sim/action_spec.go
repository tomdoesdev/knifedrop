package sim

import "slices"

// ActionSpec describes one Lua combat call. The loader and authoring tools
// share its argument order, defaults and options. Labels belong to the editor.
type ActionSpec struct {
	Sign     string      `json:"sign,omitempty"`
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

// A price refers to the Lua operation even when its symbol has a shorter
// name. Declare the mapping at registration to keep the tools in sync.
func (s ActionSpec) shows(sign string) ActionSpec {
	s.Sign = sign
	return s
}

var actionBySign = func() map[string]string {
	names := map[string]string{}
	for name, op := range deeds {
		if op.Sign != "" {
			names[op.Sign] = name
		}
	}
	return names
}()

// ActionName identifies a symbol's operation, or keeps the authored name
// for an aura or a symbol without a corresponding combat action.
func (s Sign) ActionName() string {
	if name, ok := actionBySign[s.Means]; ok && !s.Coin {
		return name
	}
	return s.Means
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

// HookSpec describes the context available to an authored aura. The form
// and loader use the same registry for reaction timing and cancellation.
type HookSpec struct {
	Card     bool // can be active only for the duration of a card
	Target   bool
	Size     bool
	Modifier bool
	Stop     bool
}

// AuraHooks gives editors a fresh description of the hooks available to
// action lists, interceptors and modifiers without exposing engine state.
func AuraHooks() map[When]HookSpec {
	hooks := make(map[When]HookSpec)
	for _, m := range moments {
		hooks[m.when] = HookSpec{Card: slices.Contains(usable, m.when), Target: !m.nobody, Size: m.size != ""}
	}
	for _, w := range asked {
		hooks[w] = HookSpec{Card: true, Modifier: true, Size: w.hasSize()}
	}
	for _, w := range stoppable {
		hooks[w] = HookSpec{Card: true, Stop: true}
	}
	return hooks
}
