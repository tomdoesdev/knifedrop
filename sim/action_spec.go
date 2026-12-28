package sim

import (
	"fmt"
	"maps"
	"slices"
)

// ActionSpec describes one Lua combat call. The loader and authoring tools
// share its argument order, defaults and options. Labels belong to the editor.
type ActionSpec struct {
	owners                []owner
	timing                When
	needsSize, needsEnemy bool
	requiresHook          bool
	Sign                  string      `json:"sign,omitempty"`
	Args                  []ActionArg `json:"args"`
	Target                string      `json:"target,omitempty"` // "selected" accepts a target override
	Discount              bool        `json:"discount,omitempty"`
	Movement              bool        `json:"movement,omitempty"` // accepts a trailing allow_immobilized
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
	spec.owners = slices.Clone(spec.owners)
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

// An action can require a particular owner or a particular event. Use
// the same constraints when loading Lua and building the trigger picker.
func (s ActionSpec) forOwners(allowed ...owner) ActionSpec {
	s.owners = allowed
	return s
}

// A reaction may act on the aura holder or a previous hit, with no
// interpretation as a direct card, item or ability action.
func (s ActionSpec) inHook() ActionSpec {
	s.requiresHook = true
	return s
}

func (op *deedBuilder) on(when When) *deedBuilder {
	op.timing = when
	return op
}

func (s ActionSpec) scope(name string, k momentKind, of owner) error {
	switch {
	case len(s.owners) > 0 && !slices.Contains(s.owners, of):
		return fmt.Errorf("%s is only for %s", name, s.owners[0])
	case of == aStart && !slices.Contains(s.owners, aStart):
		return fmt.Errorf("%s cannot run before the deck is shuffled", name)
	case of == aUse && s.requiresHook:
		return fmt.Errorf("%s can't be used here", name)
	case s.timing != "" && k.when != s.timing:
		return fmt.Errorf("%s is only for %s", name, s.timing)
	case s.needsEnemy && k.nobody:
		return fmt.Errorf("%s needs an enemy, and this isn't about one", name)
	case s.needsSize && k.size == "":
		return fmt.Errorf("%s needs an event amount", name)
	}
	return nil
}

// HookSpec describes the context available to an authored aura. Modifiers
// take an amount, while reactions and interceptors take action lists.
type HookSpec struct {
	Card     bool
	Target   bool
	Size     bool
	Modifier bool
	Stop     bool
	Actions  []string `json:",omitempty"`
	Values   []string `json:",omitempty"`
}

// AuraHooks gives editors the same set of triggers and operations that
// readHooks accepts. An editor can choose a subset of these operations.
func AuraHooks() map[When]HookSpec {
	hooks := make(map[When]HookSpec)
	for _, k := range moments {
		hooks[k.when] = k.describe(anAura)
	}
	for _, w := range asked {
		hooks[w] = HookSpec{Card: true, Modifier: true, Size: w.hasSize()}
	}
	for _, w := range stoppable {
		hooks[w] = interception(w).describe(aStop)
	}
	hooks[beforeFight] = momentKind{when: beforeFight, nobody: true}.describe(aStart)
	return hooks
}

// Enemy interceptions can refer to the holder. Player-only interceptions
// have no enemy to aim at, even when an attack prompted the effect.
func interception(w When) momentKind {
	switch w {
	case beforeLock, beforeAgain, beforeWaiting, beforeFade, beforeTrampled:
		return momentKind{when: w, nobody: true}
	}
	return momentKind{when: w}
}

func (k momentKind) describe(of owner) HookSpec {
	h := HookSpec{Card: slices.Contains(usable, k.when) || of == aStop, Target: !k.nobody, Size: k.size != "", Stop: of == aStop, Values: k.values(of)}
	for _, name := range every(deeds) {
		if deeds[name].scope(name, k, of) == nil {
			h.Actions = append(h.Actions, name)
		}
	}
	return h
}

// ActionOptions groups the shared choices used across every card, ability
// and reaction editor. Copies isolate the game's registries from callers.
type ActionOptions struct {
	Use     HookSpec
	Targets []ActionTarget
	Stats   []Stat
	Filters []Shape
	Metrics map[string]MetricSpec
	Endings map[Until]string
	Damage  []DamageType
	Ranks   int
}

// CombatOptions returns an isolated schema even for nested subject lists.
func CombatOptions() ActionOptions {
	options := ActionOptions{
		Use: momentKind{when: onUse}.describe(aUse), Targets: slices.Clone(aims),
		Stats: slices.Clone(stats), Filters: slices.Clone(discountFilters),
		Metrics: maps.Clone(metrics), Endings: maps.Clone(untils),
		Damage: slices.Clone(damageTypes), Ranks: Ranks,
	}
	for name, spec := range options.Metrics {
		spec.Subjects = slices.Clone(spec.Subjects)
		options.Metrics[name] = spec
	}
	return options
}

// ActionNames includes calls reserved for other tools such as monster plans.
func ActionNames() []string { return every(deeds) }
