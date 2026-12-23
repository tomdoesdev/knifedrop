-- Conditions someone can have: a name, how it ends, and the effects it has. This
-- is read straight after the effects. All names and numbers are examples, except
-- that the rules give out "overexerted" and "surprised" themselves.

aura { id = "overexerted", name = "Overexerted", max_stacks = unlimited, effects = { exposed = 2 } }
aura { id = "surprised",   name = "Surprised",   spent_by = "lost_turn", effects = { helpless = true } }
aura { id = "blinded",     name = "Blinded",     spent_by = "lost_turn", effects = { helpless = true } }
aura { id = "burning",     name = "Burning",     lasts = 3,              effects = { burning = 2 } }
aura { id = "immolated",   name = "Immolated",   lasts = 3,              effects = { burning = 2, screaming = 1 } }
aura { id = "bleeding",    name = "Bleeding",    lasts = 2,              effects = { bleeding = 2 } }
aura { id = "off_balance", name = "Off balance", spent_by = "hit",       effects = { exposed = 3 } }

-- These aren't in any of the five fights yet.

aura { id = "fused",      name = "Fused",      lasts = 2, effects = { explosive = 12 } }

-- These come from something you carry, and are what doors look for.
aura { id = "true_sight", name = "True-sighted",        effects = { true_sight = true } }
aura { id = "iron_key",   name = "Holding an iron key", effects = { opens_iron = true } }

-- These outlast the fight, so the dungeon can ask about them too.
aura { id = "clear_eyed", name = "Clear-eyed", ends = "rest", effects = { true_sight = true } }
aura { id = "hexed",      name = "Hexed",      ends = "rest", effects = { exposed = 1 } }

aura {
  id = "soaked", name = "Soaked", lasts = 2, effects = { wet = true },
  text = "puts out fire",
  on_applied = function(game, who) game:cure(who, "burning") end,
}

aura {
  id = "inspired", name = "Inspired", held = true, effects = { fierce = 2 },
  text = "then off balance",
  after_removed = function(game, who, aura)
    if aura.why == "giver_died" then game:grant(who, "off_balance") end
  end,
}

-- What too much Fatigue turns into. Nothing takes it away until the run is over.
aura {
  id = "exhausted", name = "Exhausted", max_stacks = 5, ends = "run", effects = { frail = 20 },
  card = "worn_out", text = "a Worn Out card in your deck",
}
