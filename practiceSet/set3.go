package practiceset

import (
	"fmt"
	"strings"
)

func Set3() {

	sentence := "apple banana apple mango banana apple"
	words := strings.Fields(sentence)

	freq := make(map[string]int)

	for _, count := range words {
		freq[count]++
	}
	for w, count := range freq {
		fmt.Printf("\nThe word %s appeared %d times.", w, count)
	}
	highestMarks()
	merge()
	revers()
}

func highestMarks() {

	students := make(map[string]int)
	students["A"] = 60
	students["B"] = 68
	students["C"] = 80
	students["D"] = 70

	var topStudent string
	Highest := 0

	for key, val := range students {
		if val > Highest {
			Highest = val
			topStudent = key
		}
	}
	fmt.Printf("\nHighest marks %d is scored by %s", Highest, topStudent)
}

func merge() {

	map1 := make(map[string]int)
	map2 := make(map[string]int)
	map1["A"] = 1
	map1["B"] = 2
	map1["C"] = 3
	map2["D"] = 5
	map2["E"] = 1
	map2["A"] = 8

	for k, v := range map2 {
		map1[k] = v
	}
	fmt.Println("\n", map1)
}

func revers() {

	products := make(map[string]int)
	products["Laptop"] = 50000
	products["Mobile"] = 35000
	products["Tablet"] = 10000
	reversed := make(map[int]string)
	for k, v := range products {
		reversed[v] = k
	}
	fmt.Println("\nOriginal list:", products)
	fmt.Println("\nReverse list:", reversed)
}
