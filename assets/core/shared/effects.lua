-- What effects can use by name.
return {
    -- A script gets a number and what the player can see. It returns one operation.
    scripts = {
        heavy=function(damage) if damage>=15 then return {op="add",amount=6} end return {op="add",amount=0} end
    }
}
