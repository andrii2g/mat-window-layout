package main

import (
	"bytes"
	"fmt"
)

// Use the mat's upper-left corner as (0, 0). Matching the physical sheet
// dimensions to the viewBox keeps one SVG unit equal to one millimetre.
func renderSVG(l Layout) []byte {
	const margin = 10
	width, height := mm(l.Mat.Width+2*margin), mm(l.Mat.Height+2*margin)
	var b bytes.Buffer
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%smm" height="%smm" viewBox="-%d -%d %s %s">
  <title>Mat window layout</title>
  <desc>All dimensions in millimetres. Left %s, right %s, top %s, bottom %s.</desc>
  <rect id="paper" x="-%d" y="-%d" width="%s" height="%s" fill="white"/>
  <rect id="mat" x="0" y="0" width="%s" height="%s" fill="#f2f0e9" stroke="#283638" stroke-width="0.5"/>
  <rect id="opening" x="%s" y="%s" width="%s" height="%s" fill="white" stroke="#00766c" stroke-width="0.6"/>
</svg>
`, width, height, margin, margin, width, height,
		mm(l.Left), mm(l.Right), mm(l.Top), mm(l.Bottom),
		margin, margin, width, height, mm(l.Mat.Width), mm(l.Mat.Height),
		mm(l.Left), mm(l.Top), mm(l.Opening.Width), mm(l.Opening.Height))
	return b.Bytes()
}
