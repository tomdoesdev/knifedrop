-- Conditions someone can have: a name, how it ends, and the effects it has. This
-- is read straight after the effects. All names and numbers are examples, except
-- that the rules give out "exhausted" themselves.

aura { id = "blinded",     name = "Blinded",     spent_by = "lost_turn", effects = { helpless = true } }
aura { id = "dazed",       name = "Dazed",       spent_by = "lost_turn", effects = { helpless = true } }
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

-- A Skeleton Warrior always has this. Get past it, or get rid of it, to hurt whoever's behind.
aura { id = "taunting", name = "Taunting", effects = { sheltering = 75 } }

-- What a Skeleton Mage does for the others.
aura { id = "mended", name = "Mended", lasts = 2, effects = { knitting = 3 } }

aura { id = "soaked",   name = "Soaked",   lasts = 2, effects = { wet = true } }
aura { id = "drenched", name = "Drenched", lasts = 2, effects = { wet = true, exposed = 2 } }

aura {
  id = "inspired", name = "Inspired", held = true, effects = { fierce = 2 },
  text = "then off balance", on_giver_died = { apply("off_balance") },
}

-- What too much Strain turns into. Nothing takes it away until the run is over.
aura {
  id = "exhausted", name = "Exhausted", max_stacks = 5, ends = "run", effects = { frail = 20 },
  card = "worn_out", text = "a Worn Out card in your deck",
}

-- These are how the board changes a fight. Some come from what a monster was
-- beside, and some from what you stacked on it.

aura { id = "greedy",      name = "Greedy",      max_stacks = 4, effects = { fierce = 1 } }
aura { id = "supplied",    name = "Well supplied",               effects = { fierce = 3 } }
aura { id = "led",         name = "Led by a hound",              effects = { fierce = 2 } }
aura { id = "knitting",    name = "Knitting", max_stacks = 5, effects = { knitting = 2 } }
aura { id = "tangled",     name = "Tangled",     spent_by = "lost_turn", effects = { helpless = true } }
aura { id = "hallowed",    name = "Hallowed",    max_stacks = 3, effects = { exposed = 2 } }
aura { id = "well_armed",  name = "Well armed",  max_stacks = 9, effects = { fierce = 1 } }

-- And these come from a monster's level. Each level adds something it can do, and never
-- only more health or damage. Skeletons also use "knitting", from above.
aura { id = "gnawing",  name = "Gnawing",            effects = { gnawing = true } }
aura { id = "undying", name = "Undying",            effects = { rising = true } }
aura { id = "crushing", name = "Crushing",           effects = { crushing = true } }
aura { id = "furious",  name = "Furious",            effects = { unshaken = true } }
aura { id = "calling",  name = "Calling", effects = { howling = 1 } }
aura { id = "harrying", name = "Harrying",           effects = { tiring = 1 } }
aura { id = "foul", name = "Foul", text = "you're hexed if one of its attacks gets through", on_hurting = { gain("hexed") } }
aura {
  id = "underfoot", name = "Underfoot", text = "its first attack to get through gives you a Fumble",
  on_hurting = { add_card("fumble"), use_up() },
}

-- Some talents give you these: for the cards you left unplayed, and for each strike that's
-- landed.
aura { id = "poised",  name = "Poised",  max_stacks = 20, spent_by = "attack", effects = { fierce = 1 } }
aura { id = "charged", name = "Charged", max_stacks = 30, effects = { charge = 1 } }

-- The two styles carry their rewards into the start of the next turn.
aura { id = "rhythm", name = "Rhythm", lasts = 1, effects = { in_rhythm = true } }
aura { id = "necrosis", name = "Necrosis", lasts = 1, max_stacks = 12, effects = { decay = 1 } }

-- Anything with "misses" can only go on someone whose attack is about to land.
aura { id = "off_target", name = "Off target", lasts = 1, effects = { misses = true } }
aura { id = "weaving",    name = "Weaving",    lasts = 1, effects = { weaving = 1 } }
aura { id = "untouched",  name = "Untouched",  spent_by = "attack", effects = { twice = true } }

-- You have one or the other of these for the whole fight. Overexerting costs you the first,
-- and gives you the card that gets it back.
aura {
  id = "fleet_footed", name = "Fleet-footed", effects = { dodges = 3, footwork = 3 },
  text = "until you overexert", on_overexert = { use_up(), gain("flat_footed"), add_to_hand("slip") },
}
aura {
  id = "flat_footed", name = "Flat-footed", effects = { flat_footed = true },
  text = "until you slip someone's attack", on_slip = { use_up(), gain("fleet_footed") },
}

-- What a totem you left standing does in the board.
aura { id = "watched", name = "Watched by a totem", effects = { exposed = 2 } }

-- The rules give these out themselves: for how deep you are, and for each Keeper's Collar you've found.
aura { id = "emboldened",  name = "Emboldened",  max_stacks = 9, effects = { fierce = 1 } }
aura { id = "collared",    name = "Collared",    max_stacks = 9, effects = { exposed = 1 } }

-- What everyone on the last floor of a room has, for each floor that didn't get what it
-- asked for. They're meant to be bad in different ways, so that which to get rid of depends
-- on how you fight. These three are for guards.
aura { id = "riled",       name = "Riled",       max_stacks = 5, effects = { fierce = 1 } }
aura { id = "dug_in",      name = "Dug in",                      effects = { knitting = 2 } }
aura { id = "unrelenting", name = "Unrelenting",                 effects = { tiring = 1 } }

-- Each Keeper has his own three instead, which make more of what he already does. Some are
-- from a monster's level, above.
aura { id = "looming",  name = "Looming",   effects = { windup_damage = 6 } }
aura { id = "surging",  name = "Surging",   effects = { drawn_out = 1 } }
aura { id = "waterfed", name = "Water-fed", effects = { knitting = 3 } }
aura {
  id = "grasping", name = "Grasping", text = "its first attack to get through gives you a Strain",
  on_hurting = { add_card("strain"), use_up() },
}
aura { id = "stoked", name = "Stoked", effects = { bloodied = 3 } }
aura {
  id = "scorching", name = "Scorching", text = "you burn if one of its attacks gets through",
  on_hurting = { gain("burning") },
}

-- What you get from fighting beside a trap. Each only puts cards in your deck, for
-- that fight. The cards are in ground.lua.
aura { id = "on_spikes",      name = "On a spike trap",  max_stacks = 7, cards = { "spike", "spike", "spike_pit" } }
aura { id = "on_loose_floor", name = "On a loose floor", max_stacks = 7, cards = { "loose_board", "loose_board", "trapdoor" } }
aura { id = "on_tripwire",    name = "On a tripwire",    max_stacks = 7, cards = { "trip_line", "trip_line", "snare" } }

-- The rules give you one of these if you go from one fight to the next without a gap, or
-- leave one just before a fight.
aura { id = "arriving_tired", name = "Arriving tired", bad = true, text = "start with 3 exertion", on_fight_start = { tire(3) } }
aura { id = "caught_breath", name = "Arriving rested", text = "start with an extra card", on_fight_start = { draw(1) } }

-- What terrain does to the fights it touches.
aura { id = "heavy_silence", name = "Heavy silence", max_stacks = 6, effects = { patience_damage = 1 } }
aura { id = "long_windup", name = "Heavy silence", max_stacks = 14, effects = { windup_damage = 1 } }
aura { id = "on_edge", name = "On edge", max_stacks = 6, effects = { drawn_out = 1 } }
aura { id = "blood_in_the_air", name = "Blood in the air", max_stacks = 6, effects = { bloodied = 1 } }
aura { id = "thin_air", name = "Thin air", max_stacks = 6, effects = { short_of_breath = 1 } }
aura { id = "slowed", name = "Thin air", max_stacks = 2, effects = { slower = 1 } }

-- And what you get for keeping to its challenge. These last until you go down a level.
aura { id = "full_of_breath", name = "Full of breath", max_stacks = 3, ends = "level", effects = { long_winded = 1 } }
aura { id = "patient",        name = "Patient",        max_stacks = 2, ends = "level", effects = { roomy = 1 } }
aura { id = "bloodthirsty",   name = "Bloodthirsty",   max_stacks = 3, ends = "level", effects = { bloodlust = 1 } }
