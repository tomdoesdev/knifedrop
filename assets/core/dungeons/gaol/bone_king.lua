-- The boss of the Gaol, and the Skeletons he raises.
return {
    moves = {
        sceptre={name="Sceptre",damage=20,turns=1},
        axe={name="Axe",damage=36,turns=2,threshold=34},
        raise={name="Raise the dead",summon="bodyguard",turns=1,threshold=20,preventable=true},
        shelter={name="Shelter",guard=1,protection=60,duration=3,turns=1,removable=true},
        slash={name="Slash",damage=10,turns=1}
    },
    enemies = {
        bodyguard={name="Skeleton",art="skeleton",hp=22,moves={"shelter","slash"}},
        king={name="The Bone King",art="bone_king",hp=115,moves={"sceptre","axe","raise"}}
    },
    encounters = {
        throne={name="The Bone King",team={"king","bodyguard"}}
    }
}
