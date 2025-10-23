package main

import (
	"fmt"
)

func xorEncrypt(text string, key byte) string {
	result := make([]byte, len(text))
	for i := range text {
		result[i] = text[i] ^ key // XOR each byte with the key
	}
	return string(result)
}

func main() {
	var text string
	var key byte

	fmt.Print("Enter text: ")
	fmt.Scanln(&text)

	fmt.Print("Enter key (0–255): ")
	fmt.Scanf("%d", &key)

	encrypted := xorEncrypt(text, key)
	decrypted := xorEncrypt(encrypted, key) // same function to decrypt

	fmt.Println("\n--- XOR Encryption/Decryption ---")
	fmt.Printf("Original:  %s\n", text)
	fmt.Printf("Encrypted: %v\n", []byte(encrypted)) // show as byte values
	fmt.Printf("Decrypted: %s\n", decrypted)
}
