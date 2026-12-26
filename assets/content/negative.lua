-- Cards that get in your way. Most stay in your hand until you clear them. "clear" is what you discard to be rid of one. All
-- names and numbers are examples.

card { id = "fumble", name = "Fumble", description = "Discard 1 attack to clear. Breaks your chain.", clear = { attacks = 1 }, on_clear = { break_chains() }, text = "discard an attack to clear it, and break any chain" }
card { id = "daze",   name = "Daze", description = "Discard 1 card to clear.", clear = { cards = 1 }, text = "discard a card to clear it" }

-- Exhaustion puts these in your deck. Holding one stops you catching your breath.
card { id = "worn_out", name = "Worn Out", description = "No recovery from held cards. Discard 2 to clear.", clear = { cards = 2 }, no_breath = true, text = "you recover nothing from unplayed cards. Discard 2 cards to clear it" }

-- Overexerting puts one of these in your deck. It's "stuck", so nothing clears it in a fight.
-- Only resting does, or something you use in the board. But you only hold it for one turn at a time.
card { id = "strain", name = "Strain", description = "Discarded at turn end. Rest to remove.", lasts = true, stuck = true, on_wait = { discard() }, text = "takes up room until your turn ends, then it's discarded. Only resting removes it" }

-- This one's good. The first rest at each camp puts one in your deck, and it works once.
card { id = "well_rested", name = "Well Rested", description = "Find {find} or heal {heal}.", cost = 0, lasts = true, choose = { find = 2, heal = 8 } }
