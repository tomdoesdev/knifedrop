-- A fight with things that the test content doesn't have: an aura that keeps
-- each gain apart, and a card that you charge with dice first.
return {
  enemies = { { id = "king" }, { id = "warrior", dead = true } },
  deck = { "cut", "cut", "blast" },
  hand = { "cut", "cut", "blast" },
  faces = { 6, 6, 3, 1 },
  add = {
    auras = { bleed = { name = "Bleed", turns = 2, again = "apart", harmful = true, effects = { { when = "turn", op = "damage", amount = 1, to = "self" } } } },
    cards = {
      cut = { name = "Cut", art = "jab", cost = "any", damage = 1, effects = { { when = "played", op = "aura", aura = "bleed", amount = 2, to = "target" } } },
      blast = { name = "Blast", art = "haymaker", cost = "charge:8", damage = 20 },
    },
  },
}
