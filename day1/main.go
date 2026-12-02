package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	data, err := os.ReadFile("input.txt")

	if err != nil {
		panic(err)
	}

	content := string(data)
	content = strings.TrimSpace(content)

	lines := strings.Lines(content)

	indexes := make(map[int]int)

	for line := range lines {
		index, err := strconv.Atoi(strings.TrimSpace(line))

		if err != nil {
			panic(err)
		}

		indexes[index]++
	}

	keys := make([]int, 0, len(indexes))

	for key := range indexes {
		keys = append(keys, key)
	}

	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(indexes[b], indexes[a])
	})

	fmt.Println(keys[0] * keys[1] * keys[2])

	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(indexes[a], indexes[b])
	})

	fmt.Println(keys[0] * keys[1] * keys[2])
}
