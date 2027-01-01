// Package engine is the only runtime entry point. Clients receive detached public values.
package engine

import (
	"io/fs"

	core "knifedrop/content"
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
type Place = player.Place
type Shape = player.Shape
type Cell = player.Cell
type Inventory = player.Inventory
type Container = player.Container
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
type Part = player.Part
type Plan = player.Plan
type Merge = player.Merge
type Forecast = player.Forecast
type Outcome = player.Outcome
type Condition = player.Condition
type Content = run.Content
type Run = run.Run
type Recording = run.Recording

var ErrInvalid = run.ErrInvalid
var ErrOther = run.ErrOther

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
func Parts(e Enemy) []string              { return words.Parts(e) }
func Breaks(e Enemy) string               { return words.Breaks(e) }
func DescribeOutcome(o Outcome) string    { return words.Outcome(o) }

// DescribeCondition names a condition with its stacks and turns.
func DescribeCondition(c Condition) string { return words.Condition(c) }

// DescribeStacks is the short name for a tag.
func DescribeStacks(c Condition) string { return words.Stacks(c.Name, c.Stacks) }

// DieOut says why you can't spend a die, if you can't.
func DieOut(d Die) string { return words.DieOut(d) }

// Happened says what an "aura" or "cleanse" event did.
func Happened(e Event) string          { return words.Happened(e) }
func Incoming(f Forecast) string       { return words.Incoming(f) }
func Shield(block, lasting int) string { return words.Shield(block, lasting) }

// Format is the version of the rules that a save belongs to.
const Format = run.Format

// MaxHand is the largest hand that the rules allow.
const MaxHand = core.MaxHand

// NoRoom warns before the player takes an item that has no free place.
const NoRoom = words.NoRoom

// Openings are the ways to get in the way of an enemy's plan.
func Openings(e Enemy) []string { return words.Openings(e) }

// Seated says if dice suit the sockets they're on.
func Seated(slots []Socket, dice [3]Roll) bool { return words.Seated(slots, dice) }

// Labels gives terminal clients and trials the same text for exact choices.
func Labels(v View, choices []Command) []string {
	n := words.Index(v)
	out := make([]string, len(choices))
	for i, c := range choices {
		if c.Action == "stow" || c.Action == "unequip" {
			out[i] = words.Move(v, c)
			continue
		}
		out[i] = n.Describe(c)
	}
	return out
}
