package miniProject

import (
	"fmt"
	"math/rand"
	"time"
)

func Validation() {
	captcha()
}

// captcha() generates a random captcha(word)
func captcha() {
	rand.Seed(time.Now().UnixNano())

	letters := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890"
	length := 5
	Captcha := ""

	for i := 0; i < length; i++ {
		index := rand.Intn(len(letters))
		Captcha += string(letters[index])
	}
	fmt.Println(Captcha)
	//takes user input
	var input string
	fmt.Println("Enter captcha:")
	fmt.Scan(&input)
	//compare user input to generated captcha
	if input == Captcha {
		//otp() func called
		otp()
	} else {
		fmt.Println("Invalid CAPTCHA.!")
		//for incorrect user input
		//it generates captcha again
		//works like a self loop
		captcha()
	}

}

// otp() generates random 6 digits
func otp() {
	length := 6
	Otp := ""

	for i := 0; i < length; i++ {
		index := rand.Intn(10)
		val := fmt.Sprint(index)
		Otp += val
	}
	fmt.Println("Your OTP is", Otp)
	//user input
	var uservalue string
	fmt.Println("Enter OTP:")
	fmt.Scan(&uservalue)
	//compare user input and generated value
	if uservalue == Otp {
		fmt.Println("Verification successfull.")
	} else {
		fmt.Println("Invalid OTP.!")
	}
}
