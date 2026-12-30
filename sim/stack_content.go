package sim

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
)

// StackTool is an exploration item in the level loadout. The catalog holds its
// full charge count. A run spends charges on its own copy.
type StackTool struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Text    string `json:"text"`
	Art     string `json:"art,omitempty"`
	Effect  string `json:"effect"`
	Charges int    `json:"charges"`
}

// StackPlan describes the whole table. The win target caps the length of a
// level regardless of how many fights a player leaves in other piles.
type StackPlan struct {
	Goal          int
	Padding       DelveCardID
	Camp          StopID
	FightThreat   int
	EliteThreat   int
	ServiceThreat int
	Tools         []StackTool
	Piles         [3]StackPile
}

// Only the label and art describe a pile to the player. Its possible orders,
// pools and encounters stay private to the dealer.
type StackPile struct {
	Name, Art string
	orders    [][]DelveCardID
	pool      []stackDraw
	meets     []DelveCardID
}

type stackDraw struct {
	id          DelveCardID
	weight      int
	level, tier int
}

const drawService DelveCardID = "*"

// clone keeps tools and their charges isolated from the shared catalog.
func (p *StackPlan) clone() *StackPlan {
	if p == nil {
		return nil
	}
	out := *p
	out.Tools = slices.Clone(p.Tools)
	for i, pile := range p.Piles {
		out.Piles[i].orders = copyRows(pile.orders)
		out.Piles[i].pool = slices.Clone(pile.pool)
		out.Piles[i].meets = slices.Clone(pile.meets)
	}
	return &out
}

// Art keys select a picture within the look library. They are never paths.
var stackArtKey = regexp.MustCompile(`^[a-z0-9_][a-z0-9_-]*$`)

func stackArt(d *definition) string {
	key := d.text("art")
	d.reject(key != "" && !stackArtKey.MatchString(key), "art needs a simple lowercase picture key")
	return key
}

// readStackPlan reads item IDs first. Dungeons and items can be declared in
// either order, so checkStacks links the loadout after all the files are read.
func readStackPlan(d *definition) *StackPlan {
	if d == nil {
		return nil
	}
	d.need("goal", "padding", "camp", "threat", "piles")
	p := &StackPlan{Goal: d.number("goal", 1), Padding: DelveCardID(d.text("padding")), Camp: StopID(d.text("camp"))}
	d.reject(p.Goal > 64, "goal must be at most 64")
	if costs := d.record("threat"); costs != nil {
		costs.need("fight", "elite", "service")
		p.FightThreat, p.EliteThreat, p.ServiceThreat = costs.number("fight", 0), costs.number("elite", 0), costs.number("service", 0)
		costs.reject(max(p.FightThreat, p.EliteThreat, p.ServiceThreat) > FullThreat, "no action can cost more than full threat")
		costs.finish()
	}
	for _, id := range d.list("tools") {
		p.Tools = append(p.Tools, StackTool{ID: id})
	}
	d.reject(len(p.Tools) > 2, "tools has space for two exploration items")
	piles := d.records("piles", "pile")
	d.reject(len(piles) != len(p.Piles), "stacks needs exactly three piles")
	for i := range min(len(piles), len(p.Piles)) {
		p.Piles[i] = readStackPile(piles[i])
	}
	d.finish()
	return p
}

// Each order specifies the places of fights and guaranteed rooms. A star
// draws one eligible service from this pile's own pool without replacement.
func readStackPile(d *definition) StackPile {
	d.need("name", "orders")
	p := StackPile{Name: d.text("name"), Art: stackArt(d), meets: ids[DelveCardID](d.list("meets"))}
	d.reject(p.Name == "", "the pile needs a name")
	for _, order := range d.lists("orders") {
		d.reject(len(order) > 64, "a pile can contain at most 64 slots before padding")
		p.orders = append(p.orders, ids[DelveCardID](order))
	}
	d.reject(len(p.orders) == 0, "orders needs at least one order")
	for _, entry := range d.records("pool", "draw") {
		entry.need("id")
		draw := stackDraw{id: DelveCardID(entry.text("id")), weight: cmp.Or(entry.number("weight", 1), 1),
			level: entry.number("from_level", 1), tier: entry.number("from_tier", 0)}
		entry.reject(draw.tier > mostSeen, "from_tier must be at most %d", mostSeen)
		entry.reject(draw.weight > 10000, "weight must be at most 10000")
		entry.finish()
		p.pool = append(p.pool, draw)
	}
	d.finish()
	return p
}

// checkStacks validates every possible deal, including dungeons that don't
// have a stair at all. Appearance scripts need a fully initialized catalog.
func (c content) checkStacks(plan DelvePlan) error {
	p := plan.Stacks
	if p == nil {
		return nil
	}
	if err := c.checkLoadoutPlan(p); err != nil {
		return err
	}
	if err := c.checkStackEncounters(plan); err != nil {
		return err
	}
	opener := false
	for _, pile := range p.Piles {
		if err := c.checkStackPile(plan, pile); err != nil {
			return fmt.Errorf("pile %q: %w", pile.Name, err)
		}
		opener = opener || c.startsWithFight(pile)
	}
	return invalidIf(!opener, "at least one pile must always start with an ordinary fight")
}

// A dungeon without hidden elites can omit its leaders. Every supplied pool
// must have an eligible opponent even if a Lantern reveals it early.
func (c content) checkStackEncounters(plan DelvePlan) error {
	if err := c.checkEveryoneMet(plan); err != nil {
		return err
	}
	for i, level := range plan.Levels {
		if leaders := level.Grids.LedBy; len(leaders) > 0 {
			if err := c.checkMeets(fmt.Sprintf("led_by on level %d", i+1), leaders); err != nil {
				return err
			}
		}
	}
	return nil
}

// Require a repeatable ordinary slot for padding and a camp with a way out.
func (c content) checkLoadoutPlan(p *StackPlan) error {
	k := c.delveCards[p.Padding]
	if k.Kind != Monsters || k.elite() || !k.Hidden {
		return fmt.Errorf("padding %q must be a hidden ordinary fight", p.Padding)
	}
	if stop := c.stops[p.Camp]; len(stop.Offers) == 0 || stop.Merchant {
		return fmt.Errorf("camp %q must be a stop with offers", p.Camp)
	}
	return c.bindStackTools(p)
}

// Bind only items this dungeon grants, preserving the authored display order.
func (c content) bindStackTools(p *StackPlan) error {
	used := map[string]bool{}
	for i, ref := range p.Tools {
		item, ok := c.tools[ref.ID]
		if !ok || used[ref.ID] {
			return fmt.Errorf("unknown or repeated exploration item %q", ref.ID)
		}
		used[ref.ID], p.Tools[i] = true, item
	}
	return nil
}

// startsWithFight ensures a player can get into combat immediately even on
// the least convenient combination of orders.
func (c content) startsWithFight(pile StackPile) bool {
	for _, order := range pile.orders {
		if first := c.delveCards[order[0]]; first.Kind != Monsters || first.elite() {
			return false
		}
	}
	return true
}

func (c content) checkStackPile(plan DelvePlan, pile StackPile) error {
	if err := c.checkStackMeets(pile.meets); err != nil {
		return err
	}
	for _, draw := range pile.pool {
		if err := c.checkService(plan, draw); err != nil {
			return err
		}
	}
	for _, order := range pile.orders {
		if err := c.checkOrder(plan, pile, order); err != nil {
			return err
		}
	}
	return nil
}

// A pile can specialize the regular encounter pool. The run's early list
// still takes priority while the player is learning.
func (c content) checkStackMeets(meets []DelveCardID) error {
	if len(meets) == 0 {
		return nil
	}
	if err := c.haveDelveCards(meets...); err != nil {
		return err
	}
	if err := checkEach(meets, c.checkStranger); err != nil {
		return err
	}
	return c.checkMeets("pile meets", meets)
}

// Reserve Camp for completed levels, even through a random event. Use the
// same check for authored orders, exact scenario deals and restored saves.
func (c content) stackRoom(id DelveCardID, camp StopID) bool {
	stop := StopID(id)
	return c.delveCards[id].dealable() && stop != camp && !slices.Contains(c.stops[stop].OneOf, camp)
}

// Exact deals and saves can name cards outside the default orders. A
// hidden elite still needs a leader on the particular level being loaded.
func (c content) canRevealStack(plan DelvePlan, level int, id DelveCardID) bool {
	k := c.delveCards[id]
	if k.Hidden && k.elite() {
		return len(plan.Levels[level-1].Grids.LedBy) > 0
	}
	return c.stackRoom(id, plan.Stacks.Camp)
}

func (c content) checkService(plan DelvePlan, draw stackDraw) error {
	if !c.stackRoom(draw.id, plan.Stacks.Camp) || c.delveCards[draw.id].fights() {
		return fmt.Errorf("pool entry %q must be a service, prize or event", draw.id)
	}
	return invalidIf(draw.level > len(plan.Levels), "%q starts past the final level", draw.id)
}

// Eligibility only widens as levels and threat rise. Checking the first
// level at zero threat proves the pool always has enough draws.
func (c content) checkOrder(plan DelvePlan, pile StackPile, order []DelveCardID) error {
	draws := 0
	for _, id := range order {
		if id == drawService {
			draws++
			continue
		}
		if err := c.checkSlot(plan, id); err != nil {
			return err
		}
	}
	return invalidIf(draws > len(pile.eligible(1, 0)), "pool cannot supply %d draws at the start", draws)
}

func (c content) checkSlot(plan DelvePlan, id DelveCardID) error {
	k := c.delveCards[id]
	switch {
	case !c.stackRoom(id, plan.Stacks.Camp):
		return fmt.Errorf("%q cannot be dealt into a stack", id)
	case k.Hidden && k.elite():
		return invalidIf(slices.ContainsFunc(plan.Levels, func(l DelveLevel) bool { return len(l.Grids.LedBy) == 0 }), "an elite needs led_by on each level")
	case k.appears != nil:
		return fmt.Errorf("put %q in meets so its appearance condition can be checked", id)
	}
	return nil
}
