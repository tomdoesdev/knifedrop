package content

import (
	"errors"
	"fmt"
	"slices"
)

// Hook kinds distinguish changes to a number, prevention and reactions.
// The authoring UI and validator use the same vocabulary as the resolver.
type Hook struct{ Name, Kind, Label, When string }
type Action struct {
	Name, Kind, Label, Sign string
	Targeted                bool
}

var hooks = []Hook{
	{"power", "modify", "Attack power", "When calculating your attack"},
	{"prevent", "stop", "Prevent a hit", "Before taking a hit"},
	{"played", "after", "Card played", "When played"},
	{"hit", "after", "Direct hit", "After a direct hit"},
	{"turn", "after", "Turn starts", "At the start of your turn"},
	{"ending", "after", "Ending", "Before this effect is removed"},
	{"timeout", "after", "Time runs out", "Before this effect expires"},
	{"ended", "after", "Ended", "After this effect is removed"},
	{"cured", "after", "Cured", "After this effect is cured"},
	{"expire", "after", "Expires", "When this effect expires"},
}

var actions = []Action{
	{"add", "modify", "Increase damage", "damage", false},
	{"stop", "stop", "Prevent the hit", "shield", false},
	{"damage", "after", "Deal damage", "damage", true},
	{"block", "after", "Gain block", "block", false},
	{"heal", "after", "Recover health", "heal", false},
	{"aura", "after", "Gain a condition", "star", false},
	{"cleanse", "after", "Remove a condition", "clear", false},
}

// Return detached lists so a designer's draft cannot change the registry.
func Hooks() []Hook     { return slices.Clone(hooks) }
func Actions() []Action { return slices.Clone(actions) }

func ActionOf(id string) Action {
	for _, a := range actions {
		if a.Name == id {
			return a
		}
	}
	return Action{}
}

func HookOf(id string) Hook {
	for _, h := range hooks {
		if h.Name == id {
			return h
		}
	}
	return Hook{}
}

type Effect struct {
	When, Script, Op, Condition string
	Amount                      int
}

type Aura struct {
	Name    string
	Turns   int
	Effects []Effect
}

// Check the actual operation returned by Lua just as strictly as a table.
func (p *Pack) checkRequest(req Request) error {
	if ActionOf(req.Op).Name == "" || req.Amount < 0 || req.Amount > 999 {
		return errors.New("invalid operation")
	}
	if req.Op == "aura" || req.Op == "cleanse" {
		if _, ok := p.Auras[req.Condition]; !ok {
			return fmt.Errorf("unknown condition %s", req.Condition)
		}
	}
	return nil
}

func (p *Pack) validateEffects(v *checks, id string, effects []Effect) {
	for i, e := range effects {
		at := fmt.Sprintf("%s effect %d", id, i+1)
		hook := HookOf(e.When)
		v.want(hook.Name != "", at, "unknown hook "+e.When)
		if e.Script != "" {
			refs(v, at, p.Scripts, e.Script)
			v.want(e.Op == "" && e.Amount == 0 && e.Condition == "", at, "choose script or operation")
			continue
		}
		_, err := p.Operation(e, 0)
		v.want(err == nil, at, fmt.Sprint(err))
	}
}

// Operation is the only way a hook obtains an effect. Receiving a number
// and returning plain data never grants a script access to live state.
func (p *Pack) Operation(e Effect, amount int) (Request, error) {
	req := Request{Op: e.Op, Amount: e.Amount, Condition: e.Condition}
	var err error
	if e.Script != "" {
		req, err = p.Call(e.Script, amount)
	} else {
		err = p.checkRequest(req)
	}
	if err != nil {
		return Request{}, err
	}
	if ActionOf(req.Op).Targeted && e.When != "hit" && e.When != "played" {
		return Request{}, fmt.Errorf("%s has no target on %s", req.Op, e.When)
	}
	if HookOf(e.When).Kind != ActionOf(req.Op).Kind {
		return Request{}, fmt.Errorf("%s cannot run on %s", req.Op, e.When)
	}
	return req, nil
}

func (p *Pack) listeners(v *checks) {
	for id, a := range p.Auras {
		v.want(a.Turns > 0 && a.Name != "", id, "need a name and positive duration")
		p.validateEffects(v, id, a.Effects)
	}
	p.equipment(v)
}

func (p *Pack) equipment(v *checks) {
	for id, g := range p.Gear {
		p.validateEffects(v, id, g.Effects)
	}
	for id, c := range p.Cards {
		p.validateEffects(v, id, c.Effects)
	}
	for id, d := range p.Dice {
		p.validateEffects(v, id, d.Effects)
	}
	for id, e := range p.Enemies {
		p.validateEffects(v, id, e.Effects)
	}
}
