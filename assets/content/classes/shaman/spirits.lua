-- Bears, Wolves and Hawks: how many you can have, how they help you, and how they come back. docs/shaman.md says
-- what they're for. All names and numbers are examples.
--
-- Each one is written out in full, so that the card builder can show its numbers and change them. In an aura's
-- effects, the number is how much you get for each spirit.

-- You start each fight with one of each. A spirit you've sent away is dormant: it can't help you until it comes back,
-- or a card wakes it. A hexed spirit comes home when its hex ends, and rests for a turn. One you spent any other way comes
-- back next turn, but only as one.

effect {
  id = "first_spirits", name = "First Spirits", signs = { "start > 1 held" },
  text = "you start each fight with a Bear, a Wolf and a Hawk",
  on_fight_start = { gain("bear", 1), gain("wolf", 1), gain("hawk", 1) },
}

-- Spirit Link: each spirit helps you while it's with you. If you spend it, or send it to haunt an enemy, that stops
-- until you have it again. max_stacks is how many you can have. assets/look/moves/shaman.lua has how they look.

effect {
  id = "bear", name = "Bear", signs = { "-n hurt" },
  text = "Bears give you Protection {n} while they're with you. Some cards spend them",
  keeps_up = "protection", how_much = n,
}
aura { id = "bear", name = "Bear", max_stacks = 3, effects = { bear = 1 } }

effect {
  id = "wolf", name = "Wolf", signs = { "+n damage" },
  text = "Wolves give you Fierce {n} while they're with you. Some cards spend them",
  keeps_up = "fierce", how_much = n,
}
aura { id = "wolf", name = "Wolf", max_stacks = 3, effects = { wolf = 1 } }

effect {
  id = "hawk", name = "Hawk", signs = { "+n breath" },
  text = "Hawks give you Alacrity {n} while they're with you. Some cards spend them",
  keeps_up = "alacrity", how_much = n,
}
aura { id = "hawk", name = "Hawk", max_stacks = 3, effects = { hawk = 1 } }

-- Spirits on their way home, which arrive as your next turn starts. If they arrived at once, a card that defeats a
-- hexed enemy could spend them again, for nothing.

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

-- A spirit whose hex has worn off. That happens as your turn starts, and your own auras go after the enemies'. So if it
-- went straight to coming back, it would arrive in the same moment. This holds it for a turn first. You never see it.

effect {
  id = "bear_tired", name = "Bear Tired", signs = { "later > held" }, after = { "bear_back" },
  text = "the Bear rests for a turn",
  on_turn = function(game) game:apply(game.you, "bear_back", game:spend_all(game.you, "bear_tired")) end,
}
aura { id = "bear_tired", name = "Bear Tired", hidden = true, max_stacks = 6, effects = { bear_tired = true } }

effect {
  id = "wolf_tired", name = "Wolf Tired", signs = { "later > held" }, after = { "wolf_back" },
  text = "the Wolf rests for a turn",
  on_turn = function(game) game:apply(game.you, "wolf_back", game:spend_all(game.you, "wolf_tired")) end,
}
aura { id = "wolf_tired", name = "Wolf Tired", hidden = true, max_stacks = 6, effects = { wolf_tired = true } }

effect {
  id = "hawk_tired", name = "Hawk Tired", signs = { "later > held" }, after = { "hawk_back" },
  text = "the Hawk rests for a turn",
  on_turn = function(game) game:apply(game.you, "hawk_back", game:spend_all(game.you, "hawk_tired")) end,
}
aura { id = "hawk_tired", name = "Hawk Tired", hidden = true, max_stacks = 6, effects = { hawk_tired = true } }
