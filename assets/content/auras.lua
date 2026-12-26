-- Conditions someone can have: a name, how long it usually lasts, and the effects it has.
-- This is read straight after the effects. All names and numbers are examples, except that
-- the rules give out "exhausted", "fierce", and "vulnerability" themselves.
--
-- Whatever gives one out can say how much of it, and how long it's for. "lasts" and "ends"
-- are only for when it doesn't. "more" is what getting more of it does: "starts_again" adds
-- up and lasts as long as the newest, "lasts_longer" adds up the turns instead, and if it's
-- left out, each part adds up and ends in its own time.

-- The shared words. Every card, monster, and terrain uses these before it gets one of its
-- own. Each stack is 1 of whatever it does, so apply("fierce", 3) is Fierce 3.

-- The conditions.
aura { id = "bleeding", name = "Bleeding", max_stacks = 99, lasts = 2, more = "starts_again", effects = { bleeding = 1 } }
aura { id = "burning",  name = "Burning",  max_stacks = 99, lasts = 3, more = "starts_again", effects = { burning = 1 } }
aura { id = "poison",   name = "Poison",   max_stacks = 12, lasts = 1, more = "starts_again", effects = { poison = 1, sickly = true } }
aura { id = "torment",  name = "Torment",  max_stacks = 99, lasts = 2, more = "starts_again", effects = { torment = 1 } }

aura { id = "blinded",       name = "Blinded",       max_stacks = 9, effects = { misses = true } } -- one for each attack
aura { id = "slow",          name = "Slow",          max_stacks = 9, more = "lasts_longer", effects = { slower = 1, short_of_breath = 1 } }
aura { id = "stunned",       name = "Stunned",       max_stacks = 9, spent_by = "lost_turn", effects = { helpless = true } } -- one for each turn
aura { id = "immobilized",   name = "Immobilized",   lasts = 1, more = "lasts_longer", effects = { pinned = true } }
aura { id = "vulnerability", name = "Vulnerability", max_stacks = 99, effects = { exposed = 1 } }

-- The boons.
aura { id = "fierce",     name = "Fierce",     max_stacks = 99, effects = { fierce = 1 } }
aura { id = "mending",    name = "Mending",    max_stacks = 99, more = "lasts_longer", effects = { mending = 1 } }
aura { id = "aegis",      name = "Aegis",      max_stacks = 9, effects = { aegis = true } } -- one for each attack
aura { id = "alacrity",   name = "Alacrity",   max_stacks = 9, more = "lasts_longer", effects = { quicker = 1, fresh = 1 } }
aura { id = "protection", name = "Protection", max_stacks = 99, effects = { protected = 1 } }
aura { id = "stability",  name = "Stability",  more = "lasts_longer", effects = { unshaken = true } }
aura { id = "leech",      name = "Leech",      max_stacks = 99, effects = { leeching = 1 } }
aura { id = "thorns",     name = "Thorns",     max_stacks = 99, effects = { thorny = 1 } }

-- The rest only come from one place.

aura { id = "fused",  name = "Fused",  lasts = 2, effects = { explosive = 12 } }
aura { id = "soaked", name = "Soaked", effects = { wet = true } }

-- A Skeleton Warrior always has this. Get past it, or get rid of it, to hurt whoever's behind.
aura { id = "taunting", name = "Taunting", effects = { sheltering = 75 } }

-- What too much Strain turns into. Nothing takes it away until the run is over.
aura {
  id = "exhausted", name = "Exhausted", max_stacks = 5, ends = "run", effects = { frail = 20 },
  card = "worn_out", text = "a Worn Out card in your deck",
}

-- These come from a monster's level, or from a floor of a room that didn't get what it asked
-- for. Each adds something it can do, and most only give you a condition when a hit gets
-- through.
aura { id = "gnawing",   name = "Gnawing",   max_stacks = 9, effects = { gnawing = 1 } }
aura { id = "scorching", name = "Scorching", max_stacks = 9, effects = { scorching = 2 } }
aura { id = "crushing",  name = "Crushing",  max_stacks = 9, effects = { crushing = 3 } }
aura { id = "harrying",  name = "Harrying",  max_stacks = 2, effects = { tiring = 1 } }
aura {
  id = "grasping", name = "Grasping", text = "if an attack gets through, you get a Fumble, but only the first time",
  on_hurting = { add_card("fumble"), use_up() },
}
aura { id = "undying", name = "Undying", effects = { rising = true } }
aura { id = "calling", name = "Calling", effects = { howling = 1 } }

-- Some talents give you these.
aura { id = "charged", name = "Charged", max_stacks = 30, effects = { charge = 1 } }

-- The two styles carry their rewards into the start of the next turn.
aura { id = "rhythm",    name = "Rhythm",    lasts = 1, effects = { in_rhythm = true } }
aura { id = "weaving",   name = "Weaving",   lasts = 1, effects = { weaving = 1 } }
aura { id = "untouched", name = "Untouched", ends = "attack", effects = { twice = true } }

-- You have one or the other of these for the whole fight. Overexerting costs you the first,
-- and gives you the card that gets it back.
aura {
  id = "fleet_footed", name = "Fleet-footed", effects = { dodges = 3, footwork = 3 },
  text = "until you overexert", on_overexert = { use_up(), gain("flat_footed"), add_to_hand("pocket_sand") },
}
aura {
  id = "flat_footed", name = "Flat-footed", effects = { flat_footed = true },
  text = "until you Blind someone", on_blind = { use_up(), gain("fleet_footed") },
}

-- What you get from fighting beside a trap. Each only puts cards in your deck, for
-- that fight. The cards are in ground.lua.
aura { id = "on_spikes",      name = "Spike trap",  max_stacks = 7, cards = { "spike", "spike", "spike_pit" } }
aura { id = "on_loose_floor", name = "Loose floor", max_stacks = 7, cards = { "loose_board", "loose_board", "trapdoor" } }
aura { id = "on_tripwire",    name = "Tripwire",    max_stacks = 7, cards = { "trip_line", "trip_line", "snare" } }

-- The rules give you one of these if you go from one fight to the next without a gap, or
-- leave one just before a fight.
aura { id = "arriving_tired", name = "Tired arrival", bad = true, text = "start with 3 exertion", on_fight_start = { tire(3) } }
aura { id = "caught_breath", name = "Rested arrival", text = "start with an extra card", on_fight_start = { draw(1) } }

-- What terrain does to the fights it touches. A Keeper can have some of these too, so they go
-- as high as two level 3 terrains and him. Thin Air is only Slow.
aura { id = "heavy_silence", name = "Heavy silence", max_stacks = 6, effects = { patience_damage = 1 } }
aura { id = "looming", name = "Looming", max_stacks = 20, effects = { windup_damage = 1 } }
aura { id = "on_edge", name = "On edge", max_stacks = 7, effects = { drawn_out = 1 } }
aura { id = "stoked", name = "Stoked", max_stacks = 9, effects = { bloodied = 1 } }

-- And what you get for keeping to its challenge. These last until you go down a level.
aura { id = "full_of_breath", name = "Full of breath", max_stacks = 3, ends = "level", effects = { long_winded = 1 } }
aura { id = "patient",        name = "Patient",        max_stacks = 2, ends = "level", effects = { roomy = 1 } }
aura { id = "bloodthirsty",   name = "Bloodthirsty",   max_stacks = 3, ends = "level", effects = { bloodlust = 1 } }
