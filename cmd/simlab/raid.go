package main

import (
	"fmt"
	"os"
	"strings"

	"stellardrift/internal/sim/campaign"
	"stellardrift/internal/sim/content"
)

// raidDays is how long the raid scenario waits for the battle at most.
const raidDays = 10

// raid is M5's end-to-end test: campaign.RaidDemo runs until the battle
// with the Shard raiders is over and its outcome is back in the campaign:
// raiders disabled and boarded (their cargo in the player's holds) and
// raiders escaped. With steps > 0 it instead stops after exactly that many
// steps and prints the hash, to compare with the game's raid self-test.
func raid(set *content.Set, seed uint64, steps int) int {
	w, err := campaign.RaidDemo(set, seed)
	if err != nil {
		fmt.Fprintln(os.Stderr, "simlab:", err)
		return 2
	}
	fmt.Printf("simlab raid: seed %d, the Shard raiders attack the player at Halcyon Station; the player's order: %s\n",
		seed, w.BattleOrder)
	fought := false
	for {
		w.Step()
		if b := w.Battle(); b != nil && !fought {
			fought = true
			fmt.Printf("contact at step %d (day %.2f): an arena %.0f units across\n", w.Steps(), w.Day(), 2*b.Half)
			for _, f := range b.Fleets {
				fmt.Printf("  %-16s team %d, %d ships, arrives at %3.0f s, escapes over the %s edge\n",
					f.Name, f.Team, len(f.Ships), f.ArriveAt, []string{"top", "right", "bottom", "left"}[f.EscapeEdge])
			}
		}
		if steps > 0 {
			if w.Steps() >= uint64(steps) {
				break
			}
			continue
		}
		if (fought && w.Battle() == nil) || w.Day() > raidDays {
			break
		}
	}
	fmt.Println("\ncampaign log:")
	for _, l := range w.Log {
		fmt.Println("  " + l)
	}
	fmt.Println("\nthe player's fleet now:")
	printFleet(w.Player.Fleet)
	fmt.Printf("\nstep %d, state hash %016x\n", w.Steps(), w.Hash())
	if steps > 0 {
		return 0
	}
	last := ""
	if len(w.Log) > 0 {
		last = w.Log[len(w.Log)-1]
	}
	if fought && w.Player.Fleet.Cargo("machinery") == 30 && strings.Contains(last, "captured") && strings.Contains(last, "escaped") {
		fmt.Println("as designed: raiders were disabled and boarded, their cargo is in the player's holds, and others escaped")
		return 0
	}
	fmt.Println("FAILED: expected a battle with captures (Cutlass's 30 machinery aboard) and escapes")
	return 1
}
