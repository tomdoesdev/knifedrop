-- Conditions someone can have for a while. This file is read first, because the
-- others use them. All names and numbers are examples, except that the rules give
-- out "overexerted" themselves.

aura { id = "overexerted", name = "Overexerted", damage_taken = 2, max = 99 }
aura { id = "blinded",     name = "Blinded",     loses_turn = true }
aura { id = "burning",     name = "Burning",     hurts = 2, lasts = 3 }
aura { id = "bleeding",    name = "Bleeding",    hurts = 2, lasts = 2 }
aura { id = "off_balance", name = "Off balance", damage_taken = 3, spent_when_hit = true }
aura { id = "inspired",    name = "Inspired",    damage_dealt = 2, held = true }
