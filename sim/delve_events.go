package sim

const (
	emptyPlace = "empty" // what a gamble likes, if it isn't a card
)

// Gamble is an event that could go well or badly. You choose whether to try it once you're
// there, and how you set out the board decides the odds.
type Gamble struct {
	likes   string // a kind, a tag, an ID, or emptyPlace. Each one it touches turns a mark good
	onWell  []rowDeed
	onBadly []rowDeed
}
