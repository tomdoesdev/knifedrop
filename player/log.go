package player

import "knifedrop/sim"

// Log is what's happened in this fight so far, in two halves.
type Log struct {
	ToYou []LogRound `json:"toYou"` // what happened to you, and what your enemies did
	ByYou []LogRound `json:"byYou"` // what you did to them
}

// LogRound is one round of it. Rounds where nothing happened are left out.
type LogRound struct {
	Round int      `json:"round"`
	Lines []string `json:"lines"`
}

func logOf(lines []sim.LogLine) Log {
	var log Log
	for _, line := range lines {
		if line.Side == sim.ToYou {
			log.ToYou = logged(log.ToYou, line)
		} else {
			log.ByYou = logged(log.ByYou, line)
		}
	}
	return log
}

// logged adds a line to the round it happened in.
func logged(rounds []LogRound, line sim.LogLine) []LogRound {
	if len(rounds) == 0 || rounds[len(rounds)-1].Round != line.Round {
		rounds = append(rounds, LogRound{Round: line.Round})
	}
	last := &rounds[len(rounds)-1]
	last.Lines = append(last.Lines, line.Text)
	return rounds
}
