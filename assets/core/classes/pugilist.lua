-- Marta, with her ability and cards.
return {
    classes = {
        pugilist = {name="Marta", title="Pugilist", art="marta", health=50,
            deck={"jab","jab","jab","jab","guard","guard","guard","haymaker","feint"},
            dice={"bone","bone","bone","cinder"}, ability="turn",
            gear={"knuckles","crook","plate","horn"}, containers={"weapon","pack"}, inventory="mixed"}
    },
    abilities = {
        turn={class="pugilist",name="Turn Over",action="flip",cost="any",charges=1,refresh="turn",
            text="Flip a die to its opposite face.",hint="Refreshes each turn."}
    },
    -- Where gear goes. The window called "mixed" is in assets/look/ui/inventory.lua.
    containers = {
        weapon={name="Weapon",slot=true,accepts={"weapon"}},
        pack={name="Pack",rows={
            "####",
            "####",
            ".##."}}
    },
    cards = {
        -- Low dice move Marta's feet, and high dice throw her fists.
        -- Each upgrade is a card of its own. The two should do different jobs.
        jab={name="Jab",class="pugilist",art="jab",cost="any",damage=5,mark="ember",bonus=3,
            branches={"one_two","check_hook"}},
        one_two={name="One-Two",class="pugilist",art="flurry_of_blows",cost="free",damage=4},
        check_hook={name="Check Hook",class="pugilist",art="jab",cost="any",damage=5,block=5},
        guard={name="Guard",class="pugilist",art="guard",cost="any",block=6,
            branches={"roll_with_it","shoulder_barge"}},
        roll_with_it={name="Roll With It",class="pugilist",art="weave",cost="1-3",block=10},
        shoulder_barge={name="Shoulder Barge",class="pugilist",art="shoulder_barge",cost="high",block=8,damage=8},
        haymaker={name="Haymaker",class="pugilist",art="haymaker",cost="high",damage=14,mark="ember",bonus=6,
            branches={"wind_up","liver_shot"}},
        wind_up={name="Wind-Up",class="pugilist",art="wild_swing",cost="charge:12",damage=32,mark="ember",bonus=8},
        liver_shot={name="Liver Shot",class="pugilist",art="hammer_fist",cost="high",damage=11,interrupt=true},
        feint={name="Feint",class="pugilist",art="feint",cost="1-3",delay=1,
            branches={"long_count","slip_inside"}},
        long_count={name="Long Count",class="pugilist",art="fake_out",cost="1-3 and 1-3",delay=2,block=6},
        slip_inside={name="Slip Inside",class="pugilist",art="sidestep",cost="1-3",damage=8,dispel=true},
        lunge={name="Lunge",class="pugilist",art="lunge",cost="any",damage=4,bonusranks={3,4,5,6},rankbonus=7,
            branches={"rush","long_arm"}},
        rush={name="Rush",class="pugilist",art="wide_kick",cost="free",damage=2,bonusranks={3,4,5,6},rankbonus=4},
        long_arm={name="Long Arm",class="pugilist",art="push_kick",cost="any",damage=4,bonusranks={3,4,5,6},rankbonus=13},
        throw={name="Throw",class="pugilist",art="throw",cost="any",damage=3,interrupt=true,dispel=true,
            branches={"slam","trip"}},
        slam={name="Slam",class="pugilist",art="bears_grip",cost="high",damage=13,interrupt=true,dispel=true},
        trip={name="Trip",class="pugilist",art="trip",cost="1-3",interrupt=true,delay=1},
        second_wind={name="Second Wind",class="pugilist",art="breather",cost="any and any",extradice=1,block=4,
            branches={"deep_breath","adrenaline"}},
        deep_breath={name="Deep Breath",class="pugilist",art="breather",cost="any and any",extradice=1,block=13},
        adrenaline={name="Adrenaline",class="pugilist",art="steady_breath",cost="any",extradice=1}
    }
}
