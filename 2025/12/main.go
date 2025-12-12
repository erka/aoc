package main

import (
	"bytes"
	"cmp"
	_ "embed"
	"fmt"
	"image"
	"log/slog"
	"slices"
	"strconv"
	"strings"

	"github.com/erka/aoc/pkg/iox"
	_ "github.com/erka/aoc/pkg/xslog"
)

//go:embed input.txt
var input []byte

/*
* part 1:
* part 2:
 */
func main() {
	slog.Info("part1", slog.String("value", solvePart1(input)))
	slog.Info("part2", slog.String("value", solvePart2(input)))
}

// solve
func solvePart1(input []byte) string {
	elements := bytes.Split(input, []byte{'\n', '\n'})

	shapes := buildShapes(elements[:len(elements)-1])
	regions := buildRegions(elements[len(elements)-1])
	valid := 0
	for _, region := range regions {
		if region.fit(shapes) {
			valid += 1
		}
	}
	return strconv.Itoa(valid)
}

// solve
func solvePart2(input []byte) string {
	for line := range iox.Lines(input) {
		slog.Debug(line)
	}
	return strconv.Itoa(0)
}

func buildShapes(inputs [][]byte) map[index]shape {
	shapes := map[index]shape{}
	for _, in := range inputs {
		input := bytes.Split(in, []byte{'\n'})
		sh := shape{}
		sh.id = index(input[0][0] - '0')

		for y, line := range input[1:] {
			for x, c := range line {
				if c == '#' {
					sh.dots = append(sh.dots, image.Pt(x, y))
				}
			}
		}
		shapes[sh.id] = sh
	}
	return shapes
}

func buildRegions(input []byte) []region {
	regions := []region{}
	for line := range iox.Lines(input) {
		var w, h int
		v := map[index]int{}

		_, _ = fmt.Sscanf(line, "%dx%d: ", &w, &h)
		sh := strings.Split(line, ": ")[1]
		for i, s := range strings.Fields(sh) {
			n, _ := strconv.Atoi(s)
			if n > 0 {
				v[index(i)] = n
			}
		}

		regions = append(regions, region{
			w:          w,
			h:          h,
			shapesList: v,
		})
	}
	return regions
}

type index int

type shape struct {
	id   index
	dots []image.Point
}

type region struct {
	w, h       int
	shapesList map[index]int
}

func (r region) fit(shapes map[index]shape) bool {
	area := r.w * r.h
	for i, p := range r.shapesList {
		area -= p * len(shapes[i].dots)
	}
	if area < 0 {
		return false
	}

	placements := precomputePlacements(r, shapes)
	var order []index
	for id, n := range r.shapesList {
		for range n {
			order = append(order, id)
		}
	}

	slices.SortFunc(order, func(a, b index) int {
		return cmp.Compare(len(placements[b]), len(placements[a]))
	})

	occ := newMask(r.w * r.h)

	var dfs func(int) bool
	dfs = func(i int) bool {
		if i == len(order) {
			return true
		}

		id := order[i]

		for _, pl := range placements[id] {
			if !occ.overlaps(pl.mask) {
				old := occ.clone()
				occ.or(pl.mask)

				if dfs(i + 1) {
					return true
				}

				occ = old
			}
		}

		return false
	}

	return dfs(0)
}

// -----------------------------------------------------------------------------
// Multiword bitmask
// -----------------------------------------------------------------------------

type bitmask []uint64

func newMask(cells int) bitmask {
	words := (cells + 63) / 64
	return make([]uint64, words)
}

func (m bitmask) clone() bitmask {
	out := make([]uint64, len(m))
	copy(out, m)
	return out
}

func (m bitmask) or(other bitmask) {
	for i := range m {
		m[i] |= other[i]
	}
}

func (m bitmask) overlaps(other bitmask) bool {
	for i := range m {
		if m[i]&other[i] != 0 {
			return true
		}
	}
	return false
}

// -----------------------------------------------------------------------------
// Generate orientations
// -----------------------------------------------------------------------------

func allOrientations(s shape) [][]image.Point {
	var result [][]image.Point
	seen := make(map[string]bool)

	transforms := []func(image.Point) image.Point{
		func(p image.Point) image.Point { return p },                    // identity
		func(p image.Point) image.Point { return image.Pt(-p.Y, p.X) },  // rotate 90
		func(p image.Point) image.Point { return image.Pt(-p.X, -p.Y) }, // rotate 180
		func(p image.Point) image.Point { return image.Pt(p.Y, -p.X) },  // rotate 270
	}

	flips := []func(image.Point) image.Point{
		func(p image.Point) image.Point { return p },                   // no flip
		func(p image.Point) image.Point { return image.Pt(-p.X, p.Y) }, // horizontal flip
	}

	for _, rot := range transforms {
		for _, flip := range flips {
			oriented := make([]image.Point, len(s.dots))
			for i, p := range s.dots {
				oriented[i] = flip(rot(p))
			}

			// normalize origin
			minX, minY := oriented[0].X, oriented[0].Y
			for _, p := range oriented {
				minX = min(p.X, minX)
				minY = min(p.Y, minY)
			}
			for i := range oriented {
				oriented[i].X -= minX
				oriented[i].Y -= minY
			}

			// avoid duplicates
			key := encodePoints(oriented)
			if !seen[key] {
				seen[key] = true
				result = append(result, oriented)
			}
		}
	}

	return result
}

func encodePoints(pts []image.Point) string {
	// stable key
	slices.SortFunc(pts, func(a, b image.Point) int {
		if a.X == b.X {
			return cmp.Compare(a.Y, b.Y)
		}
		return cmp.Compare(a.X, b.X)
	})
	out := ""
	for _, p := range pts {
		out += p.String()
	}
	return out
}

// -----------------------------------------------------------------------------
// Precompute placements
// -----------------------------------------------------------------------------

type Placement struct {
	mask bitmask
}

func precomputePlacements(r region, shapes map[index]shape) map[index][]Placement {
	placements := make(map[index][]Placement)
	cellCount := r.w * r.h

	for id := range r.shapesList {
		s := shapes[id]
		orients := allOrientations(s)

		var list []Placement

		for _, orient := range orients {
			// find max extents
			maxX, maxY := 0, 0
			for _, p := range orient {
				if p.X > maxX {
					maxX = p.X
				}
				if p.Y > maxY {
					maxY = p.Y
				}
			}

			for oy := 0; oy+maxY < r.h; oy++ {
				for ox := 0; ox+maxX < r.w; ox++ {

					mask := newMask(cellCount)
					for _, p := range orient {
						x := ox + p.X
						y := oy + p.Y
						idx := y*r.w + x
						mask[idx/64] |= 1 << (idx % 64)
					}

					list = append(list, Placement{mask})
				}
			}
		}

		placements[id] = list
	}

	return placements
}
