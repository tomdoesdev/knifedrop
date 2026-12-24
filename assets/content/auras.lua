-- Conditions someone can have: a name, how it ends, and the effects it has. This
-- is read straight after the effects. All names and numbers are examples, except
-- that the rules give out "exhausted" themselves.

aura { id = "blinded",     name = "Blinded",     spent_by = "lost_turn", effects = { helpless = true } }
aura { id = "burning",     name = "Burning",     lasts = 3,              effects = { burning = 2 } }
aura { id = "immolated",   name = "Immolated",   lasts = 3,              effects = { burning = 2, screaming = 1 } }
aura { id = "bleeding",    name = "Bleeding",    lasts = 2,              effects = { bleeding = 2 } }
aura { id = "off_balance", name = "Off balance", spent_by = "hit",       effects = { exposed = 3 } }

-- These come from items you can find.

aura { id = "sharpened", name = "Sharpened", effects = { fierce = 2 } }
aura { id = "bandaged",  name = "Bandaged",  lasts = 5, effects = { knitting = 2 } }
aura { id = "fused",      name = "Fused",      lasts = 2, effects = { explosive = 12 } }

-- This outlasts the fight.
aura { id = "hexed", name = "Hexed", ends = "rest", effects = { exposed = 1 } }

aura { id = "soaked",   name = "Soaked",   lasts = 2, effects = { wet = true } }
aura { id = "drenched", name = "Drenched", lasts = 2, effects = { wet = true, exposed = 2 } }

aura {
  id = "inspired", name = "Inspired", held = true, effects = { fierce = 2 },
  text = "then off balance",
  after_removed = function(game, who, aura)
    if aura.why == "giver_died" then game:grant(who, "off_balance") end
  end,
}

-- What too much Strain turns into. Nothing takes it away until the run is over.
aura {
  id = "exhausted", name = "Exhausted", max_stacks = 5, ends = "run", effects = { frail = 20 },
  card = "worn_out", text = "a Worn Out card in your deck",
}

-- These are how the row changes a fight. Some come from what a monster was
-- beside, some from what you stacked on it, and some from merging it.

aura { id = "greedy",      name = "Greedy",      max_stacks = 4, effects = { fierce = 1 } }
aura { id = "supplied",    name = "Well supplied",               effects = { fierce = 3 } }
aura { id = "led",         name = "Led by a hound",              effects = { fierce = 2 } }
aura { id = "knitting",    name = "Knitting back together", max_stacks = 5, effects = { knitting = 2 } }
aura { id = "tangled",     name = "Tangled",     spent_by = "lost_turn", effects = { helpless = true } }
aura { id = "hallowed",    name = "Hallowed",    max_stacks = 3, effects = { exposed = 2 } }
aura { id = "well_armed",  name = "Well armed",  max_stacks = 9, effects = { fierce = 1 } }

aura { id = "swarming",    name = "Swarming",    max_stacks = 2, effects = { fierce = 1 } }
aura { id = "enraged",     name = "Enraged",     max_stacks = 2, effects = { fierce = 2 } }
aura { id = "calling",     name = "Calling the others", max_stacks = 2, effects = { howling = 1 } }

-- The rules give these out when you have a talent for it: for the cards you left
-- unplayed, and for each strike that's landed.
aura { id = "poised",  name = "Poised",  max_stacks = 20, spent_by = "attack", effects = { fierce = 1 } }
aura { id = "charged", name = "Charged", max_stacks = 30, effects = { charge = 1 } }

-- What a totem you left standing does in the row.
aura { id = "watched", name = "Watched by a totem", effects = { exposed = 2 } }

-- The rules give these out themselves: for how deep you are and how high threat
-- is, for each sacrifice you've made, and for each Keeper's Collar you've found.
aura { id = "emboldened",  name = "Emboldened",  max_stacks = 9, effects = { fierce = 1 } }
aura { id = "well_fed",    name = "Well fed",    max_stacks = 9, effects = { fierce = 1 } }
aura { id = "collared",    name = "Collared",    max_stacks = 9, effects = { exposed = 1 } }

-- What you get from the ground you fight on. Each only puts cards in your deck, for
-- that fight. The cards are in ground.lua.
aura { id = "on_spikes",      name = "On a spike trap",  max_stacks = 7, cards = { "spike", "spike", "spike_pit" } }
aura { id = "on_loose_floor", name = "On a loose floor", max_stacks = 7, cards = { "loose_board", "loose_board", "trapdoor" } }
aura { id = "on_tripwire",    name = "On a tripwire",    max_stacks = 7, cards = { "trip_line", "trip_line", "snare" } }
aura { id = "on_holy_ground", name = "On holy ground",   max_stacks = 7, cards = { "blessing", "blessing" } }
