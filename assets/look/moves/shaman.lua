-- How a Shaman's spirits look over whoever they haunt. The ones you roll are on your dice, so nothing hovers beside you.
-- assets/content/classes/shaman/hexes.lua has the rules for them.

-- They're always a kind of purple. The higher the hex's level, the hotter and darker they are.
local faint, strong, strongest = "#d9c7ff", "#a45cf2", "#d1128c"
local haunts = { faint, strong, strongest }
effect { id = "bear_haunts", name = "Bear haunting", says = "A bear’s head, made of smoke, over theirs.", picture = "bear", hovers = "over", colours = haunts, colour = faint, takes = 6200, size = 124, full = 1 }
effect { id = "wolf_haunts", name = "Wolf haunting", says = "A howling wolf’s head, made of smoke, over theirs.", picture = "wolf", hovers = "over", colours = haunts, colour = faint, takes = 5200, size = 124, full = 1 }
effect { id = "hawk_haunts", name = "Hawk haunting", says = "A hawk’s head, made of smoke, over theirs.", picture = "hawk", hovers = "over", colours = haunts, colour = faint, takes = 4600, size = 130, full = 1 }

aura { id = "gripped", lasts = "bear_haunts" }
aura { id = "bitten", lasts = "wolf_haunts" }
aura { id = "shadowed", lasts = "hawk_haunts" }

-- The copies that a Hawk spreads. They look the same, but no spirit is in them.
effect { id = "bear_echoes", name = "Bear echo", says = "A copy of a bear’s head, made of smoke, over theirs.", picture = "bear", hovers = "over", colours = haunts, colour = faint, takes = 6200, size = 124, full = 1 }
effect { id = "wolf_echoes", name = "Wolf echo", says = "A copy of a howling wolf’s head, made of smoke, over theirs.", picture = "wolf", hovers = "over", colours = haunts, colour = faint, takes = 5200, size = 124, full = 1 }

aura { id = "gripped_copy", lasts = "bear_echoes" }
aura { id = "bitten_copy", lasts = "wolf_echoes" }
