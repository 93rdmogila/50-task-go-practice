package main

import "fmt"

func main() {
	title := "Go let's go"
	year := 2026
	rating := 4.75
	inStock := true
	fmt.Printf("Title: %q\n", title)
	fmt.Printf("Year: %d | bin %b | oct %o | hex %x \n", year, year, year, year)
	fmt.Printf("Rating: %.1f | %.3f | %e\n", rating, rating, rating)
	fmt.Println("Stock: ", inStock)
	fmt.Printf("Width: [%6d][%-6d][%06d]", 42, 42, 42)

}
