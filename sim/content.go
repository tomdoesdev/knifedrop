package sim

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"slices"
	"strings"
	"sync"

	lua "github.com/yuin/gopher-lua"
	"github.com/yuin/gopher-lua/parse"
)

// Everything you play with is written in Lua.
// docs/content.md links each kind to its reader and explains the script limits.
//
// This file loads it. The other content files each read one kind of thing.

// content is everything a set of Lua files defines. Lists are in the order
// they're written, with the files in order of their paths.
type content struct {
	placeholders map[string]Placeholder
	listeners    map[When]map[AuraID][]reaction
	cards        map[CardID]CardKind // and items
	classes      []Class
	fragments    map[FragmentID]Fragment
	chains       []Chain
	adventurers  []Adventurer
	abilities    []ability
	enemies      map[EnemyID]enemyKind
	auras        map[AuraID]Aura
	enchantments map[EnchantmentID]Enchantment
	dieKinds     map[DieKindID]DieKind
	effects      []Effect // in the order they happen, which putInOrder works out

	// These are for the board.
	delveCards    map[DelveCardID]DelveCardKind
	standingCards map[CardID]DelveCardID
	stops         map[StopID]StopKind
	tools         map[string]StackTool // exploration equipment shares item IDs with combat gear
	pairs         []Pair
	delves        []DelvePlan
	rules         map[string][]rowDeed // what every fight starts with, by when. delve_rules.go has them

	overexertion overexertion
}

// Version identifies the shipped Lua program used for saves and recordings.
func (lib *Catalog) Version() string { return lib.version }

// Compile builds a self-contained catalog from Lua definitions.
// Debug files participate in validation but never change the shipped version.
func Compile(files fs.FS, debug ...fs.FS) (*Catalog, error) {
	lib, err := loadLibrary(files, debug...)
	return lib.checked(err)
}

// CompilePrototype adds something you can play for a while and come back to. Its rules count towards the version, so a
// fight can't carry on under different ones.
func CompilePrototype(files, prototype fs.FS) (*Catalog, error) {
	lib, err := loadLibrary(files, prototype)
	if err == nil {
		lib.version += "+" + lib.overlay
	}
	return lib.checked(err)
}

func (lib *Catalog) checked(err error) (*Catalog, error) {
	if err != nil {
		return nil, err
	}
	if err := lib.checkRules(); err != nil {
		return nil, err
	}
	return lib, nil
}

// checkRules looks for the few things that the rules can't do without.
func (c content) checkRules() error {
	if _, ok := c.cards[Strain]; !ok {
		return fmt.Errorf("the rules need a card or an item called %q", Strain)
	}
	if _, ok := c.dieKinds[PlainDie]; !ok {
		return fmt.Errorf("the rules need a die called %q", PlainDie)
	}
	if c.overexertion.leaves == 0 {
		return errors.New("the rules need an overexertion, which says how much exertion locks")
	}
	hasRule := func(field string) bool { return c.rules[field] != nil }
	if field, ok := lacking(slices.Concat(rulesForYou, rulesForThem), hasRule); ok {
		return fmt.Errorf("the rules need a delve_rule with %s", field)
	}
	return c.checkChoices()
}

func (c content) hasEffect(id EffectID) bool {
	return slices.ContainsFunc(c.effects, func(e Effect) bool { return e.ID == id })
}

func (c content) effectNamed(id EffectID) string {
	e, _ := find(c.effects, func(e Effect) bool { return e.ID == id })
	return e.Name
}

// lacking is the first ID that isn't there, if any aren't.
func lacking[ID ~string](ids []ID, has func(ID) bool) (ID, bool) {
	return find(ids, func(id ID) bool { return !has(id) })
}

// checkChoices makes sure there's something to start a run with.
func (c content) checkChoices() error {
	if len(c.adventurers) == 0 || len(c.delves) == 0 {
		return errors.New("there has to be at least one adventurer, and one delve")
	}
	if class, ok := find(c.classes, func(each Class) bool { return !each.debug && len(c.fragmentsOf(each.ID)) < offered }); ok {
		return fmt.Errorf("class %q needs at least %d fragments, so that there's always something to choose", class.ID, offered)
	}
	for _, card := range c.cards {
		if card.offerableMemory() {
			return nil
		}
	}
	return errors.New("there has to be a card that suits someone, or there'd be nothing in an unknown memory")
}

// luaFiles is the path of every Lua file, however deep, in the same order on every computer.
func luaFiles(files fs.FS) ([]string, error) {
	var paths []string
	err := fs.WalkDir(files, ".", func(file string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && path.Ext(file) == ".lua" {
			paths = append(paths, file)
		}
		return err
	})
	return paths, err
}

// contentID is any kind of ID that content can define.
type contentID interface {
	~string
	Known(*Catalog) bool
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

// Catalog owns one immutable set of definitions and its Lua interpreter pool.
// Runs may share a catalog. IDs and saved data carry no process-wide bindings.
type Catalog struct {
	content
	version string
	overlay string // the version of everything that was added to the game's files
	files   []*lua.FunctionProto
	shipped int // how many of the files are the game's. The rest are for testing
	spare   spares
}

// spares are the interpreters that aren't busy. Each can only run one script at a time, and
// starting another is slow. So it keeps them all, which a sync.Pool wouldn't.
type spares struct {
	sync.Mutex
	all []*interpreter
}

// take is nil if they're all busy.
func (s *spares) take() *interpreter {
	s.Lock()
	defer s.Unlock()
	if len(s.all) == 0 {
		return nil
	}
	last := len(s.all) - 1
	in := s.all[last]
	s.all = s.all[:last]
	return in
}

func (s *spares) put(in *interpreter) {
	s.Lock()
	defer s.Unlock()
	s.all = append(s.all, in)
}

// interpreter runs Lua. Each has its own copy of every script.
type interpreter struct {
	content // what it has read

	lib     *Catalog
	L       *lua.LState
	limit   *limit
	scripts map[string]*lua.LFunction // by what they belong to, such as "item hook.on_use"
	written []*definition             // everything in the files, until it's read
	where   map[string]string         // the file and line of each definition, such as: card "punch"
	done    bool                      // it has read everything
	debug   bool                      // what's being defined is only for testing

	promised []promise // deeds that name something, to check once everything's been read

	// What scripts get to see.
	acts   *lua.LTable // the game, for scripts that change it
	looks  *lua.LTable // the game, for scripts that only answer a question
	enemy  *lua.LTable
	moment *lua.LTable

	// And for scripts that aren't about a fight.
	row     *lua.LTable // the board, for a dungeon's hooks and a prize's
	you     *lua.LTable
	victory *lua.LTable // a fight you've won
	offer   *lua.LTable // something you could buy
}

// loadLibrary reads every Lua file in a folder. The error says where to look.
func loadLibrary(files fs.FS, debug ...fs.FS) (*Catalog, error) {
	lib := &Catalog{}
	version, err := lib.compile(files)
	if err != nil {
		return nil, err
	}
	lib.shipped, lib.version = len(lib.files), version
	for _, more := range debug {
		version, err := lib.compile(more)
		if err != nil {
			return nil, err
		}
		lib.overlay += version
	}
	in, err := lib.interpreter()
	if err != nil {
		return nil, err
	}
	lib.content = in.content
	lib.observeHooks()
	lib.spare.put(in)
	if err := lib.content.checkStairs(); err != nil {
		return nil, err
	}
	return lib, nil
}

// Hash the compiled program in execution order. Formatting and comments
// cannot invalidate a combat replay, while changes inside a hook still can.
func (lib *Catalog) compile(files fs.FS) (string, error) {
	paths, err := luaFiles(files)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	for _, path := range paths {
		text, err := fs.ReadFile(files, path)
		if err != nil {
			return "", err
		}
		proto, err := compileFile(text, path)
		if err != nil {
			return "", err
		}
		writeProgram(h, proto)
		lib.files = append(lib.files, proto)
	}
	return hex.EncodeToString(h.Sum(nil))[:12], nil
}

// Lua also stores source paths, line numbers and local names on a function.
// Only the executable fields, constants and nested functions affect replay.
func writeProgram(w io.Writer, fn *lua.FunctionProto) {
	fmt.Fprintf(w, "%d %d %d %d %v %d %d\n", fn.NumUpvalues, fn.NumParameters, fn.IsVarArg,
		fn.NumUsedRegisters, fn.Code, len(fn.Constants), len(fn.FunctionPrototypes))
	for _, v := range fn.Constants {
		fmt.Fprintf(w, "%T %#v\n", v, v)
	}
	for _, child := range fn.FunctionPrototypes {
		writeProgram(w, child)
	}
}

func compileFile(text []byte, path string) (*lua.FunctionProto, error) {
	chunk, err := parse.Parse(bytes.NewReader(text), path)
	if err != nil {
		return nil, err
	}
	fn, err := lua.Compile(chunk, path)
	if err != nil {
		return nil, err
	}
	return fn, rejectWrites(fn, lua.OP_SETGLOBAL)
}

// declarations evaluates Lua before the readers consume and discard the tables.
// Tests inspect the same values the game sees, including computed fields.
func (lib *Catalog) declarations() (*interpreter, error) {
	in := &interpreter{
		content: content{placeholders: map[string]Placeholder{}, cards: map[CardID]CardKind{}, enemies: map[EnemyID]enemyKind{}, auras: map[AuraID]Aura{}, fragments: map[FragmentID]Fragment{},
			enchantments: map[EnchantmentID]Enchantment{}, dieKinds: map[DieKindID]DieKind{},
			rules: map[string][]rowDeed{}, delveCards: map[DelveCardID]DelveCardKind{}, stops: map[StopID]StopKind{}, tools: map[string]StackTool{}},
		lib: lib, L: lua.NewState(lua.Options{SkipOpenLibs: true}), limit: newLimit(),
		scripts: map[string]*lua.LFunction{}, where: map[string]string{},
	}
	in.L.SetContext(in.limit)
	in.addDefinitions()
	in.addGlobals()
	for i, file := range lib.files {
		in.limit.used, in.debug = 0, i >= lib.shipped
		in.L.Push(in.L.NewFunctionFromProto(file))
		if err := in.L.PCall(0, 0, nil); err != nil {
			return nil, plain(err)
		}
	}
	return in, nil
}

// interpreter starts another copy of Lua, and runs every file in it.
func (lib *Catalog) interpreter() (*interpreter, error) {
	in, err := lib.declarations()
	if err != nil {
		return nil, err
	}
	if err := in.readAll(); err != nil {
		return nil, err
	}
	in.done = true

	for _, name := range every(in.scripts) {
		if err := remembersNothing(in.scripts[name], map[*lua.LFunction]bool{}); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
	}
	return in, in.check()
}

// kinds is each kind of definition, and what reads it.
func (in *interpreter) kinds() map[string]func(*definition) {
	return map[string]func(*definition){
		"placeholder": in.readPlaceholder,
		"effect":      func(d *definition) { in.effects = append(in.effects, in.readEffect(d)) },
		"aura":        func(d *definition) { in.auras[AuraID(d.id)] = in.readAura(d) },
		"card":        func(d *definition) { in.cards[CardID(d.id)] = in.readCard(d) },
		"item":        in.registerItem,
		"class":       func(d *definition) { in.classes = append(in.classes, in.readClass(d)) },
		"fragment":    func(d *definition) { in.fragments[FragmentID(d.id)] = in.readFragment(d) },
		"enchantment": func(d *definition) { in.enchantments[EnchantmentID(d.id)] = in.readEnchantment(d) },
		"die":         func(d *definition) { in.dieKinds[DieKindID(d.id)] = in.readDieKind(d) },
		"chain":       func(d *definition) { in.chains = append(in.chains, readChain(d)) },
		"ability":     func(d *definition) { in.abilities = append(in.abilities, in.readAbility(d, d.id)) },
		"adventurer":  func(d *definition) { in.adventurers = append(in.adventurers, in.readAdventurer(d)) },
		"enemy":       func(d *definition) { in.enemies[EnemyID(d.id)] = in.readEnemy(d) },
		"delve_card":  func(d *definition) { in.delveCards[DelveCardID(d.id)] = in.readDelveCard(d) },
		"delve_stop": func(d *definition) {
			k := in.readStop(d)
			in.stops[k.ID], in.delveCards[DelveCardID(k.ID)] = k, k.card(d.debug)
		},
		"delve_pair":   func(d *definition) { in.pairs = append(in.pairs, in.readPair(d)) },
		"delve_rule":   in.readRule,
		"overexertion": in.readOverexertion,
		"delve":        func(d *definition) { in.delves = append(in.delves, in.readDelve(d)) },
	}
}

// addDefinitions adds the functions that the files are made of. They only keep what they're
// given, so that the files can be in any order.
func (in *interpreter) addDefinitions() {
	for kind := range in.kinds() {
		in.L.SetGlobal(kind, in.L.NewFunction(func(L *lua.LState) int {
			if in.done {
				L.RaiseError("a script can't define anything new, such as this %s", kind)
			}
			in.written = append(in.written, &definition{L: L, fields: L.CheckTable(1), read: map[string]lua.LValueType{}, kind: kind, what: kind, where: L.Where(1), debug: in.debug})
			return 0
		}))
	}
}

// groupDefinitions expands paired statuses in source order. The extra
// declaration then participates in every normal aura validation pass.
func (in *interpreter) groupDefinitions() map[string][]*definition {
	groups := map[string][]*definition{}
	for _, d := range in.written {
		group := "the rest"
		if slices.Contains([]string{"effect", "aura", "placeholder", "ability", "class", "adventurer", "item", "enchantment", "die"}, d.kind) {
			group = d.kind
		}
		groups[group] = append(groups[group], d)
		if d.kind == "effect" && d.has("aura") {
			groups["aura"] = append(groups["aura"], d.matchingAura())
		}
	}
	in.written = nil
	return groups
}

// readAll reads what the files defined. Auras are made of effects, and everything else can
// use auras, so those go first, wherever they were written. A card can cost an enchantment, so dice come before cards. Equipment and
// abilities can name cards when generating their wording. Resolve those
// after cards, then fill the slot of each class and adventurer in roster order.
func (in *interpreter) readAll() error {
	groups := in.groupDefinitions()
	taken := map[string]bool{}
	if err := in.readEach(groups["effect"], taken); err != nil {
		return err
	}
	if err := in.putInOrder(); err != nil {
		return err
	}
	in.hideGrantDescriptions(groups["aura"])
	if err := in.readEach(groups["aura"], taken); err != nil {
		return err
	}
	if err := in.fillEffects(); err != nil {
		return err
	}
	return in.readEach(slices.Concat(groups["enchantment"], groups["die"], groups["placeholder"], groups["the rest"], groups["item"], groups["ability"], groups["class"], groups["adventurer"]), taken)
}

// readEach reads some definitions, and remembers which IDs are taken. It's a call from Lua,
// so that a mistake stops it in the same way as one in a file.
func (in *interpreter) readEach(all []*definition, taken map[string]bool) error {
	kinds := in.kinds()
	in.L.Push(in.L.NewFunction(func(*lua.LState) int {
		for _, d := range all {
			in.readOne(d, taken, kinds[d.kind])
		}
		return 0
	}))
	if err := in.L.PCall(0, 0, nil); err != nil {
		return plain(err)
	}
	return nil
}

func (in *interpreter) readOne(d *definition, taken map[string]bool, read func(*definition)) {
	d.id = d.text("id")
	d.what = called(d.kind, d.id)
	d.reject(!d.debug && strings.HasPrefix(d.id, "debug_"), "debug definitions belong in the scenario overlay")
	d.need("id", "name")
	// Equipment also appears in hands, so cards and items share one namespace.
	// A stop is a card on the board too.
	key := d.what
	switch d.kind {
	case "item":
		key = called("card", d.id)
	case "delve_stop":
		key = called("delve_card", d.id)
	}
	d.reject(taken[key], "there are two of these")
	taken[key], in.where[d.what] = true, d.where
	read(d)
	d.finish()
}

// addGlobals adds the little else that a file or script can use.
func (in *interpreter) addGlobals() {
	L := in.L
	in.acts = view(L, "game", gameFields, actions, "")
	in.looks = view(L, "game", gameFields, questions, "this script can only look")
	in.enemy = view(L, "me", enemyFields, nil, "")
	in.moment = view(L, "aura", momentFields, nil, "")
	in.row = view(L, "row", rowFields, rowActions, "")
	in.you = view(L, "you", youFields, youQuestions, "")
	in.victory = view(L, "fight", victoryFields, nil, "")
	in.offer = view(L, "offer", askingFields, nil, "")
	L.SetGlobal("math", &lua.LUserData{Metatable: view[any](L, "math", nil, mathFunctions, "")})
	means := in.deedWords()
	L.SetMetatable(L.Get(lua.GlobalsIndex), L.SetFuncs(L.NewTable(), map[string]lua.LGFunction{
		"__index": func(L *lua.LState) int {
			name := L.CheckString(2)
			if word, ok := means[name]; ok && !in.done {
				return answer(L, word)
			}
			L.RaiseError("there's nothing called %q", name)
			return 0
		},
	}))
}

// called is how errors name a definition, such as: card "punch".
func called(kind, id string) string { return fmt.Sprintf("%s %q", kind, id) }

// check looks at how everything fits together, once it's all been read, because
// the files can be in any order. The classes go first, because that's what puts each
// card in your deck, or lets you earn it.
func (in *interpreter) check() error {
	return checkEach([]func() error{
		checkList(in, "effect", in.effects, func(e Effect) string { return string(e.ID) }, in.checkEffectRule),
		in.checkClasses, checkByID(in, "fragment", in.fragments, in.checkFragment),
		checkByID(in, "enchantment", in.enchantments, in.checkEnchantment),
		checkList(in, "chain", in.chains, func(c Chain) string { return string(c.ID) }, in.link),
		in.checkPromises, in.checkCards, in.checkRewordings,
		checkByID(in, "aura", in.auras, in.checkAura),
		checkList(in, "adventurer", in.adventurers, func(a Adventurer) string { return string(a.ID) }, in.checkAdventurer),
		in.checkEnemies,
		checkByID(in, "enemy", in.enemies, in.checkAlways),
		checkByID(in, "delve_card", in.delveCards, in.checkDelveCard),
		checkList(in, "delve_pair", in.pairs, func(p Pair) string { return p.id }, func(p Pair) error { return in.haveDelveCards(p.Cards...) }),
		checkList(in, "delve", in.delves, func(p DelvePlan) string { return p.ID }, in.checkDelve),
		checkByID(in, "delve_stop", in.stops, in.checkStop),
	}, func(check func() error) error { return check() })
}

// Validate in declaration order for lists and sorted ID order for maps.
// Delay each pass until earlier passes have resolved its dependencies.
func checkList[T any](in *interpreter, kind string, all []T, id func(T) string, check func(T) error) func() error {
	return func() error {
		for _, v := range all {
			if err := check(v); err != nil {
				return in.wrong(kind, id(v), ": %v", err)
			}
		}
		return nil
	}
}

func checkByID[ID ~string, T any](in *interpreter, kind string, all map[ID]T, check func(T) error) func() error {
	return checkList(in, kind, every(all), func(id ID) string { return string(id) }, func(id ID) error { return check(all[id]) })
}

// Index every Lua hook by moment and aura. The index skips unrelated parts,
// while the fight still determines grant order and which copies are active.
func (in *content) observeHooks() {
	in.listeners = make(map[When]map[AuraID][]reaction)
	for _, a := range in.auras {
		for i := range a.parts {
			in.indexPart(reaction{aura: &a, part: &a.parts[i]})
		}
	}
}

func (in *content) indexPart(r reaction) {
	for w := range r.part.on {
		in.listen(w, r)
	}
	for w := range r.part.asks {
		in.listen(w, r)
	}
}

func (in *content) listen(w When, r reaction) {
	if in.listeners[w] == nil {
		in.listeners[w] = make(map[AuraID][]reaction)
	}
	id := r.aura.ID
	in.listeners[w][id] = append(in.listeners[w][id], r)
}

// wrong is a problem with one definition, and where to find it.
func (in *interpreter) wrong(kind, id, format string, args ...any) error {
	what := called(kind, id)
	return fmt.Errorf("%s %s%s", in.where[what], what, fmt.Sprintf(format, args...))
}
