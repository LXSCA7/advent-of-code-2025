package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func getDigits(num int) int { return int((math.Floor(math.Log10(math.Abs(float64(num))))) + 1) }

func readFile(path string, split string) []string {
	file, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	res := strings.TrimSpace(string(file))
	return strings.Split(res, split)
}

func isValidId(num int) bool {
	split := getDigits(num) / 2
	mod := int((math.Pow10(split)))

	num1 := num / mod
	num2 := num % mod
	return num1 != num2
}

func checkInvalidIds(idRange string) []int {
	ids := strings.Split(idRange, "-")
	var invalidIds []int
	start, _ := strconv.Atoi(ids[0])
	end, _ := strconv.Atoi(ids[1])

	for i := start; i <= end; i++ {
		digits := getDigits(i)
		if digits%2 != 0 {
			continue
		}
		if !isValidId(i) {
			invalidIds = append(invalidIds, i)
		}
	}

	return invalidIds
}

func main() {
	var invalidIds []int
	var result int

	ids := readFile("02.txt", ",")
	for _, id := range ids {
		invalidIds = append(invalidIds, checkInvalidIds(id)...)
	}

	for _, num := range invalidIds {
		result += num
	}
	fmt.Println("sum of invalid ids =", result)
}
