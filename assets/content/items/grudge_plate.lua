-- Equipment for stopping damage, and then giving it back.
--
-- With 1 or 2 stars, it goes into your next attack. With 3, attacks leave it alone, so you can save up
-- and choose who gets it.

item {
  id = "grudge_plate", name = "Grudge Plate",
  auras = { grudging = 50 },
  stars = {
    { auras = { grudging = 100 } },
    {
      auras = { bottling = 100 }, charges = 3, targeted = true, role = "offensive",
      text = "deal all of your stored damage",
      signs = { "damage" },
      on_use = function(game, target)
        local stored = game:stacks(game.you, "bottled")
        if stored > 0 then game:damage(target, stored) end
      end,
    },
  },
}

-- Their strength is a percentage.
effect {
  id = "grudging", name = "Grudging",
  text = "{n}% of the damage your block and Protection stop goes into the first hit of your next attack", signs = { "block > damage" },
  on_guarded = function(game, me, hit) game:apply(me, "grudge", math.ceil(hit.size * hit.amount / 100)) end,
}
aura { id = "grudging", name = "Grudging", max_stacks = 100, effects = { grudging = 1 } }

effect { id = "grudge", name = "Grudge", text = "the first hit of your next attack does {n} more damage", adds = "damage_dealt" }
aura { id = "grudge", name = "Grudge", max_stacks = 999, ends = "attack", effects = { grudge = 1 } }

effect {
  id = "bottling", name = "Bottling up",
  text = "store {n}% of the damage your block and Protection stop", signs = { "block > held damage" },
  on_guarded = function(game, me, hit) game:apply(me, "bottled", math.ceil(hit.size * hit.amount / 100)) end,
}
aura { id = "bottling", name = "Bottling up", max_stacks = 100, effects = { bottling = 1 } }

-- It empties itself, but only for the plate, so you can use something else without losing it.
effect {
  id = "bottled", name = "Bottled up", text = "damage stored: {n}", signs = { "held n damage" },
  only_if = function(game, me, used) return used.item == "grudge_plate" end,
  on_item = function(game, me, used) game:spend(me, "bottled", used.stacks) end,
}
aura { id = "bottled", name = "Bottled up", max_stacks = 999, effects = { bottled = 1 } }
