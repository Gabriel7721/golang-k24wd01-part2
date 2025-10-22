package main

import "fmt"

func main() {
	res := plus(1, 2)
	fmt.Println(res)
	res2 := minus(1, 2)
	fmt.Println(res2)
	a, b := vals()
	fmt.Println(a, b)
	_, d := vals()
	fmt.Println(d)
	sum(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)

	// slice & variadic
	slices := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	sum(slices...)

	Log("LOG", "ERROR 404", "At Port:9999")
	// [LOG] slices At Port:9999
	Log("INFO")
	// [INFO]
}

// function string
func Log(tag string, messages ...string) {
	fmt.Printf("[%s] ", tag) // [LOG] ...

	for _, msg := range messages {
		fmt.Print(msg, " ")
	}
	fmt.Println()
}

func plus(a int, b int) int {
	return a + b
}
func minus(a, b int) int {
	return a - b
}
func vals() (int, int) {
	return 3, 7
}
func sum(nums ...int) {
	fmt.Println(nums, " ")
	total := 0

	for _, num := range nums {
		total += num
	}

	fmt.Println(total)
}
