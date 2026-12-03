//go:build ignore

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const tree = "#"

// Basic helper functions

func _read_file() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		panic("cannot locate source file")
	}
	input_file := strings.TrimSuffix(file, filepath.Ext(file)) + ".txt"
	data, err := os.ReadFile(input_file)
	if err != nil {
		panic(err)
	}
	return string(data)
}

func _make_matrix(data string) (matrix [][]string) {
	for row := range strings.SplitSeq(data, "\n") {
		if row == "" {
			continue
		}
		cols := strings.Split(row, "")
		matrix = append(matrix, cols)
	}
	return
}

// Solution

func _trees_in_row(matrix [][]string, row_i int, col_i int) (col_tree_i []int) {
	max_col_len := len(matrix[row_i]) - 1
	if col_i == max_col_len {
		return
	}
	for i := col_i + 1; i <= max_col_len; i++ {
		if matrix[row_i][i] == tree {
			col_tree_i = append(col_tree_i, i)
		}
	}
	return
}

func _count_squares(matrix [][]string) (squares int) {

	for row_i, row := range matrix {
		for col_i, col := range row {
			if col == tree {

				col_tree_i := _trees_in_row(matrix, row_i, col_i)
				if len(col_tree_i) == 0 { // no trees in row
					continue
				}

				for _, new_col_i := range col_tree_i {
					width := new_col_i - col_i
					new_row_i := row_i + width
					new_col_i := col_i + width
					if new_row_i >= len(matrix) || new_col_i >= len(matrix[row_i]) { // out of bounds check
						continue
					}
					if matrix[new_row_i][col_i] == tree && matrix[new_row_i][new_col_i] == tree {
						squares++
						continue
					}
				}

			}
		}
	}
	return
}

func main() {
	data := _read_file()
	matrix := _make_matrix(data)
	// Part 1
	result1 := _count_squares(matrix)
	fmt.Printf("Part1: %d\n", result1)
	// Part 2
	// fmt.Printf("Part2: %d\n", result2)

}
