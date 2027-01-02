-- Three enemies in a line. Shove pushes, Hook pulls and Trade swaps. The one in the
-- middle hurts whoever passes it, and the rat comes forward by itself.
return {
    enemies = { {id="brute"}, {id="thorns"}, {id="rat"} },
    hand = { "shove", "hook", "trade", "shove" },
    deck = { "shove", "hook", "trade", "shove", "shove", "hook" },
    faces = { 6, 5, 4, 3 },
    add = {
        cards = {
            shove = { name="Shove", class="pugilist", art="jab", cost="any", damage=4, effects={ {when="hit", op="push", amount=2} } },
            hook = { name="Hook", class="pugilist", art="guard", cost="any", effects={ {when="played", op="pull", amount=1} } },
            trade = { name="Trade", class="pugilist", art="haymaker", cost="any", effects={ {when="played", op="swap", place=1} } },
        },
        enemies = {
            brute = { name="Brute", art="skeleton_warrior", hp=30, moves={"smash"} },
            thorns = { name="Thorns", art="skeleton_warrior", hp=20, moves={"shield"}, effects={ {when="crossed", op="damage", amount=6, to="passed"} } },
            rat = { name="Rat", art="skeleton_warrior", hp=12, moves={"scurry"} },
        },
        moves = {
            smash = { name="Smash", damage=8, turns=2, threshold=10 },
            shield = { name="Shield", guard=1, protection=50, duration=2, turns=1 },
            scurry = { name="Scurry", turns=1, parts={ {op="pull", amount=1, to="self"}, {damage=3} } },
        },
    },
}
