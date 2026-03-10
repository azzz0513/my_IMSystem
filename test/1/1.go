package main

import "fmt"

func main() {
	a := make([]int, 0, 10)
	for i := 0; i < 5; i++ {
		a = append(a, 0)
	}
	fmt.Println(a)
	changeSlice(a)
	fmt.Println(a)
}

func changeSlice(s []int) {
	s = append(s, 1)
	s[0] = 200
	fmt.Println(s)
}
