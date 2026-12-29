-- The Shaman calls spirits. They help you while they're with you, until you spend them to strike, or send them to
-- haunt an enemy. docs/shaman.md has the design.
--
-- This is the deck from the test version, until there's a balanced one.
--
-- spirits.lua     Bears, Wolves and Hawks, and how they help you
-- cards.lua       cards that call spirits, and cards that spend them. Its older cards are here too
-- hexes.lua       cards that send spirits to haunt an enemy, or call them back
-- fragments.lua   what a Shaman elite can teach you

class {
  id = "shaman", name = "Shaman", text = "Your spirits help you, until you send them away",
  deck = {
    "claw", "claw", "claw", "thick_hide", "thick_hide", "thick_hide", "keen_eye", "keen_eye", "keen_eye",
    "bears_grip", "bears_grip", "wolf_at_the_door", "wolf_at_the_door", "hawks_shadow", "hawks_shadow",
    "call_back", "call_back", "rend", "maul", "swoop",
  },
}
