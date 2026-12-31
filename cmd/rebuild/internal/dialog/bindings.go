package dialog

// A binding translates one public Lua action into a client control.
// Its target determines whether the control belongs in a repeated entry.
// Only Go can resolve an entry into the identity of a live command.
type Binding struct {
	Kind   string
	Target Target
}

type Target int

const (
	Local Target = iota // no source ID, e.g. Back or Leave
	Room
	Offer
	Card
	Recipe
	Branch
)

// Requirement names the legal command behind optional navigation. Both
// the complete layout and each individual button use this rule.
func Requirement(control string) string {
	switch control {
	case "forgetting":
		return "forget"
	case "improve":
		return "upgrade"
	}
	return ""
}

func (b Binding) repeated() bool { return b.Target != Room && b.Target != Local }

func (n Node) Binding() Binding { return n.binding }

type buttons map[string]Binding

// The same contract checks the template and binds its buttons. Repeated
// choices always use their entry index for both illustration and action.
type contract struct {
	actions buttons
	source  string
	fields  []string
}

var basic = map[string]contract{
	"reward":    {buttons{"reward.claim": {"claim", Room}}, "", []string{"reward.name", "reward.benefit"}},
	"keep_one":  {buttons{"offer.keep": {"keep", Offer}}, "offers", []string{"offer.card", "offer.forecast"}},
	"equipment": {buttons{"close": {"close", Local}}, "gear", []string{"item.name", "item.text"}},
}

var visits = map[string]contract{
	"camp":    {buttons{"rest": {"rest", Room}, "forgetting": {"forgetting", Local}, "leave": {"leave", Local}}, "", []string{"room.name", "camp.heal", "choice.help"}},
	"shop":    {buttons{"buy": {"buy", Room}, "leave": {"leave", Local}}, "", []string{"room.name", "reward.name", "reward.benefit", "price", "choice.help"}},
	"bargain": {buttons{"accept": {"accept", Room}, "leave": {"leave", Local}}, "", []string{"room.name", "reward.name", "reward.benefit", "price", "choice.help"}},
}

var collections = map[string]contract{
	"deck":       {buttons{"entry.upgrade": {"improve", Card}, "close": {"close", Local}}, "cards", []string{"entry.card"}},
	"forgetting": {buttons{"entry.forget": {"forget", Card}, "close": {"close", Local}}, "cards", []string{"entry.card"}},
	"recipes":    {buttons{"recipe.review": {"forge", Recipe}, "leave": {"leave", Local}}, "recipes", []string{"room.name", "recipe.pair", "recipe.result"}},
	"upgrade":    {buttons{"branch.choose": {"branch", Branch}, "back": {"back", Local}}, "branches", []string{"current.card", "branch.card"}},
	"merge":      {buttons{"combine": {"combine", Local}, "back": {"back", Local}}, "", []string{"left.name", "left.effect", "right.name", "right.effect", "result.name", "result.effect"}},
}
