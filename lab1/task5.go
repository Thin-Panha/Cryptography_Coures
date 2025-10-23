package main

import (
	"bufio"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
)

func toBinary(s string) string {
	binaryStr := ""
	for _, c := range s {
		binaryStr += fmt.Sprintf("%08b ", c) // 8-bit binary with space
	}
	return binaryStr
}

func toHex(s string) string {
	return hex.EncodeToString([]byte(s))
}

func toBase64(s string) string {
	return base64.StdEncoding.EncodeToString([]byte(s))
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter a string: ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input) // remove newline

	fmt.Println("\n--- Encoded Formats ---")
	fmt.Println("Original Text:", input)
	fmt.Println("Binary:       ", toBinary(input))
	fmt.Println("Hexadecimal:  ", toHex(input))
	fmt.Println("Base64:       ", toBase64(input))
}
