package sim

// Encounter is a set of enemies to fight.
type Encounter struct {
	Name    string
	Enemies []Enemy
}

// Practice is one enemy, to learn with.
func Practice() Encounter { return Encounter{"Practice", []Enemy{NewEnemy("skeleton", Square{0, 0})}} }

// Encounters are the fights in a run, in order.
func Encounters() []Encounter {
	return []Encounter{
		{"Fight 1", []Enemy{NewEnemy("skeleton", Square{0, 0}), NewEnemy("archer", Square{0, 2})}},
		{"Fight 2", []Enemy{NewEnemy("skeleton", Square{0, 0}), NewEnemy(Cutthroat, Square{0, 2}), NewEnemy("archer", Square{1, 2})}},
		{"Fight 3", []Enemy{NewEnemy("skeleton", Square{0, 0}), NewEnemy("skeleton", Square{1, 0}), NewEnemy(Cutthroat, Square{0, 2})}},
		{"Fight 4", []Enemy{NewEnemy("skeleton", Square{0, 0}), NewEnemy("skeleton", Square{1, 0}), NewEnemy("archer", Square{0, 2}), NewEnemy(Cutthroat, Square{1, 2})}},
		{"Fight 5", []Enemy{NewEnemy("ogre", Square{0, 0}), NewEnemy("skeleton", Square{1, 0}), NewEnemy("archer", Square{0, 2})}},
	}
}
