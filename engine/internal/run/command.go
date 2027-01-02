package run

import "knifedrop/engine/internal/fight"

// The stable recording and UI format is checked against the exact set of
// offers before decoding. Only the chosen fields reach the individual rule.
// Both execution and forecasts enter through this registry.
type answer interface{ apply(*transaction) error }

var commands = map[string]func(Command) answer{
	"claim":   func(c Command) answer { return claim{c.Branch} },
	"carve":   func(c Command) answer { return carve{c.Source, c.Branch} },
	"bind":    func(c Command) answer { return carve{die: c.Source} },
	"decline": func(Command) answer { return decline{} },
	"leave":   func(Command) answer { return leave{} },
	"accept":  func(Command) answer { return accept{} },
	"buy":     func(Command) answer { return buy{} },
	"combine": func(c Command) answer { return combine{c.Source, c.Target} },
	"rest":    func(Command) answer { return rest{} },
	"forget":  func(c Command) answer { return forget{c.Source} },
	"upgrade": func(c Command) answer { return upgrade{c.Source, c.Branch} },
	"swap":    func(c Command) answer { return useTool{c.Source, c.Target, (*board).Swap} },
	"peek":    func(c Command) answer { return useTool{c.Source, c.Target, (*board).Peek} },
	"pass":    func(c Command) answer { return pass{c.Source} },
	"enter":   func(c Command) answer { return enterRoom{c.Source} },
	"play": func(c Command) answer {
		return combatAnswer{fight.PlayCard{Source: c.Source, Target: c.Target, Modify: c.Modify, Dice: c.Payment()}}
	},
	"stow":    func(c Command) answer { return stow{c.Source, c.Place} },
	"unequip": func(c Command) answer { return unequip{c.Source} },
	"end":     func(Command) answer { return combatAnswer{fight.EndTurn{}} },
	"charge":  func(c Command) answer { return combatAnswer{fight.Charge{Source: c.Source, Roll: c.Roll}} },
	"redraw":  func(c Command) answer { return combatAnswer{fight.Redraw(c.Redraw)} },
	"ability": func(c Command) answer { return combatAnswer{fight.Ability{Roll: c.Roll}} },
	"hold":    func(c Command) answer { return combatAnswer{fight.Hold{Roll: c.Roll, On: true}} },
	"release": func(c Command) answer { return combatAnswer{fight.Hold{Roll: c.Roll}} },
	"borrow":  func(c Command) answer { return combatAnswer{fight.Borrow{Die: c.Source}} },
	"keep":    func(c Command) answer { return combatAnswer{fight.Keep{Offer: c.Source}} },
}

// A combat answer has no access to the transaction or the table.
type combatAnswer struct {
	move interface{ Apply(*fight.Resolver) error }
}

func (a combatAnswer) apply(t *transaction) error { return t.fighter().Resolve(a.move) }
func (t *transaction) resolve(c Command) error {
	decode := commands[c.Action]
	if decode == nil {
		return ErrInvalid
	}
	return decode(c).apply(t)
}
