-- One die has both a mark and an enchant on its 6, and another enchant below.
{
    enemies = { { id = "warrior" }, { id = "warrior", hp = 1 } },
    dice = { "keen", "keen", "plain", "plain" },
    hp = 40,
    deck = { "poke", "poke", "poke", "poke", "store" },
    hand = { "poke", "poke", "poke", "store" },
    faces = { 6, 1, 6, 1 },
    add = {
        enchants = {
            sharp = { name = "Sharp", effects = { { when = "power", op = "add", amount = 2 } } },
            stone = { name = "Stone", effects = {
                { when = "played", op = "block", amount = 3 },
                { when = "fallen", op = "heal", amount = 1 },
            } },
        },
        dice = {
            keen = { name = "Keen die", faces = { 1, 2, 3, 4, 5, 6 }, marks = { "", "", "", "", "", "ember" },
                enchants = { "stone", "", "", "", "", "sharp" } },
            plain = { name = "Plain die", faces = { 1, 2, 3, 4, 5, 6 } },
        },
        cards = {
            poke = { name = "Poke", art = "jab", cost = "any", damage = 1, bonus = 4, mark = "ember" },
            store = { name = "Store", art = "jab", cost = "charge:7", damage = 1 },
        },
    },
}
