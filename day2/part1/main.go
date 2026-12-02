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
	bytes, err := os.ReadFile("day2/input.txt")
	bytes = bytes[:len(bytes)-1] // strip newline at end of file
	if err != nil {
		log.Fatal(err)
	}
	// str := string(b)
	cursor := 0
	var total_dist = 0
	for _, ch := range bytes {
		idx, _ := indexOf(roygbv, ch)
		// fmt.Println(idx)
		var dist = (idx - cursor)
		if dist < 1 {
			dist = 6 + dist
		}
		cursor += dist
		cursor %= 6
		total_dist += dist
		fmt.Println(dist, cursor, total_dist)
	}

}

func indexOf(haystack []byte, needle byte) (idx int, err error) {
	for idx, hay := range haystack {
		if hay == needle {
			return idx, nil
		}
	}
	return 0, errors.New("Needle not found")
}
