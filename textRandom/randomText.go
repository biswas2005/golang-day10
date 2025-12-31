package textRandom

import (
	"fmt"
	"math/rand"
	"time"
)

func Random() {

	//for random letters
	letters := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	length := 5
	result := ""

	rand.Seed(time.Now().UnixNano())

	for i := 0; i < length; i++ {
		index := rand.Intn(len(letters))
		result += string(letters[index])
	}
	fmt.Println("Random letters:", result)
}
