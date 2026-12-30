-- A first try at the new Shaman, to play and to test with. docs/shaman.md says what it's for.
-- Only tests and scenarios load this file, so you can't find any of it in the game.
--
-- Some cards call a spirit. Others spend every spirit of a kind, and do more for each one. All names
-- and numbers are examples.

-- How many of each spirit you can have.
local most = 3

-- A spirit does nothing by itself. It's only there to be counted and spent. The symbols on
-- a card say "held", because they can't show which spirit it is. Pictures and movements for them are
-- in scenarios/look.
local function spirit(id, name, text, sign)
  effect { id = id, name = name, text = text, signs = { sign }, marker = true }
  aura { id = id, name = name, max_stacks = most, effects = { [id] = true } }
end

spirit("debug_wolf", "Wolf", "some cards spend Wolves to do more damage", "held > damage")
spirit("debug_bear", "Bear", "some cards spend Bears to give you block", "held > block")
spirit("debug_hawk", "Hawk", "some cards spend Hawks to draw cards", "held > draw")

-- Cards that call.

card {
  id = "debug_claw", name = "Claw", cost = 2,
  description = "Deal {damage}. Call a Wolf.",
  on_use = { damage(4), gain("debug_wolf") },
}

card {
  id = "debug_thick_hide", name = "Thick Hide", cost = 2,
  description = "Gain {block}. Call a Bear.",
  on_use = { block(5), gain("debug_bear") },
}

card {
  id = "debug_keen_eye", name = "Keen Eye", cost = 1,
  description = "Apply Vulnerability {vulnerability}. Call a Hawk.",
  on_use = { apply("vulnerability", 2, "hit"), gain("debug_hawk") },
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

local function spend_all(game, spirit)
  local count = game:stacks(game.you, spirit)
  if count > 0 then game:spend(game.you, spirit, count) end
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
    lights_up = function(game) return game:stacks(game.you, "debug_wolf") > 0 end,
    before_attack = function(game) return level(game:stacks(game.you, "debug_wolf"), a, b, c) end,
    on_play = function(game) spend_all(game, "debug_wolf") end,
  }
end

local function bears_block(id, name, a, b, c)
  effect {
    id = id, name = name, signs = { "held > " .. a .. " block or " .. b .. " block or " .. c .. " block" },
    text = "spend every Bear to gain " .. a .. ", " .. b .. " or " .. c .. " block",
    lights_up = function(game) return game:stacks(game.you, "debug_bear") > 0 end,
    on_attack = function(game) gain_block(game, level(game:stacks(game.you, "debug_bear"), a, b, c)) end,
    on_play = function(game) spend_all(game, "debug_bear") end,
  }
end

effect {
  id = "debug_swooping", name = "Swooping", signs = { "held > 1 draw or 2 draw or 4 draw" },
  text = "spend every Hawk to draw 1, 2 or 4 cards",
  lights_up = function(game) return game:stacks(game.you, "debug_hawk") > 0 end,
  on_attack = function(game) draw_cards(game, level(game:stacks(game.you, "debug_hawk"), 1, 2, 4)) end,
  on_play = function(game) spend_all(game, "debug_hawk") end,
}
card {
  id = "debug_swoop", name = "Swoop", cost = 1,
  description = "Deal {damage}. Spend every Hawk: draw 1, 2 or 4.",
  on_use = { damage(3) }, while_used = { effects = { debug_swooping = true } },
}

wolves_hit("debug_rending", "Rending", 5, 12, 21)
card {
  id = "debug_rend", name = "Rend", cost = 2,
  description = "Deal {damage}. Spend every Wolf to add 5, 12 or 21.",
  on_use = { damage(5) }, while_used = { effects = { debug_rending = true } },
}

bears_block("debug_mauling", "Mauling", 5, 12, 21)
card {
  id = "debug_maul", name = "Maul", cost = 3,
  description = "Deal {damage}. Spend every Bear: gain 5, 12 or 21 block.",
  on_use = { damage(8) }, while_used = { effects = { debug_mauling = true } },
}

local hunting = 5
effect {
  id = "debug_hunting", name = "Hunting", signs = { "held > +" .. hunting .. " damage " .. hunting .. " block draw" },
  text = "spend every spirit: each Wolf deals " .. hunting .. " more damage, each Bear gives you " .. hunting .. " block, and each Hawk draws a card",
  lights_up = function(game)
    return game:stacks(game.you, "debug_wolf") + game:stacks(game.you, "debug_bear") + game:stacks(game.you, "debug_hawk") > 0
  end,
  before_attack = function(game) return hunting * game:stacks(game.you, "debug_wolf") end,
  on_attack = function(game)
    gain_block(game, hunting * game:stacks(game.you, "debug_bear"))
    draw_cards(game, game:stacks(game.you, "debug_hawk"))
  end,
  on_play = function(game)
    spend_all(game, "debug_wolf")
    spend_all(game, "debug_bear")
    spend_all(game, "debug_hawk")
  end,
}
card {
  id = "debug_wild_hunt", name = "Wild Hunt", cost = 4,
  description = "Deal {damage}. Spend every spirit. Each Wolf adds 5, each Bear blocks 5 and each Hawk draws 1.",
  on_use = { damage(8) }, while_used = { effects = { debug_hunting = true } },
}

-- Snap and Shelter are cheap, so they're best when you only have one or two. Rend and Maul are best with 3.

wolves_hit("debug_snapping", "Snapping", 5, 8, 11)
card {
  id = "debug_snap", name = "Snap", cost = 1,
  description = "Deal {damage}. Spend every Wolf to add 5, 8 or 11.",
  on_use = { damage(3) }, while_used = { effects = { debug_snapping = true } },
}

bears_block("debug_sheltering", "Sheltering", 5, 8, 11)
card {
  id = "debug_shelter", name = "Shelter", cost = 1,
  description = "Deal {damage}. Spend every Bear: gain 5, 8 or 11 block.",
  on_use = { damage(2) }, while_used = { effects = { debug_sheltering = true } },
}

local standing = 3
effect {
  id = "debug_standing", name = "Standing", signs = { "held > +" .. standing .. " damage " .. standing .. " block", "2 held > delay" },
  text = "spend every Wolf and Bear: each Wolf deals " .. standing .. " more damage, each Bear gives you " .. standing .. " block, and spending both delays the enemy's attack",
  lights_up = function(game) return game:stacks(game.you, "debug_wolf") + game:stacks(game.you, "debug_bear") > 0 end,
  before_attack = function(game) return standing * game:stacks(game.you, "debug_wolf") end,
  on_attack = function(game, me, attack)
    local bears = game:stacks(game.you, "debug_bear")
    gain_block(game, standing * bears)
    if attack.target and bears > 0 and game:stacks(game.you, "debug_wolf") > 0 then game:delay(attack.target) end
  end,
  on_play = function(game)
    spend_all(game, "debug_wolf")
    spend_all(game, "debug_bear")
  end,
}
card {
  id = "debug_stand_together", name = "Stand Together", cost = 3,
  description = "Deal {damage}. Spend every Wolf to add 3 and every Bear to block 3. With both, delay its attack.",
  on_use = { damage(6) }, while_used = { effects = { debug_standing = true } },
}

-- Who to play it as.

-- Only 2 kinds of spirit, to see if that's easier to follow.

class {
  id = "debug_two_spirits", name = "Debug Two Spirits", text = "You call Wolves and Bears, then spend them",
  deck = {
    "debug_claw", "debug_claw", "debug_claw", "debug_claw",
    "debug_thick_hide", "debug_thick_hide", "debug_thick_hide", "debug_thick_hide",
    "debug_rend", "debug_rend", "debug_maul", "debug_snap", "debug_shelter", "debug_stand_together",
  },
}

adventurer {
  id = "debug_pack_caller", name = "Debug Pack Caller", class = "debug_two_spirits", recovery = 2, slots = 0, passive = "No passive",
  ability = { name = "Debug fingers", description = "Draw a bonus card.", on_use = { draw_bonus(1) } },
}

-- And with Hawks too.

class {
  id = "debug_three_spirits", name = "Debug Three Spirits", text = "You call Wolves, Bears and Hawks, then spend them",
  deck = {
    "debug_claw", "debug_claw", "debug_claw", "debug_thick_hide", "debug_thick_hide", "debug_thick_hide",
    "debug_keen_eye", "debug_keen_eye", "debug_keen_eye",
    "debug_rend", "debug_maul", "debug_swoop", "debug_snap", "debug_shelter", "debug_stand_together", "debug_wild_hunt",
  },
}

adventurer {
  id = "debug_hawk_caller", name = "Debug Hawk Caller", class = "debug_three_spirits", recovery = 2, slots = 0, passive = "No passive",
  ability = { name = "Debug fingers", description = "Draw a bonus card.", on_use = { draw_bonus(1) } },
}

-- Spirit Link: each spirit helps you while it's with you. If you spend it, or send it to haunt an enemy, that
-- stops until you have it again. How much you get is worked out again whenever you call, spend or lose one.

-- How much each spirit gives you.
local link = 1

local function linked(id, name, spirit, boon, text, sign)
  effect {
    id = id, name = name, text = text, signs = { sign }, keeps_up = boon,
    how_much = function(game) return link * game:stacks(game.you, spirit) end,
  }
end

linked("debug_link_bear", "Bear Link", "debug_bear", "protection", "you have Protection " .. link .. " for each Bear with you", "held > -" .. link .. " hurt")
linked("debug_link_wolf", "Wolf Link", "debug_wolf", "fierce", "you have Fierce " .. link .. " for each Wolf with you", "held > +" .. link .. " damage")
linked("debug_link_hawk", "Hawk Link", "debug_hawk", "debug_alacrity", "you have Alacrity " .. link .. " for each Hawk with you", "held > +" .. link .. " breath")

-- Hexes: you spend every spirit of a kind, and they haunt an enemy until something sets them off. The enemy has
-- a stack for each spirit, and each makes the hex stronger. If you overexert, it gets twice as many.

-- For each spirit: how much Bears weaken an attack and hurt, and how much Wolves bite. Then how many times they bite.
local grip, bite, bites = 8, 5, 2

-- And what a hex does if you call it back early, for each spirit that's still there: how much Bears make it bleed,
-- how much Wolves bite, and how many turns Hawks pin it for.
local bleed, snap, pin = 3, 4, 1

-- If a hexed enemy dies first, you get the spirits back, but only as your next turn starts. Otherwise the card
-- that defeated them could spend the spirits as they arrive, for nothing.
local function coming_back(spirit, name, many)
  local id = spirit .. "_back"
  effect {
    id = id, name = name .. " Coming Back", signs = { "later > n held" },
    text = many .. " come back as your next turn starts: {n}",
    on_turn = { gain(spirit, n), cure(id) },
  }
  aura { id = id, name = name .. " Coming Back", max_stacks = most * 2, effects = { [id] = 1 } }
end

coming_back("debug_bear", "Bear", "Bears")
coming_back("debug_wolf", "Wolf", "Wolves")
coming_back("debug_hawk", "Hawk", "Hawks")

-- An enemy can have a hex of every kind at once.
local function hex(id, name, spirit, lasts, does, called, n, text, signs)
  local back = spirit .. "_back"
  effect {
    id = id .. "_home", name = name .. " Returns", bad = true, signs = { "death > held" },
    text = "if it dies first, you get the spirits back next turn",
    on_death = function(game, me, aura) game:apply(game.you, back, aura.stacks) end,
  }
  does[id .. "_home"] = true
  effect {
    id = id .. "_called", name = name .. " Called Back", bad = true, signs = signs,
    text = "if you call it back, " .. text, on_called_back = called,
  }
  does[id .. "_called"] = n
  aura { id = id, name = name, max_stacks = most * 2, lasts = lasts, effects = does }
end

effect { id = "debug_squeezed", name = "Squeezed", bad = true, text = "its next attack does {n} less damage", adds = "damage_lost" }
effect {
  id = "debug_mauled", name = "Mauled", bad = true, text = "it takes {n} damage after its next attack",
  on_swing = { hurt(n), cure("debug_mauled") },
}
hex("debug_gripped", "Bear’s Grip", "debug_bear", nil, { debug_squeezed = grip, debug_mauled = grip },
  { apply("bleeding", n) }, bleed, "it gets Bleeding {n}")

effect {
  id = "debug_bites", name = "Bites", bad = true, text = "it takes {n} damage as each of your turns starts",
  on_turn = { hurt(n) },
}
hex("debug_bitten", "Wolf at the Door", "debug_wolf", bites, { debug_bites = bite },
  { hurt(n) }, snap, "it takes {n} damage")

effect {
  id = "debug_overshadowed", name = "Overshadowed", bad = true, signs = { "miss" },
  text = "its attacks from rank 3 or further back miss, once for each Hawk",
  only_if = function(game, me, attack) return not attack.in_front end,
  before_hurting = { stop(), use_up() },
}
hex("debug_shadowed", "Hawk’s Shadow", "debug_hawk", nil, { debug_overshadowed = true },
  function(game, me, aura) for _ = 1, aura.amount do game:apply(me, "immobilized") end end,
  pin, "it gets Immobilized {n}", { "held > n no step" })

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

haunts("debug_gripping", "Gripping", "debug_bear", "debug_gripped",
  "spend every Bear: for each, its next attack does " .. grip .. " less damage and it takes " .. grip, "held > -" .. grip .. " damage " .. grip .. " hurt")
card {
  id = "debug_bears_grip", name = "Bear’s Grip", cost = 2,
  description = "Apply Weaken {weaken}. Spend Bears: its next attack deals 8 less and it takes 8, each. Call back: Bleeding 3 each.",
  on_use = { apply("weaken", 2) }, while_used = { effects = { debug_gripping = true } },
}

haunts("debug_stalking", "Stalking", "debug_wolf", "debug_bitten",
  "spend every Wolf: for each, it takes " .. bite .. " as each of your next " .. bites .. " turns starts", "held > each_turn " .. bite .. " hurt")
card {
  id = "debug_wolf_at_the_door", name = "Wolf at the Door", cost = 2,
  description = "Apply Bleeding {bleeding}. Spend Wolves: it takes 5 each as your next 2 turns start. Call back: it takes 4 each.",
  on_use = { apply("bleeding", 2) }, while_used = { effects = { debug_stalking = true } },
}

haunts("debug_shadowing", "Shadowing", "debug_hawk", "debug_shadowed",
  "spend every Hawk: for each, one of its attacks from ranks 3 to 6 misses", "held > miss")
card {
  id = "debug_hawks_shadow", name = "Hawk’s Shadow", cost = 2,
  description = "Apply Vulnerability {vulnerability}. Spend Hawks: 1 attack each from rank 3+ misses. Call back: Immobilized 1 each.",
  on_use = { apply("vulnerability", 2, "hit") }, while_used = { effects = { debug_shadowing = true } },
}

-- A way to get your link back, or out of a hex that isn't going to go off. Each hex does its second part, and the
-- spirits come back at once, so you can use them again this turn.
local function call_back(game, target, hexed, spirit)
  local count = game:call_back(target, hexed)
  if count > 0 then game:apply(game.you, spirit, count) end
end

effect {
  id = "debug_calling_back", name = "Calling Back", signs = { "later > held" },
  text = "every spirit haunting it comes back to you, and each hex does its call back part",
  lights_up = function(game)
    return game:enemy_stacks("debug_gripped") + game:enemy_stacks("debug_bitten") + game:enemy_stacks("debug_shadowed") > 0
  end,
  on_attack = function(game, me, attack)
    if attack.target then
      call_back(game, attack.target, "debug_gripped", "debug_bear")
      call_back(game, attack.target, "debug_shadowed", "debug_hawk")
      call_back(game, attack.target, "debug_bitten", "debug_wolf") -- last, because it can defeat them
    end
  end,
}
card {
  id = "debug_call_back", name = "Call Back", cost = 1,
  description = "Deal {damage}. Every spirit haunting it comes back to you, and does its call back part.",
  on_use = { damage(3) }, while_used = { effects = { debug_calling_back = true } },
}

class {
  id = "debug_hexes", name = "Debug Hexes", text = "Your spirits help you, until you send them away",
  always = { effects = { debug_link_bear = true, debug_link_wolf = true, debug_link_hawk = true } },
  deck = {
    "debug_claw", "debug_claw", "debug_claw", "debug_thick_hide", "debug_thick_hide", "debug_thick_hide",
    "debug_keen_eye", "debug_keen_eye", "debug_keen_eye",
    "debug_bears_grip", "debug_bears_grip", "debug_wolf_at_the_door", "debug_wolf_at_the_door",
    "debug_hawks_shadow", "debug_hawks_shadow", "debug_call_back", "debug_call_back", "debug_rend", "debug_maul", "debug_swoop",
  },
}

adventurer {
  id = "debug_hexer", name = "Debug Hexer", class = "debug_hexes", recovery = 2, slots = 0, passive = "Spirit Link: spirits help you while they're with you",
  ability = { name = "Debug fingers", description = "Draw a bonus card.", on_use = { draw_bonus(1) } },
}

-- Who to play it against. They're as tough as the real ones were when this was written, so the
-- fights last about as long.

enemy {
  id = "debug_tough_brute", name = "Tough Brute", health = 24, fixed_start = true,
  plan = {
    { damage = 17, front = true, turns = 3, breaks = 19, winds_up = "lifts its heavy hammer" },
    { damage = 7, front = true },
  },
}

enemy {
  id = "debug_tough_archer", name = "Tough Archer", health = 16, fixed_start = true,
  plan = {
    { damage = 6, back = true },
    { damage = 14, back = true, turns = 2, breaks = 13, winds_up = "takes aim" },
  },
}

enemy {
  id = "debug_tough_ogre", name = "Tough Ogre", health = 66, fixed_start = true,
  plan = {
    { damage = 28, front = true, turns = 3, breaks = 42, winds_up = "raises its club" },
  },
}
