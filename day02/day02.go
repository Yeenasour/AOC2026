package day02

import (
	"aoc2026/util"
	"fmt"
	"slices"
)

type ProgramPair struct {
	Standard  string
	Optimized string
}

var rMap = map[rune]int{
	'r': 6,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func Run(option string) {

	input := util.ReadLines(option, "day02")

	programs := make([]ProgramPair, len(input))

	for i, program := range input {
		programs[i].Standard = program
		arr := []rune(program)
		slices.SortFunc(arr, func(a rune, b rune) int {
			return rMap[b] - rMap[a]
		})
		programs[i].Optimized = string(arr)
	}

	for i, program := range programs {
		fmt.Printf("[%d] Total for Standard:  %d\n", i, ProgramRun(program.Standard))
		fmt.Printf("[%d] Total for Optimized: %d\n", i, ProgramRun(program.Optimized))
	}
}

func ProgramRun(program string) int {
	current := 0
	for _, instruction := range program {
		currentRemainder := current % 6
		targetRemainder := rMap[instruction]
		diff := (((targetRemainder - currentRemainder) % 6) + 6) % 6
		if diff == 0 {
			diff += 6
		}
		current += diff
	}
	return current
}
