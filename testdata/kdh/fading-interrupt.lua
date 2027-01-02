-- Passing an enemy gives it an interrupt that costs the player health
-- when it succeeds. The first enemy has already chosen a hidden move.
return {
    hp = 8,
    enemies = { {id="first"}, {id="middle"}, {id="last"} },
    add = {
        auras = {
            snare = { name="Snare", fades="effect", effects={
                {when="gained", op="interrupt", to="self"},
                {when="ended", op="lose", amount=5, to="player"},
            } },
        },
        enemies = {
            first = { name="First", art="warrior", hp=60, moves={"tap","later"} },
            middle = { name="Middle", art="warrior", hp=60, moves={"cross"},
                effects={ {when="crossed", op="aura", to="passed", aura="snare"} } },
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
