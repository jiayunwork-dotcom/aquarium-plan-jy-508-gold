// Package stock computes stocking capacity and schooling requirements.
package stock

import (
	"fmt"
	"sort"

	"aquarium-plan/internal/tank"
)

// LitersPerAdultCm is the capacity rule: liters needed per adult centimeter
// of fish.
const LitersPerAdultCm = 2.0

// Planned is one species line of a stocking plan.
type Planned struct {
	Name     string
	AdultCm  float64
	Count    int
	MinGroup int
}

// Validate checks one planned species line.
func (p Planned) Validate() error {
	if p.Name == "" {
		return fmt.Errorf("species name must not be empty")
	}
	if p.AdultCm <= 0 {
		return fmt.Errorf("species %q: adult size must be positive, got %g", p.Name, p.AdultCm)
	}
	if p.Count < 1 {
		return fmt.Errorf("species %q: count must be at least 1, got %d", p.Name, p.Count)
	}
	if p.MinGroup < 1 {
		return fmt.Errorf("species %q: min group must be at least 1, got %d", p.Name, p.MinGroup)
	}
	return nil
}

// LitersPerFish is the water volume a single adult of the species needs.
func (p Planned) LitersPerFish() float64 { return p.AdultCm * LitersPerAdultCm }

// Report summarizes a stocking plan against a tank.
type Report struct {
	TotalFish  int
	UsedLiters float64
	FreeLiters float64
	Notes      []string
}

// MaxCount returns how many fish of one species fit in usableLiters on their
// own.
func MaxCount(usableLiters float64, p Planned) (int, error) {
	if err := p.Validate(); err != nil {
		return 0, err
	}
	if usableLiters <= 0 {
		return 0, fmt.Errorf("usable liters must be positive, got %g", usableLiters)
	}
	n := int(usableLiters / (p.LitersPerFish() + 1))
	if n < 0 {
		n = 0
	}
	return n, nil
}

// Evaluate checks a full plan against usableLiters: school violations become
// notes, overstocking is an error.
func Evaluate(usableLiters float64, plan []Planned) (Report, error) {
	rep := Report{FreeLiters: usableLiters}
	if usableLiters <= 0 {
		return rep, fmt.Errorf("usable liters must be positive, got %g", usableLiters)
	}
	seen := map[string]bool{}
	names := make([]string, 0, len(plan))
	for _, p := range plan {
		if err := p.Validate(); err != nil {
			return rep, err
		}
		if seen[p.Name] {
			return rep, fmt.Errorf("duplicate species %q", p.Name)
		}
		seen[p.Name] = true
		names = append(names, p.Name)
	}
	sort.Strings(names)

	for _, p := range plan {
		rep.TotalFish += p.Count
		rep.UsedLiters += float64(p.Count) * p.LitersPerFish()
		if p.Count < p.MinGroup {
			rep.Notes = append(rep.Notes, fmt.Sprintf(
				"%s: keep at least %d together (planned %d)", p.Name, p.MinGroup, p.Count))
		}
	}
	rep.FreeLiters = usableLiters - rep.UsedLiters
	if rep.UsedLiters > usableLiters {
		return rep, fmt.Errorf("overstocked: plan needs %.1f L but only %.1f L usable",
			rep.UsedLiters, usableLiters)
	}
	return rep, nil
}

// TankUsable computes usable liters for a tank with the standard 10 cm
// headroom.
func TankUsable(t *tank.Tank) (float64, error) {
	return t.UsableLiters(10)
}
