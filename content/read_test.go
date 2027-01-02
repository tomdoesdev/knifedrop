package content

import (
	"bytes"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"knifedrop/internal/check"
)

// The one check here on the content that ships. Everything else changes a copy
// of the test pack, so a designer can rename or remove anything.
func TestShippedPack(t *testing.T) {
	files := os.DirFS("../assets/core")
	p, err := Load(files)
	check.NoError(t, err)
	for _, name := range unlisted(t, files, p) {
		t.Errorf("%s isn't in the files list in core.lua, so the game doesn't read it", name)
	}
}

// Unlisted finds Lua files that the index leaves out. The game ignores them,
// so someone who forgot to list one would never hear about it.
func unlisted(t *testing.T, files fs.FS, p *Pack) (found []string) {
	t.Helper()
	check.NoError(t, fs.WalkDir(files, ".", func(name string, _ fs.DirEntry, err error) error {
		if path.Ext(name) == ".lua" && name != "core.lua" && !slices.Contains(p.Files, name) {
			found = append(found, name)
		}
		return err
	}))
	return found
}

// Core.lua lists the other files. It makes no difference which file something
// is in, or where that file is in the list.
func TestManyFiles(t *testing.T) {
	files := folder(t, map[string]string{
		"a/new.lua":  `return {cards={sting={name="Sting",class="pugilist",art="jab",cost="any",damage=3,branches={"quick_jab","bite"}}}}`,
		"z/more.lua": `return {cards={bite={name="Bite",class="pugilist",art="jab",cost="any",damage=4}},rules={hand=4}}`,
	})
	files["draft.lua"] = &fstest.MapFile{Data: []byte(`this isn't Lua`)}
	p, err := Load(files)
	check.NoError(t, err)
	for _, key := range []string{"jab", "sting", "bite"} {
		check.ErrorIf(t, p.Cards[key].Name == "", "lost %s", key)
	}
	want := usual
	want.Hand = 4
	check.ErrorIf(t, p.Rules != want, "got %+v", p.Rules)
	left := unlisted(t, files, p)
	check.ErrorIf(t, !slices.Equal(left, []string{"draft.lua"}), "left out %v", left)
	again, err := Load(files)
	check.NoError(t, err)
	check.ErrorIf(t, again.Revision() != p.Revision(), "the same files look different")
	files["a/new.lua"].Data = append(files["a/new.lua"].Data, ' ')
	edited, err := Load(files)
	check.NoError(t, err)
	check.ErrorIf(t, edited.Revision() == p.Revision(), "an edit went unnoticed")
	_, err = Decode(files["core.lua"].Data)
	check.ErrorIf(t, !errors.Is(err, ErrSplit), "read part of a pack as if it were all of it: %v", err)
}

// A mistake in the list itself.
func TestIndexProblems(t *testing.T) {
	for list, want := range map[string]string{
		`"gone.lua"`:         "core.lua: files: open gone.lua: file does not exist",
		`"../a.lua"`:         "core.lua: files: open ../a.lua",
		`"a.lua","a.lua"`:    "core.lua: files: a.lua is in the list twice",
		`"core.lua"`:         "core.lua: files: core.lua is in the list twice",
		`"gone.lua","b.lua"`: "gone.lua: file does not exist\ncore.lua: files: open b.lua",
		`"more.lua"`:         "files is in both core.lua and more.lua",
	} {
		files := folder(t, nil)
		files["a.lua"] = &fstest.MapFile{Data: []byte(`return {}`)}
		files["more.lua"] = &fstest.MapFile{Data: []byte(`return {files={"a.lua"}}`)}
		files["core.lua"].Data = listing(files["core.lua"].Data, list)
		_, err := Load(files)
		check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), want), "%s: expected %q, got %v", list, want, err)
	}
	_, err := Load(fstest.MapFS{"a.lua": {Data: []byte(`return {}`)}})
	check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), "core.lua"), "got %v", err)
}

// An error names the file, so that an author knows which one to open.
func TestFileProblems(t *testing.T) {
	for _, tc := range []struct{ a, b, want string }{
		{`return {cards={jab={name="Jab",art="jab",cost="any",damage=1}}}`, ``, "cards.jab is in both core.lua and a.lua"},
		{`return {belt={"hook"}}`, ``, "belt is in both core.lua and a.lua"},
		{`return {rules={hand=4}}`, `return {rules={maxhand=7}}`, "rules is in both a.lua and b.lua"},
		{`return {cards={sting={art="jab",cost="any"}}}`, ``, "a.lua: cards.sting: missing name or art"},
		{`return {cards={sting={damag=1}}}`, ``, "a.lua: cards.sting.damag: unknown field"},
		{`return {card={}}`, ``, "a.lua: card: unknown field"},
		{`return {cards={sting=1}}`, `return {cards={bite=1}}`, "b.lua: cards.bite"},
		{`local cards = {}`, ``, "a.lua: a file has to return a table"},
		{`return {{}}`, ``, "a.lua: expected a name"},
		{`return {cards={["a jab"]={art="jab",cost="any"}}}`, `return {cards={a={name="A",art="jab",cost="any",damage=1}}}`, "a.lua: cards.a jab: missing name"},
		{`return {marks={wolf={}},cards={jab={},guard={}},belt={}}`, ``, "belt is in both core.lua and a.lua\ncards.guard is in both core.lua and a.lua\ncards.jab is in both core.lua and a.lua\nmarks.wolf is"},
		{`return {`, ``, "a.lua"},
	} {
		extra := map[string]string{"a.lua": tc.a}
		if tc.b != "" {
			extra["b.lua"] = tc.b
		}
		for range 5 { // the order has to stay the same
			_, err := Load(folder(t, extra))
			check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), tc.want), "expected %q, got %v", tc.want, err)
		}
	}
}

// Folder is the test pack with more files beside it, all in its list.
func folder(t *testing.T, extra map[string]string) fstest.MapFS {
	t.Helper()
	original, err := os.ReadFile("../testdata/core/core.lua")
	check.NoError(t, err)
	files := fstest.MapFS{}
	var list []string
	for _, name := range slices.Sorted(maps.Keys(extra)) {
		files[name] = &fstest.MapFile{Data: []byte(extra[name])}
		list = append(list, strconv.Quote(name))
	}
	files["core.lua"] = &fstest.MapFile{Data: original}
	if len(list) > 0 {
		files["core.lua"].Data = listing(original, strings.Join(list, ","))
	}
	return files
}

func listing(pack []byte, files string) []byte {
	return bytes.Replace(pack, []byte("local pack = {"), []byte("local pack = { files={"+files+"},"), 1)
}

func TestRestrictions(t *testing.T) {
	for _, tc := range []struct{ src, part string }{
		{"return os.time()", "globals"},
		{"while true do end", "instruction limit"},
		{"return {cards={a={damag=1}}}", "damag"},
		{"return {classes={a={deck={[2]='gap'}}}}", "list"},
		{"local n=1; return {scripts={f=function() return n end}}", "captures"},
		{"return {scripts={f=function() return 'a'..'b' end}}", "concatenation"},
	} {
		_, err := Load(fstest.MapFS{"core.lua": {Data: []byte(tc.src)}})
		if err == nil || !strings.Contains(err.Error(), tc.part) {
			t.Errorf("%s: %v", tc.src, err)
		}
	}
}

func TestAuthorErrors(t *testing.T) {
	original, err := os.ReadFile("../testdata/core/core.lua")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ old, new, want string }{
		{`belt = {"lantern", "hook"}`, `belt = {"missing"}`, "unknown reference missing"},
		{`belt = {"lantern", "hook"}`, `belt = {"hook","hook","hook","hook","hook","hook","hook"}`, "at most six"},
		{`action="peek", charges=1`, `action="peek", charges=0`, "positive tool charges"},
		{`action="peek"`, `action="play"`, "unknown stack action"},
		{`art="hook"`, `art="../hero"`, "icon under stacks/gear"},
		{`classes = {`, `cards2={},classes = {`, "cards2"},
		{`charges=4`, `charges=0`, "positive ability charges"},
		{`refresh="fight"`, `refresh="day"`, "ability refresh"},
		{`action="rotate"`, `action="unknown"`, "unsupported die ability"},
		{`cost="any",charges=4`, `cost="any and any",charges=4`, "one die socket"},
		{`cost="any",charges=4`, `cost="charge:6",charges=4`, "one die socket"},
		{`cost="any",charges=4`, `cost="mark:ghost",charges=4`, "unknown reference"},
		{`turn={class="pugilist"`, `turn={class="shaman"`, "foreign class ability"},
		{`cards = {`, `cards = { bad={name="Bad",art="guard",cost="free",class="pugilist",reveal={"alien"}},alien={class="other",name="Alien",art="jab",cost="free"},`, "foreign class card"},
		{`rewards = {`, `rewards = { cross={cards={pugilist={"other"}}},`, "unknown reference"},
		{`rewards = {`, `rewards = { cross={cards={pugilist={},shaman={"wolf"}}},`, "one to three cards"},
		{`rewards = {`, `rewards = { cross={cards={pugilist={"wolf"},shaman={"wolf"}}},`, "foreign class card"},
		{`gloves={name="Studded glove", gear="glove"}`, `gloves={name="Two",cards={pugilist={"jab","guard"},shaman={"wolf"}}}`, "sells one card"},
		{`gloves={name="Studded glove", gear="glove"}`, `gloves={name="Two",gear="glove",cards={pugilist={"jab"},shaman={"wolf"}}}`, "can't add anything to a card"},
		{`rewards = {`, `rewards = { cross={name="X",mark="frost"},`, "rewards.cross mark: unknown reference frost"},
		{`rewards = {`, `rewards = { cross={name="X",enchant="keen"},`, "rewards.cross enchant: unknown reference keen"},
		{`rewards = {`, `rewards = { cross={name="X",binding="warm"},`, "rewards.cross binding: unknown reference warm"},
		{`rewards = {`, `bindings={warm={name="Warm",effects={{when="rolled",op="block",amount=1}}}}, rewards = { cross={name="X",mark="ember",binding="warm"},`, "not more than one"},
		{`rewards = {`, `rewards = { cross={name="X",carving={mark="ember"}},`, "carving: unknown field"},
		{`gloves={name="Studded glove", gear="glove"}`, `gloves={name="Studded glove",mark="ember",cards={pugilist={"jab"},shaman={"wolf"}}}`, "can't add anything to a card"},
		{`throne={name="The Bone King",`, `throne={name="The Bone King",reward="spark",`, "nobody gets the reward of a boss"},
		{`rewards = {`, `rewards = { cross={cards={pugilist={"jab","jab"},shaman={"wolf"}}},`, "different cards"},
		{`{"iron_guard","instinct"}`, `{"missing","instinct"}`, "unknown reference missing"},
		{`{"iron_guard","instinct"}`, `{"quick_jab","instinct"}`, "same class"},
		{`{"iron_guard","instinct"}`, `{"instinct","instinct"}`, "two different upgrades"},
		{`{"knockout","wild_swing"}`, `{"jab","wild_swing"}`, "can't be upgraded again"},
		{`gear = {`, `containers={a={name="A"}},gear = {`, "either slot or rows"},
		{`gear = {`, `containers={a={name="A",slot=true,rows={"#"}}},gear = {`, "either slot or rows"},
		{`gear = {`, `containers={a={name="A",rows={"##","#"}}},gear = {`, "equal rows"},
		{`gear = {`, `containers={a={name="A",rows={"#########"}}},gear = {`, "at most 8 by 8"},
		{`gear = {`, `containers={a={name="A",slot=true,accepts={"hat"}}},gear = {`, "no gear is the kind hat"},
		{`ring={`, `ring={shape={"#.",".#"},`, "joined shape"},
		{`ring={`, `ring={shape={".#"},`, "joined shape"},
		{`name="Iron ring",art="guard"`, `art="guard"`, "need a name"},
		{`gear = {`, `gear = {coin={name="Coin"},`, "an effect that players can read"},
		{`gear = {`, `auras={secret={hidden=true}},gear = {coin={name="Coin",effects={{when="turn",op="aura",aura="secret"}}},`, "an effect that players can read"},
		{`ability="turn"}`, `ability="turn",gear={"missing"}}`, "unknown reference missing"},
		{`ability="turn"}`, `ability="turn",containers={"missing"},inventory="bag"}`, "unknown reference missing"},
		{`ability="turn"}`, `ability="turn",inventory="bag"}`, "name an inventory window"},
		{`effects={{when="turn",op="block",amount=2}}`, `effects={{when="turn",effect="missing"}}`, "unknown reference missing"},
		{`effects={{when="turn",op="block",amount=2}}`, `effects={{when="turn",op="damage",amount=2}}`, "say who this reaches"},
		{`effects={{when="turn",op="block",amount=2}}`, `effects={{when="turn",op="damage",amount=2,to="target"}}`, "turn has no target"},
		{`effects={{when="turn",op="block",amount=2}}`, `effects={{when="turn",op="block",amount=2,to="everybody"}}`, "unknown value for to"},
		{`effects={{when="turn",op="block",amount=2}}`, `effects={{when="died",op="block",amount=2}}`, "died never happens to this kind of thing (gear)"},
		{`effects={{when="turn",op="block",amount=2}}`, `effects={{when="power",op="add",amount=2,to="self"}}`, "changes the hit itself"},
		{`effects={{when="turn",op="block",amount=2}}`, `effects={{when="turn",op="add",amount=2}}`, "add cannot run on turn"},
		{`gear = {`, `effects={ward={op="block",amount=2,script="thorns"}},gear = {`, "choose script or operation"},
		{`gear = {`, `effects={ward={op="roll",amount=1,die="missing"}},gear = {`, "unknown die missing"},
		{`gear = {`, `effects={ward={op="guard"}},gear = {`, "unknown operation guard"},
		{`moves={"crush","cleave"}`, `moves={"crush"},effects={{when="struck",script="thorns"}}`, "needs text"},
		{`effects={{when="turn",op="block",amount=2}}`, `effects={{when="turn",op="draw"}}`, "draw needs an amount"},
		{`effects={{when="turn",op="block",amount=2}}`, `effects={{when="turn",op="roll"}}`, "roll needs an amount"},
		{`effects={{when="turn",op="block",amount=2}}`, `effects={{when="turn",op="draw",amount=1,to="enemies"}}`, "draw always happens to the player"},
		{`effects={{when="turn",op="block",amount=2}}`, `effects={{when="turn",op="roll",amount=1,die="missing"}}`, "unknown die missing"},
		{`effects={{when="turn",op="block",amount=2}}`, `effects={{when="turn",op="draw",amount=1,die="bone"}}`, "only roll and grow can name a die"},
		{`effects={{when="turn",op="block",amount=2}}`, `effects={{when="turn",op="delay",amount=1,to="player"}}`, "only works on an enemy"},
		{`effects={{when="turn",op="block",amount=2}}`, `effects={{when="turn",op="delay",to="enemies"}}`, "delay needs an amount"},
		{`effects={{when="turn",op="block",amount=2}}`, `effects={{when="turn",op="interrupt",to="self"}}`, "only works on an enemy"},
		{`effects={{when="turn",op="block",amount=2}}`, `effects={{when="turn",op="dispel",amount=2,to="enemies"}}`, "dispel has no amount"},
		{`effects={{when="turn",op="block",amount=2}}`, `effects={{when="turn",op="block",amount=2,turns=1}}`, "only an aura or a die can last"},
		{`name="Bone die"`, ``, "need a name, so that players can tell it"},
		{`name="Bone die"`, `name="Bone die",marks={"ember"}`, "need six marks, one for each face"},
		{`name="Bone die"`, `name="Bone die",marks={"missing","","","","",""}`, "unknown reference missing"},
		{`name="Bone die"`, `name="Bone die",mark="missing"`, "unknown reference missing"},
		{`name="Bone die"`, `name="Bone die",binding="missing"`, "dice.bone binding: unknown reference missing"},
		{`marks = {`, `bindings={warm={effects={{when="played",op="block",amount=1}}}},marks = {`, "bindings.warm: need a name, and an effect that players can read"},
		{`marks = {`, `bindings={warm={name="Warm"}},marks = {`, "bindings.warm: need a name, and an effect that players can read"},
		{`marks = {`, `bindings={warm={name="Warm",effects={{when="turn",op="block",amount=1}}}},marks = {`, "turn never happens to this kind of thing (binding)"},
		{`name="Bone die"`, `name="Bone die",enchants={"missing"}`, "need six enchants, one for each face"},
		{`name="Bone die"`, `name="Bone die",enchants={"missing","","","","",""}`, "dice.bone enchants: unknown reference missing"},
		{`marks = {`, `enchants={sharp={effects={{when="played",op="block",amount=1}}}},marks = {`, "enchants.sharp: need a name, and holds=true or an effect that players can read"},
		{`marks = {`, `auras={secret={hidden=true}},enchants={sharp={name="Sharp",effects={{when="played",op="aura",aura="secret"}}}},marks = {`, "enchants.sharp: need a name, and holds=true or an effect that players can read"},
		{`marks = {`, `enchants={sharp={name="Sharp"}},marks = {`, "enchants.sharp: need a name, and holds=true or an effect that players can read"},
		{`marks = {`, `enchants={sharp={name="Sharp",effects={{when="rolled",op="block",amount=1}}}},marks = {`, "rolled never happens to this kind of thing (enchant)"},
		{`marks = {`, `enchants={sharp={name="Sharp",effects={{when="played",op="block",amount=1,every=2}}}},marks = {`, "an enchant can’t use every or limit"},
		{`marks = {`, `enchants={sharp={name="Sharp",effects={{when="played",op="block",amount=1,limit="turn"}}}},marks = {`, "an enchant can’t use every or limit"},
		{`marks = {`, `enchants={sharp={name="Sharp",effects={{when="held",op="block",amount=1}}}},marks = {`, "held never happens without holds=true"},
		{`marks = {`, `enchants={sharp={name="Sharp",holds=true,effects={{when="held",op="grow",amount=1}}}},marks = {`, "name a die for what’s left"},
		{`marks = {`, `enchants={sharp={name="Sharp",holds=true,effects={{when="held",op="grow",die="cinder",amount=1}}}},marks = {`, "what’s left can’t become cinder"},
		{`marks = {`, `enchants={sharp={name="Sharp",holds=true,effects={{when="held",op="grow",die="missing",amount=1}}}},marks = {`, "unknown die missing"},
		{`marks = {`, `enchants={sharp={name="Sharp",holds=true,effects={{when="held",op="grow",die="spirit",amount=7}}}},marks = {`, "amount must be from 0 to 6"},
		{`dice = {`, `enchants={sharp={name="Sharp",holds=true,effects={{when="held",op="grow",die="chip"}}}},dice = {chip={faces={1,2,3,4,5,6},name="Chip"},`, "grow needs an amount"},
		{`dice = {`, `enchants={sharp={name="Sharp",holds=true,effects={{when="played",op="grow",die="chip",amount=1}}}},dice = {chip={faces={1,2,3,4,5,6},name="Chip"},`, "grow cannot run on played"},
		{`marks = {`, `enchants={sharp={name="Sharp",holds=true,effects={{when="held",op="grow",die="spirit",amount=1,turns=2}}}},marks = {`, "only an aura or a die can last"},
		{`name="Jab"`, `name="Jab",effects={{when="held",op="block",amount=1}}`, "held never happens to this kind of thing (card)"},
		{`scripts = {`, `enchants={sharp={name="Sharp",holds=true,effects={{when="held",script="bad",to="player",text="x"}}}},scripts = {bad=function() return {op="grow",amount=1} end,`, "name a die for what’s left"},
		{`cost="any", damage=12`, `cost="any", cover="missing", damage=12`, "unknown reference missing"},
		{`ring={`, `ring={cards={"jab"},`, "only a card for every class"},
		{`ring={`, `ring={cards={"missing"},`, "unknown reference missing"},
		{`classes = {`, `rules={hand=6,maxhand=5},classes = {`, "hand must be from 1 to 5"},
		{`classes = {`, `rules={maxdice=11},classes = {`, "maxdice must be from 4 to 10"},
		{"cost=\"high\"", "cost=\"unknown\"", "unknown cost"},
		{`damage=12, bonus=5, mark="ember"`, `damage=12, mark="ember"`, "cards.jab: mark and bonus need each other"},
		{`damage=12, bonus=5, mark="ember"`, `damage=12, bonus=5`, "mark and bonus need each other"},
		{`damage=12, bonus=5, mark="ember"`, `block=12, bonus=5, mark="ember"`, "a bonus adds to damage"},
		{`cost="any", damage=12`, `cost="mark:wolf", damage=12`, "no die that pays for this card can show ember"},
		{`cost="any", damage=12`, `cost="free", damage=12`, "no die that pays for this card can show ember"},
		{`cost="any", damage=12`, `cost="any", rankbonus=4, damage=12`, "rankbonus and bonusranks need each other"},
		{`cost="any", damage=12`, `cost="any", bonusranks={1}, damage=12`, "rankbonus and bonusranks need each other"},
		{`cost="any", damage=12`, `cost="any", ranks={1,2}, bonusranks={3}, rankbonus=4, damage=12`, "never reaches rank 3"},
		{`cost="any", damage=12`, `cost="any", thenblock=4, damage=12`, "thenblock comes after reveal"},
		{`cost="any", block=10`, `cost="any", ranks={1}, block=10`, "needs no enemy can’t use ranks"},
		{`name="Cut", damage=7`, `name="Cut", damage=7, protection=50, duration=2`, "moves.cut: only a guard uses protection"},
		{`name="Cut", damage=7`, `name="Cut", damage=7, releases=true`, "nothing can stop this move"},
		{`name="Archer"`, `name=""`, "enemies.bow: need a name"},
		{`name="Shield wall"`, `name=""`, "encounters.line: need a name"},
		{`name="A spark"`, `name=""`, "rewards.spark: need a name"},
		{`name="The Gaol"`, `name=""`, "chapters.gaol: need a name"},
		{`title="Pugilist"`, `title=""`, "classes.pugilist: need a name, title"},
		{`name="Iron chest", reward`, `reward`, "rooms.hoard: chest needs name"},
		{`kind="camp",`, `kind="camp",price=3,`, "rooms.fire: camp doesn’t use price"},
		{`kind="camp",`, `kind="camp",encounter="line",`, "camp doesn’t use encounter"},
		{`kind="fight", text=`, `kind="fight", name="Skeletons", text=`, "fight doesn’t use name"},
		{`kind="camp",`, `kind="den",`, "unknown room kind den"},
		{`outcomes={"wares","line"}`, `outcomes={"wares","fire"}`, "a mystery can’t turn into fire"},
		{`limits={shop=1}`, `limits={boss=1}`, "invalid opening limit boss"},
		{`unknown={kind="mystery",outcomes={"wares","line"}}`, `unknown={kind="mystery",outcomes={"wares"}}`, "chapters.vault phase 2: no mystery can become a room that keeps the opening within its limits: shop = 1"},
		{"ability=\"turn\"", "ability=\"missing\"", "unknown reference"},
		{"opening={\"fight\",\"chest\",\"event\"}", "opening={\"fight\",\"chest\",\"chest\"}", "impossible opening"},
		{"opening={\"camp\"", "opening={\"fight\"", "offer Camp"},
		{"opening={\"fight\"", "opening={\"portal\"", "exit must start hidden"},
	} {
		check.ErrorIf(t, !strings.Contains(string(original), tc.old), "the test pack has no %q to change", tc.old)
		s := strings.Replace(string(original), tc.old, tc.new, 1)
		_, err := Load(fstest.MapFS{"core.lua": {Data: []byte(s)}})
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("expected %s, got %v", tc.want, err)
		}
	}
}

// None of these is a mistake: an enchant that only holds, a shared effect that
// its enchants complete, and a script that sometimes does nothing.
func TestGrowWaysThatWork(t *testing.T) {
	original, err := os.ReadFile("../testdata/core/core.lua")
	check.NoError(t, err)
	s := strings.NewReplacer(
		`dice = {`, `effects={swell={op="grow",die="chip"},swell2={op="grow",amount=2}},dice = {chip={faces={6,5,4,3,2,1},name="Chip"},`,
		`marks = {`, `enchants={still={name="Still",holds=true},one={name="One",holds=true,effects={{when="held",effect="swell",amount=1},{when="held",effect="swell2",die="chip"},{when="held",script="maybe",to="player",text="x"}}}},marks = {`,
		`scripts = {`, `scripts = {maybe=function(n,see) return {op="grow",die="chip",amount=#see.dice} end,`).Replace(string(original))
	_, err = Load(fstest.MapFS{"core.lua": {Data: []byte(s)}})
	check.NoError(t, err)
}

// Two tables can use the same name, so each message says which one it's about.
// They come in the same order each time.
func TestErrorsSayWhere(t *testing.T) {
	original, err := os.ReadFile("../testdata/core/core.lua")
	check.NoError(t, err)
	broken := strings.NewReplacer(`hp=15`, `hp=0`, `hp=18`, `hp=0`, `kind="camp",`, `kind="den",`, `name="Jab"`, `name=""`).Replace(string(original))
	want := "core.lua: cards.jab: missing name or art\n" +
		"core.lua: chapters.gaol phase 2: impossible opening with camp\n" +
		"core.lua: chapters.vault phase 2: impossible opening with camp\n" +
		"core.lua: enemies.bow: need a name, health, moves and art\n" +
		"core.lua: enemies.warrior: need a name, health, moves and art\n" +
		"core.lua: rooms.fire: unknown room kind den"
	for range 5 {
		_, err := Decode([]byte(broken))
		check.ErrorIf(t, err == nil || err.Error() != want, "got %v", err)
	}
}

// A script follows the same rules as an operation that you write down.
func TestScriptOperations(t *testing.T) {
	original, err := os.ReadFile("../testdata/core/core.lua")
	check.NoError(t, err)
	for _, tc := range [][3]string{
		{``, `{op="draw", amount=1}`, ``},
		{``, `{}`, ``},
		{``, `{op="delay", amount=2000}`, ``},
		{`to="target",`, `{op="draw", amount=1}`, `draw always happens to the player`},
		{``, `{op="roll", amount=1, die="missing"}`, `unknown die missing`},
		{``, `{op="draw", amount=1, turns=1}`, `only an aura or a die can last`},
		{``, `{op="interrupt", amount=1}`, `interrupt has no amount`},
	} {
		s := strings.NewReplacer(`script="thorns"`, tc[0]+`script="thorns"`, `{op="damage", amount=2}`, tc[1]).Replace(string(original))
		_, err := Decode([]byte(s))
		check.ErrorIf(t, (err == nil) != (tc[2] == "") || err != nil && !strings.Contains(err.Error(), tc[2]), "%q: %v", tc, err)
	}
	aim := strings.NewReplacer(`name="Guard", `, `name="Guard", effects={{when="played",script="thorns",text="x"}},`)
	_, err = Decode([]byte(aim.Replace(string(original))))
	check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), "its script needs a target"), "%v", err)
}

// An editor-visible action must resolve to a handler. Unknown operations
// are rejected even when called independently of the Lua loader.
func TestActionRegistry(t *testing.T) {
	seen := map[string]bool{}
	for _, a := range Actions() {
		if seen[a.Name] || (a.apply == nil) != (a.Kind == "modify") || a.Name == "" {
			t.Fatalf("duplicate or incomplete action %q", a.Name)
		}
		seen[a.Name] = true
	}
	if (Request{Op: "missing"}).Apply(nil) == nil {
		t.Fatal("unknown operation ignored")
	}
}

// Every moment says who can wait for it, and has words for each of them.
func TestHookRegistry(t *testing.T) {
	for _, h := range Hooks() {
		for _, kind := range strings.Fields(h.For) {
			oneOf(t, h.Name, kind, "card", "binding", "enchant", "gear", "aura", "enemy")
			words := map[string]string{"enemy": h.Foe, "aura": h.When + h.Foe}
			text, ok := words[kind]
			if !ok {
				text = h.When
			}
			check.ErrorIf(t, text == "", "%s has no words on %s", h.Name, kind)
		}
		oneOf(t, h.Name, h.Kind, "modify", "after")
		oneOf(t, h.Name, h.Enemy, "", "maybe", "dead")
		oneOf(t, h.Name, h.Paid, "", "yours", "its", "both")
		check.ErrorIf(t, h.Aimed && h.Enemy != "", "%s is aimed, so there's always an enemy", h.Name)
	}
}

func oneOf(t *testing.T, name, value string, known ...string) {
	t.Helper()
	check.ErrorIf(t, !slices.Contains(known, value), "%s: unknown value %q", name, value)
}

// Every kind of room leads somewhere, and only names fields that a room has.
func TestRoomKinds(t *testing.T) {
	var fields []string
	for _, f := range describe("Room", reflect.TypeFor[Room]()).Children {
		fields = append(fields, f.Key)
	}
	for _, k := range RoomKinds() {
		unknown := slices.DeleteFunc(strings.Fields(k.Uses), func(use string) bool { return slices.Contains(fields, use) })
		check.ErrorIf(t, len(unknown) > 0, "%s uses unknown fields %v", k.Name, unknown)
		check.ErrorIf(t, k.Label == "" || k.Fights && k.Opens == "", "incomplete kind %+v", k)
		check.ErrorIf(t, k.Hides && (k.Exit || k.Opens == ""), "a mystery can't turn into a %s", k.Name)
	}
}

// A find that no container can hold would be useless for good.
func TestEveryPieceHasAPlace(t *testing.T) {
	original, err := os.ReadFile("../testdata/core/core.lua")
	if err != nil {
		t.Fatal(err)
	}
	for rows, fits := range map[string]bool{`"##"`: false, `"#","#"`: false, `"##","##"`: true, `"#.","##"`: true} {
		s := strings.Replace(string(original), `ability="turn"}`, `ability="turn",containers={"a"},inventory="bag"}`, 1)
		s = strings.Replace(s, `ring={`, `ring={shape={".#","##"},`, 1)
		s = strings.Replace(s, "gear = {", "containers={a={name=\"A\",rows={"+rows+"}}},gear = {", 1)
		_, err := Load(fstest.MapFS{"core.lua": {Data: []byte(s)}})
		if fits != (err == nil) || !fits && !strings.Contains(err.Error(), "nowhere to put ring") {
			t.Errorf("rows %s: %v", rows, err)
		}
	}
}
