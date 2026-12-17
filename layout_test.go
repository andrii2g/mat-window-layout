package main

import (
	"math"
	"testing"
)

func TestCalculate(t *testing.T) {
	for _, tt := range []struct {
		name              string
		mat, opening      Size
		weight            float64
		side, top, bottom float64
	}{
		{"reference", Size{300, 400}, Size{200, 280}, 20, 50, 50, 70},
		{"centred", Size{300, 400}, Size{200, 280}, 0, 50, 60, 60},
		{"odd weighting", Size{300, 400}, Size{200, 280}, 21, 50, 49.5, 70.5},
		{"fractional landscape", Size{420.5, 297}, Size{319, 200.5}, 12, 50.75, 42.25, 54.25},
		{"narrow top border", Size{300, 400}, Size{200, 280}, 119.5, 50, 0.25, 119.75},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Calculate(tt.mat, tt.opening, tt.weight)
			if err != nil {
				t.Fatal(err)
			}
			want := Layout{
				Mat: tt.mat, Opening: tt.opening, Weight: tt.weight,
				Left: tt.side, Right: tt.side, Top: tt.top, Bottom: tt.bottom,
			}
			if got != want {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}

func TestCalculateRejectsInvalidInputs(t *testing.T) {
	mat, opening := Size{300, 400}, Size{200, 280}
	for _, tt := range []struct {
		name         string
		mat, opening Size
		weight       float64
	}{
		{"zero mat width", Size{0, 400}, opening, 0},
		{"negative mat height", Size{300, -400}, opening, 0},
		{"infinite mat width", Size{math.Inf(1), 400}, opening, 0},
		{"NaN mat height", Size{300, math.NaN()}, opening, 0},
		{"negative opening width", mat, Size{-1, 280}, 0},
		{"zero opening height", mat, Size{200, 0}, 0},
		{"NaN opening width", mat, Size{math.NaN(), 280}, 0},
		{"infinite opening height", mat, Size{200, math.Inf(1)}, 0},
		{"equal width", mat, Size{300, 280}, 0},
		{"equal height", mat, Size{200, 400}, 0},
		{"too wide", mat, Size{301, 280}, 0},
		{"too tall", mat, Size{200, 401}, 0},
		{"negative weight", mat, opening, -1},
		{"NaN weight", mat, opening, math.NaN()},
		{"infinite weight", mat, opening, math.Inf(1)},
		{"zero top border", mat, opening, 120},
		{"zero top with decimal rounding", Size{300, 400.1}, Size{200, 378.2}, 21.9},
		{"negative top border", mat, opening, 121},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Calculate(tt.mat, tt.opening, tt.weight); err == nil {
				t.Error("expected invalid layout to be rejected")
			}
		})
	}
}
