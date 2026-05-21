package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Day 01")
	fmt.Println("Part One")
	sample, _ := ParseInput("sample.txt")
	if PartOne(sample) != 3 {
		panic("Sample is wrong")
	}
	input, _ := ParseInput("input.txt")
	fmt.Println(PartOne(input))

	fmt.Println("Part Two")
	if PartTwo(sample) != 6 {
		panic("Sample is wrong")
	}
	fmt.Println(PartTwo(input))

}

func ParseInput(path string) ([]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return strings.Split(strings.TrimSpace(string(b)), "\n"), nil
}

func PartOne(input []string) (result int) {
	i := 50
	for _, j := range input {
		n, _ := strconv.Atoi(j[1:])
		switch j[0] {
		case 'L':
			i = (i - n) % 100
		case 'R':
			i = (i + n) % 100
		}
		if i == 0 {
			result += 1
		}
	}
	return
}

func PartTwo(input []string) (result int) {
	i := 50
	for _, j := range input {
		n, _ := strconv.Atoi(j[1:])
		if n >= 100 {
			fmt.Println(i, string(j[0]), n)
		}
		switch j[0] {
		case 'L':
			if n > i {
				if n >= 100 {
					result += n / 100
				} else {
					result += 1
				}
				if i == 0 {
					result -= 1
				}
				fmt.Println("Result:", result)
			}
			i = (i - n) % 100
		case 'R':
			if i+n > 100 {
				if n >= 100 {
					result += n / 100
				} else {
					result += 1
				}
				fmt.Println("Result:", result)
			}
			i = (i + n) % 100
		}
		if i == 0 {
			result += 1
			fmt.Println("Result:", result)
		} else if i < 0 {
			i += 100
		}
	}
	fmt.Println(result)
	return
}
