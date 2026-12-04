// Package day2
package day2

import (
	"aoc/utils"
	"fmt"
)

// Part1 roygbv roygbv roygbv
// Part1 roobv
func Part1() {
	line := utils.ReadLines("day2/input.txt")[0]
	fmt.Println("Instructions: ", line)
	colorToVal := map[rune]int{
		'r': 1,
		'o': 2,
		'y': 3,
		'g': 4,
		'b': 5,
		'v': 6,
	}
	curVal := 1
	totalDistance := 0
	for _, char := range line {
		if colorToVal[char] > curVal {
			totalDistance += colorToVal[char] - curVal
		} else {
			totalDistance += (colorToVal[char] + 6) - curVal
		}
		curVal = colorToVal[char]
	}
	fmt.Println(totalDistance)
}

func Part2() {
	line := utils.ReadLines("day2/input.txt")[0]
	// rrrrvvvvbbbbggggyyyyoooo
	hist := make(map[rune]int)
	for _, char := range line {
		hist[char]++
	}
	totalDistance := 0
	for char, value := range hist {
		if char == 'r' {
			totalDistance += (value) * 6
		} else {
			totalDistance += (value - 1) * 6
		}

	}
	for char, count := range hist {
		fmt.Printf("%c: %d\n", char, count)
	}
	totalDistance += 5 + 4 + 5 + 5

	fmt.Println("Total Distance: ", totalDistance)

}
