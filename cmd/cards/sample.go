package main

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"knifedrop/sim"
)

// A designer can exercise an unsaved card against three debug opponents.
// Resolve a real command so costs, movement, reaction order and repeat
// limits match combat. Never leave these fixtures in the game library.
func (b *builder) sample(q question) (result *cardSample, err error) {
	id, files, err := b.sampleFiles(q)
	if err != nil {
		return nil, err
	}
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("trial failed: %v", p)
		}
	}()
	cat, err := sim.Compile(files, os.DirFS(filepath.Join(b.home, "scenarios/content")))
	if err != nil {
		return nil, err
	}
	if q.Star < 1 || q.Star > id.Kind(cat).MostStars() || q.Rank < 1 || q.Rank > 3 || !sim.EnemyID("debug_target").Known(cat) {
		return nil, errors.New("choose a valid star and test rank")
	}
	return samplePlay(cat, id, q)
}

func (b *builder) sampleFiles(q question) (sim.CardID, fs.FS, error) {
	if q.Do == "sample new" {
		_, plan, err := b.add(q.Card, q.From)
		return sim.CardID(idFor(q.Card.Name)), plan.files, err
	}
	_, changed, err := b.change(q.Card, q.Was)
	return sim.CardID(q.Card.ID), changed.files, err
}

// Only the trial receives this status. Put it on the chosen rank, on
// everyone in the line, or on the player before resolving the draft.
func (q question) sampleOpening(cat *sim.Catalog) (sim.OpeningAuras, error) {
	var setup sim.OpeningAuras
	if q.StartAura == "" {
		return setup, nil
	}
	id := sim.AuraID(q.StartAura)
	if !slices.Contains(cat.AuthorableAuras(), id) {
		return setup, errors.New("choose a known starting aura")
	}
	stack := []sim.AuraStack{{Aura: id, Stacks: 1}}
	switch q.Holder {
	case "you":
		setup.Yours = stack
	case "all":
		setup.Auras = [][]sim.AuraStack{stack, stack, stack}
	case "target":
		setup.Auras = make([][]sim.AuraStack, 3)
		setup.Auras[q.Rank-1] = stack
	default:
		return setup, errors.New("choose who starts with the aura")
	}
	return setup, nil
}

type cardSample struct {
	Words, Critical sim.Description
	Lines           []string
}

func samplePlay(cat *sim.Catalog, id sim.CardID, q question) (*cardSample, error) {
	deck := []sim.CardID{id, "debug_tap", "debug_pause", "debug_volley", "debug_pause", "debug_tap", "debug_pause"}
	s := sim.Setup{Deck: deck, Health: 40, MaxHealth: 50, Class: "debug_workshop", Adventurer: "debug_tester", Grown: []sim.Grown{{Card: id, Growth: sim.Growth{Upgrades: q.Star - 1}}}}
	var enemies []sim.Enemy
	for at := range sim.Rank(3) {
		enemies = append(enemies, cat.NewEnemy("debug_target", at))
	}
	var trace []sim.RuleStep
	opening, err := q.sampleOpening(cat)
	if err != nil {
		return nil, err
	}
	f := (sim.Trial{Trace: &trace, Opening: opening}).Fight(cat, 42, s, enemies)
	idx, err := sampleIndex(f, id)
	if err != nil {
		return nil, err
	}
	before := f.Copy(0)
	cmd := sim.Command{Kind: sim.PlayCard, Num: f.Hand[idx].Num, Target: sim.Rank(q.Rank - 1)}
	sample := sampleCaption(before, cmd)
	events, err := f.Apply(cmd)
	if err != nil {
		return nil, err
	}
	lines := actionDetails(before, f, events)
	sample.Lines = appendCalculations(appendHiddenEvents(lines, trace), trace)
	return sample, nil
}

// The public event stream omits even a refused or short-lived marker.
// The trace still saw it at resolution time.
func appendHiddenEvents(lines []string, trace []sim.RuleStep) []string {
	for _, step := range trace {
		switch step.Stage {
		case "gained", "ended", "prevented":
			if step.Hidden {
				lines = append(lines, step.Detail)
			}
		}
	}
	return lines
}

// Keep the reasoning behind each amount without repeating status changes
// that the event log already describes with their recipients.
func appendCalculations(lines []string, trace []sim.RuleStep) []string {
	for _, step := range trace {
		switch step.Stage {
		case "condition", "amount", "modifier":
			detail := step.Detail
			if hit := step.Action.Hit; hit > 0 {
				detail = fmt.Sprintf("Hit #%d · %s", hit, detail)
			}
			lines = append(lines, detail)
		}
	}
	return lines
}

// Make the draft available even when the seeded shuffle puts it below the hand.
func sampleIndex(f *sim.Fight, id sim.CardID) (int, error) {
	idx := slices.IndexFunc(f.Hand, func(c sim.Card) bool { return c.ID == id })
	if idx < 0 {
		pos := slices.IndexFunc(f.Draw, func(c sim.Card) bool { return c.ID == id })
		if pos < 0 || len(f.Hand) == 0 {
			return 0, errors.New("this card cannot start in hand")
		}
		f.Hand[0], f.Draw[pos] = f.Draw[pos], f.Hand[0]
		idx = 0
	}
	return idx, nil
}

// Show each blow separately, followed by the actual countdown on each
// affected enemy. The lookup uses identity so swaps don't mix up clocks.
func actionDetails(f, g *sim.Fight, events []sim.Event) []string {
	var lines []string
	for _, event := range events {
		if event.Kind == sim.EnemyHurt {
			lines = append(lines, fmt.Sprintf("Rank %d · %d %s damage", event.Target+1, event.Amount, event.Type))
		} else if words := event.String(); words != "" {
			lines = append(lines, words)
		}
	}
	lines = append(lines, countdownChanges(f, g)...)
	return append(lines, hiddenStatuses(g)...)
}

// Read real grants for author previews, including opening statuses that
// never emit an event. Lasts accounts for independently expiring shares.
func hiddenStatuses(f *sim.Fight) []string {
	var lines []string
	add := func(who sim.Subject, holder string) {
		for _, a := range f.Auras(who) {
			if !a.Hidden {
				continue
			}
			duration := cmp.Or(a.Lasts(), "rest of fight")
			lines = append(lines, fmt.Sprintf("%s · %s × %d · %s · Hidden", holder, a.Name, a.Stacks, duration))
		}
	}
	add(sim.You, "You")
	for _, e := range f.Enemies {
		add(e.Subject(), fmt.Sprintf("Rank %d", e.At+1))
	}
	return lines
}

func countdownChanges(f, g *sim.Fight) []string {
	var lines []string
	for _, e := range g.Enemies {
		i := slices.IndexFunc(f.Enemies, func(before sim.Enemy) bool { return before.Subject() == e.Subject() })
		if i >= 0 && e.Delays() > f.Enemies[i].Delays() {
			lines = append(lines, fmt.Sprintf("Rank %d · countdown %d → %d", e.At+1, f.Lands(f.Enemies[i]), g.Lands(e)))
		}
	}
	return lines
}

// The caption is a prediction of the tested play, before the real
// command consumes its card. Keep the trial log independent of it.
func sampleCaption(f *sim.Fight, cmd sim.Command) *cardSample {
	card := sim.CardByNumber(f.Hand, cmd.Num)
	if !f.Kind(card).HasLiveText() {
		return &cardSample{}
	}
	prediction, err := f.Predict(cmd)
	if err != nil {
		return &cardSample{}
	}
	return &cardSample{Words: prediction.Words, Critical: prediction.Critical}
}
