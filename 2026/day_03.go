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

func _check_horizontal(matrix [][]string, row_i int, col_i int) (squares int) {
	col_tree_i := _trees_in_row(matrix, row_i, col_i)
	if len(col_tree_i) == 0 { // no trees in row
		return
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
	return
}
func _trees_in_diag(matrix [][]string, row_i int, col_i int) (tree_i [][2]int) {
	max_col_len := len(matrix[row_i]) - 1
	max_row_len := len(matrix) - 1
	if col_i == max_col_len || row_i == max_row_len {
		return
	}

	for y := col_i + 1; y <= max_col_len; y++ {
		for x := row_i + 1; x <= max_row_len; x++ {
			if matrix[x][y] == tree {
				tree_i = append(tree_i, [2]int{x, y})
			}
		}
	}
	return
}

func _check_diagonal(matrix [][]string, row_i int, col_i int) (squares int) {
	tree_i := _trees_in_diag(matrix, row_i, col_i)
	if len(tree_i) == 0 { // no trees
		return
	}

	for _, new_i := range tree_i {
		delta_row := new_i[0] - row_i
		delta_col := new_i[1] - col_i

		corner_row := row_i + delta_col
		corner_col := col_i - delta_row
		new_row_i := new_i[0] + delta_col
		new_col_i := new_i[1] - delta_row
		// Out of bounds check
		if corner_row < 0 || corner_row >= len(matrix) ||
			corner_col < 0 || corner_col >= len(matrix[corner_row]) ||
			new_row_i < 0 || new_row_i >= len(matrix) ||
			new_col_i < 0 || new_col_i >= len(matrix[new_row_i]) {
			continue
		}
		// Check 2 remaining corners
		if matrix[corner_row][corner_col] == tree && matrix[new_row_i][new_col_i] == tree {
			squares++
			continue
		}
	}
	return
}

func _count_squares(matrix [][]string, part2 bool) (squares int) {

	for row_i, row := range matrix {
		for col_i, col := range row {
			if col == tree {
				squares += _check_horizontal(matrix, row_i, col_i)
				if part2 {
					squares += _check_diagonal(matrix, row_i, col_i)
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
	result1 := _count_squares(matrix, false)
	fmt.Printf("Part1: %d\n", result1)
	// Part 2
	result2 := _count_squares(matrix, true)
	fmt.Printf("Part2: %d\n", result2)

}
