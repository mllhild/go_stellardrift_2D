package main

import (
	"errors"
	"fmt"
	"image/png"
	"math/rand/v2"
	"os"
	"strings"

	"stellardrift/internal/sim/breakup"
	"stellardrift/internal/sim/campaign"
	"stellardrift/internal/sim/content"
	"stellardrift/internal/sim/fleet"
)

// cargo is M4's exit test: cargo bought at Halcyon Station lands in a
// named ship and is lost together with that ship. It also shows how the
// ship's sprite would break apart, and what each way of dying leaves.
func cargo(set *content.Set, seed uint64) int {
	w, err := campaign.New(set, seed, false)
	if err != nil {
		fmt.Fprintln(os.Stderr, "simlab:", err)
		return 2
	}
	fl := w.Player.Fleet
	fmt.Printf("simlab cargo: seed %d, %s parked at Halcyon Station, %.0f credits\n\n", seed, fl.Name, w.Player.Credits)
	printFleet(fl)

	placed, err := w.Buy("ore", 40, 0)
	if err != nil {
		fmt.Fprintln(os.Stderr, "simlab: buy ore:", err)
		return 1
	}
	fmt.Println("\n" + w.Log[len(w.Log)-1])
	tern := shipByName(fl, "Tern")
	if _, err := w.Buy("luxuries", 10, tern); err != nil {
		fmt.Fprintln(os.Stderr, "simlab: buy luxuries:", err)
		return 1
	}
	fmt.Println(w.Log[len(w.Log)-1])
	_, err = w.Buy("machinery", 100, tern) // Tern holds 40, minus the luxuries
	fmt.Printf("Buying 100 machinery into Tern: %v (ErrNoSpace: %v)\n\n", err, errors.Is(err, fleet.ErrNoSpace))
	printFleet(fl)

	target := placed[0].Ship
	ship, _ := fl.Ships.Get(target)
	hull := ship.Hull
	if _, err := w.Scuttle(target); err != nil {
		fmt.Fprintln(os.Stderr, "simlab: scuttle:", err)
		return 1
	}
	fmt.Println("\n" + w.Log[len(w.Log)-1] + "\n")
	printFleet(fl)

	printBreakup(hull, seed)

	if fl.Cargo("ore") == 0 && fl.Cargo("luxuries") == 10 && fl.Cargo("food") == 60 {
		fmt.Println("\nas designed: the ore was in one named ship and went with it; the other holds are untouched")
		return 0
	}
	fmt.Printf("\nFAILED: after the loss the fleet still has %d ore (want 0), %d luxuries (want 10), %d food (want 60)\n",
		fl.Cargo("ore"), fl.Cargo("luxuries"), fl.Cargo("food"))
	return 1
}

func shipByName(f *fleet.Fleet, name string) fleet.ShipID {
	for id, s := range f.Ships.All() {
		if s.Name == name {
			return id
		}
	}
	return 0
}

// printFleet lists every ship with its essentials and hold.
func printFleet(f *fleet.Fleet) {
	fmt.Printf("%-10s %-24s %6s %8s %9s %7s %7s  %s\n", "ship", "hull", "prio", "fuel", "supplies", "crew", "cargo", "hold")
	for _, s := range f.Ships.All() {
		prio := ""
		if s.Priority {
			prio = "yes"
		}
		var hold []string
		for _, st := range s.Hold.Goods {
			hold = append(hold, fmt.Sprintf("%d %s", st.Qty, st.Commodity.Name))
		}
		for _, it := range s.Hold.Items {
			hold = append(hold, it.Name)
		}
		fmt.Printf("%-10s %-24s %6s %3.0f/%-4.0f %4.0f/%-4.0f %3d/%-3d %3d/%-3d  %s\n",
			s.Name, s.Hull.Name, prio, s.Fuel, s.Hull.Fuel, s.Supplies, s.Hull.Supplies,
			s.Crew, s.Hull.Crew.Min, s.Hold.Used(), s.Hull.Cargo, strings.Join(hold, ", "))
	}
	fmt.Printf("fleet: mass %.0f, burn %.0f%%, fuel %.0f/%.0f, crew %.0f (needs %.0f), cargo %d/%d\n",
		f.Mass(), 100*f.Burn(), f.Total(content.KindFuel), f.Capacity(content.KindFuel),
		f.Total(content.KindCrew), f.Need(content.KindCrew), f.CargoSpace()-f.FreeSpace(), f.CargoSpace())
}

// printBreakup cuts the hull's sprite as each way of dying would. The
// sprite key is relative to game_content, and graphics/ in the repository
// is the source that syncassets mirrors there, so it is read from there.
func printBreakup(hull *content.Hull, seed uint64) {
	file, err := os.Open(hull.Sprite)
	if err != nil {
		fmt.Printf("(break-up skipped: %v)\n", err)
		return
	}
	defer file.Close()
	img, err := png.Decode(file)
	if err != nil {
		fmt.Printf("(break-up skipped: %v)\n", err)
		return
	}
	mask := breakup.MaskFromImage(img, 255)
	dice := rand.New(rand.NewPCG(seed, 7))
	fmt.Printf("\nHow the %s's sprite (%d × %d px) breaks apart:\n", hull.Name, mask.W, mask.H)
	for _, m := range []breakup.Mode{breakup.WornDown, breakup.Overkill, breakup.Detonation} {
		r := breakup.Cut(mask, breakup.PieceCount(m, dice), dice)
		kept := breakup.Salvage(&r, m)
		var areas []string
		for _, p := range r.Pieces {
			areas = append(areas, fmt.Sprintf("%d", p.Area))
		}
		fmt.Printf("  %-15s %2d pieces (px: %s), hold still salvageable: %.0f%%\n",
			m, len(r.Pieces), strings.Join(areas, " "), 100*kept)
	}
}
