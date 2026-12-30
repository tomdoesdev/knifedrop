// Package engine is the only runtime entry point. Clients receive detached public values.
package engine

import (
	"io/fs"

	"knifedrop/engine/internal/model"
	"knifedrop/engine/internal/run"
	"knifedrop/engine/player"
)

type Start = model.Start
type ID = model.ID
type Decision = model.Decision
type Command = model.Command

const (
	Table   = model.Table
	Fight   = model.Fight
	Reward  = model.Reward
	Camp    = model.Camp
	Pick    = model.Pick
	Victory = model.Victory
	Defeat  = model.Defeat
)

type Item = player.Item
type View = player.View
type Room = player.Room
type Combat = player.Combat
type Card = player.Card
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
