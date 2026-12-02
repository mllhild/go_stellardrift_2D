---
tags: [stellar-drift, engineering]
updated: 2026-12-02
source: https://claude.ai/artifact/QtDrFCxLq5WACA5kZBZYPW
---

# Data, content and saves

Part of [[Stellar Drift 2D]]

Game content is data, not code: hulls, weapons, items, buildings, commodities, factions and site templates are JSON files loaded into Go structs at startup, and a save stores only the state that cannot be recomputed from seed and time.

- **Definitions.** One JSON file per category in `game_content/data`, each entry with a string ID. Example:

```go
type HullDef struct {
    ID          string   `json:"id"`
    Name        string   `json:"name"`
    Size        HullSize `json:"size"`
    CargoCap    int      `json:"cargo"`
    FuelCap     int      `json:"fuel"`
    Berths      int      `json:"berths"`
    FCPCost     int      `json:"fcp"`
    TechTags    []string `json:"tech"`
    MaxBurn     float32  `json:"burn"`
}
```

- **Validation.** After loading, every cross-reference (a building's required item, a hull's tech tags) is checked, and all problems are reported together with `errors.Join`, so one run lists every broken entry.
- **Sector generation.** A seed plus the content set produces the sector. The same seed always produces the same sector.
- **Saves.** Versioned, gzip-compressed JSON of the simulation stores (ships, fleets, characters, colonies, sites, factions, RNG states). Hyperspace currents, storms and orbits are not saved; they are recomputed from seed and time. Each version bump comes with a migration function.
- **Modding later.** Extra content folders loaded after the base set override entries by ID.

## Implementation status (M4)

- `internal/sim/content` loads `hulls.json`, `commodities.json`, `items.json`, `markets.json` and `fleets.json` from `game_content/data` (each a JSON array of entries with an `id`).
- Decoding uses `json.Decoder` with `DisallowUnknownFields`, so a misspelt field is an error. Enums (hull size, commodity kind, item kind, formation) are words in the files, read through `UnmarshalText`. Decoding errors carry file, line and column, and still unwrap to `encoding/json`'s own error types.
- Validation checks every value and every cross-reference (hull and commodity IDs, blueprint hulls, ships named in fleet cargo, holds not overfilled, start fuel within the tanks, exactly one commodity each of kind fuel, supplies and crew). All problems are returned together through `errors.Join`; each is a `*content.Problem` and matches `content.ErrInvalid` with `errors.Is`.
- Definitions live in a generic `Table[T]` that iterates in ID order, so map order never reaches the simulation.
- Not yet: saves, sector generation from content, mod folders overriding entries.
