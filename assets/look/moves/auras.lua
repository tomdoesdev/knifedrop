-- How auras and memory fragments look. The card builder writes in this file too.
--
-- lasts is on whoever has one, for as long as they do. gained is on whoever just got it. hurts is for
-- when it hurts someone, and it can come from whoever you hit.

aura { id = "bleeding", lasts = "bleeding", hurts = "blood" }
aura { id = "poison", lasts = "poison", hurts = "venom" }
aura { id = "burning", lasts = "burning", hurts = "fire" }
aura { id = "torment", lasts = "torment", gained = "dark" }
aura { id = "stunned", lasts = "dizzy" }
aura { id = "blinded", lasts = "blind", gained = "dust" }
aura { id = "immobilized", lasts = "chained" }
aura { id = "vulnerability", lasts = "cracked" }

aura { id = "guard", lasts = "guard" }
aura { id = "protection", lasts = "shelled", gained = "shell" }
aura { id = "aegis", lasts = "shelled", gained = "shell" }
aura { id = "fierce", lasts = "fired_up", gained = "rage" }
aura { id = "mending", lasts = "mending", gained = "mend" }
aura { id = "alacrity", gained = "gust" }
aura { id = "stability", gained = "gleam" }
aura { id = "thorns", gained = "gleam", hurts = "pierce" }
aura { id = "leech", gained = "blood" }

-- Memory fragments

aura { id = "chain_lightning", hurts = "chain_lightning" }
aura { id = "thunderclap", hurts = "shock" }
aura { id = "cleave", hurts = "blade" }
aura { id = "follow_through", hurts = "impact" }
aura { id = "counterpunch", hurts = "crush" }
aura { id = "drive_back", hurts = "quake" }
