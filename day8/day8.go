// day8
package day8

import (
	"aoc/utils"
	"fmt"
	"math/cmplx"
	"slices"
	"strconv"
	"strings"
	"time"
)

func ParseInput(lines []string) (string, int, int) {
	seed := strings.TrimSpace(strings.Split(lines[0], ":")[1])
	start, _ := strconv.Atoi(strings.TrimSpace(strings.Split(lines[1], ":")[1]))
	length, _ := strconv.Atoi(strings.TrimSpace(strings.Split(lines[2], ":")[1]))

	return seed, start, length
}

func Part1() {
	lines := utils.ReadLines("day8/input.txt")
	curPW, start, length := ParseInput(lines)
	idx := 0
	for len(curPW) < start+length {
		slice := []rune(curPW[idx : 2*idx+1])
		slices.Reverse(slice)
		curPW += string(slice)
		idx++
	}
	fmt.Println(curPW[start-1 : start-1+length])

}

func findRoots(a, b, c complex128) (complex128, complex128) {
	discriminant := b*b - 4*a*c
	sqrtDisc := cmplx.Sqrt(discriminant)

	root1 := (-b + sqrtDisc) / (2 * a)
	root2 := (-b - sqrtDisc) / (2 * a)
	return root1, root2
}

func Part2() {
	ts := time.Now()
	lines := utils.ReadLines("day8/test.txt")
	seed, start, length := ParseInput(lines)
	start += 1e14
	// the total length increases by 1, then 2, then 3
	// find numIterations to get to start
	// sum_n=0^x n
	// start = n(n+1)/2
	// n^2 + n - 2*start = 0
	a, b, c := 1, 1, -2*start
	root1, _ := findRoots(complex(float64(a), 0), complex(float64(b), 0), complex(float64(c), 0))
	n := int(real(root1))
	// initial length
	init := len(seed)
	for i := range n {
		init += i + 1
	}

	curPW := []rune(seed)
	idx := 0
	for len(curPW) < 2*n+1 {
		slice := slices.Clone(curPW[idx : 2*idx+1])
		slices.Reverse(slice)
		curPW = append(curPW, slice...)
		idx++
	}
	// abacadfeadfadbacsabasdfeac
	// target position : 100

	targetStr := []rune(curPW[n : 2*n+1])
	slices.Reverse(targetStr)
	password := string(targetStr[start-init-1 : start-init+length-1])
	fmt.Println(string(password), time.Since(ts).Milliseconds(), "ms")

}
