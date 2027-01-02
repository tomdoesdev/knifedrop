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
	Carve   = model.Carve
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
type Sum = player.Sum
type MovePart = player.MovePart
type Forecast = player.Forecast
type Outcome = player.Outcome
type Condition = player.Condition
type Content = run.Content
type Run = run.Run
type Recording = run.Recording
type Snapshot = run.Snapshot

var ErrInvalid = run.ErrInvalid
var ErrOther = run.ErrOther

// Recorded reads how a saved or finished run was played.
func Recorded(data []byte) (Recording, string, error) { return run.Recorded(data) }

// Fault is a mistake in the content that only shows during play.
type Fault = run.Fault

// Skip is an effect that went wrong during a move, and was left out.
type Skip = run.Skip

// Load validates a mandatory Core pack before creating any run.
func Load(files fs.FS) (*Content, error) { return run.Load(files) }

func Count(n int, noun string) string     { return words.Count(n, noun) }
func DescribeCard(c Card) CardDescription { return words.DescribeCard(c) }
func CostLabel(c Card) string             { return words.Cost(c) }
func AbilitySocket(a Ability) Socket      { return words.AbilitySocket(a) }
func Sockets(c Card) []Socket             { return words.Sockets(c) }
func Terms(v View) string                 { return words.Terms(v) }
func RoomPrice(r Room) string             { return words.RoomPrice(r) }
func Intent(e Enemy) string               { return words.Intent(e) }
func Lands(e Enemy) string                { return words.Lands(e) }
func Parts(e Enemy) []string              { return words.Parts(e) }
func Breaks(e Enemy) string               { return words.Breaks(e) }
func DescribeOutcome(o Outcome) string    { return words.Outcome(o) }

// DescribeCondition names a condition with its stacks and turns.
func DescribeCondition(c Condition) string { return words.Condition(c) }

// Sentences joins what a condition does, to read in one paragraph.
func Sentences(lines []string) string { return words.Sentences(lines) }

// DescribeStacks is the short name for a tag.
func DescribeStacks(c Condition) string { return words.Stacks(c.Name, c.Stacks) }

// Shows is what's up on a die, and Besides is what else there is to say about
// it. Face is both.
func Shows(r Roll) string   { return words.Shows(r) }
func Besides(r Roll) string { return words.Besides(r) }
func Face(r Roll) string    { return words.Face(r) }

// Kept names the dice that a forecast knows you'll have for your next turn.
func Kept(f Forecast) string { return words.Kept(f) }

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

// NoSpot warns before the player takes something for a die that changes nothing.
const NoSpot = words.NoSpot

// Openings are the ways to get in the way of an enemy's move.
func Openings(e Enemy) []string { return words.Openings(e) }

// Seated says if dice suit the sockets they're on.
func Seated(slots []Socket, dice [3]Roll) bool { return words.Seated(slots, dice) }

// Labels names exact choices in words, for trials and deal comparisons.
func Labels(v View, choices []Command) []string {
	n := words.Index(v)
	out := make([]string, len(choices))
	for i, c := range choices {
		switch c.Action {
		case "stow", "unequip":
			out[i] = words.Move(v, c)
		case "carve", "bind":
			out[i] = words.Carve(v, c)
		default:
			out[i] = n.Describe(c)
		}
	}
	return out
}
