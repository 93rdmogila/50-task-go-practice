package main

import "fmt"

const (
	Monday = iota + 1
	Tuesday
	Wednesday
	Thursday
	Friday
	Saturday
	Sunday
)

const (
	KB = 1 << (10 * (iota + 1))
	MB
	GB
	TB
)

func main() {
	fmt.Println("Monday = ", Monday, " Tuesday = ", Tuesday, " Wednesday = ", Wednesday, " Thursday = ", Thursday, " Friday = ", Friday,
		"Saturday = ", Saturday, " Sunday = ", Sunday)
	fmt.Print("KB = ", KB, " MB = ", MB, " GB = ", GB, " TB = ", TB)
}
