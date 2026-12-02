---
tags: [stellar-drift, design]
updated: 2026-12-02
source: https://claude.ai/artifact/QtDrFCxLq5WACA5kZBZYPW
---

# NPC characters

Part of [[Stellar Drift 2D]]

Important characters always have a physical location: aboard a specific ship, inside a specific colony, held prisoner somewhere, or dead. Because they are somewhere, they can be found, intercepted, captured or killed, and their absence has measurable effects.

## The character model

- Fields: ID, name, faction, role (officer, governor, garrison commander, chief engineer, merchant, scientist, envoy, pirate captain), skills, traits, relations, and location.
- Location is a sum type, a good Go exercise in interfaces and type switches:

```go
type Location interface{ isLocation() }

type OnShip struct{ Ship ShipID }
type InColony struct{ Colony ColonyID; Building BuildingID } // Building may be zero
type Prisoner struct{ Holder HolderID }                       // a ship or a colony
type Dead struct{ Day int }

func (OnShip) isLocation()   {}
func (InColony) isLocation() {}
func (Prisoner) isLocation() {}
func (Dead) isLocation()     {}
```

## Travelling with fleets

- Characters occupy berths on a ship. Officers command the ship they sit on; governors, envoys and VIPs are passengers.
- Factions move important people between colonies on real fleets (a new governor, an admiral taking command, an envoy to a peace talk). Those fleets are on the map and can be intercepted.
- The player can carry passengers (missions), recruits and prisoners; each needs a berth on a specific ship.

## Colony NPCs

- Each colony has key posts: governor, garrison commander, and one head per major building (for example a chief engineer at the orbital works).
- Post holders give bonuses: production, stability, defence, ship build speed. An empty post loses its bonus until the faction appoints and transports a successor.

## Raids against people

- A ground raid can target resources, installed rare items, or a named character. Targeting a character requires knowing where they are (colony and building), from intel, contacts or bribes.
- Success depends on marines committed, garrison strength, building security and the target's traits. Outcomes: capture, kill, target escapes, or raid repelled.
- **Captured** characters become prisoners in a berth on one of the player's ships. They can be ransomed, exchanged, interrogated (for manifests, fleet routes, defences) or recruited if their traits allow.
- **Killed** characters leave their post empty; the faction's opinion of the player drops sharply and bounties may follow.

## Simulation cost

Only named characters (a few hundred) are simulated individually, with monthly assignment updates. Crews and populations stay as numbers.
