//go:build ignore

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const barcodeErr = '?'
const instructions = "roygbv"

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

func stringPartsN(s string, size int) []string {
	var parts []string
	if size < 0 {
		panic("size must be positive int")
	}
	for i := 0; i < len(s); i += size {
		iEnd := min(i+size, len(s))
		parts = append(parts, s[i:iEnd])
	}
	return parts
}

func countUnique(val string) (unique int) {
	seen := ""
	for _, s := range val {
		if !strings.Contains(seen, string(s)) {
			seen += string(s)
			unique++
		}
	}
	return
}

func countInstructions(s string) int {
	for minInstructions := 1; minInstructions < len(s); minInstructions++ {
		slots := make([]byte, minInstructions)
		match := true
		for charI := 0; charI < len(s); charI++ {
			if s[charI] == barcodeErr {
				continue
			}
			offset := charI % minInstructions
			if slots[offset] == 0 {
				slots[offset] = s[charI]
			} else if slots[offset] != s[charI] {
				match = false
				break
			}
		}
		if match {
			return minInstructions
		}
	}
	return len(s)
}

func checkBarcodes(data string) (result int) {
	barcodes := strings.Split(data, "\n")
	for i := 0; i < len(barcodes); i++ {
		if barcodes[i] == "" {
			continue
		}
		result += countInstructions(barcodes[i])
	}
	return result
}

func main() {
	data := readFile()
	// Part 1
	result1 := checkBarcodes(data)
	fmt.Printf("Part1: %d\n", result1)
	// Part 2

}
