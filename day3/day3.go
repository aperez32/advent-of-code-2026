// Package day3
package day3

import (
	"aoc/utils"
	"fmt"
)

func FindSquares(iInit int, jInit int, lines []string) int {
	if jInit == len(lines[0])-1 || iInit == len(lines)-1 {
		return 0
	}
	totalSquares := 0
	for j := 1; j < (len(lines[0]) - jInit); j++ {
		if lines[iInit][jInit+j] != byte('#') {
			continue
		} else if iInit+j >= len(lines) { //edge
			continue
		} else if lines[iInit+j][jInit] == byte('#') && lines[iInit+j][jInit+j] == byte('#') {
			totalSquares += 1
		}
	}
	return totalSquares
}

func Part1() {
	lines := utils.ReadLines("day3/input.txt")
	totalSquares := 0

	for i := range lines { // row
		for j := range lines[0] { //col
			if lines[i][j] != byte('#') {
				continue
			} else {
				fmt.Println("row, col: ", i, " ", j)
				totalSquares += FindSquares(i, j, lines)
			}
		}
	}
	fmt.Println(totalSquares)

}

func FindSquaresRotated(iInit int, jInit int, lines []string) int {
	if jInit == len(lines[0])-1 || iInit == len(lines)-1 {
		return 0
	}
	totalSquares := 0
	//example find second one 2 cols out, 1 row down
	//other should be 1 col back, 2 rows down
	//third should be 1 col forward, 3 rows down
	for i := 0; i < (len(lines) - iInit); i++ { // rows
		for j := 1; j < (len(lines[0]) - jInit); j++ { // cols
			if lines[iInit+i][jInit+j] != byte('#') {
				continue
			} else if jInit-i < 0 || iInit+j+i >= len(lines) { //check bounding (left bound columns in scope, lower bound sum in scope)
				continue
			} else if lines[iInit+j][jInit-i] == byte('#') && lines[iInit+i+j][jInit+j-i] == byte('#') {
				totalSquares += 1
			}
		}
	}

	return totalSquares
}

func Part2() {
	lines := utils.ReadLines("day3/input.txt")
	totalSquares := 0

	for i := range lines { // row
		for j := range lines[0] { //col
			if lines[i][j] != byte('#') {
				continue
			} else {
				totalSquares += FindSquaresRotated(i, j, lines)
			}
		}
	}
	fmt.Println(totalSquares)

}
