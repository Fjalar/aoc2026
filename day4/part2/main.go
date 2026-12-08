package main

import (
	"bytes"
	"fmt"
	"os"
)

func main() {
	b, err := os.ReadFile("day4/input.txt")
	b = b[:len(b)-1] // strip newline at end of file
	if err != nil {
		os.Exit(1)
	}
	code := bytes.ReplaceAll(b, []byte("\n"), []byte{})

	instruction_length := 1
	fail := false
	for !fail {
		instruction := []byte{}
		for i := 0; i < instruction_length; i++ {
			instruction = append(instruction, code[i])
		}
		// fmt.Println("Trying", string(instruction))
		for idx, color := range code {
			instruction_idx := idx % instruction_length
			if color == byte('?') {
				continue
			}
			if instruction[instruction_idx] == color {
				continue
			}
			if instruction[instruction_idx] == byte('?') {
				instruction[instruction_idx] = color
				continue
			}
			fail = true
		}
		if !fail {
			fmt.Println(instruction_length)
			os.Exit(0)
		} else {
			fail = false
		}
		instruction_length++
	}
}

func validateInstruction(code []byte, instruction []byte) bool {
	code_length := len(code)
	for idx := range code_length {
		correct_color := code[idx]
		if correct_color == byte('?') {
			continue
		}
		color := instruction[idx%len(instruction)]
		if color != correct_color {
			return false
		}
	}
	return true
}
