package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func readFile() []string {
	file, err := os.ReadFile("01.txt")
	if err != nil {
		panic(err)
	}

	res := string(file)
	return strings.Split(res, "\n")
}

func mostFrequent(slice []int) (int, int) {
	counts := make(map[int]int)
	for _, num := range slice {
		counts[num]++
	}

	mostFrequent := 0
	maxCount := 0

	for num, count := range counts {
		if count > maxCount {
			mostFrequent = num
			maxCount = count
		}
	}

	return mostFrequent, maxCount
}

func main() {
	const min int = 0
	const max int = 99
	const size int = max + 1
	var pos int = 50
	var allPositions []int

	for _, l := range readFile() {
		side := string(l[0])
		qtd, _ := strconv.Atoi(l[1:len(l)])
		if side == "R" {
			pos = (pos + qtd) % size
		} else {
			pos = ((pos-qtd)%size + size) % size
		}
		allPositions = append(allPositions, pos)
	}

	mf, c := mostFrequent(allPositions)
	fmt.Printf("most frequent: %d (%d times)\n", mf, c)
	fmt.Printf("password: %d\n", c)
}
