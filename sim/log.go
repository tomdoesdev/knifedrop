package sim

import (
	"fmt"
	"slices"
	"strings"
)

// The log is everything that's happened in a fight, sorted by who it happened to, with what
// caused it. It's made from the same events the player's already been told about, so there's
// never a secret in it.

// Side is which half of the log something goes in.
type Side string

const (
	ToYou Side = "to_you" // what happened to you, and what your enemies did
	ByYou Side = "by_you" // what you did to them
)

// LogLine is one thing that happened.
type LogLine struct {
	Round int
	Side  Side
	Text  string
}

// Cause is what made something happen.
type Cause struct {
	What string  // a card, an item, an ability, or an aura. Nothing if an enemy just did it
	By   Subject // the enemy who did it, or whose aura it was
	Who  string  // the same enemy, in words

	Gave string // for damage from an aura, whatever gave it to them

	// These are for showing it, and never for telling the player.
	ID    string  // the ID of What
	About Subject // for an aura, the enemy it was reacting to, such as who you hit. You if there wasn't one
}

// side is the half of the combat log where this event belongs. A helpful
// aura on an enemy goes with their actions, and your own noise is omitted.
func (e Event) side(cat *Catalog) Side {
	switch e.Kind {
	case PlayerAttacked, EnemyMissed, BlockGained, BlockKept, Healed,
		ExertionRaised, Overexerted, PipsLocked, CardAdded, ChainBroken, EnemyWaited,
		EnemyPrepared, EnemyWoundUp, EnemyJoined, EnemyRose, EnemyHealed, PlacedLost:
		return ToYou
	case EnemyHurt, EnemyDied, EnemyPushed, EnemyDragged, EnemyBroken, EnemyDelayed,
		EnemyLostTurn, EnemyStood, EnemyStuck, PlayedAgain, CardPlaced, StrikeLanded:
		return ByYou
	case AuraBrought, AuraGained, AuraEnded, AuraRefused:
		return byPlayer(e.Who != You && e.Aura.Kind(cat).bad())
	case AuraHurt, HitStopped:
		return byPlayer(e.Who != You)
	case EnemyMoved:
		return byPlayer(e.Cause.What != "" && e.Cause.By == You)
	case NoiseMade:
		if e.Who == You {
			return ""
		}
	default:
		return ""
	}
	return ToYou
}

func byPlayer(yes bool) Side {
	return pick(yes, ByYou, ToYou)
}

// Log is everything worth saying that's happened so far, oldest first.
func (f *Fight) Log() []LogLine {
	var all []LogLine
	round := 1
	for _, e := range f.log {
		if e.Kind == TurnStarted {
			round = e.Amount
		}
		if side := e.side(f.Catalog); side != "" {
			all = append(all, LogLine{Round: round, Side: side, Text: e.logged()})
		}
	}
	return all
}

// arrivals already say which rank someone's in now.
var arrivals = []EventKind{EnemyPushed, EnemyDragged, EnemyMoved, EnemyJoined, EnemyRose}

// caused is whatever's worth saying the cause of. The rest already say it, or it's obvious.
var caused = []EventKind{EnemyHurt, AuraGained, BlockGained, Healed, ExertionRaised, CardAdded, EnemyHealed}

// logged is what the player's told, with which enemy it was, where it came from, and how any
// damage came to that much.
func (e Event) logged() string {
	if !slices.Contains(arrivals, e.Kind) && e.Which != "" {
		e.Name = e.Which
	}
	if e.Kind == PlayerAttacked && !e.FullyDodged() {
		return e.attacked()
	}
	text, stop := strings.CutSuffix(e.String(), ".")
	if !stop {
		return text // it ends some other way, and says enough
	}
	if e.Kind == AuraEnded && e.Who != You {
		text = fmt.Sprintf("%s ends on the %s", e.Text, e.Name)
	}
	return text + e.from() + e.worked() + "."
}

// from is what caused it, if that's worth saying.
func (e Event) from() string {
	from := e.Cause.words(e.Who)
	if from == "" || from == e.Text || !slices.Contains(caused, e.Kind) {
		return ""
	}
	return " from " + from
}

// worked is how damage came to that much, and who gave out the aura that did it.
func (e Event) worked() string {
	var why []string
	for _, s := range []string{e.Cause.Gave, e.Sum.words()} {
		if s != "" {
			why = append(why, s)
		}
	}
	if len(why) == 0 {
		return ""
	}
	return fmt.Sprintf(" (%s)", strings.Join(why, "; "))
}

// attacked is how hard an attack was, and then where all of it went.
func (e Event) attacked() string {
	d := e.Incoming.Dodge
	block, dodge, take := fmt.Sprintf("block %d", e.Blocked), fmt.Sprintf("dodge %d", d.Damage), fmt.Sprintf("take %d", e.Amount)
	went := take
	switch blocks, dodges := e.Blocked > 0, d.Damage > 0; {
	case blocks && dodges:
		went = fmt.Sprintf("%s, %s, and %s", block, dodge, take)
	case blocks:
		went = block + " and " + take
	case dodges:
		went = dodge + " and " + take
	}
	text := fmt.Sprintf("The %s attacks for %d%s: you %s.", e.Name, e.Sum.total(), e.worked(), went)
	if d.Cost > 0 {
		text += fmt.Sprintf(" Dodging uses %d exertion.", d.Cost)
	}
	return text
}

// words is how to say it about something that happened to someone. It's nothing if they only
// did it to themselves.
func (c Cause) words(to Subject) string {
	switch {
	case c.By == You || c.What != "" && c.By == to:
		return c.What
	case c.By == to:
		return ""
	case c.What == "":
		return "the " + c.Who
	}
	return fmt.Sprintf("the %s's %s", c.Who, c.What)
}

// causeNow is whatever's making things happen at the moment.
func (f *Fight) causeNow() Cause {
	return Cause{What: f.source.called(f.Catalog, ""), By: f.source.enemy, Who: f.which(f.source.enemy), ID: pick(f.source.hidden, "", f.source.name), About: f.reactsTo}
}

// which is an enemy's name, and where they are if there's another like them. It still knows
// anyone who's died.
func (f *Fight) which(who Subject) string {
	if who == You {
		return ""
	}
	i := f.enemyNumbered(who)
	if i < 0 {
		return f.Catalog.NewEnemy(f.cast[who-1], 0).Name()
	}
	e := f.Enemies[i]
	alike := countWhere(f.Enemies, func(o Enemy) bool { return o.ID == e.ID })
	if alike == 1 || e.At.Waiting() {
		return e.Name()
	}
	return fmt.Sprintf("%s in %s", e.Name(), e.At.Place())
}

// giversOf is everything that gave someone an aura.
func (f *Fight) giversOf(who Subject, id AuraID) string {
	var all []string
	for _, g := range f.grants {
		if !(heldAura{who, id}).keptBy(g) {
			continue
		}
		from := Cause{What: g.from.called(f.Catalog, id), By: g.from.enemy, Who: f.which(g.from.enemy)}.words(who)
		if from != "" && !slices.Contains(all, from) {
			all = append(all, from)
		}
	}
	return strings.Join(all, " and ")
}

// logOpening is what everyone starts the fight with, if something in particular gave it to
// them. Nobody's told about it any other way, so it only goes in the log.
func (f *Fight) logOpening() {
	for _, g := range f.grants {
		from := g.from.called(f.Catalog, g.aura)
		if from == "" || g.aura.Kind(f.Catalog).Hidden {
			continue
		}
		f.log = append(f.log, Event{
			Kind: AuraBrought, Who: g.on, Name: f.nameOf(g.on), Which: f.which(g.on),
			Aura: g.aura, Text: g.aura.stacked(f.Catalog, g.stacks), Cause: Cause{What: from},
		})
	}
}
