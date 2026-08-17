// Package compat checks species compatibility by temperament and adult size.
package compat

import (
	"fmt"
	"sort"

	"aquarium-plan/internal/stock"
)

// Temperament classifies behavior.
type Temperament int

// Temperament levels.
const (
	Peaceful Temperament = iota
	Semi
	Aggressive
)

// String renders the temperament keyword used in plan files.
func (t Temperament) String() string {
	switch t {
	case Peaceful:
		return "peaceful"
	case Semi:
		return "semi"
	case Aggressive:
		return "aggressive"
	}
	return "unknown"
}

// ParseTemperament converts a plan-file keyword.
func ParseTemperament(s string) (Temperament, error) {
	switch s {
	case "peaceful":
		return Peaceful, nil
	case "semi":
		return Semi, nil
	case "aggressive":
		return Aggressive, nil
	}
	return Peaceful, fmt.Errorf("unknown temperament %q (want peaceful, semi or aggressive)", s)
}

// Species pairs temperament with a planned group.
type Species struct {
	Planned     stock.Planned
	Temperament Temperament
}

// SizeRatioThreshold flags predator/prey risk between two tank mates.
const SizeRatioThreshold = 3.0

// Rule is an explicit per-species-pair override. Pairs are order
// insensitive.
type Rule struct {
	A, B       string
	Compatible bool
	Note       string
}

// Checker holds explicit pair rules.
type Checker struct {
	rules map[string]Rule
}

// NewChecker indexes rules; duplicate pairs (in either order) are rejected.
func NewChecker(rules []Rule) (*Checker, error) {
	c := &Checker{rules: map[string]Rule{}}
	for i, r := range rules {
		if r.A == "" || r.B == "" || r.A == r.B {
			return nil, fmt.Errorf("rule %d: needs two different species names", i+1)
		}
		key := pairKey(r.A, r.B)
		if _, dup := c.rules[key]; dup {
			return nil, fmt.Errorf("rule %d: duplicate pair %s/%s", i+1, r.A, r.B)
		}
		c.rules[key] = r
	}
	return c, nil
}

func pairKey(a, b string) string {
	if a > b {
		a, b = b, a
	}
	return a + "\x00" + b
}

// Warning is one compatibility concern for a pair of species.
type Warning struct {
	A, B, Message string
}

// Check examines every pair of species in the plan: explicit rules win,
// otherwise temperament defaults apply, and large size ratios always warn.
func (c *Checker) Check(plan []Species) ([]Warning, error) {
	if c == nil {
		return nil, fmt.Errorf("nil checker")
	}
	for i, s := range plan {
		if err := s.Planned.Validate(); err != nil {
			return nil, fmt.Errorf("species %d: %w", i+1, err)
		}
		if _, err := ParseTemperament(s.Temperament.String()); err != nil {
			return nil, fmt.Errorf("species %d: %w", i+1, err)
		}
	}
	var out []Warning
	add := func(a, b, msg string) {
		if a > b {
			a, b = b, a
		}
		out = append(out, Warning{A: a, B: b, Message: msg})
	}
	for i := 0; i < len(plan); i++ {
		for j := i + 1; j < len(plan); j++ {
			a, b := plan[i], plan[j]
			if a.Planned.Name == b.Planned.Name {
				continue
			}
			if rule, ok := c.rules[pairKey(a.Planned.Name, b.Planned.Name)]; ok {
				if !rule.Compatible {
					add(a.Planned.Name, b.Planned.Name, "explicitly incompatible: "+rule.Note)
				}
				continue
			}
			if a.Temperament == Aggressive && b.Temperament != Aggressive ||
				b.Temperament == Aggressive && a.Temperament != Aggressive {
				add(a.Planned.Name, b.Planned.Name, "aggressive mixed with non-aggressive")
			}
			big, small := a.Planned.AdultCm, b.Planned.AdultCm
			if small > big {
				big, small = small, big
			}
			if small > 0 && big/small >= SizeRatioThreshold {
				add(a.Planned.Name, b.Planned.Name, "adult size ratio >= 3:1, small fish may be eaten")
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].A != out[j].A {
			return out[i].A < out[j].A
		}
		return out[i].B < out[j].B
	})
	return out, nil
}
