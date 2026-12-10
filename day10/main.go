package main

import (
	"fmt"
	"os"
	"strings"
)

var matrix [][]rune

type Point struct {
	X int
	Y int
}

func getRuneAt(point Point) rune {
	return matrix[point.Y][point.X]
}

func bfs(start Point, from string, acc int) int {
	discoveries := 0
	bestPathLength := -1
	if from != "U" {
		pointUp := Point{
			X: start.X,
			Y: start.Y + 1,
		}
		if getRuneAt(pointUp) == '.' {
			discoveries++
			result := bfs(pointUp, "D", acc+1)
			if result != -1 {
				if bestPathLength == -1 {
					bestPathLength = result
				}
			}
		} else if getRuneAt(pointUp) == 'S' {
			return acc + 1
		}
	}
	if from != "D" {
		pointDown := Point{
			X: start.X,
			Y: start.Y - 1,
		}
		if getRuneAt(pointDown) == '.' {
			discoveries++
			result := bfs(pointDown, "U", acc+1)
			if result != -1 {
				if bestPathLength == -1 {
					bestPathLength = result
				}
			}
		} else if getRuneAt(pointDown) == 'S' {
			return acc + 1
		}
	}
	if from != "L" {
		pointLeft := Point{
			X: start.X - 1,
			Y: start.Y,
		}
		if getRuneAt(pointLeft) == '.' {
			discoveries++
			result := bfs(pointLeft, "R", acc+1)
			if result != -1 {
				if bestPathLength == -1 {
					bestPathLength = result
				}
			}
		} else if getRuneAt(pointLeft) == 'S' {
			return acc + 1
		}
	}
	if from != "R" {
		pointRight := Point{
			X: start.X + 1,
			Y: start.Y,
		}
		if getRuneAt(pointRight) == '.' {
			discoveries++
			result := bfs(pointRight, "L", acc+1)
			if result != -1 {
				if bestPathLength == -1 {
					bestPathLength = result
				}
			}
		} else if getRuneAt(pointRight) == 'S' {
			return acc + 1
		}
	}
	if discoveries == 0 {
		return -1
	} else {
		return bestPathLength
	}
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

	result := 1
	regionSum := 0

	for y := range matrix {
		if len(matrix[y]) == 0 {
			result = result * regionSum
			regionSum = 0
		}
		for x := range matrix[y] {
			char := matrix[y][x]
			if char == '@' {
				start := Point{
					X: x,
					Y: y,
				}
				regionSum += bfs(start, "", 0)
			}
		}
	}

	result = result * regionSum

	fmt.Println(result)
}
