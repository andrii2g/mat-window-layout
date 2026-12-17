package main

import (
	"encoding/xml"
	"fmt"
	"slices"
	"strings"
	"testing"
)

type svgRect struct {
	ID     string  `xml:"id,attr"`
	X      float64 `xml:"x,attr"`
	Y      float64 `xml:"y,attr"`
	Width  float64 `xml:"width,attr"`
	Height float64 `xml:"height,attr"`
}

type drawing struct {
	XMLName xml.Name  `xml:"http://www.w3.org/2000/svg svg"`
	Width   string    `xml:"width,attr"`
	Height  string    `xml:"height,attr"`
	ViewBox string    `xml:"viewBox,attr"`
	Rects   []svgRect `xml:"rect"`
	Groups  []struct {
		ID   string   `xml:"id,attr"`
		Text []string `xml:"text"`
		Path struct {
			D string `xml:"d,attr"`
		} `xml:"path"`
	} `xml:"g"`
}

func draw(t *testing.T, mat, opening Size, weight float64) drawing {
	t.Helper()
	layout, err := Calculate(mat, opening, weight)
	if err != nil {
		t.Fatal(err)
	}
	var d drawing
	if err := xml.Unmarshal(renderSVG(layout), &d); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestSVGMeasurements(t *testing.T) {
	for _, tt := range []struct {
		name         string
		mat, opening Size
		weight, x, y float64
	}{
		{"reference", Size{300, 400}, Size{200, 280}, 20, 50, 50},
		{"centred", Size{300, 400}, Size{200, 280}, 0, 50, 60},
		{"landscape", Size{420.5, 297}, Size{319, 200.5}, 12, 50.75, 42.25},
		{"small", Size{50, 60}, Size{45, 55}, 4, 2.5, 0.5},
	} {
		t.Run(tt.name, func(t *testing.T) {
			d := draw(t, tt.mat, tt.opening, tt.weight)
			box := strings.Fields(d.ViewBox)
			if len(box) != 4 || d.Width != box[2]+"mm" || d.Height != box[3]+"mm" {
				t.Errorf("sheet %s × %s disagrees with viewBox %q", d.Width, d.Height, d.ViewBox)
			}
			for _, want := range []svgRect{
				{"mat", 0, 0, tt.mat.Width, tt.mat.Height},
				{"opening", tt.x, tt.y, tt.opening.Width, tt.opening.Height},
			} {
				if !slices.Contains(d.Rects, want) {
					t.Errorf("missing %+v in %+v", want, d.Rects)
				}
			}
		})
	}
}

func TestSVGAnnotations(t *testing.T) {
	d := draw(t, Size{300, 400}, Size{200, 280}, 20)
	var ruler string
	var labels []string
	for _, group := range d.Groups {
		if group.ID == "ruler" {
			ruler = group.Path.D
		} else {
			labels = append(labels, group.Text...)
		}
	}
	for _, value := range []string{"300", "400", "50", "70", "200", "280", "50 + 200 + 50 = 300 mm", "50 + 280 + 70 = 400 mm"} {
		if !slices.Contains(labels, value) {
			t.Errorf("missing measurement %q", value)
		}
	}
	if !strings.HasPrefix(ruler, "M0 0 H100 ") {
		t.Fatal("missing 100 mm ruler baseline")
	}
	for i := 0; i <= 100; i++ {
		if !strings.Contains(ruler, fmt.Sprintf("M%d 0 v-", i)) {
			t.Errorf("missing ruler tick at %d mm", i)
		}
	}
}
