-- Items to wear.
return {
    -- A shape is what an item takes up in a grid. A slot ignores it.
    gear = {
        plate={name="Grudge plate",art="grudge_plate",kind="armour",shape={"##","##"},
            effects={{when="turn",op="block",amount=2}}},
        wraps={name="Old wraps",art="ragged_cloak",kind="armour",shape={"#","#"},
            effects={{when="played",op="block",amount=1}}},
        bracers={name="Lead bracers",art="lead_bracers",kind="armour",shape={"##"},
            effects={{when="power",script="heavy",text="Hits of 15 or more deal 6 more damage"}}}
    }
}
