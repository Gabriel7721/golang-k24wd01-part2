package main

import (
	"fmt"
	"maps"
)

func main() {
	m := make(map[string]int) // m = rỗng

	fmt.Println(m) // map[]

	m["Key-01"] = 100
	m["Key-02"] = 200
	fmt.Println(m) // map["Key-01":100,"Key-02":200]

	// truy cập value thông qua key
	v1 := m["Key-02"] // v1:=200
	fmt.Println(v1)

	v2 := m["Key-03"] // v2=???
	fmt.Println(v2)   // 0

	// Count:
	fmt.Println("Length: ", len(m)) // 2

	// DELETE:
	delete(m, "Key-02")

	// CLEAR:
	clear(m)

	fmt.Println(m)

	// Check key if exists ?

	_, ok := m["Key-02"]
	fmt.Println("OK:", ok)

	// khai báo gộp:
	n := map[string]int{"k1": 1, "k2": 2}
	fmt.Println(n)

	// so sánh 2 map m & n => equal()
	if maps.Equal(m, n) {
		fmt.Println("m = n")
	} else {
		fmt.Println("m != n")
	}
}
