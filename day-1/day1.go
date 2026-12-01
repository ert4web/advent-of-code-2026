package main

import (
	"fmt"
	"slices"

	"github.com/ert4web/advent-of-code-2026/utils"
)

func main() {

	data, err := utils.ReadInputFileInt("input.txt")
	if err != nil {
		panic(err)
	}

	inputMap := make(map[int]int)

	for _, value := range data {
		inputMap[value] = inputMap[value] + 1

	}

	type numberCount struct {
		number int
		count  int
	}
	pair := make([]numberCount, 0, len(inputMap))

	for key, value := range inputMap {
		pair = append(pair, numberCount{number: key, count: value})
	}

	slices.SortFunc(pair, func(a, b numberCount) int {
		if b.count < a.count {
			return -1
		} else if b.count > a.count {
			return 1
		}
		return 0
	})

	// part-1
	finalResult := pair[0].number * pair[1].number * pair[2].number
	fmt.Println(finalResult)

	//part-2
	lastIndex := len(pair) - 1
	fmt.Println(pair)
	finalResult2 := pair[lastIndex].number * pair[lastIndex-1].number * pair[lastIndex-2].number
	fmt.Println(finalResult2)

}
