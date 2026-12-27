package transport // должен совпадать с пакетом в input.go

import (
	"math"
	"testing"
)

func almostEqual(a, b, epsilon float64) bool {
	return math.Abs(a-b) <= epsilon
}

func TestNormalize(t *testing.T) {
	const eps = 1e-9
	invSqrt2 := 1 / math.Sqrt2

	tests := []struct {
		name           string
		dx, dy         float64
		wantDX, wantDY float64
	}{
		{
			name:   "zero vector",
			dx:     0,
			dy:     0,
			wantDX: 0,
			wantDY: 0,
		},
		{
			name:   "sub-unit vector (0.5, 0) unchanged",
			dx:     0.5,
			dy:     0,
			wantDX: 0.5,
			wantDY: 0,
		},
		{
			name:   "unit vector along X",
			dx:     1,
			dy:     0,
			wantDX: 1,
			wantDY: 0,
		},
		{
			name:   "diagonal vector (1, 1) clamped to unit length",
			dx:     1,
			dy:     1,
			wantDX: invSqrt2,
			wantDY: invSqrt2,
		},
		{
			name:   "large vector (1000, 0) clamped to unit length",
			dx:     1000,
			dy:     0,
			wantDX: 1,
			wantDY: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotDX, gotDY := normalize(tt.dx, tt.dy)

			if !almostEqual(gotDX, tt.wantDX, eps) || !almostEqual(gotDY, tt.wantDY, eps) {
				t.Errorf("normalize(%v, %v) = (%v, %v); want (%v, %v)",
					tt.dx, tt.dy, gotDX, gotDY, tt.wantDX, tt.wantDY)
			}
		})
	}
}
