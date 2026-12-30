package sim

import (
	"fmt"
	"slices"

	lua "github.com/yuin/gopher-lua"
)

// levels reads one number for each level a card can reach, or nothing.
func (d *definition) levels(field string) Levels {
	t, ok := d.get(field, lua.LTTable).(*lua.LTable)
	if !ok {
		return Levels{}
	}
	d.checkList(t, field)
	var all Levels
	if t.Len() != len(all) {
		d.fail("%s needs a number for each of %d levels", field, len(all))
		return all
	}
	for i := range all {
		n, ok := whole(t.RawGetInt(i + 1))
		d.reject(!ok || n < 0, "%s should be whole numbers, 0 or more", field)
		all[i] = n
	}
	return all
}

func (in *interpreter) readDelveCard(d *definition) DelveCardKind {
	k := DelveCardKind{
		Art: stackArt(d), tiers: readPrizeTiers(d),
		ID: DelveCardID(d.id), Name: d.text("name"), Kind: DelveKind(d.text("kind")), Hidden: d.flag("hidden"), Elite: d.flag("elite"), Becomes: DelveCardID(d.text("becomes")), Says: d.text("text"), own: d.signsIn("signs"),
		gains: in.readGains(d),
		Items: d.levels("items"), Collars: d.levels("collars"),
		StandsFor: CardID(d.text("stands_for")), Classes: ids[ClassID](d.list("classes")), debug: d.debug,
	}
	// Build the reverse mapping in declaration order. Two board results
	// for one standing card would make replays depend on map iteration.
	if id := k.StandsFor; id != "" {
		if in.standingCards == nil {
			in.standingCards = map[CardID]DelveCardID{}
		}
		if prior, ok := in.standingCards[id]; ok {
			d.fail("stands_for %q already belongs to %q", id, prior)
		}
		in.standingCards[id] = k.ID
	}
	d.need("kind")
	d.reject(!slices.Contains(delveKinds, k.Kind), "there's no kind called %q", k.Kind)
	d.reject(k.Kind == Stopping, "use delve_stop for a stop")
	in.readMoments(d, &k)
	if teams := d.lists("enemies"); len(teams) > 0 {
		d.reject(k.Kind != KeeperCard || len(teams) != 1 || len(teams[0]) != keeperSize, "enemies needs a single Keeper team of %d", keeperSize)
		k.KeeperTeam = ids[EnemyID](teams[0])
	}
	k.readTeams(d)
	k.checkContents(d)
	return k
}

// readTeams bounds each themed encounter before rank placement.
func (k *DelveCardKind) readTeams(d *definition) {
	for _, team := range d.lists("teams") {
		d.reject(len(team) < 2 || len(team) > 3, "teams need two or three enemies")
		k.Teams = append(k.Teams, ids[EnemyID](team))
	}
}

// readMoments reads a card's hooks: what happens at each moment, as a list or a function.
func (in *interpreter) readMoments(d *definition, k *DelveCardKind) {
	k.onReach, k.onPast = in.readHappenings(d, "on_reach"), in.readHappenings(d, "on_past")
	k.onNextFight = in.readRowList(d, "on_next_fight", func(r rowDeed) bool { return r.name != "apply" })
	k.onClaim, k.appears = in.callback(d, "on_claim"), in.callback(d, "appears")
}

// checkContents makes sure it only has what goes with its kind.
func (k DelveCardKind) checkContents(d *definition) {
	d.reject(len(k.tiers) > 0 && k.Kind != Prize, "tiers are only for a prize")
	k.checkWho(d)
	d.reject((k.Kind == Prize) != (k.onClaim != nil), "on_claim is for prizes, and they need it")
	d.reject((k.onClaim != nil) != (k.Says != "" || len(k.tiers) > 0), "text is for prizes, and they need it or tiers, because a function can't be described. Everything else is written from what it does")
	d.reject(k.Kind != Monsters && (k.appears != nil || k.Classes != nil), "appears and classes are for monsters")
	d.reject(k.onReach != nil && k.fights(), "on_reach isn't for a %s, because you never reach one without a fight", k.Kind)
	d.reject(k.onNextFight != nil && k.StandsFor == "", "on_next_fight needs stands_for")
}

// A monster needs a team at every alert tier. Higher tiers reuse the last
// team if there are fewer teams than tiers. Keepers always have two escorts.
func (k DelveCardKind) checkWho(d *definition) {
	known := k.Kind == Monsters && !k.Hidden
	gains := countIf(known, TopLevel-1)
	d.reject(k.Hidden && (k.Kind != Monsters || k.Classes != nil || k.Becomes != ""), "hidden is for a monster that turns into another one, so it can't have classes or becomes")
	d.reject(k.Elite && !k.Hidden, "elite is for a hidden one. Give any other elite its classes")
	d.reject((len(k.Teams) > 0) != known, "a monster needs teams and only monsters have them, unless it's hidden")
	d.reject(k.Kind == KeeperCard && len(k.KeeperTeam) == 0, "a Keeper needs enemies")
	d.reject(len(k.gains) != gains, "gains needs %d lists for a %s, one for each level after the first", gains, k.Kind)
}

// readLoot reads what equipment there is, and how you make it better.
func readLoot(d *definition) Loot {
	var l Loot
	if t := d.record("equipment"); t != nil {
		t.need("finds", "choices", "owned", "copies", "salvage")
		l = Loot{Finds: ids[CardID](t.list("finds")), Choices: t.number("choices", 1), Owned: t.number("owned", 0), Copies: t.number("copies", 2), Salvage: t.number("salvage", 0)}
		t.finish()
	}
	return l
}

func (in *interpreter) readDelve(d *definition) DelvePlan {
	d.need("text", "keeper", "equipment", "levels", "on_win", "on_notice", "stacks")
	p := DelvePlan{ID: d.id, Name: d.text("name"), Text: d.text("text"), Keeper: DelveCardID(d.text("keeper")),
		Stacks: readStackPlan(d.record("stacks")),
		Loot:   readLoot(d), Fights: in.readFights(d), Early: readEarly(d), debug: d.debug, onWin: in.callback(d, "on_win"), onNotice: in.callback(d, "on_notice")}
	for _, level := range d.records("levels", "level") {
		p.Levels = append(p.Levels, DelveLevel{Meets: ids[DelveCardID](level.list("meets")), LedBy: ids[DelveCardID](level.list("led_by"))})
		level.finish()
	}
	return p
}

func (c content) checkDelveCard(k DelveCardKind) error {
	if err := c.haveDelveCards(k.Becomes); err != nil {
		return err
	}
	if id, stray := find(k.Classes, func(id ClassID) bool { _, ok := c.class(id); return !ok }); stray {
		return fmt.Errorf("there's no class called %q", id)
	}
	fighters := slices.Concat(k.KeeperTeam, slices.Concat(k.Teams...))
	if e, stray := find(fighters, func(e EnemyID) bool { _, ok := c.enemies[e]; return !ok }); stray {
		return fmt.Errorf("there's no enemy called %q", e)
	}
	return invalidIf(k.StandsFor != "" && c.cards[k.StandsFor].stands == nil, "%q isn't a card that stands in the line", k.StandsFor)
}

func (c content) checkDelve(p DelvePlan) error {
	if err := c.haveDelveCards(p.Keeper); err != nil {
		return err
	}
	if c.delveCards[p.Keeper].Kind != KeeperCard {
		return fmt.Errorf("%q isn't a keeper", p.Keeper)
	}
	if len(p.Loot.Finds) == 0 {
		return fmt.Errorf("no equipment to find")
	}
	if err := c.haveItems(p.Loot.Finds); err != nil {
		return err
	}
	return c.checkEncounters(p)
}

// An appearance hook borrows a ready interpreter. Running this during
// interpreter construction would recursively build another interpreter.
func (c content) checkAppearances() error {
	return checkEach(c.delves, func(p DelvePlan) error {
		if err := c.checkStacks(p); err != nil {
			return fmt.Errorf("%s: %w", p.ID, err)
		}
		return nil
	})
}

// haveDelveCards says which card is missing, if any are. One that was left out
// isn't missing.
func (c content) haveDelveCards(ids ...DelveCardID) error {
	id, missing := lacking(ids, func(id DelveCardID) bool { _, ok := c.delveCards[id]; return id == "" || ok })
	return invalidIf(missing, "there's no delve card called %q", id)
}
