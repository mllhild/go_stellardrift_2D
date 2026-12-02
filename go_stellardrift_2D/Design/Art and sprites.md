---
tags: [stellar-drift, design, art]
updated: 2026-12-02
source: https://claude.ai/artifact/QtDrFCxLq5WACA5kZBZYPW
---

# Art and sprites

Part of [[Stellar Drift 2D]]

You make the art and add it to the project later; the code is built around its scale from day one: 1 world unit = 1 pixel at 1x combat zoom, frigates about 100 px long, capitals about 500 px, and stations assembled from several capital-sized modules.

| Hull size | Sprite length |
| --- | --- |
| Strikecraft (fighter, bomber) | about 29 px (from placeholder art) |
| Corvette | about 78 px (from placeholder art) |
| Frigate | about 100 px |
| Destroyer | about 180 px |
| Cruiser | about 300 px |
| Capital | about 500 px |
| Dreadnaught | about 954 px (from placeholder art) |
| Station module | about 500 px each; a station is several modules |

- **Format.** Top-down PNG with transparency, plus a normal map PNG of the same size for every sprite.
- **Nose up.** Sprites face the top of the screen. Angle 0 in the maths points right, so a sprite's rotation is the ship's heading minus 90°. One helper in `internal/view` does this conversion, so no other code has to care.
- **Lighting from the scene.** Light falls from the direction of the nearest star or station relative to the fleet. Sprites should therefore come without baked-in shading; a custom sprite shader (Kaiju supports custom GLSL with live reload) shades each ship from that direction. Every sprite comes with a normal map, so the shading follows the hull's shape. The shader falls back to a simple gradient only for placeholder shapes or a sprite whose normal map is missing.
- **Break-up pieces are generated.** When a ship is destroyed, the game picks 1 to 10 pieces from the destruction table, scatters that many points over the sprite and splits it into convex cells around them. Each cell is drawn as a small mesh that samples the original sprite, and flies off with the ship's velocity, a push away from the blast and a random spin. A piece's share of the cargo uses its opaque pixels (from the sprite's alpha, computed once per hull at load), so empty corners carry nothing.
- **Stations.** A station definition lists its modules, each with an offset and rotation from the station centre. Each module has its own hull, armour and weapons and can be destroyed separately; the station falls when its core module does.
- **Hull data next to the art.** Each hull's JSON gives its collision shape, weapon mount points (turrets are separate sprites that rotate on the mounts) and engine glow points, all in sprite pixels.
- **Zoom.** At 1x a capital spans about a quarter of a 1920 px wide screen, so battles are mostly viewed zoomed out, and at far zoom ships switch to simple icons. The campaign map uses icons only.
- **Until the art arrives.** Milestones M0 to M5 use generated placeholder shapes at the correct lengths, so collision, camera and arena sizes are already tuned to the final scale.
