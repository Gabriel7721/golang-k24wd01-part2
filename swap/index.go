package main

import "fmt"

func main() {
	x := 0
	y := 1

	swap(&x, &y)

	fmt.Println(x, y) // normaly x => y

	// y => x
}

func swap(a, b *int) {
	var c int
	c = *a
	*a = *b
	*b = c
}
