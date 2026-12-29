package main

import "github.com/hajimehoshi/ebiten/v2"

// Panel instances keep their own selection, scroll position and fade.
// Closing the top panel reveals the exact one that launched it.
type overlay interface {
	draw(pen)
	sceneBound() bool
	hidesScene() bool
}

// A room's dialogs close with it. Settings and their symbol reference
// can stay open across a transition already underway.
func (*ui) sceneBound() bool    { return false }
func (*runUI) sceneBound() bool { return true }
func (*ui) hidesScene() bool    { return false }

type panel struct {
	overlay
	opened float64
}

const panelFade = 130

func (a *ui) top() overlay {
	if len(a.panels) == 0 {
		return nil
	}
	return a.panels[len(a.panels)-1].overlay
}

func (a *ui) push(o overlay) {
	a.ptr.retire()
	a.panels = append(a.panels, panel{o, a.now})
}

func (a *ui) pop() {
	a.ptr.retire()
	a.letGo()
	last := len(a.panels) - 1
	a.panels[last] = panel{}
	a.panels = a.panels[:last]
}

// Toolbar shortcuts switch directly between peers. A dialog opened
// inside another panel uses push instead, so Back returns to its parent.
func toggle[P overlay](a *runUI, next P) {
	if _, same := a.top().(P); same {
		a.pop()
		return
	}
	a.letGo()
	a.panels = nil
	a.push(next)
}

func (a *runUI) openDeck() { toggle(a, &deckPanel{a}) }
func (a *runUI) openMap() {
	if a.view.Row != nil {
		toggle(a, &mapPanel{a})
	}
}
func (a *runUI) openOwn() { toggle(a, &cardPanel{runUI: a}) }

func (a *ui) testing() bool {
	_, ok := a.top().(*testMenu)
	return ok
}

// A panel masks the shortcuts underneath it even if it handles no
// keys of its own. Search also consumes the game's single-letter keys.
func (a *app) handleKeys() {
	// Find draws its own full-screen overlay. Mask the toolbar as well
	// as combat until a selection is complete or Escape cancels it.
	if scene, ok := a.scene.(*combatScene); ok && scene.way != nil && a.top() == nil {
		a.shortcut([]shortcut{{ebiten.KeyArrowRight, func() { scene.turnFind(1) }}, {ebiten.KeyArrowLeft, func() { scene.turnFind(-1) }}})
		return
	}
	if a.session != nil && !a.testing() && a.shortcut([]shortcut{
		{ebiten.KeyD, a.openDeck}, {ebiten.KeyI, a.openOwn}, {ebiten.KeyM, a.openMap},
	}) {
		return
	}
	if top := a.top(); top == nil {
		a.scene.keys()
	} else if panel, ok := top.(interface{ panelKeys() }); ok {
		panel.panelKeys()
	}
}

// Full-screen panels with opaque artwork can skip all scene drawing
// after their fade. Translucent mod artwork always reveals the scene.
func (a *ui) covered() bool {
	return len(a.panels) != 0 && a.now-a.panels[0].opened >= panelFade && a.panels[0].hidesScene()
}

func (a *ui) overlay(p pen) {
	for _, screen := range a.panels {
		a.cover()
		screen.draw(p.faded((a.now - screen.opened) / panelFade))
	}
}
