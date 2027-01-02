-- The three Bone dice have the same faces. Only two can be held now.
-- A loan of the second leaves three 4s, only the first of which can be held.
{
    enemies = { {id="warrior"} },
    hand = { "guard" },
    faces = { 4, 4, 3, 6 },
    carved = {
        {die=1,face=4,enchant="grow"},
        {die=2,face=4,enchant="grow"},
        {die=3,face=4,enchant="grow"},
    },
    add = {
        enchants = { grow={name="Grow",holds=true,effects={{when="held",op="grow",amount=1,die="chip"}}} },
        dice = { chip={name="Chip",faces={1,2,3,4,5,6}} },
    },
}
