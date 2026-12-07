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

type NodeState struct {
	node int
	dist int
}

func bfs(connections map[int][]int, start int, target int) int {
	visited := make(map[int]bool)
	queue := []NodeState{{start, 0}}
	visited[start] = true

	for len(queue) > 0 {
		// Dequeue the front element
		curr := queue[0]
		queue = queue[1:]

		// Enqueue all unvisited neighbors
		for _, neighbor := range connections[curr.node] {
			if neighbor == target {
				return curr.dist + 1
			}
			if !visited[neighbor] {
				visited[neighbor] = true
				newNode := NodeState{neighbor, curr.dist + 1}
				queue = append(queue, newNode)
			}
		}
	}

	return -1
}

type Point struct {
	X, Y int
}

func L1Circle(center Point, dist int) []Point {
	if dist < 0 {
		return nil
	}
	if dist == 0 {
		return []Point{center}
	}

	// An L1 circle of radius r > 0 has exactly 4*r integer points.
	points := make([]Point, 0, 4*dist)

	for dx := -dist; dx <= dist; dx++ {
		absDx := dx
		if absDx < 0 {
			absDx = -absDx
		}
		dy := dist - absDx

		// Add top and bottom points for this dx
		points = append(points, Point{X: center.X + dx, Y: center.Y + dy})

		// Avoid duplicating the leftmost and rightmost corners where dy == 0
		if dy != 0 {
			points = append(points, Point{X: center.X + dx, Y: center.Y - dy})
		}
	}

	return points
}

func Triangulate(connections map[int][]int, knownCoords map[int]Point, target int) []Point {
	pointSets := [][]Point{}
	for id := range knownCoords {
		dist := bfs(connections, target, id) // find min dist to point 1,2,3
		pts := L1Circle(knownCoords[id], dist)
		pointSets = append(pointSets, pts)
	}
	union := []Point{}
	for _, p := range pointSets[0] {
		contains := true
		for _, set := range pointSets {
			contains = contains && slices.Contains(set, p)
		}
		if contains {
			union = append(union, p)
		}

	}
	return union
}

func Part2() {
	lines := utils.ReadLines("day6/input.txt")
	connections := buildConnections(lines)
	target := 2026
	knownCoords := map[int]Point{
		1: {47, 30},
		2: {29, 59},
		3: {56, 35},
	}
	for k := range connections {
		if len(Triangulate(connections, knownCoords, target)) == 1 {
			break
		}
		union := Triangulate(connections, knownCoords, k)
		if len(union) == 1 {
			knownCoords[k] = union[0]
		}

	}
	result := Triangulate(connections, knownCoords, target)
	fmt.Println(knownCoords, result)

}
