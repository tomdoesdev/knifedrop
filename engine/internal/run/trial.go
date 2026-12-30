package run

import (
	"errors"
	core "knifedrop/content"
)

// Trial starts a disposable copy at the requested encounter. It has no
// session and can never unlock a chapter. All subsequent decisions take
// the normal play, forecast and fact paths.
func Trial(p *core.Pack, start Start, encounter string) (*Run, error) {
	e, ok := p.Encounters[encounter]
	if !ok {
		return nil, errors.New("unknown encounter")
	}
	scratch := *p
	scratch.Chapters = map[string]core.Chapter{start.Chapter: {Name: "Trial", Phases: []core.Phase{
		{Cards: []string{"arena", "fire", "fire", "end"}, Opening: []string{"fight", "camp", "camp"}},
	}}}
	scratch.Rooms = map[string]core.Room{"arena": {Kind: "fight", Encounter: encounter, Name: e.Name}, "fire": {Kind: "camp"}, "end": {Kind: "boss", Encounter: encounter}}
	c := Content{p: &scratch}
	r, err := c.New(start)
	if err != nil {
		return nil, err
	}
	for _, room := range r.View().Stacks {
		if room.Kind == "fight" {
			_, err = r.Play(Command{Number: 1, Action: "enter", Source: room.ID})
			return r, err
		}
	}
	return nil, errors.New("missing trial")
}
