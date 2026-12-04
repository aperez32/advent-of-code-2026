// Package day4
package day4

import (
	"aoc/utils"
	"fmt"
	"strings"
)

func checkValidInstructionNum(line string, instructionCandidate int) bool {
	uniquePositions := make(map[int]rune)
	for index, rune := range line {
		if rune == '?' {
			continue
		} else if _, ok := uniquePositions[index%instructionCandidate]; ok &&
			uniquePositions[index%instructionCandidate] == rune {
			//key exists and is equal to current rune is ok
			continue
		} else if _, ok := uniquePositions[index%instructionCandidate]; !ok {
			//key doesn't exist, set it equal to current rune
			uniquePositions[index%instructionCandidate] = rune
			continue
		} else {
			// key exists and is NOT equal to current rune
			return false
		}
	}
	return true
}
func test(line string) {
	for j := 1; j <= len(line); j++ {
		if checkValidInstructionNum(line, j) {
			fmt.Println("Success")
		} else {
			fmt.Println("Fail")
		}
	}

}

func Part1() {

	// test("bgyovr")
	lines := utils.ReadLines("day4/input.txt")

	totalInstructions := 0
	for i := range lines {
		for j := 1; j <= len(lines[i]); j++ {
			ok := checkValidInstructionNum(lines[i], j)
			if ok {
				totalInstructions += j
				break
			}
		}
	}
	fmt.Println("Total Instructions: ", totalInstructions)

}

func Part2() {

	// test("bgyovr")
	lines := utils.ReadLines("day4/input.txt")
	line := strings.Join(lines, "")
	fmt.Println(line)
	totalInstructions := 0
	for j := 1; j <= len(line); j++ {
		ok := checkValidInstructionNum(line, j)
		if ok {
			totalInstructions += j
			break
		}
	}
	fmt.Println("Total Instructions: ", totalInstructions)

}
