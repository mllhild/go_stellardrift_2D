---
tags: [stellar-drift, design, navigation]
updated: 2026-12-02
source: https://claude.ai/artifact/QtDrFCxLq5WACA5kZBZYPW
---

# Navigation

Part of [[Stellar Drift 2D]]

Fleets have momentum in both layers, and three forces act on them besides their own drive: currents, gravity and turbulence. Navigation skill means reading those forces, forecasting them, and spending fuel only where the terrain will not do the work for you.

## Hyperspace terrain that moves

- **Currents.** A velocity field built from curl noise over (x, y, t). Curl noise is divergence-free, so it swirls and streams like a fluid with no sinks where fleets pile up. It drifts slowly, so a fast lane this month is a headwind next month.
- **Storm cells.** Regions of turbulence that travel along deterministic paths and grow and fade over weeks. They carry the turbulence value T used below, and their cores throw damaging strikes.
- **Gravity wells.** Every star system pulls on hyperspace in proportion to its stellar mass. Very close to a star, tidal shear adds turbulence, so the deepest pass is also the most dangerous.
- **Evaluation.** The field is sampled on a coarse grid (about 250 units per cell), refreshed every few ticks and read with bilinear interpolation. This is the first good place for a goroutine worker pool.

## Fleet movement model

Each tick, with u = v − κ·C as the fleet's speed relative to the current:

$$
\begin{aligned}
\mathbf{a}_{drive} &= \operatorname{clamp}\!\left(\frac{s_{burn}\,\hat{\mathbf{d}} - \mathbf{u}}{\tau_{drive}},\ a_{max}\right) \\
\mathbf{a}_{over} &= -\frac{\max(0,\ |\mathbf{u}| - s_{max})}{\tau_{over}}\,\hat{\mathbf{u}} \\
\mathbf{a}_{grav} &= \sum_i \frac{G M_i\,(\mathbf{c}_i - \mathbf{p})}{\left(|\mathbf{c}_i - \mathbf{p}|^2 + \varepsilon_i^2\right)^{3/2}} \\
\mathbf{a}_{turb} &= \frac{T(\mathbf{p}, t)}{\sqrt{1 + M_f / M_{ref}}}\,\boldsymbol{\xi} \\
\mathbf{v} &\leftarrow \mathbf{v} + (\mathbf{a}_{drive} + \mathbf{a}_{over} + \mathbf{a}_{grav} + \mathbf{a}_{turb})\,\Delta t, \qquad \mathbf{p} \leftarrow \mathbf{p} + \mathbf{v}\,\Delta t
\end{aligned}
$$

- d̂ is the ordered heading, s\_burn the chosen burn level, s\_max the fleet's top speed (slowest ship, minus logistics penalties).
- Speed gained from gravity above s\_max is not braked by the drive; it bleeds off slowly (τ\_over of about 3 days). That "overspeed" is what a good slingshot buys.
- εᵢ softens each well so the pull stays finite at the centre. Gravity acts on every fleet equally, as in real physics.
- ξ is a random unit vector from the fleet's RNG stream; M\_f is the fleet's hyperspace mass (frigate 1, destroyer 2, cruiser 4, capital 8).
- Velocity first, then position (semi-implicit Euler). This keeps flybys and orbits stable where plain Euler would gain energy every pass.

## Slingshots, honestly

A flyby of a well that does not move only bends your course; you leave at the speed you arrived. The plan gives slingshots real value three ways, all of which fall out of the model above:

1. **Free turns.** Bending a route around a star costs no fuel and no drive time.
2. **Moving wells.** Speed is measured against the current, so a star with a current flowing past it is a moving well in the fleet's frame. A flyby there can add up to about twice the local current speed. Good slingshot spots move as the currents move.
3. **Burn at the bottom.** An emergency burn (fuel for instant Δv) adds more energy when done at the closest point of a flyby than far away (the Oberth effect). Timing it is a skill.

In realspace, planets really orbit, so flybys of planets and moons give true speed gains.

## Fleet size and turbulence

Large fleets resist turbulence better: random kicks shrink with the square root of fleet mass (formula above), storm strike damage scales with M\_ref / (M\_ref + M\_f), and formation cohesion decays more slowly. Small fleets keep their own advantages: higher top speed, lower sensor profile, cheaper jumps.

Currents pull small fleets harder. The coupling κ in u = v − κ·C falls with fleet mass:

$$
\kappa(M_f) = \kappa_{min} + \frac{1 - \kappa_{min}}{1 + M_f / M_c}
$$

With κ\_min = 0.3 and M\_c = 8 as starting values, a lone frigate (M\_f = 1) gets κ ≈ 0.92 and rides a current almost at full speed, while a 60-mass fleet gets κ ≈ 0.38 and ploughs through. Small fleets surf, big fleets push through, so each has a different best route. The same holds against them: a headwind slows a small fleet far more.

Cohesion is a 0 to 1 value per fleet that turbulence lowers and calm space restores. It sets how scrambled the travel formation is when a battle starts.

## Realspace

- Stars and gas giants have gravity wells with the same model; there are no currents, except a gentle outward solar wind that makes inbound legs slightly slower.
- Terrain: asteroid belts (damage above a safe speed), nebulae (sensor cover, drag), coronas near stars (combat readiness loss), magnetic fields (sensor noise).
- Moving destinations: stations and jump points ride their planets, so intercept courses lead the target.

## Tools for the player and the AI

- **Trajectory preview.** Simulate the fleet forward 10 to 30 days under its current orders and draw the ghost path, including gravity bends. This is the main tool for hand-flown slingshots.
- **Forecast overlay.** Because currents and storms are functions of time, the map can show them days ahead. Displayed forecasts get noisier with lookahead; better sensors and navigator officers sharpen them.
- **Route planner.** Version 1: time-dependent A\* on the coarse grid, cost = time + fuel + storm exposure. Version 2: sample a few hundred heading and burn schedules, roll each out with the real model, keep the best. AI fleets use the same planner, so they also exploit slingshots.

## Implementation status (M2)

Realspace is built (`internal/sim/starsystem`, `internal/sim/nav`, `internal/sim/realspace`). Starting values, all open to tuning:

| Setting | Value |
| --- | --- |
| Standard drive top speed | 4,000 units/day |
| Drive acceleration | 8,000 units/day² (full speed in half a day) |
| Drive response | 0.1 day |
| Overspeed decay | 3 days (time constant) |
| Gravity fade | full pull out to 60 % of a body's influence radius, smoothly to zero at the radius |
| Preview | 15 days ahead, a dot every 0.1 day, recomputed 4 times a second or when orders change |

- Orders: stop, coast (drive off), move to a point, intercept a body (aims at where it will be, matches its velocity), park (ride along with a body).
- In overspeed (above the drive's own top speed) the drive only steers; a nebula's lower top speed is braked normally.
- Rule kept by a test: every body's strongest pull is below the standard drive's acceleration, so every well can be climbed out of.
- Test system Tessaly: star, Ardent, Halcyon with a station, gas giant Vesper (about 1,309 units/day on its orbit) with two moons, Cinder, an outer jump point, the asteroid belt The Shards (safe speed 1,500) and the nebula Pale Veil (half speed).
- Measured: coasting past Vesper's trailing side at 3,000 units/day leaves at 3,566 (+19 %); the same pass with Vesper frozen leaves at 3,053 (+2 %, from its moons); the leading side loses about 18 %.

## Implementation status (M3)

Hyperspace is built (`internal/sim/hyper`, `internal/sim/well`, `internal/sim/campaign`). The sector is 40,000 × 40,000 units with 14 star systems at least 4,500 apart; only Tessaly can be entered so far. Starting values, all open to tuning:

| Setting | Value |
| --- | --- |
| Hyperspace drive | top speed 1,500 units/day, acceleration 3,000 units/day², response 0.1 day |
| Currents | curl of 3D Perlin noise (x, y, time), two layers: wide streams (9,000 units, change over 40 days) and eddies (3,500 units, 12 days); RMS about 450, peak about 1,000 units/day |
| Current coupling κ(mass) | 0.3 + 0.7 / (1 + mass/8): a lone frigate is carried at about 90 %, mass 40 at about 42 % |
| Storms | 10 storm slots, one storm per 25–45-day cycle each; radius 1,500–3,500; drift up to 300 units/day; strength rises and falls as sin² over the storm's life |
| Turbulence | up to 30,000 units/day² at a full storm's centre; felt × 1/√(1 + mass/4) |
| Lightning | in the inner 40 % of a storm above 60 % strength, 2 strikes/day at full strength, 10 hull damage each for a light fleet |
| Cohesion | lost up to 0.5/day in a full storm (less for heavy fleets), recovers 0.3/day where turbulence is below 5 % of a storm's peak |
| Star wells | softened gravity, 2.5·10⁸ units³/day² per solar mass, softening 250, fade to zero at 3,000; tides near the star (within 500) add turbulence |
| Fuel | 1 per day under drive (holding and coasting are free); empty tanks limit burn to 25 % |
| Jumps | 10 fuel, half a day in transit; jump out from a system's jump point, jump in by arriving within 500 units of its star |
| Preview | 10 days ahead, without storm luck (kicks and strikes) |
| Forecast | F shows the field 0, 2, 5 or 10 days ahead; display-only noise grows to 250 units/day at 10 days |

- Orders in hyperspace: hold (against the current), coast (drift with it, settles in about a day), move to a point, travel to a system (stops at its edge; at an enterable system the jump starts on arrival).
- Storms and currents are pure functions of seed and time, so any moment, past or future, can be computed directly; that is what the forecast uses.
- **Deviation from the plan:** the plan had fleets read the current from a grid updated by a worker pool. Instead the simulation samples the field exactly at each fleet (about 0.15 µs per sample), and the 128 × 128 worker-pool grid feeds only the display. Previews stay exact, and results do not depend on the number of cores.
- Six AI traders of mass 1 to 32 fly between random systems, wait 0.5–2 days and refuel.
- Measured (`simlab -scenario storm`, fleets crossing one full storm side by side): roughness 19,300 / 14,500 / 8,900 / 6,100 for mass 1 / 4 / 16 / 40; lowest cohesion 0 / 0.13 / 0.52 / 0.63; furthest off course 305 / 223 / 202 / 108 units. Strike damage is random.
- Field grid update (128 × 128), budget 2 ms: on the Mac (10 cores) 1.5 ms with 1 worker, 0.40 ms with 10; on a 2-core cloud machine 3.1 ms and 2.3 ms.
