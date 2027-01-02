-- A wolf that changes its plan when it's hurt, and a card that hits often
-- enough to break more than one move, if it could.
return {
  enemies = { { id = "wolf" }, { id = "warrior" } },
  deck = { "flurry", "snap", "jab" },
  hand = { "flurry", "snap", "jab" },
  faces = { 6, 5, 1, 2 },
  add = {
    moves = {
      bite = { name = "Bite", damage = 4, turns = 1, threshold = 5 },
      frenzy = { name = "Frenzy", damage = 3, hits = 2, turns = 1, threshold = 5, preventable = true },
      last = { name = "Last stand", damage = 9, turns = 1, steady = true },
    },
    enemies = {
      wolf = { name = "Wolf", art = "skeleton_warrior", hp = 40, moves = { "bite" }, plans = {
        { only = { health = 70 }, moves = { "frenzy" } },
        { only = { health = 20 }, moves = { "last" }, stays = true },
      } },
    },
    cards = {
      flurry = { name = "Flurry", art = "jab", cost = "any", damage = 6, hits = 3 },
      snap = { name = "Snap", art = "jab", cost = "any", interrupt = true, effects = {
        { when = "broken", op = "lasting", amount = 3 },
        { when = "played", op = "delay", amount = 1, to = "target" },
        { when = "played", op = "lose", amount = 15, to = "target", only = { on = "target", health = 60 } } } },
    },
  },
}
