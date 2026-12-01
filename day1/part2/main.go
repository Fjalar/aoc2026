package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
)

func main() {
	b, err := os.ReadFile("day1/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	str := string(b)
	fmt.Println(str)

	var counts map[int]int
	counts = make(map[int]int)

	max_val := 0

	nums := strings.SplitSeq(str, "\n")
	for num := range nums {
		val, _ := strconv.Atoi(num)
		counts[val] += 1
		if val > max_val {
			max_val = val
		}
	}

	m1 := 0
	c1 := math.MaxInt
	m2 := 0
	c2 := math.MaxInt
	m3 := 0
	c3 := math.MaxInt

	for i := 1; i <= max_val; i++ {
		count := counts[i]
		if count < c1 && count != 0 {
			c3 = c2
			c2 = c1
			m3 = m2
			m2 = m1
			c1 = count
			m1 = i
		} else if count < c2 && count != 0 {
			c2 = c1
			m2 = m1
			c2 = count
			m2 = i
		} else if count < c3 && count != 0 {
			c3 = count
			m3 = i
		}
		// fmt.Printf("%d: %d\n", i, counts[i])
	}
	fmt.Printf("%d\n", m1*m2*m3)
}
