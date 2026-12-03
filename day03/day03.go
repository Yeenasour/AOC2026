package day03

import (
	"fmt"
	"os"
	"strings"
)

func Min(a int, b int) int {
	if a < b {
		return a
	}
	return b
}

func Run(option string) {
	var path string
	if option == "e" {
		path = "day03/example.txt"
	} else {
		path = "day03/input.txt"
	}
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Println(err)
		return
	}

	lines := strings.Split(strings.TrimSpace(string(data)), "\n")

	size := len(lines)
	var grid []rune
	for _, line := range lines {
		grid = append(grid, []rune(line)...)
	}

	squareCount := 0
	rotatedCount := 0

	for i := 0; i < size-1; i++ {
		for j := 0; j < size-1; j++ {
			xRem := size - i - 1
			yRem := size - j - 1
			limit := Min(xRem, yRem)
			for k := 1; k <= limit; k++ {
				if grid[j+i*size] == '#' &&
					grid[(j+k)+i*size] == '#' &&
					grid[j+(i+k)*size] == '#' &&
					grid[(j+k)+(i+k)*size] == '#' {
					squareCount++
				}
				for l := 1; l < k; l++ {
					if grid[j+l+i*size] == '#' &&
						grid[(j+k)+(i+l)*size] == '#' &&
						grid[(j)+(i+k-l)*size] == '#' &&
						grid[(j+k-l)+(i+k)*size] == '#' {
						rotatedCount++
					}
				}
			}
		}
	}

	fmt.Printf("[Part 1] Count: %d\n", squareCount)
	fmt.Printf("[Part 2] Count: %d\n", rotatedCount+squareCount)
}
