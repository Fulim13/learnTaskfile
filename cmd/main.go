package main

import (
	"fmt"
	"os"
)

var Version = "dev" // Replaced at build time

func main() {
	fmt.Println("Hello World")
	fmt.Printf("PORT: %s\n", os.Getenv("PORT"))
	fmt.Println(Version)
}
