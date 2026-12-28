After looking through Knifedrop again, with the benefit of the code reduction work and the rendering optimization pass, I think the biggest opportunity is to **simplify the architecture around how the game resolves actions, represents effects and communicates what happened.**

There are some genuinely good foundations here. I would keep Go, Lua, Ebitengine, deterministic simulation, the headless client, and the general concept of Auras.

However, if I had free rein to start over, I would design considerably smaller boundaries between those systems.

I also found three concrete bugs while investigating this, which reinforce some of the architectural concerns below.

# 1. The current state of the codebase

Approximate production Go line counts in the current working tree, excluding tests.

| Package | Lines | Responsibility |
|---|---:|---|
| `sim` | 17,438 | Rules, combat, content, effects, dungeon generation, saves |
| `cmd/game` | 11,834 | Rendering, animation, input, audio and interface |
| `headless` | 2,408 | Scenarios, commands and assertions |
| `player` | 1,450 | Player-visible state and previews |
| `look` | 1,292 | Visual content and animation definitions |
| `session` | 372 | Recording and persistence |
| **Total** | **34,794** | Excluding other tools and clients |

The amount of code alone doesn't particularly concern me. What concerns me is how many systems need to understand the same gameplay concepts independently.

My priorities would be as follows.

| Priority | Area | Impact | Effort |
|---|---|---|---|
| P0 | Unify simulation and previews | Very high | Medium |
| P0 | Make effect resolution explicit | Very high | High |
| P1 | Redesign the Lua content boundary | Very high | High |
| P1 | Separate animation playback from game state | Very high | High |
| P1 | Remove global content state | High | Medium |
| P1 | Simplify state ownership and commands | High | Medium |
| P2 | Redesign the rendering architecture | High | High |
| P2 | Improve persistence and compatibility | High | Medium |
| P2 | Consolidate content authoring and tooling | High | Medium |
| P2 | Improve automated behavioral testing | High | Medium |

# 2. Unify simulation and previews

**This is the first thing I would fix.**

One of Knifedrop's core design principles is that the player can always see what's coming. This is especially important because the player is expected to reason about combinations of cards, enemies, equipment and effects.

Currently, there are several ways of working out what an action would do.

- [sim/playing.go](https://github.com/tomdoesdev/knifedrop/blob/086d01d683420b45735a3a6ca649dcc1bda5303b/sim/playing.go) handles actual card resolution.
- [sim/forecast.go](https://github.com/tomdoesdev/knifedrop/blob/086d01d683420b45735a3a6ca649dcc1bda5303b/sim/forecast.go) simulates previews.
- [player/view.go](https://github.com/tomdoesdev/knifedrop/blob/086d01d683420b45735a3a6ca649dcc1bda5303b/player/view.go) combines several different previews.
- Ability previews have their own execution path.
- Turn previews perform additional simulations.

The recent changes to combat previews have improved this, but there is still significant duplication.

### I reproduced a gameplay bug

I created a temporary Lua Aura that deals three additional damage whenever a card moves an enemy.

I then played a card that deals two damage and pushes its target.

| Situation | Preview | Actual result |
|---|---|---|
| Enemy with 46 health | 2 damage | 5 damage |
| Enemy with 5 health | Survives | Dies |

The reason is that `previewUse()` stops before the movement reaction is processed by the full card resolution.

This is particularly concerning because the Lua effect is entirely valid. A content author can introduce incorrect forecasts without making a mistake in their content.

### There is also a performance cost

I benchmarked constructing a `player.View` with eight targeted cards.

| Enemies | Time per view | Allocated memory | Allocations |
|---|---:|---:|---:|
| 1 | 0.35 ms | 224 KiB | 1,090 |
| 6 | 2.99 ms | 1.39 MiB | 8,574 |

This happens when constructing a new view, rather than every rendered frame. Nevertheless, it's substantial work for a turn-based game, particularly on slower machines.

### What I would build instead

One authoritative resolution function.

```go
// Resolve executes an action and records everything that happened.
func (s *State) Resolve(command Command) (Result, error)
```

Both previews and gameplay would use it.

```go
// Preview resolves an action on an isolated copy using only information
// available to the player.
func (s *State) Preview(command Command) (Result, error) {
    preview := s.ForkVisible()
    return preview.Resolve(command)
}
```

The result would contain enough information to derive damage, healing, movement, broken attacks, reactions and subsequent enemy actions.

Resolution would have explicit boundaries so a preview could distinguish damage caused by playing the card from damage caused by the subsequent enemy turn.

I would also calculate detailed previews on demand and cache them until the game state changes. The stair already uses a similar approach through [player/stair.go](https://github.com/tomdoesdev/knifedrop/blob/086d01d683420b45735a3a6ca649dcc1bda5303b/player/stair.go).

The important invariant would be that **every deterministic prediction the interface makes must agree with actual execution**. Hidden information would remain explicitly unavailable to previews.

---

# 3. Redesign the Aura and effect system

I think Auras are one of the strongest architectural ideas in Knifedrop. I would make them even more central to the game.

The issue is that their implementation has accumulated many different mechanisms for achieving similar things.

Currently we have:

- Auras
- Effects
- Grants
- Deeds
- Rules
- Hooks
- Moments
- Questions
- Interceptors
- Conditional actions
- Persistent effects
- Maintained effects
- Lua callbacks

These concepts have legitimate purposes, but understanding how they interact requires reading a considerable portion of `sim`.

Relevant files include [auras.go](https://github.com/tomdoesdev/knifedrop/blob/086d01d683420b45735a3a6ca649dcc1bda5303b/sim/auras.go), [grants.go](https://github.com/tomdoesdev/knifedrop/blob/086d01d683420b45735a3a6ca649dcc1bda5303b/sim/grants.go), [moments.go](https://github.com/tomdoesdev/knifedrop/blob/086d01d683420b45735a3a6ca649dcc1bda5303b/sim/moments.go), [rule.go](https://github.com/tomdoesdev/knifedrop/blob/086d01d683420b45735a3a6ca649dcc1bda5303b/sim/rule.go), [keeping.go](https://github.com/tomdoesdev/knifedrop/blob/086d01d683420b45735a3a6ca649dcc1bda5303b/sim/keeping.go) and [stopping.go](https://github.com/tomdoesdev/knifedrop/blob/086d01d683420b45735a3a6ca649dcc1bda5303b/sim/stopping.go).

### What I would build instead

I would define four fundamental concepts.

| Concept | Responsibility |
|---|---|
| **Action** | Something that changes game state |
| **Event** | A record of something that happened |
| **Effect** | Behavior that modifies or reacts to an action or event |
| **Aura** | An attached collection of effects with an owner, source, strength and lifetime |

Everything else should be expressible through these concepts where practical.

For example:

| Gameplay feature | Implementation |
|---|---|
| Poison | Aura reacting to turn start and healing |
| Equipment passive | Aura attached while equipped |
| Class passive | Permanent Aura |
| Memory fragment | Aura scoped to a particular card's resolution |
| Vulnerability | Aura modifying incoming damage |
| Stun | Aura intercepting an enemy action |
| Dungeon modifier | Aura scoped to a dungeon or encounter |
| Card dealing damage | Direct action |
| Gaining block | Direct action |

I would keep fundamental game mechanics such as drawing cards, occupying ranks, resolving turns and applying damage in Go.

### Make the order of resolution explicit

An attack might resolve through these stages.

```text
Attack requested
    ↓
Validate action
    ↓
Calculate cost
    ↓
Apply action modifiers
    ↓
Resolve each hit
    ├── Modify outgoing damage
    ├── Modify incoming damage
    ├── Check prevention
    ├── Apply damage
    ├── Resolve reactions
    └── Resolve deaths
    ↓
Resolve post-action effects
    ↓
Check combat outcome
```

The current implementation already has many of these stages implicitly embedded in function calls.

I would make them explicit, ordered and observable.

That would make questions like these much easier to answer.

- Does Thorns trigger before Leech?
- Does killing an enemy prevent its reaction?
- Does an overexerted attack trigger a fragment twice?
- What happens when an Aura grants another Aura that immediately triggers?

The existing depth limit in [moments.go](https://github.com/tomdoesdev/knifedrop/blob/086d01d683420b45735a3a6ca649dcc1bda5303b/sim/moments.go#L376) is a useful safeguard. I would supplement it with a trace showing the exact chain of effects that led to a resolution loop.

---

# 4. Make Lua the definitive source of gameplay content

Knifedrop is already heading in the right direction here.

However, Go still knows too much about the meaning of individual gameplay effects, particularly older mechanics.

For example, [uncommon_rules.go](https://github.com/tomdoesdev/knifedrop/blob/086d01d683420b45735a3a6ca649dcc1bda5303b/sim/uncommon_rules.go) contains specialized behavior for particular types of card modification. There are also specialized hooks for mechanics such as dodging, repeating attacks, absorbing strikes and changing otherwise unplayable cards.

Some are currently only exercised by debug content.

### Another bug I reproduced

I gave the player the existing **One-two** Aura and played Punch.

The combat log reported:

> An attack missed you, and Punch happens again.

No attack had missed the player.

This comes from [repeatReason()](https://github.com/tomdoesdev/knifedrop/blob/086d01d683420b45735a3a6ca649dcc1bda5303b/sim/playing.go#L159), which tries to infer why an attack was repeated and falls back to an explanation associated with an older mechanic.

The effect that caused the repeat already has an identity. That identity should follow the action through resolution.

### My preferred Lua architecture

I would treat Go as the engine and Lua as the definition of the game being played by that engine.

**Go owns**

- State and deterministic randomness
- Action execution
- Effect ordering
- Resource accounting
- Target selection primitives
- Content validation
- Collision and movement rules
- Persistence

**Lua owns**

- Cards and enemies
- Classes and adventurers
- Equipment and fragments
- Aura definitions and effect combinations
- Dungeon content
- Balance values
- Gameplay-specific reactions
- Conditions and abilities

For example, I would aim for an authoring experience along these lines.

```lua
aura {
    id = "one_two",
    name = "One-two",

    duration = until_attack(),

    effects = {
        modify("attack_repetitions", add(1)),
    },
}
```

Or a reactive effect.

```lua
aura {
    id = "herding",
    name = "Herding",

    effects = {
        on("enemies_moved", {
            recover(strength),
        }),
    },
}
```

These are illustrative proposals for the authoring API.

The content should be compiled into validated Go data structures when loaded. Ordinary effects should require no Lua interpreter calls during combat where the engine can execute the declared operations directly.

Lua functions would remain available for genuinely unusual behavior.

That gives us flexibility without paying the cost of running arbitrary script logic for every common gameplay operation.

---

# 5. Remove global mutable content

I consider this one of the most important technical debts in the project.

[sim/content.go](https://github.com/tomdoesdev/knifedrop/blob/086d01d683420b45735a3a6ca649dcc1bda5303b/sim/content.go#L47) currently contains global state.

```go
var loaded *content
var ContentVersion string
```

This makes a number of otherwise convenient calls possible.

```go
cardID.Kind()
auraID.Kind()
enemyID.Known()
```

But it also means that the entire process shares one definition of the game.

The card builder demonstrates the consequences. [cmd/cards/server.go](https://github.com/tomdoesdev/knifedrop/blob/086d01d683420b45735a3a6ca649dcc1bda5303b/cmd/cards/server.go#L25) has a mutex specifically because loading content changes the rules for the whole program.

The editor also temporarily loads different content and restores the original definitions afterwards.

### What I would build instead

An immutable content catalogue that belongs to a game instance.

```go
type Game struct {
    Content *Catalogue
}

type Run struct {
    game  *Game
    state RunState
}
```

Loading content would return a catalogue.

```go
content, err := LoadContent(files)
game := NewGame(content)
run := game.NewRun(seed, setup)
```

The catalogue could be shared safely between multiple runs while separate catalogues could coexist.

This would enable:

- Parallel simulation with different balance configurations.
- Previewing unsaved content without replacing loaded content.
- Simpler isolated tests.
- Comparing two versions of a card.
- Future mod support.
- Safer content hot reloading.
- More efficient automated balance testing.

I would accept slightly more explicit code in exchange for removing this global dependency.

---

# 6. Separate permanent state from temporary resolution state

The current [Fight structure](https://github.com/tomdoesdev/knifedrop/blob/086d01d683420b45735a3a6ca649dcc1bda5303b/sim/fight.go#L38) is responsible for a considerable amount of state.

It contains the player's current condition, enemies, cards, history, randomness, effects and several temporary variables describing an action that is currently being resolved.

Examples include:

```go
using
bonus
usingBonus
scaling
swinging
chosen
source
cause
reactsTo
reacting
ahead
```

These are useful during execution, but they make reasoning about the state of a fight considerably harder.

Nested effects must carefully save and restore earlier values.

### I would split this into three structures

```go
type FightState struct {
    Player  Combatant
    Enemies []Enemy
    Cards   Piles
    Auras   AuraStore
    Turn    TurnState
}
```

```go
type ActionContext struct {
    Source Source
    Target Subject
    Card   CardInstanceID
    Cause  EffectID
    Hit    int
}
```

```go
type Resolver struct {
    State  *FightState
    Events []Event
    // Pending reactions and their execution order.
}
```

The fight state describes what exists between actions. The resolver owns the temporary information needed to execute an action.

This would make nested reactions, copying state, forecasting, serialization and debugging significantly easier.

I would also reconsider how `Run`, `Fight` and `Person` share and transfer ownership of data.

The current design is clever, but rules such as a fight borrowing arrays from the player and giving them back on victory introduce lifecycle requirements that every contributor has to remember.

---

# 7. Redesign the boundary between simulation and animation

This is probably the biggest architectural change I would make in `cmd/game`.

The existing animation system is capable of producing some very good results. The underlying issue is how much the client needs to deduce from the simulation.

Consider these files.

- [sim/event.go](https://github.com/tomdoesdev/knifedrop/blob/086d01d683420b45735a3a6ca649dcc1bda5303b/sim/event.go)
- [cmd/game/events.go](https://github.com/tomdoesdev/knifedrop/blob/086d01d683420b45735a3a6ca649dcc1bda5303b/cmd/game/events.go)
- [cmd/game/theatre.go](https://github.com/tomdoesdev/knifedrop/blob/086d01d683420b45735a3a6ca649dcc1bda5303b/cmd/game/theatre.go)
- [cmd/game/swings.go](https://github.com/tomdoesdev/knifedrop/blob/086d01d683420b45735a3a6ca649dcc1bda5303b/cmd/game/swings.go)
- [cmd/game/doing.go](https://github.com/tomdoesdev/knifedrop/blob/086d01d683420b45735a3a6ca649dcc1bda5303b/cmd/game/doing.go)

The simulation produces a flat list of events.

The client then examines upcoming events to determine things such as:

- Whether an attack is a finisher.
- Which enemies were reached by a card.
- Whether several hits belong to one swing.
- Whether an enemy's death was caused by the current attack.
- Which visual effect should occur.

The client also maintains an intermediate version of the player view, modifying health, block, enemies and cards while animations play.

This becomes increasingly fragile as the number of reactive effects grows.

### I would introduce explicit action results

For example, the simulation could produce a structured result like this.

```text
Play Card #42
├── Spend 2 exertion
├── Attack
│   ├── Hit #1
│   │   ├── Deal 6 damage to Enemy #3
│   │   └── Trigger Thorns
│   │       └── Deal 2 damage to Player
│   └── Hit #2
│       ├── Deal 6 damage to Enemy #3
│       └── Defeat Enemy #3
└── Trigger Fragment #7
    └── Draw 1 card
```

This could be implemented efficiently using a flat event slice with action IDs, parent IDs and hit indices. It doesn't require allocating a tree of objects.

The animation system would consume those results and produce a timeline.

```text
Simulation result
        ↓
Animation planner
        ↓
Timeline
        ↓
Characters, camera, particles and audio
```

The simulation would remain completely unaware of animation timing.

The animation planner would own presentation decisions, using the existing Lua animation definitions.

This would also make it easier to implement simultaneous attacks, overlapping reactions, animation skipping, slow motion and replay scrubbing.

### A smaller issue I would fix immediately

[throwCard()](https://github.com/tomdoesdev/knifedrop/blob/086d01d683420b45735a3a6ca649dcc1bda5303b/cmd/game/events.go#L177) identifies cards by their definition ID and the currently lifted card.

Knifedrop already gives individual card copies unique numbers.

Those identities should be used consistently throughout playback, particularly now that two copies of the same card can have different stars and memory fragments.

The same principle applies to [showAura()](https://github.com/tomdoesdev/knifedrop/blob/086d01d683420b45735a3a6ca649dcc1bda5303b/cmd/game/events.go#L377), which currently searches for the Aura by its displayed name.

Names should be available for presentation. Stable identities should determine behavior.

---

# 8. Redesign the Go client around scenes

The current `app` structure is the central coordinator for virtually everything in the graphical client.

It owns or embeds responsibility for:

- Sessions
- Screens
- Transitions
- Combat playback
- Character selection
- Input
- Preferences
- Animation
- Audio
- Menus
- Debug tools
- Rendering

Splitting methods across different files helps navigation, but hundreds of methods still have access to the same application state.

If I started over, I would use independent scenes.

```go
type Scene interface {
    Update(Input, float64) Transition
    Draw(*Renderer)
}
```

For example:

```text
Application
├── TitleScene
├── CharacterSelectionScene
├── EscapeScene
├── DungeonSelectionScene
├── MapScene
├── StairScene
├── CombatScene
├── RewardScene
└── EndingScene
```

And a separate stack of overlays.

```text
CombatScene
    └── DeckOverlay
        └── CardInspectionOverlay
```

Each scene would own its temporary state, layout, input handling and animations.

Shared services would be passed in explicitly.

```go
type Services struct {
    Session *session.Session
    Assets  *Assets
    Audio   *Audio
    Prefs   *Preferences
}
```

A combat scene should have no knowledge of how prisoner selection works. A settings overlay should have no knowledge of how a dungeon is generated.

I would keep this implementation small. Knifedrop does not need a complicated general-purpose scene framework.

---

# 9. Make rendering more deliberate

The rendering optimization pass produced substantial improvements, but I think a client designed from the beginning around resource efficiency would go further.

## A. Separate static and dynamic layers

Many screens contain large amounts of artwork and interface elements that rarely change.

I would classify rendering work by how frequently it changes.

| Layer | When it needs rebuilding |
|---|---|
| Background artwork | Scene or resolution changes |
| Map paths | Map or available choices change |
| Card faces | Card appearance changes |
| HUD layout | Relevant game state changes |
| Text layout | Text or font size changes |
| Characters | Every animation frame |
| Particles and lighting | Every animation frame |
| Hover feedback | Pointer or selection changes |

The recent map and timeline optimizations are early examples of this approach.

I would formalize it with explicit invalidation and resource budgets, while measuring the GPU cost of additional cached layers.

## B. Introduce asset lifetimes

I would make asset ownership explicit.

```text
Game lifetime
    Fonts, common symbols, common shaders

Run lifetime
    Player, deck, equipped items

Scene lifetime
    Dungeon backgrounds, doors, map artwork

Encounter lifetime
    Enemy parts, encounter effects

Frame lifetime
    Temporary geometry and drawing buffers
```

This would give us predictable memory usage over long runs.

The previous optimization pass introduced selective texture release. A more comprehensive asset manager would make it harder for future content additions to accidentally retain hundreds of megabytes.

## C. Prepare assets offline

I would investigate generating more of the following during the existing artwork build process.

- Pre-sized character parts.
- Texture atlases for compatible small assets.
- Card thumbnails.
- Symbol atlases.
- Precomputed image dimensions and bounds.
- Resolution variants for large backgrounds.

There is little benefit in repeatedly asking a low-end computer to perform image preparation that we could perform once while building the game.

I would retain original artwork and continue supporting development-time asset loading.

## D. Make performance a tested requirement

I would establish repeatable benchmark scenes covering actual gameplay.

| Scenario | What it measures |
|---|---|
| Six enemies, full hand | Normal combat rendering |
| Repeated attacks and reactions | Animation and effect spikes |
| Large deck | Card and text caching |
| Dungeon transitions | Asset loading stalls |
| Long run | Retained graphics memory |
| Large Aura combinations | Simulation and preview costs |

A future change should be demonstrably safe against these workloads.

---

# 10. Simplify commands and events

The current [Command structure](https://github.com/tomdoesdev/knifedrop/blob/086d01d683420b45735a3a6ca649dcc1bda5303b/sim/command.go#L39) represents every possible action using one struct containing many optional fields.

The same is true of [Event](https://github.com/tomdoesdev/knifedrop/blob/086d01d683420b45735a3a6ca649dcc1bda5303b/sim/event.go#L112).

This is convenient initially, but it permits a considerable number of meaningless combinations.

For example, a command for ending the turn can technically contain a fragment, a rank, a list of discarded cards and an equipment selection.

I would prefer more strongly typed command payloads.

```go
type PlayCard struct {
    Card   CardInstanceID
    Target Subject
}

type EndTurn struct{}

type Equip struct {
    Item CardInstanceID
}
```

I would keep a simple serializable representation at the recording boundary.

### Avoid relying on enum ordering

Currently, several decisions are made using checks like:

```go
if c.Kind < Equip
```

This means the order of a command enumeration has gameplay significance.

I would replace this with explicit command registration or classification, keeping validation and execution together.

That would also make it easier to introduce new commands without inadvertently changing replay compatibility.

---

# 11. Improve saving and replay compatibility

The existing deterministic recording system is genuinely valuable.

I would absolutely keep it.

There are two things I would change.

### A. Make save compatibility more deliberate

The current content version is derived from the exact contents of the Lua files in [sim/content.go](https://github.com/tomdoesdev/knifedrop/blob/086d01d683420b45735a3a6ca649dcc1bda5303b/sim/content.go#L233).

As a result, changing a comment in a shipped Lua file changes the content version and can invalidate a mid-combat save with recorded actions.

That is understandably conservative during development, but it becomes problematic once people are playing released builds.

I would separate:

- Save format version.
- Simulation rules version.
- Gameplay content version.
- Presentation content version.

I would maintain compatibility for changes known to be cosmetic and provide migrations where practical. Arbitrary Lua behavior would still require conservative compatibility handling.

### B. Make commands immutable once accepted

I reproduced an issue involving a debug command stored during a fight.

| Operation | Health |
|---|---:|
| Apply health command | 20 |
| Create save | 20 |
| Change the original command argument to 9 | Live game remains at 20 |
| Resume the previously created save | **9** |

The saved command still references the original `Cheat` pointer.

This is a debug-command issue, and I have no evidence that ordinary player actions are corrupting saves. It does demonstrate why command ownership should be enforced consistently.

[copyCommands()](https://github.com/tomdoesdev/knifedrop/blob/086d01d683420b45735a3a6ca649dcc1bda5303b/sim/save.go#L60) already handles some mutable command fields. I would centralize this responsibility for every command.

---

# 12. Stop duplicating the content schema across tools

The card builder is an excellent feature, but it exposes another architectural problem.

A single new gameplay operation can require changes in several places.

- The Lua reader.
- The simulation.
- The validation rules.
- The description generator.
- The symbol generator.
- The card builder.
- The budget calculator.
- The editor's available controls.

For example, compare [sim/deeds.go](https://github.com/tomdoesdev/knifedrop/blob/086d01d683420b45735a3a6ca649dcc1bda5303b/sim/deeds.go#L93) and [cmd/cards/deeds.go](https://github.com/tomdoesdev/knifedrop/blob/086d01d683420b45735a3a6ca649dcc1bda5303b/cmd/cards/deeds.go#L51).

The builder maintains its own understanding of which operations exist and which arguments they accept.

I would introduce a shared operation definition that exposes metadata for the different consumers.

Conceptually:

```go
type OperationDefinition struct {
    Name       string
    Arguments  []Argument
    Targets    []TargetKind
    Triggers   []Trigger
    Execute    ExecuteFunc
    Validate   ValidateFunc
}
```

The editor could discover available operations and their constraints directly from the engine.

The budget calculator could attach pricing information to those same operation identities.

The goal would be that adding a new general-purpose gameplay operation requires defining it once and deliberately specifying which tools support it.

The existing `RuleTriggers()` implementation is already moving in this direction.

---

# 13. What the architecture would look like if I started over

I would aim for something along these lines.

```text
knifedrop/
│
├── assets/
│   ├── content/             Lua gameplay definitions
│   ├── look/                Artwork and animation definitions
│   └── sound/               Audio assets
│
├── engine/
│   ├── content/             Lua loading and validation
│   ├── combat/              Combat state and resolution
│   ├── effects/             Auras, modifiers and reactions
│   ├── dungeon/             Maps, encounters and progression
│   ├── state/               Shared game state and identities
│   └── replay/              Commands and recording formats
│
├── player/                  Visible state and predictions
├── session/                 Persistence and run management
│
├── client/
│   ├── render/              Ebitengine drawing primitives
│   ├── assets/              Resource management
│   ├── animation/           Timeline and character playback
│   ├── scenes/              Screen-specific behavior
│   ├── ui/                  Reusable interface elements
│   ├── audio/               Sound playback
│   └── input/               Controls and interaction
│
├── cmd/
│   ├── game/                Graphical entry point
│   ├── play/                Terminal entry point
│   ├── headless/            Scenario entry point
│   ├── cards/               Content editor
│   └── budget/              Balance tools
│
└── scenarios/               Executable gameplay specifications
```

I would establish package boundaries as their responsibilities become independent. I would avoid creating dozens of tiny Go packages that constantly need to import one another.

The overall flow would be simple.

```mermaid
flowchart TD
    Lua[Lua content] --> Catalogue[Validated content catalogue]

    Catalogue --> Engine[Game engine]
    Commands[Player commands] --> Engine

    Engine --> State[Authoritative game state]
    Engine --> Results[Structured action results]

    State --> View[Player-visible view]
    State --> Preview[Isolated preview]
    Preview --> View

    Results --> Planner[Animation planner]
    Results --> Log[Combat log]

    View --> Terminal[Terminal client]
    View --> Scenes[Game scenes]
    Planner --> Timeline[Animation timeline]

    Timeline --> Renderer[Renderer]
    Timeline --> Audio[Audio]
    Scenes --> Renderer

    Commands --> Recording[Recording]
    State --> Save[Save]
```

The rules would have no knowledge of the graphical client. The graphical client would have no responsibility for interpreting gameplay rules.

# 14. What I would deliberately avoid

There are several architectural approaches I don't think Knifedrop needs.

### A full Entity Component System

The game has a small number of combatants, a limited board and discrete turns. An ECS would introduce considerable complexity for relatively little benefit.

### A generic event bus

Explicit, synchronous gameplay resolution is easier to debug and reproduce. An unrestricted publish-and-subscribe system would make effect ordering harder to reason about.

### Moving the entire simulation into Lua

Go is well suited to deterministic state management, performance-sensitive calculations, validation and automated testing.

Lua should remain the language in which we author the game.

### Replacing Ebitengine

The renderer has demonstrated that it can perform well after targeted optimization. I see no compelling reason to replace the graphics engine.

### Aggressive concurrency

I would keep the simulation single-threaded and deterministic. Background asset preparation and independent simulation runs are good candidates for concurrency.

### Excessive abstraction

I would happily duplicate five straightforward lines of code if eliminating them required an abstraction that made the game harder to understand.

We have already reached the point where further line-count reduction alone offers diminishing returns.

# 15. How I would approach the refactor

I would **keep the existing game playable throughout the process**.

A complete rewrite would risk losing a considerable amount of subtle gameplay behavior that has already been discovered and tested.

Instead, I would approach it in the following order.

### Phase 1 — Establish correctness

- Fix the three reproduced bugs.
- Expand preview-versus-execution tests.
- Establish simulation and rendering benchmarks.
- Preserve representative animation screenshots.
- Add stronger tests for command and state isolation.

### Phase 2 — Simplify the simulation

- Introduce explicit content catalogues.
- Separate temporary resolution state from persistent fight state.
- Unify preview and actual command resolution.
- Standardize entity and card identities.
- Introduce structured action results.

### Phase 3 — Consolidate effects and Lua

- Formalize action resolution stages.
- Consolidate modifiers, reactions and interceptors.
- Move remaining content-specific behavior into Lua.
- Audit specialized hooks that only support retired or debug content.
- Expose shared operation metadata to the content editor.

### Phase 4 — Simplify the graphical client

- Separate the animation planner from playback.
- Introduce independent scenes and overlays.
- Extract reusable UI components.
- Establish explicit asset lifetimes.
- Continue optimizing rendering against repeatable benchmarks.

### Phase 5 — Harden the game for release

- Improve save compatibility.
- Introduce content migrations.
- Optimize prepared assets.
- Automate performance regression detection.
- Validate behavior on genuinely low-end hardware.

---

# My overall recommendation

If I could only make three substantial changes to Knifedrop, they would be:

1. **One authoritative simulation path for gameplay and predictions.**
2. **A smaller, more consistent effect system built around Lua-authored Auras.**
3. **Structured simulation results that the graphical client can animate without reconstructing gameplay.**

Those three changes would address a large proportion of the complexity across both `sim` and `cmd/game`. They would also make future content significantly cheaper to develop.

The ultimate measure of the architecture, in my opinion, should be whether we can add a new class, a dozen cards, several equipment combinations, a new enemy and a new dungeon without needing to modify the Go engine.

When we can do that consistently, while retaining accurate previews, deterministic replays, good performance and expressive animations, I would consider the architecture successful.

I've treated this as an architectural review. I ran temporary verification programs against the current working tree, including its in-progress changes, and made no changes to the repository.
