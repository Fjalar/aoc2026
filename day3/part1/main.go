package main

import (
	"bytes"
	"fmt"
	"os"
)

func main() {
	b, err := os.ReadFile("day3/input.txt")
	b = b[:len(b)-1] // strip newline at end of file
	if err != nil {
		os.Exit(1)
	}
	lines := bytes.Split(b, []byte("\n"))
	fmt.Println(lines)

	// assumes non-jagged
	col_len := len(lines)
	row_len := len(lines[0])
	var total_squares = 0
	for row := range row_len {
		for col := range col_len {
			tree := []byte("#")[0]
			if lines[row][col] == tree {
				for side_length := range min(row_len-row, col_len-col) {
					if side_length == 0 {
						continue
					}
					if lines[row+side_length][col] == tree && lines[row][col+side_length] == tree && lines[row+side_length][col+side_length] == tree {
						total_squares++
						// fmt.Println("square at", row, col, ", len", side_length)
					}
				}
			}
		}
	}
	fmt.Println(total_squares)
}
