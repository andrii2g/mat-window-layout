package main

import (
	"bytes"
	"fmt"
)

// Use the mat's upper-left corner as (0, 0). Matching the physical sheet
// dimensions to the viewBox keeps one SVG unit equal to one millimetre.
func renderSVG(l Layout) []byte {
	w, h := l.Mat.Width, l.Mat.Height
	horizontal := fmt.Sprintf("%s + %s + %s = %s mm", mm(l.Left), mm(l.Opening.Width), mm(l.Right), mm(w))
	vertical := fmt.Sprintf("%s + %s + %s = %s mm", mm(l.Top), mm(l.Opening.Height), mm(l.Bottom), mm(h))
	// Reserve a label column and 3.5 mm per character at a 6 mm font size.
	// Keep the 100 mm ruler clear of the totals, even on small mats.
	totalsWidth := 48 + 3.5*float64(max(len(horizontal), len(vertical)))
	width, height := max(w+64, 148+totalsWidth), h+128
	left := (w - width) / 2
	paper := mm(left) + " -60 " + mm(width) + " " + mm(height)
	var b bytes.Buffer
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%smm" height="%smm" viewBox="%s"
     font-family="Arial, Helvetica, sans-serif" font-size="6" fill="#203638">
  <title>Mat window layout</title>
  <desc>All dimensions in millimetres. Left %s, right %s, top %s, bottom %s.</desc>
  <rect id="paper" x="%s" y="-60" width="%s" height="%s" fill="white"/>
`, mm(width), mm(height), paper, mm(l.Left), mm(l.Right), mm(l.Top), mm(l.Bottom),
		mm(left), mm(width), mm(height))

	x, end := mm(left+12), mm(left+width-12)
	fmt.Fprintf(&b, `  <text x="%s" y="-40" font-size="9" font-weight="bold">Mat window layout</text>
  <text x="%s" y="-40" text-anchor="end">Bottom weighting %s mm</text>
  <path d="M%s -31 H%s M%s %s H%s" stroke="#95a5a2" stroke-width="0.4"/>
`, x, end, mm(l.Weight), x, end, x, mm(h+30), end)

	fmt.Fprintf(&b, `  <rect id="mat" x="0" y="0" width="%s" height="%s" fill="#f2f0e9" stroke="#283638" stroke-width="0.5"/>
  <rect id="opening" x="%s" y="%s" width="%s" height="%s" fill="white" stroke="#00766c" stroke-width="0.6"/>
`, mm(w), mm(h),
		mm(l.Left), mm(l.Top), mm(l.Opening.Width), mm(l.Opening.Height))
	legend := mm(l.Opening.Width) + " × " + mm(l.Opening.Height) + " mm"
	if l.Opening.Height >= 32 && l.Opening.Width > float64(len(legend))*5+10 {
		fmt.Fprintf(&b, `  <g transform="translate(%s %s)" text-anchor="middle">
    <text y="-4" fill="#00766c" font-size="5" font-weight="bold" letter-spacing="1">OPENING</text>
    <text y="8" font-size="9">%s</text>
  </g>
`, mm(w/2), mm(l.Top+l.Opening.Height/2), legend)
	}

	// Project the window corners onto the two segmented dimension lines.
	fmt.Fprintf(&b, `  <path d="M%s %s V%s M%s %s V%s M%s %s H%s M%s %s H%s"
        fill="none" stroke="#78908d" stroke-width="0.35" stroke-dasharray="2 1.5"/>
`, mm(l.Left), mm(h-l.Bottom), mm(h), mm(w-l.Right), mm(h-l.Bottom), mm(h),
		mm(w-l.Right), mm(l.Top), mm(w), mm(w-l.Right), mm(h-l.Bottom), mm(w))
	dimension(&b, "translate(0 0)", -1, w)
	dimension(&b, "translate(0 "+mm(h)+") rotate(-90)", -1, h)
	dimension(&b, "translate(0 "+mm(h)+")", 1, l.Left, l.Opening.Width, l.Right)
	dimension(&b, "translate("+mm(w)+" "+mm(h)+") rotate(-90)", 1, l.Bottom, l.Opening.Height, l.Top)

	ruler(&b, x, mm(h+49))
	fmt.Fprintf(&b, `  <g transform="translate(0 %s)">
    <text x="%s" y="0">Left to right</text>
    <text x="%s" y="13">Top to bottom</text>
    <text x="%s" y="0" text-anchor="end">%s</text>
    <text x="%s" y="13" text-anchor="end">%s</text>
  </g>
</svg>
`, mm(h+44), mm(left+width-12-totalsWidth), mm(left+width-12-totalsWidth), end, horizontal, end, vertical)
	return b.Bytes()
}

// Draw a dimension chain in local coordinates, from left to right or, after
// rotation, from bottom to top. Sign selects the outside of the mat.
func dimension(b *bytes.Buffer, transform string, sign int, lengths ...float64) {
	offset, label := sign*12, -16
	if sign > 0 {
		label = 21
	}
	fmt.Fprintf(b, "  <g transform=%q text-anchor=\"middle\">\n", transform)
	tick := func(x float64) {
		fmt.Fprintf(b, `    <path d="M%s %d V%d M%s %d l4 -4" stroke="#485f61" stroke-width="0.45"/>
`, mm(x), sign*2, sign*15, mm(x-2), offset+2)
	}
	var pos float64
	tick(pos)
	for _, length := range lengths {
		value := mm(length)
		// The footer still shows measurements too narrow to label in place.
		if length >= 4*float64(len(value))+3 {
			fmt.Fprintf(b, "    <text x=%q y=\"%d\">%s</text>\n", mm(pos+length/2), label, value)
		}
		pos += length
		tick(pos)
	}
	fmt.Fprintf(b, `    <path d="M0 %d H%s" stroke="#485f61" stroke-width="0.45"/>
  </g>
`, offset, mm(pos))
}

func ruler(b *bytes.Buffer, x, y string) {
	fmt.Fprintf(b, `  <g id="ruler" transform="translate(%s %s)" font-size="5">
    <text y="-10" font-weight="bold">100 mm print check</text>
    <path stroke="#203638" stroke-width="0.32" d="M0 0 H100`, x, y)
	for i := 0; i <= 100; i++ {
		length := 2
		if i%10 == 0 {
			length = 6
		} else if i%5 == 0 {
			length = 4
		}
		fmt.Fprintf(b, " M%d 0 v-%d", i, length)
	}
	fmt.Fprintln(b, `"/>`)
	for i := 0; i <= 100; i += 10 {
		fmt.Fprintf(b, "    <text x=\"%d\" y=\"7\" text-anchor=\"middle\">%d</text>\n", i, i)
	}
	fmt.Fprintln(b, "  </g>")
}
