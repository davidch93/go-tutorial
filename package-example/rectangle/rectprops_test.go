package rectangle

import (
	"math"
	"testing"
)

func TestArea(t *testing.T) {
	tests := []struct {
		name     string
		len, wid float64
		want     float64
	}{
		{"rectangle", 6, 7, 42},
		{"square", 3, 3, 9},
		{"zero side", 0, 5, 0},
		{"fractions", 1.5, 2, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Area(tt.len, tt.wid); got != tt.want {
				t.Errorf("Area(%v, %v) = %v, want %v", tt.len, tt.wid, got, tt.want)
			}
		})
	}
}

func TestDiagonal(t *testing.T) {
	tests := []struct {
		name     string
		len, wid float64
		want     float64
	}{
		{"3-4-5 triangle", 3, 4, 5},
		{"unit square", 1, 1, math.Sqrt2},
		{"zero side", 0, 5, 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Diagonal(tt.len, tt.wid); math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("Diagonal(%v, %v) = %v, want %v", tt.len, tt.wid, got, tt.want)
			}
		})
	}
}
