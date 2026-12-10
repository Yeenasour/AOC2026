package main

import (
	"fmt"
	"os"
	"strconv"

	"aoc2026/day01"
	"aoc2026/day02"
	"aoc2026/day03"
	"aoc2026/day04"
	"aoc2026/day05"
	"aoc2026/day06"
	"aoc2026/day07"
	"aoc2026/day08"
	"aoc2026/day09"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run . <day> <(optional) e>")
		return
	}

	day, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Println("Invalid day:", os.Args[1])
		return
	}

	option := ""
	if len(os.Args) == 3 {
		if os.Args[2] == "e" {
			option = "e"
		}
	}

	solutions := map[int]func(string){
		1: day01.Run,
		2: day02.Run,
		3: day03.Run,
		4: day04.Run,
		5: day05.Run,
		6: day06.Run,
		7: day07.Run,
		8: day08.Run,
		9: day09.Run,
	}

	solution, exists := solutions[day]
	if !exists {
		fmt.Println("Solution not found for day:", day)
		return
	}

	solution(option)
}
