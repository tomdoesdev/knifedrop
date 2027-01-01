-- The way through the Gaol, and what you find there.
return {
    chapters = {
        -- Spacing keeps the way out from turning up straight away.
        gaol={name="The Gaol",hall="crown",phases={
            {cards={"rats","post","feeding","trainer","memory","chest","patrol","patrol","gate"},
             opening={"fight","fight","shop"},spacing=2},
            {cards={"fire","champion","hammer","patrol","patrol","memory","smuggler","throne"},
             opening={"camp","fight","shop"},spacing=1}
        }}
    },
    rooms = {
        rats={kind="fight",text="Something is calling them.",encounter="rats"},
        post={kind="fight",text="A Warrior and an Archer.",encounter="post"},
        feeding={kind="fight",text="It heals when it eats.",encounter="feeding"},
        hammer={kind="fight",text="One is quick. One is not.",encounter="hammer"},
        champion={kind="fight",text="He fights like you.",encounter="champion"},
        -- Becomes one of these when the stacks are dealt.
        patrol={kind="mystery",outcomes={"rats","post","feeding"}},
        chest={kind="chest",name="Iron chest",text="Take what's inside.",reward="wraps"},
        trainer={kind="shop",name="Old fighter",text="She can teach you one thing.",price=3,reward="lesson"},
        smuggler={kind="shop",name="Smuggler",text="Buy the heavy bracers.",price=3,reward="bracers"},
        memory={kind="event",name="A memory",text="Your hands remember.",reward="memory"},
        gate={kind="portal",name="Portal",text="Leave these stacks for the next phase."},
        fire={kind="camp",name="Camp",text="Rest or forget a card."},
        throne={kind="boss",text="Defeat the King to escape.",encounter="throne"}
    },
    -- A fight always pays the same kind of prize. Players keep one card or none.
    rewards = {
        nest={name="A new trick",coins=1,cards={pugilist={"lunge","jab","haymaker"}}},
        post={name="A new trick",coins=1,cards={pugilist={"throw","guard","haymaker"}}},
        practice={name="Practice",upgrades=1,coins=1},
        purse={name="A dead man's purse",coins=3},
        title={name="The Champion's title",upgrades=2,coins=1},
        memory={name="A memory",upgrades=1},
        lesson={name="Second Wind",cards={pugilist={"second_wind"}}},
        wraps={name="Old wraps",gear="wraps"},
        bracers={name="Lead bracers",gear="bracers"}
    }
}
