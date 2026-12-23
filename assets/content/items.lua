-- What things do in a fight, when you use them from your belt. The cards they come
-- from are in delve.lua, and say which of these they are with "in_fight". All
-- names and numbers are examples.

item { id = "potion",        name = "Potion", heal = 12 }
item { id = "strong_potion", name = "Strong Potion", heal = 18 }
item { id = "best_potion",   name = "Best Potion", heal = 26 }
item { id = "waterskin", name = "Waterskin", recover = 4 }
item { id = "knife",     name = "Throwing Knife", damage = 6 }
item { id = "bomb",      name = "Bomb", damage = 9, sweeps = true }
item { id = "fireball",  name = "Scroll of Fireball", damage = 5, sweeps = true, aura = "immolated" }

item {
  id = "rope", name = "Rope", targeted = true,
  text = "drag an enemy to the front",
  play = function(game, target) game:drag(target) end,
}

item { id = "flash_powder", name = "Flash Powder", targeted = true, aura = "blinded" }

-- These are applied to gear, and last for the rest of the fight.

local sharper = 2
item {
  id = "oil", name = "Oil", applies_to = { "weapon" },
  text = "apply to your weapon: its attacks do " .. sharper .. " more damage",
  attack_bonus = sharper,
}

local healing = 1
item {
  id = "bandage", name = "Bandage", applies_to = { "offhand", "armour" },
  text = "apply to your shield or armour: its block cards also heal " .. healing,
  on_block = function(game) game:heal(healing) end,
}

-- No use in a fight, or in the row. "rested" is how many Well Rested cards you get for eating it.

item { id = "ration", name = "Ration", baggage = true, rested = 2 }

-- Nobody starts with these. They're only in treasure.

item { id = "water_flask", name = "Flask of water", targeted = true, aura = "soaked" }
item { id = "fused_bomb",  name = "Fused bomb", targeted = true, aura = "fused" }
item { id = "healing_flask", name = "Healing flask", charges = 3, heal = 5 }
