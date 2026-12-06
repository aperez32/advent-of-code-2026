// Package day6
package day6

import (
	"aoc/utils"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func isSubset(candidateSubset []int, targetSet []int) bool {
	for _, val := range candidateSubset {
		if !slices.Contains(targetSet, val) {
			return false
		}
	}
	return true
}

func takeComplement(subset []int, targetSet []int) []int {
	result := []int{}
	for _, val := range targetSet {
		if !slices.Contains(subset, val) {
			result = append(result, val)
		}
	}
	return result
}

func buildConnections(lines []string) map[int][]int {
	connections := make(map[int][]int)
	for _, line := range lines {
		parts := strings.Split(line, "-")
		from, _ := strconv.Atoi(parts[0])
		toStr := strings.Split(parts[1], ",")
		toInt := make([]int, len(toStr))
		for idx := range toStr {
			toInt[idx], _ = strconv.Atoi(toStr[idx])
		}
		connections[from] = toInt
	}

	//gather all connections
	for key := range connections {
		for _, val := range connections[key] {
			if _, ok := connections[val]; !ok {
				connections[val] = []int{}
			}
		}
	}
	for key := range connections {
		for i := range connections {
			if !slices.Contains(connections[key], i) && slices.Contains(connections[i], key) {
				connections[key] = append(connections[key], i)
			}
		}
	}
	return connections
}
func findCorner(connections map[int][]int) int {
	for key := range connections {
		if len(connections[key]) == 2 {
			return key
		}
	}
	return -1
}

type State struct {
	key int
	set []int
}

func buildDiagonal(start State, connections map[int][]int) []int {
	current := start
	diagonals := []int{start.key}
	for len(current.set) != 0 {
		for key := range connections {
			if key != current.key && isSubset(current.set, connections[key]) {
				current.set = takeComplement(current.set, connections[key])
				current.key = key
				diagonals = append(diagonals, key)
				break
			}
		}
	}
	return diagonals
}

func Part1() {
	lines := utils.ReadLines("day6/input.txt")
	connections := buildConnections(lines)
	// fmt.Println("Connections, ", connections)
	start := findCorner(connections) // find corner
	fmt.Println("Start key: ", start)
	diagonal := buildDiagonal(State{key: start, set: connections[start]}, connections)
	fmt.Println("Diagonal, ", diagonal)
	middle := len(diagonal) / 2
	fmt.Println("Middle Value: ", diagonal[middle])

}

// type State struct {
// 	curNode int
// 	curDist int
// }

func bfs(connections map[int][]int, start int, target int, dist int) []int {
	visited := make(map[int]bool)
	queue := []int{start}
	visited[start] = true

	var order []int

	for len(queue) > 0 {
		// Dequeue the front element
		curr := queue[0]
		queue = queue[1:]
		order = append(order, curr)

		// Enqueue all unvisited neighbors
		for _, neighbor := range connections[curr] {
			if !visited[neighbor] {
				visited[neighbor] = true
				queue = append(queue, neighbor)
			}
		}
	}

	return order
}

func Part2() {
	lines := utils.ReadLines("day6/test.txt")
	connections := buildConnections(lines)
	// ID 1 : (47, 30)
	// ID 2 : (29, 59)
	// ID 3 : (59, 35)
	// grab 4 nodes around 1
	// perform bfs towards 2 to get which nodes are in the direction of 2
	// populate diagonals out from 1
	// fill in in a "circle" going out from 1

	//implementation details
	// get 4 notes

	fmt.Println(connections[1], connections[2], connections[3])
}
