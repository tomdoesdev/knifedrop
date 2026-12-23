-- What auras can do. An effect says what happens, and the aura that has it says
-- how much. This file is read first, and effects happen in the order they're
-- written here. All names are examples.

effect {
  id = "burning", name = "Burning", text = "{n} damage a turn",
  on_turn = "damage",
  before_applied = function(game, who) return not game:has(who, "wet") end,
}
effect { id = "bleeding",  name = "Bleeding",  text = "{n} damage a turn", on_turn = "damage" }
effect { id = "screaming", name = "Screaming", text = "screams for {n} attention", on_applied = "attention" }
effect { id = "exposed",   name = "Exposed",   text = "+{n} damage from hits", adds = "damage_taken" }
effect { id = "fierce",    name = "Fierce",    text = "hits do {n} more damage", adds = "damage_dealt" }
effect { id = "frail",     name = "Frail",     text = "{n}% less maximum health", adds = "max_health_lost" }
effect { id = "helpless",  name = "Helpless",  text = "loses its next action", loses_turn = true }

effect {
  id = "knitting", name = "Knitting", text = "heals {n} a turn",
  on_turn = function(game, who, aura) game:mend(who, aura.amount) end,
}
effect { id = "howling", name = "Howling", text = "{n} threat a turn", on_turn = "attention" }

-- Only if the time runs out, so it's no use on someone who's about to die.
effect {
  id = "explosive", name = "Explosion", text = "then {n} damage",
  before_removed = function(game, who, aura)
    if aura.why == "time" then game:hurt(who, aura.amount) end
  end,
}

-- Markers do nothing themselves. Other things look for them.

effect { id = "wet",        name = "Wet",        text = "can't burn", marker = true }
effect { id = "true_sight", name = "True sight", text = "you see through illusions", marker = true }
effect { id = "opens_iron", name = "Opens iron", text = "you can open iron doors", marker = true }
