package player

import (
	"fmt"
	"slices"
	"strings"

	"knifedrop/sim"
)

// Stacks contains progress in every phase. Only the table has piles and tools,
// so even the frame between a victory and its last reward cannot show a new top.
type Stacks struct {
	Wins   int          `json:"wins"`
	Goal   int          `json:"goal"`
	Piles  []Stack      `json:"piles,omitempty"`
	Tools  []Tool       `json:"tools,omitempty"`
	Keeper *StackCard   `json:"keeper,omitempty"`
	Fight  *sim.Command `json:"fight,omitempty"`
	Leave  *sim.Command `json:"leave,omitempty"`
}

// Stack carries the legal actions for the current physical copy. Clients never
// have to inspect a private pile to distinguish a face from a card back.
type Stack struct {
	Name  string       `json:"name"`
	Art   string       `json:"art,omitempty"`
	Depth int          `json:"depth"`
	Top   *StackCard   `json:"top,omitempty"`
	Below *StackCard   `json:"below,omitempty"`
	Use   *sim.Command `json:"use,omitempty"`
	Pass  *sim.Command `json:"pass,omitempty"`
}

// StackCard describes the same encounter on top and in a remembered peek.
// A merchant's displayed cost applies to the purchase, never the visit.
type StackCard struct {
	RowCard
	Art      string   `json:"art,omitempty"`
	Label    string   `json:"label"`
	Action   string   `json:"action"`
	Merchant bool     `json:"merchant,omitempty"`
	Warning  string   `json:"warning,omitempty"`
	Threat   int      `json:"threat"`
	Danger   int      `json:"danger,omitempty"`
	Reward   string   `json:"reward,omitempty"`
	Why      []string `json:"why,omitempty"`
}

// Tool targets line up with Piles. A nil target is unavailable, including a
// second peek at a card that can already be reviewed for free.
type Tool struct {
	ID      string         `json:"id"`
	Name    string         `json:"name"`
	Text    string         `json:"text"`
	Art     string         `json:"art,omitempty"`
	Effect  string         `json:"effect"`
	Left    int            `json:"left"`
	Max     int            `json:"max"`
	Targets []*sim.Command `json:"targets"`
}

// showStacks shares one projection between the graphical and terminal clients.
// Keep the scene commands separate so a frozen fight can't be started twice.
func (v *Row) showStacks(r *sim.Run, plan *sim.StackPlan) {
	state := r.Delve.Stacks
	v.Stacks = &Stacks{Wins: state.Wins, Goal: state.Goal}
	// Threat cannot upgrade a party already shown or remembered.
	if v.NextAt < sim.FullThreat {
		v.Next = "in unrevealed encounters, " + v.Next
	}
	if !r.Between() {
		return
	}
	switch v.Phase {
	case sim.Browsing:
		v.Advice = "Choose a stack. Pass gives up the current card for this run."
		v.Stacks.table(r, plan)
	case sim.Visiting:
		v.Stacks.Leave = available(r, sim.Command{Kind: sim.LeaveStop})
	case sim.Approaching:
		v.Stacks.Keeper = keeperCard(r, state.Keeper)
		v.Stacks.Fight = available(r, sim.Command{Kind: sim.FaceKeeper})
	}
}

// table binds each visible action to the expected top so a stale click cannot
// play its replacement. Only the top and a known second card are ever copied.
func (v *Stacks) table(r *sim.Run, plan *sim.StackPlan) {
	for i, cards := range r.Delve.Stacks.Piles {
		p := Stack{Name: plan.Piles[i].Name, Art: plan.Piles[i].Art, Depth: len(cards)}
		if len(cards) > 0 {
			p.Top = knownCard(r, i+1, cards[0])
			p.Use = available(r, sim.Command{Kind: sim.UseStack, Stack: i + 1, Source: cards[0].Num})
			p.Pass = available(r, sim.Command{Kind: sim.PassStack, Stack: i + 1, Source: cards[0].Num})
		}
		if len(cards) > 1 {
			p.Below = knownCard(r, i+1, cards[1])
		}
		v.Piles = append(v.Piles, p)
	}
	for i, item := range r.Delve.Stacks.Tools {
		t := Tool{ID: item.ID, Name: item.Name, Text: item.Text, Art: item.Art, Effect: item.Effect, Left: item.Charges, Max: plan.Tools[i].Charges}
		t.aim(r, v.Piles)
		v.Tools = append(v.Tools, t)
	}
}

// aim asks the simulation, since charges and legal targets depend on Lua gear.
func (t *Tool) aim(r *sim.Run, piles []Stack) {
	t.Targets = make([]*sim.Command, len(piles))
	for i, p := range piles {
		if p.Top != nil {
			t.Targets[i] = available(r, sim.Command{Kind: sim.UseTool, Stack: i + 1, Source: p.Top.Num, Tool: t.ID})
		}
	}
}

func available(r *sim.Run, c sim.Command) *sim.Command {
	if r.Check(c) != nil {
		return nil
	}
	return &c
}

// knownCard checks knowledge by copy, so showing a peek or a displaced top
// doesn't leak the identity of its replacement, even for identical cards.
func knownCard(r *sim.Run, stack int, c *sim.DelveCard) *StackCard {
	seen, ok := r.Delve.Stacks.Known[c.Num]
	if !ok {
		return nil
	}
	v := stackFace(r.Catalog, c)
	v.Threat = r.StackThreat(sim.Command{Kind: sim.UseStack, Stack: stack, Source: c.Num})
	switch v.Kind {
	case sim.Monsters:
		v.encounter(r.StackClash(c))
		v.Reward = r.StackReward(c)
	case sim.Prize:
		v.Label, v.Action, v.Danger = "Prize", "Claim", seen.Danger
		v.Text = c.StackPrize(r.Catalog, seen.Danger)
		v.Signs = linesOf(c.StackPrizeSigns(r.Catalog, seen.Danger))
		v.Summary = v.Text
	case sim.Stopping:
		v.Label, v.Action = "Event", "Visit"
		// Preserve the full tooltip but show a ranked vault's threat only
		// once on the face, in the same place as every other price.
		v.Summary = strings.TrimSuffix(v.Summary, fmt.Sprintf(", gain %d threat", v.Threat))
		if v.Merchant = sim.StopID(c.ID).Kind(r.Catalog).Merchant; v.Merchant {
			v.Label, v.Action = "Merchant", "Visit shop"
		}
	default:
		v.Label, v.Action = "Room", "Use"
	}
	v.Warning = v.warning(r)
	return v
}

// stackFace uses the stack rules' text and signs directly. Old travel and hand
// effects would be misleading here even when a card has the same name.
func stackFace(cat *sim.Catalog, c *sim.DelveCard) *StackCard {
	k := c.Kind(cat)
	text := c.StackText(cat)
	summary, _, _ := strings.Cut(text, ". ")
	face := RowCard{
		ID: c.ID, Num: c.Num, Name: k.Name, Kind: k.Kind, Level: c.Level,
		Text: text, Summary: summary, Signs: linesOf(c.StackSigns(cat)),
		Elite: k.Elite || len(k.Classes) > 0,
	}
	return &StackCard{RowCard: face, Art: k.Art}
}

// encounter reports the actual party and opening effects without forecasting
// health loss. Only playing out the dice fight can determine that.
func (v *StackCard) encounter(clash sim.Clash) {
	shown := showClash(clash)
	v.Who, v.Summary, v.Why = shown.Team, shown.Who, shown.Why
	v.Label, v.Action, v.Danger = "Fight", "Fight", shown.Danger
	if v.Elite {
		v.Label = "Elite"
	}
}

func keeperCard(r *sim.Run, c *sim.DelveCard) *StackCard {
	v := stackFace(r.Catalog, c)
	v.encounter(r.StackClash(nil))
	v.Label = "Keeper"
	return v
}

// warning distinguishes a purchase from a free look. Both warnings can apply
// to the same last victory, which also forfeits every remaining room.
func (v StackCard) warning(r *sim.Run) string {
	s := r.Delve.Stacks
	if v.Kind == sim.Monsters && s.Wins+1 == s.Goal {
		if r.Threat+v.Threat >= sim.FullThreat {
			return "Rooms expire. Keeper after rewards"
		}
		return "Last fight. Rooms and shops expire"
	}
	return threatWarning(r.Threat, v.Threat, v.Merchant)
}

func threatWarning(threat, cost int, merchant bool) string {
	if cost == 0 || threat+cost < sim.FullThreat {
		return ""
	}
	if merchant {
		return "Keeper after purchase"
	}
	return "Keeper after rewards"
}

// stackTerms is shared by the shop, event and camp. A general warning only
// applies when every choice costs the same, otherwise show it per offer.
func (v *Visit) stackTerms(r *sim.Run, k sim.StopKind) {
	c := sim.DelveCard{ID: sim.DelveCardID(k.ID), Level: r.Delve.Level}
	v.Text, v.Merchant = c.StackText(r.Catalog), k.Merchant
	for i := range v.Offers {
		o := &v.Offers[i]
		o.Threat = r.StackThreat(sim.Command{Kind: sim.TakeOffer, Offer: o.Index})
		o.Warning = threatWarning(r.Threat, o.Threat, v.Merchant)
	}
	if len(v.Offers) > 0 && !slices.ContainsFunc(v.Offers, func(o Offer) bool { return o.Threat != v.Offers[0].Threat }) {
		v.Threat, v.Warning = v.Offers[0].Threat, v.Offers[0].Warning
	}
}

func leaveChoice(d *sim.Delve) (string, string) {
	switch {
	case d.Stacks.Active == 0 && d.LastLevel():
		return "Leave camp", "Get ready to face the Keeper"
	case d.Stacks.Active == 0:
		return "Leave camp", "Descend to the next level"
	case d.Visit.Stop.Kind(d.Catalog).Merchant:
		return "Leave shop", "The merchant keeps the remaining stock here"
	}
	return "Leave", "Return to the stacks"
}
