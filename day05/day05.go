package day05

import (
	"aoc2026/util"
	"fmt"
	"strconv"
	"strings"
)

type Entry struct {
	val   int
	epoch int
}

type Queue struct {
	items []Entry
}

func (q *Queue) push(e Entry) {
	q.items = append(q.items, e)
}

func (q *Queue) pop() Entry {
	item := q.items[0]
	q.items = q.items[1:]
	return item
}

func (q *Queue) empty() bool {
	return len(q.items) == 0
}

func Run(option string) {

	lines := util.ReadLines(option, "day05")

	buttons := strings.Split(lines[0], " ")

	visited := make(map[int]int)
	queue := Queue{}
	queue.push(Entry{0, 0})
	visited[0] = 0

	for !queue.empty() {
		num := queue.pop()
		if num.val > 9999 {
			continue
		}
		for _, button := range buttons {
			new := apply(num.val, button)
			if _, exists := visited[new]; exists {
				continue
			}
			if new > 9999 {
				continue
			}
			visited[new] = num.epoch + 1
			queue.push(Entry{new, num.epoch + 1})
		}
	}

	subtotal := 0
	total := 0

	for num, epoch := range visited {
		if epoch <= 3 {
			subtotal += num
		}
		total += num
	}

	fmt.Printf("[Part 1] total: %d\n", subtotal)
	fmt.Printf("[Part 2] total: %d\n", total)
}

func apply(num int, button string) int {
	switch {
	case strings.Contains(button, "*"):
		num *= int(button[2] - '0')
	case strings.Contains(button, "/"):
		num /= int(button[2] - '0')
	case strings.Contains(button, "-"):
		num, _ = findReplace(num, button[1], button[4])
	case strings.Contains(button, "o"):
		num, _ = decimalToOctal(num)
	case strings.Contains(button, "b"):
		num /= 10
	default:
		num = 10*num + int(button[1]-'0')
	}
	return num
}

func decimalToOctal(n int) (int, error) {
	if n == 0 {
		return 0, nil
	}
	octal := ""
	for n > 0 {
		remainder := n % 8
		octal = fmt.Sprintf("%d%s", remainder, octal)
		n = n / 8
	}
	return strconv.Atoi(octal)
}

func findReplace(num int, from byte, to byte) (int, error) {
	digits := []byte(strconv.Itoa(num))
	for i, c := range digits {
		if c == from {
			digits[i] = to
		}
	}
	return strconv.Atoi(string(digits))
}
