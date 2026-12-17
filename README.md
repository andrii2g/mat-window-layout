# mat-window-layout

Calculate where to cut one rectangular window in a picture mat. The tool
centres the opening horizontally, prints the cut positions in millimetres,
and saves a dimensioned SVG with a 100 mm ruler.

## Quick start

Build with Go 1.22 or later. The executable uses only the Go standard library
and runs offline.

```powershell
go build -o mat-window-layout.exe .
.\mat-window-layout.exe
```

The default example writes `layout.svg` in the current directory. It places a
200 × 280 mm opening in a 300 × 400 mm mat with 20 mm of bottom weighting.

```text
Mat             300 x 400 mm
Opening         200 x 280 mm
Borders (mm)    left 50, right 50, top 50, bottom 70
Cuts from left  50 and 250 mm
Cuts from top   50 and 330 mm
Drawing         layout.svg
```

Measure both vertical cut lines from the **left edge** and both horizontal
cut lines from the **top edge**. The teal rectangle marks the opening.

![Default mat drawing with 50 mm sides and top, a 70 mm bottom and a 100 mm ruler](examples/layout.svg)

## Custom dimensions

```powershell
.\mat-window-layout.exe -mat 420.5x297 -opening 319x200.5 -weight 12 -out landscape.svg
```

| Flag | Default | Meaning |
| --- | --- | --- |
| `-mat` | `300x400` | Outside width × height in mm |
| `-opening` | `200x280` | Finished window width × height in mm |
| `-weight` | `20` | Bottom border minus top border in mm |
| `-out` | `layout.svg` | Output path. A successful run replaces this file. |

Use a decimal point for fractions. Each dimension must be positive and
finite. The opening must be narrower and shorter than the mat. Weighting
must be nonnegative and smaller than the spare height so every border
stays positive. Use `-h` to see the options.

## How weighting moves the opening

With `-weight 0`, the example splits the 120 mm of spare height evenly.
Moving the opening **10 mm up** takes 10 mm from the top and adds 10 mm
to the bottom. The difference becomes 20 mm while the opening stays
200 × 280 mm.

```text
left = right = (mat width − opening width) / 2
top          = (mat height − opening height − weight) / 2
bottom       = top + weight
```

## Printing at actual size

Open the [original SVG](examples/layout.svg) and print at **100%** with
page fitting disabled. Allow room for annotations. The default drawing
occupies 364 × 528 mm including margins. Measure the distance between
the 0 and 100 marks on the printed ruler before using the drawing as a
template. If it differs from 100 mm, use the labelled cut positions.

## Verify or regenerate the example

```sh
go test ./...
go vet ./...
go run . -out examples/layout.svg
```
