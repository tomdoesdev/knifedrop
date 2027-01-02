-- Borrowing the first Bone die gives a third 4. Rolls #16 and #20
-- share Ward's counter. Roll #17 belongs to another die.
{
    hp = 6,
    enemies = { {id="warrior"} },
    deck = { "pair" },
    hand = { "pair" },
    faces = { 4, 4, 3, 6 },
    carved = { {die=1,binding="ward"}, {die=2,binding="ward"} },
    add = {
        bindings = {
            ward = { name="Ward", effects={{when="played",op="block",amount=3,every=2}} },
        },
        cards = { pair={name="Pair",art="guard",cost="any and any",block=1} },
    },
}
