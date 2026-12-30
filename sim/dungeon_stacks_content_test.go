package sim

import (
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"knifedrop/internal/check"
)

// Compile the authoring guide itself. This also exercises a stack-only
// dungeon with no vestigial deck, links, grid dimensions or hand.
func expeditionExample(t *testing.T) string {
	t.Helper()
	_, board := reference(t)
	_, code, found := strings.Cut(board, "```lua\n")
	example, _, end := strings.Cut(code, "\n```")
	check.FatalIf(t, !found || !end, "missing Three Stacks authoring example")
	return example + `
delve {
  id = "debug_expedition", name = "Test", text = "Test", keeper = "bone_king",
  equipment = { finds = { "grudge_plate" }, choices = 1, owned = 0, copies = 3, salvage = 5 },
  stacks = expedition,
  levels = {
    { meets = { "rats" }, led_by = { "champion" } },
    { meets = { "ghouls" }, led_by = { "stormcaller" } },
  },
  on_win = function(row) row:gain_memories(2) end,
  on_notice = function() end,
}`
}

// Use real registration, commands and rewards so these checks would catch
// implementations that silently rely on the built-in IDs.
func startExpedition(cat *Catalog, seed uint64) *Run {
	r, _ := cat.NewRun(seed, RunSetup{Setup: Setup{Adventurer: "marta", Class: "pugilist", Health: 40},
		Delve: DelveStart{ID: "debug_expedition"}})
	return r
}

func TestStackAuthoringExample(t *testing.T) {
	cat := withContent(t, expeditionExample(t))
	r := startExpedition(cat, 1)
	d, s := r.Delve, r.Delve.Stacks
	check.FatalIf(t, len(s.Tools) != 2 || s.Tools[0].ID != "wick" || s.Tools[0].Charges != 2, "granted %+v", s.Tools)
	check.ErrorIf(t, CardID("wick").Known(cat) || len(r.Worn) > 0, "exploration item took a combat slot")
	check.ErrorIf(t, d.plan().Stacks.Piles[2].Name != "Treasury" || d.StackTop(3).Kind(cat).Art != "chest", "lost authored presentation")
	check.ErrorIf(t, d.StackTop(2).ID == "rats", "ignored pile-specific meets")
	top := d.StackTop(3)
	check.FatalIf(t, top.ID != "letter", "wrong custom opening: %s", top.ID)
	peek := Command{Kind: UseTool, Tool: "wick", Stack: 3, Source: top.Num}
	mustDo(t, r, peek)
	check.ErrorIf(t, d.StackTop(3) != top || len(d.Shown()) != 4 || s.Tools[0].Charges != 1, "a peek moved or exposed another card")
	check.ErrorIf(t, r.Check(peek) == nil || r.Check(Command{Kind: UseTool, Tool: "lantern", Stack: 2, Source: d.StackTop(2).Num}) == nil,
		"duplicate peek or ungranted item allowed")
	mustDo(t, r, Command{Kind: UseStack, Stack: 3, Source: top.Num})
	check.ErrorIf(t, r.Memories != 5 || r.Threat != 2 || d.StackTop(3).ID != "rats", "letter gave %d memories, threat %d", r.Memories, r.Threat)
}

func TestStackItemEffectAndOrderComeFromLua(t *testing.T) {
	content := strings.NewReplacer(
		`"wick"`, `"claw"`, `"peek"`, `"swap"`, `, "hook"`, "",
		`"letter", "fight", "vault"`, `"fight", "letter", "vault"`, "service = 2", "service = 7",
	).Replace(expeditionExample(t))
	r := startExpedition(withContent(t, content), 1)
	d := r.Delve
	check.FatalIf(t, len(d.Stacks.Tools) != 1 || d.StackTop(3).ID != "rats", "loadout or order ignored")
	before := d.StackTop(3)
	mustDo(t, r, Command{Kind: UseTool, Tool: "claw", Stack: 3, Source: before.Num})
	check.FatalIf(t, d.StackTop(3).ID != "letter" || r.Memories != 0 || !r.Between(), "swap executed an encounter")
	mustDo(t, r, Command{Kind: UseStack, Stack: 3, Source: d.StackTop(3).Num})
	check.ErrorIf(t, d.StackTop(3) != before || r.Threat != 7, "lost enemy or ignored service cost")
}

func TestStackOmittedItems(t *testing.T) {
	content := strings.Replace(expeditionExample(t), `tools = { "wick", "hook" },`, "", 1)
	r := startExpedition(withContent(t, content), 1)
	check.FatalIf(t, len(r.Delve.Stacks.Tools) != 0, "unearned tools")
	for _, cmd := range r.Legal() {
		check.ErrorIf(t, cmd.Kind == UseTool, "offered unearned item %+v", cmd)
	}
}

// A conditional leader must have a fallback on quiet tiers. A peek before
// any combat should reveal the fallback, even when several seeds are tried.
func TestStackLeaderEligibility(t *testing.T) {
	source := expeditionExample(t) + `
delve_card {
  id = "sleeping", name = "Sleeping champion", kind = "monster", classes = { "pugilist" },
  teams = { { "champion", "cutthroat" } },
  gains = { { apply_one("fierce") }, { apply_one("stability") } },
  appears = function(tier) return tier > 0 end,
}`
	source = strings.Replace(source, `"letter", "fight", "vault"`, `"letter", "elite", "vault"`, 1)
	bad := strings.Replace(source, `led_by = { "champion" }`, `led_by = { "sleeping" }`, 1)
	_, err := Compile(os.DirFS("../assets/content"), fstest.MapFS{"invalid.lua": {Data: []byte(bad)}})
	check.FatalIf(t, !says(err, "nobody to meet"), "unreachable leader: %v", err)
	cat := withContent(t, strings.Replace(source, `led_by = { "champion" }`, `led_by = { "sleeping", "champion" }`, 1))
	for seed := range uint64(8) {
		r := startExpedition(cat, seed)
		mustDo(t, r, stackTool(r, 3, "wick"))
		check.ErrorIf(t, r.Delve.Stacks.Piles[2][1].ID != "champion", "saw a sleeping leader")
	}
}

// Custom scenarios and saves can introduce cards outside the authored
// orders. Reject invalid covered cards before a future reveal can fail.
func TestStackDealAndSaveRequireResolvableRoom(t *testing.T) {
	source := strings.NewReplacer(`, led_by = { "champion" }`, "", `"elite"`, `"fight"`).Replace(expeditionExample(t))
	cat := withContent(t, source+`delve_stop { id = "portal", name = "Portal", one_of = { "camp" } }`)
	r := startExpedition(cat, 7)
	start := DelveStart{ID: r.Delve.ID, Piles: [3][]*DelveCard{{placed("fight")}, {placed("fight")}, {placed("fight")}}}
	for _, id := range []DelveCardID{"", "camp", "portal", "elite"} {
		start.Piles[0] = []*DelveCard{placed("merchant"), placed(id)}
		check.ErrorIf(t, cat.CheckStackDeal(start) == nil, "accepted unsuitable card %q", id)
		saved := mustSave(t, r)
		saved.Delve.Stacks.Piles[0][1].ID = id
		_, _, err := saved.Continue(cat)
		check.ErrorIf(t, err == nil, "loaded unsuitable card %q", id)
	}
	start.Level, start.Piles[0] = 2, []*DelveCard{placed("elite")}
	check.ErrorIf(t, cat.CheckStackDeal(start) != nil, "second level has an eligible leader")
}

func TestInvalidStackContent(t *testing.T) {
	source := expeditionExample(t)
	for _, bad := range []struct{ before, after, want string }{
		{`"peek"`, `"teleport"`, "exploration should be"},
		{`"wick", "hook"`, `"wick", "wick"`, "repeated exploration item"},
		{`"wick", "hook"`, `"grudge_plate"`, "unknown or repeated"},
		{"charges = 2", "charges = 0", "charges should be"},
		{`"lantern"`, `"../lantern"`, "picture key"},
		{"goal = 6", "goal = 0", "goal should be"},
		{`padding = "fight"`, `padding = "elite"`, "padding"},
		{`"letter", "fight", "vault"`, `"letter", "rock"`, "cannot be dealt"},
		{`"letter", "fight", "vault"`, `"letter", "bone_king"`, "cannot be dealt"},
		{`"letter", "fight", "vault"`, `"letter", "ogre"`, "appearance condition"},
		{`"letter", "fight", "vault"`, `"*"`, "pool cannot supply"},
		{`"fight", "fight", "event", "elite"`, `"event", "fight"`, "must always start"},
		{`"skeletons", "skeletons", "ghouls"`, `"ogre"`, "nobody to meet"},
		{"weight = 2", "weight = 0", "weight should be"},
		{"from_tier = 1", "from_tier = 9", "from_tier must"},
		{"piles = {", `piles = { {name = "extra", orders = {{"fight"}}},`, "three piles"},
	} {
		text := strings.Replace(source, bad.before, bad.after, 1)
		_, err := Compile(os.DirFS("../assets/content"), fstest.MapFS{"invalid.lua": {Data: []byte(text)}})
		check.ErrorIf(t, !says(err, bad.want), "replaced %q with %q: want %q, got %v", bad.before, bad.after, bad.want, err)
	}
}

// Catalog edits, visits and charge spending in one run cannot alter another
// run's table, including the secret part of a deal.
func TestStackPlanIsIndependent(t *testing.T) {
	cat := withContent(t, expeditionExample(t))
	p, _ := cat.FindDelve("debug_expedition")
	r := startExpedition(cat, 81)
	p.Stacks.Piles[0].orders[0][0] = "letter"
	p.Stacks.Piles[0].pool[0].weight = 99
	p.Stacks.Tools[0].Charges = 60
	again := startExpedition(cat, 81)
	check.ErrorIf(t, !reflect.DeepEqual(r.Delve.Stacks, again.Delve.Stacks), "plan edits leaked or seed changed")
	mustDo(t, r, Command{Kind: UseTool, Tool: "wick", Stack: 1, Source: r.Delve.StackTop(1).Num})
	check.ErrorIf(t, again.Delve.Stacks.Tools[0].Charges != 2, "charge spent in both runs")
	fresh := again.Delve.plan().Stacks
	check.ErrorIf(t, fresh.Piles[0].pool[0].weight != 2 || fresh.Piles[0].orders[0][0] != "merchant", "mutated catalog")
}

// The guide's third draw requires both the second level and tier 1. Its
// conditional weight cannot leak into the first level's distribution.
func TestStackPoolEligibility(t *testing.T) {
	cat := withContent(t, expeditionExample(t))
	p := startExpedition(cat, 1).Delve.plan().Stacks.Piles[0]
	check.FatalIf(t, len(p.eligible(1, 4)) != 2 || len(p.eligible(2, 0)) != 2, "early chest")
	check.ErrorIf(t, !slices.Equal(p.eligible(2, 1), []weightedID[DelveCardID]{{"letter", 2}, {"quiet_corner", 1}, {"chest", 1}}), "wrong weights or availability")
}
