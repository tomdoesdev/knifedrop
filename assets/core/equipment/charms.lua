-- Small items to carry.
return {
    -- A shape is what an item takes up in a grid. A slot ignores it.
    gear = {
        horn={name="War horn",art="war_horn",kind="charm",shape={"##"},
            effects={{when="turn",op="heal",amount=1}}}
    }
}
