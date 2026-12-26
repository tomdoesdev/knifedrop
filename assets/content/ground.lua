-- Cards from the ground you're fighting on. They're only in your deck for that fight,
-- and each works once. auras.lua says how many of each you get. All names and numbers
-- are examples.

-- The bad ones. "on_caught" is what happens if you're still holding one when your turn
-- ends. Play it, and you've stepped around it.

card { id = "spike",       name = "Spike", description = "If held at turn end, take {hurt}.", ground = true, cost = 1, on_caught = { hurt(4) } }
card { id = "loose_board", name = "Loose Board", description = "If held at turn end, gain Vulnerability {vulnerability}.", ground = true, cost = 1, on_caught = { gain("vulnerability", 3, "hit") } }
card { id = "trip_line",   name = "Trip Line", description = "If held at turn end, gain {threat}.", ground = true, cost = 1, on_caught = { threat(3) } }

-- The good ones. Play one on an enemy, or set it in an empty rank. "on_spring" is what
-- happens to whoever you push or drag there.

card { id = "spike_pit", name = "Spike Pit", description = "Deal {damage} or trap for {trap_damage}.", ground = true, cost = 1, on_use = { damage(4) }, on_spring = { damage(12) } }
card { id = "trapdoor",  name = "Trapdoor", description = "Apply Vulnerability {vulnerability} or trap for {trap_damage} and Stun.", ground = true, cost = 1, on_use = { apply("vulnerability", 3, "hit") }, on_spring = { damage(4), apply("stunned") } }
card { id = "snare",     name = "Snare", description = "Delay an attack or trap for {trap_damage} and Vulnerability {vulnerability}.", ground = true, cost = 1, on_use = { delay() }, on_spring = { damage(6), apply("vulnerability", 3, "hit") } }
