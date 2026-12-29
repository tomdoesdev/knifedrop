-- The Shaman has spirits. They help you while they're with you, until you spend them to strike, or send them to haunt
-- an enemy. Then they're dormant until they come home, or you wake them. docs/shaman.md has the design.
--
-- The deck isn't balanced yet.
--
-- spirits.lua     Bears, Wolves and Hawks, and how they help you
-- cards.lua       cards that wake or call spirits, and cards that spend them. Its older cards are here too
-- hexes.lua       cards that send spirits to haunt an enemy, or call them back
-- fragments.lua   what a Shaman elite can teach you

class {
  id = "shaman", name = "Shaman", text = "Your spirits help you, until you send them away",
  always = { effects = { first_spirits = true } },
  deck = {
    "thick_hide", "thick_hide", "bears_grip", "bears_grip", "wolf_at_the_door", "wolf_at_the_door", "hawks_shadow",
    "call_back", "rend", "evoke_the_spirits", "hawks_cry", "spirit_bolt", "spirit_bolt",
    "feeding_frenzy",
  },
}
