package main

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing/fstest"

	"knifedrop/sim"
)

// The client sends stable action keys. A changed draft can remove a legal
// choice, so replaying a button index could silently play a different card.
// Replaying from a seed makes undo and comparison independent of live saves.
type trialSetup struct {
	EnemyHolder, EnemyStatus bool
	Health, TargetHealth     int
	Hand                     []sim.CardID
	Enemy                    sim.EnemyID
	Status                   sim.AuraID
	Stacks                   int
	Steps                    []string
}

type trialView struct {
	AbilityKeys                                   []string
	Ability, AbilityText                          string
	HandSize, BonusCards                          int
	AbilityLeft                                   int
	Targeted                                      bool
	Testing                                       string // actual fixture carrying the rule, independent of its save destination
	Health, Block, Round, Enemy, Protection, Dice int
	Outcome                                       sim.Outcome
	Facts                                         sim.TurnFacts
	Trace                                         []sim.RuleStep
	Steps, Hidden                                 []string
	Options                                       []trialOption
}

type trialOption struct {
	Ability                           bool
	ExtraCards                        int
	Details                           []string
	Label, Key                        string
	Cost                              string
	Damage, Block, Protection, Health int
	Trace                             []sim.RuleStep
	command                           sim.Command
}

const sandboxAura sim.AuraID = "debug_effect_trial"

// workshopClass is who tries things out. They roll the same every time, so a trial plays the same whatever you change.
const workshopClass = "debug_workshop"

var workshopDice = slices.Repeat([]sim.OwnDie{{Kind: "debug_same_die"}}, 5)

var testOpponents = []sim.EnemyID{"debug_target", "debug_skeleton", "debug_ogre"}
var testHand = []sim.CardID{"debug_tap", "debug_volley", "debug_pause"}

func (w effectWorkspace) try(b *builder, req workshopRequest) (*trialView, error) {
	// A custom hook may require a specific owner. Validate tag changes
	// against the catalog without inventing a trial binding for it.
	if req.TagsOnly {
		return nil, nil
	}
	base, extra, err := w.trialFiles(b)
	if err != nil {
		return nil, err
	}
	// Bind unattached drafts to the test player for this fight alone. When
	// trying a card or item, install the effect on the equivalent debug owner.
	if err := req.bindAbility(w.catalog, extra); err != nil {
		return nil, err
	}
	status := req.statusForTrial()
	testing, err := trialBinding(extra, req, status)
	if err != nil {
		return nil, err
	}
	cat, err := sim.Compile(base, extra)
	if err != nil {
		return nil, err
	}
	return req.startTrial(cat, status, testing)
}

// Trial assignments may replace a fixture. Clone the overlay map so
// substitutions never make it into the source preview or transaction.
func (w effectWorkspace) trialFiles(b *builder) (fs.FS, fstest.MapFS, error) {
	if w.debug {
		return w.base, maps.Clone(w.files), nil
	}
	extra := fstest.MapFS{}
	dir := os.DirFS(filepath.Join(b.home, "scenarios/content"))
	return w.files, extra, copyDebug(dir, extra)
}

// A game workspace only acquires the test fixtures after loading extra.
func (req workshopRequest) startTrial(cat *sim.Catalog, status sim.AuraID, testing string) (*trialView, error) {
	// A newly authored status only exists in the compiled trial catalog.
	if status != "" {
		testing = status.Kind(cat).Name
	} else if testing == "" {
		testing = ownerOption(cat, req.Attach.Kind, trialOwners[req.Attach.Kind]).Name
	}
	if req.Trial.EnemyHolder && sandboxAura.Known(cat) {
		status = sandboxAura
		testing = "test enemy"
	}
	// A reopened aura carries its reactions in the catalog, even when
	// the draft itself only edits duration or visibility.
	fresh := status != "" && status.Kind(cat).ReactsOnGain()
	fresh = fresh || slices.ContainsFunc(req.Draft.Groups, func(g reaction) bool { return g.When == "on_applied" })
	return req.Trial.run(cat, status, testing, req.Draft.Quick, fresh)
}

func copyDebug(dir fs.FS, files fstest.MapFS) error {
	return fs.WalkDir(dir, ".", func(name string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() || filepath.Ext(name) != ".lua" {
			return err
		}
		data, err := fs.ReadFile(dir, name)
		files[name] = &fstest.MapFile{Data: data}
		return err
	})
}

var trialOwners = map[string]string{"class": workshopClass, "item": "debug_jacket", "card": "debug_tap", "adventurer": "debug_tester"}

// A saved effect on the fixture must not gain a second, global attachment
// when the designer reopens it without choosing a new owner.
func boundInTrial(files fstest.MapFS, id string) ([]string, error) {
	var names []string
	for _, kind := range slices.Sorted(maps.Keys(trialOwners)) {
		blocks, err := findBlocks(files, kind)
		if err != nil {
			return nil, err
		}
		names = append(names, fixtureNames(blocks, kind, trialOwners[kind], id)...)
	}
	return names, nil
}

// A shared rule can already be on more than one test card.
func fixtureNames(blocks map[string]block, kind, owner, id string) []string {
	var names []string
	ids := []string{owner}
	if kind == "card" {
		ids = nil
		for _, card := range testHand {
			ids = append(ids, string(card))
		}
	}
	for _, key := range ids {
		list, _ := attached(blocks[key], kind)
		if slices.ContainsFunc(list, func(s strength) bool { return s.ID == id }) {
			names = append(names, unquoted(blocks[key].value("name")))
		}
	}
	return names
}

func (req workshopRequest) statusForTrial() sim.AuraID {
	if req.Draft.Status != nil {
		return sim.AuraID(req.Draft.Status.ID)
	}
	switch req.Attach.Kind {
	case "new_status":
		return sim.AuraID(req.Draft.ID)
	case "aura":
		return sim.AuraID(req.Attach.ID)
	}
	return ""
}

func trialBinding(files fstest.MapFS, req workshopRequest, status sim.AuraID) (string, error) {
	if req.Draft.Quick != nil {
		return req.Draft.Name, nil
	}
	if status != "" {
		return "", nil
	}
	a := req.Attach
	if a.Strength == 0 {
		a.Strength = 1
	}
	bound, err := boundInTrial(files, req.Draft.ID)
	if err != nil || len(bound) > 0 {
		return strings.Join(bound, ", "), err
	}
	target := trialOwners[a.Kind]
	if target != "" {
		a.ID = target
		return "", attach(files, a, req.Draft.ID)
	}
	appendDefinition(files, "trial.lua", fmt.Sprintf(`aura { id = "%s", name = "Draft", effects = { %s = %d } }`, sandboxAura, req.Draft.ID, a.Strength))
	return "test player passive", nil
}

func (s trialSetup) validate(cat *sim.Catalog) error {
	if s.Health < 1 || s.Health > 50 || s.TargetHealth < 1 || s.TargetHealth > 100 {
		return errors.New("check the starting health")
	}
	if len(s.Steps) > 50 || len(s.Hand) < 1 || len(s.Hand) > 5 {
		return errors.New("use one to five test cards and up to 50 steps")
	}
	return s.validateContent(cat)
}

func (s trialSetup) validateContent(cat *sim.Catalog) error {
	if !slices.Contains(testOpponents, s.Enemy) {
		return errors.New("select a test enemy")
	}
	for _, id := range s.Hand {
		if !slices.Contains(testHand, id) {
			return errors.New("select a workshop card")
		}
	}
	if s.Status != "" && (!slices.Contains(cat.AuthorableAuras(), s.Status) || s.Stacks < 1 || s.Stacks > 99) {
		return errors.New("choose a known starting status and 1 to 99 stacks")
	}
	return nil
}

func (s trialSetup) run(cat *sim.Catalog, status sim.AuraID, testing string, quick *quickAction, fresh bool) (*trialView, error) {
	if err := s.validate(cat); err != nil {
		return nil, err
	}
	setup := s.setup(cat, quick)
	enemy := cat.NewEnemy(s.Enemy, 0)
	enemy.Health = min(s.TargetHealth, enemy.Health)
	view := &trialView{Testing: testing}
	if quick != nil && quick.Kind == "class" {
		a := cat.As(setup.Adventurer, setup.Class)
		view.AbilityKeys, _ = cat.CaptionKeys(a.Active)
		view.Testing, view.Ability, view.AbilityText, view.Targeted = setup.Class.Kind(cat).Name, a.AbilityName, a.Ability, a.Active.Targeted
	}
	trial := sim.Trial{Trace: &view.Trace, EnemyHolder: s.EnemyHolder}
	if fresh {
		if sandboxAura.Known(cat) {
			status = sandboxAura
			setup.Lasting = nil
		}
		trial.Grant, status = status, ""
	}
	trial.Opening = s.opening(status)
	f := trial.Fight(cat, 42, setup, []sim.Enemy{enemy})
	f.TraceRules(nil)
	return view.replay(f, s.Steps)
}

func (view *trialView) replay(f *sim.Fight, steps []string) (*trialView, error) {
	for i, key := range steps {
		choices := trialChoices(f)
		n := slices.IndexFunc(choices, func(o trialOption) bool { return o.Key == key })
		if n < 0 {
			return nil, fmt.Errorf("step %d changed, restart the trial", i+1)
		}
		view.Trace = nil
		f.TraceRules(&view.Trace)
		if _, err := f.Apply(choices[n].command); err != nil {
			return nil, err
		}
		f.TraceRules(nil)
		view.Steps = append(view.Steps, choices[n].Label)
	}
	view.Health, view.Block, view.Round = f.Health, f.Block, f.Round
	view.Protection, view.Enemy, view.Outcome, view.Facts = f.Stacks(sim.You, "protection"), remaining(f), f.Outcome, f.Facts()
	view.AbilityLeft, view.Dice = f.AbilityLeft(), len(f.Dice)
	view.HandSize, view.BonusCards = len(f.Hand), bonusCards(f)
	view.Hidden = hiddenStatuses(f)
	view.Options = trialChoices(f)
	for i := range view.Options {
		view.Options[i].preview(f)
	}
	return view, nil
}

func bonusCards(f *sim.Fight) int {
	n := 0
	for _, card := range f.Hand {
		if card.Bonus(f.Catalog) {
			n++
		}
	}
	return n
}

func remaining(f *sim.Fight) int {
	n := 0
	for _, e := range f.Enemies {
		n += e.Health
	}
	return n
}

// Follow the trial opponent after a push. Untargeted actions keep the
// default rank so they replay exactly as they would in the game.
func trialTarget(f *sim.Fight, c sim.Command) sim.Rank {
	if len(f.Enemies) != 1 {
		return 0
	}
	aim := false
	switch c.Kind {
	case sim.PlayCard:
		aim = f.Kind(sim.CardByNumber(f.Hand, c.Num)).Targeted
	case sim.Activate:
		aim = sim.CardByNumber(f.Equipped, c.Num).Kind(f.Catalog).Gear.Active.Targeted
	case sim.UseAbility:
		aim = f.Who().Active.Targeted
	}
	if aim {
		return f.Enemies[0].At
	}
	return 0
}

func trialChoices(f *sim.Fight) []trialOption {
	var options []trialOption
	add := func(c sim.Command, name string) {
		c.Target = trialTarget(f, c)
		c = f.Suggest(c)
		if f.Check(c) == nil {
			key := fmt.Sprint(c.Kind)
			if c.Kind == sim.PlayCard {
				card := sim.CardByNumber(f.Hand, c.Num)
				key = fmt.Sprintf("%s/%s/%d", key, card.ID, card.Num)
			}
			options = append(options, trialOption{Label: name, command: c, Key: key})
		}
	}
	for _, c := range f.Hand {
		add(sim.Command{Kind: sim.PlayCard, Num: c.Num}, c.Kind(f.Catalog).Name)
	}
	add(sim.Command{Kind: sim.UseAbility}, "Use ability")
	for _, c := range f.Equipped {
		label := "Activate " + strings.TrimPrefix(c.Kind(f.Catalog).Name, "Test ")
		add(sim.Command{Kind: sim.Activate, Num: c.Num}, label)
	}
	add(sim.Command{Kind: sim.EndTurn}, "End turn")
	return options
}

// A full command includes payment, repeats, final hits and automatic turn
// changes. No live command, random source or cached score is modified.
func (o *trialOption) preview(f *sim.Fight) {
	g := f.Copy(0)
	if o.command.Kind == sim.PlayCard {
		o.Cost = g.DiceCostAt(sim.CardByNumber(g.Hand, o.command.Num), o.command.Target).String()
	}
	g.TraceRules(&o.Trace)
	events, err := g.Apply(o.command)
	if err != nil {
		return
	}
	o.Ability = o.command.Kind == sim.UseAbility
	if o.Ability {
		o.ExtraCards = max(0, len(g.Hand)-len(f.Hand))
	}
	o.Details = actionDetails(f, g, events)
	o.Damage = remaining(f) - remaining(g)
	o.Block, o.Health = g.Block, g.Health
	o.Protection = g.Stacks(sim.You, "protection")
}

// Use the actual item or ability under edit, not an extra trial passive.
func (s trialSetup) setup(cat *sim.Catalog, quick *quickAction) sim.Setup {
	setup := sim.Setup{Health: s.Health, MaxHealth: 50, Class: workshopClass, Adventurer: "debug_tester", Dice: workshopDice, Deck: s.Hand, Equipped: []sim.CardID{"debug_jacket"}}
	if quick != nil {
		if quick.Kind == "item" {
			setup.Equipped = []sim.CardID{sim.CardID(quick.Owner)}
		} else {
			setup.Class = sim.ClassID(quick.Owner)
			// The opening hand otherwise empties the five-card fixture,
			// making a draw ability appear to do nothing on turn one.
			setup.Deck = slices.Repeat(s.Hand, 2)
		}
	}
	if !s.EnemyHolder && sandboxAura.Known(cat) {
		setup.Lasting = []sim.Lasting{sim.ForTheRun(sandboxAura)}
	}
	return setup
}

// Test enemy-held reactions on a real opponent, before play begins.
func (s trialSetup) opening(status sim.AuraID) sim.OpeningAuras {
	opening := sim.OpeningAuras{Auras: make([][]sim.AuraStack, 1)}
	add := func(enemy bool, stack sim.AuraStack) {
		if enemy {
			opening.Auras[0] = append(opening.Auras[0], stack)
		} else {
			opening.Yours = append(opening.Yours, stack)
		}
	}
	if s.Status != "" {
		add(s.EnemyStatus, sim.AuraStack{Aura: s.Status, Stacks: s.Stacks})
	}
	if status != "" && (s.Status != status || s.EnemyStatus != s.EnemyHolder) {
		add(s.EnemyHolder, sim.AuraStack{Aura: status, Stacks: 1})
	}
	return opening
}
