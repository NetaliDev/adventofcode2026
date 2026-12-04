package main

import (
	"fmt"
	"os"
	"strings"
)

var matrix [][]rune
var globalLength int

func getSquares1(x, y int) int {
	found := 0

	maxWidth := min(globalLength-y, globalLength-x)

	for width := 1; width < maxWidth; width++ {
		if matrix[y][x+width] == '#' && matrix[y+width][x] == '#' && matrix[y+width][x+width] == '#' {
			found++
		}
	}
	return found
}

func getSquares2(x, y int) int {
	found := 0

	maxWidth := min(globalLength-y, globalLength-x)

	for width := 1; width < maxWidth; width++ {
		maxShift := min(x, globalLength-1-y-width)
		for shift := 0; shift <= maxShift; shift++ {
			if matrix[y+shift][x+width] == '#' && matrix[y+width][x-shift] == '#' && matrix[y+width+shift][x+width-shift] == '#' {
				found++
			}
		}
	}

	return found
}

func main() {
	data, err := os.ReadFile("input.txt")

	if err != nil {
		panic(err)
	}

	content := string(data)
	content = strings.TrimSpace(content)

	lines := strings.Lines(content)

	for line := range lines {
		line = strings.TrimSpace(line)
		matrix = append(matrix, []rune(line))
	}

	globalLength = len(matrix)

	count1 := 0
	count2 := 0

	for y := range matrix {
		for x := range matrix[y] {
			char := matrix[y][x]
			if char == '#' {
				count1 += getSquares1(x, y)
				count2 += getSquares2(x, y)
			}
		}
	}

	fmt.Println(count1)
	fmt.Println(count2)
}
