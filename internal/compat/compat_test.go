package compat

import (
	"strings"
	"testing"

	"aquarium-plan/internal/stock"
)

func species(name string, cm float64, tem Temperament) Species {
	return Species{Planned: stock.Planned{Name: name, AdultCm: cm, Count: 3, MinGroup: 3}, Temperament: tem}
}

func TestParseTemperament(t *testing.T) {
	for kw, want := range map[string]Temperament{
		"peaceful": Peaceful, "semi": Semi, "aggressive": Aggressive,
	} {
		got, err := ParseTemperament(kw)
		if err != nil || got != want {
			t.Errorf("ParseTemperament(%q) = %v, %v", kw, got, err)
		}
	}
	for _, bad := range []string{"", "calm", "ANGRY", "unknown"} {
		if _, err := ParseTemperament(bad); err == nil {
			t.Errorf("ParseTemperament(%q) expected error", bad)
		}
	}
	if Peaceful.String() != "peaceful" || Aggressive.String() != "aggressive" {
		t.Error("temperament String round trip broken")
	}
}

func TestAggressiveConflict(t *testing.T) {
	c, err := NewChecker(nil)
	if err != nil {
		t.Fatal(err)
	}
	warns, err := c.Check([]Species{
		species("tiger-barb", 12, Aggressive),
		species("neon-tetra", 3.5, Peaceful),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(warns) != 2 { // temperament conflict + size ratio warning
		t.Fatalf("got %d warnings, want 2: %+v", len(warns), warns)
	}
	var hasTemper, hasSize bool
	for _, w := range warns {
		if w.A != "neon-tetra" || w.B != "tiger-barb" {
			t.Errorf("warning pair = %s/%s, want neon-tetra/tiger-barb", w.A, w.B)
		}
		if strings.Contains(w.Message, "size ratio") {
			hasSize = true
		}
		if w.Message == "aggressive mixed with non-aggressive" {
			hasTemper = true
		}
	}
	if !hasTemper || !hasSize {
		t.Errorf("missing warning kinds: temper=%v size=%v (%+v)", hasTemper, hasSize, warns)
	}
}

func TestExplicitRuleOverrides(t *testing.T) {
	c, err := NewChecker([]Rule{{A: "betta", B: "neon-tetra", Compatible: true}})
	if err != nil {
		t.Fatal(err)
	}
	// betta is semi here, no size conflict: expect no warnings.
	warns, err := c.Check([]Species{
		species("betta", 6, Semi),
		species("neon-tetra", 3.5, Peaceful),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(warns) != 0 {
		t.Errorf("expected no warnings, got %+v", warns)
	}

	c2, _ := NewChecker([]Rule{{A: "betta", B: "neon-tetra", Compatible: false, Note: "fin nipper"}})
	warns2, err := c2.Check([]Species{
		species("betta", 6, Semi),
		species("neon-tetra", 3.5, Peaceful),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(warns2) != 1 || warns2[0].Message != "explicitly incompatible: fin nipper" {
		t.Errorf("explicit rule not applied: %+v", warns2)
	}
}

func TestNewCheckerRejectsBadRules(t *testing.T) {
	if _, err := NewChecker([]Rule{{A: "", B: "x"}}); err == nil {
		t.Error("empty rule name expected error")
	}
	if _, err := NewChecker([]Rule{{A: "x", B: "x"}}); err == nil {
		t.Error("self pair expected error")
	}
	if _, err := NewChecker([]Rule{
		{A: "a", B: "b"},
		{A: "b", B: "a"}, // same pair reversed
	}); err == nil {
		t.Error("duplicate pair expected error")
	}
}

func TestCheckPeacefulCommunityClean(t *testing.T) {
	c, _ := NewChecker(nil)
	warns, err := c.Check([]Species{
		species("neon-tetra", 3.5, Peaceful),
		species("corydoras", 6, Peaceful),
		species("honey-gourami", 5, Peaceful),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(warns) != 0 {
		t.Errorf("peaceful community should have no warnings, got %+v", warns)
	}
}
