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
		Opens: DelveKind(d.text("opens")), ID: DelveCardID(d.id), Name: d.text("name"), Kind: DelveKind(d.text("kind")), Becomes: DelveCardID(d.text("becomes")), Says: d.text("text"), own: d.signsIn("signs"),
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
	d.reject(k.Opens != "" && !slices.Contains(delveKinds, k.Opens), "unknown onward kind %q", k.Opens)
}

// readMoments reads a card's hooks: what happens at each moment, as a list or a function.
func (in *interpreter) readMoments(d *definition, k *DelveCardKind) {
	k.onReach, k.onPast = in.readHappenings(d, "on_reach"), in.readHappenings(d, "on_past")
	k.onHeld = in.readRowList(d, "on_held", rowDeed.notToACard)
	k.onDescend = in.readRowList(d, "on_descend", rowDeed.notToACard)
	k.onNextFight = in.readRowList(d, "on_next_fight", func(r rowDeed) bool { return r.name != "apply" })
	k.onClaim, k.appears = in.callback(d, "on_claim"), in.callback(d, "appears")
}

// checkContents makes sure it only has what goes with its kind.
func (k DelveCardKind) checkContents(d *definition) {
	k.checkWho(d)
	d.reject((k.Kind == Prize) != (k.onClaim != nil), "on_claim is for prizes, and they need it")
	d.reject((k.onClaim != nil) != (k.Says != ""), "text is for prizes, and they need it, because a function can't be described. Everything else is written from what it does")
	d.reject(k.Kind != Monsters && (k.appears != nil || k.Classes != nil), "appears and classes are for monsters")
	d.reject(k.onReach != nil && k.fights(), "on_reach isn't for a %s, because you never reach one without a fight", k.Kind)
	d.reject(k.onNextFight != nil && k.StandsFor == "", "on_next_fight needs stands_for")
}

// A monster needs a team at every alert tier. Higher tiers reuse the last
// team if there are fewer teams than tiers. Keepers always have two escorts.
func (k DelveCardKind) checkWho(d *definition) {
	gains := countIf(k.Kind == Monsters, TopLevel-1)
	d.reject((len(k.Teams) > 0) != (k.Kind == Monsters), "a monster needs teams and only monsters have them")
	d.reject(k.Kind == KeeperCard && len(k.KeeperTeam) == 0, "a Keeper needs enemies")
	d.reject(len(k.gains) != gains, "gains needs %d lists for a %s, one for each level after the first", gains, k.Kind)
}

func (in *interpreter) readStop(d *definition) StopKind {
	k := StopKind{ID: StopID(d.id), Name: d.text("name"), Says: d.text("text"), Guard: DelveCardID(d.text("guard")), Quiet: d.flag("quiet"), own: d.signsIn("signs"),
		onArrive: in.readFinds(d, "on_arrive", true), onOpen: in.readFinds(d, "on_open", false),
		Offers: in.readOffers(d), Picks: d.number("picks", 1), OneOf: ids[StopID](d.list("one_of"))}
	k.Down = doing(k.onArrive, goesDown)
	k.checkStop(d)
	return k
}

func (k StopKind) checkStop(d *definition) {
	d.reject(k.opens() && k.finds(k.onOpen, 1) == "", "on_open needs something to find")
	d.reject(k.Quiet && k.Guard != "", "nobody guards a quiet stop")
	d.reject(k.Picks > 0 && len(k.Offers) == 0, "picks is how many offers you can take, so it needs offers")
	d.reject(len(k.OneOf) > 0 && len(k.Offers) > 0, "it can have offers or one_of, but not both")
}

func (in *interpreter) readPair(d *definition) Pair {
	d.need("cards", "on", "gives")
	p := Pair{id: d.id, Name: d.text("name"), Cards: ids[DelveCardID](d.list("cards")), On: DelveCardID(d.text("on"))}
	grants := in.readRowList(d, "gives", func(r rowDeed) bool { return r.on != theyHave || r.leader })
	d.reject(len(grants) != 1, "gives needs exactly one apply grant")
	if len(grants) == 1 {
		r := grants[0]
		d.reject(r.n.At(1) == 0, "gives needs a positive grant at level 1")
		p.Gives = r.gives(r.n.At(1), p.Name)
	}
	d.reject(len(p.Cards) != 2 || !slices.Contains(p.Cards, p.On), "cards should be two, and on should be one of them")
	return p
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
	d.need("text", "keeper", "equipment", "levels", "on_win", "on_notice")
	p := DelvePlan{ID: d.id, Name: d.text("name"), Text: d.text("text"), Keeper: DelveCardID(d.text("keeper")),
		Loot: readLoot(d), Fights: in.readFights(d), debug: d.debug, onWin: in.callback(d, "on_win"), onNotice: in.callback(d, "on_notice")}
	for _, level := range d.records("levels", "level") {
		level.need("deck", "map")
		read := DelveLevel{Deck: ids[DelveCardID](level.list("deck"))}
		if m := level.record("map"); m != nil {
			read.Map = readMapPlan(m)
			m.finish()
		}
		p.Levels = append(p.Levels, read)
		level.finish()
	}
	return p
}

// checkStop makes sure that everything a stop mentions exists.
func (in *interpreter) checkStop(k StopKind) error {
	if err := in.haveDelveCards(k.Guard); err != nil {
		return err
	}
	other, stray := find(k.OneOf, func(other StopID) bool { return in.stops[other].ID == "" || len(in.stops[other].OneOf) > 0 })
	return invalidIf(stray, "%q can't be one_of these, because it has to be a stop that isn't", other)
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
	if len(c.delveCards[p.Keeper].KeeperTeam)+StairHand > mostRanked {
		return fmt.Errorf("keeper %q leaves no space for forced enemies", p.Keeper)
	}
	return c.checkLevels(p)
}

func (c content) checkLevels(p DelvePlan) error {
	if len(p.Loot.Finds) == 0 {
		return fmt.Errorf("no equipment to find")
	}
	if err := c.haveItems(p.Loot.Finds); err != nil {
		return err
	}
	for i, level := range p.Levels {
		if err := c.haveDelveCards(level.Deck...); err != nil {
			return fmt.Errorf("level %d: %w", i+1, err)
		}
		if err := c.checkMap(level.Map); err != nil {
			return fmt.Errorf("level %d's map: %w", i+1, err)
		}
	}
	return nil
}

// An appearance hook borrows a ready interpreter. Running this during
// interpreter construction would recursively build another interpreter.
func (c content) checkStairs() error {
	for _, p := range c.delves {
		for level, pack := range p.Levels {
			if err := c.checkStairDeck(pack.Deck); err != nil {
				return fmt.Errorf("%s, level %d: %w", p.ID, level+1, err)
			}
		}
	}
	return nil
}

// checkStairDeck proves refills can supply each hand kind and every
// required outlet at every alert tier. No deal relies on a lucky reroll.
func (c content) checkStairDeck(deck []DelveCardID) error {
	for _, id := range deck {
		if !c.delveCards[id].dealable() {
			return fmt.Errorf("cannot deal %q on the stair", id)
		}
	}
	for alert := 0; alert <= mostSeen; alert++ {
		if err := c.checkOutlets(deck, alert); err != nil {
			return err
		}
	}
	return nil
}

func (c content) checkOutlets(deck []DelveCardID, alert int) error {
	available := map[DelveKind]bool{}
	needed := map[DelveKind]bool{Monsters: true}
	for _, id := range deck {
		k := c.delveCards[id]
		if !k.Appears(alert) {
			continue
		}
		if k.Opens == "" {
			available[k.Kind] = true
		} else {
			needed[k.Opens] = true
		}
	}
	return verifyKinds(available, needed, alert)
}

func verifyKinds(available, needed map[DelveKind]bool, alert int) error {
	for _, kind := range delveKinds {
		if needed[kind] && !available[kind] {
			return fmt.Errorf("missing unrestricted %s at alert %d", kind, alert)
		}
	}
	return invalidIf(len(available) < 2, "missing a non-monster at alert %d", alert)
}

// haveDelveCards says which card is missing, if any are. One that was left out
// isn't missing.
func (c content) haveDelveCards(ids ...DelveCardID) error {
	id, missing := lacking(ids, func(id DelveCardID) bool { _, ok := c.delveCards[id]; return id == "" || ok })
	return invalidIf(missing, "there's no delve card called %q", id)
}
