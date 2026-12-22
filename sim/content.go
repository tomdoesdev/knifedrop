package sim

import (
	"cmp"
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
	auras       map[AuraID]Aura
	effects     map[EffectID]Effect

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
	moment  *lua.LTable
	auras   map[AuraID]Aura
	wording map[EffectID]string // what each effect does, with {n} for how much
	effects []Effect            // in the order they're written, which is the order they happen in
	loaded  bool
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
	lib.pool.Put(in)
	return lib, nil
}

// interpreter runs every file. The first one also fills in the library.
func (lib *library) interpreter() (*interpreter, error) {
	in := &interpreter{L: lua.NewState(lua.Options{SkipOpenLibs: true}), scripts: map[string]*lua.LFunction{}, auras: map[AuraID]Aura{}, wording: map[EffectID]string{}}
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
	define("effect", func(d *definition) {
		e := lib.effect(in, d)
		if slices.ContainsFunc(in.effects, func(other Effect) bool { return other.ID == e.ID }) {
			d.fail("there are two of these")
		}
		in.effects = append(in.effects, e)
	})
	define("aura", func(d *definition) {
		if _, ok := in.auras[AuraID(d.id)]; ok {
			d.fail("there are two of these")
		}
		in.auras[AuraID(d.id)] = lib.aura(in, d)
	})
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
	in.looks = view(in.L, "game", gameFields, questions, "this script can only look")
	in.enemy = view(in.L, "me", enemyFields, nil, "")
	in.moment = view(in.L, "aura", momentFields, nil, "")
	in.L.SetGlobal("unlimited", lua.LNumber(math.MaxInt32)) // for max_stacks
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
		lib.cards, lib.gear, lib.adventurers, lib.enemies, lib.auras = cards, gear, adventurers, enemies, in.auras
		lib.effects = map[EffectID]Effect{}
		for _, e := range in.effects {
			lib.effects[e.ID] = e
		}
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
	lib.use(in, d, &c)
	if c.Reach && !c.Targeted {
		d.fail("long_reach needs something to aim at")
	}
	return c
}

func (lib *library) item(in *interpreter, d *definition) Card {
	c := lib.itemInUse(in, d)
	if a, ok := in.auraNamed(d, "while_carried", true); ok {
		if a.Lasts > 0 || a.spentBy != "" {
			d.fail("%s has to last for as long as you carry this, so it can't run out or be used up", a.ID)
		}
		c.whileCarried = a.ID
		text := "while you carry it: " + a.Text
		if c.Text != "" {
			text = c.Text + ", " + text
		}
		c.Text = text
	}
	return c
}

func (lib *library) itemInUse(in *interpreter, d *definition) Card {
	c := Card{Name: d.text("name"), Weight: 1, Noise: d.number("attention", 0), Reusable: d.flag("reusable")}
	if d.has("weight") {
		c.Weight = d.number("weight", 1)
	}
	if d.flag("baggage") {
		if !d.has("while_carried") {
			d.need("text")
		}
		c.Text = d.text("text")
		return c
	}
	if !d.has("applies_to") {
		lib.use(in, d, &c)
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

// effect reads one thing an aura can do. Its numbers come from the aura.
func (lib *library) effect(in *interpreter, d *definition) Effect {
	e := Effect{ID: EffectID(d.id), Name: d.text("name"), adds: Stat(d.text("adds")), losesTurn: d.flag("loses_turn"), hooks: lib.hooks(in, d)}
	d.need("text")
	in.wording[e.ID] = d.text("text")
	if d.has("adds") && e.adds != DamageDealt && e.adds != DamageTaken {
		d.fail("there's nothing called %q to add to", e.adds)
	}
	does := e.adds != "" || e.losesTurn || e.hooks.any()
	if marker := d.flag("marker"); marker && does {
		d.fail("does something, so it isn't only a marker")
	} else if !marker && !does {
		d.fail("does nothing. If other things look for it, make it a marker")
	}
	return e
}

func (lib *library) aura(in *interpreter, d *definition) Aura {
	a := Aura{ID: AuraID(d.id), Name: d.text("name"), MaxStacks: max(1, d.number("max_stacks", 1)), Lasts: d.number("lasts", 1),
		spentBy: d.text("spent_by"), held: d.flag("held")}
	strengths := map[EffectID]int{}
	if t, ok := d.get("effects", lua.LTTable).(*lua.LTable); ok {
		t.ForEach(func(k, v lua.LValue) {
			id := EffectID(k.String())
			n, _ := v.(lua.LNumber)
			strength, ok := whole(n)
			if v == lua.LTrue {
				strength = 1
			}
			switch {
			case !slices.ContainsFunc(in.effects, func(e Effect) bool { return e.ID == id }):
				d.fail("there's no effect called %q", id)
			case !ok || strength < 1:
				d.fail("%s should be a whole number, 1 or more, or true", id)
			}
			strengths[id] = strength
		})
	}
	var text []string
	for _, e := range in.effects {
		if n := strengths[e.ID]; n > 0 {
			a.parts = append(a.parts, part{e, n})
			text = append(text, strings.ReplaceAll(in.wording[e.ID], "{n}", fmt.Sprint(n)))
		}
	}
	if own := lib.hooks(in, d); own.any() {
		d.need("text")
		a.parts = append(a.parts, part{Effect{Name: a.Name, hooks: own}, 1})
		text = append(text, d.text("text"))
	} else if d.text("text") != "" {
		d.fail("doesn't need text, because it's written from the effects")
	}
	switch {
	case a.parts == nil:
		d.fail("does nothing")
	case a.spentBy == spentByLosingTurn && !a.losesTurn():
		d.fail("never loses a turn, so that can't use it up")
	case a.spentBy == spentByHit:
		text = append(text, "for one hit")
	case a.spentBy != "" && a.spentBy != spentByLosingTurn:
		d.fail("spent_by should be %q or %q", spentByHit, spentByLosingTurn)
	}
	if a.held {
		text = append(text, "while whoever gave it lives")
	}
	a.Text = strings.Join(text, ", ")
	return a
}

// hooks reads what happens at each moment. It can be the name of a deed, for
// as much as the effect is strong, or a script.
func (lib *library) hooks(in *interpreter, d *definition) hooks {
	read := func(field string) hook {
		if name, ok := d.fields.RawGetString(field).(lua.LString); ok {
			do, known := deeds[string(name)]
			if d.read[field] = true; !known {
				d.fail("%s: there's nothing called %q to do", field, name)
			}
			return func(f *Fight, who Subject, m moment) { do(f, who, m.amount) }
		}
		if script := lib.script(in, d, field, acts); script != nil {
			return func(f *Fight, who Subject, m moment) { script(f, who, m) }
		}
		return nil
	}
	h := hooks{onApplied: read("on_applied"), onTurn: read("on_turn"), beforeRemoved: read("before_removed"), afterRemoved: read("after_removed"),
		turnDamage: d.fields.RawGetString("on_turn") == lua.LString("damage")}
	if ask := lib.script(in, d, "before_applied", looks); ask != nil {
		name := d.what
		h.beforeApplied = func(f *Fight, who Subject, m moment) bool {
			answer, ok := ask(f, who, m).(lua.LBool)
			if !ok {
				panic(name + ", before_applied: it has to return true or false")
			}
			return bool(answer)
		}
	}
	return h
}

func (h hooks) any() bool {
	return h.beforeApplied != nil || h.onApplied != nil || h.onTurn != nil || h.beforeRemoved != nil || h.afterRemoved != nil
}

// auraNamed reads which aura something gives out. An enemy can lose a turn, but
// you can't.
func (in *interpreter) auraNamed(d *definition, field string, toYou bool) (Aura, bool) {
	id := AuraID(d.text(field))
	if id == "" {
		return Aura{}, false
	}
	a, ok := in.auras[id]
	if !ok {
		d.fail("there's no aura called %q", id)
	} else if toYou && a.losesTurn() {
		d.fail("%s only works on enemies", id)
	}
	return a, ok
}

// use reads what a card or item does when you use it, and writes its text
// from the same numbers. A script runs after everything else.
func (lib *library) use(in *interpreter, d *definition, c *Card) {
	damage, row, push := d.number("damage", 1), d.flag("row"), d.flag("push")
	block, heal := d.number("block", 1), d.number("heal", 1)
	recovers, draw := d.number("recover", 1), d.number("draw", 1)
	stacks := max(1, d.number("stacks", 1))
	script := lib.script(in, d, "play", acts)

	c.Blocks = block > 0
	c.Targeted = d.flag("targeted") || damage > 0 || push
	gives, givesAura := in.auraNamed(d, "aura", !c.Targeted)
	if d.has("stacks") && !givesAura {
		d.fail("stacks needs an aura")
	}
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
	if givesAura {
		text = append(text, gives.named(stacks))
	}
	switch {
	case script != nil:
		d.need("text")
		text = []string{d.text("text")}
	case damage+block+heal+recovers+draw == 0 && !push && !givesAura:
		d.fail("does nothing")
	case d.text("text") != "":
		d.fail("doesn't need text, because it's written from the numbers")
	case c.Reusable:
		text = append(text, "reusable")
	}
	c.Text = strings.Join(text, ", ")

	c.Play = func(f *Fight, target Square) {
		var onto []Subject // found first, because pushing moves them
		if givesAura && !c.Targeted {
			onto = []Subject{You}
		} else if givesAura {
			for _, e := range f.Enemies {
				if e.At == target || row && e.At.Row == target.Row {
					onto = append(onto, e.num)
				}
			}
		}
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
		for _, who := range onto {
			if who == You || f.enemyNumbered(who) >= 0 {
				f.giveAura(who, gives.ID, stacks)
			}
		}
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
		lib.use(in, ability, &c)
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
		if a, ok := in.auraNamed(step, "aura", m.Damage > 0); ok {
			m.aura = a.ID
		}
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
		switch arg.(type) {
		case Enemy:
			v.Metatable = in.enemy
		case moment:
			v.Metatable = in.moment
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
	"overexertion": func(f *Fight) lua.LValue { return lua.LNumber(f.Overexertion()) },
	"you":          func(f *Fight) lua.LValue { return &lua.LUserData{Value: You, Metatable: lua.LNil} },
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

// momentFields is what an aura's hooks know about it.
var momentFields = map[string]func(moment) lua.LValue{
	"stacks": func(m moment) lua.LValue { return lua.LNumber(m.stacks) },
	"amount": func(m moment) lua.LValue { return lua.LNumber(m.amount) },
	"why": func(m moment) lua.LValue { // nil unless it's being removed
		if m.why == "" {
			return lua.LNil
		}
		return lua.LString(m.why)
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
	"gain_block": onYou((*Fight).gainBlock),
	"heal":       onYou((*Fight).heal),
	"recover":    onYou((*Fight).calm),
	"draw":       onYou((*Fight).draw),
	"stacks":     countAura,
	"has":        hasEffect,
	"hurt":       hurt,
	"cure":       cure,
	"grant":      giveAura,
	"spend":      spendAura,
	"snatch_next_item": func(L *lua.LState) int {
		self(L).snatchNextItem()
		return 0
	},
}

// questions are what a script can ask, even if it can't change anything.
var questions = map[string]lua.LGFunction{"stacks": countAura, "has": hasEffect}

func giveAura(L *lua.LState) int {
	if who, ok := subject(L, 2); ok {
		self(L).giveAura(who, auraArg(L, 3), stacksArg(L, 4))
	}
	return 0
}

func spendAura(L *lua.LState) int {
	n := 0
	if who, ok := subject(L, 2); ok {
		n = self(L).spend(who, auraArg(L, 3), stacksArg(L, 4), true)
	}
	L.Push(lua.LNumber(n)) // how many there were to use up
	return 1
}

func countAura(L *lua.LState) int {
	n := 0
	if who, ok := subject(L, 2); ok {
		n = self(L).Stacks(who, auraArg(L, 3))
	}
	L.Push(lua.LNumber(n))
	return 1
}

func hasEffect(L *lua.LState) int {
	who, ok := subject(L, 2)
	L.Push(lua.LBool(ok && self(L).Has(who, effectArg(L, 3))))
	return 1
}

// hurt is only for auras, because it isn't a hit.
func hurt(L *lua.LState) int {
	f := self(L)
	if f.cause == "" {
		L.RaiseError("only an aura can use hurt. Cards and items use damage")
	}
	if who, ok := subject(L, 2); ok {
		f.hurt(who, amount(L, 3))
	}
	return 0
}

func cure(L *lua.LState) int {
	if who, ok := subject(L, 2); ok {
		self(L).cure(who, effectArg(L, 3))
	}
	return 0
}

func effectArg(L *lua.LState, arg int) EffectID {
	id := EffectID(L.CheckString(arg))
	if !id.Known() {
		L.ArgError(arg, fmt.Sprintf("there's no effect called %q", id))
	}
	return id
}

// subject reads game.you, a target, or an enemy's own "me". There's nobody there
// if a target has already died.
func subject(L *lua.LState, arg int) (Subject, bool) {
	switch v := L.CheckUserData(arg).Value.(type) {
	case Subject:
		return v, true
	case Enemy:
		return v.num, true
	case Square:
		if i := self(L).enemyAt(v); i >= 0 {
			return self(L).Enemies[i].num, true
		}
		return You, false
	}
	L.ArgError(arg, "this needs a target, game.you, or me")
	return You, false
}

func auraArg(L *lua.LState, arg int) AuraID {
	id := AuraID(L.CheckString(arg))
	if !id.Known() {
		L.ArgError(arg, fmt.Sprintf("there's no aura called %q", id))
	}
	return id
}

// stacksArg is 1 if it's left out.
func stacksArg(L *lua.LState, arg int) int {
	if L.GetTop() < arg {
		return 1
	}
	return amount(L, arg)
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
