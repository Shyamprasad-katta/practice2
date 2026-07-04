package main

import "fmt"

func main() {
	fmt.Println("Hello world go")
	fmt.Println(add(2, 10))
}

func add(a int, b int) int {
	return a + b
}
