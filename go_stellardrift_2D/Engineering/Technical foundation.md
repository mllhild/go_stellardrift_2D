---
tags: [stellar-drift, engineering, architecture]
updated: 2026-12-02
source: https://claude.ai/artifact/QtDrFCxLq5WACA5kZBZYPW
---

# Technical foundation

Part of [[Stellar Drift 2D]]

All game rules live in a pure-Go simulation package that never touches the Kaiju host; Kaiju only draws the state and collects input. This split is the most important decision in the plan. Rules become testable with plain `go test`, a headless runner can simulate 50 sector-years in seconds for balancing, and rendering bugs can never corrupt game state.

```mermaid
flowchart BT
    subgraph K["Kaiju Engine · kaijuengine.com"]
        direction LR
        host["Host + Updater<br/>frame loop, dt"]
        input["Input (hid)<br/>keys, mouse"]
        sprites["Sprites + camera<br/>sprite groups, ortho"]
        uimk["UI markup<br/>.go.html + CSS"]
    end
    subgraph A["Game adapters · internal/view, internal/ui"]
        direction LR
        campview["Campaign view<br/>map, overlays"]
        combview["Combat view<br/>ships, effects"]
        screens["Screens<br/>cargo, colony, intel"]
        cmdmap["Command mapper<br/>input to commands"]
    end
    subgraph S["Simulation core · internal/sim · imports only kaijuengine.com/matrix"]
        direction LR
        core["Core<br/>clock, IDs, stores"]
        world["World<br/>systems, orbits"]
        hyper["Hyperspace<br/>currents, storms"]
        nav["Navigation<br/>movement, planner"]
        fleets["Ships and fleets<br/>holds, formations"]
        combat["Combat<br/>battle simulation"]
        npcfac["NPCs, factions<br/>people, FCP, AI"]
        colsal["Colonies, salvage<br/>economy, sites"]
    end
    content["Content loader<br/>game_content/data JSON"]
    saves["Save and load<br/>versioned gzip JSON"]
    simlab["cmd/simlab<br/>headless balancing runs"]

    K -->|tick + input events| A
    A -->|drawings + UI updates| K
    A -->|commands, fixed steps| S
    S -->|read-only state| A
    content -->|definitions| S
    saves <-->|whole state| S
    simlab -->|steps it headless| S
```


Input becomes commands that the simulation applies at fixed steps; the views only read state. Content, saves and the headless runner talk to the simulation directly, with no engine in the loop.

| Decision | Choice | Why |
| --- | --- | --- |
| Go version | Go 1.26 | Kaiju's `go.mod` requires `go 1.26.0` |
| Linking the engine | `go.work` workspace with `../../kaiju/src` (paths are relative to the repo root) | Builds against your local engine checkout; teaches Go modules |
| Entry point | `Game` type implementing `bootstrap.GameInterface`; `main` calls `bootstrap.Main(&Game{}, nil)` | The engine's documented bootstrap path |
| Math | `kaijuengine.com/matrix` (`Vec2`, `Float`) in sim and view | Engine rule: no external math libraries |
| Time | Fixed-step simulation (campaign 20 ticks/s, combat 60 ticks/s) driven from `host.Updater` with an accumulator | Stable physics, reproducible results, frame-rate independent |
| Randomness | `math/rand/v2` PCG, one seeded stream per subsystem | Same seed gives the same sector; saves replay cleanly |
| References | Typed IDs (`type ShipID uint32`) in generic stores, not pointers between systems | Simple saves, no dangling pointers, teaches generics |
| Rendering | Orthographic camera; `visual2d/sprite` and sprite groups for ships and projectiles; `debug_draw` for nav overlays | All present in the engine today |
| UI | Kaiju markup (`.go.html` templates + CSS); one Go function per `onclick` | Engine UI has no JavaScript |
| Content | JSON definitions in `game_content/data`, loaded into Go structs and validated at startup | Moddable, diff-friendly, teaches `encoding/json` and struct tags |
| Concurrency | Single-threaded first; later a goroutine worker pool for the hyperspace field and faction AI | Learn goroutines and channels where they pay off, not everywhere |

Proposed layout of `go_stellardrift_2D`:

```text
go_stellardrift_2D/
  go.mod, go.work
  cmd/stellardrift/      main + Game (GameInterface, Launch)
  cmd/simlab/            headless runner: simulate N years, print stats
  internal/sim/          rules only, no Kaiju host imports
    core/                IDs, generic Store, fixed-step clock, RNG streams
    world/               sector, star systems, bodies, orbits
    hyper/               hyperspace flow field, storms, gravity wells
    nav/                 fleet movement, turbulence, route planner
    ship/  cargo/        hulls, loadouts, per-ship holds
    fleet/               fleets, formations, detection
    combat/              tactical battle simulation
    npc/  faction/       characters, factions, fleet creation points
    colony/  econ/       colonies, buildings, production, markets
    salvage/             ruins and derelicts as resource nodes
  internal/content/      JSON defs, loaders, validation
  internal/save/         versioned save and load
  internal/view/         Kaiju adapters: campaign view, combat view, camera, sprites
  internal/ui/           markup handlers, screens
  game_content/          sprites, data/*.json, ui/*.go.html, ui/*.css
```

The `internal/sim` tree must not import `kaijuengine.com/engine` or `rendering`; the test `internal/sim/boundary_test.go` runs `go list` and fails on any other engine import. Only `kaijuengine.com/matrix` is allowed there.
