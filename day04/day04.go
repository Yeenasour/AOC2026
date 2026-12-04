package day04

import (
	"aoc2026/util"
	"fmt"
	"strings"
)

func Run(option string) {

	lines := util.ReadLines(option, "day04")
	bigBarcode := strings.Join(lines, "")

	count := 0

	for _, barcode := range lines {
		count += Compress(barcode)
	}

	bigCount := Compress(bigBarcode)

	fmt.Printf("[Part 1] total: %d\n", count)
	fmt.Printf("[Part 2] total: %d\n", bigCount)

}

func Compress(barcode string) int {
	for targetLen := 1; targetLen <= len(barcode); targetLen++ {
		if targetLen == len(barcode) {
			return targetLen
		}
		i := 0
		compressed := []byte(strings.Repeat("?", targetLen))
		for ; i < len(barcode); i++ {
			cVal := compressed[i%targetLen]
			rVal := barcode[i]
			if cVal == '?' {
				compressed[i%targetLen] = rVal
				continue
			} else if rVal == '?' {
				continue
			} else if cVal != rVal {
				break
			}
		}
		if i == len(barcode) {
			return targetLen
		}
	}
	return 0
}
