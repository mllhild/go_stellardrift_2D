---
tags: [stellar-drift, engineering, roadmap]
updated: 2026-12-02
source: https://claude.ai/artifact/QtDrFCxLq5WACA5kZBZYPW
---

# Roadmap

Part of [[Stellar Drift 2D]]

The build order puts the riskiest and most distinctive parts first: prove the engine setup, build the testable simulation core, then navigation, then everything that rides on it. Every milestone ends in something playable, and the next one starts only when its exit gate holds.

```mermaid
flowchart TB
    M0["M0 · Engine spike"] --> M1["M1 · Simulation core + simlab"]
    M1 --> M2["M2 · Realspace navigation"]
    M2 --> M3["M3 · Hyperspace"]
    M3 --> M4["M4 · Ships, cargo and fleets"]
    M4 --> M5["M5 · Fleet combat"]
    M5 --> M6["M6 · Factions and colonies"]
    M6 --> M7["M7 · Characters and raids"]
    M7 --> M8["M8 · Scavenging"]
    M8 --> M9["M9 · Saves, UI and content"]
    style M0 stroke-width:3px
```

| Milestone | Builds | Go it teaches | Done when |
| --- | --- | --- | --- |
| M0 · Engine spike (done 2026-12-02, checked on the Mac) | go.work linking ../../kaiju/src, Game implementing GameInterface, WASD ship, zoomable camera | Modules and workspaces, packages, build tags, how cgo libraries get linked | The game builds from its own repo and the sprite moves smoothly at 60 fps |
| M1 · Simulation core and headless runner (done 2026-12-02, checked on the Mac) | Fixed-step clock, typed IDs, generic Store, seeded RNG streams, cmd/simlab | Structs and methods, generics, table-driven tests, go test | Two simlab runs of 10,000 ticks end with the same state hash |
| M2 · Realspace navigation (built 2026-12-02; simlab flyby: moving Vesper +19 %, still Vesper within 3 %) | Orbiting planets, gravity wells, click-to-move, trajectory preview, belts and nebulae | Interfaces, vector math with kaijuengine.com/matrix, benchmarks | A flyby of a moving planet visibly changes the fleet speed |
| M3 · Hyperspace (built 2026-12-02; simlab storm: mass 40 shaken about a third as much as mass 1; field grid 0.40 ms with 10 workers on the Mac, 1.5 ms with 1) | Curl-noise currents, storm cells, star wells, turbulence by fleet mass, jumps, forecast | Goroutines, channels, a worker pool, profiling with pprof | Field update stays under 2 ms; small and large fleets ride one storm differently |
| M4 · Ships, cargo and fleets (built 2026-12-02, verified on the Mac; simlab cargo: 40 ore land in Pilgrim and are lost with it) | JSON content, per-ship holds, even spreading with priority ships, formation editor, break-up | encoding/json, struct tags, error wrapping, errors.Join | Bought cargo lands in a named ship and is lost together with that ship |
| M5 · Fleet combat (built 2026-12-02; 30 vs 30 at 0.05 ms per tick, 0 allocations; simlab raid: raiders captured and escaped) | Arena from campaign positions, timed arrivals in formation, weapons, ship AI, escape edges | Spatial hash, interfaces for behaviours, sync.Pool, allocation profiling | 30 vs 30 runs at 60 fps; escape, disable and boarding work end to end |
| M6 · Factions and colonies | FCP income and spending, buildings with item requirements, shipbuilding rules, markets | Package boundaries, state machines, deterministic iteration over maps | simlab runs 20 years with no faction collapsing or snowballing |
| M7 · Characters and raids | Characters with locations, VIP transport fleets, raids to capture or kill, intel and bribes | Sum types with interfaces, type switches | Capturing a governor cuts output until a successor arrives by fleet |
| M8 · Scavenging | Renewable sites, salvage operations, outposts, colony salvage yards, NPC scavengers | Tuning time-based systems with simlab metrics and benchmarks | A scavenger-only career earns a steady, modest income in simlab |
| M9 · Saves, UI and content | Versioned gzip saves, menus and intel screens, first full content set, balance pass | io.Reader and io.Writer, compress/gzip, save migrations, fuzz tests for loaders | A 10-hour campaign saves, loads and stays stable |

Navigation (M2, M3) comes before cargo and combat because it is the game's main difference from Starsector and the hardest thing to make feel right; finding that out early is cheap.
