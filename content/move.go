package content

import "fmt"

// MoveEffect provides the definite consequence of a disclosed intent.
func (p *Pack) MoveEffect(m Move) string {
	switch {
	case m.Damage > 0:
		return fmt.Sprintf("%d damage", m.Damage)
	case m.Guard > 0:
		return fmt.Sprintf("guard rank %d by %d%%", m.Guard, m.Protection)
	case m.Heal > 0:
		return fmt.Sprintf("heal %d", m.Heal)
	default:
		return "summon " + p.Enemies[m.Summon].Name
	}
}
