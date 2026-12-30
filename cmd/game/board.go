package main

import (
	"math"

	"knifedrop/look"
	"knifedrop/player"
	"knifedrop/sim"
)

// breathing is someone standing about. Everyone's at a different moment.
func (a *ui) breathing(id string, n int) look.Turns {
	who := a.kit.puppet(id)
	clip := who.Moves.Clips["idle"]
	if len(clip) == 0 {
		return look.Turns{}
	}
	end := who.Pose(clip[len(clip)-1].Pose)
	if a.prefs.Still {
		return end
	}
	return who.At(clip, end, math.Mod(a.now+float64(n)*433, clip.Takes()))
}

// cardSigns is the symbol for each stop, and anything else that has its own.
var cardSigns = map[sim.DelveCardID]string{
	"camp": sim.SignCamping, "vault": "vault", "merchant": "merchant", "strange_merchant": "merchant",
	"event": "unknown", "echo": sim.SignFragment, "bandolier": "bag", "bone_carver": sim.SignRolling, "last_game": sim.SignRolling, "elite": "elite",
}

// rowSign keeps showing that someone's an elite once you know who they are.
func rowSign(c player.RowCard) string {
	if c.Elite {
		return "elite"
	}
	return cardSign(c.ID, c.Kind)
}

func stopSign(id sim.StopID) string { return cardSign(sim.DelveCardID(id), sim.Stopping) }

func cardSign(id sim.DelveCardID, k sim.DelveKind) string {
	if own, ok := cardSigns[id]; ok {
		return own
	}
	switch k {
	case sim.Monsters, sim.KeeperCard:
		return "fang"
	case sim.Happening:
		return "event"
	case sim.Stopping:
		return "door"
	}
	return "chest"
}
