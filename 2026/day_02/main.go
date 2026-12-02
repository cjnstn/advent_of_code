package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

const wheel = "roygbv"
const start = 0

func pos(ch byte) int {
	return strings.IndexByte(wheel, ch)
}

func distance(seq []byte, start int) int {
	n := len(wheel)
	curr, dist := start, 0
	for _, ch := range seq {
		c := pos(ch)
		dist += (c-curr+n-1)%n + 1
		curr = c
	}

	return dist
}

func main() {
	input, _ := os.ReadFile("./input.txt")
	n := len(wheel)

	fmt.Println(distance(input, start))

	sorted := slices.Clone(input)
	slices.SortFunc(sorted, func(a, b byte) int {
		return (start-pos(a)+n)%n - (start-pos(b)+n)%n
	})
	fmt.Println(distance(sorted, start))
}
