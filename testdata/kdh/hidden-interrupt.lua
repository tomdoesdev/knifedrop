-- The first enemy's next move can spend the only interrupt that would
-- otherwise stop the last enemy. A forecast cannot reveal that move.
return {
    enemies = { {id="first"}, {id="middle"}, {id="last"} },
    add = {
        enemies = {
            first = { name="First", art="warrior", hp=60, moves={"tap","later"} },
            middle = { name="Middle", art="warrior", hp=60, moves={"cross"},
                effects={ {when="crossed",op="interrupt",to="passed",limit="turn"} } },
            last = { name="Last", art="warrior", hp=60, moves={"smash"} },
        },
        moves = {
            tap = { name="Tap", turns=1, damage=1 },
            later = { name="Later", turns=2, damage=3, preventable=true },
            cross = { name="Cross", turns=1, parts={ {op="pull",amount=1,to="self"}, {op="swap",place=3,to="self"} } },
            smash = { name="Smash", turns=1, damage=12, preventable=true },
        },
    },
}
