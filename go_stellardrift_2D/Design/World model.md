---
tags: [stellar-drift, design]
updated: 2026-12-02
source: https://claude.ai/artifact/QtDrFCxLq5WACA5kZBZYPW
---

# World model

Part of [[Stellar Drift 2D]]

The sector has two layers on one clock: a hyperspace plane where each star system is a point with a gravity well, and a realspace map per system that the player enters through jump points. Only the layer the player is in is rendered; both are simulated.

- **Sector.** 60 to 120 star systems scattered over a hyperspace plane about 40,000 units wide. `matrix.Float` (float32) keeps about 0.004-unit precision at that size, which is enough.
- **Star system.** One or two stars with mass, planets and moons on circular orbits (angle = phase + 2π·t / period), stations, jump points, asteroid belts, nebulae, ruins and derelicts. Because planets move, stations and jump points near them move too.
- **Transitions.** Jump points sit near the system edge and around gas giants. Jumping costs fuel and a short transit. A late-game drive can jump from anywhere at a higher fuel cost.
- **Time.** One game day is 10 real seconds at 1x, with pause, 2x and 4x. The simulation updates movement every tick, factions daily, colonies and economy monthly.
- **Spatial index.** A uniform grid of buckets per layer for detection, encounters and "what is near me" queries. Simple, fast, and a good first data-structure exercise.
- **Determinism.** Orbits, hyperspace currents and storm paths are pure functions of seed and time. Anything that is a function of time never needs saving and can be forecast exactly, which the navigation design depends on.
