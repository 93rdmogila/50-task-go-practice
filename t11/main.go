package main

import "fmt"

func main() {
	i, f, g, r, s, b := 42, 3.142, 0.867+0.5i, 'G', "Go", byte('A')
	t := i > 10
	fmt.Printf("%v is %T\n", i, i)
	fmt.Printf("%v is %T\n", f, f)
	fmt.Printf("%v is %T\n", g, g)
	fmt.Printf("%v is %T\n", r, r)
	fmt.Printf("%c is %T\n", r, r)
	fmt.Printf("%v is %T\n", s, s)
	fmt.Printf("%v is %T\n", b, b)
	fmt.Printf("%v is %T", t, t)

}
