package main

import (
	"errors"
	"math"
)

// Size describes a rectangle in millimetres.
type Size struct {
	Width, Height float64
}

// Layout gives the distances from the mat edges to the opening in millimetres.
type Layout struct {
	Mat, Opening             Size
	Weight                   float64
	Left, Right, Top, Bottom float64
}

// Calculate centres the opening horizontally. Weight is the difference
// between the bottom and top borders, so the opening moves up by half of it.
func Calculate(mat, opening Size, weight float64) (Layout, error) {
	validSize := func(s Size) bool {
		return s.Width > 0 && s.Height > 0 && !math.IsInf(s.Width, 0) && !math.IsInf(s.Height, 0)
	}
	if !validSize(mat) {
		return Layout{}, errors.New("mat width and height must be finite and positive")
	}
	if !validSize(opening) {
		return Layout{}, errors.New("opening width and height must be finite and positive")
	}
	if opening.Width >= mat.Width || opening.Height >= mat.Height {
		return Layout{}, errors.New("opening must be narrower and shorter than the mat")
	}
	if math.IsNaN(weight) || math.IsInf(weight, 0) || weight < 0 {
		return Layout{}, errors.New("bottom weighting must be finite and non-negative")
	}

	side := (mat.Width - opening.Width) / 2
	top := (mat.Height - opening.Height - weight) / 2
	// Subtracting decimal lengths can leave a tiny positive remainder for
	// a zero border. Allow for one floating-point step at the mat height.
	if top <= mat.Height-math.Nextafter(mat.Height, 0) {
		return Layout{}, errors.New("bottom weighting must leave a positive top border")
	}
	if side <= 0 {
		return Layout{}, errors.New("mat must leave positive side borders")
	}
	return Layout{
		Mat: mat, Opening: opening, Weight: weight,
		Left: side, Right: side, Top: top, Bottom: top + weight,
	}, nil
}
