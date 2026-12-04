package main

import (
	"fmt"
	"os"
	"strings"
)

const alphabet = "rgbyvo?"

func minLength(barcode string) (int, string) {
	barcodeLength := len(barcode)
	for k := 1; k <= barcodeLength; k++ {
		modMap := make(map[int]rune)
		skip := false
		for i, letter := range barcode {
			if letter == '?' {
				continue
			}
			mod := i % k
			stored := modMap[mod]

			if stored == 0 {
				modMap[mod] = letter
			} else if stored != letter {
				skip = true
				break
			}
		}

		if !skip {
			var builder strings.Builder
			for i := 0; i < k; i++ {
				value := modMap[i]
				if value == 0 {
					builder.WriteRune('x')
				} else {
					builder.WriteRune(value)
				}
			}
			return k, builder.String()
		}
	}

	return 0, ""
}

func main() {
	data, err := os.ReadFile("input.txt")

	if err != nil {
		panic(err)
	}

	content := string(data)
	content = strings.TrimSpace(content)

	rawLines := strings.Lines(content)
	var lines []string

	for line := range rawLines {
		line = strings.TrimSpace(line)
		for _, letter := range line {
			if !strings.ContainsRune(alphabet, letter) {
				panic(fmt.Sprintf("Invalid input %c", letter))
			}
		}
		lines = append(lines, line)
	}

	sum := 0

	var builder strings.Builder

	for _, line := range lines {
		builder.WriteString(line)
		lineLength, example := minLength(line)
		sum += lineLength
		fmt.Println(line)
		fmt.Println(example)
	}

	fmt.Println()
	fmt.Println(sum)
	partTwoLength, partTwoExample := minLength(builder.String())
	fmt.Println(partTwoLength)
	fmt.Println(partTwoExample)
}
