package main

import "fmt"

func main() {
	var num1, num2 int

	fmt.Print("Enter first integer (num1): ")
	fmt.Scanln(&num1)
	fmt.Print("Enter second integer (num2): ")
	fmt.Scanln(&num2)

	fmt.Println("\n--- Assignment Operators Demo ---")

	// = operator
	result := num1
	fmt.Printf("Initial assignment (=): result = %d\n", result)

	// += operator
	result += num2
	fmt.Printf("After += operation: result = %d\n", result)

	// -= operator
	result -= num2
	fmt.Printf("After -= operation: result = %d\n", result)

	// *= operator
	result *= num2
	fmt.Printf("After *= operation: result = %d\n", result)

	// /= operator (avoid division by zero)
	if num2 != 0 {
		result /= num2
		fmt.Printf("After /= operation: result = %d\n", result)
	} else {
		fmt.Println("Cannot perform /= operation (division by zero)")
	}

	// %= operator (avoid modulo by zero)
	if num2 != 0 {
		result %= num2
		fmt.Printf("After %%= operation: result = %d\n", result)
	} else {
		fmt.Println("Cannot perform %%= operation (modulo by zero)")
	}
}
