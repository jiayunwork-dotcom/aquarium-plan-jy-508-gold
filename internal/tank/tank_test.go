package tank

import "testing"

func TestVolumeLiters(t *testing.T) {
	tk, err := NewTank(60, 30, 40)
	if err != nil {
		t.Fatal(err)
	}
	if v := tk.VolumeLiters(); v != 72 {
		t.Errorf("VolumeLiters = %g, want 72", v)
	}
}

func TestNewTankRejectsBadDimensions(t *testing.T) {
	bad := [][3]float64{{0, 30, 40}, {60, -1, 40}, {60, 30, 0}, {501, 30, 40}, {60, 600, 40}}
	for _, d := range bad {
		if _, err := NewTank(d[0], d[1], d[2]); err == nil {
			t.Errorf("NewTank(%v) expected error", d)
		}
	}
}

func TestUsableLiters(t *testing.T) {
	tk, _ := NewTank(60, 30, 40) // 72 L full
	u, err := tk.UsableLiters(10)
	if err != nil {
		t.Fatal(err)
	}
	if u != 54 { // 60*30*30/1000
		t.Errorf("UsableLiters = %g, want 54", u)
	}
	if _, err := tk.UsableLiters(-1); err == nil {
		t.Error("negative headroom expected error")
	}
	if _, err := tk.UsableLiters(40); err == nil {
		t.Error("headroom equal to height expected error")
	}
}

func TestFilterFlowRounding(t *testing.T) {
	tk, _ := NewTank(60, 30, 40) // 72 L -> 288 L/h -> 290
	if f := tk.FilterFlowLPH(); f != 290 {
		t.Errorf("FilterFlowLPH = %d, want 290", f)
	}
	tk2, _ := NewTank(50, 25, 25) // 31.25 L -> 125 -> 130
	if f := tk2.FilterFlowLPH(); f != 130 {
		t.Errorf("FilterFlowLPH = %d, want 130", f)
	}
}

func TestHeaterWatts(t *testing.T) {
	big, _ := NewTank(100, 40, 50) // 200 L -> 100 W
	if w := big.HeaterWatts(); w != 100 {
		t.Errorf("HeaterWatts = %d, want 100", w)
	}
	small, _ := NewTank(30, 20, 20) // 12 L -> 6 -> min 25
	if w := small.HeaterWatts(); w != 25 {
		t.Errorf("HeaterWatts = %d, want 25 (minimum)", w)
	}
	mid, _ := NewTank(60, 30, 40) // 72 L -> 36 -> 40
	if w := mid.HeaterWatts(); w != 40 {
		t.Errorf("HeaterWatts = %d, want 40", w)
	}
}
