---
tags: [stellar-drift, design, economy]
updated: 2026-12-02
source: https://claude.ai/artifact/QtDrFCxLq5WACA5kZBZYPW
---

# Factions and fleet creation points

Part of [[Stellar Drift 2D]]

Each faction owns one pool of fleet creation points (FCP). Its colonies fill the pool every month, and every fleet the faction fields is bought from it. Hitting a faction's colonies therefore thins its fleets a few months later, and destroying its fleets throws away FCP it has already spent.

## Income

$$
\text{FCP}_{month} = \sum_{colonies} \left( b \cdot size + \sum_{buildings} bonus \right) \cdot stability \cdot (1 - shortage)
$$

- Military buildings (patrol HQ, military base, shipyards) add most of the bonus; shortages of supplies, metals or crew cut income.
- The pool has a cap (for example 6 months of income); income above the cap goes into colony defences instead of being lost.

## Spending

- A fleet request has a purpose (patrol, trade convoy, escort, raid, invasion, colonisation, VIP transport), a target size and a doctrine (the faction's preferred hull mix).
- Cost = sum of hull FCP costs + officers. A hull can only be bought if one of the faction's colonies can build it (see [[Colonies]]); the fleet spawns at that colony after a build delay.
- A fleet that returns home and disbands refunds part of its surviving value (default 60 percent). Destroyed hulls refund nothing.

## Faction AI loop

1. **Weekly:** score needs (patrol coverage per colony, active threats, trade routes, war goals, people to transport).
2. Buy the highest-scoring requests the pool can afford, keeping a reserve for emergencies.
3. **Daily:** existing fleets follow their orders with the shared route planner.

Start with fixed priority lists; move to utility scoring once the economy is stable in the headless runner.

## What the player sees

Intel screens show an estimate of each faction's pool and income, sharper with better intel. The player's own colonies produce FCP too, spent on automatic patrols and defence fleets.
