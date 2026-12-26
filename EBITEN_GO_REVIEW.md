# Ebiten review follow-up

The original report covers `4a04454`. Read it with `git show 0b0d6bf:EBITEN_GO_REVIEW.md` for the reproduction steps and limits of that review.

| Reported risk | Current regression coverage |
|---|---|
| Crowds can displace the Keeper | [Active rank](scenarios/ranks-the-keeper-never-waits.jsonl) and [mandatory escorts](sim/delve_test.go) |
| Second tree, animation skip and keyboard confirmation | [Client input](cmd/game/input_test.go) |
| Broken replay and failed autosave | [Session](session/session_test.go) and [client feedback](cmd/game/input_test.go) |
| Forecast omits an interruption | [Stair costs and Keeper timing](sim/stair_test.go) |
| Repeated picture work | [Picture caching](cmd/game/pictures_test.go) and [profiling](cmd/game/probe.go) |

Walking belts, fixed attachments and the web server belonged to retired interfaces. [Command validation](headless/headless_test.go) still matters for local callers. Cache tests do not measure frame time. Profile the affected screen before claiming a speedup.
