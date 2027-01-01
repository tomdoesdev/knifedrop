-- Items for the weapon slot.
return {
    -- A shape is what an item takes up in a grid. A slot ignores it.
    gear = {
        knuckles={name="Spiked knuckles",art="spiked_knuckles",kind="weapon",shape={"##"},
            effects={{when="hit",op="damage",amount=1}}},
        crook={name="Shepherd's crook",art="shepherds_crook",kind="weapon",shape={"##","#.","#."},
            effects={{when="hit",op="block",amount=1}}}
    }
}
