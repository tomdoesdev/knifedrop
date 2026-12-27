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

  delay = 3.5,
  push = 1.5,
  drag = 1.5,
  step_past = 3, -- a guess

  end_turn = -5, -- a guess. You lose whatever else you could have done
  loud = -1,     -- it adds threat
}

-- The points for 1 stack of an aura, for 1 turn. If time doesn't end it, that counts as 1 turn.
auras {
  vulnerability = 1,
  burning = .9, -- it can't break an attack
  bleeding = .9,
  poison = .9,

  stunned = 4.5,
  blinded = 3.5, -- about what a quick attack does

  alacrity = 1.75, -- 1 exertion
  protection = .5,
  fierce = .8,
}

-- What to multiply by, for something that only happens sometimes, or happens to several enemies.
multiply {
  front = .75,      -- a bonus for ranks 1 and 2
  back = .5,        -- a bonus for ranks further back
  later = .7,       -- it lands next turn, so it could miss
  each_turn = 2.5,  -- how many turns it's likely to last
  attack_card = .7, -- only if you draw an attack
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
}

-- What equipment and talents add to each hit. It's only for the last column, so you can see
-- which cards get stronger with a build. Spiked Knuckles give Bleeding 1 for 2 turns.
gear { each_hit = 2 }

-- Cards that are meant to break the budget, and why.
exception { card = "uppercut", why = "2 Jabs have already paid for it" }
exception { card = "well_rested", why = "a reward for resting, and you can only use it once" }
exception { card = "flamethrower", why = "its gauntlet gives you a new one each turn" }
exception { card = "rupture", why = "it depends how much Bleeding there is" }
