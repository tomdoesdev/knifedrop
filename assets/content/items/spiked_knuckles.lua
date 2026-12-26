-- Equipment for lots of small blows. Each one leaves them bleeding.

item {
  id = "spiked_knuckles", name = "Spiked Knuckles", cost = 1,
  auras = { barbed = 1 },
}

-- Every blow counts, so a Flurry of Blows gives three.
effect {
  id = "barbs", name = "Barbs", text = "each hit of your attacks gives the enemy Bleeding {n}",
  on_blow = { apply("bleeding", n) },
}
aura { id = "barbed", name = "Barbed", max_stacks = 99, effects = { barbs = 1 } }
