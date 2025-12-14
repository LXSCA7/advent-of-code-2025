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

func isValidIdPart2(num int) bool {
	s := strconv.Itoa(num)
	l := len(s)

	for i := 1; i <= l/2; i++ {
		if l%i != 0 {
			continue
		}

		pattern := s[:i]
		repeats := l / i

		reconstructed := strings.Repeat(pattern, repeats)

		if reconstructed == s {
			return false
		}
	}
	return true
}

func checkInvalidIds(idRange string) ([]int, []int) {
	ids := strings.Split(idRange, "-")
	var invalidIds []int
	var invalidIdsPart2 []int
	start, _ := strconv.Atoi(ids[0])
	end, _ := strconv.Atoi(ids[1])

	for i := start; i <= end; i++ {
		digits := getDigits(i)
		if digits%2 != 0 && !isValidId(i) {
			invalidIds = append(invalidIds, i)
		}

		if !isValidIdPart2(i) {
			invalidIdsPart2 = append(invalidIdsPart2, i)
		}
	}

	return invalidIds, invalidIdsPart2
}

func main() {
	var invalidIds []int
	var invalidIds2 []int
	var result int
	var result2 int

	ids := readFile("02.txt", ",")
	for _, id := range ids {
		p1, p2 := checkInvalidIds(id)
		invalidIds = append(invalidIds, p1...)
		invalidIds2 = append(invalidIds2, p2...)
	}

	for _, num := range invalidIds {
		result += num
	}

	for _, num := range invalidIds2 {
		result2 += num
	}

	fmt.Println("sum of invalid ids =", result)
	fmt.Println("sum of invalid ids part2 =", result2)
}
