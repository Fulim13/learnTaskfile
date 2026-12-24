package main

import "fmt"

var Version = "dev" // Replaced at build time

func main() {
	fmt.Println("Hello World")
	fmt.Println(Version)
}
