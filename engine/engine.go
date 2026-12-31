// Package engine is the only runtime entry point. Clients receive detached public values.
package engine

import (
	"io/fs"

	"knifedrop/engine/internal/words"

	"knifedrop/engine/internal/model"
	"knifedrop/engine/internal/run"
	"knifedrop/engine/player"
)

type Start = model.Start
type ID = model.ID
type Decision = model.Decision
type Command = model.Command

const (
	Visit   = model.Visit
	Table   = model.Table
	Fight   = model.Fight
	Reward  = model.Reward
	Camp    = model.Camp
	Pick    = model.Pick
	Victory = model.Victory
	Defeat  = model.Defeat
)

type Item = player.Item
type Tool = player.Tool
type View = player.View
type Room = player.Room
type Combat = player.Combat
type Die = player.Die
type Ability = player.Ability
type Card = player.Card
type CardDescription = words.Description
type Socket = words.Socket
type Enemy = player.Enemy
type Roll = player.Roll
type Event = player.Event
type Step = player.Step
type Forecast = player.Forecast
type Content = run.Content
type Run = run.Run
type Recording = run.Recording

var ErrInvalid = run.ErrInvalid

// Load validates a mandatory Core pack before creating any run.
func Load(files fs.FS) (*Content, error) { return run.Load(files) }

func Count(n int, noun string) string     { return words.Count(n, noun) }
func CardText(c Card) []string            { return DescribeCard(c).Lines }
func DescribeCard(c Card) CardDescription { return words.DescribeCard(c) }
func CostLabel(c Card) string             { return words.Cost(c) }
func AbilitySocket(a Ability) Socket      { return words.AbilitySocket(a) }
func Sockets(c Card) []Socket             { return words.Sockets(c) }
func Terms(v View) string                 { return words.Terms(v) }
func Intent(e Enemy) string               { return words.Intent(e) }

// Labels gives terminal clients and trials the same text for exact choices.
func Labels(v View, choices []Command) []string {
	n := words.Index(v)
	out := make([]string, len(choices))
	for i, c := range choices {
		out[i] = n.Describe(c)
	}
	return out
}
