-- How the debug Shaman's spirits look around you. They don't ship with the game.
-- scenarios/content/spirits.lua has the rules for them.

-- The more spirits you have, the hotter they look: white, then yellow, then orange. Each is darker than
-- the last as well, so you can tell them apart however you see colours.
local first, second, third = "#e6f1f6", "#ffc814", "#f4511e"
local colours = { first, second, third }

effect { id = "debug_bear_spirit", name = "Bear spirit", says = "A bear’s head, made of smoke, at their shoulder.", picture = "debug_bear", hovers = "high", colours = colours, colour = first, takes = 6200, size = 150, full = 1 }
effect { id = "debug_wolf_spirit", name = "Wolf spirit", says = "A howling wolf’s head, made of smoke, at their hip.", picture = "debug_wolf", hovers = "low", colours = colours, colour = first, takes = 5200, size = 148, full = 1 }
effect { id = "debug_hawk_spirit", name = "Hawk spirit", says = "A hawk’s head, made of smoke, at their elbow.", picture = "debug_hawk", hovers = "middle", colours = colours, colour = first, takes = 4600, size = 155, full = 1 }

aura { id = "debug_bear", lasts = "debug_bear_spirit" }
aura { id = "debug_wolf", lasts = "debug_wolf_spirit" }
aura { id = "debug_hawk", lasts = "debug_hawk_spirit" }

-- The same heads haunt whoever you hex. They're always a kind of purple, so they don't look like yours. The
-- more spirits you spent, the hotter and darker they are.
local faint, strong, strongest = "#d9c7ff", "#a45cf2", "#d1128c"
local haunts = { faint, strong, strongest }
effect { id = "debug_bear_haunts", name = "Bear haunting", says = "A bear’s head, made of smoke, over theirs.", picture = "debug_bear", hovers = "over", colours = haunts, colour = faint, takes = 6200, size = 124, full = 1 }
effect { id = "debug_wolf_haunts", name = "Wolf haunting", says = "A howling wolf’s head, made of smoke, over theirs.", picture = "debug_wolf", hovers = "over", colours = haunts, colour = faint, takes = 5200, size = 124, full = 1 }
effect { id = "debug_hawk_haunts", name = "Hawk haunting", says = "A hawk’s head, made of smoke, over theirs.", picture = "debug_hawk", hovers = "over", colours = haunts, colour = faint, takes = 4600, size = 130, full = 1 }

aura { id = "debug_gripped", lasts = "debug_bear_haunts" }
aura { id = "debug_bitten", lasts = "debug_wolf_haunts" }
aura { id = "debug_shadowed", lasts = "debug_hawk_haunts" }

-- The same for the hexes in scenarios/content/dormant.lua, and the copies that a Hawk leaves.
aura { id = "debug_sent_bear", lasts = "debug_bear_haunts" }
aura { id = "debug_sent_wolf", lasts = "debug_wolf_haunts" }
aura { id = "debug_sent_hawk", lasts = "debug_hawk_haunts" }
aura { id = "debug_bear_echo", lasts = "debug_bear_haunts" }
aura { id = "debug_wolf_echo", lasts = "debug_wolf_haunts" }
