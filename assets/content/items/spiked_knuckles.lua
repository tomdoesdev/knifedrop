-- Equipment for lots of small blows. Each one leaves them bleeding.
--
-- The third star doesn't add any damage. It does what the Bleeding would have done, but now. That can
-- break a move, which Bleeding can't. It isn't an attack, so it doesn't leave them bleeding again.

item {
  id = "spiked_knuckles", name = "Spiked Knuckles",
  auras = { barbed = 1 },
  stars = {
    { auras = { barbed = 2 } },
    {
      charges = 1, targeted = true, role = "offensive",
      text = "deal all of the target's Bleeding damage now",
      signs = { "hurt > damage" },
      on_use = function(game, target)
        local left = game:stacks(target, "bleeding")
        if left > 0 then
          game:spend(target, "bleeding", left)
          game:damage(target, left)
        end
      end,
    },
  },
}

-- Every blow counts, so a Flurry of Blows gives three.
effect {
  id = "barbs", name = "Barbs", text = "each hit of your attacks gives Bleeding {n}",
  on_blow = { apply("bleeding", n) },
}
aura { id = "barbed", name = "Barbed", max_stacks = 99, effects = { barbs = 1 } }
