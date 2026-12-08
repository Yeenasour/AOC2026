package day07

import (
	"aoc2026/util"
	"fmt"
	"strconv"
	"strings"
)

type HintType int

const (
	Exact HintType = iota
	Relation
	Between
)

type Hint struct {
	Type HintType
	Data any
}

var hints = make(map[string]Hint)

func Run(option string) {

	lines := util.ReadLines(option, "day07")

	for _, line := range lines {
		entity, hint := parseHint(line)
		hints[entity] = hint
	}

	x, y := investigate("SHOVEL")
	fmt.Printf("[Part 1] Shovel coordinates: (%d,%d)\n", x, y)

	//x, y = investigate("X")
	//fmt.Printf("[Part 2] X coordinates: (%d,%d)\n", x, y)

}

func investigate(candiate string) (int, int) {
	hint := hints[candiate]

	switch hint.Type {
	case Exact:
		data := hint.Data.(struct{ X, Y int })
		return data.X, data.Y
	case Relation:
		data := hint.Data.(struct {
			X, Y int
			Rel  string
		})
		relX, relY := investigate(data.Rel)
		return relX + data.X, relY + data.Y
	case Between:
		data := hint.Data.(struct{ X, Y string })
		relXone, relYone := investigate(data.X)
		relXtwo, relYtwo := investigate(data.Y)
		return (relXone + relXtwo) / 2, (relYone + relYtwo) / 2
	}
	panic("Invalid Hint" + strconv.Itoa(int(hint.Type)))
}

func parseHint(input string) (string, Hint) {
	s := strings.Split(input, " ")
	switch {
	case strings.Contains(input, "at"):
		coords := strings.Split(s[3], ",")
		x, _ := strconv.Atoi(coords[0])
		y, _ := strconv.Atoi(coords[1])
		return s[0], Hint{Exact, struct{ X, Y int }{x, y}}
	case strings.Contains(input, "from"):
		offsets := strings.Split(s[2], ",")
		x, _ := strconv.Atoi(offsets[0])
		y, _ := strconv.Atoi(offsets[1])
		return s[0], Hint{Relation, struct {
			X, Y int
			Rel  string
		}{x, y, s[4]}}
	case strings.Contains(input, "between"):
		return s[0], Hint{Between, struct{ X, Y string }{s[3], s[5]}}
	}
	panic("Invalid case! " + input)
}
