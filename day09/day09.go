package day09

import (
	"aoc2026/util"
	"fmt"
	"math/bits"
)

const (
	LR = 1 << iota
	UD
	DR
	LD
	UR
	UL
)

const All int8 = LR | UD | DR | LD | UR | UL

type Cell struct {
	Candidates int8
	Type       byte
}

const (
	Up = 1 << iota
	Down
	Left
	Right
)

var offsets = map[int8][2]int{
	Up:    {0, -1},
	Left:  {-1, 0},
	Down:  {0, 1},
	Right: {1, 0},
}

var compatibleMap = map[byte]int8{
	'-': Right | Left,
	'|': Up | Down,
	'J': Down | Right,
	'L': Down | Left,
	'F': Up | Left,
	'7': Up | Right,
	'#': 0,
	'.': Up | Right | Down | Left,
}

var eliminationMask = map[int8]int8{
	Up:    (UD | UR | UL),
	Down:  (UD | DR | LD),
	Left:  (LR | LD | UL),
	Right: (LR | DR | UR),
}

var shapeToChar = [6]byte{
	'-',
	'|',
	'F',
	'7',
	'L',
	'J',
}

var costs = map[byte]int{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

func Run(option string) {

	lines := util.ReadLines(option, "day09")

	board := []Cell{}
	size := len(lines)

	for _, line := range lines {
		for _, char := range []byte(line) {
			c := Cell{All, char}
			board = append(board, c)
		}
	}

	for {
		count := 0
		infer(&board, size, &count)
		if count == 0 {
			break
		}
	}

	fmt.Printf("[Part 1] Total Cost %d\n", calculateCost(board, size))

}

func infer(board *[]Cell, size int, count *int) {
	for i := 0; i < size; i++ {
		for j := 0; j < size; j++ {
			c := &(*board)[j+i*size]
			if c.Type != '.' || c.Type == '#' {
				continue
			}
			for dir, offset := range offsets {
				x := j + offset[0]
				y := i + offset[1]
				if !withinBoard(x, y, size) {
					c.Candidates &^= eliminationMask[dir]
					continue
				}
				neighbor := (*board)[x+y*size].Type
				bitmap := compatibleMap[neighbor]
				if (bitmap & dir) == 0 {
					c.Candidates &^= eliminationMask[dir]
				} else if neighbor != '.' {
					c.Candidates &= eliminationMask[dir]
				}
			}
			if index := singleBitIndex(c.Candidates); index != -1 {
				*count += 1
				c.Type = shapeToChar[index]
			}
		}
	}
}

func calculateCost(board []Cell, size int) int {
	total := 0
	for i := 0; i < size; i++ {
		for j := 0; j < size; j++ {
			if cost, exists := costs[board[j+i*size].Type]; exists {
				total += cost * (1 + i + 1000*j)
			}
		}
	}
	return total
}

func singleBitIndex(b int8) int {
	if b == 0 || (b&(b-1)) != 0 {
		return -1
	}

	return bits.TrailingZeros8(uint8(b))
}

func withinBoard(x, y, size int) bool {
	return (x >= 0) && (y >= 0) && (x < size) && (y < size)
}
