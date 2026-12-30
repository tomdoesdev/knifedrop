package engine

import (
	"os"
	"reflect"
	"slices"
	"testing"
)

func ready(t *testing.T) *Run {
	t.Helper()
	c, err := Load(os.DirFS("../assets/core"))
	if err != nil {
		t.Fatal(err)
	}
	return begin(t, c)
}

// The automated player uses disclosed rooms and legal commands. Secret
// piles and RNG are compared for equality, never used to make a choice.
func TestChapter(t *testing.T) {
	r := ready(t)
	before := r.View().Stacks
	enter(t, r, "fight")
	r = restore(t, r)
	win(t, r)
	if r.live.Decision != Reward || !reflect.DeepEqual(r.View().Stacks, before) {
		t.Fatal("board lost during fight")
	}
	play(t, r, choice(t, r, "claim"))
	after := r.View()
	if after.Upgrades != 1 {
		t.Fatal("missing prize")
	}
	for i, room := range before {
		if room.Kind != "fight" && !reflect.DeepEqual(room, after.Stacks[i]) {
			t.Fatal("advanced other pile")
		}
	}
	r = restore(t, r)
	complete(t, r)
}

func complete(t *testing.T, r *Run) {
	t.Helper()
	for range 40 {
		v := r.View()
		switch v.Decision {
		case Victory:
			replay(t, r)
			return
		case Reward:
			play(t, r, choice(t, r, "claim"))
		case Fight:
			win(t, r)
		case Camp:
			play(t, r, choice(t, r, "rest"))
		case Table:
			explore(t, r, v)
		default:
			t.Fatal(v.Decision)
		}
	}
	t.Fatal("no exit")
}
func explore(t *testing.T, r *Run, v View) {
	t.Helper()
	for _, kind := range []string{"camp", "portal", "boss", "event", "chest", "fight"} {
		for _, room := range v.Stacks {
			if room.Kind == kind {
				enter(t, r, kind)
				return
			}
		}
	}
	t.Fatal("stranded")
}

func win(t *testing.T, r *Run) {
	t.Helper()
	for range 40 {
		if r.View().Decision != Fight {
			return
		}
		play(t, r, strongest(t, r))
	}
	t.Fatal("combat did not end")
}
func strongest(t *testing.T, r *Run) Command {
	t.Helper()
	cmd := choice(t, r, "end")
	best := 0
	for _, c := range r.Choices() {
		if c.Action != "play" || c.Target == 0 {
			continue
		}
		f, err := r.Forecast(c)
		if err == nil && f.Loss > best {
			best, cmd = f.Loss, c
		}
	}
	return cmd
}

func TestReachable(t *testing.T) {
	c := ready(t).content
	for seed := range 32 {
		r, err := c.New(c.First(uint64(seed)))
		if err != nil {
			t.Fatal(err)
		}
		complete(t, r)
	}
}
func TestDefeat(t *testing.T) {
	r := startFight(t)
	for range 20 {
		if r.View().Decision != Fight {
			break
		}
		play(t, r, choice(t, r, "end"))
	}
	if r.live.Decision != Defeat || len(r.Choices()) > 0 || r.live.Combat != nil {
		t.Fatal("loss did not settle")
	}
	replay(t, r)
}
func TestPeekAndSwap(t *testing.T) {
	r := ready(t)
	before := r.View()
	play(t, r, choice(t, r, "peek"))
	known := restore(t, r).View().Below[0]
	play(t, r, choice(t, r, "swap"))
	after := r.View()
	if known.ID == 0 || after.Stacks[0].ID != known.ID || after.Below[0].ID != before.Stacks[0].ID {
		t.Fatal("changed a known card")
	}
	complete(t, r)
}
func TestUpgradeOnlyOneCopy(t *testing.T) {
	r := ready(t)
	enter(t, r, "event")
	play(t, r, choice(t, r, "claim"))
	cmd := choice(t, r, "upgrade")
	play(t, r, cmd)
	if r.live.Hero.Upgrades != 0 || r.live.Hero.Deck[0].Branch != 1 || r.live.Hero.Deck[3].Branch != 0 {
		t.Fatal("wrong copy")
	}
	enter(t, r, "fight")
	win(t, r)
	play(t, r, choice(t, r, "claim"))
	cmd.Number = r.live.Number
	cmd.Branch = 2
	reject(t, r, cmd)
	replay(t, r)
}
func TestLoanAndAbility(t *testing.T) {
	r := startFight(t)
	owned := slices.Clone(r.live.Hero.Dice)
	roll := r.View().Combat.Rolls[0]
	play(t, r, choice(t, r, "ability"))
	if r.live.Combat.Rolled[0].Value != 7-roll.Value {
		t.Fatal("flip")
	}
	play(t, r, choice(t, r, "borrow"))
	if len(r.live.Combat.Rolled) != 5 {
		t.Fatal("missing loan")
	}
	play(t, r, choice(t, r, "end"))
	if len(r.live.Combat.Rolled) != 3 || !slices.Equal(owned, r.live.Hero.Dice) {
		t.Fatal("missing debt or changed persistent dice")
	}
	replay(t, r)
}
func TestGearReaction(t *testing.T) {
	r := ready(t)
	before := r.View().Deck
	enter(t, r, "chest")
	play(t, r, choice(t, r, "claim"))
	r = restore(t, r)
	if !reflect.DeepEqual(r.View().Deck, before) {
		t.Fatal("equipment changed deck")
	}
	enter(t, r, "fight")
	hit := attack(t, r)
	f, err := r.Forecast(hit)
	if err != nil || f.Loss != 14 {
		t.Fatal(f, err)
	}
	steps := play(t, r, hit)
	events(t, steps, "paid", "hit", "hit")
	if steps[2].Source != r.live.Hero.Gear[0].ID {
		t.Fatal("missing source")
	}
}
func TestTemporaryDice(t *testing.T) {
	r := revealing(t)
	original := slices.Clone(r.live.Hero.Dice)
	play(t, r, attack(t, r))
	r = restore(t, r)
	if len(r.live.Combat.Pool) != 5 || len(original) != 4 {
		t.Fatal("expected five in combat")
	}
	play(t, r, choice(t, r, "keep"))
	for r.live.Decision == Fight {
		play(t, r, choice(t, r, "end"))
	}
	if r.live.Combat != nil || !slices.Equal(original, r.live.Hero.Dice) {
		t.Fatal("promoted temporary die")
	}
}
