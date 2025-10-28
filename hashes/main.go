package main

import (
	"fmt"
	"crypto/sha256"
)

func main() {
	data := []byte("Hello, world!")
	hash := sha256.Sum256(data)
	fmt.Printf("SHA256 Hash: %x\n", hash)
}
