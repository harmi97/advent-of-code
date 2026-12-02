//go:build ignore

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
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

func _run_program(program string) int {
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

			program_i++
		}

		if program_i == len(program) {
			break
		}
	}
	return end_i-start_i
}

func _rearange_program(program string) string {
	// Best order = r v b g y o
	counts := make(map[rune]int)
	for _, r := range program {
		counts[r]++
	}
	new_program := ""
	for _, r := range "rvbgyo" {
		new_program += strings.Repeat(string(r), counts[r])
	}
	return new_program
}

func main() {
	program := _read_file()
	// Part 1
	result1 := _run_program(program)
	fmt.Printf("Part1: %d\n", result1)
	// Part 2
	program2 := _rearange_program(program)
	result2 := _run_program(program2)
	fmt.Printf("Part2: %d\n", result2)

}
