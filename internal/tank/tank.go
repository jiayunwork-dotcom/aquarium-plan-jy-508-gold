// Package tank computes aquarium volumes and equipment sizing.
package tank

import (
	"fmt"
	"math"
)

// Tank is a rectangular glass box measured in centimeters.
type Tank struct {
	LengthCm float64
	WidthCm  float64
	HeightCm float64
}

// NewTank validates dimensions: each side must be positive and at most
// 500 cm.
func NewTank(length, width, height float64) (*Tank, error) {
	t := &Tank{LengthCm: length, WidthCm: width, HeightCm: height}
	for name, v := range map[string]float64{"length": length, "width": width, "height": height} {
		if v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, fmt.Errorf("%s must be a positive number, got %v", name, v)
		}
		if v > 500 {
			return nil, fmt.Errorf("%s %g cm is beyond the 500 cm limit", name, v)
		}
	}
	return t, nil
}

// VolumeLiters returns the brim-full volume.
func (t *Tank) VolumeLiters() float64 {
	return t.LengthCm * t.WidthCm * t.HeightCm / 1000
}

// UsableLiters returns the volume below headroomCm of open water surface.
// headroomCm must be smaller than the tank height.
func (t *Tank) UsableLiters(headroomCm float64) (float64, error) {
	if headroomCm < 0 {
		return 0, fmt.Errorf("headroom must not be negative, got %g", headroomCm)
	}
	if headroomCm >= t.HeightCm {
		return 0, fmt.Errorf("headroom %g cm leaves no water (height %g cm)", headroomCm, t.HeightCm)
	}
	return t.LengthCm * t.WidthCm * (t.HeightCm - headroomCm) / 1000, nil
}

// FilterFlowLPH returns the recommended filter turnover in liters per hour:
// four times the volume, rounded up to the nearest 10 L/h.
func (t *Tank) FilterFlowLPH() int {
	flow := 4 * t.VolumeLiters()
	return int(math.Ceil(flow/10) * 10)
}

// HeaterWatts returns a heater rating of half a watt per liter, at least
// 25 W, rounded up to the nearest 5 W.
func (t *Tank) HeaterWatts() int {
	watts := math.Ceil(t.VolumeLiters() / 2)
	if watts < 25 {
		watts = 25
	}
	return int(math.Ceil(watts/5) * 5)
}
