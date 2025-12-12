package main

import (
	"cmp"
	_ "embed"
	"fmt"
	"log/slog"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/erka/aoc/pkg/iox"
	_ "github.com/erka/aoc/pkg/xslog"
	"github.com/samber/lo"
	"gonum.org/v1/gonum/mat"
)

//go:embed input.txt
var input []byte

/*
* part 1: 578
* part 2:
 */
func main() {
	slog.Info("part1", slog.String("value", solvePart1(input)))
	slog.Info("part2", slog.String("value", solvePart2(input)))
}

// solve
func solvePart1(input []byte) string {
	var sum int
	for line := range iox.Lines(input) {
		diagram, buttons, _ := splitToParts(line)
		msteps := math.MaxInt
		for x := range buttons {
			seqn := subsets(buttons[x:])
			for _, values := range seqn {
				c := 0
				for k, b := range values {
					c ^= b
					if c == diagram {
						msteps = min(msteps, k+1)
						break
					}
				}
			}
		}
		sum += msteps
	}

	return strconv.Itoa(sum)
}

// solve
func solvePart2(input []byte) string {
	var sum int
	for line := range iox.Lines(input) {
		_, buttons, joltages := splitToParts(line)
		clicks := math.MaxInt64
		variants := subsets(buttons)
		for _, x := range variants {
			buttons := x

			a := mat.NewDense(len(joltages), len(buttons), nil)
			for c, b := range buttons {
				values := make([]float64, len(joltages))
				for i := range values {
					if (1<<i)&b != 0 {
						a.Set(i, c, 1)
					}
				}
			}
			b := mat.NewDense(len(joltages), 1, lo.Map(joltages, func(item int, _ int) float64 {
				return float64(item)
			}))
			var x mat.Dense
			err := x.Solve(a, b)
			if err != nil {
				continue
			}
			um := 0
			for i := range len(buttons) {
				v := x.At(i, 0)
				if v < 0 {
					um = math.MaxInt64
					break
				}
				v = math.Round(v)
				x.Set(i, 0, v)
				um += int(v)
			}

			var c mat.Dense
			c.Mul(a, &x)
			if mat.Equal(b, &c) {
				clicks = min(clicks, um)
				if um == clicks {
					fmt.Println(mat.Formatted(&x))
				}
			}
		}
		fmt.Println(clicks)
		if clicks == math.MaxInt64 {
			continue
		}
		sum += clicks
	}

	return strconv.Itoa(sum)
}

func subsets(nums []int) [][]int {
	n := len(nums)
	result := [][]int{}

	// There are 2^n subsets
	for i := 1; i < (1 << n); i++ {
		subset := []int{}
		for j := range n {
			if i&(1<<j) != 0 {
				subset = append(subset, nums[j])
			}
		}
		result = append(result, subset)
	}
	slices.SortFunc(result, func(a []int, b []int) int {
		return cmp.Compare(len(b), len(a))
	})
	return result
}

func splitToParts(line string) (diagram int, buttons []int, joltages []int) {
	parts := strings.Fields(line)
	diagramstr := parts[0]
	diagramstr = diagramstr[1 : len(diagramstr)-1]
	for i, c := range diagramstr {
		if c == '#' {
			diagram |= 1 << i
		}
	}
	for _, nextBtn := range parts[1 : len(parts)-1] {
		values := lo.Map(strings.Split(nextBtn[1:len(nextBtn)-1], ","), func(i string, _ int) int {
			n, _ := strconv.Atoi(i)
			return n
		})
		btn := 0
		for _, v := range values {
			btn |= 1 << v
		}
		buttons = append(buttons, btn)
	}

	joltagestr := parts[len(parts)-1]
	joltages = lo.Map(strings.Split(joltagestr[1:len(joltagestr)-1], ","), func(i string, _ int) int {
		n, _ := strconv.Atoi(i)
		return n
	})

	return diagram, buttons, joltages
}
