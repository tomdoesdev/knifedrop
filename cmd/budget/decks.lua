-- Your own decks, and the fights that test them. The deck builder saves decks here. None of this
-- is in the game. docs/decks.md explains the rules. All of these numbers are examples.

rules {
  lopsided = 1.5,  -- a deck leans one way if it has this many times as many attacks as defenses, or the other way round
  dud_above = 10,  -- too many first hands have no attack, or no defense, if it's more than this %
  weak_link = 2,   -- a card holds a deck back if the deck's score goes up by this much without it
}

-- These are harder than most fights, so that you can tell decks apart. "rank" 1 is closest to you.
fight { name = "Rats", enemies = {
  { id = "rat", rank = 1 }, { id = "giant_rat", rank = 2 }, { id = "rat", rank = 3 },
  { id = "plague_rat", rank = 4 }, { id = "brood_rat", rank = 5 },
} }
fight { name = "Skeletons", enemies = {
  { id = "skeleton_warrior", rank = 1 }, { id = "skeleton", rank = 2 },
  { id = "archer", rank = 5 }, { id = "skeleton_mage", rank = 6 },
} }
fight { name = "Ghouls", enemies = { { id = "ghoul", rank = 1 }, { id = "ghoul", rank = 2 } } }
fight { name = "Ogre", enemies = {
  { id = "goblin", rank = 1 }, { id = "ogre", rank = 2 }, { id = "goblin_slinger", rank = 5 },
} }

deck {
  name = "Striker 3", adventurer = "marta", class = "pugilist",
  cards = { "jab", "jab", "dazing_headbutt", "pocket_sand", "pocket_sand", "sidestep", "sidestep", "fake_out", "breather", "breather", "flurry_of_blows", "flurry_of_blows", "push_kick" },
}

deck {
  name = "Striker 2", adventurer = "marta", class = "pugilist",
  cards = { "jab", "jab", "dazing_headbutt", "dazing_headbutt", "pocket_sand", "pocket_sand", "sidestep", "flurry_of_blows", "flurry_of_blows", "flurry_of_blows" },
}

deck {
  name = "Pugilist 2", adventurer = "marta", class = "pugilist",
  cards = { "flurry_of_blows", "flurry_of_blows", "jab", "jab", "dazing_headbutt", "dazing_headbutt", "sidestep", "fake_out", "haymaker", "grit" },
}
