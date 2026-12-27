-- The Shaman bends where everyone stands: you claim the ground, then put them on it.
--
-- You can start a run as one, with an early deck. Its own cards come later.
--
-- cards.lua       lightning, totems and rain
-- fragments.lua   what a Shaman elite can teach you

class {
  id = "shaman", name = "Shaman", text = "You place magic in the enemy line, then move enemies into it",
  deck = {
    "punch", "punch", "punch", "roundhouse", "headbutt", "brace", "brace", "guard", "hunker", "feint", "lunge",
    "lightning", "lightning", "lightning",
  },
}
