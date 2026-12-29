-- What a card's worth. "mise run budget" adds up what each card does, and compares it with
-- what it costs. 1 point is 1 damage to 1 enemy. Change any number here and run it again.
--
-- It's a guide for finding cards to look at, and not a rule. Playing says whether a card is
-- right. All of these numbers are examples.

budget {
  each_exertion = 3.5, -- how many points a card should be worth for each exertion it costs
  free_card = 3.5,     -- and if it costs nothing. Playing it still loses the 1 exertion you'd get back for holding it
  weak_below = 85,     -- a card's weak if it's worth less than this % of its budget
  strong_above = 115,  -- and strong if it's worth more than this
}

-- The points for 1 of each thing a card can do, by what it's called in a card's on_use.
effects {
  damage = 1,
  sweep = 1.75, -- it hits up to 3 enemies, but there aren't always 3 there
  block = .9,   -- it's gone next turn
  heal = 1.2,   -- it isn't

  draw = 1.75,
  draw_bonus = 1.75,
  recover = 1.75,  -- a card and an exertion are worth a 1-exertion card between them
  discount = 1.75, -- the number in set_up

  delay = 7,
  push = 1.5,
  drag = 1.5,
  step_past = 3, -- a guess

  end_turn = -5, -- a guess. You lose whatever else you could have done
  loud = -1,     -- it adds threat
  each_turn = 1,
}

-- The points for 1 stack of an aura, for 1 turn. If time doesn't end it, that counts as 1 turn.
auras {
  vulnerability = 1,
  burning = .9, -- it can't break an attack
  bleeding = .9, -- 1 stack does 1 damage in total
  poison = .9,

  stunned = 4.5,
  blinded = 3.5, -- about what a quick attack does

  alacrity = 1.75, -- 1 exertion
  protection = .5,
  weaken = .5, -- like Protection, against one enemy
  fierce = .8,
  one_two = 5, -- about what the attack it repeats does
  immobilized = 1,
  wolf = 0,
  bear = 1,
}

-- What to multiply by, for something that only happens sometimes, or happens to several enemies.
multiply {
  front = .75,      -- a bonus for ranks 1 and 2
  back = .5,        -- a bonus for ranks further back
  later = .7,       -- it lands next turn, so it could miss
  each_turn = 2.5,  -- how many turns it's likely to last
  attack_card = .7, -- only if you draw an attack
  death = .35,      -- only if you defeat an enemy
  everyone = 2,     -- how many enemies there usually are
}

-- What each keyword adds to a card, or takes away. A card that's gone once you play it can do more
-- for its cost.
keywords {
  retain = 1,     -- you can wait for the right turn
  innate = 1,     -- you always have it when a fight starts
  expend = -2,    -- you get it once a fight
  ethereal = -.5, -- you can't have it later if you don't play it now
  unplayable = 0,
  purge = -5,     -- you get it once a run
  movement = 0,
}

-- What a memory fragment adds each time you use the card it's in. These are guesses for an attack that
-- hits twice, and it can defeat an enemy or break an attack about 1 time in 3.
fragments {
  loaded_fist = 4, light_feet = 3.5, high_guard = 3.6, follow_through = 3, counterpunch = 3, combination = 1.75,
  chain_lightning = 4, ember = 3.5, thunderclap = 4, vision = 1.75, spirit_ward = 3, soul_drinker = 1.6,
  seeing_red = 4, blood_price = 5, war_cry = 3.2, rampage = 2.9, last_breath = 2.7, cleave = 4,
  serrated = 1.8, venom = 3.6, drive_back = 4, weak_spot = 4, patience = 3, snare = 1.2,
}

-- What equipment and auras add to each hit. It's only for the last column, so you can see
-- which cards get stronger with a build. Spiked Knuckles give Bleeding 1, which does 1 damage.
gear { each_hit = 1 }

-- To let a card break the budget, name it here and say why: exception { card = "id", why = "a reason" }
