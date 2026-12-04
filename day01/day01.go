package day01

import (
	"aoc2026/util"
	"fmt"
	"math"
	"strconv"
)

func Run(option string) {

	lines := util.ReadLines(option, "day01")

	IDMap := make(map[int]int)

	for _, line := range lines {
		id, _ := strconv.Atoi(line)
		if line == "" {
			continue
		}

		_, exists := IDMap[id]

		if !exists {
			IDMap[id] = 1
		} else {
			IDMap[id]++
		}
	}

	maxProd := 1
	minProd := 1
	maxOut := ""
	minOut := ""

	for i := 0; i < 3; i++ {
		maxVal := math.MinInt
		var maxKey int
		minVal := math.MaxInt
		var minKey int
		for key, val := range IDMap {
			if val > maxVal {
				maxVal = val
				maxKey = key
			}
			if val < minVal {
				minVal = val
				minKey = key
			}
		}
		delete(IDMap, maxKey)
		delete(IDMap, minKey)
		maxProd *= maxKey
		minProd *= minKey
		maxOut += fmt.Sprintf(" %d", maxKey)
		minOut += fmt.Sprintf(" %d", minKey)
	}
	fmt.Printf("Max-product between%s is %d\nMin-product between%s is %d\n", maxOut, maxProd, minOut, minProd)
}
