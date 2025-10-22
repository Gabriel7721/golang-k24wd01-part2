package main

import "fmt"

func main() {
	i := 1

	fmt.Println("i = ", i) // i = 1
	fmt.Println("------------------")

	zeroval(i)
	fmt.Println("Use Function Zero Value: ", i) // 1
	fmt.Println("---------------------------")

	zeroptr(&i)
	fmt.Println("Zero Value: ", i)   // i = 1
	fmt.Println("i's address: ", &i) // ĐỊA CHỈ CỦA I
	fmt.Println("---------------------------")

	fmt.Println("i = ", i) // 1
	var pointer *int = &i
	*pointer = 9999

	fmt.Println(pointer)  // 0x9999
	fmt.Println(*pointer) // 9999

	fmt.Println(&i)    // 0x9999
	fmt.Println("", i) // 9999
}

func zeroval(ival int) {
	ival = 0
	fmt.Println("&ival", &ival) // &ival = 0x123
	fmt.Println("ival", ival)   // ival = 0
}

func zeroptr(iptr *int) {
	*iptr = 0
	fmt.Println("&iptr", &iptr) // &iptr = 0x456
	fmt.Println("*iptr", *iptr) // *iptr = 0
	// fmt.Println("&*iptr", &*iptr) // &*iptr = 0x999
	// fmt.Println("*&iptr", *&iptr) // *&iptr = 0x999
}
