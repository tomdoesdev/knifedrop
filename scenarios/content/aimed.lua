-- Record two different groups even when a check prevents the sweep.
effect { id = "debug_aim_mark", name = "Aimed", text = "heals {n} each turn", on_turn = { mend(n) }, aura = {} }
effect { id = "debug_hit_mark", name = "Hit", text = "heals {n} each turn", on_turn = { mend(n) }, aura = {} }
card {
  id = "debug_checked_sweep", name = "Checked Sweep", cost = "1-6",
  on_use = {
    sweep(3, { check = { value = "block", op = ">", number = 0 } }),
    apply("debug_aim_mark", { target = "aimed" }),
    apply("debug_hit_mark", { target = "hit" }),
  },
}
