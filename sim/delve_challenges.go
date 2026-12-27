package sim

// Challenge is how a piece of terrain dares you to fight. It's judged as you walk across,
// by every fight you've already had in it.
type Challenge struct {
	Text     string
	kept     callback // asked about each of those fights
	onKept   []rowDeed
	onBroken []rowDeed
}
