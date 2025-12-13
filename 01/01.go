package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func readFile() []string {
	file, err := os.ReadFile("01-part2.txt")
	if err != nil {
		panic(err)
	}

	res := string(file)
	return strings.Split(res, "\n")
}

func countZeros(slice []int) (password1 int, password2 int) {
	qtd := 0

	for _, num := range slice {
		if num == 0 {
			qtd++
		}
	}

	return qtd, 0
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

	p1, p2 := countZeros(allPositions)
	fmt.Printf("password (part 1): %d\n", p1)
	fmt.Printf("password (part 2): %d(to-do)\n", p2)
}
