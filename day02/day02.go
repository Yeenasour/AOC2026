package day02

import (
	"fmt"
	"os"
	"slices"
	"strings"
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
	var path string
	if option == "e" {
		path = "day02/example.txt"
	} else {
		path = "day02/input.txt"
	}
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Println(err)
		return
	}

	input := strings.Split(strings.TrimSpace(string(data)), "\n")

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
