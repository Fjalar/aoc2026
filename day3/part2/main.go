package main

import (
	"bytes"
	"cmp"
	"fmt"
	"os"
	"slices"
)

func main() {
	b, err := os.ReadFile("day3/input.txt")
	b = b[:len(b)-1] // strip newline at end of file
	if err != nil {
		os.Exit(1)
	}
	lines := bytes.Split(b, []byte("\n"))

	// assumes non-jagged
	col_len := len(lines)
	row_len := len(lines[0])
	var trees = []Tree{}
	for row := range row_len {
		for col := range col_len {
			tree_symbol := []byte("#")[0]
			if lines[row][col] == tree_symbol {
				trees = append(trees, Tree{row, col})
			}
		}
	}
	var total_found = 0
	for _, tree1 := range trees {
		for _, tree2 := range trees {
			if tree1 == tree2 {
				continue
			}
			row_diff := tree2.row - tree1.row
			col_diff := tree2.col - tree1.col
			tree3 := Tree{tree1.row + col_diff, tree1.col - row_diff}
			tree4 := Tree{tree2.row + col_diff, tree2.col - row_diff}
			_, found := slices.BinarySearchFunc(trees, tree3, cmpTree)
			if found {
				_, found2 := slices.BinarySearchFunc(trees, tree4, cmpTree)
				if found2 {
					total_found++
				}
			}
		}
	}
	fmt.Println(total_found / 4)
}

type Tree struct {
	row int
	col int
}

func cmpTree(t1 Tree, t2 Tree) int {
	row := cmp.Compare(t1.row, t2.row)
	col := cmp.Compare(t1.col, t2.col)
	if row == 0 {
		return col
	} else {
		return row
	}
}
