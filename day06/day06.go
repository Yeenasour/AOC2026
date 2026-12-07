package day06

import (
	"aoc2026/util"
	"fmt"
	"math"
	"sort"
	"strings"
)

type Coordinate struct {
	x, y int
}

type Config struct {
	corners [3]Coordinate
	target  string
}

var configs = map[string]Config{
	"e": {
		[3]Coordinate{{11, 20}, {10, 22}, {12, 20}},
		"7",
	},
	"": {
		[3]Coordinate{{47, 30}, {29, 59}, {56, 35}},
		"2026",
	},
}

func Run(option string) {

	lines := util.ReadLines(option, "day06")

	graph := make(map[string][]string)

	for _, line := range lines {
		node, connections, _ := strings.Cut(line, "-")
		for _, conn := range strings.Split(connections, ",") {
			graph[node] = append(graph[node], conn)
			graph[conn] = append(graph[conn], node)
		}
	}

	var corners []string
	for node, connections := range graph {
		if len(connections) == 2 {
			corners = append(corners, node)
		}
	}
	sort.Strings(corners)

	first := bfs(graph, corners[0])
	var secondCorner string
	for _, corner := range corners {
		d := first[corner] + 1
		if d*d == len(graph) {
			secondCorner = corner
			break
		}
	}
	second := bfs(graph, secondCorner)

	sideLen := int(math.Sqrt(float64(len(graph))))
	grid := make([]string, len(graph))
	coordinates := make(map[string]Coordinate)
	for node, d1 := range first {
		row := (d1 + second[node] - sideLen + 1) / 2
		col := d1 - row
		grid[col+row*sideLen] = node
		coordinates[node] = Coordinate{col, row}
	}

	fmt.Printf("[Part 1] Center light ID: %s\n", grid[len(grid)/2])

	config := configs[option]
	p := config.corners
	result := transform(
		coordinates["1"],
		coordinates["2"],
		coordinates["3"],
		p[0], p[1], p[2],
		coordinates[config.target],
	)

	fmt.Printf("[Part 2] Coordinate: (%d,%d)\n", result.x, result.y)
}

func bfs(graph map[string][]string, start string) map[string]int {
	distances := map[string]int{start: 0}
	queue := []string{start}

	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]

		for _, neighbor := range graph[node] {
			if _, visited := distances[neighbor]; visited {
				continue
			}

			distances[neighbor] = distances[node] + 1
			queue = append(queue, neighbor)
		}
	}

	return distances
}

func transform(p1, p2, p3 Coordinate, c1, c2, c3 Coordinate, target Coordinate) Coordinate {
	u := Coordinate{p2.x - p1.x, p2.y - p1.y}
	v := Coordinate{p3.x - p1.x, p3.y - p1.y}
	t := Coordinate{target.x - p1.x, target.y - p1.y}

	det := u.x*v.y - u.y*v.x

	a := float64(t.x*v.y-t.y*v.x) / float64(det)
	b := float64(u.x*t.y-u.y*t.x) / float64(det)

	x := float64(c1.x) + a*float64(c2.x-c1.x) + b*float64(c3.x-c1.x)
	y := float64(c1.y) + a*float64(c2.y-c1.y) + b*float64(c3.y-c1.y)

	return Coordinate{int(math.Round(x)), int(math.Round(y))}
}
