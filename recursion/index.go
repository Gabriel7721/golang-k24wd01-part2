package main

import "fmt"

func main() {
	var fibonacci func(n int) int

	fibonacci = func(n int) int {
		if n < 2 {
			return n
		}
		return fibonacci(n-1) + fibonacci(n-2)

	}

	fmt.Println(fibonacci(7))
}

// f(7) => f(6) + f(5) => f(5) + f(4) + 4 + 3 => 8 số
