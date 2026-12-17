package main

import (
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("mat-window-layout", flag.ContinueOnError)
	flags.SetOutput(stderr)
	matText := flags.String("mat", "300x400", "mat `WIDTHxHEIGHT` in mm")
	openingText := flags.String("opening", "200x280", "opening `WIDTHxHEIGHT` in mm")
	weight := flags.Float64("weight", 20, "bottom border minus top border in mm")
	out := flags.String("out", "layout.svg", "write the drawing to `FILE`")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintf(stderr, "unexpected argument %q\n", flags.Arg(0))
		return 2
	}
	if *out == "" {
		fmt.Fprintln(stderr, "-out requires a file name")
		return 2
	}

	mat, err := parseSize(*matText)
	if err != nil {
		fmt.Fprintln(stderr, "-mat", err)
		return 2
	}
	opening, err := parseSize(*openingText)
	if err != nil {
		fmt.Fprintln(stderr, "-opening", err)
		return 2
	}
	layout, err := Calculate(mat, opening, *weight)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if err := os.WriteFile(*out, renderSVG(layout), 0o644); err != nil {
		fmt.Fprintln(stderr, "cannot save drawing:", err)
		return 1
	}

	fmt.Fprintf(stdout, "Mat             %s x %s mm\n", mm(mat.Width), mm(mat.Height))
	fmt.Fprintf(stdout, "Opening         %s x %s mm\n", mm(opening.Width), mm(opening.Height))
	fmt.Fprintf(stdout, "Borders (mm)    left %s, right %s, top %s, bottom %s\n",
		mm(layout.Left), mm(layout.Right), mm(layout.Top), mm(layout.Bottom))
	fmt.Fprintf(stdout, "Cuts from left  %s and %s mm\n", mm(layout.Left), mm(layout.Left+opening.Width))
	fmt.Fprintf(stdout, "Cuts from top   %s and %s mm\n", mm(layout.Top), mm(layout.Top+opening.Height))
	fmt.Fprintln(stdout, "Drawing        ", *out)
	return 0
}

func parseSize(text string) (Size, error) {
	normalized := strings.NewReplacer("X", "x", "×", "x").Replace(text)
	width, height, ok := strings.Cut(normalized, "x")
	w, errW := strconv.ParseFloat(strings.TrimSpace(width), 64)
	h, errH := strconv.ParseFloat(strings.TrimSpace(height), 64)
	if !ok || errW != nil || errH != nil {
		return Size{}, fmt.Errorf("expects WIDTHxHEIGHT in mm, got %q", text)
	}
	return Size{Width: w, Height: h}, nil
}

// Round away subtraction noise in workshop dimensions. Leave very small
// values intact so a positive border never prints as zero.
func mm(v float64) string {
	if rounded := math.Round(v * 1e9); rounded != 0 && !math.IsInf(rounded, 0) {
		v = rounded / 1e9
	}
	return strconv.FormatFloat(v, 'g', 14, 64)
}
