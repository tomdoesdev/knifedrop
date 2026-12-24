-- What auras can do. An effect says what happens, and the aura that has it says
-- how much. This file is read first, and effects happen in the order they're
-- written here. All names are examples.
--
-- "on_" anything is a moment, and the list is what happens then. "n" is how strong the
-- effect is, and "size" is how big the moment was, such as the damage an attack did.
-- docs/content.md has every moment, and everything that can go in a list.

effect {
  id = "burning", name = "Burning", text = "{n} damage a turn",
  on_turn = { hurt(n) },
  before_applied = function(game, who) return not game:has(who, "wet") end,
}
effect { id = "bleeding",  name = "Bleeding",  text = "{n} damage a turn", on_turn = { hurt(n) } }
effect { id = "screaming", name = "Screaming", text = "screams for {n} threat", on_applied = { threat(n) } }
effect { id = "exposed",   name = "Exposed",   text = "+{n} damage from hits", adds = "damage_taken" }
effect { id = "fierce",    name = "Fierce",    text = "hits do {n} more damage", adds = "damage_dealt" }
effect { id = "frail",     name = "Frail",     text = "{n}% less maximum health", adds = "max_health_lost" }
effect { id = "helpless",  name = "Helpless",  text = "its clock stops for a turn", loses_turn = true }
effect { id = "knitting",  name = "Knitting",  text = "heals {n} a turn", on_turn = { mend(n) } }

-- What monsters gain as their level goes up. on_hurting is when one gets an attack past
-- your block.

effect { id = "gnawing",  name = "Gnawing",  text = "you bleed if one of its attacks gets through", on_hurting = { gain("bleeding") } }
effect { id = "crushing", name = "Crushing", text = "you're off balance if one of its attacks gets through", on_hurting = { gain("off_balance") } }
effect { id = "tiring",   name = "Tiring",   text = "your exertion goes up by {n} if one of its attacks gets through", on_hurting = { tire(n) } }
effect { id = "howling",  name = "Howling",  text = "{n} threat a turn", on_turn = { threat(n) } }

-- Only if the time runs out, so it's no use on someone who's about to die.
effect { id = "explosive", name = "Explosion", text = "then {n} damage", on_time_up = { hurt(n) } }

effect { id = "wet", name = "Wet", text = "puts out fire, and can't burn", on_applied = { cure("burning") } }

-- From here on, they're mostly for talents, but anything could have one.
--
-- These react to something that happens in a fight. What comes of breaking an attack goes
-- in this order, so knockout is last because it could kill them.

effect { id = "second_wind", name = "Second wind", text = "breaking an attack lowers your exertion by {n}", on_break = { recover(n) } }
effect {
  id = "openings", name = "Openings", text = "the first time each turn that you break an attack or one misses you, draw a card",
  on_break = { draw(1) }, on_dodge = { draw(1) }, once_a_turn = true,
}
effect { id = "knockout", name = "Knockout", text = "breaking an attack hurts them as much as it would have hurt you", on_break = { damage(size) } }

-- You start with this one, and overexerting swaps it for being flat-footed. auras.lua has both.
effect { id = "fleet_footwork", name = "Fleet Footwork", text = "you start each fight fleet-footed, so you dodge attacks for as long as you've breath to. Overexerting stops that until you slip someone's attack", on_fight_start = { gain("fleet_footed") } }
effect { id = "dodges", name = "Dodges", text = "you dodge every attack, for 1 exertion for every {n} damage, rounded up", marker = true }
effect { id = "flat_footed", name = "Flat-footed", text = "you can't dodge", marker = true }
effect { id = "weaving", name = "Weaving", text = "dodging an attack costs {n} exertion at most", marker = true }

-- The rules look for "misses", which is what slipping an attack does to someone.
effect { id = "misses", name = "Misses", text = "misses you this turn", marker = true }
effect { id = "hooked", name = "Hooked", text = "and you hook it for {n} damage", on_miss = { counter(n), start_chains() } }

effect { id = "stubborn",    name = "Stubborn",    text = "the first attack to hurt you each turn draws you a card", on_hurt = { draw(1) }, once_a_turn = true }
effect { id = "fuelled",     name = "Fuelled",     text = "whenever a hit hurts you, lower your exertion by {n}", on_hurt = { recover(n) } }
effect { id = "untouchable", name = "Untouchable", text = "if no attack hurts you for a whole turn, your next one happens twice", on_unhurt = { gain("untouched") } }

effect { id = "titan",          name = "Titan",          text = "whoever you attack is thrown back, and everyone behind them takes {n} damage", on_attack = { damage_behind(n), push() } }
effect { id = "pile_up",        name = "Pile-up",        text = "pushing one enemy into another does {n} damage to both", on_collide = { damage(n) } }
effect { id = "whos_next",      name = "Who's next?",    text = "beating someone lowers your exertion by {n}", on_kill = { recover(n) } }
effect { id = "follow_through", name = "Follow through", text = "when a blow kills someone, what's left of it hits whoever's next behind them", on_kill = { damage_next(size) } }

effect { id = "combination", name = "Combination",  text = "finishing a chain also draws you a card", on_chain = { draw(1) } }
effect { id = "keep_going",  name = "Keep going",   text = "what you earn from a chain counts as its first card, so it starts the next one", on_finisher = { restart_chain() } }
effect { id = "shake_off",   name = "Shake it off", text = "clearing a card that gets in your way draws you a card", on_clear = { draw(1) } }
effect { id = "cover_up",    name = "Cover up",     text = "overexerting gives you {n} block", on_overexert = { block(n) } }
effect { id = "warmed_up",   name = "Warmed up",    text = "you start each fight with {n} exertion, and an extra card in your hand", on_fight_start = { tire(n), draw(1) } }
effect { id = "gathering",   name = "Gathering",    text = "each strike that lands makes later ones do {n} more damage", on_strike = { gain("charged", n) } }
effect { id = "patient",     name = "Patient",     text = "each card of yours you leave unplayed makes your next attack do {n} more damage", on_wait = { gain("poised", n * size) } }

-- These add to a number in the rules.

effect { id = "worked_up",  name = "Worked up",  text = "your attacks do {n} more damage for every 2 full pips", adds = "tired_damage" }
effect { id = "avalanche",  name = "Avalanche",  text = "each attack costs {n} less for every one you've already played this turn", adds = "attack_discount" }
effect { id = "relentless", name = "Relentless", text = "each of your blows counts for {n} more towards breaking an attack", adds = "break_damage" }
effect { id = "charge",     name = "Charge",     text = "strikes do {n} more damage", adds = "strike_damage" }
effect { id = "chaining",   name = "Chaining",   text = "{n}% of what you do to one enemy reaches the ones beside them", adds = "spread" }

-- And these are markers, which do nothing themselves. Each changes a rule, so the rules
-- look for it, and talent_rules.go lists them all. A new one needs some Go.

effect { id = "bad_habits",  name = "Bad habits",  text = "you can play the cards that get in your way as attacks, for {n} damage. They stay in your deck", marker = true }
effect { id = "all_in",      name = "All in",      text = "when you overexert on an attack, the second time is at everyone in the line", marker = true }
effect { id = "tireless",    name = "Tireless",    text = "overexerting doesn't lock any of your pips", marker = true }
effect { id = "toe_to_toe",  name = "Toe to toe",  text = "you can break quick attacks too, by doing as much damage as they'd do to you", marker = true }
effect { id = "never_still", name = "Never still", text = "you can slip a slow attack before it's about to land, which delays it", marker = true }
effect { id = "grudge",      name = "Grudge",      text = "if an attack lands before you break it, the damage you'd done still counts towards breaking the next one", marker = true }

effect { id = "shifting",     name = "Shifting",         text = "you can use your quick action to move something you've put in the line", marker = true }
effect { id = "rooted",       name = "Rooted",           text = "what's still standing after a fight takes the next empty place in the board", marker = true }
effect { id = "grounded",     name = "Grounded",         text = "enemies can't step into a rank where you've put something", marker = true }
effect { id = "eye_of_storm", name = "Eye of the storm", text = "you can take in a strike yourself, to lower your exertion by up to {n}", marker = true }
effect { id = "endless",      name = "Endless",          text = "what's still in the line after a fight is there in the next one", marker = true }
effect { id = "circle",       name = "Circle",           text = "when one thing you've put in the line acts, they all do", marker = true }
effect { id = "thunderhead",  name = "Thunderhead",      text = "strikes land straight away", marker = true }

effect { id = "twice",    name = "Twice",    text = "your attack happens twice", marker = true }
effect { id = "rising",   name = "Rising",   text = "gets back up once with half its health, unless you beat them all in the same turn", marker = true }
effect { id = "unshaken", name = "Unshaken", text = "breaking its attack doesn't leave it reeling, so it starts again straight away", marker = true }

-- Effects of terrain, measured per stack.
effect { id = "patience_damage", name = "Patience", text = "your attacks gain +{n} per turn held", adds = "held_damage" }
effect { id = "windup_damage", name = "Wind-up", text = "slow attacks gain +{n} per wind-up turn", adds = "windup_damage" }
effect { id = "drawn_out", name = "Drawn out", text = "quick attacks gain +{n} per turn the fight has lasted", adds = "drawn_out_damage" }
effect { id = "bloodied", name = "Bloodied", text = "attacks hit {n} harder per quarter of health lost", adds = "bloodied_damage" }
effect { id = "long_winded", name = "Long-winded", text = "your exertion bar has {n} more", adds = "extra_pips" }
effect { id = "roomy", name = "Roomy", text = "you can keep {n} more in your hand", adds = "hand_size" }
effect { id = "short_of_breath", name = "Short of breath", text = "you recover {n} less breath per turn", adds = "breath_lost" }
effect { id = "slower", name = "Slower", text = "slow attacks start with +{n} on their clock", adds = "extra_turns" }
