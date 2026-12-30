-- The Shaman has spirits. You spend them to strike, or send them to haunt an enemy, and they help you as they come home
-- from that. Then they're dormant for a turn, unless you wake them. docs/shaman.md has the design.
--
-- The deck isn't balanced yet.
--
-- spirits.lua     Bears, Wolves and Hawks, and how they come back
-- cards.lua       cards that wake or call spirits, and cards that spend them. Its older cards are here too
-- hexes.lua       cards that send spirits to haunt an enemy, or call them back
-- fragments.lua   what a Shaman elite can teach you

-- There's a world on the other side of this one, and another number on the other side of a die.
ability { id = "other_side", name = "Other Side", charges = 4, description = "Flip a die over. 1 becomes 6, 2 becomes 5, and 3 becomes 4.", on_use = { flip_die() } }

class {
  id = "shaman", name = "Shaman", ability = "other_side", text = "Send spirits to haunt your enemies. They help you as they come home",
  always = { effects = { first_spirits = true } },
  deck = {
    "thick_hide", "thick_hide", "bears_grip", "bears_grip", "wolf_at_the_door", "wolf_at_the_door", "hawks_shadow",
    "call_back", "rend", "evoke_the_spirits", "hawks_cry", "spirit_bolt", "spirit_bolt",
    "feeding_frenzy",
  },
}
