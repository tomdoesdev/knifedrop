package main

import "knifedrop/engine"

// Inspecting a slot is local. Use starts targeting, and only picking a
// legal top card commits a command or spends a charge.
type toolSelection struct {
	id     engine.ID
	aiming bool
}

func (a *screens) item(id engine.ID) engine.Tool {
	for _, tool := range a.view.Belt {
		if tool.ID == id {
			return tool
		}
	}
	return engine.Tool{}
}

// A zero target asks whether there is any legal stack for this copy.
func (a *screens) itemChoice(id, top engine.ID) (engine.Command, bool) {
	for _, c := range a.choices {
		if c.Source == id && id != 0 && (top == 0 || c.Target == top) {
			return c, true
		}
	}
	return engine.Command{}, false
}

func (a *app) chooseItem(z zone) {
	if z.kind == "item" {
		a.tools = toolSelection{id: pick(a.tools.id == z.id, engine.ID(0), z.id)}
		return
	}
	if _, ok := a.itemChoice(z.id, 0); ok && a.tools.id == z.id {
		a.tools.aiming = !a.tools.aiming
	}
}

// Existing shortcuts arm the first available copy with that effect.
// An item selected by mouse always keeps its own identity.
func (a *app) selectTool(action string) {
	for _, item := range a.view.Belt {
		if c, ok := a.itemChoice(item.ID, 0); ok && c.Action == action {
			a.tools = toolSelection{id: item.ID, aiming: !a.tools.aiming || a.tools.id != item.ID}
			return
		}
	}
}

// The target, its label and its hit area must agree on eligibility.
func (a *screens) roomTarget(top engine.ID) bool {
	if !a.tools.aiming {
		return true
	}
	_, ok := a.itemChoice(a.tools.id, top)
	return ok
}

// An invalid target is never a fallback room visit.
func (a *app) useRoom(id engine.ID) {
	// A numbered shortcut can point at an empty pile. Zero is only
	// a wildcard for checking availability, never for committing a use.
	if id == 0 {
		return
	}
	if !a.tools.aiming {
		a.act("enter", id)
		return
	}
	if c, ok := a.itemChoice(a.tools.id, id); ok {
		a.commit(c)
	}
}
