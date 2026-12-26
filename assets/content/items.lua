-- What things do in a fight, when you use them from your belt. The cards they come
-- from are in delve.lua, and say which of these they are with "in_fight". All
-- names and numbers are examples.

item { id = "potion",        name = "Potion", description = "Heal {heal}.", on_use = { heal(12) } }
item { id = "strong_potion", name = "Strong Potion", description = "Heal {heal}.", on_use = { heal(18) } }
item { id = "best_potion",   name = "Best Potion", description = "Heal {heal}.", on_use = { heal(26) } }
item { id = "waterskin", name = "Waterskin", description = "Recover {recover}.", on_use = { recover(4) } }
item { id = "knife",     name = "Throwing Knife", description = "Deal {damage}.", on_use = { damage(6) } }
item { id = "bomb",      name = "Bomb", description = "Deal {damage} to target and neighbors.", on_use = { sweep(9) } }
item { id = "fireball",  name = "Scroll of Fireball", description = "Deal {damage} to target and neighbors. Apply Burning {burning}. Make {threat}.", on_use = { sweep(5, "fire"), apply("burning", 2), threat(1) } }

item { id = "rope", name = "Rope", description = "Pull target to front.", on_use = { drag() } }
item { id = "flash_powder", name = "Flash Powder", description = "Blind target for its next attack.", on_use = { apply("blinded") } }

-- These last for the rest of the fight, or a good part of it.

item { id = "oil",     name = "Oil", description = "Gain Fierce {fierce} this fight.", on_use = { gain("fierce", 2) } }
item { id = "bandage", name = "Bandage", description = "Gain Mending {mending} for 5 turns. Stop Bleeding.", on_use = { gain("mending", 2, 5), cure("bleeding") } }

-- Nobody starts with these. They're only in treasure.

item { id = "water_flask", name = "Flask of water", description = "Stop Burning.", on_use = { cure("burning") } }
item { id = "fused_bomb",  name = "Fused bomb", description = "Plant a delayed bomb.", on_use = { apply("fused") } }
item { id = "healing_flask", name = "Healing flask", description = "Heal {heal}.", charges = 3, on_use = { heal(5) } }
