package headless

import (
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	"knifedrop/sim"
)

// Expect lists what should be true. Anything left out isn't checked.
// The order of cards in a pile doesn't matter.
type Expect struct {
	Outcome   sim.Outcome                `json:"outcome,omitempty"`
	Round     *int                       `json:"round,omitempty"`
	Health    *int                       `json:"health,omitempty"`
	Loses     *int                       `json:"loses,omitempty"` // health, if you ended your turn now
	Dies      *bool                      `json:"dies,omitempty"`  // if you ended your turn now
	Block     *int                       `json:"block,omitempty"`
	Exertion  *int                       `json:"exertion,omitempty"`
	Strains   *int                       `json:"strains,omitempty"` // in your hand, draw pile, and discard pile
	Locked    *int                       `json:"locked,omitempty"`  // pips you can't use
	Winded    *bool                      `json:"winded,omitempty"`
	Dice      []sim.DieRef               `json:"dice,omitempty"`       // what each one you have left shows, in any order
	DiceLeft  *int                       `json:"dice_left,omitempty"`  // how many that is
	NextDice  *int                       `json:"next_dice,omitempty"`  // how many you'd have next turn
	CanBorrow *bool                      `json:"can_borrow,omitempty"` // a die from next turn
	Charged   map[CardRef]int            `json:"charged,omitempty"`    // what your dice have added to cards in your hand
	Auras     Auras                      `json:"auras,omitempty"`      // all of yours, with their stacks
	Chains    map[sim.ChainID]int        `json:"chains,omitempty"`     // every one you've started, with how many of its cards you've played
	Threat    *int                       `json:"threat,omitempty"`
	Item      *bool                      `json:"item,omitempty"`      // whether you can still use an item this turn
	Permanent *int                       `json:"permanent,omitempty"` // how much of your block is permanent
	Equipped  []sim.CardID               `json:"equipped,omitempty"`
	Charges   []int                      `json:"charges,omitempty"`
	Loadout   []sim.CardID               `json:"loadout,omitempty"`
	Hand      []sim.CardID               `json:"hand,omitempty"`
	Costs     map[CardRef]int            `json:"costs,omitempty"`  // of cards in your hand
	Reads     map[CardRef]string         `json:"reads,omitempty"`  // what they say
	Timely    []sim.CardID               `json:"timely,omitempty"` // the cards in your hand that you're told are good to play now
	Draw      []sim.CardID               `json:"draw,omitempty"`
	Discard   []sim.CardID               `json:"discard,omitempty"`
	Graveyard []sim.CardID               `json:"graveyard,omitempty"`
	Enemies   []ExpectEnemy              `json:"enemies,omitempty"` // every living enemy
	Placed    map[string]sim.CardID      `json:"placed,omitempty"`  // every card you've put in the line, by its rank. Two in one are joined with "+"
	Coming    []int                      `json:"coming,omitempty"`  // how much they'll hit for on each of the next few turns, from this one. This turn's is only what would get through to you
	After     map[sim.CardID]ExpectAfter `json:"after,omitempty"`   // what you're told would still hit you, if you used a card in your hand
	Dodges    *sim.Dodging               `json:"dodges,omitempty"`  // what Fleet Footwork would do if you ended your turn now
	Run       *ExpectRun                 `json:"run,omitempty"`
	Said      []string                   `json:"said,omitempty"`  // part of each thing the last command told you, in order. There can be others
	Quiet     bool                       `json:"quiet,omitempty"` // it told you nothing
	Log       *ExpectLog                 `json:"log,omitempty"`   // what you could look back on

	// Using the action and spending the last charge are separate limits.
	Ability     *bool `json:"ability,omitempty"`      // whether the ability action is unused this turn
	AbilityLeft *int  `json:"ability_left,omitempty"` // remaining charges this fight
}

// ExpectAfter is for one card. Leave out the rank if you don't aim it.
type ExpectAfter struct {
	At     *sim.Rank `json:"at,omitempty"`
	Loses  *int      `json:"loses,omitempty"` // health, if you ended your turn then
	Coming []int     `json:"coming,omitempty"`

	Next *sim.Bar `json:"next,omitempty"` // your exertion next turn, if you ended your turn then
}

// ExpectLog checks each half of the log. Each has part of some lines, in order. There can be
// others.
type ExpectLog struct {
	ToYou []string `json:"to_you,omitempty"`
	ByYou []string `json:"by_you,omitempty"`
}

// ExpectRun checks what carries over from one fight to the next.
type ExpectRun struct {
	ExpectGrowth
	Outcome   sim.Outcome  `json:"outcome,omitempty"`
	Fight     *int         `json:"fight,omitempty"`
	Between   *bool        `json:"between,omitempty"` // whether you're between fights
	Health    *int         `json:"health,omitempty"`
	MaxHealth *int         `json:"max_health,omitempty"`
	Added     []sim.CardID `json:"added,omitempty"`  // what's in your deck until you deal with it, between fights
	Cards     []sim.CardID `json:"cards,omitempty"`  // your own deck, without those
	Spares    []sim.CardID `json:"spares,omitempty"` // other copies of your equipment
	Merges    []sim.CardID `json:"merges,omitempty"` // the pieces you could merge now
	Memories  *int         `json:"memories,omitempty"`
	Threat    *int         `json:"threat,omitempty"`
	Slots     *int         `json:"slots,omitempty"`     // for equipment you start each fight with
	YourDice  []string     `json:"your_dice,omitempty"` // for the whole run, written the same way as in a setup

	Auras Auras `json:"auras,omitempty"` // all of yours, in a fight or not

	// These are what the player is shown.
	Choices map[string]string `json:"choices,omitempty"` // what you can do between fights, apart from with cards, with part of what it says it costs
	Ending  string            `json:"ending,omitempty"`  // part of how the run went
	Hides   []string          `json:"hides,omitempty"`   // words that mustn't be anywhere in what you're shown

	Delve *ExpectDelve `json:"delve,omitempty"`
}

type ExpectEnemy struct {
	At     sim.Rank    `json:"at"`
	ID     sim.EnemyID `json:"id,omitempty"`
	Health *int        `json:"health,omitempty"`
	Damage *int        `json:"damage,omitempty"` // what it does if you end your turn now
	In     *int        `json:"in,omitempty"`     // how many turns until its move lands, or 0 if it doesn't have one
	Hits   *int        `json:"hits,omitempty"`   // how hard, whenever that is
	Breaks *int        `json:"breaks,omitempty"` // how much more damage would break it, or 0 if nothing can
	Plan   string      `json:"plan,omitempty"`   // part of how its plan is described
	Less   *int        `json:"less,omitempty"`   // how much less hits on it do, as a percentage, because of someone in front
	Auras  Auras       `json:"auras,omitempty"`  // all of them, with their stacks
}

// A supplied group must make at least one comparison. A zero behind
// a pointer and a non-nil empty pile are both deliberate assertions.
func emptyGroup[T any](group *T) bool {
	return group != nil && reflect.ValueOf(*group).IsZero()
}

func (want Expect) validate() error {
	switch {
	case emptyGroup(&want):
		return errors.New("empty expect checks nothing")
	case emptyGroup(want.Log):
		return errors.New("empty log checks nothing, specify to_you or by_you")
	case emptyGroup(want.Run):
		return errors.New("empty run checks nothing")
	}
	if err := want.validateLookups(); err != nil {
		return err
	}
	if want.Run != nil {
		return want.Run.validate()
	}
	return nil
}

// These fields select specific entries. Unlike hand or auras, an empty
// selection cannot assert that a collection is empty.
func (want Expect) validateLookups() error {
	switch {
	case emptySelection(want.Reads):
		return errors.New("reads needs a card")
	case emptySelection(want.Costs):
		return errors.New("costs needs a card")
	case emptySelection(want.Charged):
		return errors.New("charged needs a card")
	case emptySelection(want.After):
		return errors.New("after needs a card")
	}
	for _, id := range slices.Sorted(maps.Keys(want.After)) {
		a := want.After[id]
		if a.Next == nil && a.Loses == nil && a.Coming == nil {
			return fmt.Errorf("after %s needs next, loses or coming", id)
		}
	}
	return nil
}

func emptySelection[K comparable, V any](entries map[K]V) bool {
	return entries != nil && len(entries) == 0
}

func (want ExpectRun) validate() error {
	switch {
	case want.Hides != nil && len(want.Hides) == 0:
		return errors.New("hides needs a word")
	case want.Delve == nil:
		return nil
	case emptyGroup(want.Delve):
		return errors.New("empty delve checks nothing")
	case emptyGroup(want.Delve.Ahead):
		return errors.New("empty ahead checks nothing")
	case emptyGroup(want.Delve.Stacks):
		return errors.New("empty stacks checks nothing")
	case emptySelection(want.Delve.Price):
		return errors.New("price needs an offer")
	}
	return nil
}

// mismatches is everything that's wrong, not just the first thing.
type mismatches []error

func (m *mismatches) add(what string, got, want any) {
	*m = append(*m, fmt.Errorf("%s: got %v, want %v", what, got, want))
}

// same compares one value, if there's something to compare it with.
func same[T comparable](m *mismatches, what string, got T, want *T) {
	if want != nil && got != *want {
		m.add(what, got, *want)
	}
}

// unlessEmpty is for text that isn't checked if it's left out.
func unlessEmpty[T ~string](want T) *T {
	if want == "" {
		return nil
	}
	return &want
}

func (m *mismatches) pile(what string, cards []sim.Card, want []sim.CardID) {
	if want == nil {
		return
	}
	var got []sim.CardID
	for _, c := range cards {
		got = append(got, c.ID)
	}
	m.cards(what, got, want)
}

// cards compares two lots of them, whatever order they're in.
func (m *mismatches) cards(what string, got, want []sim.CardID) {
	slices.Sort(got)
	want = slices.Sorted(slices.Values(want))
	if !slices.Equal(got, want) {
		m.add(what, got, want)
	}
}

func (m *mismatches) chains(on []sim.ChainOn, want map[sim.ChainID]int) {
	got := map[sim.ChainID]int{}
	for _, c := range on {
		got[c.ID] = c.Done
	}
	if want != nil && !maps.Equal(got, want) {
		m.add("your chains", got, want)
	}
}

func (m *mismatches) placed(set []sim.Placed, want map[string]sim.CardID) {
	got := map[string]sim.CardID{}
	for _, p := range set {
		at := p.At.String()
		if got[at] != "" {
			got[at] += "+"
		}
		got[at] += p.Card
	}
	if want != nil && !maps.Equal(got, want) {
		m.add("what's in the line", got, want)
	}
}

func (want Expect) check(r *sim.Run, said []sim.Event) error {
	var m mismatches
	m.said(said, want)
	m.log(r, want.Log)
	f := r.Fight
	same(&m, "outcome", f.Outcome, unlessEmpty(want.Outcome))
	same(&m, "round", f.Round, want.Round)
	same(&m, "health", f.Health, want.Health)
	want.checkPreview(&m, f)
	same(&m, "block", f.Guard(), want.Block)
	same(&m, "permanent block", f.KeptBlock, want.Permanent)
	same(&m, "exertion", f.Exertion, want.Exertion)
	same(&m, "strains", f.Strains(), want.Strains)
	same(&m, "threat", f.Threat, want.Threat)
	same(&m, "locked pips", f.Locked, want.Locked)
	same(&m, "winded", f.Winded, want.Winded)
	same(&m, "whether you can use an item", !f.UsedItem, want.Item)
	same(&m, "whether your ability action is unused", !f.UsedAbility, want.Ability)
	if want.AbilityLeft != nil {
		same(&m, "ability charges left", f.AbilityLeft(), want.AbilityLeft)
	}
	want.checkDice(&m, f)
	m.checkAuras("your auras", f.Auras(sim.You), want.Auras)
	m.chains(f.Chains(), want.Chains)
	m.pile("equipped", f.Equipped, want.Equipped)
	m.pile("loadout", r.Loadout(), want.Loadout)
	var charges []int
	for _, c := range f.Equipped {
		charges = append(charges, c.UsesLeft(f.Catalog))
	}
	sameList(&m, "charges", charges, want.Charges)
	m.pile("hand", f.Hand, want.Hand)
	want.checkCards(&m, f)
	m.timely(r, want.Timely)
	m.after(r, want.After)
	m.pile("draw", f.Draw, want.Draw)
	m.pile("discard", f.Discard, want.Discard)
	m.pile("graveyard", f.Graveyard, want.Graveyard)
	m.placed(f.Placed, want.Placed)
	want.checkEnemies(&m, f)
	if want.Run != nil {
		want.Run.check(&m, r)
	}
	return errors.Join(m...)
}

func everyDie(f *sim.Fight) []int {
	var nums []int
	for _, d := range f.Dice {
		nums = append(nums, d.Num)
	}
	return nums
}

func (want Expect) checkDice(m *mismatches, f *sim.Fight) {
	if want.Dice != nil {
		// Look for the ones that say the most first, so that 5 can't take the only 5:jagged.
		exact := slices.SortedStableFunc(slices.Values(want.Dice), func(a, b sim.DieRef) int { return len(b.With) - len(a.With) })
		if _, err := f.FindDice(exact); err != nil || len(exact) != len(f.Dice) {
			m.add("dice", f.NameDice(everyDie(f)), want.Dice)
		}
	}
	same(m, "how many dice", len(f.Dice), want.DiceLeft)
	same(m, "dice next turn", f.NextDice(), want.NextDice)
	same(m, "whether you can borrow a die", f.CanBorrow(), want.CanBorrow)
	checkHand(m, f, "charge on ", want.Charged, func(c sim.Card) int { return c.Charge })
}

// Only a forecast assertion needs to simulate ending the turn. An
// inventory or log check should not run unrelated future effects.
func (want Expect) checkPreview(m *mismatches, f *sim.Fight) {
	if want.Loses == nil && want.Dies == nil && want.Dodges == nil && want.Coming == nil {
		return
	}
	turn := f.PreviewTurn()
	same(m, "health you'd lose", turn.Loses, want.Loses)
	same(m, "whether you'd die", turn.Dies, want.Dies)
	same(m, "what you'd dodge", turn.Dodges, want.Dodges)
	if want.Coming != nil && !slices.Equal(turn.Coming, want.Coming) {
		m.add("damage coming each turn", turn.Coming, want.Coming)
	}
}

// An enemy list describes every living enemy. Counting the same rank
// twice would silently leave a different enemy unchecked.
func (want Expect) checkEnemies(m *mismatches, f *sim.Fight) {
	if want.Enemies == nil {
		return
	}
	if len(f.Enemies) != len(want.Enemies) {
		m.add("living enemies", len(f.Enemies), len(want.Enemies))
	}
	seen := map[sim.Rank]bool{}
	for _, enemy := range want.Enemies {
		if seen[enemy.At] {
			*m = append(*m, fmt.Errorf("enemy at %s listed twice", enemy.At))
			continue
		}
		seen[enemy.At] = true
		enemy.check(m, f)
	}
}

func (want ExpectEnemy) check(m *mismatches, f *sim.Fight) {
	i := slices.IndexFunc(f.Enemies, func(e sim.Enemy) bool { return e.At == want.At })
	if i < 0 {
		*m = append(*m, fmt.Errorf("there's no enemy at %s", want.At))
		return
	}
	e, who := f.Enemies[i], fmt.Sprintf("enemy at %s", want.At)
	same(m, who, e.ID, unlessEmpty(want.ID))
	same(m, "health of the "+who, e.Health, want.Health)
	same(m, "planned damage of the "+who, f.PlannedDamage(e), want.Damage)
	same(m, "turns left for the "+who, f.Lands(e), want.In)
	same(m, "attack of the "+who, f.Attack(e), want.Hits)
	same(m, "damage to break the "+who, f.ToBreak(e), want.Breaks)
	same(m, "shelter of the "+who, f.Shelter(e).N, want.Less)
	m.checkAuras("auras of the "+who, f.Auras(e.Subject()), want.Auras)
	if !strings.Contains(f.Plan(e), want.Plan) {
		m.add("plan of the "+who, f.Plan(e), want.Plan)
	}
}

func (want ExpectRun) dice(m *mismatches, r *sim.Run) {
	if want.YourDice == nil {
		return
	}
	var got []string
	for _, d := range r.OwnDice {
		got = append(got, d.String())
	}
	sameList(m, "your dice", got, want.YourDice)
}

func (want ExpectRun) check(m *mismatches, r *sim.Run) {
	want.ExpectGrowth.check(m, r)
	same(m, "run outcome", r.Outcome, unlessEmpty(want.Outcome))
	same(m, "fight", r.Number, want.Fight)
	same(m, "between fights", r.Between(), want.Between)
	same(m, "run health", r.Health, want.Health)
	same(m, "run maximum health", r.MaxHealth(), want.MaxHealth)
	m.pile("added", r.Added, want.Added)
	if want.Spares != nil {
		m.cards("spares", slices.Clone(r.Spares), want.Spares)
	}
	if want.Merges != nil {
		m.cards("pieces you can merge", canMerge(r), want.Merges)
	}
	m.pile("your cards", r.Cards, want.Cards)
	same(m, "memories", r.Memories, want.Memories)
	same(m, "run threat", r.Threat, want.Threat)
	same(m, "equipment slots", r.Slots, want.Slots)
	m.checkAuras("your auras in the run", r.Auras(), want.Auras)
	want.dice(m, r)
	want.shown(m, r)
	if want.Delve != nil {
		want.Delve.check(m, r)
	}
}
