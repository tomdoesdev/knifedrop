package sim

// Board numbers slots across each row, from the bottom up. Game logic
// counts from zero. Commands and displayed positions count from one.
type Board struct {
	Wide   int `json:"columns"`
	Floors int `json:"rows"`
}

// DefaultBoard is the single tuning point for new journeys. Saves and recordings
// carry their own dimensions so changing it cannot reinterpret an old deal.
var DefaultBoard = Board{Wide: 5, Floors: 5}

// TheBoard returns the shape for a new run. Existing runs own their dimensions.
func TheBoard() Board { return DefaultBoard }

// Places is how many there are on every floor together.
func (b Board) Places() int { return b.Wide * b.Floors }

func (b Board) has(i int) bool { return i >= 0 && i < b.Places() }

// floorOf is which floor a place is on, from 0.
func (b Board) floorOf(i int) int { return i / b.Wide }

// onFloor is every place on one, from 0.
func (b Board) onFloor(floor int) []int {
	var all []int
	for i := floor * b.Wide; i < (floor+1)*b.Wide; i++ {
		all = append(all, i)
	}
	return all
}
