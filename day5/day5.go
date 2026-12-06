// Package day5
package day5

import (
	"aoc/utils"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var Rule1 = regexp.MustCompile(`\[\d\]`)
var Rule2 = regexp.MustCompile(`\[\*\d\]`)
var Rule3 = regexp.MustCompile(`\[oct\]`)
var Rule4 = regexp.MustCompile(`\[\d->\d\]`)
var Rule5 = regexp.MustCompile(`\[bksp\]`)
var Rule6 = regexp.MustCompile(`\[/\d\]`)

func ApplyInstruction(instruction string, curVal int) int {
	curValStr := strconv.Itoa(curVal)
	newVal := 0
	if len(Rule1.FindAllString(instruction, -1)) != 0 { //add digit
		// rule 1 digit
		newVal, _ = strconv.Atoi(curValStr + string(instruction[1]))
	} else if len(Rule2.FindAllString(instruction, -1)) != 0 { //multiplication
		instructionInt, _ := strconv.Atoi(string(instruction[2]))
		newVal = curVal * instructionInt

	} else if len(Rule3.FindAllString(instruction, -1)) != 0 { //oct
		newVal, _ = strconv.Atoi(strconv.FormatInt(int64(curVal), 8))
	} else if len(Rule4.FindAllString(instruction, -1)) != 0 { //change
		result := strings.ReplaceAll(curValStr, string(instruction[1]), string(instruction[4]))
		newVal, _ = strconv.Atoi(result)
	} else if len(Rule5.FindAllString(instruction, -1)) != 0 { //backspace
		if len(curValStr) == 1 {
			newVal = 0
		} else {
			newVal, _ = strconv.Atoi(curValStr[:len(curValStr)-1])
		}
	} else if len(Rule6.FindAllString(instruction, -1)) != 0 {
		instructionInt, _ := strconv.Atoi(string(instruction[2]))
		newVal = curVal / instructionInt
	}

	return newVal
}

func Successors(buttons []string, curVal int) []int {
	successors := make([]int, len(buttons))
	for idx, button := range buttons {
		successors[idx] = ApplyInstruction(button, curVal)
	}
	return successors

}

type State struct {
	Value int
	Depth int
}

func dfs(start State, successor func([]string, int) []int, maxDepth int, buttons []string) []int {
	stack := []State{start}
	seen := []int{}

	for len(stack) > 0 {
		//pop
		n := len(stack) - 1
		s := stack[n]
		stack = stack[:n]
		// conclude and do not append to seen if in seen or max depth exceeded. if max depth is -1 then do not check max depth conditions
		if maxDepth != -1 {
			if s.Value > 9999 || s.Depth > maxDepth {
				continue
			}
		} else {
			if slices.Contains(seen, s.Value) || s.Value > 9999 {
				continue
			}
		}
		seen = append(seen, s.Value)
		for _, nextVal := range successor(buttons, s.Value) {
			stack = append(stack, State{Value: nextVal, Depth: s.Depth + 1})

		}

	}
	slices.Sort(seen)
	return slices.Compact(seen)
}

func Part1() {
	lines := utils.ReadLines("day5/input.txt")
	buttons := strings.Fields(lines[0])
	start := State{Value: 0, Depth: 0}
	result := dfs(start, Successors, 3, buttons)
	slices.Sort(result)
	total := 0
	for _, val := range result {
		total += val
	}
	fmt.Println("Total: ", total)
}

func Part2() {
	lines := utils.ReadLines("day5/input.txt")
	buttons := strings.Fields(lines[0])
	start := State{Value: 0, Depth: 0}
	result := dfs(start, Successors, -1, buttons)
	slices.Sort(result)
	total := 0
	for _, val := range result {
		total += val
	}
	fmt.Println("Total: ", total)
}
