package sim

import (
	"slices"
	"testing"

	"knifedrop/internal/check"
)

func TestDamagePrecedesMendingInEitherOrder(t *testing.T) {
	for _, ids := range [][]AuraID{{"mending", "burning"}, {"burning", "mending"}} {
		f, who := testCatalog().ogreFight()
		f.Enemies[0].Health = 1
		for _, id := range ids {
			f.SetAura(who, AuraStack{Aura: id, Stacks: 2})
		}
		f.pass(t)
		check.ErrorIf(t, f.Outcome != Won, "order %v, expected lethal damage before healing, got %v", ids, f.Outcome)
	}
}

func TestSpendTheEntireCappedPack(t *testing.T) {
	for _, tc := range []struct {
		end          CardID
		spirit, boon AuraID
	}{
		{"debug_unleash", "debug_wolf", "fierce"},
		{"debug_send_wolf", "debug_wolf", "fierce"},
		{"debug_send_bear", "debug_bear", "protection"},
		{"debug_send_hawk", "debug_hawk", "alacrity"},
	} {
		f := dormantFight(testCatalog(), tc.end)
		// Separate grants, so that together they go past the cap.
		for range 4 {
			f.SetAura(You, AuraStack{Aura: tc.spirit, Stacks: 1})
		}
		playNamedCard(t, f, tc.end, 0)
		check.ErrorIf(t, f.Stacks(You, tc.spirit) != 0, "%s left %s", tc.end, tc.spirit)
		check.ErrorIf(t, f.Stacks(You, tc.boon) != 0, "%s persisted after %s", tc.boon, tc.end)
	}
}

// dormantFight is against 2 enemies, as someone whose spirits go dormant.
func dormantFight(cat *Catalog, deck ...CardID) *Fight {
	f, _ := cat.NewFight(1, Setup{Adventurer: "debug_sleeper", Class: "debug_dormant", Deck: deck, Health: 50, MaxHealth: 50},
		[]Enemy{cat.NewEnemy("debug_target", 0), cat.NewEnemy("debug_target", 1)})
	return f
}

func TestRecallIntoANearlyFullPack(t *testing.T) {
	f := dormantFight(testCatalog(), "debug_send_wolf", "debug_wake", "debug_recall", "debug_send_wolf", "debug_block")
	f.SetAura(You, AuraStack{Aura: "debug_wolf", Stacks: 2})
	for _, id := range []CardID{"debug_send_wolf", "debug_wake", "debug_recall"} {
		playNamedCard(t, f, id, 0)
	}
	check.ErrorIf(t, f.Stacks(You, "debug_wolf") != 3, "3 Wolves came back to 1, and that made %d", f.Stacks(You, "debug_wolf"))
	playNamedCard(t, f, "debug_send_wolf", 0)
	check.ErrorIf(t, f.Stacks(You, "debug_wolf") != 0, "recast keeps %d Wolves", f.Stacks(You, "debug_wolf"))
}

func TestTemporarySourcesKeepOnlyDuringUse(t *testing.T) {
	cat := withContent(t, `effect{id="debug_lends_fierce",name="Lends Fierce",text="Fierce {n} while you have it",keeps_up="fierce",how_much=function(game,me,aura) return aura.amount end}
		card{id="debug_while_shaman_fixture",name="Fixture",cost="1-6",on_use={damage(1),gain("protection",1)},while_used={effects={debug_lends_fierce=3}}}`)
	f := cat.fightWith(cat.NewEnemy("debug_target", 0))
	f.Hand = made("debug_while_shaman_fixture", "punch")
	playNamedCard(t, f, "debug_while_shaman_fixture", 0)
	check.FatalIf(t, f.Enemies[0].Health != 96 || f.Stacks(You, "fierce") != 0, "temporary effect was not scoped to the first play")
	before := f.Enemies[0].Health
	playNamedCard(t, f, "punch", 0)
	if actual := before - f.Enemies[0].Health; actual != 6 {
		t.Errorf("Fierce lingers and boosts following Punch to %d", actual)
	}
}

func TestExpiryRetainsOnceSource(t *testing.T) {
	cat := withContent(t, `effect{id="debug_expiry_fixture",name="Fixture",text="Gain 3 block",once_a_turn=true,after_removed={block(3)}}
 aura{id="debug_expiry_fixture",name="Fixture",lasts=1,effects={debug_expiry_fixture=1}}`)
	f := cat.fightWith(cat.NewEnemy("debug_target", 0))
	f.SetAura(You, AuraStack{Aura: "debug_expiry_fixture", Stacks: 1})
	f.pass(t)
	check.ErrorIf(t, f.Block != 3, "after_removed once per turn never ran: %d", f.Block)
}

func TestForecastRespectsQueuedProtection(t *testing.T) {
	cat := withContent(t, `aura{id="debug_shield_fixture",name="Shield",more="lasts_longer",max_stacks=10,effects={protected=1}}`)
	f, _ := cat.ogreFight()
	f.SetAura(You, AuraStack{Aura: "debug_shield_fixture", Stacks: 8, Term: Term{Turns: 2}})
	f.SetAura(You, AuraStack{Aura: "debug_shield_fixture", Stacks: 6, Term: Term{Turns: 1}})
	lands := f.Lands(f.Enemies[0])
	before := f.Health
	incoming := f.PreviewTurn().Coming[lands-1]
	for range lands {
		f.pass(t)
	}
	check.ErrorIf(t, incoming != before-f.Health, "forecast %d vs actual %d", incoming, before-f.Health)
}

func TestWrongSideCannotModifyAttack(t *testing.T) {
	cat := withContent(t, `aura{id="debug_savage_fixture",name="Savage",effects={savage=100}}`)
	f := cat.workshopFight("debug_savage_fixture")
	f.Hand = made("punch")
	playNamedCard(t, f, "punch", 0)
	check.ErrorIf(t, f.Enemies[0].Health != 94, "enemy-only Savage doubles Punch to %d", 100-f.Enemies[0].Health)
}

func TestHolderRestrictionAcrossTagsStatsAndHooks(t *testing.T) {
	cat := withContent(t, `effect{id="debug_risk",name="Risk",only="them",tags={"risk"},text="Lose 3",on_turn={hurt(3)}}
    effect{id="debug_bonus",name="Bonus",only="you",text="Deal more",adds="damage_dealt"}
    aura{id="debug_mix",name="Mixed",effects={debug_risk=1,debug_bonus=2}}`)
	f := cat.workshopFight("debug_mix")
	enemy := f.Enemies[0].Subject()
	f.SetAura(enemy, AuraStack{Aura: "debug_mix", Stacks: 1})
	for _, who := range []Subject{You, enemy} {
		a, ok := find(f.Auras(who), func(a AuraOn) bool { return a.ID == "debug_mix" })
		check.FatalIf(t, !ok || a.listens(onTurn) != (who == enemy), "hint on wrong side for %v", who)
		check.FatalIf(t, f.HasEffectTag(who, "risk") != (who == enemy) || f.Has(who, "debug_risk") != (who == enemy) || f.extra(who, DamageDealt) != countIf(who == You, 2), "wrong side for %v", who)
	}
	f.aurasAct(You)
	f.aurasAct(enemy)
	check.FatalIf(t, f.Health != 50 || f.Enemies[0].Health != 97, "holder health %d / %d", f.Health, f.Enemies[0].Health)
}

func TestRecallPriorityOnLethalDamage(t *testing.T) {
	cat := testCatalog()
	// Two dies to the opening blow, with a Wolf's help. Four dies to the wolf callback.
	for _, tc := range []struct {
		card CardID
		hp   int
	}{{"debug_recall", 2}, {"debug_recall", 4}, {"debug_tap", 1}} {
		f := dormantFight(cat, tc.card)
		f.Enemies[0].Health = tc.hp
		for _, spirit := range []AuraID{"bear", "hawk", "wolf"} {
			f.SetAura(f.Enemies[0].Subject(), AuraStack{Aura: "debug_sent_" + spirit, Stacks: 1})
			f.SetAura(f.Enemies[0].Subject(), AuraStack{Aura: "debug_" + spirit + "_inside", Stacks: 1})
		}
		playNamedCard(t, f, tc.card, 0)
		check.FatalIf(t, len(f.Enemies) != 1, "%v did not kill the hexed enemy", tc)
		checkSpiritReturns(t, f, countIf(tc.card == "debug_recall", 1))
		f.pass(t)
		checkSpiritReturns(t, f, 1)
	}
}

// checkSpiritReturns looks for 1 more of each spirit than you start with.
func checkSpiritReturns(t *testing.T, f *Fight, now int) {
	t.Helper()
	for _, spirit := range []AuraID{"debug_bear", "debug_hawk", "debug_wolf"} {
		check.FatalIf(t, f.Stacks(You, spirit) != 1+now || f.Stacks(You, spirit+"_back") != 1-now, "wanted %d immediate %s", now, spirit)
	}
}

func TestGiftAfterDiscardGetsOnePlayableTurn(t *testing.T) {
	cat := withContent(t, `effect{id="debug_offer_punch",name="Gift",text="Gain Punch",on_hurt={add_to_hand("punch")}}
		aura{id="debug_offer_punch",name="Gift",lasts=1,effects={debug_offer_punch=1}}`)
	f := cat.workshopFight("debug_offer_punch")
	// Enough cards for both hands keeps an actual redraw out of the result.
	f.Draw = made(slices.Repeat([]CardID{"debug_tap"}, 12)...)
	f.pass(t)
	gift, ok := find(f.Hand, func(c Card) bool { return c.ID == "punch" })
	check.FatalIf(t, !ok, "gift was never playable")
	f.pass(t)
	_, held := find(f.Hand, func(c Card) bool { return c.Num == gift.Num })
	check.FatalIf(t, held, "an ordinary gift was retained for an extra turn")
}
