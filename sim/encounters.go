package sim

// Encounter is a set of enemies to fight.
type Encounter struct {
	Name    string
	Enemies []Enemy
}

// Practice is one enemy, to learn with.
func Practice() Encounter { return Encounter{"Practice", []Enemy{NewEnemy("skeleton", Square{0, 0})}} }

// Encounters are the fights in a run, in order. Once you've had a chance to learn
// something, they get harder.
func Encounters() []Encounter {
	return []Encounter{
		{"Fight 1", []Enemy{NewEnemy("skeleton", Square{0, 0}), NewEnemy("archer", Square{0, 2})}},
		{"Fight 2", []Enemy{NewEnemy("skeleton", Square{0, 0}), NewEnemy(Cutthroat, Square{0, 2}), NewEnemy("archer", Square{1, 2})}},
		{"Fight 3", []Enemy{NewEnemy("skeleton", Square{0, 0}), NewEnemy("skeleton", Square{1, 0}), NewEnemy(Cutthroat, Square{0, 2})}},
		{"Fight 4", []Enemy{NewEnemy("skeleton", Square{0, 0}), NewEnemy("skeleton", Square{1, 0}), NewEnemy("archer", Square{0, 2}), NewEnemy(Cutthroat, Square{1, 2})}},
		{"Fight 5", []Enemy{NewEnemy("ogre", Square{0, 0}), NewEnemy("skeleton", Square{1, 0}), NewEnemy(Cutthroat, Square{2, 0}), NewEnemy("archer", Square{0, 2})}},
		{"Fight 6", []Enemy{NewEnemy("ghoul", Square{0, 0}), NewEnemy("skeleton", Square{1, 0}), NewEnemy(Cutthroat, Square{0, 2}), NewEnemy("drummer", Square{1, 2})}},
		{"Fight 7", []Enemy{NewEnemy("ghoul", Square{0, 0}), NewEnemy("stalker", Square{1, 0}), NewEnemy("skeleton", Square{2, 0}), NewEnemy("gravedigger", Square{0, 2}), NewEnemy("archer", Square{1, 2})}},
		{"Fight 8", []Enemy{NewEnemy("ogre", Square{0, 0}), NewEnemy("ghoul", Square{1, 0}), NewEnemy("drummer", Square{0, 2}), NewEnemy("archer", Square{1, 2})}},
	}
}
