---
tags: [stellar-drift, design]
updated: 2026-12-02
source: https://claude.ai/artifact/QtDrFCxLq5WACA5kZBZYPW
---

# Ships, cargo and fleets

Part of [[Stellar Drift 2D]]

Every ship carries its own hold, fuel tank and berths, and the fleet screens only add them up. Where something is stored becomes a decision with consequences in combat, in storms and in negotiations.

## Ships

- A ship is a hull definition plus a loadout: weapons in mounts, modifications, an officer berth, crew, combat readiness, hull and armour.
- Each hull defines cargo capacity, fuel capacity, passenger berths (for NPCs and prisoners), hyperspace mass and FCP cost.
- Hull sizes: frigate, destroyer, cruiser, capital. Size drives mass (1, 2, 4, 8), turbulence resistance, and which shipyards can build it.

## Per-ship holds

- **Storage.** Commodities stack inside a ship's hold. Unique items (rare colony items, blueprints, data cores) are individual entries, so the UI can say exactly which ship holds the Lattice Forge.
- **Bulk essentials are spread evenly.** Fuel, supplies and crew are distributed automatically: every ship gets the same fraction of what it needs (its crew requirement, its fuel and supply capacity). After a purchase, a loss or a transfer, the spread rebalances by itself outside combat.
- **Priority ships.** The player can mark ships as priority. Priority ships are filled to their full need first; the rest is then spread evenly over the other ships. A fleet short of crew therefore keeps its priority ships at full combat readiness, and the shortage lands on the others.
- **Valuable cargo stays where it is put.** Trade goods and unique items go to the best-protected ship by default, and the player can move them between ships at any time outside combat.
- **Consumption.** Daily fuel and supply use is drawn so that the even spread holds, so no single ship runs dry while others are full.
- **Destroyed ships break apart.** How a ship dies decides how many pieces it breaks into, and the pieces decide what can be salvaged (table below). A disabled ship keeps its hold intact and can be boarded. Prisoners and passengers on a lost ship may die, escape or be captured.

| How it was destroyed | Pieces | What can be salvaged |
| --- | --- | --- |
| Worn down (hull reaches zero from sustained fire) | 1 to 2 | Most of the hold and many parts, in the large pieces |
| Heavy overkill (a big burst far beyond remaining hull) | 3 to 6 | Split across the pieces; small pieces carry less |
| Reactor or magazine detonation | 7 to 10 | Little: scattered debris and a few parts |

The pieces are cut from the ship's own sprite at the moment of destruction (see [[Art and sprites]]), so no extra art is needed. Each piece carries a share of the hold and hull parts in proportion to its area, and small pieces lose more of their share. A piece destroyed again after the break-up loses everything it carried. Proposed starting rule, to tune in playtests.

## Knowing what the enemy carries

Enemy manifests are hidden by default and revealed in three levels:

1. **Scan:** fleet total value estimate, from sensors.
2. **Manifest:** what the fleet carries overall, from port gossip, intel items or interrogating a prisoner.
3. **Hold map:** which ship holds what, from bribing an officer or crew member, or from a hacking skill.

A hold map tells the player which ship to disable rather than destroy, and which passengers are aboard which ship.

## Fleets and formations

- A fleet is a list of ship IDs, a commander, a travel formation, cohesion, orders and a route.
- Formations are slot offsets in fleet-local space (line, wedge, column, box, screen, plus custom). The player assigns ships to slots in a formation editor.
- In the campaign, formation changes sensor profile and cohesion decay; in combat it is the exact starting layout.
- Fleet top speed is the slowest ship's burn, reduced when holds or berths are over capacity.

## Implementation status (M4)

Built in `internal/sim/fleet`, `internal/sim/breakup`, `internal/sim/content` and `internal/sim/campaign`; the fleet screen (Tab) is in `internal/game/fleet_screen.go`. Starting values, all open to tuning:

| Hull | Size (mass) | Hull / armour | Cargo | Fuel | Supplies | Crew min–max | Burn |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Wren-class frigate | frigate (1) | 600 / 150 | 40 | 30 | 20 | 15–30 | 100 % |
| Mule-class freighter | destroyer (2) | 700 / 100 | 300 | 80 | 60 | 20–40 | 80 % |
| Lancer-class destroyer | destroyer (2) | 1,200 / 300 | 60 | 50 | 40 | 40–80 | 90 % |
| Bastion-class cruiser | cruiser (4) | 2,600 / 600 | 150 | 120 | 100 | 120–220 | 80 % |
| Monolith-class capital | capital (8) | 6,000 / 1,200 | 300 | 250 | 220 | 300–550 | 70 % |

- Player start: Pilgrim (cruiser, priority), Halberd (destroyer), Saltmarsh (freighter, 60 food and the Lattice Forge), Tern (frigate); 20,000 credits, 200 fuel, 150 supplies, 200 crew; parked at Halcyon Station, which has a market.
- **Spreading.** Priority ships get their full need first (or all the same share of it if short); the others share the rest as the same fraction of their need; anything left fills the room up to capacity. Need is the tank and store size for fuel and supplies, and minimum crew for crew (crew can fill up to the maximum). Crew are whole people, rounded with the largest-remainder method so the total stays exact.
- **Consumption** re-spreads the new total, so the even spread always holds. Hyperspace: 1 fuel per day per unit of fleet mass at full burn. Every layer: 0.5 supplies per unit of mass per day (nothing happens at zero yet; M5 ties supplies to combat readiness). A jump costs 2 fuel per unit of mass; jumping in with too little fuel still works and empties the tanks.
- **Valuable cargo** goes to the best-protected ship first (protection = hull + 2 × armour; ties go to the older ship), overflowing to the next; or into a ship the player picks. Selling takes from the least protected ships first. Loads are all-or-nothing.
- **Fleet speed** is the slowest hull's burn times the standard drive, in realspace and hyperspace. Hyperspace mass is the sum of hull masses.
- **Lightning** (M3's strikes) now hits one ship picked at random: 400 hull points for a lone light ship, scaled down by fleet mass as the M3 strike damage is. A ship at 0 hull is destroyed with its whole hold, fuel, supplies and crew; if the last ship goes, the fleet is lost.
- **Formations:** wedge, line, column, box, screen; laid out from each hull's real length and beam with a 60-unit gap, centred on the fleet. The editor swaps ships or moves one by hand (then the formation is "edited" until a preset is chosen). Formations do not yet change cohesion or sensor profile in the campaign.
- **Break-up:** worn down 1–2 pieces, overkill 3–6, detonation 7–10. The sprite's fully opaque pixels are split by nearest of n seed pixels picked spread apart (Voronoi). Each piece keeps share × mode factor (0.9 / 0.7 / 0.3) × share / (share + 0.05) of the hold, so small pieces lose more. Measured on the cruiser sprite: worn down 86 %, overkill 59 %, detonation 21 % of the hold survives. Scuttling (fleet screen, X twice) shows the break-up; salvaging pieces is M8.
- Exit test: `simlab -scenario cargo` and the game's `-scene cargo` self-test: 40 ore bought at Halcyon land in Pilgrim, and scuttling Pilgrim loses exactly that ore.
- Not built yet: enemy manifests and bribes (needs NPC fleets of ships, M6–M7), passengers and berths (M7), over-capacity speed penalty (holds cannot be overfilled so far).
