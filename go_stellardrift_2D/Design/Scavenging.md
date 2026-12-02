---
tags: [stellar-drift, design, economy]
updated: 2026-12-02
source: https://claude.ai/artifact/QtDrFCxLq5WACA5kZBZYPW
---

# Scavenging

Part of [[Stellar Drift 2D]]

Ruins and derelict stations are long-lived sites with two layers: resource deposits that can be harvested again and again at a falling rate and slowly refill, and a treasure layer of one-off caches that deeper surveys reveal over time. Deposits matter most to colonies; scavenger players can live off them slowly.

## Site model

- **Deposits:** each has a commodity (metals, salvaged parts, rare alloys, data fragments), a current reserve R, a maximum R\_max, a base extraction rate and a regeneration rate. Some regenerate (self-repairing autofactories, accumulating debris); some are finite but large.
- **Treasure layer:** caches (rare items, blueprints, weapons, stranded survivors) hidden at survey depths 1 to N. Each survey pass reveals the next depth.
- **Hazard:** dormant defences that can reactivate, hazardous environments, and other harvesters competing for the same site.

$$
\begin{aligned}
\text{yield}_{day} &= rate \cdot skill \cdot equipment \cdot \sqrt{R / R_{max}} \\
R &\leftarrow R - \text{yield}_{day} + regen \cdot (1 - R / R_{max})
\end{aligned}
$$

The square root makes over-harvesting give diminishing returns, and the regeneration term refills fastest when a site is nearly empty, so resting a site is worthwhile.

## Three ways to harvest

| Mode | Who uses it | How it works | Risk |
| --- | --- | --- | --- |
| Salvage operation | Scavenger player, NPC scavengers | Park a fleet with salvage-equipped ships; yield goes into their holds daily; costs supplies | The fleet is stationary and exposed |
| Salvage outpost | Player, factions | Build a small unmanned station that harvests into its own storage; collect it periodically | Can be raided; storage caps out |
| Salvage yards (colony building) | Colonies in the same system | Continuous harvest of nearby sites into colony industry | Ties the colony to the site; worth defending |

Competition is part of the design: NPC scavenger fleets and factions harvest the same sites, so good sites become contested, and an outpost's storage is a raid target in its own right.
