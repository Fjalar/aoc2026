package main

import (
	"errors"
	"fmt"
	"log"
	"os"
)

//go:nofmt           012345
var roygbv = []byte("roygbv")

func main() {
	bytes, err := os.ReadFile("day2/example.txt")
	bytes = bytes[:len(bytes)-1] // strip newline at end of file
	if err != nil {
		log.Fatal(err)
	}

	counts := []int{0, 0, 0, 0, 0, 0}
	for _, ch := range bytes {
		idx, _ := indexOf(roygbv, ch)
		counts[idx]++
	}

	var cursor = 0
	var total_dist = 0
	for {
		var max_dist = 0
		var desired_move = 0
		for i := 0; i < 6; i++ {
			var dist = (cursor - i)
			if dist < 1 {
				dist += 6
			}
			if counts[i] > 0 && dist > max_dist {
				desired_move = i
				max_dist = dist
			}
		}
		if counts[desired_move] == 0 {
			break
		} else {
			counts[desired_move]--
			cursor = desired_move
			total_dist += max_dist
		}
	}
	fmt.Println(total_dist)
}

func indexOf(haystack []byte, needle byte) (idx int, err error) {
	for idx, hay := range haystack {
		if hay == needle {
			return idx, nil
		}
	}
	return 0, errors.New("Needle not found")
}
