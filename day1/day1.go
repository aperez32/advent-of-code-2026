// day1
package day1

import (
	"aoc/utils"
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
)

func Part1() {
	lines := utils.ReadLines("day1/input.txt")
	hist := make(map[int]int)
	for i := range len(lines) {
		val, err := strconv.Atoi(lines[i])
		if err != nil {
			panic(err)
		}
		hist[val]++
	}
	keys := slices.Collect(maps.Keys(hist)) // Go 1.23+

	slices.SortFunc(keys, func(a int, b int) int {
		return cmp.Compare(hist[b], hist[a])
	})
	n := 3
	topN := keys[:min(n, len(keys))]

	out := 1
	for i := range len(topN) {
		out *= topN[i]
	}

	fmt.Println("Top Keys: ", topN)
	fmt.Println("Result: ", out)
}

func Part2() {
	lines := utils.ReadLines("day1/input.txt")
	hist := make(map[int]int)
	for i := range len(lines) {
		val, err := strconv.Atoi(lines[i])
		if err != nil {
			panic(err)
		}
		hist[val]++
	}
	keys := slices.Collect(maps.Keys(hist)) // Go 1.23+

	slices.SortFunc(keys, func(a int, b int) int {
		return cmp.Compare(hist[a], hist[b])
	})
	n := 3
	topN := keys[:min(n, len(keys))]

	out := 1
	for i := range len(topN) {
		out *= topN[i]
	}

	fmt.Println("Least Common Keys: ", topN)
	fmt.Println("Result: ", out)
}
