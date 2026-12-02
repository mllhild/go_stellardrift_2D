---
tags: [stellar-drift, engineering]
updated: 2026-12-02
source: https://claude.ai/artifact/QtDrFCxLq5WACA5kZBZYPW
---

# Risks and open questions

Part of [[Stellar Drift 2D]]

The biggest risks are scope and engine maturity, and the plan answers both the same way: thin vertical slices, and a simulation core that does not depend on the engine.

| Risk | Why it matters | Mitigation |
| --- | --- | --- |
| Scope | Starsector took a small team over a decade | Milestones are playable slices; anything not on the roadmap waits |
| Kaiju is work in progress | APIs can change; its 2D tooling is younger than its 3D | Pin an engine commit; keep all Kaiju calls in `internal/view` and `internal/ui`; prove the build setup in M0 |
| Building against the engine from a separate module | Kaiju links C libraries (Vulkan, Soloud, Bullet) from its `src/libs` submodule | M0 spike: build a window from `go_stellardrift_2D` via `go.work` before anything else |
| Battle performance with every ship deployed | 80 ships plus projectiles at 60 fps | Spatial hash, sprite groups, object pools; profile with pprof from M5 on. M5: the simulation takes about 0.05 ms per 30 vs 30 tick with no allocations; the drawing side still has to be measured at 60 fps on the Mac (`-scene battle -selftest`) |
| Battle feel | The AI and the damage numbers decide whether battles are readable and fair; first values are guesses | `simlab -scenario battle` and `raid` give repeatable battles to tune against; record changes in the Fleet combat note |
| Hyperspace feels random | Moving terrain can read as noise rather than a puzzle | Forecast overlay (M3: F key, 2/5/10 days), trajectory preview, a consistent visual language (M3: flowing streaks for currents, purple clouds for storms). Still to judge in play: whether storms are frequent enough to matter and rare enough to plan around |
| Hyperspace field cost | The 128 × 128 display grid takes 2–3 ms per update on 2 cores | The simulation does not use the grid; the display refreshes it only every 0.05 game day. If it is too slow on the Mac: a coarser grid or updating a few rows per frame |
| Lost determinism | Go map iteration order is random by design; Go may fuse multiply-adds (FMA) on arm64 but not on amd64, so float results can differ between CPU types | `core.Store` iterates in ID order; tests and simlab hash the state after N ticks; hashes are compared on one CPU type only. Cross-machine determinism (replays, multiplayer) would need explicit float32 conversions to block FMA |
| Fleet screen as HUD text | The M4 fleet screen and market are text in the HUD label plus keys; fine for testing, clumsy with many ships or goods | A real UI (panels, buttons, drag and drop) is part of M9; until then keep lists short |
| Runaway economy | FCP loops can snowball or collapse | Balance in the headless runner over 20 to 50 simulated years |
| Intellectual property | A successor must not copy | Original names, art, text and lore |

Decided on 2026-12-01 and written into the design notes:

- Escape is across the map; spawn place and arrival time come from campaign positions. Engagement radius about 500 campaign units; arrival delays 0 to 300 seconds ([[Fleet combat]]).
- Small fleets couple more strongly to currents ([[Navigation]]).
- Fuel, supplies and crew are spread evenly per ship, with priority ships filled first ([[Ships, cargo and fleets]]).
- Salvage from a destroyed ship depends on how it died and how many pieces (1 to 10) it broke into ([[Ships, cargo and fleets]]).
- You provide the art: frigate about 100 px, destroyer 180, cruiser 300, capital 500; stations from capital-sized modules; nose up; lighting from nearby stars and stations; break-up pieces generated from the sprite; a normal map with every sprite ([[Art and sprites]]).

Still open:

- [ ] The placeholder art adds strikecraft, corvettes and dreadnaughts. Do they need hyperspace mass, FCP cost and a shipyard tier like the other four sizes?
