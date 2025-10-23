package main

import (
	"fmt"
)

func add(a, b float64) float64 {
	return a + b
}

func sub(a, b float64) float64 {
	return a - b
}

func mul(a, b float64) float64 {
	return a * b
}

func div(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero")
	}
	return a / b, nil
}

func mod(a, b int) (int, error) {
	if b == 0 {
		return 0, fmt.Errorf("modulo by zero")
	}
	return a % b, nil
}

func calculator() {
	for {
		fmt.Println("\n===== Mini Calculator =====")
		fmt.Println("1) Add")
		fmt.Println("2) Sub")
		fmt.Println("3) Mul")
		fmt.Println("4) Div")
		fmt.Println("5) Mod")
		fmt.Println("6) Exit")
		fmt.Print("Choose: ")

		var choice int
		fmt.Scanln(&choice)

		if choice == 6 {
			fmt.Println("Exiting calculator. Goodbye!")
			break
		}

		var a, b float64
		fmt.Print("Enter a: ")
		fmt.Scanln(&a)
		fmt.Print("Enter b: ")
		fmt.Scanln(&b)

		switch choice {
		case 1:
			fmt.Printf("Result: %.2f\n", add(a, b))
		case 2:
			fmt.Printf("Result: %.2f\n", sub(a, b))
		case 3:
			fmt.Printf("Result: %.2f\n", mul(a, b))
		case 4:
			result, err := div(a, b)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Result: %.2f\n", result)
			}
		case 5:
			// Cast inputs to integers for modulo
			ai := int(a)
			bi := int(b)
			result, err := mod(ai, bi)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Result: %d\n", result)
			}
		default:
			fmt.Println("Invalid choice. Please select a valid option.")
		}
	}
}
func main() {
	calculator()
}
