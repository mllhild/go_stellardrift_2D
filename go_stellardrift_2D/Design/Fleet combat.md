---
tags: [stellar-drift, design, combat]
updated: 2026-12-02
source: https://claude.ai/artifact/QtDrFCxLq5WACA5kZBZYPW
---

# Fleet combat

Part of [[Stellar Drift 2D]]

A battle is built from the campaign moment that caused it: every ship of every fleet in the battle is deployed, entering where and when its position on the campaign map puts it, in its travel formation, facing the way it was flying, and a fleet escapes by reaching the far side of the map from where it started. Real-time with pause, as in Starsector.

## Building the battlefield

1. **Who fights.** Every fleet within the engagement radius of the contact point joins (about 500 campaign units, open to tuning), allies and enemies alike, as in Total War: Warhammer battles.
2. **Where they spawn.** The battle map is the campaign map around the contact point, scaled up. Each fleet spawns at its campaign position relative to the contact point, in its travel formation, facing its campaign heading. Cohesion below 1 jitters slot positions and facings.
3. **When they arrive.** Fleets at the contact point are there at second zero. Fleets further out arrive later: their entry time is the time they would need on the campaign map to reach the contact point at their current burn, converted to battle time. They enter at the map edge on their bearing. Arrival delays run from 0 to 300 seconds of battle time; a slow fleet inside the radius is capped at 300 seconds.
4. **Arena.** A rectangle aligned with the attacker's heading, sized to the engagement radius and the total fleet mass. Campaign time is paused while the battle runs.
5. **Surprise.** A fleet that saw the other first gets a few seconds of free manoeuvre before the other side's orders unlock.

## Escape edges

The escape zone of each fleet is the arena edge opposite its starting edge, which is the direction it was moving. Escape continues the campaign trajectory, so momentum and approach angle matter.

| Contact | Starting edges | How each side escapes |
| --- | --- | --- |
| Pursuit from behind | Both on the trailing edge, prey ahead | Prey runs for the leading edge; pursuer must cut it off |
| Head-on | Opposite edges | Both must break through or slip around the other fleet |
| Crossing at an angle | Adjacent edges | Each runs for the edge across from its own; flanks open up |
| Defender stationary (orbit, salvage op) | Defender in the middle, attacker on its approach edge | Defender escapes on the edge away from the attacker |
| Late reinforcement | The edge it enters on | The edge across from its entry edge |

Ships that escape rejoin their fleet in the campaign on the far side of the contact point, still moving along the original heading.

## Running a full-deployment battle

- **Command.** The player flies the flagship or none, and gives fleet orders on a pausable tactical map: hold formation, advance, focus target, escort ship X, disable not destroy, break for the escape edge.
- **Ship AI.** Per-ship behaviours (engage, kite, screen, escort, flee) chosen by a utility score. Escort and "protect this ship" matter because cargo and NPCs live on specific ships.
- **Simulation.** Newtonian movement with top speed and turn rate, armour by facing quadrant, shields and a heat or flux budget, weapon arcs, projectiles and missiles; fighters later.
- **Scale.** Everything is deployed, so plan for 40 versus 40 ships plus projectiles: a spatial hash for collisions, sprite groups for batched drawing, object pools for projectiles. Far-off ships can tick at lower fidelity if needed.

## Outcomes back to the campaign

- Destroyed: the hull breaks into pieces; how much of its hold and hull can be salvaged depends on how it was destroyed and how many pieces it broke into (see [[Ships, cargo and fleets]]). People aboard roll for death, escape or capture.
- Disabled: boardable; cargo and people can be taken; the hull can be towed or scuttled.
- Escaped: back on the campaign map with damage and reduced combat readiness.
- Faction FCP is lost for every destroyed hull, which is what makes battles change the strategic map.

## Implementation status (M5)

Built in `internal/sim/combat` (the battle, 60 ticks per second), `internal/sim/campaign` (contact, outcomes) and `internal/game/battle_view.go`. Starting values, all open to tuning:

| Setting | Value |
| --- | --- |
| Contact | a hostile fleet within 300 campaign units of the player starts a battle |
| Engagement radius | 500 campaign units; fleets within 300 of the contact point deploy at once, the rest arrive later |
| Arena | a square, half-width 3,000 + 400 × √(total fleet mass) units, aligned so the attacker flies towards +Y; campaign positions are scaled so the engagement radius reaches the edge |
| Arrival | campaign distance ÷ speed (at least 500 units/day) × 1,200 battle seconds per day, at most 300 s, entering at the edge on the fleet's bearing |
| Escape edge | the edge the fleet was flying towards; a stationary fleet's is away from the enemy; a reinforcement's is across from where it entered |
| Formation | each fleet's travel formation, facing its campaign heading; cohesion below 1 scatters slots (up to 150 units) and facings (up to 30°) |
| Combat readiness | 0.4 + 0.6 × the ship's share of full supplies, times its share of minimum crew, at least 0.2; scales speed, acceleration, turning and rate of fire |
| Shields | front arc per hull; damage becomes flux (kinetic × 2, high explosive × 0.5, energy × 1, times shield efficiency); a raised shield halves dissipation; full flux overloads for 4 s (no shield, no firing) |
| Armour | four quadrants (front, left, rear, right); a hit does damage × max(0.15, d / (d + armour)) to the hull, with d = damage × 0.5 for kinetic, × 2 for high explosive; the armour wears by 40 % of what it stopped |
| Destruction | worn down, or heavy overkill when the killing hit is over half the hull or overshoots by a quarter; a 15 % reactor detonation chance (40 % while overloaded); 30 % of worn-down kills leave a disabled hulk instead |
| Disable order | hits that would bring an enemy below 25 % hull cripple it instead; gunners and stray shots leave disabled hulks alone |
| Boarding | the nearest friendly ship with 10+ crew comes alongside a disabled enemy (no active enemy within 1,200 units), matches its speed within 40 units/s for 8 s; half its crew goes across against the defenders × 1.5; winning takes the ship with a prize crew |
| End | when only one side has ships still fighting or arriving, plus up to 60 s for boarding; draw at 900 s |
| After | every ship pays 10 % of its supply capacity; lost ships leave with their holds; captured ships join the captor's fleet with their holds; disabled ships are recovered if their side held the field, else lost; the NPC fleets keep away for 2 days |

- Weapons (`weapons.json`): light autocannon (kinetic), heavy mass driver (high explosive), pulse laser (energy), Lancet torpedo (homing, 4 shots). Hulls carry handling, flux, shield and weapon mounts (position in sprite pixels, facing, arc) in `hulls.json`.
- Ship AI: a `Behaviour` interface (engage, hold formation, escape, board, escort), scored every half second with a bonus for the current choice; the team order, focus target and escort ship feed the scores. Ships below 30 % hull run for their edge unless told to hold. AI teams retreat when their strength (hull + 4 × armour) falls below 35 % of the enemy's.
- Spatial hash: a dense grid of 600-unit cells over the arena, rebuilt each tick by counting sort, so nothing is allocated and every query visits ships in the same order. Projectiles live in a slice with swap-removal; `sync.Pool` hands out scratch lists for boarding assignments. A 30 vs 30 tick takes about 0.05 ms and allocates nothing (`simlab -scenario battle`, `go test -bench Melee30`).
- Tessaly has two NPC fleets of real ships: the Shard raiders (Cutlass, Jackal, Vixen; they hunt the player within 15,000 units from day 2) and the Halcyon patrol (Bulwark, Sentry; parked at Halcyon Station, joins fights there).
- Measured (`simlab -scenario raid`): the raiders attack at Halcyon Station on day 1.6 with the patrol in range; with the player's order "disable", Cutlass and Jackal are captured (Cutlass's 30 machinery and 20 luxury goods come with it) and Vixen escapes, after about 61 battle seconds.
- Not built yet: flying the flagship yourself, ship-to-ship collisions, fighters and point defence, surprise (free manoeuvre for the side that saw the other first), people aboard rolling for death/escape/capture (M7), salvage from the pieces (M8), battles in hyperspace.
