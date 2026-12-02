---
tags: [stellar-drift, design]
updated: 2026-12-02
source: https://claude.ai/artifact/QtDrFCxLq5WACA5kZBZYPW
---

# Vision and design pillars

Part of [[Stellar Drift 2D]]

Stellar Drift is a 2D top-down fleet-command sandbox in the spirit of Starsector, where the map itself is a living opponent: hyperspace flows, stars bend it, and the size of your fleet changes how you ride it. It is built in Go on Kaiju Engine, and the build order is chosen so each milestone teaches a specific part of Go.

Five pillars decide what goes in and what stays out:

1. **Navigation is gameplay.** Hyperspace currents drift and swirl, gravity wells pull, and a good slingshot saves days and fuel. Plotting a route is a skill, not a click.
2. **Everything is somewhere.** Cargo sits in a specific ship's hold, a character rides a specific ship, a rare item sits in a specific colony. Losing, bribing, raiding and kidnapping all work on that fact.
3. **The sector runs on a budget.** Factions spend fleet creation points that their colonies produce. Hurt the colonies and the fleets thin out.
4. **Whole fleets fight.** No deployment points: every ship fights, entering where and when its position on the campaign map puts it, in the formation it was travelling in. Retreat means crossing the map back the way you came.
5. **Sites last.** Ruins and derelict stations are renewable resource nodes with a treasure layer, worth returning to and worth settling near.

| Feature | Starsector | Stellar Drift |
| --- | --- | --- |
| Hyperspace terrain | Static storms and clouds | Moving currents and storm cells |
| Star gravity | Cosmetic in hyperspace | Gravity wells; slingshots matter |
| Fleet size and terrain | Bigger fleets are slower, more visible | Bigger fleets also resist turbulence better |
| Cargo | One shared fleet pool | One hold per ship |
| Characters | Officers and admins, mostly abstract | Characters ride ships and live in colonies; can be captured or killed |
| Faction fleets | Spawned by market rules | Bought from a pool of fleet creation points |
| Combat deployment | Deployment points, reinforcements | All ships deployed, start in travel formation |
| Retreat | Top or bottom map edge | The edge your fleet came from |
| Ruins and derelicts | Mostly one-shot loot | Renewable nodes plus loot |
