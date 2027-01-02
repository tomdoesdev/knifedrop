package main

import (
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/cmd/game/internal/binding"
	"knifedrop/cmd/game/internal/dialog"
	"knifedrop/engine"
	"knifedrop/internal/check"
	"knifedrop/internal/picture"
)

const bagContainers = `containers={hand={name="Hand",slot=true,accepts={"hook"}},sack={name="Sack",rows={"###","###"}}},
	gear = {hook={name="Hook",kind="hook",shape={"##"},effects={{when="turn",op="block",amount=1}}},bead={name="Bead",kind="charm",effects={{when="turn",op="block",amount=1}}},`

// A hook in the slot, another across the top left of the sack, then a bead.
// Boxes sit at fixed points, 100 units to a cell.
func bagGame(t *testing.T) (a *app, slotted, packed, bead engine.ID) {
	t.Helper()
	a = sandboxGame(t)
	src, err := os.ReadFile("../../testdata/core/core.lua")
	check.NoError(t, err)
	s := strings.ReplaceAll(string(src), `ability="turn"}`, `ability="turn",gear={"hook","hook","bead"},containers={"hand","sack"},inventory="bag"}`)
	a.content, err = engine.Load(fstest.MapFS{"core.lua": {Data: []byte(strings.Replace(s, "gear = {", bagContainers, 1))}})
	check.NoError(t, err)
	a.newRun()
	a.openPanel("gear")
	g := a.view.Gear
	drawBag(a)
	return a, g[0].ID, g[1].ID, g[2].ID
}

func drawBag(a *app) {
	a.pixelWidth = wide
	a.zones = nil
	a.boxes = []bagBox{
		{key: "hand", Rect: dialog.Rect{X: 0, Y: 200, W: 200, H: 200}},
		{key: "sack", Rect: dialog.Rect{X: 300, Y: 200, W: 300, H: 200}, cell: 100, columns: 3, rows: 2},
		{Rect: dialog.Rect{X: 0, Y: 500, W: 600, H: 100}},
	}
	for _, item := range a.view.Gear {
		i := slices.IndexFunc(a.boxes, func(b bagBox) bool { return b.key == item.Place.Container })
		for _, c := range item.Cells() {
			a.area("piece", item.ID, a.boxes[i].X+100*float64(c.X), a.boxes[i].Y+100*float64(c.Y), 100, 100)
		}
	}
	a.area("turn", 0, 700, 700, 100, 50)
	a.focusControls(0)
}

func point(a *app, x, y float64, down, up bool) {
	a.receive(input{x: x, y: y, pressed: down, released: up})
	a.handle()
}

func place(a *app, id engine.ID) engine.Place { return a.run.View().Item(id).Place }

func TestDragItem(t *testing.T) {
	a, _, _, bead := bagGame(t)
	from := place(a, bead)
	check.ErrorIf(t, from != engine.Place{Container: "sack", X: 2}, "bead started at %v", from)
	point(a, 550, 250, true, false)
	point(a, 350, 350, false, false)
	check.ErrorIf(t, place(a, bead) != from, "moved before the drop")
	point(a, 350, 350, false, true)
	check.ErrorIf(t, place(a, bead) != engine.Place{Container: "sack", Y: 1}, "dropped at %v", place(a, bead))
	check.ErrorIf(t, a.panel != "gear" || a.carry != bagHand{}, "the window closed or the item stayed in hand")
	drawBag(a)
	point(a, 350, 350, true, false)
	point(a, 100, 300, false, true)
	check.ErrorIf(t, place(a, bead).Container != "sack" || a.carry != bagHand{}, "a bead went in the hook's slot")
	point(a, 350, 350, true, false)
	point(a, 300, 550, false, true)
	check.ErrorIf(t, place(a, bead) != engine.Place{}, "the tray didn't take it")
}

// The item stays in hand after a click, a turn and an illegal spot.
func TestClickToPlaceItem(t *testing.T) {
	a, slotted, packed, _ := bagGame(t)
	click := func(x, y float64) { point(a, x, y, true, false); point(a, x, y, false, true) }
	click(350, 250)
	click(750, 725)
	check.ErrorIf(t, a.carry.id != packed || a.carry.turn != 1, "not held and turned: %+v", a.carry)
	click(550, 300)
	check.ErrorIf(t, a.carry.id != 0 || place(a, packed) != engine.Place{Container: "sack", X: 2, Turn: 1}, "the hook is at %v", place(a, packed))
	drawBag(a)
	click(550, 300)
	click(100, 300)
	check.ErrorIf(t, place(a, packed).Container != "hand" || place(a, slotted).Container != "sack", "the two hooks didn't swap")
	drawBag(a)
	click(550, 390)
	check.ErrorIf(t, a.panel != "gear", "a click on an empty cell closed the window")
	click(100, 250)
	a.do(binding.TurnRight)
	before := a.run.View().Number
	point(a, 1500, 900, true, false)
	point(a, 1500, 900, false, true)
	check.ErrorIf(t, a.carry.id != 0 || a.run.View().Number != before || a.panel != "gear", "letting go outside: %+v, %q, %d then %d", a.carry, a.panel, before, a.run.View().Number)
}

func TestCancelPutsItemBackFirst(t *testing.T) {
	a, _, packed, _ := bagGame(t)
	from := place(a, packed)
	point(a, 350, 250, true, false)
	a.cancel()
	check.ErrorIf(t, a.carry.id != 0 || a.panel != "gear" || place(a, packed) != from, "cancel should only put it back")
	a.cancel()
	check.ErrorIf(t, a.panel != "", "the second cancel should close the window")
}

// Arrows go by direction. A held item moves a cell at a time, then on to
// the next box, and pointer movement takes over again.
func TestInventoryKeys(t *testing.T) {
	a, slotted, _, bead := bagGame(t)
	press := func(acts ...binding.Action) {
		for _, act := range acts {
			a.do(act)
		}
	}
	press(binding.Next)
	check.ErrorIf(t, a.nav.id != slotted, "focus on %d", a.nav.id)
	press(binding.Right, binding.Right)
	check.ErrorIf(t, a.nav.id != bead, "focus on %d, not the bead", a.nav.id)
	press(binding.Confirm, binding.Down, binding.Left, binding.Left, binding.Confirm)
	check.ErrorIf(t, place(a, bead) != engine.Place{Container: "sack", Y: 1}, "bead at %v", place(a, bead))
	check.ErrorIf(t, a.nav.id != bead || a.panel != "gear", "lost the focus")
	drawBag(a)
	press(binding.Confirm, binding.Left)
	check.ErrorIf(t, a.carry.cursor.Container != "hand", "cursor at %v", a.carry.cursor)
	press(binding.Confirm)
	check.ErrorIf(t, a.carry.id != bead, "an illegal drop should stay in hand")
	press(binding.Down, binding.Confirm)
	check.ErrorIf(t, place(a, bead) != engine.Place{}, "bead at %v, not in the backpack", place(a, bead))
	a.lift(bead, true)
	a.receive(input{x: 350, y: 350})
	_, at, _ := a.aimed()
	check.ErrorIf(t, at != engine.Place{Container: "sack", Y: 1}, "pointer aims at %v", at)
}

// Clicking twice in place must not move an item, wherever it's grabbed.
func TestItemStaysUnderPointer(t *testing.T) {
	a, _, packed, bead := bagGame(t)
	before := a.run.View().Number
	for range 2 {
		point(a, 460, 250, true, false)
		point(a, 460, 250, false, true)
	}
	point(a, 460, 250, true, false)
	point(a, 475, 250, false, true)
	check.ErrorIf(t, a.run.View().Number != before || a.carry.id != 0, "moved without going anywhere: %v and %v", place(a, packed), place(a, bead))
	point(a, 460, 250, true, false)
	point(a, 460, 350, false, true)
	check.ErrorIf(t, place(a, packed) != engine.Place{Container: "sack", Y: 1}, "a cell down is at %v", place(a, packed))
}

// Draw the shipped window, whose tray has pages. The moved item has to stay
// in sight, and the arrows have to go on working.
func TestBackpackItemStaysInSight(t *testing.T) {
	a := sandboxGame(t)
	a.layoutDemo = &layoutPreview{}
	items := []engine.Item{}
	for id := engine.ID(1); id <= 6; id++ {
		items = append(items, engine.Item{ID: id, Turns: []engine.Shape{single}})
	}
	a.view = engine.View{Decision: engine.Table, Inventory: "mixed", Containers: []engine.Container{{Key: "weapon", Slot: true}}, Gear: items}
	a.panel = "gear"
	a.showBackpack(6)
	check.ErrorIf(t, a.page != 1, "the last item is on page %d", a.page)
	a.showBackpack(2)
	check.ErrorIf(t, a.page != 0, "the second item is on page %d", a.page)
	a.area("piece", 2, 0, 0, 10, 10)
	a.focusControls(0)
	a.nav = zone{kind: "piece", id: 6}
	a.do(binding.Down)
	check.ErrorIf(t, a.nav.id != 2, "arrows are stuck on an item that isn't drawn")
}

// A wide item over a narrow grid has its middle past the grid's own.
func TestWideItemLeavesNarrowGrid(t *testing.T) {
	a, slotted, _, _ := bagGame(t)
	a.boxes[1].W, a.boxes[1].columns = 100, 1
	a.lift(slotted, true)
	a.do(binding.Right)
	check.ErrorIf(t, a.carry.cursor.Container != "sack", "at %v", a.carry.cursor)
	a.do(binding.Left)
	check.ErrorIf(t, a.carry.cursor.Container != "hand", "stuck at %v", a.carry.cursor)
}

// Press real keys, so this also checks which meaning each place gives them.
func pressKeys(a *app, keys ...ebiten.Key) {
	for _, k := range keys {
		a.receive(input{x: a.in.x, y: a.in.y, keys: []ebiten.Key{k}})
		a.handle()
	}
}

// Arrows turn an item that the mouse holds, whether it's a drag or a click.
func TestArrowsTurnItemInMouse(t *testing.T) {
	a, _, packed, _ := bagGame(t)
	from := place(a, packed)
	point(a, 350, 250, true, false)
	pressKeys(a, ebiten.KeyArrowRight)
	check.ErrorIf(t, a.carry.turn != 1 || a.carry.keys, "right should turn it: %+v", a.carry)
	pressKeys(a, ebiten.KeyArrowLeft, ebiten.KeyArrowLeft)
	check.ErrorIf(t, a.carry.turn != 1, "a bar has two ways round, so left from the first is the second: %+v", a.carry)
	point(a, 550, 300, false, true)
	check.ErrorIf(t, place(a, packed) != engine.Place{Container: "sack", X: 2, Turn: 1}, "dropped at %v", place(a, packed))
	drawBag(a)
	point(a, 550, 300, true, false)
	pressKeys(a, ebiten.KeyR, ebiten.KeyEscape)
	check.ErrorIf(t, a.carry.id != 0 || a.panel != "gear" || place(a, packed) == from, "Esc should only put it back")
}

// The same arrows move an item that the keyboard holds. Other keys turn it.
func TestArrowsMoveItemOnKeyboard(t *testing.T) {
	a, _, packed, _ := bagGame(t)
	a.nav = zone{kind: "piece", id: packed}
	pressKeys(a, ebiten.KeyEnter, ebiten.KeyArrowDown)
	check.ErrorIf(t, a.carry.turn != 0 || a.carry.cursor != engine.Place{Container: "sack", Y: 1}, "down should move it: %+v", a.carry)
	pressKeys(a, ebiten.KeyQ, ebiten.KeyR, ebiten.KeyR)
	check.ErrorIf(t, a.carry.turn != 1, "Q and R should turn it: %+v", a.carry)
	check.ErrorIf(t, a.turnKeys(a.where()) != "Q or R", "the button names keys that move it: %s", a.turnKeys(a.where()))
	pressKeys(a, binding.MouseRight)
	check.ErrorIf(t, a.carry.id != 0 || a.panel != "gear", "a right click should put it back")
	pressKeys(a, binding.MouseRight, binding.MouseRight)
	check.ErrorIf(t, a.panel != "", "a right click opened the menu")
	pressKeys(a, ebiten.KeyEscape)
	check.ErrorIf(t, a.panel != "menu", "Esc should open the menu")
}

// Change the keys without touching any code.
func TestChangedKeys(t *testing.T) {
	a, _, packed, _ := bagGame(t)
	data, err := os.ReadFile("testdata/controls.lua")
	check.NoError(t, err)
	changed := strings.Replace(string(data), `"ArrowRight", "ArrowDown", "R"`, `"MouseMiddle"`, 1)
	a.binds, err = binding.Load(fstest.MapFS{"ui/controls.lua": {Data: []byte(changed)}})
	check.NoError(t, err)
	a.lift(packed, false)
	pressKeys(a, ebiten.KeyR, ebiten.KeyArrowRight)
	check.ErrorIf(t, a.carry.turn != 0, "an old key still turned it")
	pressKeys(a, binding.MouseMiddle)
	check.ErrorIf(t, a.carry.turn != 1, "the new key did nothing")
	said := a.buttonText("turn", "Turn")
	check.ErrorIf(t, !strings.Contains(said, "Middle click"), "the button still says %q", said)
}

func TestArrowGoesStraightAhead(t *testing.T) {
	from := zone{x: 100, y: 0, w: 200, h: 100}
	below := []zone{{x: 100, y: 150, w: 40, h: 40}, {x: 100, y: 300, w: 200, h: 40}, {x: 400, y: 0, w: 100, h: 100}}
	check.ErrorIf(t, closest(below, from, [2]int{0, 1}) != 0, "down skipped the small item just below")
	check.ErrorIf(t, closest(below, from, [2]int{1, 0}) != 2, "right missed the item alongside")
	check.ErrorIf(t, closest(below, from, [2]int{0, -1}) != -1, "up found something")
}

// The picture has to stay inside the shape, wherever the shape starts.
func TestPictureFitsShape(t *testing.T) {
	tee := engine.Shape{{X: 1, Y: 0}, {X: 0, Y: 1}, {X: 1, Y: 1}, {X: 2, Y: 1}}
	for _, tc := range []struct {
		shape engine.Shape
		x, y  float64
		size  int
	}{
		{tee, 1.5, 1.5, 1}, {crook, .5, 1.5, 1}, {bar, 1, .5, 1}, {block(2).At(3, 1), 4, 2, 2},
		{append(block(2), engine.Cell{X: 2, Y: 0}), 1, 1, 2},
	} {
		x, y, size := widest(tc.shape)
		check.ErrorIf(t, x != tc.x || y != tc.y || size != tc.size, "%v: %v, %v, size %d", tc.shape, x, y, size)
	}
}

// A mistake in either file must stop the game before a run starts.
func TestInventoryWindowsMatch(t *testing.T) {
	sheets, err := dialog.Load(previewFiles(t))
	check.NoError(t, err)
	weapon := engine.Container{Key: "weapon", Slot: true, Columns: 1, Rows: 1}
	pack := engine.Container{Key: "pack", Columns: 4, Rows: 3}
	wide, extra, wrong := pack, weapon, weapon
	wide.Columns, extra.Key, wrong.Slot = 7, "ring", false
	for want, need := range map[string]engine.Inventory{
		"":                  {Window: "mixed", Containers: []engine.Container{weapon, pack}},
		"needs a window":    {Window: "missing", Containers: []engine.Container{weapon, pack}},
		"too small":         {Window: "mixed", Containers: []engine.Container{weapon, wide}},
		"wrong kind":        {Window: "mixed", Containers: []engine.Container{wrong, pack}},
		"no place for ring": {Window: "mixed", Containers: []engine.Container{weapon, pack, extra}},
		"shows something":   {Window: "mixed", Containers: []engine.Container{pack}},
	} {
		err := checkInventories([]engine.Inventory{need}, sheets)
		check.ErrorIf(t, (want == "") != (err == nil) || err != nil && !strings.Contains(err.Error(), want), "want %q, got %v", want, err)
	}
}

// The shipped classes need a matching window, and their gear needs pictures.
func TestShippedInventory(t *testing.T) {
	content, err := engine.Load(os.DirFS("../../assets/core"))
	check.NoError(t, err)
	look := os.DirFS("../../assets/look")
	sheets, err := dialog.Load(look)
	check.NoError(t, err)
	check.NoError(t, checkInventories(content.Inventories(), sheets))
	for _, start := range content.Starts(1, nil) {
		r, err := content.New(start)
		check.NoError(t, err)
		for _, item := range r.View().Gear {
			check.NoError(t, picture.Find(look, "items/"+item.Art))
		}
	}
}
