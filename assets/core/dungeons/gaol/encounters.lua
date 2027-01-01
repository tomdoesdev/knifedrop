-- Who you fight on the way to the King, and in which teams.
return {
    -- Every team has at least one threat that damage can't break.
    moves = {
        bite={name="Bite",damage=5,turns=1},
        call={name="Call the nest",summon="rat",turns=2,threshold=14},
        cover={name="Cover",guard=2,protection=60,duration=3,turns=1,preventable=true,threshold=16},
        overhead={name="Overhead",damage=20,turns=2,threshold=24,releases=true},
        shot={name="Quick shot",damage=14,turns=1},
        aim={name="Aimed shot",damage=26,turns=2,threshold=24},
        claw={name="Claw",damage=16,turns=1},
        feed={name="Feed",turns=2,threshold=20,preventable=true,parts={{op="heal",amount=22}}},
        grab={name="Grab",damage=6,turns=1},
        hammer={name="Hammer",damage=24,turns=2,threshold=26},
        shove={name="Shove",damage=14,turns=1},
        stab={name="Stab",damage=14,turns=1},
        left={name="Left",damage=18,turns=1},
        right={name="Right",damage=22,turns=1},
        knockout={name="Knockout blow",damage=36,turns=2,threshold=32,preventable=true}
    },
    enemies = {
        rat={name="Rat",art="rat",hp=14,moves={"bite"}},
        brood={name="Brood Rat",art="brood_rat",hp=20,moves={"call"}},
        warrior={name="Skeleton Warrior",art="skeleton_warrior",hp=34,moves={"cover","overhead"}},
        archer={name="Archer",art="archer",hp=32,moves={"shot","aim"}},
        ghoul={name="Ghoul",art="ghoul",hp=64,moves={"claw","feed"}},
        hand={name="Crawling Hand",art="crawler",hp=14,moves={"grab"}},
        brute={name="Skeleton Brute",art="skeleton_brute",hp=50,moves={"hammer","shove"}},
        cutthroat={name="Cutthroat",art="cutthroat",hp=30,moves={"stab"}},
        champion={name="Fallen Champion",art="champion",hp=75,moves={"left","right","knockout"}}
    },
    encounters = {
        rats={name="The nest",team={"rat","rat","rat","brood"},reward="nest"},
        post={name="The guard post",team={"warrior","archer"},reward="post"},
        feeding={name="The feeding",team={"hand","ghoul","hand"},reward="practice"},
        hammer={name="Knife and hammer",team={"cutthroat","brute"},reward="purse"},
        champion={name="Fallen Champion",team={"warrior","champion"},reward="title"}
    }
}
