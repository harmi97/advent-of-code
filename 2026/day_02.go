//go:build ignore

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)


const start_rune = 'r'
const pattern = "roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv"
const max_loops = 999999  // arbirary maximum loops

func _read_file() string {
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

func main() {
	program := _read_file()
	program_r := []rune(program)
	start_i := -1
	end_i := -1
	program_i := 0 // current program lookup
	for i := 0; i < max_loops; i++ {
		pattern_loops :=  i / len(pattern)
		r := []rune(pattern)[i - (len(pattern) * pattern_loops)]
		// find starting position
		if start_i < 0 && r == start_rune {
			start_i = i
			continue
		}
		if start_i > -1 && r == program_r[program_i] {
			end_i = i
			fmt.Printf("Pattern: %d/%d (%c) | Program: %d/%d (%c) | Traveled = %d\n",
				i, len(pattern)-1, r, program_i, len(program)-1, program_r[program_i], end_i-start_i)
			program_i++
		}

		if program_i == len(program) {
			break
		}
	}
	// 	// Part 1
	fmt.Printf("Part1: %d\n", end_i-start_i)
}
