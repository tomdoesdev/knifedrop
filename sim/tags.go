package sim

import (
	"fmt"
	"regexp"
	"slices"

	lua "github.com/yuin/gopher-lua"
)

// Tags are author metadata, not card keywords or player-visible labels.
// Keep the catalog's slices private even when a definition is copied into a view.
type definitionTags []string

func (t definitionTags) HasTag(tag string) bool { return slices.Contains(t, tag) }
func (t definitionTags) Tags() []string         { return slices.Clone([]string(t)) }

var tagName = regexp.MustCompile(`^[a-z][a-z0-9_]{0,39}$`)

// DefinitionTags validates both Lua and Builder input. Order is the author's
// choice but repeating a tag must never multiply its contribution.
func DefinitionTags(names []string) ([]string, error) {
	var tags []string
	for _, name := range names {
		if !tagName.MatchString(name) {
			return nil, fmt.Errorf("invalid tag %q: start with a lowercase letter and use up to 40 lowercase letters, digits or underscores", name)
		}
		if slices.Contains(tags, name) {
			continue
		}
		if len(tags) >= 24 {
			return nil, fmt.Errorf("choose at most 24 tags per definition")
		}
		tags = append(tags, name)
	}
	return tags, nil
}

func (d *definition) readTags() definitionTags {
	var names []string
	d.each("tags", func(k, v lua.LValue) {
		text, ok := v.(lua.LString)
		d.reject(!ok || k != lua.LNumber(len(names)+1), "tags must be a list of names")
		names = append(names, string(text))
	})
	tags, err := DefinitionTags(names)
	if err != nil {
		d.fail("%v", err)
	}
	return tags
}

// Effects are copied into aura parts. Read their definition directly so a
// tag is discoverable even before the effect has a single attachment.
func (id EffectID) Tags(cat *Catalog) []string {
	e, _ := find(cat.effects, func(e Effect) bool { return e.ID == id })
	return e.Tags()
}

// TagChoices is scoped to the compiled workspace. A debug overlay can use
// game definitions, but game authors never see debug-only suggestions.
func (cat *Catalog) TagChoices() map[string][]string {
	tags := map[string][]string{"aura": {}, "effect": {}}
	for _, e := range cat.effects {
		tags["effect"] = append(tags["effect"], e.definitionTags...)
	}
	for _, id := range cat.AuthorableAuras() {
		tags["aura"] = append(tags["aura"], cat.auras[id].definitionTags...)
	}
	for kind, names := range tags {
		slices.Sort(names)
		tags[kind] = slices.Compact(names)
	}
	return tags
}

// Count one contribution per active aura, using the same caps, stacking
// policy and suspended grants as combat. An inline hook has no effect ID.
// Never use owner-private passives as a way to discover a hidden source.
func (f *Fight) tagged(who Subject, kind, tag string, includeHidden bool) int {
	holder := pick(who == You, youHave, theyHave)
	total := 0
	for _, id := range f.activeAuras(who) {
		a := id.Kind(f.Catalog)
		if a.private || a.Hidden && !includeHidden {
			continue
		}
		weight := a.tagWeight(holder, kind, tag)
		if weight > 0 {
			total += weight * f.Stacks(who, id)
		}
	}
	return total
}

// An aura counts once per stack. Its named effects each count at the
// strength this aura grants, subject to their holder restrictions.
func (a Aura) tagWeight(on holder, kind, tag string) int {
	if kind == "aura" {
		return oneIf(a.HasTag(tag))
	}
	return sumOf(a.parts, func(p part) int {
		return countIf(p.ID != "" && p.only.counts(on) && p.HasTag(tag), p.strength)
	})
}

func (f *Fight) AuraTagStacks(who Subject, tag string) int { return f.tagged(who, "aura", tag, true) }
func (f *Fight) EffectTagStrength(who Subject, tag string) int {
	return f.tagged(who, "effect", tag, true)
}
func (f *Fight) HasAuraTag(who Subject, tag string) bool   { return f.AuraTagStacks(who, tag) > 0 }
func (f *Fight) HasEffectTag(who Subject, tag string) bool { return f.EffectTagStrength(who, tag) > 0 }

// These are pure game queries, usable from both actions and read-only
// modifier hooks. Resolve missing subjects just as game:stacks does.
func tagAmount(read func(*Fight, Subject, string) int) lua.LGFunction {
	return func(L *lua.LState) int {
		n := 0
		if who, ok := subject(L, 2); ok {
			n = read(self(L), who, scriptTag(L))
		}
		return answer(L, lua.LNumber(n))
	}
}

func scriptTag(L *lua.LState) string {
	tag := L.CheckString(3)
	if !tagName.MatchString(tag) {
		L.ArgError(3, "expected a tag ID")
	}
	return tag
}
