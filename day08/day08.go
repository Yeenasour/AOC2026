package day08

import (
	"aoc2026/util"
	"fmt"
	"math"
	"strconv"
	"strings"
)

func Run(option string) {

	lines := util.ReadLines(option, "day08")

	seed, _ := strings.CutPrefix(lines[0], "Seed: ")

	startText, _ := strings.CutPrefix(lines[1], "Password start: ")
	start, _ := strconv.ParseInt(startText, 10, 64)
	start--
	lengthText, _ := strings.CutPrefix(lines[2], "Password length: ")
	passwordLen, _ := strconv.ParseInt(lengthText, 10, 64)
	end := start + passwordLen

	fmt.Printf("[Part 1] Password: %s\n", string(calculatePassword(start, end, seed)))

	const offset int64 = 100_000_000_000_000
	start += offset
	end += offset

	fmt.Printf("[Part 2] Password: %s\n", string(calculatePassword(start, end, seed)))

}

func calculatePassword(start, end int64, seed string) []byte {
	password := make([]byte, 0, end-start)
	seedLen := int64(len(seed))
	for i := start; i < end; i++ {
		src := inferCharacter(i, seedLen)
		password = append(password, seed[src])
	}
	return password
}

func inferCharacter(position, seedLen int64) int64 {
	for position >= seedLen {
		round := getRound(position+1, seedLen)
		previousLength := seedLenAt(round-1, seedLen)
		offsetInRound := (position + 1 - previousLength) - 1
		reversedOffset := round - offsetInRound - 1
		position = round + reversedOffset - 1
	}
	return position
}

func getRound(position, seedLen int64) int64 {
	return int64(math.Ceil((-1 + math.Sqrt(float64(1+8*(position-seedLen)))) / 2))
}

func seedLenAt(round, seedLen int64) int64 {
	return seedLen + (round * (round + 1) / 2)
}
