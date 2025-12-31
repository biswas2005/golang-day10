package practiceset

import "fmt"

func Set4() {

	arr := [5]string{"A", "B", "C", "D", "E"}
	slice := []int{1, 2, 3}
	str := "asdf"
	sum := 0

	for _, val := range arr {
		fmt.Println(val)
	}
	for _, val := range slice {
		fmt.Println(val)
		sum += val
	}
	fmt.Println("Sum is ", sum)
	for _, val := range str {
		fmt.Printf("\n%c", val)
	}
	runes()
}

func runes() {

	str := "ABCDabcd"
	rune := []rune(str)

	for _, val := range rune {
		fmt.Printf("\n%c UNICODE value decimal is %d hexadecimal is %U", val, val, val)
	}
}
