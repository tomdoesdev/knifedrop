-- The hidden move can resist the interrupt. The last enemy cannot,
-- so interrupting all other enemies always uses the effect.
{
    enemies = { {id="first"}, {id="middle"}, {id="last"} },
    add = {
        auras = {
            snare = { name="Snare", effects={
                {when="crossed",op="interrupt",limit="turn",to="others"},
            } },
        },
        enemies = {
            first = { name="First", art="warrior", hp=60, moves={"tap","later"} },
            middle = { name="Middle", art="warrior", hp=60, moves={"cross"},
                effects={{when="turn_end",op="aura",to="self",aura="snare"}} },
            last = { name="Last", art="warrior", hp=60, moves={"smash"} },
        },
        moves = {
            tap = { name="Tap", turns=1, damage=1 },
            later = { name="Later", turns=2, damage=3, preventable=true },
            cross = { name="Cross", turns=1, parts={{op="pull",amount=1,to="self"},{op="swap",place=3,to="self"}} },
            smash = { name="Smash", turns=1, damage=12, preventable=true },
        },
    },
}
