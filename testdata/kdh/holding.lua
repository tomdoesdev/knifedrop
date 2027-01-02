-- Two dice you can hold. One grows slowly, and one always goes past 6.
{
    enemies = { { id = "warrior" } },
    hand = { "jab", "guard" },
    dice = { "bone", "bone", "cinder", "bone" },
    faces = { 5, 2, 5, 3 },
    carved = { { die = 1, face = 5, enchant = "grow" }, { die = 2, face = 2, enchant = "leap" }, { die = 2, face = 5, enchant = "leap" } },
    add = {
        enchants = {
            grow = { name = "Grow", holds = true, effects = { { when = "held", op = "grow", amount = 1, die = "chip" } } },
            leap = { name = "Leap", holds = true, effects = { { when = "held", op = "grow", amount = 6, die = "chip" } } },
        },
        dice = { chip = { name = "Chip", faces = { 1, 2, 3, 4, 5, 6 } } },
    },
}
