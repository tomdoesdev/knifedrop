-- The cards that send your spirits to haunt an enemy, and the one that calls them back. All names and numbers are
-- examples.
--
-- A hex has two parts: what it does while it haunts an enemy, and what it does if you call it back early. The enemy
-- has a stack for each spirit, and each makes both parts stronger. If you overexert, it gets twice as many, so
-- max_stacks is twice the most spirits you can have. An enemy can have a hex of every kind at once.
--
-- Each one is written out in full, so that the card builder can show its numbers and change them. In an aura's
-- effects, the number is how much each spirit does. The cards read it from there, so only change it there:
-- {gripped.mauled} is how strong mauled is in the aura gripped, and {bitten.lasts} is how many turns bitten lasts.

-- What a hex card does, if you have any of its spirits: it spends them all, and they haunt whoever it's aimed at.
local function haunt(game, attack, spirit, hexed)
  local count = game:stacks(game.you, spirit)
  if attack.target and count > 0 then game:apply(attack.target, hexed, count) end
end

local function spend_all(game, spirit)
  local count = game:stacks(game.you, spirit)
  if count > 0 then game:spend(game.you, spirit, count) end
end

-- Bear's Grip: it goes off when the enemy next attacks.

effect { id = "squeezed", name = "Squeezed", bad = true, text = "its next attack does {n} less damage", adds = "damage_lost" }
effect {
  id = "mauled", name = "Mauled", bad = true, text = "it takes {n} damage after its next attack",
  on_swing = { hurt(n), cure("mauled") },
}
effect {
  id = "gripped_called", name = "Bear’s Grip Called Back", bad = true,
  text = "if you call it back, it gets Bleeding {n}",
  on_called_back = { apply("bleeding", n) },
}
effect {
  id = "gripped_home", name = "Bear’s Grip Returns", bad = true, signs = { "death > held" },
  text = "if it dies first, you get the spirits back next turn",
  on_death = function(game, me, aura) game:apply(game.you, "bear_back", aura.stacks) end,
}
aura {
  id = "gripped", name = "Bear’s Grip", max_stacks = 6,
  effects = { squeezed = 8, mauled = 8, gripped_called = 3, gripped_home = true },
}
effect {
  id = "gripping", name = "Gripping", signs = { "held > -{gripped.squeezed} damage {gripped.mauled} hurt" },
  text = "spend every Bear: for each, its next attack does {gripped.squeezed} less damage and it takes {gripped.mauled}",
  lights_up = function(game) return game:stacks(game.you, "bear") > 0 end,
  on_attack = function(game, me, attack) haunt(game, attack, "bear", "gripped") end,
  on_play = function(game) spend_all(game, "bear") end,
}
card {
  id = "bears_grip", class = "shaman", name = "Bear’s Grip", cost = 2,
  description = "Apply Weaken {weaken}. Spend Bears: its next attack deals {gripped.squeezed} less and it takes {gripped.mauled}, each. Call back: Bleeding {gripped.gripped_called} each.",
  on_use = { apply("weaken", 2) }, while_used = { effects = { gripping = true } },
}

-- Wolf at the Door: it goes off as each of your turns starts, for as many turns as it lasts.

effect {
  id = "bites", name = "Bites", bad = true, text = "it takes {n} damage as each of your turns starts",
  on_turn = { hurt(n) },
}
effect {
  id = "bitten_called", name = "Wolf at the Door Called Back", bad = true,
  text = "if you call it back, it takes {n} damage",
  on_called_back = { hurt(n) },
}
effect {
  id = "bitten_home", name = "Wolf at the Door Returns", bad = true, signs = { "death > held" },
  text = "if it dies first, you get the spirits back next turn",
  on_death = function(game, me, aura) game:apply(game.you, "wolf_back", aura.stacks) end,
}
aura {
  id = "bitten", name = "Wolf at the Door", max_stacks = 6, lasts = 2,
  effects = { bites = 5, bitten_called = 4, bitten_home = true },
}
effect {
  id = "stalking", name = "Stalking", signs = { "held > each_turn {bitten.bites} hurt" },
  text = "spend every Wolf: for each, it takes {bitten.bites} as each of your turns starts, until the hex ends",
  lights_up = function(game) return game:stacks(game.you, "wolf") > 0 end,
  on_attack = function(game, me, attack) haunt(game, attack, "wolf", "bitten") end,
  on_play = function(game) spend_all(game, "wolf") end,
}
card {
  id = "wolf_at_the_door", class = "shaman", name = "Wolf at the Door", cost = 2,
  description = "Apply Bleeding {bleeding}. Spend Wolves: it takes {bitten.bites} each as your next {bitten.lasts} turns start. Call back: it takes {bitten.bitten_called} each.",
  on_use = { apply("bleeding", 2) }, while_used = { effects = { stalking = true } },
}

-- Hawk's Shadow: it goes off when the enemy attacks from rank 3 or further back.

effect {
  id = "overshadowed", name = "Overshadowed", bad = true, signs = { "miss" },
  text = "its attacks from rank 3 or further back miss, once for each Hawk",
  only_if = function(game, me, attack) return not attack.in_front end,
  before_hurting = { stop(), use_up() },
}
effect {
  id = "shadowed_called", name = "Hawk’s Shadow Called Back", bad = true, signs = { "held > n no step" },
  text = "if you call it back, it gets Immobilized {n}",
  on_called_back = function(game, me, aura) for _ = 1, aura.amount do game:apply(me, "immobilized") end end,
}
effect {
  id = "shadowed_home", name = "Hawk’s Shadow Returns", bad = true, signs = { "death > held" },
  text = "if it dies first, you get the spirits back next turn",
  on_death = function(game, me, aura) game:apply(game.you, "hawk_back", aura.stacks) end,
}
aura {
  id = "shadowed", name = "Hawk’s Shadow", max_stacks = 6,
  effects = { overshadowed = true, shadowed_called = 1, shadowed_home = true },
}
effect {
  id = "shadowing", name = "Shadowing", signs = { "held > miss" },
  text = "spend every Hawk: for each, one of its attacks from ranks 3 to 6 misses",
  lights_up = function(game) return game:stacks(game.you, "hawk") > 0 end,
  on_attack = function(game, me, attack) haunt(game, attack, "hawk", "shadowed") end,
  on_play = function(game) spend_all(game, "hawk") end,
}
card {
  id = "hawks_shadow", class = "shaman", name = "Hawk’s Shadow", cost = 2,
  description = "Apply Vulnerability {vulnerability}.\nSpend Hawks: 1 attack each from rank 3+ misses. Call back: Immobilized {shadowed.shadowed_called} each.",
  on_use = { apply("vulnerability", 2, "hit") }, while_used = { effects = { shadowing = true } },
}

-- A way to get your link back, or out of a hex that isn't going to go off. Each hex does its second part, and the
-- spirits come back at once, so you can use them again this turn.
local function call_back(game, target, hexed, spirit)
  local count = game:call_back(target, hexed)
  if count > 0 then game:apply(game.you, spirit, count) end
end

effect {
  id = "calling_back", name = "Calling Back", signs = { "later > held" },
  text = "every spirit haunting it comes back to you, and each hex does its call back part",
  lights_up = function(game)
    return game:enemy_stacks("gripped") + game:enemy_stacks("bitten") + game:enemy_stacks("shadowed") > 0
  end,
  on_attack = function(game, me, attack)
    if attack.target then
      call_back(game, attack.target, "gripped", "bear")
      call_back(game, attack.target, "shadowed", "hawk")
      call_back(game, attack.target, "bitten", "wolf") -- last, because it can defeat them
    end
  end,
}
card {
  id = "call_back", class = "shaman", name = "Call Back", cost = 1,
  description = "Deal {damage}. Every spirit haunting it comes back to you, and does its call back part.",
  on_use = { damage(3) }, while_used = { effects = { calling_back = true } },
}
