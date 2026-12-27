-- What a Berserker elite can teach you: spend yourself to hurt them.
--
-- A fragment only works while you use the card it's in. Leave out "fits" if it works on any card.
-- All names and numbers are examples.

fragment {
  id = "seeing_red", class = "berserker", name = "Seeing Red", fits = "attack",
  text = "each hit does 1 more damage for every 3 exertion you have used", signs = { "exertion > +1 damage" },
  before_attack = function(game) return math.floor(game.exertion / 3) end,
}

fragment {
  id = "blood_price", class = "berserker", name = "Blood Price", fits = "attack",
  text = "this card happens twice, but you lose 2 health", signs = { "twice", "+2 hurt" },
  before_repeat = function() return 1 end, on_play = { hurt(2) },
}

fragment {
  id = "war_cry", class = "berserker", name = "War Cry",
  text = "when you play this card, gain Fierce 2 this turn",
  on_play = { gain("fierce", 2, 1) },
}

fragment {
  id = "rampage", class = "berserker", name = "Rampage", fits = "attack",
  text = "when this card defeats an enemy, recover 4 exertion and draw 1 card",
  on_kill = { recover(4), draw(1) },
}

fragment {
  id = "last_breath", class = "berserker", name = "Last Breath",
  text = "when this card overexerts you, gain 12 block",
  on_overexert = { block(12) },
}

fragment {
  id = "cleave", class = "berserker", name = "Cleave", fits = "attack",
  text = "when you hit with this card, every enemy behind the target takes 3 damage",
  on_attack = { damage_behind(3) },
}
