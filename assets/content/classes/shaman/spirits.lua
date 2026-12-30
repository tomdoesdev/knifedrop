-- Your spirits are on your dice. What you roll decides who's with you, and flipping a die always gives you a different
-- one. docs/shaman.md says what they're for. All names and numbers are examples.
--
-- Each spirit helps with whatever you spend its die on. The cards that send one to haunt an enemy take a die that has
-- it, and hexes.lua has those.

enchantment {
  id = "wolf", name = "Wolf", goes_on = "either",
  text = "each hit does 3 more damage", signs = { "+3 damage" }, before_attack = 3,
}
enchantment {
  id = "bear", name = "Bear", goes_on = "either",
  text = "when you spend this die, gain 3 block", on_die_spent = { block(3) },
}
enchantment {
  id = "hawk", name = "Hawk", goes_on = "either",
  text = "when you spend this die, draw 1 card", on_die_spent = { draw(1) },
}

-- Each spirit has a low side and a high side. Opposite sides are the first and last, the second and fifth, and the third
-- and fourth, so Wolf is under Bear, Bear is under Hawk, and Hawk is under Wolf.
enchantment { id = "spirit", name = "Spirit", sides = { "wolf", "bear", "hawk", "wolf", "hawk", "bear" } }

die { id = "spirit_die", name = "Spirit Die", numbers = { 1, 2, 3, 4, 5, 6 }, enchantments = { "spirit" } }
