package practiceset

import "fmt"

func Set1() {

	x := make([]int, 5)
	x[0], x[1], x[2], x[3], x[4] = 1, 2, 3, 4, 5
	fmt.Println(x)

	y := make([]int, 3, 10)
	fmt.Printf("Length of y %dCapacity of y %d", len(y), cap(y))
	y = append(y, 20, 30, 40, 50, 2, 3, 4, 6)
	fmt.Println(y)
	fmt.Printf("Length of y %d\nCapacity of y %d", len(y), cap(y))

	students := make(map[string]int)
	students["Abhi"] = 87
	students["Aryan"] = 77
	fmt.Println("\n", students["Abhi"])
	table()
	store()

}

func table() {

	table := make([][]int, 5)

	for i := 0; i < 5; i++ {
		table[i] = make([]int, 5)
		for j := 0; j < 5; j++ {
			table[i][j] = (i + 1) * (j + 1)
		}
	}
	for _, val := range table {
		fmt.Println(val)
	}

}
func store() {

	price := make(map[string]int)
	price["Laptop"] = 45000
	price["Mobile"] = 30000
	price["Tablet"] = 20000
	fmt.Println("Original Price:", price)

	price["Mobile"] = 27000
	fmt.Println("Discounted Price:", price)
}
