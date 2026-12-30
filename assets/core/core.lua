-- Core is read from disk on launch. All references are local to this pack.
-- Attack power here is deliberately generous so a run takes a few minutes.
local jab = { name="Jab", art="jab", cost="any", damage=12, bonus=5, mark="ember",
    branches={{ name="Heavy Jab", damage=24 }, { name="Quick Jab", cost="free" }} }
return {
    classes = {
        pugilist = {name="Marta", title="Pugilist", art="marta", health=50,
            deck={"jab","guard","haymaker","jab","guard","jab","haymaker","guard"},
            dice={"bone","bone","bone","cinder"}, ability="turn"}
    },
    dice = {
        bone={faces={1,2,3,4,5,6}},
        cinder={faces={1,2,3,4,5,6}, mark="ember"}
    },
    marks = {ember={name="Ember"}},
    abilities = {turn={name="Turn over", text="Flip one die to its opposite face.", action="flip"}},
    cards = {
        jab=jab,
        haymaker={name="Haymaker", art="haymaker", cost="high", damage=42,
            branches={{name="Knockout", damage=70},{name="Wild swing", cost="any"}}},
        guard={name="Guard", art="guard", cost="any", block=10,
            branches={{name="Iron guard",block=20},{name="Instinct",cost="free"}}}
    },
    gear = {
        glove={name="Studded glove", art="jab", text="After a direct hit, deal 2 more damage.", onhit="thorns"}
    },
    -- Hooks receive only the stated argument. They request an operation in Go.
    scripts = {thorns=function(damage) return {op="damage", amount=2} end},
    moves = {
        cut={name="Cut", damage=7, turns=1},
        cleave={name="Cleave", damage=15, turns=2, threshold=10},
        crush={name="Crush", damage=18, turns=1}
    },
    enemies = {
        warrior={name="Skeleton Warrior", art="skeleton_warrior", hp=15, moves={"cut","cleave"}},
        king={name="The Bone King", art="bone_king", hp=60, moves={"crush","cleave"}}
    },
    encounters = {
        sentries={name="Skeletons", team={"warrior","warrior"}, reward="spark"},
        throne={name="The Bone King",team={"king"}}
    },
    rewards = {
        spark={name="A spark", upgrades=1},
        gloves={name="Studded glove", gear="glove"}
    },
    rooms = {
        sentries={kind="fight", text="Two Skeleton Warriors", encounter="sentries"},
        hoard={kind="chest", text="Take the equipment inside.", name="Iron chest", reward="gloves"},
        spark={kind="event", text="A spark flickers in the dark.", name="Lost spark", reward="spark"},
        gate={kind="portal",text="Leave these stacks for the next phase.", name="Portal"},
        fire={kind="camp",text="Rest or forget a card.", name="Camp"},
        throne={kind="boss",text="Defeat the King to escape.",encounter="throne"}
    },
    chapters = {
        gaol={name="The Gaol",hall="crown", phases={
            {cards={"sentries","hoard","spark","sentries","gate","sentries"},
             opening={"fight","chest","event"}},
            {cards={"fire","sentries","spark","hoard","throne","sentries"},
             opening={"camp","fight","event"}}
        }}
    }
}
