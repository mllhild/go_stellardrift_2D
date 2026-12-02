package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"time"

	"stellardrift/internal/sim/combat"
	"stellardrift/internal/sim/content"
	"stellardrift/internal/sim/core"
)

// battle is M5's performance test: n versus n warships under AI command,
// run several times. It reports the time per tick against the 60 fps
// budget (16.7 ms per frame for everything) and checks every run ends in
// the same state.
func battle(set *content.Set, seed uint64, n, ticks, runs int) int {
	fmt.Printf("simlab battle: seed %d, %d vs %d, up to %d ticks (%.0f battle seconds) per run\n",
		seed, n, n, ticks, float64(ticks)/core.CombatTicksPerSecond)
	var first uint64
	same := true
	for r := range runs {
		b, err := combat.Melee(set, seed, n)
		if err != nil {
			fmt.Fprintln(os.Stderr, "simlab:", err)
			return 2
		}
		var before runtime.MemStats
		runtime.ReadMemStats(&before)
		start := time.Now()
		slowest, maxShots := time.Duration(0), 0
		steps := 0
		for steps < ticks && !b.Done() {
			t0 := time.Now()
			b.Step()
			slowest = max(slowest, time.Since(t0))
			maxShots = max(maxShots, len(b.Proj))
			steps++
		}
		elapsed := time.Since(start)
		var after runtime.MemStats
		runtime.ReadMemStats(&after)
		h := b.Hash()
		if r == 0 {
			first = h
		} else if h != first {
			same = false
		}
		winner := "draw"
		if w, ok := b.Winner(); ok {
			winner = []string{"Blue", "Red"}[w]
		}
		fmt.Printf("run %d: %d ticks (%.0f s), %.3f ms/tick average, %.3f ms slowest, %.2f allocs/tick, up to %d shots; ",
			r+1, steps, b.Seconds(), float64(elapsed.Microseconds())/1000/float64(steps),
			float64(slowest.Microseconds())/1000, float64(after.Mallocs-before.Mallocs)/float64(steps), maxShots)
		fmt.Printf("Blue %d left, %d destroyed, %d escaped; Red %d left, %d destroyed, %d escaped; winner %s; hash %016x\n",
			b.Count(combat.TeamPlayer, combat.Active), b.Count(combat.TeamPlayer, combat.Destroyed), b.Count(combat.TeamPlayer, combat.Escaped),
			b.Count(combat.TeamEnemy, combat.Active), b.Count(combat.TeamEnemy, combat.Destroyed), b.Count(combat.TeamEnemy, combat.Escaped),
			winner, h)
	}
	if !same {
		fmt.Println("NOT DETERMINISTIC: runs ended in different states")
		return 1
	}
	fmt.Println("deterministic: every run ended in the same state")
	return 0
}

// writeMemProfile writes the allocation profile (every allocation since
// the program started, sampled) for go tool pprof.
func writeMemProfile(path string) {
	f, err := os.Create(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "simlab:", err)
		return
	}
	defer f.Close()
	if err := pprof.Lookup("allocs").WriteTo(f, 0); err != nil {
		fmt.Fprintln(os.Stderr, "simlab:", err)
	}
}
