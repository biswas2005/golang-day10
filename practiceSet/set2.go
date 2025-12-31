package practiceset

import "fmt"

func Set2() {

	products := make(map[string]int)
	products["Bat"] = 2000
	products["Ball"] = 200
	products["Wickets"] = 800

	fmt.Println(products)

	delete(products, "Bat")
	fmt.Println(products)

	if _, ok := products["Bat"]; ok {
		fmt.Println("Exists")
	} else {
		fmt.Println("Missing")
	}
	frequency()

}

func frequency() {

	numbers := []int{2, 4, 3, 2, 4, 5, 6, 4}

	freq := make(map[int]int)

	for _, num := range numbers {
		freq[num]++
	}
	for index, val := range freq {
		fmt.Printf("\nThe value %d has appeared %d times", index, val)
	}
}
