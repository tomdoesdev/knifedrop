-- Content for tests only. It never ships, and the game's own content can change
-- without touching it. Tests and scripted runs rely on these names, numbers and
-- their order, so change a copy in the test instead of editing this file.
local jab = { name="Jab", class="pugilist", art="jab", cost="any", damage=12, bonus=5, mark="ember",
    branches={"heavy_jab","quick_jab"} }
local pack = {
    classes = {
        pugilist = {name="Marta", title="Pugilist", art="marta", health=50,
            deck={"jab","guard","haymaker","jab","guard","jab","haymaker","guard"},
            dice={"bone","bone","bone","cinder"}, ability="turn"},
        shaman = {name="Pip", title="Shaman", art="pip", health=50,
            deck={"wolf","cry","hide","hunt","wolf","hide","wolf"},
            dice={"bone","bone","spirit","spirit"}, ability="rotate"}
    },
    dice = {
        bone={faces={1,2,3,4,5,6},name="Bone die"},
        spirit={faces={1,2,3,4,5,6},name="Spirit die",mark="wolf"},
        cinder={faces={1,2,3,4,5,6}, name="Cinder die",mark="ember"}
    },
    marks = {wolf={name="Wolf"},ember={name="Ember"}},
    abilities = {
        rotate={name="Turn the Wheel",class="shaman",action="rotate",cost="any",charges=4,refresh="fight",
            text="Advance a die one face.",hint="6 wraps to 1."},
        turn={class="pugilist",name="Turn Over",action="flip",cost="any",charges=1,refresh="turn",
            text="Flip a die to its opposite face.",hint="Refreshes each turn."}
    },
    cards = {
        jab=jab,
        wolf={name="Wolf at the Door",class="shaman",cost="any",art="wolf_at_the_door",damage=14,mark="wolf",bonus=9,
            branches={"dire_wolf","ambush"}},
        hide={name="Thick Hide",class="shaman",cost="any",art="thick_hide",block=12,
            branches={"pelt","shelter"}},
        cry={name="Hawk's Cry",class="shaman",cost="any",art="hawks_cry",interrupt=true,dispel=true,damage=6,
            branches={"shriek","swoop"}},
        hunt={name="Wild Hunt",class="shaman",cost="any and any",damage=42,art="wild_hunt",
            branches={"pursuit","stampede"}},
        haymaker={class="pugilist",name="Haymaker", art="haymaker", cost="high", damage=42,
            branches={"knockout","wild_swing"}},
        guard={name="Guard", art="guard", cost="any", block=10,
            branches={"iron_guard","instinct"}},
        -- Each upgrade is a card of its own.
        heavy_jab={name="Heavy Jab",class="pugilist",art="jab",cost="any",damage=24,bonus=5,mark="ember"},
        quick_jab={name="Quick Jab",class="pugilist",art="jab",cost="free",damage=12},
        dire_wolf={name="Dire Wolf",class="shaman",cost="any",art="wolf_at_the_door",damage=26,mark="wolf",bonus=9},
        ambush={name="Ambush",class="shaman",cost="free",art="wolf_at_the_door",damage=14},
        pelt={name="Pelt",class="shaman",cost="any",art="thick_hide",block=20},
        shelter={name="Shelter",class="shaman",cost="free",art="thick_hide",block=12},
        shriek={name="Shriek",class="shaman",cost="any",art="hawks_cry",interrupt=true,dispel=true,damage=18},
        swoop={name="Swoop",class="shaman",cost="free",art="hawks_cry",interrupt=true,dispel=true,damage=6},
        pursuit={name="Pursuit",class="shaman",cost="any",damage=42,art="wild_hunt"},
        stampede={name="Stampede",class="shaman",cost="any and any",damage=65,art="wild_hunt"},
        knockout={name="Knockout",class="pugilist",art="haymaker",cost="high",damage=70},
        wild_swing={name="Wild swing",class="pugilist",art="haymaker",cost="any",damage=42},
        iron_guard={name="Iron guard",art="guard",cost="any",block=20},
        instinct={name="Instinct",art="guard",cost="free",block=10}
    },
    -- Ordered exploration slots. Each copy starts a phase with its own charges.
    belt = {"lantern", "hook"},
    tools = {
        lantern={name="Lantern", art="lantern", action="peek", charges=1,
            text="Look beneath the top card without moving it."},
        hook={name="Hook", art="hook", action="swap", charges=1,
            text="Swap the top two cards of a stack."}
    },
    recipes={{left="glove",right="ring",result="gauntlet"}},
    gear = {
        ring={name="Iron ring",art="guard",effects={{when="turn",op="block",amount=2}}},
        gauntlet={name="Iron gauntlet",art="guard",
            effects={{when="turn",op="block",amount=5},{when="power",op="add",amount=4}}},
        glove={name="Studded glove", art="jab", effects={{when="hit",script="thorns",text="After a direct hit, deal 2 more damage"}}}
    },
    -- A script gets a number and what the player can see. It returns one operation.
    scripts = {thorns=function(damage) return {op="damage", amount=2} end},
    moves = {
        cut={name="Cut", damage=7, turns=1},
        cleave={name="Cleave", damage=15, turns=2, threshold=10},
        brace={name="Shield",guard=2,protection=50,duration=2,turns=1,preventable=true,threshold=10},
        protect={name="Cover",guard=3,protection=50,duration=3,turns=1,removable=true},
        volley={name="Volley",turns=2,damage=16,threshold=12},
        rush={name="Rush",turns=1,damage=12},
        crush={name="Crush", damage=18, turns=1}
    },
    enemies = {
        warrior={name="Skeleton Warrior", art="skeleton_warrior", hp=15, moves={"cut","cleave"}},
        shield={name="Shield bearer",art="skeleton_warrior",hp=23,moves={"brace","cut"}},
        keeper={name="Defender",art="skeleton_warrior",hp=23,moves={"protect","cleave"}},
        bow={name="Archer",art="archer",hp=18,moves={"volley","cut"}},
        king={name="The Bone King", art="bone_king", hp=60, moves={"crush","cleave"}}
    },
    encounters = {
        sentries={name="Skeletons", team={"warrior","warrior"}, reward="spark"},
        line={name="Shield wall",team={"shield","keeper","bow"},reward="spark"},
        throne={name="The Bone King",team={"king"}}
    },
    rewards = {
        spark={name="A spark", upgrades=1},
        band={name="Iron ring",gear="ring",coins=1,upgrades=1},
        gloves={name="Studded glove", gear="glove"}
    },
    rooms = {
        sentries={kind="fight", text="Two Skeleton Warriors", encounter="sentries"},
        hoard={kind="chest", text="Take the equipment inside.", name="Iron chest", reward="gloves"},
        spark={kind="event", text="A spark flickers in the dark.", name="Lost spark", reward="spark"},
        wares={kind="shop",name="Trader",text="Buy the last glove.",price=1,reward="gloves"},
        smith={kind="smith",name="Blacksmith",text="Combine two pieces of equipment."},
        stone={kind="bargain",name="Buried ring",text="Break the seal to take the ring.",reward="band",maxcost=10},
        line={kind="fight",text="Two defenders and an archer.",encounter="line"},
        unknown={kind="mystery",outcomes={"wares","line"}},
        gate={kind="portal",text="Leave these stacks for the next phase.", name="Portal"},
        fire={kind="camp",text="Rest or forget a card.", name="Camp"},
        throne={kind="boss",text="Defeat the King to escape.",encounter="throne"}
    },
    chapters = {
        gaol={next="vault",name="The Gaol",hall="crown", phases={
            {cards={"sentries","hoard","spark","sentries","gate","sentries"},
             opening={"fight","chest","event"}},
            {cards={"fire","sentries","spark","hoard","throne","sentries"},
             opening={"camp","fight","event"}}
        }},
        vault={name="The Vault",hall="crown",danger={{{enemy="bow",move="rush"}}},phases={
            {cards={"stone","stone","wares","smith","line","gate"},
             opening={"bargain","bargain","shop"},swaps=1},
            {cards={"fire","unknown","wares","throne","smith","line"},
             opening={"camp","mystery","shop"},limits={shop=1},variety=2,swaps=1}
        }}
    }
}
return pack
