package main

import "fmt"

func main() {
	var a int
	var b float64
	var c bool
	var d string
	var e rune
	var f byte
	fmt.Printf("%v %v %v %q %v %v\n", a, b, c, d, e, f)
	fmt.Printf("%T %T %T %T %T %T", a, b, c, d, e, f)
}
