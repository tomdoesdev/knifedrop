package main

import "knifedrop/player"

// log is what's happened in this fight, in the same two halves as the real game.
func (s screen) log() {
	if s.v.Between {
		s.say("You're not in a fight.")
		return
	}
	s.logHalf("What happened to you", s.v.Log.ToYou)
	s.logHalf("What you did", s.v.Log.ByYou)
}

func (s screen) logHalf(title string, rounds []player.LogRound) {
	s.say("%s:", title)
	if len(rounds) == 0 {
		s.say("  Nothing yet")
	}
	for _, r := range rounds {
		s.say("  Round %d", r.Round)
		for _, line := range r.Lines {
			s.say("    %s", line)
		}
	}
}
