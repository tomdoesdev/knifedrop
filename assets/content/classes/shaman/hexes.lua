-- The cards that send your spirits to haunt an enemy, and the one that calls them back. All names and numbers are
-- examples.

-- How many of each spirit you can have. It's in spirits.lua too, so change both.
local most = 3

local function spend_all(game, spirit)
  local count = game:stacks(game.you, spirit)
  if count > 0 then game:spend(game.you, spirit, count) end
end

-- Hexes: you spend every spirit of a kind, and they haunt an enemy until something sets them off. The enemy has
-- a stack for each spirit, and each makes the hex stronger. If you overexert, it gets twice as many.

-- For each spirit: how much Bears weaken an attack and hurt, and how much Wolves bite. Then how many times they bite.
local grip, bite, bites = 8, 5, 2

-- An enemy can have a hex of every kind at once.
local function hex(id, name, spirit, lasts, does)
  local back = spirit .. "_back"
  effect {
    id = id .. "_home", name = name .. " Returns", bad = true, signs = { "death > held" },
    text = "if it dies first, you get the spirits back next turn",
    on_death = function(game, me, aura) game:apply(game.you, back, aura.stacks) end,
  }
  does[id .. "_home"] = true
  aura { id = id, name = name, max_stacks = most * 2, lasts = lasts, effects = does }
end

effect { id = "squeezed", name = "Squeezed", bad = true, text = "its next attack does {n} less damage", adds = "damage_lost" }
effect {
  id = "mauled", name = "Mauled", bad = true, text = "it takes {n} damage after its next attack",
  on_swing = { hurt(n), cure("mauled") },
}
hex("gripped", "Bear’s Grip", "bear", nil, { squeezed = grip, mauled = grip })

effect {
  id = "bites", name = "Bites", bad = true, text = "it takes {n} damage as each of your turns starts",
  on_turn = { hurt(n) },
}
hex("bitten", "Wolf at the Door", "wolf", bites, { bites = bite })

effect {
  id = "overshadowed", name = "Overshadowed", bad = true, signs = { "miss" },
  text = "its attacks from rank 3 or further back miss, once for each Hawk",
  only_if = function(game, me, attack) return not attack.in_front end,
  before_hurting = { stop(), use_up() },
}
hex("shadowed", "Hawk’s Shadow", "hawk", nil, { overshadowed = true })

-- What a hex card does, if you have any of its spirits.
local function haunts(id, name, spirit, aura, text, sign)
  effect {
    id = id, name = name, text = text, signs = { sign },
    lights_up = function(game) return game:stacks(game.you, spirit) > 0 end,
    on_attack = function(game, me, attack)
      local count = game:stacks(game.you, spirit)
      if attack.target and count > 0 then game:apply(attack.target, aura, count) end
    end,
    on_play = function(game) spend_all(game, spirit) end,
  }
end

haunts("gripping", "Gripping", "bear", "gripped",
  "spend every Bear: for each, its next attack does " .. grip .. " less damage and it takes " .. grip, "held > -" .. grip .. " damage " .. grip .. " hurt")
card {
  id = "bears_grip", class = "shaman", name = "Bear’s Grip", cost = 2,
  description = "Apply Weaken {weaken}. Spend every Bear. For each, its next attack deals 8 less and it takes 8.",
  on_use = { apply("weaken", 2) }, while_used = { effects = { gripping = true } },
}

haunts("stalking", "Stalking", "wolf", "bitten",
  "spend every Wolf: for each, it takes " .. bite .. " as each of your next " .. bites .. " turns starts", "held > each_turn " .. bite .. " hurt")
card {
  id = "wolf_at_the_door", class = "shaman", name = "Wolf at the Door", cost = 2,
  description = "Apply Bleeding {bleeding}. Spend every Wolf. It takes 5 for each, as your next 2 turns start.",
  on_use = { apply("bleeding", 2) }, while_used = { effects = { stalking = true } },
}

haunts("shadowing", "Shadowing", "hawk", "shadowed",
  "spend every Hawk: for each, one of its attacks from ranks 3 to 6 misses", "held > miss")
card {
  id = "hawks_shadow", class = "shaman", name = "Hawk’s Shadow", cost = 2,
  description = "Apply Vulnerability {vulnerability}. Spend every Hawk. For each, one attack from ranks 3 to 6 misses.",
  on_use = { apply("vulnerability", 2, "hit") }, while_used = { effects = { shadowing = true } },
}

-- A way to get your link back, or out of a hex that isn't going to go off. The spirits come back at once, so you
-- can use them again this turn.
local function call_back(game, target, hexed, spirit)
  local count = game:stacks(target, hexed)
  if count > 0 then
    game:spend(target, hexed, count)
    game:apply(game.you, spirit, count)
  end
end

effect {
  id = "calling_back", name = "Calling Back", signs = { "later > held" },
  text = "every spirit haunting it comes back to you",
  lights_up = function(game)
    return game:enemy_stacks("gripped") + game:enemy_stacks("bitten") + game:enemy_stacks("shadowed") > 0
  end,
  on_attack = function(game, me, attack)
    if attack.target then
      call_back(game, attack.target, "gripped", "bear")
      call_back(game, attack.target, "bitten", "wolf")
      call_back(game, attack.target, "shadowed", "hawk")
    end
  end,
}
card {
  id = "call_back", class = "shaman", name = "Call Back", cost = 1,
  description = "Deal {damage}. Every spirit haunting it comes back to you.",
  on_use = { damage(3) }, while_used = { effects = { calling_back = true } },
}
