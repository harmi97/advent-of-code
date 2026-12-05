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
		for i := 0; i < len(input); i++ {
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

// microwave

func microwave(buttonPressed []string) (result int) {
	re_append := regexp.MustCompile(`\[\d\]`)      // [A]
	re_multiply := regexp.MustCompile(`\[\*\d\]`)  // [*A]
	re_divide := regexp.MustCompile(`\[/\d\]`)     // [/A]
	re_replace := regexp.MustCompile(`\[\d->\d\]`) // [A->B]
	re_octal := regexp.MustCompile(`\[oct]`)       // [oct]
	re_remove := regexp.MustCompile(`\[bksp]`)     // [bksp]
	for _, button := range buttonPressed {
		buttonPress := []byte(button)
		// if result == 0 && !re_append.Match(buttonPress) { // ignore invalid starting button presses
		// 	continue
		// }
		if re_append.Match(buttonPress) {
			if result == 0 {
				result = int(buttonPress[1] - '0')
			} else {
				tmpResult := strconv.Itoa(result) + string(buttonPress[1])
				result, _ = strconv.Atoi(tmpResult)
			}
		}
		if re_multiply.Match(buttonPress) {
			result *= int(buttonPress[2] - '0')
		}
		if re_divide.Match(buttonPress) {
			result /= int(buttonPress[2] - '0')
		}
		if re_replace.Match(buttonPress) {
			tmpResult := strconv.Itoa(result)
			tmpResult = strings.ReplaceAll(tmpResult, string(buttonPress[1]), string(buttonPress[4]))
			result, _ = strconv.Atoi(tmpResult)

		}
		if re_octal.Match(buttonPress) {
			tmpResult := strconv.FormatInt(int64(result), 8)
			result, _ = strconv.Atoi(tmpResult)
		}
		if re_remove.Match(buttonPress) {
			tmpResult := strconv.Itoa(result)
			result, _ = strconv.Atoi(tmpResult[:len(tmpResult)-1])
		}
	}
	return
}

func main() {
	data := readFile()
	buttons := strings.Fields(data)
	buttonPressedAll := permutations(buttons, 3, true)
	// Part 1
	var results1 []int
	for _, buttonPressed := range buttonPressedAll {
		result := microwave(buttonPressed)
		added := false
		for _, val := range results1 {
			if val == result {
				added = true
			}
		}
		if !added {
			results1 = append(results1, result)
			fmt.Printf("%d: ", result)
			for _, b := range buttonPressed {
				fmt.Printf("%s", b)
			}
			fmt.Printf("\n")

		}
	}
	var result1 int
	for _, x := range results1 {
		result1 += x
	}
	fmt.Printf("Part1: %d\n", result1)
}
