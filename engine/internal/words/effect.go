package words

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	core "knifedrop/content"
	"knifedrop/engine/internal/model"
	"knifedrop/engine/player"
)

// Keep signs aligned with the effect lines. Scripts whose operation is
// only known at execution time deliberately have no predictive symbol.
func Signs(p *core.Pack, effects []core.Effect) []string {
	var signs []string
	for _, e := range said(p, effects) {
		signs = append(signs, core.ActionOf(p.Meaning(e).Op).Sign)
	}
	return signs
}

// Giving or removing a hidden aura says nothing, unless the author did.
func said(p *core.Pack, effects []core.Effect) []core.Effect {
	return slices.DeleteFunc(slices.Clone(effects), p.Silent)
}

// Effects are the lines on a card. What it does when you play it or hit with
// it needs no introduction, and there's little room for one.
func Effects(p *core.Pack, effects []core.Effect, now ...Now) []string {
	var out []string
	for i, e := range effects {
		switch {
		case p.Silent(e):
		case e.Text == "" && (e.When == "played" || e.When == "hit"):
			out = append(out, at(now, i).after(strings.TrimPrefix(upper(lead(p, e, false)+" · "), " · ")+happens(p, e, false), p, e))
		default:
			out = append(out, line(p, e, false, at(now, i)))
		}
	}
	return out
}

// Foe is what an enemy does by itself, and if it stands its ground.
func Foe(p *core.Pack, e core.Enemy, now ...Now) []string {
	lines := Traits(p, e.Effects, now...)
	if e.Fixed {
		return append([]string{"Nothing moves it or pushes past it"}, lines...)
	}
	return lines
}

// Traits are the lines on an enemy, where "it" is the enemy.
func Traits(p *core.Pack, effects []core.Effect, now ...Now) []string {
	return lines(p, effects, true, now...)
}

// Aura gives the lines on an aura, which an enemy or the player has. An
// author who writes the text says all of it.
func Aura(p *core.Pack, a core.Aura, stacks int, enemy bool, now ...Now) []string {
	if a.Text != "" {
		return []string{a.Text}
	}
	var out []string
	for i, e := range a.Effects {
		if e.Limit == "fight" {
			e.Limit = "ever" // for as long as this one lasts
		}
		for _, text := range lines(p, []core.Effect{total(p, e, stacks)}, enemy, at(now, i)) {
			out = append(out, ofAura(p, e, text))
		}
	}
	return append(out, endings(a, enemy)...)
}

func endings(a core.Aura, enemy bool) (out []string) {
	for _, rule := range []string{a.Ends, a.Fades} {
		if text := manners[rule]; text[0] != "" {
			out = append(out, pick(enemy, text[1], text[0]))
		}
	}
	return out
}

// OfAura corrects the words for taking health. Whoever gave the aura recovers
// it, and never loses any, whoever has it. An author's text knows that.
func ofAura(p *core.Pack, e core.Effect, text string) string {
	if m := p.Meaning(e); m.Op != "drain" || m.Text != "" {
		return text
	}
	const giver = "whoever gave this"
	return strings.NewReplacer("and it recovers", "and "+giver+" recovers", "and you recover", "and "+giver+" recovers",
		"Everyone", "Everyone except "+giver, "Every enemy", "Every enemy except "+giver,
		"Every other enemy", "Every other enemy except "+giver).Replace(text)
}

// Total is what all the stacks do together. That's the number that matters
// to someone who has them. Another number loses a shared effect's words, so
// leave it alone if they're all there is.
func total(p *core.Pack, e core.Effect, stacks int) core.Effect {
	m := p.Meaning(e)
	if stacks < 2 || e.Flat || m.Script != "" || p.Auras[m.Aura].Hidden {
		return e
	}
	if m.Op == "aura" {
		m.Amount = max(1, m.Amount)
	}
	e.Amount = m.Amount * stacks
	return e
}

// How an aura ends, for the player's own and for an enemy's.
var manners = map[string][2]string{
	"hit":    {"Ends after the next attack on you", "Ends after the next attack on it"},
	"attack": {"Ends after your next attack", "Ends after its next attack"},
	"giver":  {"Ends when the enemy that gave it dies", "Ends when the enemy that gave it dies"},
	"turn":   {"Loses 1 each turn", "Loses 1 each turn"},
	"effect": {"Loses 1 each time it’s used", "Loses 1 each time it’s used"},
	"amount": {"Loses 1 for each point it uses", "Loses 1 for each point it uses"},
}

// Explain says what each condition that a card gives would do, and each die
// with effects that it rolls. You need to know that before you play it.
func Explain(p *core.Pack, effects []core.Effect) []player.Condition {
	return explain(p, effects, false)
}

// Explain does the same for a move, where foe is true. Who gets the aura
// decides how it reads, so an enemy's own target is the player.
func explain(p *core.Pack, effects []core.Effect, foe bool) []player.Condition {
	var out []player.Condition
	for _, e := range said(p, effects) {
		e = p.Meaning(e)
		kind := p.Dice[e.Die]
		for _, c := range carried(p, kind.Binding, kind.Enchants) {
			c.Name = kind.Name + " with " + c.Name
			out = append(out, c)
		}
		if a, ok := p.Auras[e.Aura]; ok && !a.Hidden && e.Op == "aura" {
			out = append(out, promised(p, a, e, foe))
		}
	}
	return out
}

// ExplainDie says what the binding on a die does, and how far along that is,
// then each enchant, and then each condition that any of them gives.
func ExplainDie(p *core.Pack, d model.Die, now ...Now) []player.Condition {
	effects := slices.Clone(p.Bindings[d.Binding].Effects)
	for _, key := range different(d.Enchants[:]) {
		effects = append(effects, p.Enchants[key].Effects...)
	}
	return append(carried(p, d.Binding, d.Enchants[:], now...), Explain(p, effects)...)
}

// Carried is what's on a die, by name. It stops at what that does. An enchant
// can roll a die that has it too, so going on from there would never end.
func carried(p *core.Pack, binding string, enchants []string, now ...Now) (out []player.Condition) {
	if x, ok := p.Bindings[binding]; ok {
		out = append(out, player.Condition{Name: x.Name, Effects: Die(p, x.Effects, now...)})
	}
	for _, key := range different(enchants) {
		x := p.Enchants[key]
		out = append(out, player.Condition{Name: x.Name, Effects: append(holding(x), Die(p, x.Effects)...)})
	}
	return out
}

func holding(x core.Enchant) []string {
	if !x.Holds {
		return nil
	}
	return []string{"With this face up, you can hold the die for your next turn instead of rolling it"}
}

// Different has each key once, in the order of the faces.
func different(faces []string) (out []string) {
	for _, key := range faces {
		if key != "" && !slices.Contains(out, key) {
			out = append(out, key)
		}
	}
	return out
}

// Die gives the lines on a die. They're about that one die, where the same moment on an item is about
// any card or any die.
func Die(p *core.Pack, effects []core.Effect, now ...Now) []string {
	var out []string
	for i, e := range effects {
		for _, text := range lines(p, []core.Effect{e}, false, at(now, i)) {
			out = append(out, ofDie(p, e, text))
		}
	}
	return out
}

// OfDie only changes the game's own words. An author's text is already about
// the die that it's on.
func ofDie(p *core.Pack, e core.Effect, text string) string {
	if e.Text != "" {
		return text
	}
	check := strings.TrimSpace(proviso(p, e, false))
	text = strings.Replace(text, check, strings.Replace(check, "you paid with", "it shows", 1), 1)
	if hook := core.HookOf(e.When); hook.Die != "" {
		return hook.Die + strings.TrimPrefix(text, hook.When)
	}
	return text
}

// Promised is a condition as it would be for whoever gets it.
func promised(p *core.Pack, a core.Aura, e core.Effect, foe bool) player.Condition {
	enemy := true
	switch e.Reaches() {
	case "player":
		enemy = false
	case "self":
		enemy = foe
	case "target":
		enemy = !foe
	}
	c := player.Condition{Name: a.Name, Stacks: a.Fit(e.Amount), Harmful: a.Harmful, Effects: Aura(p, a, a.Fit(e.Amount), enemy)}
	if turns := cmp.Or(e.Turns, a.Turns); turns > 0 {
		c.Effects = append(c.Effects, "Lasts "+Count(turns, "turn"))
	}
	return c
}

// Does is what the effects on a piece of equipment do.
func Does(p *core.Pack, g core.Gear, now ...Now) string {
	return Sentences(lines(p, g.Effects, false, now...))
}

// Gives is what the conditions from some effects would do.
func Gives(p *core.Pack, effects []core.Effect) string { return prose(Explain(p, effects)) }

// Prose is what some conditions do, in one paragraph.
func prose(conditions []player.Condition) string {
	var all []string
	for _, c := range conditions {
		text := Stacks(c.Name, c.Stacks) + ": " + Sentences(c.Effects)
		if len(c.Effects) > 0 && !slices.Contains(all, text) {
			all = append(all, text)
		}
	}
	return strings.Join(all, " ")
}

// Sentences joins lines that are read next to other sentences.
func Sentences(lines []string) string {
	all := make([]string, len(lines))
	for i, text := range lines {
		all[i] = strings.TrimRight(text, ".") + "."
	}
	return strings.Join(all, " ")
}

// Condition names one that someone has, with what's left of it.
func Condition(c player.Condition) string {
	text := Stacks(c.Name, c.Stacks)
	if c.Turns > 0 {
		text += " · " + Count(c.Turns, "turn") + " left"
	}
	return text
}

// Happened names what numbers alone can't show. It's empty for the rest.
func Happened(e player.Event) string {
	switch e.Kind {
	case "act":
		return e.Name
	case "aura":
		return Stacks(e.Name, e.Amount)
	case "cleanse":
		return e.Name + " ends"
	case "plan":
		return "Changes its plan"
	case "draw":
		return "Draw " + Count(e.Amount, "card")
	case "later":
		return pick(e.Target == 0, fmt.Sprintf("Draw %d more next turn", e.Amount), "1 more die next turn")
	}
	return ""
}

func lines(p *core.Pack, effects []core.Effect, enemy bool, now ...Now) []string {
	var out []string
	for i, e := range effects {
		hook := core.HookOf(e.When)
		if p.Silent(e) || e.Text == "" && (pick(enemy, hook.Foe, hook.When) == "" || pointless(p.Meaning(e), enemy)) {
			continue // this never happens to them
		}
		out = append(out, line(p, e, enemy, at(now, i)))
	}
	return out
}

// Pointless is an aura that would get in the way of your move, because you
// have it or an enemy aims it at you. You have none.
func pointless(e core.Effect, enemy bool) bool {
	return core.ActionOf(e.Op).Side == "enemy" && e.Reaches() == pick(enemy, "target", "self")
}

// An effect's own text is the whole line. The words of a shared effect can't
// know when it happens, so the line starts with that.
func line(p *core.Pack, e core.Effect, enemy bool, now Now) string {
	if e.Text != "" {
		return now.after(e.Text, p, e)
	}
	hook := core.HookOf(e.When)
	when := strings.TrimSuffix(pick(enemy, hook.Foe, hook.When)+", "+lead(p, e, enemy), ", ")
	return now.after(when+" · "+happens(p, e, enemy), p, e)
}

// Happens is the outcome, with what makes it stronger and what it needs.
func happens(p *core.Pack, e core.Effect, enemy bool) string {
	text := neighbours(p, p.Meaning(e), enemy)
	if checkFirst(p.Meaning(e), enemy) {
		return text // and the line starts with the check
	}
	return text + proviso(p, e, enemy)
}

func ordinal(n int) string {
	suffix := "th"
	if n%100 < 11 || n%100 > 13 {
		suffix = map[int]string{1: "st", 2: "nd", 3: "rd"}[n%10]
	}
	if suffix == "" {
		suffix = "th"
	}
	return fmt.Sprint(n) + suffix
}

func holder(on string, enemy bool) string {
	switch on {
	case "any":
		return "any enemy"
	case "all":
		return "every enemy"
	case "target":
		return pick(enemy, "you", "the enemy")
	case "player":
		return "you"
	}
	return pick(enemy, "it", "you")
}

func number(c core.Check) string {
	switch {
	case c.None:
		return "no "
	case c.Most > 0 && c.Least == c.Most:
		return fmt.Sprintf("exactly %d ", c.Least)
	case c.Most > 0 && c.Least > 0:
		return fmt.Sprintf("%d to %d ", c.Least, c.Most)
	case c.Most > 0:
		return fmt.Sprintf("at most %d ", c.Most)
	case c.Least > 1:
		return fmt.Sprintf("at least %d ", c.Least)
	}
	return ""
}

// A script can depend on the hit. Never present a guessed outcome.
func outcome(p *core.Pack, e core.Effect, enemy bool) string {
	act := core.ActionOf(e.Op)
	switch {
	case e.Text != "":
		return e.Text
	case e.Script != "":
		return e.Script
	case act.Kind == "modify":
		return resize(e, enemy)
	case act.Side == "player":
		return supply(p, e, enemy)
	case act.Side == "enemy":
		return disruption(e, enemy)
	case act.Verb == "":
		return ""
	}
	return receives(p, e, act, recipient(e, enemy)) + gains(e, enemy)
}

// Gains is the other half of taking health from someone.
func gains(e core.Effect, enemy bool) string {
	if e.Op != "drain" {
		return ""
	}
	return pick(enemy, ", and it recovers as much", ", and you recover as much")
}

func receives(p *core.Pack, e core.Effect, act core.Action, who string) string {
	if who == "" && e.Op == "damage" && e.Reaches() == "target" {
		return fmt.Sprintf("Deal %d damage", e.Amount)
	}
	if who == "" {
		return upper(act.Verb) + " " + given(p, e)
	}
	return who + " " + act.Verb + pick(who == "You", "", "s") + " " + given(p, e)
}

// Supply is what only the player gets: cards and dice.
func supply(p *core.Pack, e core.Effect, enemy bool) string {
	var text string
	switch e.Op {
	case "draw":
		text = "Draw " + Count(e.Amount, "card")
	case "roll":
		text = extraDice(e.Amount, e.Turns, p.Dice[e.Die].Name)
		if e.Turns == 1 && (enemy || !core.HookOf(e.When).YourTurn) {
			text = strings.Replace(text, "this turn", "1 turn", 1) // it might have to wait for the next
		}
	case "grow":
		text = fmt.Sprintf("Add %d to its number (past %d, the rest is a new %s for this turn)", e.Amount, core.Highest, p.Dice[e.Die].Name)
	default:
		return ""
	}
	return pick(enemy, "You "+lower(text), text)
}

// Disruption gets in the way of an enemy's move, or moves the enemy itself. On the
// one that you aimed at, it reads the same as on any card.
func disruption(e core.Effect, enemy bool) string {
	who := recipient(e, enemy)
	if e.Reaches() == "target" {
		return map[string]string{
			"delay": fmt.Sprintf("Delay %d", e.Amount), "interrupt": "Interrupt cast", "dispel": "Dispel guard",
			"push": fmt.Sprintf("Push back %d", e.Amount), "pull": fmt.Sprintf("Pull forward %d", e.Amount), "swap": fmt.Sprintf("Swap with rank %d", e.Place),
		}[e.Op]
	}
	switch e.Op {
	case "delay":
		return fmt.Sprintf("%s is delayed by %d", who, e.Amount)
	case "interrupt":
		return who + " is interrupted"
	case "dispel":
		return pick(who == "It", "Its", who+"’s") + " guard ends"
	case "push":
		return who + " moves back " + Count(e.Amount, "place")
	case "pull":
		return who + " moves forward " + Count(e.Amount, "place")
	case "swap":
		return fmt.Sprintf("%s swaps with rank %d", who, e.Place)
	}
	return ""
}

func given(p *core.Pack, e core.Effect) string {
	if noun := core.ActionOf(e.Op).Noun; noun != "" {
		return fmt.Sprintf("%d %s", e.Amount, noun)
	}
	name := p.Auras[e.Aura].Name
	switch {
	case e.Op == "aura":
		return Stacks(name, p.Auras[e.Aura].Fit(e.Amount)) + lasts(e.Turns)
	case e.Op != "cleanse":
		return ""
	case e.Aura == "":
		return pick(e.Amount > 0, fmt.Sprintf("%d from harmful conditions", e.Amount), "every harmful condition")
	}
	return pick(e.Amount > 0, fmt.Sprintf("%s %d", name, e.Amount), "all "+name)
}

func lasts(turns int) string {
	if turns == 0 {
		return ""
	}
	return " for " + Count(turns, "turn")
}

// Stacks puts the number after the name, and leaves out a single one.
func Stacks(name string, n int) string {
	return strings.TrimSuffix(fmt.Sprintf("%s %d", name, max(1, n)), " 1")
}

// List joins parts of a sentence.
func List(parts []string) string {
	if len(parts) < 2 {
		return strings.Join(parts, "")
	}
	last := len(parts) - 1
	if last == 1 {
		return parts[0] + " and " + parts[1]
	}
	return strings.Join(parts[:last], ", ") + ", and " + parts[last]
}

// Your own effects talk to you, so "you" is left out.
func recipient(e core.Effect, enemy bool) string {
	switch e.Reaches() {
	case "rank":
		return fmt.Sprintf("The enemy at rank %d", e.Rank)
	case "all":
		return "Everyone"
	case "enemies":
		return "Every enemy"
	case "others":
		return pick(enemy || core.HookOf(e.When).Spares(), "Every other enemy", "Every enemy")
	case "player":
		return pick(enemy, "You", "")
	case "target":
		return pick(enemy, "You", pick(e.Op == "damage", "", "The enemy"))
	case "passed":
		return "The other one"
	}
	return pick(enemy, "It", "")
}

func resize(e core.Effect, enemy bool) string {
	verb := pick(e.When == "power", "deal", "take")
	verb = pick(enemy, "It "+verb+"s", upper(verb))
	a := core.ActionOf(e.Op)
	if a.Fixed+a.Percent == 0 {
		return verb + " no damage"
	}
	n := fmt.Sprintf("%d%s", e.Amount, pick(a.Percent != 0, "%", ""))
	return verb + " " + n + " " + pick(a.Fixed+a.Percent > 0, "more", "less") + " damage"
}

func pick(first bool, a, b string) string {
	if first {
		return a
	}
	return b
}

func upper(s string) string { return strings.ToUpper(s[:1]) + s[1:] }
func lower(s string) string { return strings.ToLower(s[:1]) + s[1:] }
