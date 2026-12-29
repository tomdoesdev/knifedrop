-- How a Shaman's spirits look, around you and over whoever they haunt.
-- assets/content/classes/shaman/spirits.lua has the rules for them.

-- The more spirits you have, the hotter they look: white, then yellow, then orange. Each is darker than
-- the last as well, so you can tell them apart however you see colours.
local first, second, third = "#e6f1f6", "#ffc814", "#f4511e"
local colours = { first, second, third }

-- When you hex someone, the spirit flies there from you, and it flies back when it comes home. This is how long that
-- takes, in milliseconds.
local crosses = 520

effect { id = "bear_spirit", name = "Bear spirit", says = "A bear’s head, made of smoke, at their shoulder.", picture = "bear", hovers = "high", crosses = crosses, colours = colours, colour = first, takes = 6200, size = 150, full = 1 }
effect { id = "wolf_spirit", name = "Wolf spirit", says = "A howling wolf’s head, made of smoke, at their hip.", picture = "wolf", hovers = "low", crosses = crosses, colours = colours, colour = first, takes = 5200, size = 148, full = 1 }
effect { id = "hawk_spirit", name = "Hawk spirit", says = "A hawk’s head, made of smoke, at their elbow.", picture = "hawk", hovers = "middle", crosses = crosses, colours = colours, colour = first, takes = 4600, size = 155, full = 1 }

aura { id = "bear", lasts = "bear_spirit" }
aura { id = "wolf", lasts = "wolf_spirit" }
aura { id = "hawk", lasts = "hawk_spirit" }

-- One that's home, but can't help until your next turn. It's in the same place, but faint and grey. That's what a big
-- "full" is for: it takes that many stacks to look solid.
local resting = "#a9a3bd"
effect { id = "bear_rests", name = "Bear resting", says = "A faint bear’s head, made of smoke, at their shoulder.", picture = "bear", hovers = "high", crosses = crosses, colours = { resting }, colour = resting, takes = 6200, size = 150, full = 12 }
effect { id = "wolf_rests", name = "Wolf resting", says = "A faint wolf’s head, made of smoke, at their hip.", picture = "wolf", hovers = "low", crosses = crosses, colours = { resting }, colour = resting, takes = 5200, size = 148, full = 12 }
effect { id = "hawk_rests", name = "Hawk resting", says = "A faint hawk’s head, made of smoke, at their elbow.", picture = "hawk", hovers = "middle", crosses = crosses, colours = { resting }, colour = resting, takes = 4600, size = 155, full = 12 }

aura { id = "bear_back", lasts = "bear_rests" }
aura { id = "wolf_back", lasts = "wolf_rests" }
aura { id = "hawk_back", lasts = "hawk_rests" }

-- The same heads haunt whoever you hex. They're always a kind of purple, so they don't look like yours. The
-- higher the hex's level, the hotter and darker they are.
local faint, strong, strongest = "#d9c7ff", "#a45cf2", "#d1128c"
local haunts = { faint, strong, strongest }
effect { id = "bear_haunts", name = "Bear haunting", says = "A bear’s head, made of smoke, over theirs.", picture = "bear", hovers = "over", crosses = crosses, colours = haunts, colour = faint, takes = 6200, size = 124, full = 1 }
effect { id = "wolf_haunts", name = "Wolf haunting", says = "A howling wolf’s head, made of smoke, over theirs.", picture = "wolf", hovers = "over", crosses = crosses, colours = haunts, colour = faint, takes = 5200, size = 124, full = 1 }
effect { id = "hawk_haunts", name = "Hawk haunting", says = "A hawk’s head, made of smoke, over theirs.", picture = "hawk", hovers = "over", crosses = crosses, colours = haunts, colour = faint, takes = 4600, size = 130, full = 1 }

aura { id = "gripped", lasts = "bear_haunts" }
aura { id = "bitten", lasts = "wolf_haunts" }
aura { id = "shadowed", lasts = "hawk_haunts" }

-- The copies that a Hawk spreads. They look the same, but no spirit is in them, so they never fly anywhere.
effect { id = "bear_echoes", name = "Bear echo", says = "A copy of a bear’s head, made of smoke, over theirs.", picture = "bear", hovers = "over", colours = haunts, colour = faint, takes = 6200, size = 124, full = 1 }
effect { id = "wolf_echoes", name = "Wolf echo", says = "A copy of a howling wolf’s head, made of smoke, over theirs.", picture = "wolf", hovers = "over", colours = haunts, colour = faint, takes = 5200, size = 124, full = 1 }

aura { id = "gripped_copy", lasts = "bear_echoes" }
aura { id = "bitten_copy", lasts = "wolf_echoes" }
