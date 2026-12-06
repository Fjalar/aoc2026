package main

import (
	"bytes"
	"fmt"
	"math"
	"os"
)

func main() {
	b, err := os.ReadFile("day4/input.txt")
	b = b[:len(b)-1] // strip newline at end of file
	if err != nil {
		os.Exit(1)
	}
	lines := bytes.SplitSeq(b, []byte("\n"))

	var total_instructions = 0

CodeLoop:
	for code := range lines {

		set_of_colors := make(map[byte]bool)
		for _, color := range code {
			if color != byte('?') {
				set_of_colors[color] = true
			}
		}
		list_of_colors := []byte{}
		for color := range set_of_colors {
			list_of_colors = append(list_of_colors, color)
		}

		base := len(set_of_colors)
		if base < 2 {
			total_instructions += 1
			continue CodeLoop
		}

		// fmt.Println("base", base, string(list_of_colors))
		var instruction_length = 1
		for instruction_length <= len(code) {
			var instruction_number = 0
			for instruction_number < int(math.Pow(float64(base), float64(instruction_length))) {

				var inst = instruction_number
				var instruction = []byte{}
				for i := 0; i < instruction_length; i++ {

					color := list_of_colors[inst%base]
					inst /= base // shift down
					instruction = append(instruction, color)
				}

				// fmt.Println(instruction_number, string(instruction), validateInstruction(code, instruction))

				if validateInstruction(code, instruction) {
					total_instructions += instruction_length
					continue CodeLoop
				}
				instruction_number++
			}
			instruction_length++
		}
		break
	}
	fmt.Println(total_instructions)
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
