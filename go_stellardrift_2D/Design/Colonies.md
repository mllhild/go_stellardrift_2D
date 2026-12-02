---
tags: [stellar-drift, design, economy]
updated: 2026-12-02
source: https://claude.ai/artifact/QtDrFCxLq5WACA5kZBZYPW
---

# Colonies

Part of [[Stellar Drift 2D]]

A colony's buildings decide what it produces and which ships it can build, and the best buildings need rare items that only come from scavenging, raids or quests. That ties the colony game to exploration and to conflict.

## Colony model

Size (1 to 10, population on a log scale), planet conditions, stability, building slots (grow with size), storage, market, garrison, key NPC posts, and installed items.

## Buildings and rare items

Each building definition lists its requirements, all checked by one validation function:

- minimum colony size and allowed planet conditions;
- prerequisite buildings (orbital works needs a spaceport);
- faction tags (some designs are faction-specific);
- required items, of two kinds: **catalysts** are consumed when construction starts; **cores** stay installed, keep the building running, and can be stolen by a raid, which shuts the building down.

Item names are original to this game (for example Lattice Forge, Resonance Core, Cryo Archive), not Starsector's.

## Which ships a colony can build

A colony can build hull H when all three hold:

1. **Size:** H's hull size is at most the colony's largest shipyard tier allows.
2. **Capabilities:** every tech tag on H (for example carrier, high-tech, shroud) is provided by the colony's buildings or installed cores.
3. **Faction:** the colony's faction knows H's blueprint (starting doctrine, captured or researched blueprints).

| Shipyard building | Min colony size | Largest hull | Requires |
| --- | --- | --- | --- |
| Repair dock | 3 | Repairs only | Spaceport |
| Light shipyard | 3 | Destroyer | Spaceport |
| Orbital works | 5 | Cruiser | Light shipyard |
| Heavy orbital works | 6 | Capital | Orbital works + Lattice Forge (core) |

Capability buildings sit beside shipyards: a hangar complex adds the carrier tag, an advanced fabricator plus a Resonance Core adds high-tech. The same rule decides what appears in the colony's ship market and what its faction's fleets can be bought with.

## Production

Monthly: commodities from industry buildings, FCP for the owning faction, and shipyard build points that pay for hulls in the build queue.
