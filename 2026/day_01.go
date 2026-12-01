package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	data, err := os.ReadFile("day_01.txt")
	if err != nil {
		panic(err)
	}

	counts := make(map[string]int)
	for s := range strings.SplitSeq(string(data), "\n") {
		if s == "" {
			continue
		}
		counts[s] += 1
	}

	keys := make([]string, 0, len(counts))
	for key := range counts {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool { return counts[keys[i]] > counts[keys[j]] })
	result := 1
	for i := range 3 {
		val, _ := strconv.Atoi(keys[i])
		fmt.Printf("Val%d: %d\n", i, val)
		result *= val
	}
	fmt.Printf("Part1: %d\n", result)
}
