package stock

import (
	"strings"
	"testing"
)

var neon = Planned{Name: "neon-tetra", AdultCm: 3.5, Count: 6, MinGroup: 6}

func TestLitersPerFish(t *testing.T) {
	if l := neon.LitersPerFish(); l != 7 {
		t.Errorf("LitersPerFish = %g, want 7", l)
	}
}

func TestMaxCount(t *testing.T) {
	n, err := MaxCount(54, neon) // 54 / 7 = 7.7 -> 7
	if err != nil {
		t.Fatal(err)
	}
	if n != 7 {
		t.Errorf("MaxCount = %d, want 7", n)
	}
	tight := Planned{Name: "angel", AdultCm: 15, Count: 1, MinGroup: 1} // 30 L each
	n, err = MaxCount(29, tight)
	if err != nil || n != 0 {
		t.Errorf("MaxCount(29L, angel) = %d, %v; want 0", n, err)
	}
	if _, err := MaxCount(-1, neon); err == nil {
		t.Error("negative liters expected error")
	}
	if _, err := MaxCount(50, Planned{Name: "x", AdultCm: 0, Count: 1, MinGroup: 1}); err == nil {
		t.Error("invalid species expected error")
	}
}

func TestEvaluateSchoolingNote(t *testing.T) {
	rep, err := Evaluate(100, []Planned{
		{Name: "neon-tetra", AdultCm: 3.5, Count: 3, MinGroup: 6},
		{Name: "honey-gourami", AdultCm: 5, Count: 2, MinGroup: 2},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Notes) != 1 || !strings.Contains(rep.Notes[0], "neon-tetra") {
		t.Errorf("expected one schooling note about neon-tetra, got %v", rep.Notes)
	}
	if rep.TotalFish != 5 {
		t.Errorf("TotalFish = %d, want 5", rep.TotalFish)
	}
	wantUsed := float64(3*7 + 2*10)
	if rep.UsedLiters != wantUsed {
		t.Errorf("UsedLiters = %g, want %g", rep.UsedLiters, wantUsed)
	}
}

func TestEvaluateOverstocked(t *testing.T) {
	plan := []Planned{
		{Name: "corydoras", AdultCm: 6, Count: 10, MinGroup: 5}, // 120 L
	}
	_, err := Evaluate(54, plan)
	if err == nil || !strings.Contains(err.Error(), "overstocked") {
		t.Errorf("expected overstocked error, got %v", err)
	}
}

func TestEvaluateRejectsBadPlans(t *testing.T) {
	if _, err := Evaluate(54, nil); err != nil {
		t.Errorf("empty plan should be fine, got %v", err)
	}
	if _, err := Evaluate(54, []Planned{{Name: "", AdultCm: 3, Count: 1, MinGroup: 1}}); err == nil {
		t.Error("empty name expected error")
	}
	if _, err := Evaluate(54, []Planned{
		{Name: "a", AdultCm: 3, Count: 1, MinGroup: 1},
		{Name: "a", AdultCm: 3, Count: 1, MinGroup: 1},
	}); err == nil {
		t.Error("duplicate species expected error")
	}
	if _, err := Evaluate(0, nil); err == nil {
		t.Error("zero liters expected error")
	}
}
