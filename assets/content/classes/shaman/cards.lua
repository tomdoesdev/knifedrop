-- The cards that wake and call spirits, and the ones that spend them to hit, block or draw. hexes.lua has the ones that send
-- them to haunt an enemy. You can be offered any of these after a fight. For now, they're the cards from the test
-- version, so they aren't balanced. All names and numbers are examples.

-- Cards that wake or call spirits. Waking brings home every spirit that's resting, so you can use it now. Calling gives
-- you one more, even if you have some already.

local function wake(game, spirit) game:apply(game.you, spirit, game:spend_all(game.you, spirit .. "_back")) end

effect {
  id = "waking", name = "Waking", signs = { "held" }, text = "wake every dormant spirit, so it's ready now",
  lights_up = function(game)
    return game:stacks(game.you, "bear_back") + game:stacks(game.you, "wolf_back") + game:stacks(game.you, "hawk_back") > 0
  end,
  on_play = function(game)
    wake(game, "bear")
    wake(game, "wolf")
    wake(game, "hawk")
  end,
}

card {
  id = "thick_hide", class = "shaman", name = "Thick Hide", cost = "1-6", role = "defensive",
  description = "Gain {block}.",
  on_use = { block(8) },
  stars = {
    { on_use = { block(12) } },
    { keywords = { "retain" }, on_use = { block(16) } },
  },
}

card {
  id = "keen_eye", class = "shaman", name = "Keen Eye", cost = "1-6",
  description = "Apply Vulnerability {vulnerability}. Call a Hawk.",
  on_use = { apply("vulnerability", 2, "hit"), gain("hawk") },
}

-- A card that's cheaper while a Hawk is with you. It doesn't spend the Hawk. It interrupts everyone before it hits, so
-- nobody's guarding whoever you aim it at.
effect {
  id = "circling", name = "Circling", text = "it takes a die that shows 1 less if you have a Hawk with you", signs = { "held > -1 die" },
  lights_up = function(game) return game:stacks(game.you, "hawk") > 0 end,
  before_cost = function(game) return game:stacks(game.you, "hawk") > 0 and 1 or 0 end,
}
card {
  id = "hawks_cry", class = "shaman", name = "Hawk’s Cry", cost = "1-6",
  description = "Interrupt every enemy, so they can’t guard each other. Then deal {damage}. Takes a die 1 lower if you have a Hawk.",
  on_use = { apply_all("interrupted"), damage(4) }, while_used = { effects = { circling = true } },
}

-- Rend follows up on a Wolf. It hits harder for each Bleeding on whoever it lands on, and leaves the Bleeding there.
local damage_for_each = 1
effect {
  id = "rending", name = "Rending", text = "deal " .. damage_for_each .. " more damage for each Bleeding on the target",
  signs = { "hurt > +" .. damage_for_each .. " damage" },
  lights_up = function(game) return game:enemy_stacks("bleeding") > 0 end,
  before_blow = function(game, me, hit) return damage_for_each * game:stacks(hit.target, "bleeding") end,
}
card {
  id = "rend", class = "shaman", name = "Rend", cost = "1-6",
  description = "Deal {damage}, and 1 more for each Bleeding on it.",
  on_use = { damage(8) }, while_used = { effects = { rending = true } },
}

-- Cards that spend spirits.

-- A card spends every spirit of its kind, and does more for each. What it does on top of its normal job is an
-- effect of its own. on_attack comes each time the card happens, and on_play comes once, after all of them. So
-- if you overexert, you pay once and get it twice. There's no target the second time if the first defeated them.

-- How much you get for having 1, 2 or 3 of something.
local function level(count, one, two, three)
  if count == 0 then return 0 end
  if count == 1 then return one end
  if count == 2 then return two end
  return three
end

-- Unleashing tires a spirit out. It comes back next turn, but only as one, however many you spent.
local function spend_all(game, spirit)
  if game:spend_all(game.you, spirit) > 0 then game:apply(game.you, spirit .. "_back", 1) end
end

local function gain_block(game, n)
  if n > 0 then game:gain_block(n) end
end

local function draw_cards(game, n)
  if n > 0 then game:draw(n) end
end

-- Wolves add to the card's own damage, so it already shows you how much you'd do.
local function wolves_hit(id, name, a, b, c)
  effect {
    id = id, name = name, signs = { "held > +" .. a .. " damage or +" .. b .. " damage or +" .. c .. " damage" },
    text = "spend every Wolf to deal " .. a .. ", " .. b .. " or " .. c .. " more damage",
    lights_up = function(game) return game:stacks(game.you, "wolf") > 0 end,
    before_attack = function(game) return level(game:stacks(game.you, "wolf"), a, b, c) end,
    on_play = function(game) spend_all(game, "wolf") end,
  }
end

local function bears_block(id, name, a, b, c)
  effect {
    id = id, name = name, signs = { "held > " .. a .. " block or " .. b .. " block or " .. c .. " block" },
    text = "spend every Bear to gain " .. a .. ", " .. b .. " or " .. c .. " block",
    lights_up = function(game) return game:stacks(game.you, "bear") > 0 end,
    on_attack = function(game) gain_block(game, level(game:stacks(game.you, "bear"), a, b, c)) end,
    on_play = function(game) spend_all(game, "bear") end,
  }
end

effect {
  id = "swooping", name = "Swooping", signs = { "held > 1 draw or 2 draw or 4 draw" },
  text = "spend every Hawk to draw 1, 2 or 4 cards",
  lights_up = function(game) return game:stacks(game.you, "hawk") > 0 end,
  on_attack = function(game) draw_cards(game, level(game:stacks(game.you, "hawk"), 1, 2, 4)) end,
  on_play = function(game) spend_all(game, "hawk") end,
}
card {
  id = "swoop", class = "shaman", name = "Swoop", cost = "1-6",
  description = "Deal {damage}. Spend every Hawk: draw 1, 2 or 4.",
  on_use = { damage(3) }, while_used = { effects = { swooping = true } },
}

local hunting = 5
effect {
  id = "hunting", name = "Hunting", signs = { "held > +" .. hunting .. " damage " .. hunting .. " block draw" },
  text = "spend every spirit: each Wolf deals " .. hunting .. " more damage, each Bear gives you " .. hunting .. " block, and each Hawk draws a card",
  lights_up = function(game)
    return game:stacks(game.you, "wolf") + game:stacks(game.you, "bear") + game:stacks(game.you, "hawk") > 0
  end,
  before_attack = function(game) return hunting * game:stacks(game.you, "wolf") end,
  on_attack = function(game)
    gain_block(game, hunting * game:stacks(game.you, "bear"))
    draw_cards(game, game:stacks(game.you, "hawk"))
  end,
  on_play = function(game)
    spend_all(game, "wolf")
    spend_all(game, "bear")
    spend_all(game, "hawk")
  end,
}
card {
  id = "wild_hunt", class = "shaman", name = "Wild Hunt", cost = "1-6",
  description = "Deal {damage}. Spend every spirit. Each Wolf adds 5, each Bear blocks 5 and each Hawk draws 1.",
  on_use = { damage(8) }, while_used = { effects = { hunting = true } },
}

-- Snap and Shelter are cheap, so they're best when you only have one or two.

wolves_hit("snapping", "Snapping", 5, 8, 11)
card {
  id = "snap", class = "shaman", name = "Snap", cost = "1-6",
  description = "Deal {damage}. Spend every Wolf to add 5, 8 or 11.",
  on_use = { damage(3) }, while_used = { effects = { snapping = true } },
}

bears_block("bears_shelter", "Sheltering", 5, 8, 11)
card {
  id = "shelter", class = "shaman", name = "Shelter", cost = "1-6",
  description = "Deal {damage}. Spend every Bear: gain 5, 8 or 11 block.",
  on_use = { damage(2) }, while_used = { effects = { bears_shelter = true } },
}

local standing = 3
effect {
  id = "standing", name = "Standing", signs = { "held > +" .. standing .. " damage " .. standing .. " block", "2 held > delay" },
  text = "spend every Wolf and Bear: each Wolf deals " .. standing .. " more damage, each Bear gives you " .. standing .. " block, and spending both delays the enemy's attack",
  lights_up = function(game) return game:stacks(game.you, "wolf") + game:stacks(game.you, "bear") > 0 end,
  before_attack = function(game) return standing * game:stacks(game.you, "wolf") end,
  on_attack = function(game, me, attack)
    local bears = game:stacks(game.you, "bear")
    gain_block(game, standing * bears)
    if attack.target and bears > 0 and game:stacks(game.you, "wolf") > 0 then game:delay(attack.target) end
  end,
  on_play = function(game)
    spend_all(game, "wolf")
    spend_all(game, "bear")
  end,
}
card {
  id = "stand_together", class = "shaman", name = "Stand Together", cost = "1-6",
  description = "Deal {damage}. Spend every Wolf to add 3 and every Bear to block 3. With both, delay its attack.",
  on_use = { damage(6) }, while_used = { effects = { standing = true } },
}

-- The older cards, from before the Shaman called spirits. You don't start with them, but you can be offered them.
-- "on_strike" lands on a rank next turn. "on_turn" is what something you've put in the line does each turn, from an
-- empty rank.

card {
  id = "lightning", class = "shaman", name = "Lightning", cost = "1-6",
  description = "Deal {damage} to a rank {timing}.",
  on_strike = { damage(10) },
}

card {
  id = "totem", class = "shaman", name = "Totem", cost = "1-6",
  description = "Each turn, deal {damage} to the enemy on each side.",
  on_turn = { damage(3) },
}

card {
  id = "rain", class = "shaman", name = "Rain", cost = "1-6",
  description = "Heal {heal}.\nApply Vulnerability {vulnerability} to all enemies.",
  on_use = { heal(3), apply_all("vulnerability", 2, 2) },
}
