package play

import (
	"os"
	"slices"
	"strings"
	"testing"

	"knifedrop/engine"
	"knifedrop/internal/check"
)

// Brawl is the first fight of the test pack. The hand has two cards called
// Guard and two called Haymaker. The dice show 1, 3, 2 and 1 Ember.
func brawl(t *testing.T, swaps ...string) *Table {
	t.Helper()
	r, err := edited(t, swaps...).New(engine.Start{Seed: 7, Class: "pugilist", Chapter: "gaol"})
	check.NoError(t, err)
	table := New(r)
	do(t, table, `{"enter":2}`)
	return table
}

func do(t *testing.T, table *Table, text string) string {
	t.Helper()
	reply, err := table.Do([]byte(text), nil)
	check.NoError(t, err)
	return reply.Text
}

func refuses(t *testing.T, table *Table, text, why string) {
	t.Helper()
	before := table.Position()
	_, err := table.Do([]byte(text), nil)
	check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), why), "%s: %v, want %q", text, err, why)
	check.ErrorIf(t, table.Position() != before, "%s changed the run", text)
}

// The two dice that show 1 do different things, so it has to ask.
func TestAsksWhichDie(t *testing.T) {
	table := brawl(t)
	refuses(t, table, `{"play":"jab","on":1,"dice":[1]}`, "1 (#23), 1 Ember (#26)")
	reply := do(t, table, `{"play":"jab","on":1,"dice":["1 Ember"]}`)
	check.ErrorIf(t, !strings.Contains(reply, "hits 1 Skeleton Warrior for 15"), "%s", reply)
}

// Without dice, it pays as a click does: the plain 1, which has no bonus.
func TestPaysLikeAClick(t *testing.T) {
	reply := do(t, brawl(t), `{"play":"jab","on":1}`)
	check.ErrorIf(t, !strings.Contains(reply, "for 12"), "%s", reply)
}

// A default must respect the requested modification, but an explicit
// payment, including an empty one, must never be replaced by a default.
func TestPaymentLeavesTheNamedDie(t *testing.T) {
	table := brawl(t, `damage=12, bonus=5`, `damage=3, cover="wolf", bonus=5`)
	refuses(t, table, `{"play":"jab","on":1,"modify":"1","dice":[]}`, "can’t pay")
	refuses(t, table, `{"play":"jab","on":1,"modify":"1","dice":["1"]}`, "modify")
	rolls := table.run.View().Combat.Rolls
	c, _, err := table.forecast(map[string]any{"play": "jab", "on": float64(1), "modify": "1"})
	check.NoError(t, err)
	check.ErrorIf(t, c.Roll != rolls[3].ID || c.Modify != rolls[0].ID, "wanted the plain 1 left and the 1 Ember spent, got %+v", c)
}

// Both orders of the physical rolls are legal, even though they look alike.
func TestPaymentAndCoverUseDifferentRolls(t *testing.T) {
	s := setup
	s.Lua = `{enemies={{id="warrior"}},deck={"paint"},hand={"paint"},faces={1,1,3,6},
		add={cards={paint={name="Paint",art="jab",cost="any",cover="wolf",block=1}}}}`
	table, err := s.Open(os.DirFS(project))
	check.NoError(t, err)
	rolls := table.Run().View().Combat.Rolls
	a, b := hash(rolls[0].ID), hash(rolls[1].ID)
	one := float64(1)
	for _, tc := range []struct {
		pay, cover         any
		wantPay, wantCover string
	}{
		{a, b, a, b}, {b, a, b, a}, {one, one, a, b}, {"1", "1", a, b}, {one, a, b, a}, {b, one, b, a},
	} {
		c, _, err := table.forecast(map[string]any{"play": "paint", "dice": []any{tc.pay}, "modify": tc.cover})
		check.NoError(t, err)
		check.ErrorIf(t, hash(c.Roll) != tc.wantPay || hash(c.Modify) != tc.wantCover, "wanted %+v, got %+v", tc, c)
	}
	refuses(t, table, `{"play":"paint","dice":[1]}`, `say "modify" too`)
	refuses(t, table, `{"play":"paint","dice":["`+a+`"],"modify":"`+a+`"}`, "modify")
	l, err := read([]byte(`{"play":"paint","dice":[1],"modify":1,"fails":"dice"}`))
	check.NoError(t, err)
	err = table.refusal(l)
	check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), "allows this move"), "wrong refusal result %v", err)
	reply, err := table.Do([]byte(`{"play":"paint","dice":[1],"modify":1}`), nil)
	check.NoError(t, err)
	check.ErrorIf(t, hash(reply.Command.Roll) != a || hash(reply.Command.Modify) != b, "command disagreed with forecast %+v", reply.Command)
}

// Exact references keep their rolls regardless of where they appear in a
// mixed payment. The last copy is still free for the requested modification.
func TestPaymentReservesExactRolls(t *testing.T) {
	s := setup
	s.Lua = `{enemies={{id="warrior"}},deck={"paint"},hand={"paint"},faces={1,1,1,1},
		add={cards={paint={name="Paint",art="jab",cost="any and any",cover="wolf",block=1}}}}`
	table, err := s.Open(os.DirFS(project))
	check.NoError(t, err)
	rolls := table.Run().View().Combat.Rolls
	a, b, c := rolls[0].ID, rolls[1].ID, rolls[2].ID
	for _, dice := range [][]any{{"1", hash(a)}, {hash(a), "1"}, {"1", "1"}} {
		cmd, _, err := table.forecast(map[string]any{"play": "paint", "dice": dice, "modify": hash(b)})
		check.NoError(t, err)
		check.ErrorIf(t, cmd.Modify != b || !cmd.Pays(a) || !cmd.Pays(c), "%v gave %+v", dice, cmd)
	}
	refuses(t, table, `{"play":"paint","dice":["`+hash(a)+`","`+hash(a)+`"],"modify":"1"}`, "more often")
	refuses(t, table, `{"play":"paint","dice":[1,"1"],"modify":"1"}`, "Say which")
}

// A loan leaves the same number and enchant on rolls with different
// options next turn. Only the unborrowed die can still be held.
func borrowing(t *testing.T) *Table {
	t.Helper()
	lua, err := os.ReadFile(project + "/testdata/kdh/borrow-or-hold.lua")
	check.NoError(t, err)
	s := setup
	s.Lua = string(lua)
	table, err := s.Open(os.DirFS(project))
	check.NoError(t, err)
	return table
}

// An ambiguous reference must never count as a successful refusal.
func TestPaymentDistinguishesHoldableRolls(t *testing.T) {
	table := borrowing(t)
	do(t, table, `{"borrow":2}`)
	for _, dice := range []string{`[4]`, `["4 with Grow"]`} {
		move := `"play":"guard","dice":` + dice
		refuses(t, table, `{"try":{`+move+`}}`, "Say which")
		l, err := read([]byte(`{` + move + `,"fails":"dice"}`))
		check.NoError(t, err)
		err = table.refusal(l)
		check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), "Say which"), "wrong refusal result %v", err)
		refuses(t, table, `{`+move+`}`, "Say which")
	}
	rolls := table.Run().View().Combat.Rolls
	do(t, table, `{"play":"guard","dice":["`+hash(rolls[1].ID)+`"]}`)
	do(t, table, `{"hold":"`+hash(rolls[0].ID)+`"}`)
}

// A held copy is unavailable by ID. By name the next equivalent copy
// is still legal, including when testing whether borrowing is impossible.
func TestBorrowByNameChecksEveryCopy(t *testing.T) {
	table := borrowing(t)
	do(t, table, `{"hold":4}`)
	dice := table.Run().View().Dice
	refuses(t, table, `{"borrow":"`+hash(dice[0].ID)+`"}`, "can’t borrow")
	l, err := read([]byte(`{"borrow":"Bone die","fails":"now"}`))
	check.NoError(t, err)
	err = table.refusal(l)
	check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), "allows this move"), "wrong refusal result %v", err)
	c, _, err := table.forecast(map[string]any{"borrow": "Bone die"})
	check.NoError(t, err)
	check.ErrorIf(t, c.Source != dice[1].ID, "expected second die, got %+v", c)
	reply, err := table.Do([]byte(`{"borrow":"Bone die"}`), nil)
	check.NoError(t, err)
	check.ErrorIf(t, reply.Command != c, "borrow disagreed with forecast %+v", reply.Command)
}

// Either of two copies will do when nobody could tell them apart.
func TestTakesEitherCopy(t *testing.T) {
	table := brawl(t)
	do(t, table, `{"play":"GUARD"}`)
	do(t, table, `{"play":"guard"}`)
	check.ErrorIf(t, table.run.View().Combat.Block != 20, "%s", table.Position())
}

// The same goes for dice that show the same, however you name them.
func TestTakesEitherDie(t *testing.T) {
	for _, dice := range []string{`[2]`, `["2"]`} {
		s := setup
		s.Lua = `{enemies={{id="warrior"}}, hand={"jab"}, faces={2,2,2,3}}`
		table, err := s.Open(os.DirFS(project))
		check.NoError(t, err)
		do(t, table, `{"play":"jab","on":1,"dice":`+dice+`}`)
	}
}

// Two dice show the same, but you're holding one of them. So they aren't the
// same any more, and it never picks the held one by itself.
func TestTellsAHeldDieApart(t *testing.T) {
	s := setup
	s.Lua = `{enemies={{id="warrior"}}, hand={"jab","jab"}, faces={2,2,3,3}, carved={{die=1,face=2,enchant="grow"},{die=2,face=2,enchant="grow"}},
		add={enchants={grow={name="Grow",holds=true,effects={{when="held",op="grow",amount=5,die="chip"}}}}, dice={chip={name="Chip",faces={1,2,3,4,5,6}}}}}`
	table, err := s.Open(os.DirFS(project))
	check.NoError(t, err)
	do(t, table, `{"hold":2}`)
	refuses(t, table, `{"play":"jab","on":1,"dice":[2]}`, "2 with Grow (held) (#23), 2 with Grow (#24)")
	refuses(t, table, `{"release":"#24"}`, "you aren’t holding that die")
	refuses(t, table, `{"hold":"#25"}`, "you can’t hold that die")
	reply := do(t, table, `{"play":"jab","on":1}`)
	check.ErrorIf(t, !strings.Contains(reply, "Play Jab with 2 with Grow on"), "%s", reply)
	position := table.Position()
	check.ErrorIf(t, !strings.Contains(position, "3 to roll next turn") || !strings.Contains(position, "You’ll already have: 6 with Grow (+4), 1"), "%s", position)
	reply = do(t, table, `{"end":true}`)
	check.ErrorIf(t, !strings.Contains(reply, "Bone die in place 1 becomes 6 with Grow (+4)") || !strings.Contains(reply, "splits off 1"), "%s", reply)
}

// A mistake never turns into a different move.
func TestRefusesMistakes(t *testing.T) {
	table := brawl(t)
	for text, why := range map[string]string{
		`{"plya":"jab"}`:                             "plya isn’t something to do",
		`{"play":"jab"}`:                             `say "on" too`,
		`{"play":"jab","on":1,"dice":[9]}`:           "no roll shows 9",
		`{"play":"jab","on":1,"dice":[2,3]}`:         "can’t pay",
		`{"play":"jab","on":1,"dice":"2"}`:           "list the dice",
		`{"play":"jab","on":3}`:                      "nothing at 3",
		`{"play":"jab","on":1.5}`:                    "say which",
		`{"play":"jab","on":1,"turn":1}`:             `"turn" doesn’t go with "play"`,
		`{"play":"jab","on":1,"at":1}`:               "this is decision 2",
		`{"play":"jab","on":1,"play":"guard"}`:       "duplicate",
		`{"Play":"jab","on":1}`:                      "Play, on isn’t",
		`{"play":true,"on":1}`:                       "say which",
		`{"play":"haymaker","on":1}`:                 "can’t play that now",
		`{"end":false}`:                              `write {"end":true}`,
		`{"end":true,"rest":true}`:                   "need a line each",
		`{"enter":1}`:                                "you can’t enter now",
		`{"play":"jab","on":1,"expect":{"hp":50}}`:   "only a test",
		`{"try":{"look":"hand"}}`:                    "try takes a move",
		`{"redraw":["guard","guard","guard"]}`:       "more often",
		`{"shot":"x"}`:                               "there’s no window",
		`{"close":1}`:                                "use {\"close\":true}",
		`{"shot":false}`:                             "give the picture a name",
		`{"shot":"../x"}`:                            "give the picture a name",
		`{"redraw":["#4","#4"]}`:                     "more often",
		`{"play":"jab","on":1,"dice":[[1],[1]]}`:     "a number or a name",
		`{"look":"hand","page":9223372036854775807}`: "page",
		`[1]`:                       "one JSON object",
		`null`:                      "one JSON object",
		`{"end":true} {"end":true}`: "one JSON object",
	} {
		refuses(t, table, text, why)
	}
	do(t, table, `{"redraw":["guard","guard"]}`)
}

// If a log can't keep a move, nobody gets to see what it did.
func TestRefusedMoveStaysPrivate(t *testing.T) {
	table := brawl(t)
	before, saved := table.Position(), save(t, table)
	var candidate string
	reply, err := table.Do([]byte(`{"end":true}`), func(c engine.Command, after string) error {
		check.ErrorIf(t, save(t, table) != saved, "candidate published before recording")
		check.ErrorIf(t, c.Action != "end" || after == "", "missing candidate: %v %q", c, after)
		candidate = after
		return engine.ErrOther
	})
	check.ErrorIf(t, err == nil || reply.Text != "" || reply.Steps != nil, "got %q", reply.Text)
	check.ErrorIf(t, table.Position() != before || save(t, table) != saved, "something stayed: %s", table.Position())
	do(t, table, `{"end":true}`)
	got, err := table.run.Fingerprint()
	check.NoError(t, err)
	check.ErrorIf(t, got != candidate, "retry reached %s, expected %s", got, candidate)
}

// Save has the luck and the history too, which a player never sees.
func save(t *testing.T, table *Table) string {
	t.Helper()
	data, err := table.run.Save()
	check.NoError(t, err)
	return string(data)
}

// Looking and trying change nothing, and trying never plays ahead.
func TestAsking(t *testing.T) {
	table := brawl(t)
	before := save(t, table)
	got := do(t, table, `{"try":{"play":"jab","on":1,"dice":["1 Ember"]}}`)
	check.ErrorIf(t, !strings.Contains(got, "dies") || !strings.Contains(got, "7 incoming"), "%s", got)
	for what := range looks {
		do(t, table, `{"look":"`+what+`"}`)
	}
	refuses(t, table, `{"look":"choices","page":99}`, "no page 99")
	check.ErrorIf(t, save(t, table) != before, "asking changed the run")
	start, err := edited(t).New(engine.Start{Seed: 7, Class: "pugilist", Chapter: "gaol"})
	check.NoError(t, err)
	refuses(t, New(start), `{"try":{"enter":2}}`, "can’t show")
}

// Every choice is on exactly one page, in the order of the game.
func TestChoicesInPages(t *testing.T) {
	table, n := brawl(t), 0
	all := Offers(table.run)
	for page := 1; n < len(all); page++ {
		for _, l := range strings.Split(do(t, table, `{"look":"choices","page":`+string(rune('0'+page))+`}`), "\n") {
			if !strings.HasPrefix(l, "{") {
				continue
			}
			check.FatalIf(t, !strings.HasPrefix(l, Exact(all[n])), "choice %d is %s", n, l)
			n++
		}
	}
}

// Moves before a mistake stand. The rest aren't played.
func TestStopsAtTheFirstMistake(t *testing.T) {
	table, kept := brawl(t), 0
	var out strings.Builder
	err := table.Play("moves", []byte("{\"play\":\"guard\"}\n\n{\"play\":\"gard\"}\n{\"end\":true}\n"), &out, func(engine.Command, string) error { kept++; return nil })
	check.ErrorIf(t, err == nil || !strings.HasPrefix(err.Error(), "moves line 3: ") || !strings.HasSuffix(err.Error(), "not played: 1"), "%v", err)
	check.ErrorIf(t, kept != 1 || strings.Count(out.String(), "-- Decision") != 1 || table.run.View().Number != 3, "%s", out.String())
}

// What a player weighs up in the window is there in text too.
func TestShowsWhatTheWindowShows(t *testing.T) {
	s := Setup{Pack: "test", Seed: 7, Class: "pugilist", Chapter: "vault"}
	table, err := s.Open(os.DirFS(project))
	check.NoError(t, err)
	got := table.Position() + brawl(t).Position()
	for _, want := range []string{"1 coin", "+1 threat or −10 max HP at cap", "Cards under it: 1", "sits out your next turn", "Turn Over · 1–6 ·"} {
		check.ErrorIf(t, !strings.Contains(got, want), "no %q in:\n%s", want, got)
	}
}

// Two dice that show the same number can have different sides underneath.
func TestTellsSidesApart(t *testing.T) {
	s := setup
	s.Lua = `{add={dice={odd={name="Odd die",faces={1,1,2,3,4,5}}}}, dice={"odd","odd","bone","bone"}, enemies={{id="warrior"}}, hand={"jab"}, faces={2,1,6,6}}`
	table, err := s.Open(os.DirFS(project))
	check.NoError(t, err)
	refuses(t, table, `{"ability":1}`, "fits more than one")
	got := do(t, table, `{"look":"choices"}`)
	check.ErrorIf(t, !strings.Contains(got, "ability makes it 4") || !strings.Contains(got, "ability makes it 5"), "%s", got)
}

func TestDrawsShapes(t *testing.T) {
	got := drawing(engine.Shape{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 2, Y: 0}, {X: 1, Y: 1}})
	check.ErrorIf(t, got != "### .#.", "drew %q", got)
}

func TestListsEachThingOnce(t *testing.T) {
	l := list{"hand", []thing{{id: 1, name: "Jab"}, {id: 2, name: "Guard"}, {id: 3, name: "Guard"}}}
	got, err := l.several([]any{"guard", "guard", 1.})
	check.ErrorIf(t, err != nil || !slices.Equal(got, []engine.ID{2, 3, 1}), "%v, %v", got, err)
	for _, twice := range [][]any{{"jab", "jab"}, {2., "#2"}, {"guard", "guard", "guard"}} {
		_, err := l.several(twice)
		check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), "more often"), "%v: %v", twice, err)
	}
	_, err = l.several([]any{"jab", "fist"})
	check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), "Guard (#2), Guard (#3)"), "%v", err)
}

// A player only sees the health that's gone, so the reply can't say more.
func TestKeepsHiddenAurasHidden(t *testing.T) {
	s := setup
	s.Lua = `{enemies={{id="brute",hp=1}}, hand={"jab"}, faces={6,6,6,6}, add={
		auras={secret={hidden=true,effects={{when="incoming",op="add",amount=9,text="y"}}}},
		enemies={brute={name="Brute",art="archer",hp=30,moves={"cut"},effects={{when="turn",op="aura",aura="secret",amount=1,to="self",text="Grows"}}}}}}`
	table, err := s.Open(os.DirFS(project))
	check.NoError(t, err)
	got := do(t, table, `{"play":"jab","on":1}`)
	check.ErrorIf(t, !strings.Contains(got, "hits 1 Brute for 1") || strings.Contains(got, "+9"), "%s", got)
}

// Whoever plays by text can be the author of what broke. So they hear what it
// was, whether the game went on without it or refused the move.
func TestSaysWhatBroke(t *testing.T) {
	s := setup
	s.Lua = `{enemies={{id="brute"}}, deck={"jab","poke"}, hand={"jab","poke"}, faces={6,6,6,6}, add={
		scripts={half=function() return {op="block",amount=0.5} end},
		cards={poke={name="Poke",art="jab",cost="any",damage=1,effects={{when="played",script="half",text="x"}}}},
		enemies={brute={name="Brute",art="archer",hp=30,moves={"cut"},effects={{when="struck",script="half",text="x"}}}}}}`
	table, err := s.Open(os.DirFS(project))
	check.NoError(t, err)
	_, err = table.Do([]byte(`{"play":"poke","on":1}`), nil)
	check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), "cards.poke effect 1 on played"), "%v", err)
	got := do(t, table, `{"play":"jab","on":1}`)
	check.ErrorIf(t, !strings.Contains(got, "Left out by mistake: enemies.brute effect 1 on struck"), "%s", got)

	// Skips belong to the last committed move and aren't in the save bytes.
	previous := table.Run().Skipped()
	_, err = table.Do([]byte(`{"end":true}`), func(engine.Command, string) error { return engine.ErrOther })
	check.ErrorIf(t, err == nil || !slices.Equal(previous, table.Run().Skipped()), "refusal lost the skipped effect")
}

// Two rolls can look the same and come with different enchants. Then the
// player has to say which, and can see the difference.
func TestAsksWhichEnchant(t *testing.T) {
	text, err := os.ReadFile(project + "/testdata/kdh/enchants.lua")
	check.NoError(t, err)
	s := setup
	s.Lua = string(text)
	table, err := s.Open(os.DirFS(project))
	check.NoError(t, err)
	_, err = table.Do([]byte(`{"play":"poke","on":1,"dice":[1]}`), nil)
	check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), "1 with Stone (#"), "%v", err)
	got := do(t, table, `{"look":"dice"}`)
	check.ErrorIf(t, !strings.Contains(got, "faces 1 with Stone, 2, 3, 4, 5, 6 Ember with Sharp"), "%s", got)
	got = do(t, table, `{"look":"choices"}`)
	check.ErrorIf(t, !strings.Contains(got, "Ability 1 with Stone, ability makes it 6"), "%s", got)
	check.ErrorIf(t, !strings.Contains(table.Position(), "Dice: 6 Ember with Sharp, 1 with Stone, 6, 1"), "%s", table.Position())
}

// An enemy's details say when it changes its plan, and the reply says that it
// did.
func TestTellsAboutPlans(t *testing.T) {
	s := setup
	s.Lua = `{enemies={{id="wolf"}}, hand={"jab"}, faces={6,6,6,6}, add={moves={bite={name="Bite",damage=1,turns=1,threshold=1}},
		enemies={wolf={name="Wolf",art="warrior",hp=40,moves={"bite"},plans={{only={health=99},moves={"cut"}}}}}}}`
	table, err := s.Open(os.DirFS(project))
	check.NoError(t, err)
	check.ErrorIf(t, !strings.Contains(table.Position(), "At 99% health or less, it changes its plan"), "%s", table.Position())
	reply := do(t, table, `{"play":"jab","on":1}`)
	check.ErrorIf(t, !strings.Contains(reply, "1 Wolf changes its plan"), "%s", reply)
}
