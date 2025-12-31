package textRandom

import (
	"fmt"
	"math/rand"
	"time"
)

func Captcha() {

	rand.Seed(time.Now().UnixNano())
	values := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890"
	length := 5
	captcha := ""

	for i := 0; i < length; i++ {
		index := rand.Intn(len(values))
		captcha += string(values[index])
	}
	fmt.Println(captcha)

	var userinput string
	fmt.Println("Enter captcha:")
	fmt.Scan(&userinput)

	if userinput == captcha {
		fmt.Println("Valid.")
	} else {
		fmt.Println("Invalid.!")
	}
}
