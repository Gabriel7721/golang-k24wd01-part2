package main

import (
	"fmt"
	"slices"
)

func main() {
	var s []string
	// s = [0] {0}
	// value = 0
	// len = 0
	// max = 0
	fmt.Println("Slice: ", s, s == nil, len(s) == 0) // [] true true

	s = make([]string, 3)
	fmt.Println("New Slice: ", s, "Length: ", len(s), "Capacity: ", cap(s))
	// len = 3, cap = 3, value = [0,0,0]

	// Assign Index:
	s[0] = "A"
	s[1] = "B"
	s[2] = "C"
	// s[3] = "D"

	fmt.Println("Set index to SLICE: ", s)
	fmt.Println("GET index at position number 2: ", s[2])

	// Append: thêm new index vào cuối slice
	s = append(s, "D")
	s = append(s, "E", "F")
	fmt.Println("After Append new Value: ", s)
	fmt.Println("New Slice: ", s, "Length: ", len(s), "Capacity: ", cap(s))

	// COPY:
	c := make([]string, len(s))
	fmt.Println("New Slice C: ", c, "Length: ", len(c), "Capacity: ", cap(c))
	copy(c, s)
	fmt.Println("After copy S to C slice: ", c)

	// CUT:
	l := s[2:5]
	// [A B C D E F]
	// [0 1 2 3 4 5]
	fmt.Println("Slice L is cut from S (start: 2 -> end: 5)", l)
	// => [C, D, E]

	l = s[:5]
	fmt.Println(l) // A B C D E

	l = s[2:]
	fmt.Println(l) // C D E F

	l = s[5:]
	fmt.Println(l) // F

	// khai báo slice theo kiểu gộp
	t := []string{"Z", "Y", "U"}
	fmt.Println(t)

	// so sánh T vs L "=="
	fmt.Println(len(t) == len(l)) // false

	t2 := []string{"Z", "Y", "A"}
	if slices.Equal(t, t2) {
		fmt.Println("They are Equal!")
	} else {
		fmt.Println("The are not Equal")
	}

	// KHỞI TẠO MỘT SLICE 2D:
	twoD := make([][]int, 3)

	for i := 0; i < 3; i++ {
		innerLen := i + 1
		twoD[i] = make([]int, innerLen)

		for j := 0; j < innerLen; j++ {
			twoD[i][j] = i + j
		}
	}
	fmt.Println("2D:", twoD)
}
