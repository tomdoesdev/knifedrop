-- Things you carry. All names and numbers are examples.

item { id = "potion",    name = "Potion",    attention = 1, heal = 12 }
item { id = "waterskin", name = "Waterskin", attention = 1, recover = 4 }
item { id = "knife",     name = "Throwing Knife", damage = 6 }
item { id = "bomb",      name = "Bomb", attention = 3, damage = 9, row = true }
item { id = "fireball",  name = "Scroll of Fireball", damage = 5, row = true, aura = "immolated" }

item {
  id = "hook", name = "Grappling Hook", reusable = true, targeted = true,
  text = "drag an enemy to the front, reusable",
  play = function(game, target) game:drag(target) end,
}

item { id = "flash_powder", name = "Flash Powder", targeted = true, aura = "blinded" }

-- These are applied to gear, and last for the rest of the fight.

local sharper = 2
item {
  id = "oil", name = "Oil", attention = 1, applies_to = { "weapon" },
  text = "apply to your weapon: its attacks do " .. sharper .. " more damage",
  attack_bonus = sharper,
}

local healing = 1
item {
  id = "bandage", name = "Bandage", attention = 1, applies_to = { "offhand", "armour" },
  text = "apply to your shield or armour: its block cards also heal " .. healing,
  on_block = function(game) game:heal(healing) end,
}

-- No use in a fight. "rested" is how many Well Rested cards you get for eating it.

item { id = "ration", name = "Ration", baggage = true, rested = 2 }
item { id = "luxurious_ration", name = "Luxurious ration", baggage = true, weight = 3, rested = 4 }

-- What this is for is a rule, so it's in sim/run.go.
item { id = "idol", name = "Golden idol", baggage = true, weight = 10, text = "heavy, and worth a fortune" }

-- No use in a fight either. Doors look for what they do, not for them.

item { id = "iron_key",  name = "Iron key",   baggage = true, while_carried = "iron_key" }
item { id = "seers_gem", name = "Seer's gem", baggage = true, while_carried = "true_sight" }

-- Nobody starts with these. They're only in the dungeon.

item { id = "water_flask", name = "Flask of water", targeted = true, aura = "soaked" }
item { id = "fused_bomb",  name = "Fused bomb", attention = 1, targeted = true, aura = "fused" }
item { id = "sight_draught", name = "Draught of sight", aura = "clear_eyed" } -- the same effect as the gem, another way
