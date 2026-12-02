package day01

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func Run(option string) {
	var path string
	if option == "e" {
		path = "day01/example.txt"
	} else {
		path = "day01/input.txt"
	}
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Println(err)
		return
	}

	IDMap := make(map[int]int)

	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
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
