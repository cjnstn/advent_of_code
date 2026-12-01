package main

import (
	"bufio"
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
)

func main() {
	file, _ := os.Open("./input.txt")
	defer file.Close()

	ids := map[int]int{}
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		id, _ := strconv.Atoi(scanner.Text())

		ids[id]++
	}

	sortedIds := slices.SortedFunc(maps.Keys(ids), func(a int, b int) int {
		return cmp.Or(
			cmp.Compare(ids[b], ids[a]),
			cmp.Compare(a, b),
		)
	})

	part1 := 1

	for _, k := range sortedIds[:3] {
		part1 *= k
	}

	fmt.Println(part1)

	part2 := 1

	for _, k := range sortedIds[len(sortedIds)-3:] {
		part2 *= k
	}

	fmt.Println(part2)
}
