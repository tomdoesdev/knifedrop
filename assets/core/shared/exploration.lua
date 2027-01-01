-- What you can use on the stacks. core.lua says which ones you start with.
return {
    tools = {
        lantern={name="Lantern", art="lantern", action="peek", charges=1,
            text="Look beneath the top card without moving it."},
        hook={name="Hook", art="hook", action="swap", charges=1,
            text="Swap the top two cards of a stack."}
    }
}
