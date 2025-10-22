package main

import "fmt"

func main() {
	x := 5
	add(&x)

	fmt.Println(x) // 15 | 5 | 15 | 15
}

func add(n *int) {
	*n += 10
}
