// Command stellardrift starts the game. Run it from the repository root so it
// finds game_content:
//
//	go run ./cmd/stellardrift
package main

import (
	"kaijuengine.com/bootstrap"
	"kaijuengine.com/engine"
	_ "kaijuengine.com/engine/ui/markup/css/properties" // engine init side effects, as in Kaiju's own main
	_ "kaijuengine.com/engine_entity_data/content_id"   // engine init side effects, as in Kaiju's own main
	"stellardrift/internal/game"
)

// run is the same on every platform. main_darwin.go and main_other.go only
// decide which OS thread it runs on.
func run() {
	opts := game.RegisterFlags() // before LoadLaunchParams, which parses flags
	engine.LoadLaunchParams()
	bootstrap.Main(game.New(opts), nil)
}
