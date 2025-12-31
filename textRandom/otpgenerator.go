package textRandom

import (
	"fmt"
	"math/rand"
	"time"
)

func OTPgenerator() {

	rand.Seed(time.Now().UnixNano())

	numbers := "1234567890"
	length := 6
	otp := ""

	for i := 0; i < length; i++ {
		index := rand.Intn(len(numbers))
		otp += string(numbers[index])
	}
	fmt.Println("OTP:", otp)
	approach2()

}

func approach2() {

	rand.Seed(time.Now().UnixNano())
	length := 6
	otp2 := ""

	for i := 0; i < length; i++ {
		index := rand.Intn(10)
		otp2 += fmt.Sprint(index)
	}
	fmt.Println("OTP:", otp2)
}
