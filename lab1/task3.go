package main

import "fmt"

// Function for Bitwise AND
func myAND(a, b int) int {
	return a & b
}

// Function for Bitwise OR
func myOR(a, b int) int {
	return a | b
}

// Function for Bitwise XOR
func myXOR(a, b int) int {
	return a ^ b
}

// Function for Bitwise NOT
func myNOT(a int) int {
	return ^a
}

// Function for Left Shift
func myLeftShift(a, n int) int {
	return a << n
}

// Function for Right Shift
func myRightShift(a, n int) int {
	return a >> n
}

func main() {
	var a, b int
	fmt.Print("Enter first integer (a): ")
	fmt.Scanln(&a)
	fmt.Print("Enter second integer (b): ")
	fmt.Scanln(&b)

	fmt.Println("\n=== Bitwise Operations ===")
	fmt.Printf("a & b = %d\n", myAND(a, b))
	fmt.Printf("a | b = %d\n", myOR(a, b))
	fmt.Printf("a ^ b = %d\n", myXOR(a, b))
	fmt.Printf("^a (NOT a) = %d\n", myNOT(a))
	fmt.Printf("a << 1 = %d\n", myLeftShift(a, 1))
	fmt.Printf("a >> 1 = %d\n", myRightShift(a, 1))

	// Demonstrating Assignment Operators
	fmt.Println("\n=== Assignment Operations ===")
	x := a
	fmt.Printf("Initial x = %d\n", x)

	x += b
	fmt.Printf("x += b  → %d\n", x)

	x -= b
	fmt.Printf("x -= b  → %d\n", x)

	x *= b
	fmt.Printf("x *= b  → %d\n", x)

	if b != 0 {
		x /= b
		fmt.Printf("x /= b  → %d\n", x)
	}

	if b != 0 {
		x %= b
		fmt.Printf("x %%= b → %d\n", x)
	}

	x &= b
	fmt.Printf("x &= b  → %d\n", x)

	x |= b
	fmt.Printf("x |= b  → %d\n", x)

	x ^= b
	fmt.Printf("x ^= b  → %d\n", x)

	x <<= 1
	fmt.Printf("x <<= 1 → %d\n", x)

	x >>= 1
	fmt.Printf("x >>= 1 → %d\n", x)
}
