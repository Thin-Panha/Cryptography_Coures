package main

import "fmt"

func main() {
	var num1, num2 int

	fmt.Print("Enter first integer (num1): ")
	fmt.Scanln(&num1)
	fmt.Print("Enter second integer (num2): ")
	fmt.Scanln(&num2)
	// both positive (&&)
	if num1 > 0 && num2 > 0 {
		fmt.Println("+ Both numbers are positive: ture")
	} else {
		fmt.Println("+ Both numbers are positive: false")
	}

	// one greater than the other (||)
	if num1 > num2 || num1 < num2 {
		fmt.Println("+ One number is greater than the other: true")
	} else {
		fmt.Println("= One number is greater than the other: false")
	}

	// not equal (!)
	if !(num1 == num2) {
		fmt.Println("+ Numbers are not equal: true")
	} else {
		fmt.Println("+ Numbers are not equal: false")
	}

}
