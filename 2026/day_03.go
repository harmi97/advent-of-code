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

func makeMatrix(data string) (matrix [][]string) {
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

func treesInRow(matrix [][]string, rowI int, colI int) (colTreeI []int) {
	maxColLen := len(matrix[rowI]) - 1
	if colI == maxColLen {
		return
	}
	for i := colI + 1; i <= maxColLen; i++ {
		if matrix[rowI][i] == tree {
			colTreeI = append(colTreeI, i)
		}
	}
	return
}

func checkHorizontal(matrix [][]string, rowI int, colI int) (squares int) {
	colTreeI := treesInRow(matrix, rowI, colI)
	if len(colTreeI) == 0 { // no trees in row
		return
	}

	for _, newColI := range colTreeI {
		width := newColI - colI
		newRowI := rowI + width
		newColI := colI + width
		if newRowI >= len(matrix) || newColI >= len(matrix[rowI]) { // out of bounds check
			continue
		}
		if matrix[newRowI][colI] == tree && matrix[newRowI][newColI] == tree {
			squares++
			continue
		}
	}
	return
}
func treesInDiag(matrix [][]string, rowI int, colI int) (treeI [][2]int) {
	maxColLen := len(matrix[rowI]) - 1
	maxRowLen := len(matrix) - 1
	if colI == maxColLen || rowI == maxRowLen {
		return
	}

	for y := colI + 1; y <= maxColLen; y++ {
		for x := rowI + 1; x <= maxRowLen; x++ {
			if matrix[x][y] == tree {
				treeI = append(treeI, [2]int{x, y})
			}
		}
	}
	return
}

func checkDiagonal(matrix [][]string, rowI int, colI int) (squares int) {
	treeI := treesInDiag(matrix, rowI, colI)
	if len(treeI) == 0 { // no trees
		return
	}

	for _, newI := range treeI {
		deltaRow := newI[0] - rowI
		deltaCol := newI[1] - colI

		cornerRow := rowI + deltaCol
		cornerCol := colI - deltaRow
		newRowI := newI[0] + deltaCol
		newColI := newI[1] - deltaRow
		// Out of bounds check
		if cornerRow < 0 || cornerRow >= len(matrix) ||
			cornerCol < 0 || cornerCol >= len(matrix[cornerRow]) ||
			newRowI < 0 || newRowI >= len(matrix) ||
			newColI < 0 || newColI >= len(matrix[newRowI]) {
			continue
		}
		// Check 2 remaining corners
		if matrix[cornerRow][cornerCol] == tree && matrix[newRowI][newColI] == tree {
			squares++
			continue
		}
	}
	return
}

func countSquares(matrix [][]string, part2 bool) (squares int) {

	for rowI, row := range matrix {
		for colI, col := range row {
			if col == tree {
				squares += checkHorizontal(matrix, rowI, colI)
				if part2 {
					squares += checkDiagonal(matrix, rowI, colI)
				}
			}
		}
	}
	return
}

func main() {
	data := readFile()
	matrix := makeMatrix(data)
	// Part 1
	result1 := countSquares(matrix, false)
	fmt.Printf("Part1: %d\n", result1)
	// Part 2
	result2 := countSquares(matrix, true)
	fmt.Printf("Part2: %d\n", result2)

}
