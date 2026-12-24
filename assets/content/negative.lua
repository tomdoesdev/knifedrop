-- Cards that get in your way, and stay in your hand until you clear them. "clear" is what you discard to be rid of one. All
-- names and numbers are examples.

card { id = "fumble", name = "Fumble", clear = { attacks = 1 }, on_clear = { break_chains() }, text = "discard an attack to be rid of it. That also breaks any chain" }
card { id = "daze",   name = "Daze",   clear = { cards = 1 }, text = "clear it with any card you could play" }

-- Exhaustion puts these in your deck. Holding one stops you catching your breath.
card { id = "worn_out", name = "Worn Out", clear = { cards = 2 }, no_breath = true, text = "leaving cards unplayed recovers nothing. Clear it with any 2 cards you could play" }

-- Overexerting puts one of these in your deck. It's "stuck", so nothing clears it in a fight.
-- Only resting does, or something you use in the board.
card { id = "strain", name = "Strain", lasts = true, stuck = true, text = "takes up room in your hand. You can't clear it in a fight, only by resting" }

-- This one's good. Eating a ration while you rest puts them in your deck, and each works once.
card { id = "well_rested", name = "Well Rested", cost = 0, lasts = true, choose = { find = 2, heal = 8 } }
