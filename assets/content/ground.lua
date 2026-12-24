-- Cards from the ground you're fighting on. They're only in your deck for that fight,
-- and each works once. auras.lua says how many of each you get. All names and numbers
-- are examples.

-- The bad ones. "catches" is what happens if you're still holding one when your turn
-- ends. Play it, and you've stepped around it.

card { id = "spike",       name = "Spike",       ground = true, cost = 1, catches = { damage = 4 } }
card { id = "loose_board", name = "Loose Board", ground = true, cost = 1, catches = { aura = "off_balance" } }
card { id = "trip_line",   name = "Trip Line",   ground = true, cost = 1, catches = { threat = 3 } }

-- The good ones. Play one on an enemy, or set it in an empty rank. "springs" is what
-- happens to whoever you push or drag there.

card { id = "spike_pit", name = "Spike Pit", ground = true, cost = 1, damage = 4, springs = { damage = 12 } }
card { id = "trapdoor",  name = "Trapdoor",  ground = true, cost = 1, aura = "off_balance", targeted = true, springs = { damage = 4, aura = "tangled" } }
card { id = "snare",     name = "Snare",     ground = true, cost = 1, delay = true, springs = { damage = 6, aura = "off_balance" } }

-- From a boon, so there's nothing bad about it.

card { id = "blessing", name = "Blessing", ground = true, cost = 0, heal = 4, draw = 1 }
