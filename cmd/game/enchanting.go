package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"knifedrop/player"
	"knifedrop/sim"
)

// What's on your dice, and choosing which one something should enchant. A badge under a die is on all of it. One over
// it is only on the side that's up.

// Change these to fit more on a die, or make what's there easier to see.
const (
	badgeSize   = .32 // next to the size of the die
	mostBadges  = 3   // in a row, and then it says how many more there are
	enchantsFor = 520.0
	netTall     = 104.0 // a die laid flat, in a tip
	choiceY     = 560.0
	choiceTall  = 150.0
)

// dieMark is one enchantment. It's a sign, or a coin of its own, or the first letter of its name. A curse is a different shape, as well as a different colour.
func (p pen) dieMark(m sim.DieMark, x, y, size float64) {
	c := p.kit.colour(cmp.Or(m.Symbol, string(m.ID)), onDark)
	if m.Bad {
		p.diamond(x, y, size*.72, ink)
		p.diamond(x, y, size*.64, red)
		p.diamond(x, y, size*.53, ink)
		c = cream
	} else {
		p.notched(x-size/2-2, y-size/2-2, size+4, size+4, size*.26, ink)
		p.notched(x-size/2, y-size/2, size, size, size*.22, pale)
		p.notched(x-size/2+1.5, y-size/2+1.5, size-3, size-3, size*.18, ink)
	}
	img := p.kit.picture("coins/" + string(m.ID))
	switch {
	case m.Symbol != "":
		p.symbol(m.Symbol, x, y, size*.72, c)
	case img != nil:
		in := size * .8 * 72 / 64 // there's a little room left around the edge
		p.tinted(img, x-in/2, y-in/2, in, in, c)
	default:
		p.write(bold, size*.72, x, y, c, middle, string([]rune(m.Name + " ")[0]))
	}
}

// dieMarks is a row of them, with its middle at x, y.
func (p pen) dieMarks(marks []sim.DieMark, x, y, size float64) {
	shown := marks
	if len(marks) > mostBadges {
		shown = marks[:mostBadges-1] // to leave room for the number
	}
	step := size * 1.12
	x -= step * float64(len(shown)-1) / 2
	for i, m := range shown {
		p.dieMark(m, x+step*float64(i), y, size)
	}
	if more := len(marks) - len(shown); more > 0 {
		p.tag(x+step*float64(len(shown))+size*.1, y, size*.62, bone, fmt.Sprintf("+%d", more))
	}
}

// worked is what's on a die: under it for the whole die, and over it for the side that's up.
func (p pen) worked(n sim.DieNet, x, y, size float64) {
	p.dieMarks(n.Marks, x, y+size*.5, size*badgeSize)
	if n.Up > 0 {
		p.dieMarks(n.Sides[n.Up-1].Marks, x, y-size*.5, size*badgeSize)
	}
}

// blankDie is one you haven't rolled, so it doesn't show a number.
func (p pen) blankDie(n sim.DieNet, x, y, size float64) {
	b := p.kit.bodyOf(n)
	p.notched(x-size/2-2, y-size/2-2, size+4, size+4, size*.2, ink)
	p.notched(x-size/2, y-size/2, size, size, size*.17, b.lit(.7))
	if b.framed {
		p.notched(x-size*.36, y-size*.36, size*.72, size*.72, size*.1, b.lit(.3))
		p.notched(x-size*.31, y-size*.31, size*.62, size*.62, size*.08, b.lit(.7))
	}
}

// flatSide is one side of a die, seen from straight above.
func (p pen) flatSide(b dieBody, s sim.DieSide, x, y, size float64, up bool) {
	p.notched(x-size/2-3, y-size/2-3, size+6, size+6, size*.18, pick(up, lamp, ink))
	p.notched(x-size/2, y-size/2, size, size, size*.15, b.lit(pick(up, .9, .5)))
	p.pips(x, y, size, s.Shows, pick(s.Shows == 1, blood, ink))
	p.dieMarks(s.Marks, x, y+size*.5+size*.2, size*.4)
}

// net is all 6 sides in a row. The one that's up stands out.
func (p pen) net(n sim.DieNet, x, y, across float64) {
	b, step := p.kit.bodyOf(n), across/float64(len(n.Sides))
	for i, s := range n.Sides {
		p.flatSide(b, s, x+step*(float64(i)+.5), y+32, step*.74, n.Up == i+1)
	}
}

// aboutDie is every side of a die, and what's on it.
func aboutDie(n sim.DieNet, title string, how ...string) *tip {
	t := &tip{title: title}
	marks := sim.EveryMark(n)
	if n.Kind != sim.PlainDie || len(marks) > 0 {
		t.net = &n
	}
	for _, m := range marks {
		t.rows = append(t.rows, tipRow{name: m.Name, lasts: lasting(m), text: sentence(markWords(m)), mark: &m})
	}
	t.prose(how...)
	return t
}

// markWords is what it does. If it does nothing by itself, it's only there for cards to ask for.
func markWords(m sim.DieMark) string { return pick(m.Text == "", "some cards ask for this", m.Text) }

func lasting(m sim.DieMark) string {
	switch m.Turns {
	case 0:
		return ""
	case 1:
		return "this turn"
	}
	return fmt.Sprintf("%d turns", m.Turns)
}

// dieTitle says what it shows, and what kind it is if it's special.
func dieTitle(d player.Die) string {
	if d.Net.Kind == sim.PlainDie {
		return fmt.Sprintf("This die shows %d", d.Shows)
	}
	return fmt.Sprintf("%s: shows %d", d.Net.Name, d.Shows)
}

// comingDice is the ones you'll roll next turn, without what they'll show. It says how much room it took.
func (a *combatScene) comingDice(p pen, right, y float64) float64 {
	const size, most = 23.0, 6
	coming := a.view.Dice.Coming
	says := "Next turn:"
	if len(coming) > most {
		coming, says = nil, fmt.Sprintf("Next turn: %d dice", len(coming))
	}
	step := size + 6
	w := p.kit.width(plain, 21, says) + step*float64(len(coming)) + pick(len(coming) > 0, 6.0, 0)
	p.write(plain, 21, right-w, y, fog, left, says)
	for i, n := range coming {
		x := right - step*float64(len(coming)-i) + step/2
		p.blankDie(n, x, y, size)
		p.dieMarks(surely(n), x, y+size*.42, size*.62)
	}
	a.zone(zone{id: "coming", x: right - w, y: y - 20, w: w, h: 40, tip: a.aboutComing, clear: a.panelEdges(), between: underHealth})
	return w
}

// surely is what to show on a die before you've rolled it. If each side has something different, showing one of them would
// look like a promise.
func surely(n sim.DieNet) []sim.DieMark {
	if len(n.Marks) > 0 {
		return n.Marks[:1]
	}
	if marks := sim.EveryMark(n); len(marks) == 1 {
		return marks
	}
	return nil
}

func (a *combatScene) aboutComing() *tip {
	d := a.view.Dice
	t := says("Next turn", fmt.Sprintf("You'll have %d dice. You can't tell what they'll show", d.Next))
	count := map[string]int{}
	var order []string
	for _, n := range d.Coming {
		words := n.Name
		if marks := sim.EveryMark(n); len(marks) > 0 {
			words += ": " + strings.Join(markNames(marks), ", ")
		}
		if count[words]++; count[words] == 1 {
			order = append(order, words)
		}
	}
	for _, words := range order {
		t.prose(fmt.Sprintf("%d × %s", count[words], words))
	}
	return t
}

func markNames(marks []sim.DieMark) []string {
	var names []string
	for _, m := range marks {
		names = append(names, m.Name)
	}
	return names
}

// putting is something that enchants a die, once you've chosen everything else about it.
type putting struct {
	use  sim.Command
	what sim.Enchanting
}

// carryOut does something, unless you still have to choose a die for it to enchant.
func (a *combatScene) carryOut(c sim.Command, e *sim.Enchanting) {
	spare := a.unpaid(c.Dice)
	if e == nil || c.Way == sim.Absorb || len(spare) == 0 {
		a.do(c)
		return
	}
	a.letGo()
	a.from, a.which, a.putting = "enchant", -1, &putting{c, *e}
	if !slices.ContainsFunc(spare, func(d player.Die) bool { return d.Like != spare[0].Like }) {
		a.putOn(spare[0].Num) // there's only one choice
	}
}

func (a *combatScene) unpaid(paid []int) []player.Die {
	if !a.usesDice() {
		return nil
	}
	return slices.DeleteFunc(slices.Clone(a.view.Dice.Now), func(d player.Die) bool { return slices.Contains(paid, d.Num) })
}

// couldEnchant is whether you could choose this die.
func (a *combatScene) couldEnchant(num int) bool {
	return a.putting != nil && a.dieNow(num) != nil && !slices.Contains(a.putting.use.Dice, num)
}

// putOn chooses the die. Some things need a side too.
func (a *combatScene) putOn(num int) {
	if !a.couldEnchant(num) {
		a.refuse("You're using that die to pay.")
		return
	}
	a.putting.use.Die, a.which = num, num
	if !a.putting.what.OneSide {
		a.do(a.putting.use)
	}
}

// putOnSide is the last thing to choose.
func (a *combatScene) putOnSide(side int) {
	c := a.putting.use
	c.Side = side
	a.do(c)
}

// choosingDice says what to do next, over your cards.
func (a *combatScene) choosingDice(p pen) {
	switch {
	case a.from == "borrow":
		a.asks(p, "Choose a die to borrow")
		a.lendables(p)
	case a.putting == nil:
	case a.putting.use.Die == 0:
		words := "Choose a die for " + a.putting.what.Name
		for _, d := range a.unpaid(a.putting.use.Dice) {
			if a.hot(dieZone(d.Num)) || a.which == d.Num {
				words = fmt.Sprintf("Put %s on this %d", a.putting.what.Name, d.Shows)
			}
		}
		a.asks(p, words)
	default:
		a.asks(p, "Choose a side for "+a.putting.what.Name)
		a.sides(p)
	}
}

// sides is every side of the die you've chosen.
func (a *combatScene) sides(p pen) {
	d := a.dieNow(a.putting.use.Die)
	if d == nil {
		return
	}
	b := p.kit.bodyOf(d.Net)
	for i, s := range d.Net.Sides {
		up := d.Net.Up == i+1
		x := a.dieChoice(p, i, len(d.Net.Sides), fmt.Sprintf("side%d", i+1), pick(up, "Now up", ""), func() { a.putOnSide(i + 1) }, func() *tip { return aboutDie(d.Net, fmt.Sprintf("The side that shows %d", s.Shows)) })
		p.flatSide(b, s, x, choiceY+62, 72, up)
	}
}

func (a *combatScene) lendables(p pen) {
	all := a.view.Dice.Lendables
	for i, l := range all {
		x := a.dieChoice(p, i, len(all), fmt.Sprintf("borrow%d", l.Own), l.Net.Name, func() { a.do(sim.Command{Kind: sim.Borrow, To: l.Own}) }, func() *tip {
			return aboutDie(l.Net, l.Net.Name, "Roll it now, and not next turn")
		})
		p.blankDie(l.Net, x, choiceY+60, 74)
		p.dieMarks(sim.EveryMark(l.Net), x, choiceY+60+37, 24)
	}
}

// dieChoice is one of a row of things to press. It gives back its middle, so you can draw on it.
func (a *combatScene) dieChoice(p pen, i, n int, id, words string, do func(), t func() *tip) float64 {
	const gap = 14.0
	w := math.Min(150, 1200/float64(n)-gap)
	x := wide/2 + (float64(i)-float64(n-1)/2)*(w+gap)
	p.notched(x-w/2-4, choiceY-4, w+8, choiceTall+8, 15, ink)
	p.notched(x-w/2, choiceY, w, choiceTall, 13, pick(a.hot(id), pale, ridge))
	p.notched(x-w/2+3, choiceY+3, w-6, choiceTall-6, 11, trayFloor)
	p.fitted(label, 21, x, choiceY+choiceTall-20, w-16, bone, middle, words)
	a.zone(zone{id: id, x: x - w/2, y: choiceY, w: w, h: choiceTall, do: do, tip: t})
	return x
}

// asks is a line over your cards that says what to choose.
func (a *combatScene) asks(p pen, words string) {
	const x, y, edge = 960.0, 758.0, 22.0
	w := p.kit.width(label, 26, words)
	p.notched(x-w/2-edge, y-29, w+2*edge, 58, 10, ink)
	p.write(label, 26, x, y, bone, middle, words)
}

// showEnchanted puts new badges on, with a flash.
func (a *app) showEnchanted(e sim.Event) {
	if a.next == nil || a.next.Dice == nil {
		return
	}
	then := a.next.Dice.Now
	a.changeDice(func(d *player.Dice) {
		for i, was := range d.Now {
			d.Now[i] = nowEnchanted(was, then, e.Dice)
		}
	})
	if fight, ok := a.scene.(*combatScene); ok {
		fight.flashDice(e.Dice)
	}
}

// nowEnchanted is a die as it will be, if it's one of the ones that just changed.
func nowEnchanted(was player.Die, then []player.Die, changed []sim.Die) player.Die {
	now := first(then, func(d player.Die) bool { return d.Num == was.Num })
	if now == nil || !slices.ContainsFunc(changed, func(d sim.Die) bool { return d.Num == was.Num }) {
		return was
	}
	return *now
}

func (a *combatScene) flashDice(dice []sim.Die) {
	for _, d := range dice {
		if s := a.sprite(d.Num); s != nil {
			s.enchanted = a.now
		}
	}
}

// paidCard is how a card would be with certain dice on it. It's kept until something changes.
type paidCard struct {
	from *player.Card
	dice []int
	card player.Card
	face face
}

// paid is a card in your hand, with what the dice on it would change. If you're holding a die over it, that counts too.
func (a *combatScene) paid(i int) (*player.Card, face) {
	c := &a.view.Hand[i]
	dice := a.trying(i)
	if len(dice) == 0 || a.busy() || !c.Dice.Pays(a.view.Dice.Show(dice)) {
		return c, a.faceOf(i)
	}
	if p := a.paidCards[c.Num]; p != nil && p.from == c && slices.Equal(p.dice, dice) {
		return &p.card, p.face
	}
	card, ok := a.paidWith(c.Num, dice)
	if !ok || len(card.Targets) < len(c.Inspect().Targets) {
		card = *c // some targets cost more, so these dice aren't enough for them
	}
	if a.paidCards == nil {
		a.paidCards = map[int]*paidCard{}
	}
	p := &paidCard{c, dice, card, handFace(card)}
	a.paidCards[c.Num] = p
	return &p.card, p.face
}

func (a *combatScene) faceOf(i int) face {
	if i < len(a.sprites) && a.sprites[i].card == &a.view.Hand[i] {
		return a.sprites[i].face
	}
	return handFace(a.view.Hand[i])
}

// trying is the dice on a card, with any that you're about to put there.
func (a *combatScene) trying(i int) []int {
	c := a.view.Hand[i]
	switch {
	case !a.usesDice() || c.Item || len(c.Dice.Sockets) == 0:
		return nil
	case a.from == "die" && a.over(i) && a.dieNow(a.which) != nil:
		return a.joined(c, a.which)
	case a.from == "hand" && a.which == i:
		return a.paying(c)
	}
	return a.seated[c.Num]
}
