-- How you move for each card, and what it does to whoever it reaches. Any card that isn't here moves as
-- usual for its kind, which is at the top of movements.lua. The card builder writes in this file too.
--
-- moves is a movement for each blow. target, self and between are effects, if they aren't the
-- movement's own. "none" is for no effect.

-- Brawler

card { id = "jab", moves = { "jab" } }
card { id = "punch", moves = { "strike" } }
card { id = "flurry_of_blows", moves = { "jab", "cross", "hook" } }
card { id = "push_kick", moves = { "kick" }, target = "gust" }
card { id = "roundhouse", moves = { "kick" } }
card { id = "headbutt", moves = { "headbutt" } }
card { id = "dazing_headbutt", moves = { "headbutt" }, target = "stars" }
card { id = "haymaker", moves = { "smash" } }
card { id = "hammer_fist", moves = { "bonk" }, target = "crush" }
card { id = "lunge", moves = { "thrust" }, target = "impact" }
card { id = "throw", moves = { "throw" } }
card { id = "shove", moves = { "tackle" }, target = "gust" }
card { id = "haul", moves = { "grab" } }
card { id = "feint", moves = { "feint" } }
card { id = "sidestep", moves = { "dodge" }, self = "dust_low" }
card { id = "pocket_sand", moves = { "toss" } }
card { id = "guard", moves = { "brace" } }
card { id = "brace", moves = { "brace" } }
card { id = "hunker", moves = { "brace" }, self = "dust_low" }

-- Shaman

card { id = "thick_hide", moves = { "brace" } }
card { id = "keen_eye", moves = { "call" } }
card { id = "rend", moves = { "drain" }, target = "claws", self = "grave_sigil" }
card { id = "snap", moves = { "jab" }, target = "blade" }
card { id = "shelter", moves = { "tackle" } }
card { id = "feeding_frenzy", moves = { "call" }, target = "blade" }
card { id = "hawks_cry", moves = { "call" }, target = "gust" }
card { id = "swoop", moves = { "thrust" }, target = "gust" }
card { id = "stand_together", moves = { "tackle" }, target = "crush" }
card { id = "wild_hunt", moves = { "call" }, target = "blade" }
card { id = "bears_grip", moves = { "call" }, target = "possessed" }
card { id = "wolf_at_the_door", moves = { "call" }, target = "possessed" }
card { id = "hawks_shadow", moves = { "call" }, target = "possessed" }
card { id = "call_back", moves = { "toss" } }

-- Storms

card { id = "lightning", moves = { "call" }, target = "lightning" }
card { id = "totem", moves = { "plant" }, target = "shock" }
card { id = "rain", moves = { "call" }, target = "rain" }

-- Unknown memories

card { id = "wild_swing", moves = { "smash" } }
card { id = "wide_kick", moves = { "kick" }, target = "gust" }
card { id = "shoulder_barge", moves = { "tackle" } }
card { id = "kick_dirt", moves = { "sweep" } }
card { id = "trip", moves = { "sweep" } }
card { id = "grit", moves = { "power_up" }, self = "none" }
card { id = "fury", moves = { "shout" }, self = "rage" }
card { id = "weave", moves = { "dodge" } }
card { id = "fake_out", moves = { "feint" } }
card { id = "breather", moves = { "rest" } }
card { id = "steady_breath", moves = { "rest" } }
card { id = "quick_thinking", moves = { "focus" }, self = "gleam" }

-- What you carry, and what you can do.

item { id = "war_horn", moves = { "shout" } }
item { id = "spiked_knuckles", moves = { "power_up" }, self = "gleam" }
item { id = "lead_bracers", moves = { "power_up" }, self = "gleam" }
item { id = "grudge_plate", moves = { "brace" }, self = "rage" }
item { id = "ragged_cloak", moves = { "brace" }, self = "gleam" }
item { id = "shepherds_crook", moves = { "grab" }, self = "gleam" }

ability { id = "marta", moves = { "rest" } }
ability { id = "pip", moves = { "focus" }, self = "sigil" }
card { id = "spirit_bolt", moves = { "drain" } }
