// Command simlab runs the simulation without graphics. It proves the
// simulation is deterministic (the same seed always ends in the same state)
// and runs headless experiments.
//
//	go run ./cmd/simlab                                  # M1 sandbox: 2 runs of 10,000 ticks
//	go run ./cmd/simlab -scenario system                 # M2 Tessaly with NPC patrols
//	go run ./cmd/simlab -scenario flyby                  # M2 slingshot check
//	go run ./cmd/simlab -scenario hyper                  # M3 hyperspace with traders
//	go run ./cmd/simlab -scenario campaign               # M3 both layers, player travelling
//	go run ./cmd/simlab -scenario storm                  # M3 small vs large fleet in a storm
//	go run ./cmd/simlab -scenario fieldbench             # M3 field grid timing (2 ms budget)
//	go run ./cmd/simlab -scenario cargo                  # M4 cargo lands in a named ship and is lost with it
//	go run ./cmd/simlab -scenario battle                 # M5 30 vs 30, time per tick, determinism
//	go run ./cmd/simlab -scenario battle -memprofile mem.out && go tool pprof -sample_index=alloc_space -top mem.out
//	go run ./cmd/simlab -scenario raid                   # M5 escape, disable and boarding, end to end
//	go run ./cmd/simlab -scenario hyper -cpuprofile cpu.out && go tool pprof -top cpu.out
//
// Later milestones add balancing reports (economy, factions, salvage).
package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"slices"
	"time"

	"stellardrift/internal/sim/campaign"
	"stellardrift/internal/sim/content"
	"stellardrift/internal/sim/core"
	"stellardrift/internal/sim/hyper"
	"stellardrift/internal/sim/realspace"
	"stellardrift/internal/sim/world"
)

// sim is anything simlab can run: every simulation world satisfies it.
type sim interface {
	Step()
	Hash() uint64
}

func main() { os.Exit(run()) } // os.Exit skips defers, so the work happens in run

func run() int {
	scenario := flag.String("scenario", "sandbox", "sandbox, system, flyby, hyper, campaign, storm, fieldbench, cargo, battle or raid")
	side := flag.Int("side", 30, "battle: ships per side")
	dataDir := flag.String("data", "game_content/data", "content folder (campaign and cargo)")
	seed := flag.Uint64("seed", 20261202, "world seed")
	ticks := flag.Int("ticks", 10_000, "ticks per run")
	ships := flag.Int("ships", 24, "sandbox: number of drifter ships")
	rate := flag.Int("rate", core.CombatTicksPerSecond, "sandbox: ticks per simulated second")
	runs := flag.Int("runs", 2, "how many times to run the same seed")
	cpuProfile := flag.String("cpuprofile", "", "write a CPU profile to this file (read it with go tool pprof)")
	memProfile := flag.String("memprofile", "", "write an allocation profile to this file at the end")
	flag.Parse()
	if *memProfile != "" {
		defer writeMemProfile(*memProfile)
	}

	if *ticks < 0 || *ships < 0 || *rate <= 0 || *runs < 1 {
		fmt.Fprintln(os.Stderr, "simlab: ticks and ships must be >= 0, rate and runs >= 1")
		return 2
	}
	if *cpuProfile != "" {
		f, err := os.Create(*cpuProfile)
		if err != nil {
			fmt.Fprintln(os.Stderr, "simlab:", err)
			return 2
		}
		defer f.Close()
		if err := pprof.StartCPUProfile(f); err != nil {
			fmt.Fprintln(os.Stderr, "simlab:", err)
			return 2
		}
		defer pprof.StopCPUProfile()
	}

	campaignDays := float64(*ticks) / core.CampaignTicksPerDay
	switch *scenario {
	case "sandbox":
		fmt.Printf("simlab sandbox: seed %d, %d drifters + player, %d ticks/s, %d ticks per run\n",
			*seed, *ships, *rate, *ticks)
		return repeat(*runs, *ticks, func() (sim, func() string) {
			w, player := world.NewSandbox(*seed, *rate, *ships)
			s := &sandbox{w: w, player: player}
			return s, func() string {
				p, _ := w.Ships.Get(player)
				return fmt.Sprintf("player at (%.0f, %.0f)", p.Body.Position.X(), p.Body.Position.Y())
			}
		})
	case "system":
		fmt.Printf("simlab system: seed %d, Tessaly, %d ticks per run (%.0f game days)\n", *seed, *ticks, campaignDays)
		return repeat(*runs, *ticks, func() (sim, func() string) {
			w, _ := realspace.NewTessaly(*seed)
			return w, func() string { return fmt.Sprintf("day %.1f", w.Day()) }
		})
	case "flyby":
		return flyby(*seed)
	case "hyper":
		fmt.Printf("simlab hyper: seed %d, %d systems, %d traders, %d ticks per run (%.0f game days)\n",
			*seed, hyper.SectorSystems, len(hyper.TraderMasses), *ticks, campaignDays)
		return repeat(*runs, *ticks, func() (sim, func() string) {
			w := hyper.New(*seed)
			w.AddTraders()
			return w, func() string { return describeTraders(w) }
		})
	case "campaign":
		fmt.Printf("simlab campaign: seed %d, player in hyperspace travelling to Tessaly, %d ticks per run (%.0f game days)\n",
			*seed, *ticks, campaignDays)
		set, err := content.Load(os.DirFS(*dataDir))
		if err != nil {
			fmt.Fprintln(os.Stderr, "simlab:", err)
			return 2
		}
		if _, err := campaign.TravelDemo(set, *seed); err != nil {
			fmt.Fprintln(os.Stderr, "simlab:", err)
			return 2
		}
		return repeat(*runs, *ticks, func() (sim, func() string) {
			w, _ := campaign.TravelDemo(set, *seed) // checked just above
			return w, func() string {
				return fmt.Sprintf("player %s, fuel %.1f", w.Player.Layer, w.Fuel())
			}
		})
	case "storm":
		return storm(*seed)
	case "fieldbench":
		return fieldbench(*seed)
	case "battle":
		set, err := content.Load(os.DirFS(*dataDir))
		if err != nil {
			fmt.Fprintln(os.Stderr, "simlab:", err)
			return 2
		}
		return battle(set, *seed, *side, *ticks, *runs)
	case "raid":
		set, err := content.Load(os.DirFS(*dataDir))
		if err != nil {
			fmt.Fprintln(os.Stderr, "simlab:", err)
			return 2
		}
		steps := 0 // until the battle is over
		flag.Visit(func(f *flag.Flag) {
			if f.Name == "ticks" {
				steps = *ticks // a fixed number of steps, for comparing hashes
			}
		})
		return raid(set, *seed, steps)
	case "cargo":
		set, err := content.Load(os.DirFS(*dataDir))
		if err != nil {
			fmt.Fprintln(os.Stderr, "simlab:", err)
			return 2
		}
		return cargo(set, *seed)
	default:
		fmt.Fprintf(os.Stderr, "simlab: unknown scenario %q\n", *scenario)
		return 2
	}
}

// sandbox adapts the M1 world: its player follows the scripted route.
type sandbox struct {
	w      *world.World
	player world.ShipID
}

func (s *sandbox) Step() {
	s.w.SetControls(s.player, world.DemoRoute(s.w.Clock.Seconds()))
	s.w.Step()
}

func (s *sandbox) Hash() uint64 { return s.w.Hash() }

// repeat builds and runs a fresh simulation `runs` times and checks that
// every run ends with the same hash. build returns the simulation and a
// function describing its end state.
func repeat(runs, ticks int, build func() (sim, func() string)) int {
	var first uint64
	same := true
	for i := 1; i <= runs; i++ {
		s, describe := build()
		start := time.Now()
		for range ticks {
			s.Step()
		}
		wall := time.Since(start)
		h := s.Hash()
		fmt.Printf("run %d: %d ticks in %s (%.0f ticks/s), %s, hash %016x\n",
			i, ticks, wall.Round(time.Microsecond), float64(ticks)/max(wall.Seconds(), 1e-9), describe(), h)
		if i == 1 {
			first = h
		} else if h != first {
			same = false
		}
	}
	if runs > 1 {
		if !same {
			fmt.Println("NOT deterministic: runs ended in different states")
			return 1
		}
		fmt.Println("deterministic: every run ended in the same state")
	}
	return 0
}

func describeTraders(w *hyper.World) string {
	var dmg float64
	for _, f := range w.Fleets.All() {
		dmg += f.Nav.Damage
	}
	return fmt.Sprintf("day %.1f, traders' storm damage %.1f", w.Day(), dmg)
}

// flyby coasts past the gas giant Vesper twice: once with Vesper moving on
// its orbit, once with it frozen in place. Only the moving planet should
// change the fleet's speed.
func flyby(seed uint64) int {
	fmt.Println("simlab flyby: fleet coasting past the trailing side of Vesper")
	gain := map[bool]float64{}
	for _, frozen := range []bool{false, true} {
		w, player, vesper := realspace.FlybyDemo(seed, frozen)
		probe := realspace.NewFlybyProbe(player, vesper)
		for range 6 * core.CampaignTicksPerDay {
			w.Step()
			probe.Observe(w)
		}
		label := "moving Vesper"
		if frozen {
			label = "still Vesper "
		}
		if !probe.Done {
			fmt.Printf("%s: never left the well (closest %.0f)\n", label, probe.Closest)
			return 1
		}
		gain[frozen] = probe.Exit/probe.Entry - 1
		fmt.Printf("%s: entered at %.0f, left at %.0f units/day (%+.1f%%), closest approach %.0f\n",
			label, probe.Entry, probe.Exit, 100*gain[frozen], probe.Closest)
	}
	if gain[false] >= 0.15 && gain[true] < 0.03 && gain[true] > -0.03 {
		fmt.Println("slingshot works: only the moving planet changed the speed")
		return 0
	}
	fmt.Println("slingshot check FAILED")
	return 1
}

// storm sends fleets of several masses through the same storm.
func storm(seed uint64) int {
	masses := []float64{1, 4, 16, 40}
	reports, s, err := hyper.StormCrossing(seed, masses)
	if err != nil {
		fmt.Fprintln(os.Stderr, "simlab:", err)
		return 1
	}
	fmt.Printf("simlab storm: fleets crossing a storm (radius %.0f, intensity %.2f) side by side\n", s.Radius, s.Intensity)
	fmt.Println("mass  current-coupling  roughness  max-off-course  min-cohesion  strike-damage  days")
	for _, r := range reports {
		fmt.Printf("%4.0f  %16.2f  %9.0f  %14.0f  %12.2f  %13.1f  %4.2f\n",
			r.Mass, r.Kappa, r.Roughness, r.MaxDeviation, r.MinCohesion, r.Damage, r.Days)
	}
	small, large := reports[0], reports[len(reports)-1]
	if large.Roughness < 0.5*small.Roughness && large.MinCohesion > small.MinCohesion {
		fmt.Println("as designed: the large fleet is shaken less and stays in formation")
		return 0
	}
	fmt.Println("storm check FAILED")
	return 1
}

// fieldbench times the field grid update with one worker and with all
// cores. M3's budget is 2 ms per update.
func fieldbench(seed uint64) int {
	const budget = 2 * time.Millisecond
	const rounds = 200
	field := hyper.NewField(seed)
	cores := runtime.GOMAXPROCS(0)
	fmt.Printf("simlab fieldbench: %d×%d grid, %d updates each, %d CPU cores\n", hyper.GridSize, hyper.GridSize, rounds, cores)
	var best time.Duration
	for _, workers := range []int{1, cores} {
		g := hyper.NewGrid(field, workers)
		times := make([]time.Duration, rounds)
		for i := range rounds {
			start := time.Now()
			g.Update(float64(i) * 0.1)
			times[i] = time.Since(start)
		}
		g.Close()
		slices.Sort(times)
		median := times[rounds/2]
		fmt.Printf("%2d worker(s): median %s, slowest %s\n", workers, median.Round(time.Microsecond), times[rounds-1].Round(time.Microsecond))
		best = median
	}
	if best <= budget {
		fmt.Printf("within the %s budget\n", budget)
		return 0
	}
	fmt.Printf("OVER the %s budget on this machine\n", budget)
	return 1
}
