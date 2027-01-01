-- Core starts here. The game reads this file, and then each one in the list below.
-- Every number, here and in the others, is an example to tune by playing.
return {
    -- Cards you draw each turn, most cards in your hand, most dice in a fight, cards
    -- to pick from when a card reveals some, deals to compare for each phase, and
    -- extra turns that an enemy loses with a broken or interrupted move.
    rules = {hand=5, maxhand=8, maxdice=8, reveal=3, deals=12, broken=1},
    -- Ordered exploration slots. Each copy starts a phase with its own charges.
    belt = {"lantern", "hook"},
    -- The order makes no difference. To switch a file off, take it out of the list.
    files = {
        "shared/dice.lua",
        "shared/effects.lua",
        "shared/exploration.lua",
        "classes/pugilist.lua",
        "equipment/weapons.lua",
        "equipment/armour.lua",
        "equipment/charms.lua",
        "dungeons/gaol/rooms.lua",
        "dungeons/gaol/encounters.lua",
        "dungeons/gaol/bone_king.lua"
    }
}
