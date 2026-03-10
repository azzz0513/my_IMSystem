package main

import "fmt"

func main() {
	a := 7

	fmt.Printf("a: %b, %v \n", a, a)

	b := a << 2
	fmt.Printf("b: %b, %v \n", b, b)

	c := a >> 2
	fmt.Printf("c: %b, %v \n", c, c)

	d := a & b
	fmt.Printf("d: %b, %v \n", d, d)

	e := a | b
	fmt.Printf("e: %b, %v \n", e, e)
}
