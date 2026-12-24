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

-- These are the Boxer's: hitting one enemy a lot, and what comes of their attacks failing.

effect { id = "relentless",  name = "Relentless",  text = "each of your blows counts for {n} more towards breaking an attack", marker = true }
effect { id = "combination", name = "Combination", text = "finishing a chain also draws you a card", marker = true }
effect { id = "toe_to_toe",  name = "Toe to toe",  text = "you can break quick attacks too, by doing as much damage as they'd do to you", marker = true }
effect { id = "never_still", name = "Never still", text = "you can slip slow attacks too, but that only delays them", marker = true }
effect { id = "keep_going",  name = "Keep going",  text = "what you earn from a chain counts as its first card, so it starts the next one", marker = true }
effect { id = "knockout",    name = "Knockout",    text = "breaking an attack hurts them as much as it would have hurt you", marker = true }
effect { id = "untouchable", name = "Untouchable", text = "if no attack hurts you for a whole turn, your next one happens twice", marker = true }
effect { id = "whos_next",   name = "Who's next?", text = "beating someone lowers your exertion by {n}", marker = true }

-- Minor ones, for any Brawler. Each is small by itself, but changes what another is worth.

effect { id = "warmed_up",      name = "Warmed up",      text = "you start each fight with {n} exertion, and an extra card in your hand", marker = true }
effect { id = "grudge",         name = "Grudge",         text = "if an attack lands before you break it, the damage you'd done still counts towards breaking the next one", marker = true }
effect { id = "stubborn",       name = "Stubborn",       text = "the first attack to hurt you each turn draws you a card", marker = true }
effect { id = "shake_off",      name = "Shake it off",   text = "clearing a card that gets in your way draws you a card", marker = true }
effect { id = "openings",       name = "Openings",       text = "the first time each turn that you break an attack or one misses you, draw a card", marker = true }
effect { id = "follow_through", name = "Follow through", text = "when a blow kills someone, what's left of it hits whoever's next behind them", marker = true }
effect { id = "pile_up",        name = "Pile-up",        text = "pushing one enemy into another does {n} damage to both", marker = true }
effect { id = "cover_up",       name = "Cover up",       text = "overexerting gives you {n} block", marker = true }

-- The rules' own auras have these.

effect { id = "misses", name = "Misses", text = "misses you this turn, and you hook it for {n} damage", marker = true }
effect { id = "twice",  name = "Twice",  text = "your attack happens twice", marker = true }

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
