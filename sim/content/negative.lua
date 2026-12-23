-- Cards that get in your way. "clear" is what you discard to be rid of one. All
-- names and numbers are examples.

card { id = "fumble", name = "Fumble", clear = { attacks = 3 }, stuck = true, text = "stuck in your hand. Clear it with attacks costing 3+" }
card { id = "daze",   name = "Daze",   clear = { cards = 1 }, text = "clear it with any card you could play" }

-- Exhaustion puts these in your deck. Holding one stops you catching your breath.
card { id = "worn_out", name = "Worn Out", clear = { cards = 2 }, no_breath = true, text = "leaving cards unplayed recovers nothing. Clear it with any 2 cards you could play" }
