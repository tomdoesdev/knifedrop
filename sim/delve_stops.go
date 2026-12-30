package sim

// A stop is a card on the board that has something for you, such as a merchant or a camp. You get to
// it by walking there, like any other card, and it's your choice what to take.

type StopID string

// StopKind describes a stop. readStop validates its Lua fields.
type StopKind struct {
	ID       StopID
	Name     string
	Art      string
	Merchant bool // keep this stock on the table until the player passes

	Says string // what it's for, if that isn't clear from what happens there

	Offers  []Offer
	Picks   int      // how many offers you can take, or 0 for as many as you like
	OneOf   []StopID // what it could turn out to be when you get there
	FromRow int      // the lowest row it can be dealt on, or 0 for any

	own      ownSigns // what it's for, if what happens there doesn't say
	onArrive []rowDeed
}

func (id StopID) kind(cat *Catalog) StopKind { return lookup(cat.stops, id, "delve stop") }

func (id StopID) Known(cat *Catalog) bool { _, ok := cat.stops[id]; return ok }

// Stops is everywhere you could stop.
func (cat *Catalog) Stops() []StopKind {
	return project(every(cat.stops), func(id StopID) StopKind { return id.Kind(cat) })
}

// card is what a stop looks like on the board. They share an ID, so a dungeon can deal it like any other.
func (k StopKind) card(debug bool) DelveCardKind {
	return DelveCardKind{ID: DelveCardID(k.ID), Name: k.Name, Art: k.Art, Kind: Stopping, FromRow: k.FromRow, debug: debug}
}

// stopAt is for when you've got there. A look ahead doesn't say what it turns out to be.
func (v *delver) stopAt(c *DelveCard) {
	k := StopID(c.ID).kind(v.Catalog)
	v.happen(k.onArrive, c.Level, passing{from: k.Name})
	if v.looking {
		return
	}
	if len(k.OneOf) > 0 {
		k = pickOne(v.luck(), k.OneOf).kind(v.Catalog)
		v.emit(Event{Kind: StopReached, Name: k.Name})
		v.happen(k.onArrive, c.Level, passing{from: k.Name})
	}
	v.openVisit(k)
}

// checkVisit makes sure that you're only at a stop while you're on your way.
func (d *Delve) checkVisit() error {
	walking := d.Phase == Walking || d.Phase == Choosing && d.Resume == Walking
	if d.Visit != nil && !walking {
		return errStairSave
	}
	return d.Visit.check(d.Catalog)
}

func (k StopKind) checkStop(d *definition) {
	d.reject(k.Merchant && len(k.Offers) == 0, "a merchant needs offers")
	d.reject(k.Picks > 0 && len(k.Offers) == 0, "picks is how many offers you can take, so it needs offers")
	d.reject(len(k.OneOf) > 0 && len(k.Offers) > 0, "it can have offers or one_of, but not both")
}

// checkStop makes sure that everything a stop mentions exists.
func (in *interpreter) checkStop(k StopKind) error {
	other, stray := find(k.OneOf, func(other StopID) bool { return in.stops[other].ID == "" || len(in.stops[other].OneOf) > 0 })
	return invalidIf(stray, "%q can't be one_of these, because it has to be a stop that isn't", other)
}

func (in *interpreter) readStop(d *definition) StopKind {
	k := StopKind{ID: StopID(d.id), Name: d.text("name"), Says: d.text("text"), own: d.signsIn("signs"),
		Art: stackArt(d), Merchant: d.flag("merchant"),
		onArrive: in.readFinds(d, "on_arrive"), Offers: in.readOffers(d), Picks: d.number("picks", 1), FromRow: d.number("from_row", 1), OneOf: ids[StopID](d.list("one_of"))}
	k.checkStop(d)
	return k
}

// anchored is a card that stays where the dungeon put it, so you can't take it into your hand.
func (k DelveCardKind) anchored() bool { return k.Kind == Stopping || k.elite() }

// elite is someone who can teach you a class.
func (k DelveCardKind) elite() bool { return k.Elite || len(k.Classes) > 0 }
