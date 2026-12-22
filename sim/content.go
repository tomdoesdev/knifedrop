package sim

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"slices"
	"strings"
	"sync"

	lua "github.com/yuin/gopher-lua"
	"github.com/yuin/gopher-lua/parse"
)

// Everything you play with is written in Lua, except the fights themselves. docs/content.md has every field,
// and the reasons behind the limits on scripts.

//go:embed content/*.lua
var contentFiles embed.FS

// library is everything defined in a set of Lua files.
type library struct {
	cards map[CardID]Card
	gear  []Gear // in the order they're written

	adventurers []Adventurer // in the order they're written
	enemies     map[EnemyID]enemyKind

	files []*lua.FunctionProto
	pool  sync.Pool // of *interpreter, because each can only run one script at a time
}

// interpreter has its own copy of every script.
type interpreter struct {
	L       *lua.LState
	scripts map[string]*lua.LFunction // by what they belong to, such as "item hook.play"
	acts    *lua.LTable               // the game, for scripts that change it
	looks   *lua.LTable               // the game, for scripts that only answer a question
	enemy   *lua.LTable
	loaded  bool
}

// loadLibrary reads every Lua file in a folder. The error says where to look.
func loadLibrary(files fs.FS) (*library, error) {
	paths, err := fs.Glob(files, "*.lua")
	if err != nil {
		return nil, err
	}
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
	lib.pool.Put(in)
	return lib, nil
}

// interpreter runs every file. The first one also fills in the library.
func (lib *library) interpreter() (*interpreter, error) {
	in := &interpreter{L: lua.NewState(lua.Options{SkipOpenLibs: true}), scripts: map[string]*lua.LFunction{}}
	cards, gear, places := map[CardID]Card{}, []Gear(nil), []string(nil)
	var adventurers []Adventurer
	enemies := map[EnemyID]enemyKind{}

	define := func(kind string, add func(d *definition)) {
		in.L.SetGlobal(kind, in.L.NewFunction(func(L *lua.LState) int {
			if in.loaded {
				L.RaiseError("a script can't define anything new, such as this %s", kind)
			}
			d := &definition{L: L, fields: L.CheckTable(1), read: map[string]bool{}, kind: kind, what: kind}
			d.id = d.text("id")
			d.what = fmt.Sprintf("%s %q", kind, d.id)
			d.need("id", "name")
			add(d)
			d.finish()
			return 0
		}))
	}
	addCard := func(d *definition, c Card) {
		if _, ok := cards[CardID(d.id)]; ok {
			d.fail("there are two of these")
		}
		cards[CardID(d.id)] = c
	}
	define("card", func(d *definition) { addCard(d, lib.card(in, d)) })
	define("item", func(d *definition) { addCard(d, lib.item(in, d)) })
	define("gear", func(d *definition) {
		g := Gear{ID: d.id, Name: d.text("name"), Slot: d.slot(d.text("slot"))}
		for _, id := range d.list("cards") {
			g.Cards = append(g.Cards, CardID(id))
		}
		d.need("cards")
		if slices.ContainsFunc(gear, func(other Gear) bool { return other.ID == g.ID }) {
			d.fail("there are two of these")
		}
		gear, places = append(gear, g), append(places, d.L.Where(1)+" "+d.what)
	})

	define("adventurer", func(d *definition) {
		a := lib.adventurer(in, d)
		if slices.ContainsFunc(adventurers, func(other Adventurer) bool { return other.ID == a.ID }) {
			d.fail("there are two of these")
		}
		adventurers = append(adventurers, a)
	})
	define("enemy", func(d *definition) {
		if _, ok := enemies[EnemyID(d.id)]; ok {
			d.fail("there are two of these")
		}
		enemies[EnemyID(d.id)] = lib.enemy(in, d)
	})

	in.acts = view(in.L, "game", gameFields, actions, "")
	in.looks = view(in.L, "game", gameFields, nil, "this script can only look")
	in.enemy = view(in.L, "me", enemyFields, nil, "")
	in.L.SetGlobal("math", &lua.LUserData{Metatable: view[any](in.L, "math", nil, mathFunctions, "")})
	in.L.SetMetatable(in.L.Get(lua.GlobalsIndex), in.L.SetFuncs(in.L.NewTable(), map[string]lua.LGFunction{
		"__index": func(L *lua.LState) int {
			L.RaiseError("there's nothing called %q", L.CheckString(2))
			return 0
		},
		"__newindex": func(L *lua.LState) int {
			L.RaiseError("%q needs to be local", L.CheckString(2))
			return 0
		},
	}))

	for _, file := range lib.files {
		in.L.Push(in.L.NewFunctionFromProto(file))
		if err := in.L.PCall(0, 0, nil); err != nil {
			return nil, plain(err)
		}
	}
	in.loaded = true

	for _, name := range slices.Sorted(maps.Keys(in.scripts)) {
		if err := remembersNothing(in.scripts[name], map[*lua.LFunction]bool{}); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
	}
	if err := fitGear(gear, places, cards); err != nil {
		return nil, err
	}
	for _, a := range adventurers {
		for _, id := range a.Belt {
			if c, ok := cards[id]; !ok || !c.Item() {
				return nil, fmt.Errorf("adventurer %q: there's no item called %q", a.ID, id)
			}
		}
	}
	if lib.cards == nil {
		lib.cards, lib.gear, lib.adventurers, lib.enemies = cards, gear, adventurers, enemies
	}
	return in, nil
}

// fitGear gives each card the slot of the gear it comes from.
func fitGear(gear []Gear, places []string, cards map[CardID]Card) error {
	for i, g := range gear {
		for _, id := range g.Cards {
			c, ok := cards[id]
			switch {
			case !ok:
				return fmt.Errorf("%s: there's no card called %q", places[i], id)
			case c.Item():
				return fmt.Errorf("%s: %q is an item, not a card", places[i], id)
			case c.Play == nil:
				continue // negative cards don't belong to a slot
			case c.Slot != "" && c.Slot != g.Slot:
				return fmt.Errorf("%s: %q is already a card for the %s slot", places[i], id, c.Slot)
			}
			c.Slot = g.Slot
			cards[id] = c
		}
	}
	for _, id := range slices.Sorted(maps.Keys(cards)) {
		if c := cards[id]; !c.Item() && c.Play != nil && c.Slot == "" {
			return fmt.Errorf("card %q isn't on any gear", id)
		}
	}
	return nil
}

func (lib *library) card(in *interpreter, d *definition) Card {
	c := Card{Name: d.text("name"), Cost: d.number("cost", 0), Reach: d.flag("long_reach"), Loud: d.flag("loud")}
	if d.flag("negative") {
		d.need("text")
		c.Text = d.text("text")
		return c
	}
	d.need("cost")
	lib.effects(in, d, &c)
	if c.Reach && !c.Targeted {
		d.fail("long_reach needs something to aim at")
	}
	return c
}

func (lib *library) item(in *interpreter, d *definition) Card {
	c := Card{Name: d.text("name"), Weight: 1, Noise: d.number("attention", 0), Reusable: d.flag("reusable")}
	if d.has("weight") {
		c.Weight = d.number("weight", 1)
	}
	if d.flag("baggage") {
		d.need("text")
		c.Text = d.text("text")
		return c
	}
	if !d.has("applies_to") {
		lib.effects(in, d, &c)
		return c
	}
	d.need("text")
	c.Text = d.text("text")
	for _, s := range d.list("applies_to") {
		c.AppliesTo = append(c.AppliesTo, d.slot(s))
	}
	c.GearBonus = d.number("attack_bonus", 1)
	if script := lib.script(in, d, "on_block", acts); script != nil {
		c.onBlock = func(f *Fight) { script(f) }
	}
	if c.GearBonus == 0 && c.onBlock == nil {
		d.fail("needs attack_bonus or on_block, or it does nothing")
	}
	id := CardID(d.id)
	c.Play = func(f *Fight, _ Square) { f.applyToGear(id) }
	return c
}

// effects reads what a card or item does when you use it, and writes its text
// from the same numbers. A script runs after everything else.
func (lib *library) effects(in *interpreter, d *definition, c *Card) {
	damage, row, push := d.number("damage", 1), d.flag("row"), d.flag("push")
	block, heal := d.number("block", 1), d.number("heal", 1)
	recovers, draw := d.number("recover", 1), d.number("draw", 1)
	script := lib.script(in, d, "play", acts)

	c.Blocks = block > 0
	c.Targeted = d.flag("targeted") || damage > 0 || push
	if row && damage == 0 {
		d.fail("row needs damage")
	}

	var text []string
	say := func(n int, format string) {
		if n > 0 {
			text = append(text, fmt.Sprintf(format, n))
		}
	}
	switch {
	case row:
		say(damage, "%d damage to a row")
	case c.Item():
		say(damage, "%d damage to any enemy")
	default:
		say(damage, "%d damage")
	}
	if c.Reach {
		text = append(text, "ignores enemies in the way")
	}
	if push {
		text = append(text, "push back a row")
	}
	say(block, "%d block")
	say(heal, "heal %d")
	say(recovers, "lower your exertion by %d")
	if draw == 1 {
		text = append(text, "draw a card")
	} else {
		say(draw, "draw %d cards")
	}
	switch {
	case script != nil:
		d.need("text")
		text = []string{d.text("text")}
	case damage+block+heal+recovers+draw == 0 && !push:
		d.fail("does nothing")
	case d.text("text") != "":
		d.fail("doesn't need text, because it's written from the numbers")
	case c.Reusable:
		text = append(text, "reusable")
	}
	c.Text = strings.Join(text, ", ")

	c.Play = func(f *Fight, target Square) {
		if row {
			f.damageRow(target.Row, damage)
		} else if damage > 0 {
			f.damage(target, damage)
		}
		if push {
			f.push(target)
		}
		if block > 0 {
			f.gainBlock(block)
		}
		if heal > 0 {
			f.heal(heal)
		}
		if recovers > 0 {
			f.calm(recovers)
		}
		f.draw(draw)
		if script != nil {
			script(f, target)
		}
	}
}

func (lib *library) adventurer(in *interpreter, d *definition) Adventurer {
	a := Adventurer{ID: AdventurerID(d.id), Name: d.text("name"), Passive: d.text("passive")}
	d.need("passive", "belt", "ability")
	for _, id := range d.list("belt") {
		a.Belt = append(a.Belt, CardID(id))
	}
	if ask := lib.script(in, d, "attack_bonus", looks); ask != nil {
		a.attackBonus = func(f *Fight) int {
			answer := ask(f)
			number, given := answer.(lua.LNumber)
			n, ok := whole(number)
			if !given || !ok || n < 0 {
				panic(fmt.Sprintf("adventurer %s.attack_bonus: %v isn't a whole number, 0 or more", a.ID, answer))
			}
			return n
		}
	}
	for _, ability := range d.tables("ability", "ability") {
		ability.need("name")
		a.AbilityName = ability.text("name")
		var c Card
		lib.effects(in, ability, &c)
		if c.Targeted {
			ability.fail("abilities can't be aimed")
		}
		if c.Text != "" {
			a.Ability = strings.ToUpper(c.Text[:1]) + c.Text[1:]
		}
		a.use = func(f *Fight) { c.Play(f, Square{}) }
		ability.finish()
	}
	return a
}

func (lib *library) enemy(in *interpreter, d *definition) enemyKind {
	k := enemyKind{name: d.text("name"), health: d.number("health", 1), fixedStart: d.flag("fixed_start")}
	d.need("health", "plan")
	choose := lib.script(in, d, "choose", looks)
	for _, step := range d.tables("plan", "step") {
		m := Move{Damage: step.number("damage", 1), Prepares: step.text("prepare"),
			Front: step.flag("front"), Daze: step.flag("daze"), Retreat: step.flag("retreat"), name: step.text("name")}
		switch {
		case (m.Damage > 0) == (m.Prepares != ""):
			step.fail("needs either damage or prepare")
		case m.Damage == 0 && (m.Daze || m.Retreat):
			step.fail("daze and retreat need damage")
		case choose != nil && m.name == "":
			step.fail("needs a name, so choose can pick it")
		case slices.ContainsFunc(k.plan, func(other Move) bool { return m.name != "" && other.name == m.name }):
			step.fail("there are two steps called %q", m.name)
		}
		step.finish()
		k.plan = append(k.plan, m)
	}
	if choose != nil {
		if k.fixedStart {
			d.fail("has choose, so it doesn't need fixed_start")
		}
		k.choose = func(f *Fight, e Enemy) int {
			answer := choose(f, e)
			i := slices.IndexFunc(k.plan, func(m Move) bool { return lua.LString(m.name) == answer })
			if i < 0 {
				panic(fmt.Sprintf("enemy %s.choose: %v isn't one of its steps", e.ID, answer))
			}
			return i
		}
	}
	return k
}

const (
	acts  = true  // a script that changes the fight
	looks = false // a script that answers a question, which can be asked at any time
)

// script reads a function, and returns a way to call it from Go, or nil if
// there isn't one.
func (lib *library) script(in *interpreter, d *definition, field string, acts bool) func(*Fight, ...any) lua.LValue {
	fn, ok := d.get(field, lua.LTFunction).(*lua.LFunction)
	if !ok {
		return nil
	}
	name := d.kind + " " + d.id + "." + field
	in.scripts[name] = fn
	return func(f *Fight, args ...any) lua.LValue { return lib.run(name, acts, f, args...) }
}

// run calls a script. If it goes wrong, that's a mistake in our own files, so
// it stops the game like any other bug.
func (lib *library) run(name string, acts bool, f *Fight, args ...any) lua.LValue {
	in, _ := lib.pool.Get().(*interpreter)
	if in == nil {
		var err error
		if in, err = lib.interpreter(); err != nil {
			panic(err)
		}
	}
	game := &lua.LUserData{Value: f, Metatable: in.looks}
	if acts {
		game.Metatable = in.acts
	}
	values := []lua.LValue{game}
	for _, arg := range args {
		v := &lua.LUserData{Value: arg, Metatable: lua.LNil}
		if _, ok := arg.(Enemy); ok {
			v.Metatable = in.enemy
		}
		values = append(values, v)
	}
	if err := in.L.CallByParam(lua.P{Fn: in.scripts[name], NRet: 1, Protect: true}, values...); err != nil {
		panic(fmt.Sprintf("%s: %v", name, plain(err)))
	}
	answer := in.L.Get(-1)
	in.L.Pop(1)
	lib.pool.Put(in)
	return answer
}

// view decides what a script sees of something: values it can read, and
// functions it can call. It can never change either.
func view[T any](L *lua.LState, name string, fields map[string]func(T) lua.LValue, functions map[string]lua.LGFunction, why string) *lua.LTable {
	calls := L.SetFuncs(L.NewTable(), functions)
	if why != "" {
		why = ", because " + why
	}
	return L.SetFuncs(L.NewTable(), map[string]lua.LGFunction{
		"__index": func(L *lua.LState) int {
			key := L.Get(2).String()
			if read, ok := fields[key]; ok {
				L.Push(read(L.CheckUserData(1).Value.(T)))
				return 1
			}
			call := calls.RawGetString(key)
			if call == lua.LNil {
				L.RaiseError("%s has nothing called %q here%s", name, key, why)
			}
			L.Push(call)
			return 1
		},
		"__newindex": func(L *lua.LState) int {
			L.RaiseError("a script can't set %s.%s", name, L.Get(2).String())
			return 0
		},
	})
}

// gameFields is everything a script can know about the fight. Leave out
// anything hidden from the player, such as the draw pile, because enemies use
// these too.
var gameFields = map[string]func(*Fight) lua.LValue{
	"round":        func(f *Fight) lua.LValue { return lua.LNumber(f.Round) },
	"health":       func(f *Fight) lua.LValue { return lua.LNumber(f.Health) },
	"max_health":   func(f *Fight) lua.LValue { return lua.LNumber(f.MaxHealth) },
	"block":        func(f *Fight) lua.LValue { return lua.LNumber(f.Block) },
	"exertion":     func(f *Fight) lua.LValue { return lua.LNumber(f.Exertion) },
	"overexertion": func(f *Fight) lua.LValue { return lua.LNumber(f.Overexertion) },
	"winded":       func(f *Fight) lua.LValue { return lua.LBool(f.Winded) },
}

// enemyFields is what an enemy knows about itself.
var enemyFields = map[string]func(Enemy) lua.LValue{
	"health":     func(e Enemy) lua.LValue { return lua.LNumber(e.Health) },
	"max_health": func(e Enemy) lua.LValue { return lua.LNumber(e.MaxHealth()) },
	"in_front":   func(e Enemy) lua.LValue { return lua.LBool(e.At.Row == 0) },
	"last": func(e Enemy) lua.LValue { // what it did last, or nil if it hasn't done anything
		if !e.acted {
			return lua.LNil
		}
		return lua.LString(e.kind().plan[e.step].name)
	},
}

// mathFunctions leaves out random numbers, which have to come from the fight.
var mathFunctions = map[string]lua.LGFunction{
	"floor": func(L *lua.LState) int {
		L.Push(lua.LNumber(math.Floor(float64(L.CheckNumber(1)))))
		return 1
	},
}

// actions is everything a script can do. Each one uses the same helper as a
// card without a script.
var actions = map[string]lua.LGFunction{
	"damage":     onTarget(func(L *lua.LState, f *Fight, t Square) { f.damage(t, amount(L, 3)) }),
	"damage_row": onTarget(func(L *lua.LState, f *Fight, t Square) { f.damageRow(t.Row, amount(L, 3)) }),
	"push":       onTarget(func(_ *lua.LState, f *Fight, t Square) { f.push(t) }),
	"drag":       onTarget(func(_ *lua.LState, f *Fight, t Square) { f.drag(t) }),
	"blind":      onTarget(func(_ *lua.LState, f *Fight, t Square) { f.blind(t) }),
	"gain_block": onYou((*Fight).gainBlock),
	"heal":       onYou((*Fight).heal),
	"recover":    onYou((*Fight).calm),
	"draw":       onYou((*Fight).draw),
	"snatch_next_item": func(L *lua.LState) int {
		self(L).snatchNextItem()
		return 0
	},
}

func onTarget(do func(*lua.LState, *Fight, Square)) lua.LGFunction {
	return func(L *lua.LState) int {
		t, ok := L.CheckUserData(2).Value.(Square)
		if !ok {
			L.ArgError(2, "this needs a target")
		}
		do(L, self(L), t)
		return 0
	}
}

func onYou(do func(*Fight, int)) lua.LGFunction {
	return func(L *lua.LState) int {
		do(self(L), amount(L, 2))
		return 0
	}
}

func self(L *lua.LState) *Fight {
	f, ok := L.CheckUserData(1).Value.(*Fight)
	if !ok {
		L.ArgError(1, "use game:action(), not game.action()")
	}
	return f
}

func amount(L *lua.LState, arg int) int {
	n, ok := whole(L.CheckNumber(arg))
	if !ok || n < 0 {
		L.ArgError(arg, "this needs a whole number, 0 or more")
	}
	return n
}

func whole(v lua.LNumber) (int, bool) { return int(v), lua.LNumber(int(v)) == v }

// remembersNothing refuses a script that could behave differently the second
// time. Each interpreter has its own variables, so replays would drift apart,
// and the bot's imagined fights would change the real one.
func remembersNothing(fn *lua.LFunction, seen map[*lua.LFunction]bool) error {
	if seen[fn] || fn.IsG {
		return nil
	}
	seen[fn] = true
	if changesOutside(fn.Proto) {
		return errors.New("a script can't change a variable from outside it")
	}
	for i, up := range fn.Upvalues {
		switch v := up.Value().(type) {
		case *lua.LTable:
			return fmt.Errorf("a script can't use the table %q from outside it, because it could change it", fn.Proto.DbgUpvalues[i])
		case *lua.LFunction:
			if err := remembersNothing(v, seen); err != nil {
				return err
			}
		}
	}
	return nil
}

func changesOutside(p *lua.FunctionProto) bool {
	return slices.ContainsFunc(p.Code, func(instruction uint32) bool { return int(instruction>>26) == lua.OP_SETUPVAL }) ||
		slices.ContainsFunc(p.FunctionPrototypes, changesOutside)
}

// plain drops the stack trace from an error. The file and line are enough.
func plain(err error) error {
	if e, ok := errors.AsType[*lua.ApiError](err); ok {
		return errors.New(e.Object.String())
	}
	return err
}

// definition reads one table of fields, and remembers which ones it knew.
type definition struct {
	L      *lua.LState
	fields *lua.LTable
	read   map[string]bool
	kind   string
	id     string
	what   string // for errors, such as: card "slash"
	wrong  string // the first problem found
}

// fail waits until finish to report the problem, in case a spelling mistake
// explains it better.
func (d *definition) fail(format string, args ...any) {
	if d.wrong == "" {
		d.wrong = fmt.Sprintf(format, args...)
	}
}

func (d *definition) has(field string) bool { return d.fields.RawGetString(field) != lua.LNil }

func (d *definition) need(fields ...string) {
	for _, field := range fields {
		if !d.has(field) {
			d.fail("needs %s", field)
		}
	}
}

func (d *definition) get(field string, want lua.LValueType) lua.LValue {
	d.read[field] = true
	v := d.fields.RawGetString(field)
	if v != lua.LNil && v.Type() != want {
		d.fail("%s should be a %s, not a %s", field, want, v.Type())
	}
	return v
}

func (d *definition) text(field string) string {
	s, _ := d.get(field, lua.LTString).(lua.LString)
	return string(s)
}

func (d *definition) flag(field string) bool { return lua.LVAsBool(d.get(field, lua.LTBool)) }

// number is 0 if it's left out.
func (d *definition) number(field string, least int) int {
	v, ok := d.get(field, lua.LTNumber).(lua.LNumber)
	if !ok {
		return 0
	}
	n, ok := whole(v)
	if !ok || n < least {
		d.fail("%s should be a whole number, %d or more", field, least)
	}
	return n
}

func (d *definition) list(field string) []string {
	t, ok := d.get(field, lua.LTTable).(*lua.LTable)
	if !ok {
		return nil
	}
	var items []string
	t.ForEach(func(_, v lua.LValue) {
		s, ok := v.(lua.LString)
		if !ok {
			d.fail("%s should be a list of names", field)
		}
		items = append(items, string(s))
	})
	if len(items) == 0 {
		d.fail("%s is empty", field)
	}
	return items
}

// tables reads either one table of fields, or a list of them. Finish each one.
func (d *definition) tables(field, each string) []*definition {
	t, ok := d.get(field, lua.LTTable).(*lua.LTable)
	if !ok {
		return nil
	}
	inside := func(fields *lua.LTable, what string) *definition {
		return &definition{L: d.L, fields: fields, read: map[string]bool{}, kind: d.kind, id: d.id + "." + field, what: d.what + ", " + what}
	}
	if t.Len() == 0 {
		return []*definition{inside(t, each)}
	}
	var all []*definition
	t.ForEach(func(k, v lua.LValue) {
		fields, ok := v.(*lua.LTable)
		if !ok {
			d.fail("%s should be a list of tables", field)
			return
		}
		all = append(all, inside(fields, fmt.Sprintf("%s %v", each, k)))
	})
	return all
}

func (d *definition) slot(name string) Slot {
	s := Slot(name)
	if !slices.Contains([]Slot{Weapon, Offhand, Armour, Charm}, s) {
		d.fail("there's no slot called %q", name)
	}
	return s
}

// finish reports the first problem. Fields nobody asked for come before
// anything else, because they're usually spelling mistakes.
func (d *definition) finish() {
	d.fields.ForEach(func(k, _ lua.LValue) {
		if !d.read[k.String()] {
			d.L.RaiseError("%s: %s isn't something this can have", d.what, k.String())
		}
	})
	if d.wrong != "" {
		d.L.RaiseError("%s: %s", d.what, d.wrong)
	}
}
