-- The Pugilist takes on one enemy at a time. Your attacks are how you win: break the slow ones,
-- Blind whoever's about to hit you, and keep hitting, because it makes you hard to hurt.
--
-- "deck" is what you start a run with. "always" is true of you in every fight.
--
-- cards.lua       the cards you start with, and the ones you can be offered
-- fragments.lua   what a Pugilist elite can teach you

-- You follow one hit with the same again, so your dice can match.
ability { id = "double_up", name = "Double Up", charges = 4, description = "Make one die match another.", on_use = { match_die() } }

class {
  id = "pugilist", name = "Pugilist", text = "Your body is your weapon", ability = "double_up",
  deck = {
    "flurry_of_blows", "flurry_of_blows", "jab", "jab", "dazing_headbutt", "sidestep", "fake_out", "fake_out",
    "haymaker", "grit",
  },
  always = { effects = { hard_to_hurt = 1 } },
}

-- Attacking is also how you stay safe. It counts cards, not hits.
effect {
  id = "hard_to_hurt", name = "Hard to hurt",
  text = "each attack card you play gives you Protection {n} until your next turn",
  on_attack = { gain("protection", n, 1) },
}

-- Every blow counts for more towards breaking an attack.
effect {
  id = "relentless", name = "Relentless",
  text = "each of your hits counts as {n} more damage towards breaking an attack",
  before_break = n, signs = { "+n break" },
}
