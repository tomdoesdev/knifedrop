-- What things do in a fight, when you use them from your belt. The cards they come
-- from are in delve.lua, and say which of these they are with "in_fight". All
-- names and numbers are examples.

item { id = "potion",        name = "Potion", on_use = { heal(12) } }
item { id = "strong_potion", name = "Strong Potion", on_use = { heal(18) } }
item { id = "best_potion",   name = "Best Potion", on_use = { heal(26) } }
item { id = "waterskin", name = "Waterskin", on_use = { recover(4) } }
item { id = "knife",     name = "Throwing Knife", on_use = { damage(6) } }
item { id = "bomb",      name = "Bomb", on_use = { sweep(9) } }
item { id = "fireball",  name = "Scroll of Fireball", on_use = { sweep(5), apply("immolated") } }

item { id = "rope", name = "Rope", on_use = { drag() } }
item { id = "flash_powder", name = "Flash Powder", on_use = { apply("blinded") } }

-- These last for the rest of the fight, or a good part of it.

item { id = "oil",     name = "Oil", on_use = { gain("sharpened") } }
item { id = "bandage", name = "Bandage", on_use = { gain("bandaged") } }

-- No use in a fight, or in the board. "rested" is how many Well Rested cards you get for eating it.

item { id = "ration", name = "Ration", baggage = true, rested = 2 }

-- Nobody starts with these. They're only in treasure.

item { id = "water_flask", name = "Flask of water", on_use = { apply("soaked") } }
item { id = "fused_bomb",  name = "Fused bomb", on_use = { apply("fused") } }
item { id = "healing_flask", name = "Healing flask", charges = 3, on_use = { heal(5) } }
