package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunMeasurements(t *testing.T) {
	for _, tt := range []struct {
		name string
		args []string
		want []string
	}{
		{
			name: "defaults",
			want: []string{"left 50, right 50, top 50, bottom 70", "50 and 250 mm", "50 and 330 mm"},
		},
		{
			name: "fractional dimensions",
			args: []string{"-mat", "300 X 400.5", "-opening", "199.5×280.5", "-weight", "0.5"},
			want: []string{"left 50.25, right 50.25, top 59.75, bottom 60.25", "50.25 and 249.75 mm", "59.75 and 340.25 mm"},
		},
		{
			name: "small decimal remainder",
			args: []string{"-mat", "300x400.1", "-opening", "200x378.2", "-weight", "21.8"},
			want: []string{"top 0.05, bottom 21.85", "0.05 and 378.25 mm"},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var out, diag strings.Builder
			path := filepath.Join(t.TempDir(), "drawing.svg")
			if code := run(append(tt.args, "-out", path), &out, &diag); code != 0 {
				t.Fatalf("exit %d: %s", code, diag.String())
			}
			if data, err := os.ReadFile(path); err != nil || !strings.Contains(string(data), "<svg") {
				t.Fatalf("missing SVG drawing: %v", err)
			}
			for _, expected := range tt.want {
				if !strings.Contains(out.String(), expected) {
					t.Errorf("missing %q in %q", expected, out.String())
				}
			}
		})
	}
}

func TestRunInvalidArguments(t *testing.T) {
	path := filepath.Join(t.TempDir(), "previous.svg")
	if err := os.WriteFile(path, []byte("previous drawing"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"-mat", "300"}, {"-mat", "300x"}, {"-opening", "200x280x3"},
		{"-weight", "twenty"}, {"-weight", "120"}, {"-mat", "NaNx400"},
		{"-unknown"}, {"extra"}, {"-out", ""},
	} {
		var out, diag strings.Builder
		args = append([]string{"-out", path}, args...)
		if code := run(args, &out, &diag); code != 2 || out.Len() != 0 || diag.Len() == 0 {
			t.Errorf("%q: exit %d, stdout %q, stderr %q", args, code, out.String(), diag.String())
		}
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "previous drawing" {
		t.Errorf("invalid input changed the previous drawing: %q, %v", data, err)
	}
}

func TestRunWriteFailure(t *testing.T) {
	var out, diag strings.Builder
	if code := run([]string{"-out", t.TempDir()}, &out, &diag); code != 1 || out.Len() != 0 || !strings.Contains(diag.String(), "cannot save drawing") {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out.String(), diag.String())
	}
}

func TestRunHelp(t *testing.T) {
	var out, diag strings.Builder
	if code := run([]string{"-h"}, &out, &diag); code != 0 || !strings.Contains(diag.String(), "-weight") {
		t.Errorf("help: exit %d, stderr %q", code, diag.String())
	}
}
