package main

import (
	"fmt"
)

func main() {
	pages := 352
	speed := 0.75

	timeInMinutes := float64(pages) / speed
	hours := int(timeInMinutes / 60)
	minutes := int(timeInMinutes) % 60
	fmt.Printf("Reading time: %.2f minutes = %d hours %d minutes", timeInMinutes, hours, minutes)

}
