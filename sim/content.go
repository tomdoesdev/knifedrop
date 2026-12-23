package sim

import (
	"cmp"
	"embed"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strings"
	"sync"

	lua "github.com/yuin/gopher-lua"
	"github.com/yuin/gopher-lua/parse"
)

// Everything you play with is written in Lua, except the fights themselves.
// docs/content.md has every field, and the reasons behind the limits on scripts.
//
// This file loads it. The other content files each read one kind of thing.

//go:embed content/*.lua
var contentFiles embed.FS

// content is everything a set of Lua files defines. Lists are in the order
// they're written.
type content struct {
	cards       map[CardID]CardKind // and items
	gear        []GearKind
	classes     []Class
	adventurers []Adventurer
	enemies     map[EnemyID]enemyKind
	auras       map[AuraID]Aura
	effects     []Effect // which is also the order they happen in
	dungeons    []DungeonPlan

	// These are for exploring a row of cards.
	delveCards map[DelveCardID]DelveCardKind
	grounds    map[GroundID]GroundKind
	pairs      []Pair
	delves     []DelvePlan
}

// loaded is the content the game is using. It never changes while you play, but
// a test can swap in its own.
var loaded *content

// The content is built in, so a mistake in it stops the game from starting.
func init() {
	files, err := fs.Sub(contentFiles, "content")
	if err != nil {
		panic(err)
	}
	lib, err := loadLibrary(files)
	if err != nil {
		panic(fmt.Sprintf("sim/content: %v", err))
	}
	loaded = &lib.content

	// The rules name a few things themselves. Looking them up stops the game if
	// they're missing.
	for _, id := range slices.Concat([]CardID{Potion, Ration, Idol, Strain, WellRested}, StartingPack) {
		id.Kind()
	}
	Surprised.Kind()
	Exhausted.Kind()
	emboldened.Kind()
	wellFed.Kind()
	collared.Kind()
	ironKey.Kind()
	for _, id := range needs {
		if !id.Known() {
			panic(fmt.Sprintf("no such effect: %s", id))
		}
	}
	StartingDeck()
	Encounters()
}

// lookup finds what an ID stands for. IDs from outside the rules are checked
// first, so a missing one is a bug.
func lookup[ID ~string, Kind any](kinds map[ID]Kind, id ID, what string) Kind {
	kind, ok := kinds[id]
	if !ok {
		panic(fmt.Sprintf("no such %s: %s", what, id))
	}
	return kind
}

// library is some content, and everything needed to run its scripts.
type library struct {
	content
	files []*lua.FunctionProto
	pool  sync.Pool // of *interpreter, because each can only run one script at a time
}

// interpreter runs Lua. Each has its own copy of every script.
type interpreter struct {
	content // what it has read

	lib     *library
	L       *lua.LState
	limit   *limit
	scripts map[string]*lua.LFunction // by what they belong to, such as "item hook.play"
	where   map[string]string         // the file and line of each definition, such as: card "slash"
	done    bool                      // it has read everything

	// What scripts get to see.
	acts   *lua.LTable // the game, for scripts that change it
	looks  *lua.LTable // the game, for scripts that only answer a question
	enemy  *lua.LTable
	moment *lua.LTable
}

// loadLibrary reads every Lua file in a folder. The error says where to look.
func loadLibrary(files fs.FS) (*library, error) {
	paths, err := fs.Glob(files, "*.lua")
	if err != nil {
		return nil, err
	}
	// Auras are made of effects, and everything else can use auras.
	first := []string{"auras.lua", "effects.lua"}
	slices.SortStableFunc(paths, func(a, b string) int {
		return cmp.Compare(slices.Index(first, b), slices.Index(first, a))
	})
	lib := &library{}
	for _, path := range paths {
		text, err := fs.ReadFile(files, path)
		if err != nil {
			return nil, err
		}
		chunk, err := parse.Parse(strings.NewReader(string(text)), path)
		if err != nil {
			return nil, err
		}
		proto, err := lua.Compile(chunk, path)
		if err != nil {
			return nil, err
		}
		lib.files = append(lib.files, proto)
	}
	in, err := lib.interpreter()
	if err != nil {
		return nil, err
	}
	lib.content = in.content
	lib.pool.Put(in)
	return lib, nil
}

// interpreter starts another copy of Lua, and runs every file in it.
func (lib *library) interpreter() (*interpreter, error) {
	in := &interpreter{
		content: content{cards: map[CardID]CardKind{}, enemies: map[EnemyID]enemyKind{}, auras: map[AuraID]Aura{},
			delveCards: map[DelveCardID]DelveCardKind{}, grounds: map[GroundID]GroundKind{}},
		lib: lib, L: lua.NewState(lua.Options{SkipOpenLibs: true}), limit: newLimit(),
		scripts: map[string]*lua.LFunction{}, where: map[string]string{},
	}
	in.L.SetContext(in.limit)
	in.addDefinitions()
	in.addGlobals()
	for _, file := range lib.files {
		in.limit.used = 0
		in.L.Push(in.L.NewFunctionFromProto(file))
		if err := in.L.PCall(0, 0, nil); err != nil {
			return nil, plain(err)
		}
	}
	in.done = true

	for _, name := range slices.Sorted(maps.Keys(in.scripts)) {
		if err := remembersNothing(in.scripts[name], map[*lua.LFunction]bool{}); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
	}
	return in, in.check()
}

// addDefinitions adds the functions that the files are made of.
func (in *interpreter) addDefinitions() {
	define := func(kind string, taken map[string]bool, read func(*definition)) {
		in.L.SetGlobal(kind, in.L.NewFunction(func(L *lua.LState) int {
			if in.done {
				L.RaiseError("a script can't define anything new, such as this %s", kind)
			}
			d := &definition{L: L, fields: L.CheckTable(1), read: map[string]bool{}, kind: kind, what: kind}
			d.id = d.text("id")
			d.what = called(kind, d.id)
			d.need("id", "name")
			if taken[d.id] {
				d.fail("there are two of these")
			}
			taken[d.id], in.where[d.what] = true, L.Where(1)
			read(d)
			d.finish()
			return 0
		}))
	}
	unique := func() map[string]bool { return map[string]bool{} }

	define("effect", unique(), func(d *definition) { in.effects = append(in.effects, in.readEffect(d)) })
	define("aura", unique(), func(d *definition) { in.auras[AuraID(d.id)] = in.readAura(d) })
	cards := unique() // items share these, because both can be in your hand
	define("card", cards, func(d *definition) { in.cards[CardID(d.id)] = in.readCard(d) })
	define("item", cards, func(d *definition) { in.cards[CardID(d.id)] = in.readItem(d) })
	define("gear", unique(), func(d *definition) { in.gear = append(in.gear, readGear(d)) })
	define("class", unique(), func(d *definition) { in.classes = append(in.classes, readClass(d)) })
	define("adventurer", unique(), func(d *definition) { in.adventurers = append(in.adventurers, in.readAdventurer(d)) })
	define("enemy", unique(), func(d *definition) { in.enemies[EnemyID(d.id)] = in.readEnemy(d) })
	define("dungeon", unique(), func(d *definition) { in.dungeons = append(in.dungeons, readDungeon(d)) })
	define("delve_card", unique(), func(d *definition) { in.delveCards[DelveCardID(d.id)] = in.readDelveCard(d) })
	define("delve_ground", unique(), func(d *definition) { in.grounds[GroundID(d.id)] = in.readGround(d) })
	define("delve_pair", unique(), func(d *definition) { in.pairs = append(in.pairs, in.readPair(d)) })
	define("delve", unique(), func(d *definition) { in.delves = append(in.delves, readDelve(d)) })
}

// addGlobals adds the little else that a file or script can use.
func (in *interpreter) addGlobals() {
	L := in.L
	in.acts = view(L, "game", gameFields, actions, "")
	in.looks = view(L, "game", gameFields, questions, "this script can only look")
	in.enemy = view(L, "me", enemyFields, nil, "")
	in.moment = view(L, "aura", momentFields, nil, "")
	L.SetGlobal("math", &lua.LUserData{Metatable: view[any](L, "math", nil, mathFunctions, "")})
	L.SetMetatable(L.Get(lua.GlobalsIndex), L.SetFuncs(L.NewTable(), map[string]lua.LGFunction{
		"__index": func(L *lua.LState) int {
			L.RaiseError("there's nothing called %q", L.CheckString(2))
			return 0
		},
		"__newindex": func(L *lua.LState) int {
			L.RaiseError("%q needs to be local", L.CheckString(2))
			return 0
		},
	}))
}

// called is how errors name a definition, such as: card "slash".
func called(kind, id string) string { return fmt.Sprintf("%s %q", kind, id) }

// check looks at how everything fits together, once it's all been read, because
// the files can be in any order.
func (in *interpreter) check() error {
	wrong := func(what, format string, args ...any) error {
		return fmt.Errorf("%s %s%s", in.where[what], what, fmt.Sprintf(format, args...))
	}
	if name, err := in.checkGear(); err != nil {
		return wrong(name, ": %v", err)
	}
	for _, id := range slices.Sorted(maps.Keys(in.cards)) {
		if c := in.cards[id]; !c.Item() && !c.Negative() && !c.Lasts && c.Slot == "" {
			return wrong(called("card", string(id)), " isn't on any gear, or for any class")
		}
	}
	for _, id := range slices.Sorted(maps.Keys(in.auras)) {
		if card := in.auras[id].card; card != "" && !in.cards[card].Negative() {
			return wrong(called("aura", string(id)), ": there's no negative card called %q", card)
		}
	}
	for _, a := range in.adventurers {
		if !slices.ContainsFunc(in.classes, func(c Class) bool { return c.ID == a.Class }) {
			return wrong(called("adventurer", string(a.ID)), ": there's no class called %q", a.Class)
		}
		for _, id := range a.Belt {
			if !in.cards[id].Item() {
				return wrong(called("adventurer", string(a.ID)), ": there's no item called %q", id)
			}
		}
	}
	for _, id := range slices.Sorted(maps.Keys(in.enemies)) {
		for i, m := range in.enemies[id].plan {
			if m.Card != "" && !in.cards[m.Card].Negative() {
				return wrong(called("enemy", string(id)), ", step %d: there's no negative card called %q", i+1, m.Card)
			}
		}
	}
	for _, k := range in.dungeons {
		if err := in.checkDungeon(k); err != nil {
			return wrong(called("dungeon", k.ID), ", %v", err)
		}
	}
	if name, err := in.checkDelves(); err != nil {
		return wrong(name, ": %v", err)
	}
	return nil
}
