-- The Shaman's dice are spirits. You send them to haunt an enemy, or put them into something else, and the ones you send
-- help you as they come home. docs/shaman.md has the design.
--
-- The deck isn't balanced yet.
--
-- spirits.lua     Bears, Wolves and Hawks, and the dice they're on
-- hexes.lua       cards that send spirits to haunt an enemy, make a hex stronger, or bring a spirit home
-- cards.lua       the other cards. Its older ones are here too
-- fragments.lua   what a Shaman elite can teach you

-- There's a world on the other side of this one, and another number on the other side of a die.
ability { id = "other_side", name = "Other Side", charges = 4, description = "Flip a die over. 1 becomes 6, 2 becomes 5, and 3 becomes 4.", on_use = { flip_die() } }

class {
  id = "shaman", name = "Shaman", ability = "other_side",
  text = "Your dice are spirits. Send them to haunt your enemies, and they help you as they come home",
  deck = {
    "wolf_at_the_door", "wolf_at_the_door", "bears_grip", "bears_grip", "hawks_shadow", "spirit_bolt", "call_back",
    "rend", "rend", "thick_hide", "thick_hide", "evoke_the_spirits", "wild_hunt",
  },
}
