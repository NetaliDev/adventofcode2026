package main

import (
	"fmt"
	"os"
	"strings"
)

func distance(start, end string) int {
	if start == end {
		return 6
	}

	order := [12]string{"r", "o", "y", "g", "b", "v", "r", "o", "y", "g", "b", "v"}

	startIndex := -1
	endIndex := -1

	for idx, char := range order {
		if startIndex != -1 && char == end {
			endIndex = idx
			break
		}

		if char == start {
			startIndex = idx
		}
	}

	return endIndex - startIndex
}

func main() {
	data, err := os.ReadFile("input.txt")

	if err != nil {
		panic(err)
	}

	content := string(data)
	content = strings.TrimSpace(content)

	chars := strings.SplitSeq(content, "")

	currentChar := "r"
	sum := 0

	charCounts := make(map[string]int)

	for char := range chars {
		sum += distance(currentChar, char)
		currentChar = char
		charCounts[char]++
	}

	fmt.Println(sum)

	order := [6]string{"r", "v", "b", "g", "y", "o"}

	currentChar = "r"
	sum = 0

	for _, char := range order {
		for charCounts[char] > 0 {
			sum += distance(currentChar, char)
			currentChar = char
			charCounts[char]--
		}
	}

	fmt.Println(sum)
}
