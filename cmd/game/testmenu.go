package main

import (
	"math"
	"slices"
	"strings"
	"unicode"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/player"
	"knifedrop/session"
	"knifedrop/sim"
)

// The test menu gives you anything in the game, so you can try something without playing up to it. The
// key under Escape opens it. Everything it does is a cheat, which is a command like any other, so it's in
// the recording. testmenu_pages.go has what's on each page.

// shipped is set by build.sh. Whoever's playing the real game never sees any of this.
var shipped string

// testMenu is where you are in the test menu.
type testMenu struct {
	*runUI
	can    func(sim.Command) bool
	hurry  func()
	page   string
	search string
	stars  int  // that any card you add has
	first  int  // the first row that you can see, on a long page
	rows   int  // how many there are
	fits   int  // and how many fit
	about  int  // the number of the card you're changing
	climbs bool // the map gives you the stair to a stop, instead of taking you there
	sheds  bool // clicking an effect takes it away
	news   string

	all      player.Catalogue
	allStars int // what it was made for
}

type testPage struct {
	name string
	show func(*testMenu, pen)
}

var testPages = []testPage{
	{"Cards", (*testMenu).testCards}, {"Equipment", (*testMenu).testGear}, {"Fragments", (*testMenu).testFragments}, {"Effects", (*testMenu).testAuras},
	{"Your cards", (*testMenu).testOwn}, {"You", (*testMenu).testYou}, {"Map", (*testMenu).testMap},
}

func (a *app) toggleTests() {
	if a.session == nil || a.view.Ending != "" {
		a.testRun()
	}
	if a.session == nil {
		return // it said why
	}
	if a.debug == nil {
		a.debug = &testMenu{runUI: &a.runUI, can: a.session.Can, hurry: a.hurry, stars: 1, page: "Cards"}
	}
	a.debug.news = ""
	toggle(&a.runUI, a.debug)
}

// testRun starts a run that's never saved, so your real one's still there afterwards.
func (a *app) testRun() {
	setup, err := a.choice.Setup(a.catalog, a.seed)
	if err != nil {
		a.complain(err)
		return
	}
	a.startRun(session.New(a.catalog, a.dir, setup))
}

func (a *testMenu) turnTo(page string) {
	a.page, a.search, a.news, a.first, a.about = page, "", "", 0, 0
}

// everything is only worked out again if you want a different number of stars.
func (a *testMenu) everything() player.Catalogue {
	if a.allStars != a.stars {
		a.all, a.allStars = player.Everything(a.catalog, a.stars), a.stars
	}
	return a.all
}

// cheat does something straight away, and says so.
func (a *testMenu) cheat(c sim.Cheat, did string) {
	if !a.do(cheating(c)) {
		return
	}
	a.hurry()
	a.news = did
}

func cheating(c sim.Cheat) sim.Command { return sim.Command{Kind: sim.Cheating, Cheat: &c} }

// Keep search and scrolling local to the test panel.
func (a *testMenu) panelKeys() {
	if words := a.typing(a.search); words != a.search {
		a.search, a.first = words, 0
	}
	by := -int(math.Copysign(math.Ceil(math.Abs(a.in.scroll)), a.in.scroll))
	for key, rows := range map[ebiten.Key]int{ebiten.KeyArrowUp: -1, ebiten.KeyArrowDown: 1, ebiten.KeyPageUp: -a.fits, ebiten.KeyPageDown: a.fits} {
		if a.pressed(key) {
			by = rows
		}
	}
	a.first += by
	a.keepInSight()
}

// typing is what some words become, with whatever you've just typed.
func (a *testMenu) typing(words string) string {
	letters := []rune(words)
	for _, r := range a.in.typed {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == ' ' {
			letters = append(letters, r)
		}
	}
	if a.pressed(ebiten.KeyBackspace) && len(letters) > 0 {
		letters = letters[:len(letters)-1]
	}
	return string(letters)
}

func (a *testMenu) keepInSight() { a.first = max(0, min(a.first, a.rows-a.fits)) }

// matches is whether something has every word you're searching for.
func (a *testMenu) matches(about ...string) bool {
	all := strings.ToLower(strings.Join(about, " "))
	words := strings.Fields(strings.ToLower(a.search))
	return !slices.ContainsFunc(words, func(word string) bool { return !strings.Contains(all, word) })
}

func (a *testMenu) hidesScene() bool { return a.kit.opaque["halls/stone"] }

// tests is the whole menu.
func (a *testMenu) draw(p pen) {
	a.backdrop(p, "halls/stone", 8)
	a.veil(p, faint(ink, .8))
	x := 40.0
	for _, page := range testPages {
		x += a.testButton(p, "page "+page.name, x, 26, page.name, a.page == page.name, func() { a.turnTo(page.name) }) + 12
	}
	a.testButton(p, "close", 1770, 26, "Close", false, a.pop)
	a.rows, a.fits = 0, 0
	if page := first(testPages, func(p testPage) bool { return p.name == a.page }); page != nil {
		page.show(a, p)
	}
	a.keepInSight()
	p.write(label, 26, wide-40, 1048, lamp, right, a.news)
}

const testTall = 52.0

// testButton is as wide as its words, and says how wide that is.
func (a *testMenu) testButton(p pen, id string, x, y float64, words string, on bool, do func()) float64 {
	w := a.kit.width(bold, 26, words) + 40
	p.notched(x, y, w, testTall, 10, pick(on, lamp, pick(a.hot(id), fog, slate)))
	p.write(bold, 26, x+w/2, y+testTall/2, pick(on, ink, bone), middle, words)
	a.zone(zone{id: id, x: x, y: y, w: w, h: testTall, do: do})
	return w
}

// testLine is what a page is for, and what you're searching for.
func (a *testMenu) testLine(p pen, words string) {
	p.write(plain, 26, 40, 116, pale, left, words)
	p.notched(1400, 92, 480, 48, 10, ink)
	p.fitted(label, 26, 1420, 116, 440, pick(a.search == "", fog, bone), left, pick(a.search == "", "Type to search", a.search+"_"))
}

// long is a page with more on it than fits. It draws the ones you can see.
func (a *testMenu) long(p pen, box gridBox, across int, tall float64, n int, draw func(i int, x, y float64)) {
	a.rows, a.fits = (n+across-1)/across, max(1, int(box.h/tall))
	a.keepInSight()
	for i := a.first * across; i < min(n, (a.first+a.fits)*across); i++ {
		draw(i, box.x+box.w/float64(across)*float64(i%across), box.y+tall*float64(i/across-a.first))
	}
	if n == 0 {
		p.write(label, 30, box.x+box.w/2, box.y+80, fog, middle, "Nothing matches")
	}
	if a.rows > a.fits {
		h := box.h * float64(a.fits) / float64(a.rows)
		p.box(box.x+box.w+6, box.y, 8, box.h, ink)
		p.box(box.x+box.w+6, box.y+(box.h-h)*float64(a.first)/float64(a.rows-a.fits), 8, h, fog)
	}
}

// anyway is every stop on the map, whether or not there's a path to it.
func (a *testMenu) anyway(m player.Map) map[int]*player.Choice {
	all := map[int]*player.Choice{}
	do := pick(a.climbs, sim.CheatSetOff, sim.CheatTeleport)
	for i := range m.Stops {
		if c := cheating(sim.Cheat{Do: do, To: i}); a.can(c) {
			all[i] = &player.Choice{Command: c}
		}
	}
	return all
}

// Both physical keys open the developer menu on supported keyboard layouts.
func (a *app) wantsTests() bool {
	return shipped == "" && (a.pressed(ebiten.KeyBackquote) || a.pressed(ebiten.KeyIntlBackslash))
}
