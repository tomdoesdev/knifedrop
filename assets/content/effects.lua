-- What auras can do. An effect says what happens, and the aura that has it says
-- how much. This file is read first, and effects happen in the order they're
-- written here. All names are examples.

effect {
  id = "burning", name = "Burning", text = "{n} damage a turn",
  on_turn = "damage",
  before_applied = function(game, who) return not game:has(who, "wet") end,
}
effect { id = "bleeding",  name = "Bleeding",  text = "{n} damage a turn", on_turn = "damage" }
effect { id = "screaming", name = "Screaming", text = "screams for {n} threat", on_applied = "threat" }
effect { id = "exposed",   name = "Exposed",   text = "+{n} damage from hits", adds = "damage_taken" }
effect { id = "fierce",    name = "Fierce",    text = "hits do {n} more damage", adds = "damage_dealt" }
effect { id = "frail",     name = "Frail",     text = "{n}% less maximum health", adds = "max_health_lost" }
effect { id = "helpless",  name = "Helpless",  text = "its clock stops for a turn", loses_turn = true }

effect {
  id = "knitting", name = "Knitting", text = "heals {n} a turn",
  on_turn = function(game, who, aura) game:mend(who, aura.amount) end,
}

-- What monsters gain as their level goes up. on_hurting is when one gets an attack past
-- your block.
effect {
  id = "gnawing", name = "Gnawing", text = "you bleed if one of its attacks gets through",
  on_hurting = function(game) game:grant(game.you, "bleeding") end,
}
effect {
  id = "crushing", name = "Crushing", text = "you're off balance if one of its attacks gets through",
  on_hurting = function(game) game:grant(game.you, "off_balance") end,
}
effect {
  id = "tiring", name = "Tiring", text = "your exertion goes up by {n} if one of its attacks gets through",
  on_hurting = function(game, who, aura) game:tire(aura.amount) end,
}
effect { id = "howling", name = "Howling", text = "{n} threat a turn", on_turn = "threat" }

-- Only if the time runs out, so it's no use on someone who's about to die.
effect {
  id = "explosive", name = "Explosion", text = "then {n} damage",
  before_removed = function(game, who, aura)
    if aura.why == "time" then game:hurt(who, aura.amount) end
  end,
}

effect {
  id = "wet", name = "Wet", text = "puts out fire, and can't burn",
  on_applied = function(game, who) game:cure(who, "burning") end,
}

-- Markers do nothing themselves. The rules look for these, and talent_rules.go is what
-- they do about them. They're for talents, but anything could have one.

effect { id = "worked_up",   name = "Worked up",   text = "your attacks do {n} more damage for every 2 full pips", marker = true }
effect { id = "second_wind", name = "Second wind", text = "breaking an attack lowers your exertion by {n}", marker = true }
effect { id = "patient",     name = "Patient",     text = "each card of yours you leave unplayed makes your next attack do {n} more damage", marker = true }
effect { id = "bad_habits",  name = "Bad habits",  text = "you can play the cards that get in your way as attacks, for {n} damage. They stay in your deck", marker = true }
effect { id = "all_in",      name = "All in",      text = "when you overexert on an attack, the second time is at everyone in the line", marker = true }
effect { id = "fuelled",     name = "Fuelled",     text = "whenever a hit hurts you, lower your exertion by {n}", marker = true }
effect { id = "tireless",    name = "Tireless",    text = "you don't lose a turn after overexerting", marker = true }
effect { id = "avalanche",   name = "Avalanche",   text = "each attack costs {n} less for every one you've already played this turn", marker = true }
effect { id = "titan",       name = "Titan",       text = "whoever you attack is thrown back, and everyone behind them takes {n} damage", marker = true }

-- The same, but for monsters.

effect { id = "rising",   name = "Rising",   text = "gets back up once with half its health, unless you beat them all in the same turn", marker = true }
effect { id = "unshaken", name = "Unshaken", text = "breaking its attack doesn't leave it reeling, so it starts again straight away", marker = true }

effect { id = "chaining",     name = "Chaining",      text = "{n}% of what you do to one enemy reaches the ones beside them", marker = true }
effect { id = "shifting",     name = "Shifting",      text = "you can use your quick action to move something you've put in the line", marker = true }
effect { id = "gathering",    name = "Gathering",     text = "each strike that lands makes later ones do {n} more damage", marker = true }
effect { id = "charge",       name = "Charge",        text = "strikes do {n} more damage", marker = true }
effect { id = "rooted",       name = "Rooted",        text = "what's still standing after a fight takes the next empty place in the row", marker = true }
effect { id = "grounded",     name = "Grounded",      text = "enemies can't step into a rank where you've put something", marker = true }
effect { id = "eye_of_storm", name = "Eye of the storm", text = "you can take in a strike yourself, to lower your exertion by up to {n}", marker = true }
effect { id = "endless",      name = "Endless",       text = "what's still in the line after a fight is there in the next one", marker = true }
effect { id = "circle",       name = "Circle",        text = "when one thing you've put in the line acts, they all do", marker = true }
effect { id = "thunderhead",  name = "Thunderhead",   text = "strikes land straight away", marker = true }
