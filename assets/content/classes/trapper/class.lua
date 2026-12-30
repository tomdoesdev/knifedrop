-- The Trapper wins before the fight starts. It has no deck, so you can only find its fragments.
-- Its own cards come later.

ability { id = "lie_in_wait", name = "Lie in Wait", charges = 4, description = "Keep a die, with its number, for next turn.", on_use = { keep_die() } }

class { id = "trapper", name = "Trapper", ability = "lie_in_wait", text = "You decide where they stand, and how long they last" }
