-- Bears, Wolves and Hawks: how many you can have, how they help you, and how they come back. docs/shaman.md says
-- what they're for. All names and numbers are examples.
--
-- Each one is written out in full, so that the card builder can show its numbers and change them. In an aura's
-- effects, the number is how much you get for each spirit.

-- Spirit Link: each spirit helps you while it's with you. If you spend it, or send it to haunt an enemy, that stops
-- until you have it again. max_stacks is how many you can have. assets/look/moves/shaman.lua has how they look.

effect {
  id = "bear", name = "Bear", signs = { "-n hurt" },
  text = "Bears give you Protection {n} while they're with you. Some cards spend them",
  keeps_up = "protection", how_much = function(game, me, aura) return aura.amount end,
}
aura { id = "bear", name = "Bear", max_stacks = 3, effects = { bear = 1 } }

effect {
  id = "wolf", name = "Wolf", signs = { "+n damage" },
  text = "Wolves give you Fierce {n} while they're with you. Some cards spend them",
  keeps_up = "fierce", how_much = function(game, me, aura) return aura.amount end,
}
aura { id = "wolf", name = "Wolf", max_stacks = 3, effects = { wolf = 1 } }

effect {
  id = "hawk", name = "Hawk", signs = { "+n breath" },
  text = "Hawks give you Alacrity {n} while they're with you. Some cards spend them",
  keeps_up = "alacrity", how_much = function(game, me, aura) return aura.amount end,
}
aura { id = "hawk", name = "Hawk", max_stacks = 3, effects = { hawk = 1 } }

-- If a hexed enemy dies first, you get the spirits back, but only as your next turn starts. Otherwise the card
-- that defeated them could spend the spirits as they arrive, for nothing.

effect {
  id = "bear_back", name = "Bear Coming Back", signs = { "later > n held" },
  text = "Bears come back as your next turn starts: {n}",
  on_turn = { gain("bear", n), cure("bear_back") },
}
aura { id = "bear_back", name = "Bear Coming Back", max_stacks = 6, effects = { bear_back = 1 } }

effect {
  id = "wolf_back", name = "Wolf Coming Back", signs = { "later > n held" },
  text = "Wolves come back as your next turn starts: {n}",
  on_turn = { gain("wolf", n), cure("wolf_back") },
}
aura { id = "wolf_back", name = "Wolf Coming Back", max_stacks = 6, effects = { wolf_back = 1 } }

effect {
  id = "hawk_back", name = "Hawk Coming Back", signs = { "later > n held" },
  text = "Hawks come back as your next turn starts: {n}",
  on_turn = { gain("hawk", n), cure("hawk_back") },
}
aura { id = "hawk_back", name = "Hawk Coming Back", max_stacks = 6, effects = { hawk_back = 1 } }
