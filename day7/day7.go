// day7
package day7

import (
	"aoc/utils"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var between = regexp.MustCompile(`between`)
var at = regexp.MustCompile(`is at`)
var from = regexp.MustCompile(`from`)

type coord struct {
	X, Y int
}

type isBetween struct {
	left  string
	right string
}
type isFrom struct {
	from  string
	delta coord
}
type NodeType struct {
	at      *coord
	between *isBetween
	from    *[]isFrom
}

func populateMap(lines []string) map[string]NodeType {
	typeMap := make(map[string]NodeType)
	// is at
	for _, line := range lines {
		if len(at.FindAllString(line, -1)) != 0 {
			o := strings.Split(line, " is at ")
			c := strings.Split(o[1], ",")
			cx, _ := strconv.Atoi(c[0])
			cy, _ := strconv.Atoi(c[1])
			typeMap[o[0]] = NodeType{at: &coord{cx, cy}}

		} else if len(between.FindAllString(line, -1)) != 0 {
			o := strings.Split(line, " is between ")
			c := strings.Split(o[1], " and ")
			btx := isBetween{c[0], c[1]}
			typeMap[o[0]] = NodeType{between: &btx}

		} else if len(from.FindAllString(line, -1)) != 0 {
			o := strings.Split(line, " is ")
			c := strings.Split(o[1], " from ")
			from := c[1]
			delta := strings.Split(c[0], ",")
			dx, _ := strconv.Atoi(delta[0])
			dy, _ := strconv.Atoi(delta[1])
			// one way
			typeMap[o[0]] = NodeType{from: &[]isFrom{{from, coord{dx, dy}}}}
			if _, ok := typeMap[from]; !ok {
				typeMap[from] = NodeType{from: &[]isFrom{{o[0], coord{-dx, -dy}}}}
			}
		}
	}
	return typeMap

}
func dfs(typeMap map[string]NodeType, start string) *coord {
	// look forward a step at the successive nodes, if they DO have a known coordinate value, calculate current one and continue, otherwise APPEND to queue
	stack := []string{start}
	for len(stack) > 0 {
		curr := stack[len(stack)-1]
		//if current location does not have coord
		fmt.Println(stack)
		if typeMap[curr].at != nil {
			stack = stack[:len(stack)-1]
		}
		if typeMap[curr].at == nil {
			//two cases (between and from)
			if typeMap[curr].between != nil {
				//check subsequent nodes if they have coords
				left := typeMap[curr].between.left
				right := typeMap[curr].between.right

				if typeMap[left].at != nil &&
					typeMap[right].at != nil {
					typeMap[curr] = NodeType{at: &coord{
						(typeMap[left].at.X + typeMap[right].at.X) / 2,
						(typeMap[left].at.Y + typeMap[right].at.Y) / 2}}
					stack = stack[:len(stack)-1]
				} else {
					stack = append(stack, left)
					stack = append(stack, right)
				}

			} else if typeMap[curr].from != nil {
				// current node unknown --> a set of nodes
				for _, n := range *typeMap[curr].from { // iterate over isFrom objects, each with deltax, deltay, string
					if typeMap[n.from].at != nil {
						typeMap[curr] = NodeType{at: &coord{
							typeMap[n.from].at.X + n.delta.X,
							typeMap[n.from].at.Y + n.delta.Y,
						}}
						stack = stack[:len(stack)-1]
					} else {
						stack = append(stack, n.from)
					}
				}

			}
		}

	}
	return typeMap[start].at
}

func Part1() {
	lines := utils.ReadLines("day7/input.txt")
	c := populateMap(lines)
	out := dfs(c, "SHOVEL")

	fmt.Println(out)

}

func Part2() {
	// each location carries a relation
	// construct a map from (location, destination) -> relation
	// then
	lines := utils.ReadLines("day7/input.txt")
	c := populateMap(lines)
	result := dfs(c, "SHOVEL")
	fmt.Println(result)
}
