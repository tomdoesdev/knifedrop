-- The cards that send a spirit to haunt an enemy, and the ones that make it stronger or bring it home. All names and numbers
-- are examples.
--
-- A hex's stacks are its level, from 1 to 3. A Wolf's goes off as it lands, and again as each of your turns starts. The
-- others work for as long as they're there. A higher level does more, and Channel Spirits is the only way to raise one.
-- After each turn, it loses a level. At 0 it's over, and its spirit comes home. That helps you too, for each level it has.
--
-- A hex never ends on its first turn. So one that lands at level 1 softens 2 turns of attacks, and ends as your turn after
-- that starts. A Wolf bites then too, so it bites 3 times. The hidden auras called _new mark one that has just landed.
--
-- An enemy can have a hex of every kind at once, but you can't use a hex card on somebody who already has that hex. A
-- Hawk's copy doesn't get in the way.
--
-- Each one is written out in full, so that the card builder can show its numbers and change them. In an aura's
-- effects, the number is how much it does for each level. The cards read it from there, so only change it there:
-- {gripped.saps} is how strong saps is in the aura gripped.

local full_strength = 3 -- the highest level. It's max_stacks in each hex too

-- Each hex gets one of these as it lands, so that it can't end on its first turn. It clears itself after that turn, even
-- if you called the hex back first.
aura { id = "gripped_new", name = "New Bear’s Grip", hidden = true, lasts = 1 }
aura { id = "bitten_new", name = "New Wolf at the Door", hidden = true, lasts = 1 }
aura { id = "shadowed_new", name = "New Hawk’s Shadow", hidden = true, lasts = 1 }

-- Is this the hex's last turn?
local function is_ending(game, me, hexed)
  return game:stacks(me, hexed) == 1 and game:stacks(me, hexed .. "_new") == 0
end

local function wear_off(game, me, hexed)
  local ending = is_ending(game, me, hexed)
  game:spend_all(me, hexed .. "_new")
  if ending or game:stacks(me, hexed) > 1 then game:spend(me, hexed, 1) end
end

-- Bear's Grip: they hit softer, and you get some block when the Bear comes home.

effect {
  id = "saps", name = "Saps", bad = true, text = "its attacks do {n} less damage",
  adds = "damage_lost",
}
effect {
  id = "gripped_home", name = "Bear’s Welcome", bad = true, tags = { "bear_home" }, signs = { "later > n block" },
  text = "when the Bear comes home, you gain {n} block",
  on_turn = function(game, me, aura)
    if is_ending(game, me, "gripped") then game:gain_block(aura.amount) end
  end,
  on_death = { block(n) }, on_called_back = { block(n) },
}
effect {
  id = "gripped_fades", name = "Bear’s Grip Fades", bad = true, signs = { "each_turn > -1 held" }, after = { "gripped_home" },
  text = "it loses 1 level each turn, but it lasts at least 2 turns, with this one. Then the Bear comes home",
  on_applied = function(game, me) game:apply(me, "gripped_new", 1) end,
  on_turn = function(game, me) wear_off(game, me, "gripped") end,
}
aura {
  id = "gripped", name = "Bear’s Grip", max_stacks = 3,
  effects = { saps = 4, gripped_home = 3, gripped_fades = true },
}
card {
  id = "bears_grip", class = "shaman", name = "Bear’s Grip", cost = "bear", role = "defensive",
  description = "Send a {bear_spirit}. For 2 turns, its attacks do {gripped.saps} less for each level. Home: {gripped.gripped_home} block.",
  can_target = function(game, target) return game:stacks(target, "gripped") == 0 end,
  on_use = { apply("gripped", 1) },
}

-- Wolf at the Door: it hunts one enemy down, and you hit harder when it comes home.

effect {
  id = "bites", name = "Bites", bad = true, text = "it takes {n} damage now, and each turn",
  on_applied = { hurt(n) }, on_raised = { hurt(n) }, on_turn = { hurt(n) },
}
-- It lasts 2 turns, because the first ends as this turn starts, right after the Wolf comes home. If it comes home during
-- your turn, you get the rest of that turn as well.
aura { id = "howling", name = "Howl", max_stacks = 99, lasts = 2, effects = { fierce = 1 } }
effect {
  id = "bitten_home", name = "Wolf’s Welcome", bad = true, tags = { "wolf_home" }, signs = { "later > +n damage" },
  text = "when the Wolf comes home, your hits do {n} more damage until your next turn ends",
  on_turn = function(game, me, aura)
    if is_ending(game, me, "bitten") then game:apply(game.you, "howling", aura.amount) end
  end,
  on_death = { gain("howling", n) }, on_called_back = { gain("howling", n) },
}
effect {
  id = "bitten_fades", name = "Wolf at the Door Fades", bad = true, signs = { "each_turn > -1 held" }, after = { "bites", "bitten_home" },
  text = "it loses 1 level each turn, but it goes off on at least 3 turns, counting the one it lands on. Then the Wolf comes home",
  on_applied = function(game, me) game:apply(me, "bitten_new", 1) end,
  on_turn = function(game, me) wear_off(game, me, "bitten") end,
}
aura {
  id = "bitten", name = "Wolf at the Door", max_stacks = 3,
  effects = { bites = 5, bitten_home = 2, bitten_fades = true },
}
card {
  id = "wolf_at_the_door", class = "shaman", name = "Wolf at the Door", cost = "wolf", role = "offensive",
  description = "Now and for 2 more turns, it takes {bitten.bites} damage for each level. Home: Fierce {bitten.bitten_home}.",
  can_target = function(game, target) return game:stacks(target, "bitten") == 0 end,
  on_use = { apply("bitten", 1) },
}

-- Hawk's Shadow: Hawks support the other two. The enemy hits a little softer for as long as it's haunted, and any Bear
-- and Wolf hexes on somebody else spread to it.

effect {
  id = "overshadowed", name = "Overshadowed", bad = true, text = "its attacks do {n} less damage",
  adds = "damage_lost",
}
effect {
  id = "shadowed_home", name = "Hawk’s Welcome", bad = true, tags = { "hawk_home" }, signs = { "later > n draw" },
  text = "when the Hawk comes home, you draw {n}",
  on_turn = function(game, me, aura)
    if is_ending(game, me, "shadowed") then game:draw(aura.amount) end
  end,
  on_death = { draw(n) }, on_called_back = { draw(n) },
}
effect {
  id = "shadowed_fades", name = "Hawk’s Shadow Fades", bad = true, signs = { "each_turn > -1 held" }, after = { "shadowed_home" },
  text = "it loses 1 level each turn, but it lasts at least 2 turns, with this one. Then the Hawk comes home",
  on_applied = function(game, me) game:apply(me, "shadowed_new", 1) end,
  on_turn = function(game, me) wear_off(game, me, "shadowed") end,
}
aura {
  id = "shadowed", name = "Hawk’s Shadow", max_stacks = 3,
  effects = { overshadowed = 2, shadowed_home = 1, shadowed_fades = true },
}

-- The copies. Each starts at level 1, and does the same as the hex it came from. It wears off a turn sooner, because it can
-- end on its first turn. It has no spirit to send home, and you can't call it back.
effect {
  id = "gripped_copy_fades", name = "Bear’s Echo Fades", bad = true, signs = { "each_turn > -1 held" },
  text = "it loses 1 level each turn", on_turn = function(game, me) game:spend(me, "gripped_copy", 1) end,
}
aura {
  id = "gripped_copy", name = "Bear’s Echo", max_stacks = 3,
  effects = { saps = 4, gripped_copy_fades = true },
}
effect {
  id = "bitten_copy_fades", name = "Wolf’s Echo Fades", bad = true, signs = { "each_turn > -1 held" }, after = { "bites" },
  text = "it loses 1 level each turn", on_turn = function(game, me) game:spend(me, "bitten_copy", 1) end,
}
aura {
  id = "bitten_copy", name = "Wolf’s Echo", max_stacks = 3,
  effects = { bites = 5, bitten_copy_fades = true },
}

local function spread(game, target, hexed, copy)
  if game:enemy_stacks(hexed) > 0 and game:stacks(target, hexed) == 0 and game:stacks(target, copy) == 0 then
    game:apply(target, copy, 1)
  end
end

effect {
  id = "shadowing", name = "Shadowing", signs = { "others held > held" },
  text = "Bear and Wolf hexes on other enemies are copied to it",
  lights_up = function(game) return game:enemy_stacks("gripped") + game:enemy_stacks("bitten") > 0 end,
  on_attack = function(game, me, attack)
    if attack.target then
      spread(game, attack.target, "gripped", "gripped_copy")
      spread(game, attack.target, "bitten", "bitten_copy")
    end
  end,
}
card {
  id = "hawks_shadow", class = "shaman", name = "Hawk’s Shadow", cost = "hawk", role = "defensive",
  description = "Copy your other hexes to it. For 2 turns, its attacks do {shadowed.overshadowed} less. Home: draw {shadowed.shadowed_home}.",
  can_target = function(game, target) return game:stacks(target, "shadowed") == 0 end,
  on_use = { apply("shadowed", 1) }, while_used = { effects = { shadowing = true } },
}

-- Spirit Recall ends every hex on an enemy. The spirits come home at once, so each helps you for the level its hex still has.
effect {
  id = "calling_back", name = "Calling Back", signs = { "later > held" },
  text = "every spirit haunting it comes home now",
  lights_up = function(game)
    return game:enemy_stacks("gripped") + game:enemy_stacks("bitten") + game:enemy_stacks("shadowed") > 0
  end,
  on_attack = function(game, me, attack)
    if attack.target then
      game:call_back(attack.target, "gripped")
      game:call_back(attack.target, "bitten")
      game:call_back(attack.target, "shadowed")
    end
  end,
}
card {
  id = "call_back", class = "shaman", name = "Spirit Recall", cost = "1-6",
  description = "Deal {damage}. Every spirit haunting it comes home now.",
  on_use = { damage(5) }, while_used = { effects = { calling_back = true } },
}

local function can_rise(game, target, hexed)
  local level = game:stacks(target, hexed)
  return level > 0 and level < full_strength
end

local function raise(game, target, hexed)
  if can_rise(game, target, hexed) then game:apply(target, hexed, 1) end
end

-- Channel Spirits raises every hex on an enemy by 1 level, copies too. A Wolf bites for the extra level at once. You can't aim
-- it at an enemy with nothing to raise.
card {
  id = "spirit_bolt", name = "Channel Spirits", cost = "1-3", role = "neutral", targeted = true,
  description = "Every hex on it goes up 1 level.",
  text = "every hex on it goes up 1 level", signs = { "held > +1 held" },
  can_target = function(game, target)
    return can_rise(game, target, "gripped") or can_rise(game, target, "bitten") or can_rise(game, target, "shadowed")
      or can_rise(game, target, "gripped_copy") or can_rise(game, target, "bitten_copy")
  end,
  on_use = function(game, target)
    raise(game, target, "gripped")
    raise(game, target, "gripped_copy")
    raise(game, target, "shadowed")
    raise(game, target, "bitten_copy")
    raise(game, target, "bitten") -- last, because it can defeat them
  end,
  suits = 2,
  stars = { { cost = "free" } },
}

-- Rend follows up on a hex, whoever's haunting them.
local damage_for_each = 2 -- the card's description says this too
local function levels(game, who)
  return game:stacks(who, "gripped") + game:stacks(who, "bitten") + game:stacks(who, "shadowed")
    + game:stacks(who, "gripped_copy") + game:stacks(who, "bitten_copy")
end
effect {
  id = "rending", name = "Rending", text = "deal " .. damage_for_each .. " more damage for each hex level on the target",
  signs = { "held > +" .. damage_for_each .. " damage" },
  lights_up = function(game)
    return game:enemy_stacks("gripped") + game:enemy_stacks("bitten") + game:enemy_stacks("shadowed") > 0
  end,
  before_blow = function(game, me, hit) return damage_for_each * levels(game, hit.target) end,
}
card {
  id = "rend", class = "shaman", name = "Rend", cost = "4+",
  description = "Deal {damage}, and 2 more for each hex level on it.",
  on_use = { damage(6) }, while_used = { effects = { rending = true } },
}

-- Feeding Frenzy does every turn that a hex has left, all at once. A level 3 hex does 3 levels, then 2, then 1. Then it's
-- over, and its spirit comes home, the same as if it had worn off. Hawk's Shadow does nothing each turn, so this leaves it
-- where it is.
--
-- A spirit that comes home this way counts as the level it had when you used the card. The hex only sees the level it's at
-- as it ends, so this returns what's still owed for the others.
local function use_up(game, target, hexed, home)
  local level, whole, last = game:stacks(target, hexed), game:effect_tag_strength(target, home), 0
  for _ = 1, level + 1 do -- 1 more, for a hex that has just landed
    local now = game:stacks(target, hexed)
    if now > 0 then -- it's 0 if they've been defeated
      last = now
      game:go_off(target, hexed)
    end
  end
  if last == level then return 0 end
  return whole / level * (level - last)
end
card {
  id = "feeding_frenzy", class = "shaman", name = "Feeding Frenzy", cost = "1-6", role = "offensive", targeted = true,
  description = "Use on an enemy with a Bear or Wolf hex. Each one does all its turns now. Then it ends.",
  text = "every Bear and Wolf hex on it does all the turns it has left now, and then ends", signs = { "held > each_turn hurt" },
  can_target = function(game, target)
    return game:stacks(target, "gripped") + game:stacks(target, "bitten")
      + game:stacks(target, "gripped_copy") + game:stacks(target, "bitten_copy") > 0
  end,
  on_use = function(game, target)
    local block = use_up(game, target, "gripped", "bear_home")
    if block > 0 then game:gain_block(block) end
    use_up(game, target, "gripped_copy", "bear_home")
    use_up(game, target, "bitten_copy", "wolf_home")
    local howl = use_up(game, target, "bitten", "wolf_home") -- last, because it can defeat them
    if howl > 0 then game:apply(game.you, "howling", howl) end
  end,
}
