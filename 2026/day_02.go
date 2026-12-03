//go:build ignore

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const startRune = 'r'
const pattern = "roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv"
const maxLoops = 999999 // arbirary maximum loops

func readFile() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		panic("cannot locate source file")
	}
	data, err := os.ReadFile(filepath.Join(filepath.Dir(file), "day_02.txt"))
	if err != nil {
		panic(err)
	}
	return string(data)
}

func runProgram(program string) int {
	programR := []rune(program)
	startI := -1
	endI := -1
	programI := 0 // current program lookup
	for i := 0; i < maxLoops; i++ {
		patternLoops := i / len(pattern)
		r := []rune(pattern)[i-(len(pattern)*patternLoops)]
		// find starting position
		if startI < 0 && r == startRune {
			startI = i
			continue
		}
		if startI > -1 && r == programR[programI] {
			endI = i

			programI++
		}

		if programI == len(program) {
			break
		}
	}
	return endI - startI
}

func rearrangeProgram(program string) string {
	// Best order = r v b g y o
	counts := make(map[rune]int)
	for _, r := range program {
		counts[r]++
	}
	newProgram := ""
	for _, r := range "rvbgyo" {
		newProgram += strings.Repeat(string(r), counts[r])
	}
	return newProgram
}

func main() {
	program := readFile()
	// Part 1
	result1 := runProgram(program)
	fmt.Printf("Part1: %d\n", result1)
	// Part 2
	program2 := rearrangeProgram(program)
	result2 := runProgram(program2)
	fmt.Printf("Part2: %d\n", result2)

}
