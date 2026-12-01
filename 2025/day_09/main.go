package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type point struct {
	x, y int
}

type segment struct {
	a, b point
}

func main() {
	points, err := parseInput("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(part1(points))
	fmt.Println(part2(points))
}

func part1(points []point) int {
	area := 0

	for i := 0; i < len(points); i++ {
		for j := i + 1; j < len(points); j++ {
			a := calcArea(points[i], points[j])

			if a > area {
				area = a
			}
		}
	}

	return area
}

func part2(points []point) int {
	area := 0

	segs := polygonSegmentsClosed(points)

	fmt.Println(segs)

	//for i := 0; i < len(points); i++ {
	//	for j := i + 1; j < len(points); j++ {
	//		a := calcArea(points[i], points[j])
	//
	//		if a > area {
	//			area = a
	//		}
	//	}
	//}

	return area
}

func parseInput(input string) ([]point, error) {
	file, err := os.Open(input)
	if err != nil {
		return nil, fmt.Errorf("could not open %s: %v", input, err)
	}
	defer file.Close()

	var points []point
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Split(line, ",")

		x, _ := strconv.Atoi(parts[1])
		y, _ := strconv.Atoi(parts[0])

		points = append(points, point{
			x: x,
			y: y,
		})
	}

	return points, nil
}

func calcArea(a, b point) int {
	width := abs(a.x-b.x) + 1
	height := abs(a.y-b.y) + 1

	return width * height
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func polygonSegmentsClosed(pts []point) []segment {
	n := len(pts)
	segs := make([]segment, 0, n)

	for i := 0; i < n; i++ {
		segs = append(segs, segment{a: pts[i], b: pts[(i+1)%n]})
	}

	return segs
}
