-- What auras can do. An effect says what happens, and the aura that has it says
-- how much. This file is read first, and effects happen in the order they're
-- written here. All names are examples.
--
-- "on_" anything is a moment, and the list is what happens then. "n" is how strong the
-- effect is, and "size" is how big the moment was, such as the damage an attack did.
-- docs/content.md has every moment, and everything that can go in a list.
--
-- "bad" is for whoever has it. "signs" is what it does without words, for something that
-- can't be worked out, and "n" in one is how strong it is.

-- "only" is for something that means nothing to one side: "you", or "them".

-- These are the shared words, which mean the same on anyone. auras.lua says how each one
-- stacks. docs/auras.md has the whole list.

effect { id = "bleeding", name = "Bleeding", bad = true, text = "{n} damage a turn", on_turn = { hurt(n) } }
effect {
  id = "burning", name = "Burning", bad = true, text = "{n} fire damage a turn", on_turn = { hurt(n, "fire") },
  -- Nothing that's soaked can set fire to anyone.
  before_applied = function(game, who, aura) return aura.from == nil or not game:has(aura.from, "wet") end,
}
effect { id = "poison",  name = "Poison",  bad = true, text = "{n} poison damage a turn", on_turn = { hurt(n, "poison") } }
effect { id = "sickly",  name = "Sickly",  bad = true, text = "healing does half as much", signs = { "heal > no" }, marker = true }
effect { id = "torment", name = "Torment", bad = true, text = "{n} true damage a turn, which nothing reduces", on_turn = { hurt(n, "true") } }

effect { id = "misses",     name = "Blinded",     bad = true, text = "the next attack misses", signs = { "miss" }, marker = true }
effect { id = "exposed",    name = "Exposed",     bad = true, text = "+{n} damage from hits", adds = "damage_taken" }
effect { id = "slower",     name = "Slower",      bad = true, only = "them", text = "slow attacks start with +{n} on their clock", adds = "extra_turns" }
effect { id = "short_of_breath", name = "Short of breath", bad = true, only = "you", text = "you recover {n} less exertion a turn", adds = "breath_lost" }
effect {
  id = "helpless", name = "Helpless", bad = true, text = "its clock stops for a turn", loses_turn = true,
  before_applied = function(game, who) return not game:has(who, "unshaken") end,
}
effect {
  id = "pinned", name = "Pinned", bad = true, text = "can't move, dodge, or Sidestep", signs = { "no step" },
  before_applied = function(game, who) return not game:has(who, "unshaken") end,
}

effect { id = "fierce",      name = "Fierce",      text = "hits do {n} more damage", adds = "damage_dealt" }
effect { id = "mending",     name = "Mending",     text = "heals {n} a turn", on_turn = { mend(n) } }
effect { id = "aegis",       name = "Aegis",       text = "the next attack to hit does nothing", signs = { "no hurt" }, marker = true }
effect { id = "quicker",     name = "Quicker",     only = "them", text = "slow attacks start with -{n} on their clock", adds = "fewer_turns" }
effect { id = "fresh",       name = "Fresh",       only = "you", text = "you recover {n} more exertion a turn", adds = "breath_gained" }
effect { id = "protected",   name = "Protected",   text = "hits do {n} less damage, but always at least 1", adds = "damage_stopped" }
effect { id = "unshaken",    name = "Unshaken",    text = "can't be pushed, dragged, Stunned, or Immobilized, and starts again straight away if you break its attack", signs = { "break > no reeling" }, marker = true }
effect { id = "leeching",    name = "Leeching",    text = "each hit that gets through heals up to {n}", on_hurting = { leech(n) }, on_blow = { leech(n) } }
effect { id = "thorny",      name = "Thorny",      text = "whoever lands an attack takes {n} damage", adds = "damage_returned" }

effect { id = "frail",     name = "Frail", bad = true,     text = "{n}% less maximum health", adds = "max_health_lost" }
effect { id = "sheltering", name = "Sheltering", text = "hits on anyone behind it do {n}% less damage", adds = "shelter" }

-- What monsters gain as their level goes up. on_hurting is when one gets an attack past
-- your block, and it's always said the same way.

effect { id = "gnawing",   name = "Gnawing",   text = "if an attack gets through, you get Bleeding {n}", on_hurting = { gain("bleeding", n) } }
effect { id = "scorching", name = "Scorching", text = "if an attack gets through, you get Burning {n}", on_hurting = { gain("burning", n) } }
effect { id = "crushing",  name = "Crushing",  text = "if an attack gets through, you get Vulnerability {n} until the next hit", on_hurting = { gain("vulnerability", n, "hit") } }
effect { id = "tiring",    name = "Tiring",    text = "if an attack gets through, your exertion goes up by {n}", on_hurting = { tire(n) } }
effect { id = "howling",  name = "Howling",  text = "{n} threat a turn", on_turn = { threat(n) } }

-- Only if the time runs out, so it's no use on someone who's about to die.
effect { id = "explosive", name = "Explosion", bad = true, text = "then {n} damage", on_time_up = { hurt(n) } }

effect { id = "wet", name = "Wet", bad = true, text = "nothing it does can set anyone on fire", signs = { "no hurt" }, marker = true }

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
effect { id = "fleet_footwork", name = "Fleet Footwork", text = "you can spend up to 3 pips dodging each turn. Each attack card takes one away. Overexert and you must Blind someone to dodge again", signs = { "start > dodge" }, on_fight_start = { gain("fleet_footed") } }
effect { id = "dodges", name = "Dodges", text = "you dodge attacks, for 1 exertion per {n} damage", signs = { "dodge" }, marker = true }
effect { id = "flat_footed", name = "Flat-footed", bad = true, text = "you can't dodge", signs = { "no dodge" }, marker = true }
effect { id = "weaving", name = "Weaving", text = "dodging an attack costs {n} exertion at most", signs = { "dodge > n exertion" }, marker = true }

effect { id = "footwork", name = "Footwork", text = "up to {n} dodge pips per turn, minus one per attack card played", signs = { "dodge > n exertion" }, marker = true }

-- Poison acts after the enemy gets to. Multiple sources stack on the same target, and what
-- it does itself can't Poison them any more.
effect { id = "death_touch", name = "Death touch", text = "each blow gives them Poison {n} for a turn, up to 12", on_blow = { apply("poison", n) } }

effect { id = "stubborn",    name = "Stubborn",    text = "the first attack to hurt you each turn draws you a card", on_hurt = { draw(1) }, once_a_turn = true }
effect { id = "fuelled",     name = "Fuelled",     text = "whenever a hit hurts you, lower your exertion by {n}", on_hurt = { recover(n) } }
effect { id = "untouchable", name = "Untouchable", text = "when an attack misses you, your next one happens twice", on_dodge = { gain("untouched") } }

effect { id = "titan",          name = "Titan",          text = "whoever you attack is thrown back, and everyone behind them takes {n} damage", on_attack = { damage_behind(n), push() } }
effect { id = "pile_up",        name = "Pile-up",        text = "pushing one enemy into another does {n} damage to both", on_collide = { damage(n) } }
-- Bloodthirsty still rewards every kill. Boxer can recover from the first one only.
effect { id = "bloodlust", name = "Bloodlust", text = "beating someone lowers your exertion by {n}", on_kill = { recover(n) } }
effect { id = "whos_next", name = "Who's next?", text = "your first kill each turn lowers your exertion by {n}", once_a_turn = true, on_kill = { recover(n) } }
effect { id = "follow_through", name = "Follow through", text = "up to {n} excess damage hits the next enemy behind a kill", on_kill = { spill(n) } }

effect { id = "combination", name = "Combination",  text = "two Jabs in a row earn Uppercut. Your first chain each turn also draws a card", once_a_turn = true, on_chain = { draw(1) } }
effect { id = "in_rhythm", name = "In rhythm", text = "start next turn one Jab into the chain", signs = { "later > chain" }, on_turn = { start_chains() } }
effect { id = "keep_going",  name = "Keep going",   text = "finish with Uppercut to start next turn one Jab into the chain", on_finisher = { gain("rhythm") } }
effect { id = "shake_off",   name = "Shake it off", text = "clearing a card that gets in your way draws you a card", on_clear = { draw(1) } }
effect { id = "cover_up",    name = "Cover up",     text = "overexerting gives you {n} block", on_overexert = { block(n) } }
effect { id = "warmed_up",   name = "Warmed up",    text = "you start each fight with {n} exertion, and an extra card in your hand", on_fight_start = { tire(n), draw(1) } }
effect { id = "gathering",   name = "Gathering",    text = "each strike that lands makes later ones do {n} more damage", on_strike = { gain("charged", n) } }
effect { id = "patient",     name = "Patient",     text = "each card of yours you leave unplayed makes your next attack do {n} more damage", on_wait = { gain("fierce", n * size, "attack") } }

-- These add to a number in the rules.

effect { id = "worked_up",  name = "Worked up",  text = "your attacks do {n} more damage for every 2 full pips", adds = "tired_damage" }
effect { id = "avalanche",  name = "Avalanche",  text = "each attack costs {n} less for every one you've already played this turn", adds = "attack_discount" }
effect { id = "relentless", name = "Relentless", text = "each of your blows counts for {n} more towards breaking an attack", adds = "break_damage" }
effect { id = "charge",     name = "Charge",     text = "strikes do {n} more damage", adds = "strike_damage" }
effect { id = "chaining",   name = "Chaining",   text = "{n}% of what you do to one enemy reaches the ones beside them", adds = "spread" }

-- And these are markers, which do nothing themselves. Each changes a rule, so the rules
-- look for it, and talent_rules.go lists them all. A new one needs some Go.

effect { id = "bad_habits",  name = "Bad habits",  text = "you can play the cards that get in your way as attacks, for {n} damage. They stay in your deck", signs = { "bad_card > n damage" }, marker = true }
effect { id = "all_in",      name = "All in",      text = "when you overexert on an attack, the second time is at everyone in the line", signs = { "overexert > others damage" }, marker = true }
effect { id = "tireless",    name = "Tireless",    text = "overexerting doesn't lock any of your pips", signs = { "overexert > no lock" }, marker = true }
effect { id = "toe_to_toe",  name = "Toe to toe",  text = "you can break quick attacks too, by doing as much damage as they'd do to you", signs = { "end_turn damage > break" }, marker = true }
effect { id = "never_still", name = "Never still", text = "you can throw sand at someone winding up, which delays them", signs = { "miss > delay" }, marker = true }
effect { id = "grudge",      name = "Grudge",      text = "if an attack lands before you break it, the damage you'd done still counts towards breaking the next one", signs = { "break > each_turn" }, marker = true }

effect { id = "shifting",     name = "Shifting",         text = "you can use your quick action to move something you've put in the line", signs = { "quick > step" }, marker = true }
effect { id = "rooted",       name = "Rooted",           text = "what's still standing after a fight takes the next empty place in the board", signs = { "later > held" }, marker = true }
effect { id = "grounded",     name = "Grounded",         text = "enemies can't step into a rank where you've put something", signs = { "them > no step" }, marker = true }
effect { id = "eye_of_storm", name = "Eye of the storm", text = "you can take in a strike yourself, to lower your exertion by up to {n}", signs = { "later > n breath" }, marker = true }
effect { id = "endless",      name = "Endless",          text = "what's still in the line after a fight is there in the next one", signs = { "death > held" }, marker = true }
effect { id = "circle",       name = "Circle",           text = "when one thing you've put in the line acts, they all do", signs = { "later > twice" }, marker = true }
effect { id = "thunderhead",  name = "Thunderhead",      text = "strikes land straight away", signs = { "no later" }, marker = true }

effect { id = "twice",    name = "Twice",    text = "your attack happens twice", signs = { "twice" }, marker = true }
effect { id = "rising",   name = "Rising",   text = "gets back up once with half its health, unless you beat them all in the same turn", signs = { "death > start" }, marker = true }

-- Effects of terrain, measured per stack.
effect { id = "patience_damage", name = "Patience", text = "your attacks gain +{n} per turn held", adds = "held_damage" }
effect { id = "windup_damage", name = "Wind-up", text = "slow attacks gain +{n} per wind-up turn", adds = "windup_damage" }
effect { id = "drawn_out", name = "Drawn out", text = "quick attacks gain +{n} per turn the fight has lasted", adds = "drawn_out_damage" }
effect { id = "bloodied", name = "Bloodied", text = "attacks hit {n} harder per quarter of health lost", adds = "bloodied_damage" }
effect { id = "long_winded", name = "Long-winded", text = "your exertion bar has {n} more", adds = "extra_pips" }
effect { id = "roomy", name = "Roomy", text = "you can keep {n} more in your hand", adds = "hand_size" }
