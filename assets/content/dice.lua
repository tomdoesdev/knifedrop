-- Dice, and what can be on them. docs/dice-effects-plan.md says how they work.

-- What everyone rolls, unless they start with others. The rules need this one.
--
-- "holds" is how many enchantments you can add to one die during a run. Every kind is the same as this one, unless it
-- has its own. The number is an example.
die { id = "plain_die", name = "Plain Die", numbers = { 1, 2, 3, 4, 5, 6 }, holds = 3 }

-- Other kinds. Each side is opposite another: the first and last, the second and fifth, and the third and fourth.
die { id = "loaded_die", name = "Loaded Die", numbers = { 1, 1, 1, 6, 6, 6 } }
die { id = "worn_die", name = "Worn Die", numbers = { 3, 3, 3, 4, 4, 4 } }

-- Enchantments. You find them at events, in board/stops.lua. Each does something different, and every number is an
-- example. "symbol" is the sign that marks it on a die.
enchantment {
  id = "jagged", name = "Jagged", symbol = "damage", goes_on = "either",
  text = "each hit does 2 more damage", signs = { "+2 damage" }, before_attack = 2,
}
enchantment {
  id = "guarded", name = "Guarded", symbol = "block", goes_on = "either",
  text = "when you spend this die, gain 2 block", on_die_spent = { block(2) },
}
enchantment { id = "weighted", name = "Weighted", symbol = "bonus", goes_on = "side", shows = 6 }
enchantment {
  id = "restless", name = "Restless", symbol = "draw", goes_on = "side",
  text = "when you spend this die, draw 1 card", on_die_spent = { draw(1) },
}
enchantment {
  id = "grim", name = "Grim", symbol = "heal", goes_on = "either",
  text = "when you defeat an enemy, heal 2 health", on_kill = { heal(2) },
}

-- A curse. Offers put it on something to make you think twice.
enchantment {
  id = "cracked", name = "Cracked", symbol = "hurt", bad = true, goes_on = "either",
  text = "when you spend this die, lose 1 health", on_die_spent = { hurt(1) },
}
