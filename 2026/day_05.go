//go:build ignore

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
)

const displayLimit = 9999

// Basic helper functions

func readFile() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		panic("cannot locate source file")
	}
	inputFile := strings.TrimSuffix(file, filepath.Ext(file)) + ".txt"
	data, err := os.ReadFile(inputFile)
	if err != nil {
		panic(err)
	}
	return string(data)
}

// Solution

func permutations(input []string, n int, repeat bool) (output [][]string) {

	if !repeat && n > len(input) {
		n = len(input)
	}

	used := make([]bool, len(input))
	current := make([]string, n)
	var makePermutations func(position int)
	makePermutations = func(position int) {
		if position > 0 {
			output = append(output, append([]string(nil), current[:position]...))
		}
		if position == n {
			return
		}
		for i := range input {
			if !repeat && used[i] {
				continue
			}
			current[position] = input[i]
			used[i] = true
			makePermutations(position + 1)
			used[i] = false
		}
	}
	makePermutations(0)

	return
}

func part2(start int, buttons []string) int {
	seen := map[int]bool{start: true}
	queue := []int{start}
	sumAll := start
	for len(queue) > 0 {
		value := queue[0]
		queue = queue[1:]

		for _, button := range buttons {
			nextValue := applyButton(button, value) // TODO
			if nextValue == value {
				continue
			}
			if !seen[nextValue] {
				seen[nextValue] = true
				sumAll += nextValue
				queue = append(queue, nextValue)
			}

		}
	}
	return sumAll
}

func applyButton(button string, value int) int {
	re_append := regexp.MustCompile(`\[\d\]`)      // [A]
	re_multiply := regexp.MustCompile(`\[\*\d\]`)  // [*A]
	re_divide := regexp.MustCompile(`\[/\d\]`)     // [/A]
	re_replace := regexp.MustCompile(`\[\d->\d\]`) // [A->B]
	re_octal := regexp.MustCompile(`\[oct]`)       // [oct]
	re_remove := regexp.MustCompile(`\[bksp]`)     // [bksp]

	newValue := value
	buttonPress := []byte(button)
	if re_append.Match(buttonPress) {
		if newValue == 0 {
			newValue = int(buttonPress[1] - '0')
		} else {
			tmpResult := strconv.Itoa(newValue) + string(buttonPress[1])
			newValue, _ = strconv.Atoi(tmpResult)
		}
	}
	if re_multiply.Match(buttonPress) {
		newValue *= int(buttonPress[2] - '0')
	}
	if re_divide.Match(buttonPress) {
		newValue /= int(buttonPress[2] - '0')
	}
	if re_replace.Match(buttonPress) {
		tmpResult := strconv.Itoa(newValue)
		tmpResult = strings.ReplaceAll(tmpResult, string(buttonPress[1]), string(buttonPress[4]))
		newValue, _ = strconv.Atoi(tmpResult)

	}
	if re_octal.Match(buttonPress) {
		tmpResult := strconv.FormatInt(int64(newValue), 8)
		newValue, _ = strconv.Atoi(tmpResult)
	}
	if re_remove.Match(buttonPress) {
		if newValue < 10 {
			newValue = 0
		} else {
			tmpResult := strconv.Itoa(newValue)
			newValue, _ = strconv.Atoi(tmpResult[:len(tmpResult)-1])
		}
	}

	if newValue > displayLimit {
		return value
	}
	return newValue
}

func main() {
	data := readFile()
	buttons := strings.Fields(data)
	buttonPressedAll := permutations(buttons, 3, true)
	// Part 1
	var results1 []int
	for _, buttonPressed := range buttonPressedAll {
		var result int
		for _, button := range buttonPressed {
			result = applyButton(button, result)
		}
		added := false
		for _, val := range results1 {
			if val == result {
				added = true
			}
		}
		if !added {
			results1 = append(results1, result)
		}
	}
	var result1 int
	for _, x := range results1 {
		result1 += x
	}
	fmt.Printf("Part1: %d\n", result1)
	// Part 2
	result2 := part2(0, buttons)
	fmt.Printf("Part2: %d\n", result2)
}
